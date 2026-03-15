# filerenamer

A TUI file renamer with Yazi-inspired navigation, metadata parsing, and Kitty image preview.

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) + [Lip Gloss](https://github.com/charmbracelet/lipgloss).

## Features

- **Split-pane UI**: file list on the left, preview on the right (à la Yazi)
- **Vim keybindings**: `j/k/h/l`, `g/G`, `ctrl+u/ctrl+d`
- **Structured rename workflow**: prefix → creator → title → year → resolution → confirm
- **Metadata parser**: auto-extracts resolution, year, source type from filenames
- **Prefix presets**: select from a configurable list or enter custom
- **Video thumbnails**: extracts frames via `ffmpeg`, displays in Kitty terminal
- **Undo**: revert the last rename with `u`
- **Batch selection**: `space` to mark files for future batch operations

## Rename Format

```
[Prefix] Creator - Title (Year) {Resolution}.ext
```

### Examples

| Original | Renamed |
|---|---|
| `Everything Everywhere All at Once (2022) [1080p] [WEBRip].mkv` | `[A24] Daniel Kwan and Daniel Scheinert - Everything Everywhere All at Once (2022) {1080}.mkv` |
| `5_6066546343873088530.mp4` | `[studio] director - 5_6066546343873088530 {1080}.mp4` |
| `The.Matrix.1999.BluRay.1080p.mkv` | `[Warner Bros] Wachowskis - The.Matrix (1999) {1080}.mkv` |

## Install

```bash
# Clone and build
git clone <repo>
cd filerenamer
go mod tidy
go build -o filerenamer .

# Or install directly
go install .
```

### Dependencies

- **Go 1.22+**
- **ffmpeg / ffprobe** (optional, for video thumbnails and metadata)
- **Kitty terminal** (optional, for image preview — other terminals will work but without thumbnails)

## Usage

```bash
# Open current directory
./filerenamer

# Open specific directory
./filerenamer /path/to/videos
```

## Keybindings

### Browse Mode

| Key | Action |
|---|---|
| `j` / `↓` | Move down |
| `k` / `↑` | Move up |
| `l` / `Enter` | Open dir / start rename |
| `h` / `Backspace` | Parent directory |
| `g` / `Home` | Go to top |
| `G` / `End` | Go to bottom |
| `Ctrl+u` / `PgUp` | Half page up |
| `Ctrl+d` / `PgDn` | Half page down |
| `r` | Rename current file |
| `Space` | Toggle selection (batch) |
| `u` / `Ctrl+z` | Undo last rename |
| `R` | Refresh file list |
| `q` / `Ctrl+c` | Quit |

### Prefix Selection

| Key | Action |
|---|---|
| `j/k` | Navigate prefixes |
| `Enter` | Select prefix |
| `n` | No prefix (skip) |
| `c` | Enter custom prefix |
| `Esc` | Cancel |

### Rename Form

| Key | Action |
|---|---|
| `Enter` / `Tab` | Next field |
| `Esc` | Previous field |

### Confirm

| Key | Action |
|---|---|
| `y` / `Enter` | Confirm rename |
| `n` / `Esc` | Cancel |
| `e` | Go back and edit |

## Configuration

Config is stored at `~/.config/filerenamer/config.json`:

```json
{
  "prefixes": [
    "A24",
    "Universal",
    "Warner Bros",
    "Paramount",
    "Disney",
    "Netflix",
    "HBO"
  ]
}
```

Custom prefixes entered during rename are automatically saved to the config.

## Architecture

```
filerenamer/
├── main.go                     # Entry point
├── internal/
│   ├── config/config.go        # Prefix presets, JSON config
│   ├── parser/
│   │   ├── parser.go           # Filename metadata extraction
│   │   └── parser_test.go      # Parser tests
│   ├── preview/preview.go      # ffmpeg thumbnails, Kitty protocol, file info
│   └── tui/
│       ├── model.go            # Bubble Tea model, styles, state
│       ├── update.go           # Input handling, state transitions
│       └── view.go             # Rendering (browse, prefix, form, confirm)
├── go.mod
├── Makefile
└── README.md
```

## License

MIT
