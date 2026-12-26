# flex — Terminal Music Cover Visualizer

Fast, zero-dependency Go terminal visualizer that turns album covers (images or embedded audio art) into animated **pixel-sharp HD** (Kitty graphics protocol), **2×2 optimal quadrant blocks**, **2×4 Braille dots**, **half-block**, or **ASCII** art with a palette-matched spectrum analyzer.

## Requirements

- **Go 1.24+** to build from source (standard library only — no `go get` dependencies required).
- **Linux** terminal with 24-bit truecolor support.
  - **Kitty, Ghostty, WezTerm, or Konsole** support `-mode hd` (native pixel graphics) automatically.
  - **All other terminals** automatically fall back to crisp `2×2` quadrant blocks (`-mode quad`).

### Optional runtime tools

- **`ffmpeg` / `ffprobe`**: needed for non-JPEG/PNG images (WebP, AVIF, GIF, BMP, TIFF), extracting embedded album art and metadata, and decoding audio files for FFT analysis.
- **`ffplay` or `mpv`**: optional playback when using audio files (`-audio` or passing a song directly).
- **`parec` or `pw-record`**: required for live system audio capture (`-live` or `l`).
- **`gdbus`**: optional MPRIS track title/artist display in `-live` mode.

## Build

From the repository root:

```bash
go build -o flex .
```

Optional smaller release binary (strips symbol/debug tables):

```bash
go build -ldflags="-s -w" -o flex .
```

Run the test suite and vet checks:

```bash
go vet ./...
go test -v ./...
```

Optional install onto your `PATH`:

```bash
go install .
# or copy the built binary:
install -Dm755 flex ~/.local/bin/flex
```

## Run

```bash
./flex                                 # auto-loads first image/audio; auto-picks hd/quad & best fx
./flex path/to/cover.jpg               # open a specific cover image
./flex path/to/art.webp                # WebP/AVIF/GIF decoded via ffmpeg
./flex path/to/song.mp3                # play audio + extract embedded art & metadata
./flex -audio song.mp3 cover.jpg       # pair any cover image with any audio file
./flex -audio song.mp3 -no-play cover.jpg  # sync FFT visualizer without playing audio
./flex -live                           # react to live system audio (parec/pw-record) + MPRIS
./flex -mode hd                        # force Kitty native pixel HD mode
./flex -mode quad                      # crisp 2x2 truecolor quadrant blocks
./flex -mode braille                   # 2x4 subpixel Bayer-dithered dot art
./flex -mode color-ascii               # classic truecolor ASCII
```

## Flags

| Flag | Default | Options / Description |
|---|---|---|
| `-mode` | `auto` | `auto`, `hd`, `quad`, `braille`, `halfblock`, `color-ascii`, `flow-ascii`, `mono` |
| `-layout` | `auto` | `auto` (side-by-side on wide terminals), `side`, `bottom` |
| `-fx` | `auto` | `auto` (picked from cover analysis stats), `ripple`, `flow`, `contours`, `accent`, `relief`, `swirl`, `wave`, `kaleido`, `glitch`, `shatter`, `pixelate`, `chroma`, `shimmer`, `pulse`, `scanline`, `still` |
| `-fx-strength` | `1.0` | Effect intensity multiplier (`0.25`–`2.0`) |
| `-fx-cycle` | `0` (off) | Auto-cycle animated effects every `N` seconds (toggle with `a`) |
| `-spec` | `bars` | `bars`, `mirror`, `wave`, `off` |
| `-theme` | `cover` | `cover`, `vivid`, `synthwave`, `emerald`, `amber` |
| `-audio` | `""` | Audio file to decode/play and sync the visualizer to |
| `-no-play` | `false` | Analyze `-audio` file without spawning `ffplay`/`mpv` |
| `-live` | `false` | Capture live system audio (`parec`/`pw-record`) and poll MPRIS metadata |
| `-fill` | `false` | Crop cover to fill the terminal edge-to-edge |
| `-simple` | `false` | Use compact 10-character ASCII ramp |
| `-no-hud` | `false` | Hide bottom HUD bar (bottom layout) |
| `-contrast` | `1.18` | Contrast factor |
| `-sat` | `1.32` | Saturation boost factor |
| `-gamma` | `1.06` | Gamma curve (`<1` lifts shadows, `>1` deepens blacks) |
| `-aspect` | `0` (auto) | Terminal glyph width/height ratio (auto-read from `TIOCGWINSZ` when available) |
| `-bpm` | `118` | Synthetic groove BPM when no audio file or live monitor is active |
| `-fps` | `30` | Target frame rate (`1`–`120`) |
| `-static` | `false` | Render a single frame to stdout and exit |
| `-width` / `-height` | `0` (auto) | Override output columns/rows |

## Keybindings

- `m` or `1`–`7`: switch render mode (`1` hd, `2` quad, `3` braille, `4` halfblock, `5` color-ascii, `6` flow-ascii, `7` mono)
- `v`: cycle layout (`auto`, `side`, `bottom`)
- `e` / `E`: cycle animation effect forward / backward (16 effects: `ripple`, `flow`, `contours`, `accent`, `relief`, `swirl`, `wave`, `kaleido`, `glitch`, `shatter`, `pixelate`, `chroma`, `shimmer`, `pulse`, `scanline`, `still`)
- `a`: toggle auto-cycling through animated effects (every 6s by default, or `-fx-cycle N`)
- `[` / `]`: decrease / increase effect intensity (`0.25`–`2.0`)
- `s`: cycle spectrum style (`bars`, `mirror`, `wave`, `off`)
- `c`: cycle color theme (`cover`, `vivid`, `synthwave`, `emerald`, `amber`)
- `b`: toggle aspect-fit vs edge-to-edge fill crop
- `l`: toggle live desktop audio capture (`parec`/`pw-record` + MPRIS now-playing metadata)
- `r`: toggle detailed vs simple ASCII ramp
- `h`: toggle bottom HUD bar
- `+` / `-`: adjust contrast & saturation
- `Space` / `p`: pause / resume
- `q` / `Esc` / `Ctrl+C`: quit cleanly

## Troubleshooting

- **Blocky output / having to zoom out:** run inside a terminal supporting Kitty graphics (Kitty, Ghostty, WezTerm, Konsole) so `-mode auto` selects `hd`, or try `-mode braille` (`3`) for maximum text-based detail.
- **Colors look washed out or flat:** ensure your terminal supports 24-bit truecolor (`COLORTERM=truecolor`), or adjust with `+`/`-` (`-contrast`, `-sat`, `-gamma`).
- **Live audio doesn't react:** check that `parec` (PipeWire-Pulse / PulseAudio) or `pw-record` (PipeWire) is installed and an active audio output is playing.
