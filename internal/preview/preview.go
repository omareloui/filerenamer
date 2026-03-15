package preview

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// Supported video extensions
var videoExts = map[string]bool{
	".mp4": true, ".mkv": true, ".avi": true, ".mov": true,
	".wmv": true, ".flv": true, ".webm": true, ".m4v": true,
	".mpg": true, ".mpeg": true, ".ts": true,
}

// Supported image extensions
var imageExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true,
	".bmp": true, ".webp": true, ".tiff": true, ".svg": true,
}

// IsVideo returns true if the file extension is a known video format
func IsVideo(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return videoExts[ext]
}

// IsImage returns true if the file extension is a known image format
func IsImage(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return imageExts[ext]
}

// FileType returns a human-readable file type
func FileType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch {
	case videoExts[ext]:
		return "Video"
	case imageExts[ext]:
		return "Image"
	case ext == ".srt" || ext == ".ass" || ext == ".sub" || ext == ".ssa":
		return "Subtitle"
	case ext == ".nfo":
		return "Info"
	case ext == ".txt":
		return "Text"
	default:
		return strings.TrimPrefix(strings.ToUpper(ext), ".")
	}
}

// ExtractThumbnail uses ffmpeg to extract a thumbnail from a video file.
// Returns the path to the generated thumbnail.
func ExtractThumbnail(videoPath string) (string, error) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return "", fmt.Errorf("ffmpeg not found in PATH: %w", err)
	}

	tmpDir := os.TempDir()
	thumbPath := filepath.Join(tmpDir, "filerenamer_thumb.png")

	os.Remove(thumbPath)

	// Try seeking to 5 seconds in for a representative frame
	cmd := exec.Command("ffmpeg",
		"-y",
		"-ss", "00:00:05",
		"-i", videoPath,
		"-vframes", "1",
		"-vf", "scale=600:-1",
		"-q:v", "2",
		thumbPath,
	)
	cmd.Stdout = nil
	cmd.Stderr = nil

	if err := cmd.Run(); err != nil {
		// Fallback: extract the very first frame
		cmd = exec.Command("ffmpeg",
			"-y",
			"-i", videoPath,
			"-vframes", "1",
			"-vf", "scale=600:-1",
			"-q:v", "2",
			thumbPath,
		)
		cmd.Stdout = nil
		cmd.Stderr = nil
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("ffmpeg failed: %w", err)
		}
	}

	return thumbPath, nil
}

// GetVideoInfo returns basic video information using ffprobe
func GetVideoInfo(videoPath string) (string, error) {
	if _, err := exec.LookPath("ffprobe"); err != nil {
		return "", fmt.Errorf("ffprobe not found: %w", err)
	}

	cmd := exec.Command("ffprobe",
		"-v", "quiet",
		"-print_format", "flat",
		"-show_entries", "format=duration,size:stream=width,height,codec_name,codec_type",
		videoPath,
	)

	out, err := cmd.Output()
	if err != nil {
		return "", err
	}

	return parseFFProbeOutput(string(out)), nil
}

func parseFFProbeOutput(output string) string {
	var info []string
	lines := strings.Split(output, "\n")

	var width, height, duration, size, vcodec, acodec string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := parts[0]
		val := strings.Trim(parts[1], "\"")

		switch {
		case strings.Contains(key, "width"):
			width = val
		case strings.Contains(key, "height"):
			height = val
		case strings.Contains(key, "duration"):
			duration = val
		case strings.Contains(key, "size"):
			size = val
		case strings.Contains(key, "codec_name"):
			if strings.Contains(key, "streams.stream.0") {
				vcodec = val
			} else {
				acodec = val
			}
		}
	}

	if width != "" && height != "" {
		info = append(info, fmt.Sprintf("Resolution: %sx%s", width, height))
	}
	if duration != "" {
		if dur, err := parseDuration(duration); err == nil {
			info = append(info, fmt.Sprintf("Duration: %s", dur))
		} else {
			info = append(info, fmt.Sprintf("Duration: %ss", duration))
		}
	}
	if size != "" {
		info = append(info, fmt.Sprintf("Size: %s bytes", size))
	}
	if vcodec != "" {
		info = append(info, fmt.Sprintf("Video: %s", vcodec))
	}
	if acodec != "" {
		info = append(info, fmt.Sprintf("Audio: %s", acodec))
	}

	return strings.Join(info, "\n")
}

