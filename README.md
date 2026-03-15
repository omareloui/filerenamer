# filerenamer

A TUI file renamer with Yazi-inspired navigation, metadata parsing, and image preview via Überzug++.

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) + [Lip Gloss](https://github.com/charmbracelet/lipgloss).

## Features

- **Split-pane UI**: file list on the left, preview on the right (à la Yazi)
- **Vim keybindings**: `j/k/h/l`, `g/G`, `ctrl+u/ctrl+d`
- **Structured rename workflow**: prefix → creator → title → year → resolution → confirm
- **Metadata parser**: auto-extracts resolution, year, source type from filenames
- **Prefix presets**: select from a configurable list or enter custom
- **Image preview via Überzug++**: works inside Zellij, tmux, and plain terminals
- **Video thumbnails**: extracts frames via `ffmpeg`, displays via Überzug++
- **Undo**: revert the last rename with `u`
- **Batch selection**: `space` to mark files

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
git clone <repo>
cd filerenamer
go mod tidy
go build -o filerenamer .
```

### Dependencies

- **Go 1.22+**
- **[Überzug++](https://github.com/jstkdng/ueberzugpp)** (optional, for image/video preview)
- **ffmpeg / ffprobe** (optional, for video thumbnails and metadata)

#### NixOS

```nix
# In your packages or home.packages:
ueberzugpp
ffmpeg
```

#### Arch

```bash
paru -S ueberzugpp ffmpeg
```

The TUI gracefully degrades to text-only preview if `ueberzugpp` or `ffmpeg` aren't installed.

## Usage

```bash
./filerenamer              # current directory
./filerenamer /path/to/dir # specific directory
```

## How Image Preview Works

Unlike the Kitty graphics protocol (which breaks in terminal multiplexers like Zellij and tmux), this uses **Überzug++** which runs as a separate layer process. It draws images as window overlays on top of your terminal at specific cell coordinates, so the TUI text rendering stays clean and unaffected.

The flow:
1. On cursor move, if the file is a video → `ffmpeg` extracts a thumbnail async
2. The thumbnail path (or image path directly) is sent to the `ueberzugpp layer` subprocess via JSON on stdin
3. Überzug++ draws the image overlay at the computed right-panel coordinates
4. On cursor change or mode switch, a remove command clears the old image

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
| `Space` | Toggle selection |
| `u` / `Ctrl+z` | Undo last rename |
| `R` | Refresh file list |
| `q` / `Ctrl+c` | Quit |

### Prefix Selection

| Key | Action |
|---|---|
| Type | Fuzzy-filter the prefix list |
| `↑/↓` | Navigate filtered results |
| `Enter` | Select highlighted prefix (or use typed text as custom) |
| `Tab` | Skip prefix |
| `Esc` | Clear search / cancel |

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
├── main.go                     # Entry point, cleanup on exit
├── internal/
│   ├── config/config.go        # Prefix presets, JSON config
│   ├── parser/
│   │   ├── parser.go           # Filename metadata extraction
│   │   └── parser_test.go      # Parser tests
│   ├── preview/preview.go      # Überzug++ layer, ffmpeg thumbnails, file info
│   └── tui/
│       ├── model.go            # Bubble Tea model, styles, state, überzug coords
│       ├── update.go           # Input handling, state transitions
│       └── view.go             # Pure text rendering (no escape sequences)
├── go.mod
├── Makefile
└── README.md
```

## License

MIT
