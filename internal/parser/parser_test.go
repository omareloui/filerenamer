package parser

import (
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		filename   string
		wantRes    string
		wantYear   string
		wantSource string
		wantClean  string
	}{
		{
			filename:   "Everything Everywhere All at Once (2022) [1080p] [WEBRip].mkv",
			wantRes:    "1080",
			wantYear:   "2022",
			wantSource: "WEBRip",
			wantClean:  "Everything Everywhere All at Once",
		},
		{
			filename: "5_6066546343873088530.mp4",
			wantRes:  "",
			wantYear: "",
			wantClean: "5_6066546343873088530",
		},
		{
			filename:   "The.Matrix.1999.BluRay.1080p.mkv",
			wantRes:    "1080",
			wantYear:   "1999",
			wantSource: "BluRay",
		},
		{
			filename: "video_26.12.30.mp4",
			wantRes:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			meta := Parse(tt.filename)
			if tt.wantRes != "" && meta.Resolution != tt.wantRes {
				t.Errorf("Resolution = %q, want %q", meta.Resolution, tt.wantRes)
			}
			if tt.wantYear != "" && meta.Year != tt.wantYear {
				t.Errorf("Year = %q, want %q", meta.Year, tt.wantYear)
			}
			if tt.wantSource != "" && meta.Source != tt.wantSource {
				t.Errorf("Source = %q, want %q", meta.Source, tt.wantSource)
			}
			if tt.wantClean != "" && meta.CleanTitle != tt.wantClean {
				t.Errorf("CleanTitle = %q, want %q", meta.CleanTitle, tt.wantClean)
			}
		})
	}
}

func TestBuildNewName(t *testing.T) {
	tests := []struct {
		name       string
		prefix     string
		creator    string
		title      string
		year       string
		resolution string
		ext        string
		want       string
	}{
		{
			name:       "full",
			prefix:     "A24",
			creator:    "Daniel Kwan and Daniel Scheinert",
			title:      "Everything Everywhere All at Once",
			year:       "2022",
			resolution: "1080",
			ext:        ".mkv",
			want:       "[A24] Daniel Kwan and Daniel Scheinert - Everything Everywhere All at Once (2022) {1080}.mkv",
		},
		{
			name:       "no creator",
			prefix:     "Netflix",
			creator:    "",
			title:      "Some Movie",
			year:       "2023",
			resolution: "720",
			ext:        ".mp4",
			want:       "[Netflix] Some Movie (2023) {720}.mp4",
		},
		{
			name:       "minimal",
			prefix:     "studio",
			creator:    "director",
			title:      "5_6066546343873088530",
			year:       "",
			resolution: "1080",
			ext:        ".mp4",
			want:       "[studio] director - 5_6066546343873088530 {1080}.mp4",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildNewName(tt.prefix, tt.creator, tt.title, tt.year, tt.resolution, tt.ext)
			if got != tt.want {
				t.Errorf("BuildNewName() = %q, want %q", got, tt.want)
			}
		})
	}
}
