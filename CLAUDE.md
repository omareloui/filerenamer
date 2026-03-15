# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
make build       # build binary to ./filerenamer
make run         # build and run (pass ARGS=/path/to/dir for a specific directory)
make test        # run all tests
make install     # go install to $GOPATH/bin
make clean       # remove binary and temp thumbnail

go test ./internal/parser/...   # run parser tests only
```

## Architecture

**filerenamer** is a Bubble Tea TUI app for renaming media files using a structured format:
`[Prefix] Creator - Title (Year) {Resolution}.ext`

### Data flow

1. `main.go` — validates the directory argument, creates `tui.Model`, registers `Cleanup()` via defer, runs the Bubble Tea program with alt screen + mouse support.
2. `internal/tui/` — the Bubble Tea model split across three files:
   - `model.go` — `Model` struct, styles (One Dark palette), `New()`, `Init()`, `loadFiles()`, `startRename()`, `executeRename()`, `undoLast()`, `showImage()`/`hideImage()`, `updatePreview()`. All lipgloss styles are package-level vars here.
   - `update.go` — `Update()` dispatches on `Mode` (an iota enum) to per-mode handlers (`updateBrowse`, `updatePrefix`, `updateCustomPrefix`, `updateCreator`, `updateTitle`, `updateYear`, `updateResolution`, `updateConfirm`).
   - `view.go` — pure rendering, no side effects; split-pane layout (left ~40% file list, right ~60% preview).
3. `internal/parser/parser.go` — `Parse(filename)` extracts `FileMeta` (resolution, year, date, source, clean title) via regex. `BuildNewName()` assembles the output filename from parts.
4. `internal/preview/preview.go` — wraps the `ueberzugpp` subprocess (JSON on stdin), `ffmpeg` thumbnail extraction, `ffprobe` video info. All preview operations degrade gracefully if binaries aren't installed.
5. `internal/config/config.go` — JSON config at `~/.config/filerenamer/config.json` storing the prefix list. Custom prefixes entered by the user are appended and saved immediately.

### Rename workflow (mode state machine)

`ModeBrowse` → `ModePrefix` → `ModeCustomPrefix` (optional) → `ModeCreator` → `ModeTitle` → `ModeYear` → `ModeResolution` → `ModeConfirm` → back to `ModeBrowse`

`Esc` at any form step goes back one step; `Esc` in `ModePrefix` cancels to `ModeBrowse`.

### Image preview

`updatePreview()` returns a `tea.Cmd`. For videos it spawns an async goroutine that runs `ffmpeg` and returns a `thumbnailMsg`. For images it calls `showImage()` directly. Überzug++ coordinates are computed from terminal width/height each time — the right panel starts at `leftWidth + 4` columns and row `12`.

### Key conventions

- `Model` methods that mutate state take pointer receivers; `Update` and per-mode handlers use value receivers (Bubble Tea pattern).
- Hidden files (prefix `.`) are skipped when listing directories.
- Files are sorted: directories first, then case-insensitive alphabetical.
- The single temp thumbnail is always `/tmp/filerenamer_thumb.png` (overwritten on each preview).