func parseDuration(s string) (string, error) {
	var secs float64
	if _, err := fmt.Sscanf(s, "%f", &secs); err != nil {
		return "", err
	}
	hours := int(secs) / 3600
	mins := (int(secs) % 3600) / 60
	sec := int(secs) % 60
	if hours > 0 {
		return fmt.Sprintf("%dh%02dm%02ds", hours, mins, sec), nil
	}
	return fmt.Sprintf("%dm%02ds", mins, sec), nil
}

// ---------------------------------------------------------------------------
// Überzug++ integration
// ---------------------------------------------------------------------------
//
// Überzug++ runs as a persistent subprocess (`ueberzugpp layer --parser json`)
// and accepts JSON commands on stdin to add/remove image layers.
//
// This works inside Zellij, tmux, and plain terminals — unlike the Kitty
// graphics protocol which breaks in multiplexers.

const layerID = "filerenamer_preview"

// UeberzugLayer wraps the ueberzugpp subprocess
type UeberzugLayer struct {
	cmd   *exec.Cmd
	stdin io.WriteCloser
	mu    sync.Mutex
	alive bool
}

// ueberzugAddCmd is the JSON payload to display an image
type ueberzugAddCmd struct {
	Action     string `json:"action"`
	Identifier string `json:"identifier"`
	X          int    `json:"x"`
	Y          int    `json:"y"`
	Width      int    `json:"max_width"`
	Height     int    `json:"max_height"`
	Path       string `json:"path"`
}

// ueberzugRemoveCmd is the JSON payload to remove an image
type ueberzugRemoveCmd struct {
	Action     string `json:"action"`
	Identifier string `json:"identifier"`
}

// NewUeberzugLayer starts the ueberzugpp subprocess.
// Returns nil (no error) if ueberzugpp is not found — preview will
// gracefully degrade to text-only.
func NewUeberzugLayer() *UeberzugLayer {
	binPath, err := exec.LookPath("ueberzugpp")
	if err != nil {
		// Try the common alternate name
		binPath, err = exec.LookPath("ueberzug")
		if err != nil {
			return nil
		}
	}

	cmd := exec.Command(binPath, "layer", "--silent", "--parser", "json")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil
	}

	// Discard stdout/stderr so they don't leak into the TUI
	cmd.Stdout = nil
	cmd.Stderr = nil

	if err := cmd.Start(); err != nil {
		return nil
	}

	return &UeberzugLayer{
		cmd:   cmd,
		stdin: stdin,
		alive: true,
	}
}

// Show displays an image at the given terminal cell coordinates.
// x, y are column and row (0-indexed from top-left of the terminal).
// w, h are the maximum width/height in terminal cells.
func (u *UeberzugLayer) Show(imagePath string, x, y, w, h int) {
	if u == nil || !u.alive {
		return
	}
	u.mu.Lock()
	defer u.mu.Unlock()

	payload := ueberzugAddCmd{
		Action:     "add",
		Identifier: layerID,
		X:          x,
		Y:          y,
		Width:      w,
		Height:     h,
		Path:       imagePath,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	data = append(data, '\n')

	if _, err := u.stdin.Write(data); err != nil {
		u.alive = false
	}
}

// Hide removes the currently displayed image
func (u *UeberzugLayer) Hide() {
	if u == nil || !u.alive {
		return
	}
	u.mu.Lock()
	defer u.mu.Unlock()

	payload := ueberzugRemoveCmd{
		Action:     "remove",
		Identifier: layerID,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	data = append(data, '\n')

	if _, err := u.stdin.Write(data); err != nil {
		u.alive = false
	}
}

// Close shuts down the ueberzugpp subprocess
func (u *UeberzugLayer) Close() {
	if u == nil {
		return
	}
	u.mu.Lock()
	defer u.mu.Unlock()

	if !u.alive {
		return
	}
	u.alive = false
	u.stdin.Close()
	u.cmd.Wait()
}

// IsAvailable returns true if the layer subprocess is running
func (u *UeberzugLayer) IsAvailable() bool {
	return u != nil && u.alive
}
