package parser

import (
	"path/filepath"
	"regexp"
	"strings"
)

// FileMeta holds parsed metadata from a filename
type FileMeta struct {
	OriginalName string
	BaseName     string // name without extension
	Extension    string
	Resolution   string // e.g. "1080", "720", "480", "2160"
	Year         string // e.g. "2022"
	ReleaseDate  string // e.g. "26.12.30"
	Source       string // e.g. "WEBRip", "BluRay", "HDRip"
	CleanTitle   string // title with metadata stripped
}

var (
	// Match resolutions like [1080p], (1080p), 1080p, [720p], 480p, 4K, 2160p
	reResolution = regexp.MustCompile(`[\[\(]?\b(2160|1080|720|480|360|4K)[pP]?[\]\)]?`)

	// Match years like (2022), [2022], 2022 — four-digit years 1900-2099
	reYear = regexp.MustCompile(`[\[\(]?((?:19|20)\d{2})[\]\)]?`)

	// Match dates like 26.12.30 or 2026.12.30
	reDate = regexp.MustCompile(`\b(\d{2,4}\.\d{1,2}\.\d{1,2})\b`)

	// Match source tags like [WEBRip], [BluRay], (HDRip), WEB-DL, etc.
	reSource = regexp.MustCompile(`[\[\(]?\b(WEBRip|WEB-DL|BluRay|BDRip|HDRip|DVDRip|HDTV|CAM|TS|REMUX)\b[\]\)]?`)

	// Match common bracketed/parenthesized metadata
	reBracketedMeta = regexp.MustCompile(`[\[\(][^\]\)]*[\]\)]`)
)

// Parse extracts metadata from a filename
func Parse(filename string) FileMeta {
	ext := filepath.Ext(filename)
	base := strings.TrimSuffix(filename, ext)

	meta := FileMeta{
		OriginalName: filename,
		BaseName:     base,
		Extension:    ext,
	}

	// Extract resolution
	if m := reResolution.FindStringSubmatch(base); len(m) > 1 {
		meta.Resolution = m[1]
		if meta.Resolution == "4K" {
			meta.Resolution = "2160"
		}
	}

	// Extract year
	if m := reYear.FindStringSubmatch(base); len(m) > 1 {
		meta.Year = m[1]
	}

	// Extract date
	if m := reDate.FindStringSubmatch(base); len(m) > 1 {
		meta.ReleaseDate = m[1]
	}

	// Extract source
	if m := reSource.FindStringSubmatch(base); len(m) > 1 {
		meta.Source = m[1]
	}

	// Build clean title: remove all bracketed metadata and known patterns
	clean := base
	clean = reResolution.ReplaceAllString(clean, "")
	clean = reSource.ReplaceAllString(clean, "")
	clean = reBracketedMeta.ReplaceAllString(clean, "")

	// Clean up extra whitespace and separators
	clean = strings.TrimSpace(clean)
	clean = regexp.MustCompile(`\s{2,}`).ReplaceAllString(clean, " ")
	clean = strings.TrimRight(clean, " -._")
	meta.CleanTitle = clean

	return meta
}

// BuildNewName constructs a new filename from parts
//
// Format: [Prefix] Creator - Title (Year) {Resolution}.ext
//
// Any empty part is omitted.
func BuildNewName(prefix, creator, title, year, resolution, ext string) string {
	var parts []string

	if prefix != "" {
		parts = append(parts, "["+prefix+"]")
	}

	if creator != "" {
		if title != "" {
			parts = append(parts, creator+" -")
		} else {
			parts = append(parts, creator)
		}
	}

	if title != "" {
		parts = append(parts, title)
	}

	name := strings.Join(parts, " ")

	if year != "" {
		name += " (" + year + ")"
	}

	if resolution != "" {
		name += " {" + resolution + "}"
	}

	if ext != "" {
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		name += ext
	}

	return name
}
