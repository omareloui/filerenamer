package preview

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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

// ExtractThumbnail uses ffmpeg to extract a thumbnail from a video file
// Returns the path to the generated thumbnail
func ExtractThumbnail(videoPath string) (string, error) {
	// Check ffmpeg is available
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return "", fmt.Errorf("ffmpeg not found in PATH: %w", err)
	}

	tmpDir := os.TempDir()
	thumbPath := filepath.Join(tmpDir, "filerenamer_thumb.png")

	// Remove old thumbnail if it exists
	os.Remove(thumbPath)

	// Extract a frame at 10% of the video duration for a representative thumbnail
	// Using -ss 00:00:05 as a reasonable default (5 seconds in)
	cmd := exec.Command("ffmpeg",
		"-y",                // overwrite output
		"-ss", "00:00:05",   // seek to 5 seconds
		"-i", videoPath,     // input
		"-vframes", "1",     // extract 1 frame
		"-vf", "scale=400:-1", // scale to 400px width, maintain aspect ratio
		"-q:v", "2",         // good quality
		thumbPath,
	)

	if err := cmd.Run(); err != nil {
		// If seeking to 5s fails (short video), try frame 0
		cmd = exec.Command("ffmpeg",
			"-y",
			"-i", videoPath,
			"-vframes", "1",
			"-vf", "scale=400:-1",
			"-q:v", "2",
			thumbPath,
		)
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
		info = append(info, fmt.Sprintf("Duration: %ss", duration))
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

// KittyImageProtocol returns the escape sequence for displaying an image
// in Kitty terminal using the graphics protocol.
// cols and rows control the display size in terminal cells.
func KittyImageProtocol(imagePath string, cols, rows int) (string, error) {
	data, err := os.ReadFile(imagePath)
	if err != nil {
		return "", err
	}

	encoded := base64.StdEncoding.EncodeToString(data)

	// Kitty graphics protocol:
	// \033_G - start graphics command
	// a=T    - action: transmit and display
	// f=100  - format: PNG
	// t=d    - transmission: direct (data follows)
	// c=cols - display columns
	// r=rows - display rows
	// q=2    - quiet mode (suppress responses)
	//
	// For large data, we chunk the base64 in 4096 byte pieces
	var sb strings.Builder
	chunkSize := 4096

	for i := 0; i < len(encoded); i += chunkSize {
		end := i + chunkSize
		if end > len(encoded) {
			end = len(encoded)
		}
		chunk := encoded[i:end]

		if i == 0 {
			// First chunk: include all parameters
			more := 1
			if end >= len(encoded) {
				more = 0
			}
			sb.WriteString(fmt.Sprintf("\033_Ga=T,f=100,t=d,c=%d,r=%d,q=2,m=%d;%s\033\\",
				cols, rows, more, chunk))
		} else if end >= len(encoded) {
			// Last chunk
			sb.WriteString(fmt.Sprintf("\033_Gm=0;%s\033\\", chunk))
		} else {
			// Middle chunk
			sb.WriteString(fmt.Sprintf("\033_Gm=1;%s\033\\", chunk))
		}
	}

	return sb.String(), nil
}

// ClearKittyImage sends the escape sequence to clear images at cursor position
func ClearKittyImage() string {
	return "\033_Ga=d,d=A,q=2\033\\"
}
