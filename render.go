package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

type RenderMode int

const (
	ModeHD RenderMode = iota
	ModeQuad
	ModeBraille
	ModeHalfBlock
	ModeColorASCII
	ModeFlowASCII
	ModeMono
	modeCount
)

func (m RenderMode) String() string {
	switch m {
	case ModeHD:
		return "hd"
	case ModeQuad:
		return "quad"
	case ModeBraille:
		return "braille"
	case ModeHalfBlock:
		return "halfblock"
	case ModeColorASCII:
		return "color-ascii"
	case ModeFlowASCII:
		return "flow-ascii"
	case ModeMono:
		return "mono"
	default:
		return "quad"
	}
}

func ParseRenderMode(s string) (RenderMode, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "hd", "kitty", "pixel-hd", "native", "image", "png":
		return ModeHD, true
	case "quad", "quadrant", "quadrants", "2x2", "sharp":
		return ModeQuad, true
	case "braille", "dots", "2x4":
		return ModeBraille, true
	case "half", "halfblock", "block", "blocks", "pixel":
		return ModeHalfBlock, true
	case "color", "color-ascii", "ascii":
		return ModeColorASCII, true
	case "flow", "flow-ascii", "edge", "edges":
		return ModeFlowASCII, true
	case "mono", "monochrome", "bw":
		return ModeMono, true
	default:
		return ModeQuad, false
	}
}

type LayoutMode int

const (
	LayoutAuto LayoutMode = iota
	LayoutSide
	LayoutBottom
	layoutCount
)

func (l LayoutMode) String() string {
	switch l {
	case LayoutSide:
		return "side"
	case LayoutBottom:
		return "bottom"
	default:
		return "auto"
	}
}

func ParseLayoutMode(s string) (LayoutMode, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "auto", "":
		return LayoutAuto, true
	case "side", "split", "right":
		return LayoutSide, true
	case "bottom", "stack", "vertical":
		return LayoutBottom, true
	default:
		return LayoutAuto, false
	}
}

type FXMode int

const (
	FXRipple FXMode = iota
	FXFlow
	FXContours
	FXAccent
	FXRelief
	FXSwirl
	FXWave
	FXKaleido
	FXGlitch
	FXShatter
	FXPixelate
	FXChroma
	FXShimmer
	FXPulse
	FXScanline
	FXStill
	fxCount
)

func (f FXMode) String() string {
	switch f {
	case FXRipple:
		return "ripple"
	case FXFlow:
		return "flow"
	case FXContours:
		return "contours"
	case FXAccent:
		return "accent"
	case FXRelief:
		return "relief"
	case FXSwirl:
		return "swirl"
	case FXWave:
		return "wave"
	case FXKaleido:
		return "kaleido"
	case FXGlitch:
		return "glitch"
	case FXShatter:
		return "shatter"
	case FXPixelate:
		return "pixelate"
	case FXChroma:
		return "chroma"
	case FXShimmer:
		return "shimmer"
	case FXPulse:
		return "pulse"
	case FXScanline:
		return "scanline"
	case FXStill:
		return "still"
	default:
		return "ripple"
	}
}

func ParseFXMode(s string) (FXMode, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "ripple", "circle", "ring", "rings":
		return FXRipple, true
	case "flow", "flow-field", "stream", "paint":
		return FXFlow, true
	case "contours", "edges", "ridge", "ridges", "neon-edges":
		return FXContours, true
	case "accent", "mask", "hue", "selective", "highlight":
		return FXAccent, true
	case "relief", "depth", "parallax", "3d":
		return FXRelief, true
	case "swirl", "vortex", "spiral", "whirl", "twist":
		return FXSwirl, true
	case "wave", "waves", "liquid", "silk", "ocean":
		return FXWave, true
	case "kaleido", "kaleidoscope", "mirror", "radial":
		return FXKaleido, true
	case "glitch", "vhs", "tear", "slice":
		return FXGlitch, true
	case "shatter", "tile", "tiles", "grid":
		return FXShatter, true
	case "pixelate", "mosaic", "pixel", "blocks":
		return FXPixelate, true
	case "chroma", "rgb", "prism":
		return FXChroma, true
	case "shimmer", "aurora", "glow":
		return FXShimmer, true
	case "pulse", "beat", "zoom":
		return FXPulse, true
	case "scanline", "crt":
		return FXScanline, true
	case "still", "none", "off":
		return FXStill, true
	default:
		return FXRipple, false
	}
}

type SpectrumMode int

const (
	SpecBars SpectrumMode = iota
	SpecMirror
	SpecWave
	SpecOff
	specCount
)

func (s SpectrumMode) String() string {
	switch s {
	case SpecBars:
		return "bars"
	case SpecMirror:
		return "mirror"
	case SpecWave:
		return "wave"
	case SpecOff:
		return "off"
	default:
		return "bars"
	}
}

func ParseSpectrumMode(s string) (SpectrumMode, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "bars", "bar", "eq":
		return SpecBars, true
	case "mirror", "sym", "symmetric":
		return SpecMirror, true
	case "wave", "mini":
		return SpecWave, true
	case "off", "none":
		return SpecOff, true
	default:
		return SpecBars, false
	}
}

type ColorTheme int

const (
	ThemeCover ColorTheme = iota
	ThemeVivid
	ThemeSynthwave
	ThemeEmerald
	ThemeAmber
	themeCount
)

func (c ColorTheme) String() string {
	switch c {
	case ThemeCover:
		return "cover"
	case ThemeVivid:
		return "vivid"
	case ThemeSynthwave:
		return "synthwave"
	case ThemeEmerald:
		return "emerald"
	case ThemeAmber:
		return "amber"
	default:
		return "cover"
	}
}

type RenderConfig struct {
	Mode       RenderMode
	Layout     LayoutMode
	FX         FXMode
	FXStrength float32 // effect intensity multiplier (default 1.0)
	Spectrum   SpectrumMode
	Theme      ColorTheme
	Fill       bool
	ShowHUD    bool
	Contrast   float32
	Saturation float32
	Gamma      float32
	CellAspect float64
	TermPxW    int // optional pixel width reported by TIOCGWINSZ
	TermPxH    int // optional pixel height reported by TIOCGWINSZ
	Ramp       string
	Notice     string
}

const (
	DefaultASCIIRamp = " .'`^\",:;Il!i><~+_-?][}{1)(|/tfjrxnuvczXYUJCLQ0OZmwqpdbkhao*#MW&8%B@$"
	SimpleASCIIRamp  = " .:-=+*#%@"
)

var barBlocks = []rune{' ', '▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

// Unicode 2x2 quadrant glyphs indexed by bitmask (bit0=TL, bit1=TR, bit2=BL, bit3=BR).
var quadGlyphs = [16]rune{
	' ', '▘', '▝', '▀',
	'▖', '▌', '▞', '▛',
	'▗', '▚', '▐', '▜',
	'▄', '▙', '▟', '█',
}

// 4x4 Bayer threshold matrix normalized in [0, 1) for crisp flicker-free braille dithering.
var bayer4 = [4][4]float32{
	{0.0 / 16.0, 8.0 / 16.0, 2.0 / 16.0, 10.0 / 16.0},
	{12.0 / 16.0, 4.0 / 16.0, 14.0 / 16.0, 6.0 / 16.0},
	{3.0 / 16.0, 11.0 / 16.0, 1.0 / 16.0, 9.0 / 16.0},
	{15.0 / 16.0, 7.0 / 16.0, 13.0 / 16.0, 5.0 / 16.0},
}

// Braille dot bitmasks indexed by [dy][dx] for dx in 0..1, dy in 0..3.
var brailleBits = [4][2]rune{
	{0x01, 0x08},
	{0x02, 0x10},
	{0x04, 0x20},
	{0x40, 0x80},
}

type rgb8 struct {
	r, g, b uint8
}

// Renderer caches resampled cover buffers at cell/subpixel/HD resolution and renders frames fast.
type Renderer struct {
	Cover *CoverImage

	lastCols   int
	lastRows   int
	lastMode   RenderMode
	lastLayout LayoutMode
	lastFill   bool
	lastSpec   SpectrumMode
	lastHUD    bool
	lastPxW    int
	lastPxH    int

	useSide    bool
	artCols    int
	artRows    int
	offsetX    int
	offsetY    int
	panelX     int
	panelW     int
	specRows   int
	hudRows    int
	hdW        int
	hdH        int
	focalCropX float32
	focalCropY float32
	fb         *FrameBuffer

	wasHD  bool
	hdImg  *image.RGBA
	hdEnc  png.Encoder
	pngBuf bytes.Buffer
	b64Buf []byte
	buf    bytes.Buffer
	num    [24]byte
}

func NewRenderer(cover *CoverImage) *Renderer {
	return &Renderer{
		Cover: cover,
		hdEnc: png.Encoder{CompressionLevel: png.BestSpeed},
	}
}

func (r *Renderer) Invalidate() {
	r.lastCols = -1
	r.lastRows = -1
}

// SubpixelScale returns sampling multiplier (sx, sy) per terminal cell for text-based modes.
func (m RenderMode) SubpixelScale() (int, int) {
	switch m {
	case ModeQuad:
		return 2, 2
	case ModeHalfBlock:
		return 1, 2
	case ModeBraille:
		return 2, 4
	default:
		return 1, 1
	}
}

func (r *Renderer) ensureLayout(cols, rows int, cfg RenderConfig) {
	if cols < 10 {
		cols = 10
	}
	if rows < 6 {
		rows = 6
	}
	if r.fb != nil &&
		cols == r.lastCols &&
		rows == r.lastRows &&
		cfg.Mode == r.lastMode &&
		cfg.Layout == r.lastLayout &&
		cfg.Fill == r.lastFill &&
		cfg.Spectrum == r.lastSpec &&
		cfg.ShowHUD == r.lastHUD &&
		cfg.TermPxW == r.lastPxW &&
		cfg.TermPxH == r.lastPxH {
		return
	}

	r.lastCols = cols
	r.lastRows = rows
	r.lastMode = cfg.Mode
	r.lastLayout = cfg.Layout
	r.lastFill = cfg.Fill
	r.lastSpec = cfg.Spectrum
	r.lastHUD = cfg.ShowHUD
	r.lastPxW = cfg.TermPxW
	r.lastPxH = cfg.TermPxH

	// Evaluate whether side-by-side layout gives the cover more room (awesome for square album covers!).
	useSide := false
	sideMinPanel := 26
	sideGap := 2
	sideAvailCols := maxInt(8, cols-sideMinPanel-sideGap)
	_, _, _, _, sideArtW, _ := ComputeViewport(
		r.Cover.SrcW, r.Cover.SrcH,
		sideAvailCols, rows,
		cfg.CellAspect, false,
	)
	switch cfg.Layout {
	case LayoutSide:
		useSide = cols >= 44 && rows >= 10
	case LayoutBottom:
		useSide = false
	default: // LayoutAuto
		// Enable side layout whenever the cover keeps great size and there's comfortable room for the panel.
		if !cfg.Fill && rows >= 12 && cols >= sideArtW+sideGap+sideMinPanel {
			useSide = true
		}
	}
	r.useSide = useSide

	var cropX, cropY, cropW, cropH int
	if useSide {
		r.hudRows = 0
		r.specRows = 0
		availRows := rows
		maxArtCols := maxInt(10, cols-sideGap-sideMinPanel)
		// Slightly bias cover left with clean breathing room for the right dashboard.
		cropX, cropY, cropW, cropH, r.artCols, r.artRows = ComputeViewport(
			r.Cover.SrcW, r.Cover.SrcH,
			maxArtCols, availRows,
			cfg.CellAspect, cfg.Fill,
		)
		totalW := r.artCols + sideGap + minInt(maxInt(sideMinPanel, cols-r.artCols-sideGap), 56)
		leftPad := maxInt(0, (cols-totalW)/2)
		r.offsetX = leftPad
		r.offsetY = (availRows - r.artRows) / 2
		r.panelX = leftPad + r.artCols + sideGap
		r.panelW = maxInt(12, cols-r.panelX-leftPad)
		if r.panelW > 56 {
			r.panelW = 56
		}
		if r.panelX+r.panelW > cols {
			r.panelW = maxInt(8, cols-r.panelX)
		}
	} else {
		hudRows := 0
		if cfg.ShowHUD && rows >= 8 {
			hudRows = 1
		}
		specRows := 0
		switch cfg.Spectrum {
		case SpecBars, SpecMirror:
			specRows = clampInt(rows/9, 3, 5)
		case SpecWave:
			specRows = 1
		case SpecOff:
			specRows = 0
		}
		if rows-hudRows-specRows < 4 {
			specRows = maxInt(0, rows-hudRows-4)
		}
		r.hudRows = hudRows
		r.specRows = specRows

		availRows := maxInt(1, rows-hudRows-specRows)
		cropX, cropY, cropW, cropH, r.artCols, r.artRows = ComputeViewport(
			r.Cover.SrcW, r.Cover.SrcH,
			cols, availRows,
			cfg.CellAspect, cfg.Fill,
		)
		r.offsetX = (cols - r.artCols) / 2
		r.offsetY = (availRows - r.artRows) / 2
		r.panelX = 0
		r.panelW = 0
	}

	// Project cover focal point into cropped viewport coordinates.
	fx := (r.Cover.FocalX*float32(r.Cover.SrcW) - float32(cropX)) / float32(maxInt(1, cropW))
	fy := (r.Cover.FocalY*float32(r.Cover.SrcH) - float32(cropY)) / float32(maxInt(1, cropH))
	r.focalCropX = clamp01(fx)
	r.focalCropY = clamp01(fy)

	if cfg.Mode == ModeHD {
		// Size HD pixel buffer cleanly to actual terminal cell pixels when reported, capped for smooth streaming.
		pw, ph := 0, 0
		if cfg.TermPxW > 0 && cfg.TermPxH > 0 {
			pw = (cfg.TermPxW * r.artCols) / cols
			ph = (cfg.TermPxH * r.artRows) / rows
		}
		if pw <= 0 || ph <= 0 {
			pw = r.artCols * 9
			ph = r.artRows * 18
		}
		const maxDim = 420
		if pw > maxDim || ph > maxDim {
			if pw >= ph {
				ph = maxInt(1, (ph*maxDim)/pw)
				pw = maxDim
			} else {
				pw = maxInt(1, (pw*maxDim)/ph)
				ph = maxDim
			}
		}
		pw = clampInt(pw, 64, maxDim)
		ph = clampInt(ph, 64, maxDim)
		r.hdW = pw
		r.hdH = ph
		r.fb = r.Cover.Resample(cropX, cropY, cropW, cropH, pw, ph)
		if r.hdImg == nil || r.hdImg.Bounds().Dx() != pw || r.hdImg.Bounds().Dy() != ph {
			r.hdImg = image.NewRGBA(image.Rect(0, 0, pw, ph))
		}
		return
	}

	sx, sy := cfg.Mode.SubpixelScale()
	r.fb = r.Cover.Resample(cropX, cropY, cropW, cropH, r.artCols*sx, r.artRows*sy)
}

// RenderHDFrame encodes the animated HD RGBA image frame (used directly by Kitty mode and tests/previews).
func (r *Renderer) RenderHDFrame(cols, rows int, t float64, audio AudioState, cfg RenderConfig) *image.RGBA {
	cfg.Mode = ModeHD
	r.ensureLayout(cols, rows, cfg)
	w, h := r.hdW, r.hdH
	if r.hdImg == nil || r.hdImg.Bounds().Dx() != w || r.hdImg.Bounds().Dy() != h {
		r.hdImg = image.NewRGBA(image.Rect(0, 0, w, h))
	}
	pix := r.hdImg.Pix
	stride := r.hdImg.Stride
	for y := 0; y < h; y++ {
		v := (float32(y) + 0.5) / float32(h)
		rowOff := y * stride
		for x := 0; x < w; x++ {
			u := (float32(x) + 0.5) / float32(w)
			c, _, _, _, _ := r.sampleFX(u, v, t, audio, cfg)
			off := rowOff + x*4
			pix[off] = u8(c.R)
			pix[off+1] = u8(c.G)
			pix[off+2] = u8(c.B)
			pix[off+3] = 255
		}
	}
	return r.hdImg
}

// Render generates a complete ANSI frame (or Kitty graphics + ANSI panel frame in hd mode).
func (r *Renderer) Render(cols, rows int, t float64, audio AudioState, cfg RenderConfig, interactive bool) []byte {
	r.ensureLayout(cols, rows, cfg)
	r.buf.Reset()

	prevHD := r.wasHD
	if interactive {
		r.buf.WriteString("\x1b[?2026h\x1b[0m")
		if prevHD && cfg.Mode != ModeHD {
			// Clear previous Kitty image immediately when switching to a text renderer.
			r.buf.WriteString("\x1b_Ga=d,d=A,q=2\x1b\\")
		}
	}
	r.wasHD = cfg.Mode == ModeHD && interactive

	ramp := cfg.Ramp
	if ramp == "" {
		ramp = DefaultASCIIRamp
	}
	rampRunes := []rune(ramp)

	if cfg.Mode == ModeHD && interactive {
		if !prevHD {
			// Freshly entered HD mode: clear old text characters once behind the image.
			for row := 0; row < rows; row++ {
				r.moveCursor(row+1, 1)
				r.buf.WriteString("\x1b[0m\x1b[K")
			}
		}
		img := r.RenderHDFrame(cols, rows, t, audio, cfg)
		r.writeKittyImage(img, r.offsetX+1, r.offsetY+1, r.artCols, r.artRows)
		r.wasHD = true
		if r.useSide {
			r.renderSidePanel(rows, audio, cfg)
		} else {
			availRows := maxInt(1, rows-r.hudRows-r.specRows)
			if r.specRows > 0 {
				r.renderSpectrum(availRows, cols, audio, cfg, true)
			}
			if r.hudRows > 0 {
				r.moveCursor(rows, 1)
				r.renderHUD(cols, audio, cfg)
				r.buf.WriteString("\x1b[0m\x1b[K")
			}
		}
		r.buf.WriteString("\x1b[?2026l")
		return r.buf.Bytes()
	}

	// Non-interactive HD fallback renders crisp quadrants so stdout stays readable text.
	effectiveMode := cfg.Mode
	if effectiveMode == ModeHD {
		effectiveMode = ModeQuad
	}

	if r.useSide {
		for row := 0; row < rows; row++ {
			if interactive {
				r.moveCursor(row+1, 1)
			}
			artRow := row - r.offsetY
			if artRow >= 0 && artRow < r.artRows {
				r.writePad(r.offsetX)
				r.renderCoverRow(effectiveMode, artRow, rampRunes, t, audio, cfg)
				r.buf.WriteString("\x1b[0m")
				if !interactive {
					// Append right-side panel lines inline for static/piped previews!
					gap := r.panelX - (r.offsetX + r.artCols)
					r.writePad(gap)
					r.renderSidePanelRow(row, rows, audio, cfg)
				}
			} else if !interactive {
				r.writePad(r.panelX)
				r.renderSidePanelRow(row, rows, audio, cfg)
			}
			if interactive {
				r.buf.WriteString("\x1b[0m\x1b[K")
			} else {
				r.buf.WriteString("\x1b[0m\n")
			}
		}
		if interactive {
			r.renderSidePanel(rows, audio, cfg)
		}
	} else {
		availRows := maxInt(1, rows-r.hudRows-r.specRows)
		for row := 0; row < availRows; row++ {
			if interactive {
				r.moveCursor(row+1, 1)
			}
			artRow := row - r.offsetY
			if artRow < 0 || artRow >= r.artRows {
				if interactive {
					r.buf.WriteString("\x1b[0m\x1b[K")
				} else {
					r.buf.WriteByte('\n')
				}
				continue
			}
			if r.offsetX > 0 {
				r.buf.WriteString("\x1b[0m")
				r.writePad(r.offsetX)
			}
			r.renderCoverRow(effectiveMode, artRow, rampRunes, t, audio, cfg)
			if interactive {
				r.buf.WriteString("\x1b[0m\x1b[K")
			} else {
				r.buf.WriteString("\x1b[0m\n")
			}
		}
		if r.specRows > 0 {
			r.renderSpectrum(availRows, cols, audio, cfg, interactive)
		}
		if r.hudRows > 0 {
			if interactive {
				r.moveCursor(rows, 1)
			}
			r.renderHUD(cols, audio, cfg)
			if interactive {
				r.buf.WriteString("\x1b[0m\x1b[K")
			} else {
				r.buf.WriteString("\x1b[0m\n")
			}
		}
	}

	if interactive {
		r.buf.WriteString("\x1b[?2026l")
	}
	return r.buf.Bytes()
}

func (r *Renderer) renderCoverRow(mode RenderMode, artRow int, rampRunes []rune, t float64, audio AudioState, cfg RenderConfig) {
	switch mode {
	case ModeQuad:
		r.renderQuadRow(artRow, t, audio, cfg)
	case ModeBraille:
		r.renderBrailleRow(artRow, t, audio, cfg)
	case ModeHalfBlock:
		r.renderHalfBlockRow(artRow, t, audio, cfg)
	case ModeColorASCII:
		r.renderASCIIRow(artRow, rampRunes, t, audio, cfg, true, false)
	case ModeFlowASCII:
		r.renderASCIIRow(artRow, rampRunes, t, audio, cfg, true, true)
	case ModeMono:
		r.renderASCIIRow(artRow, rampRunes, t, audio, cfg, false, false)
	}
}

// writeKittyImage encodes img as PNG (BestSpeed) and emits 4096-byte base64 chunks using image ID 1,
// replacing the previous frame in-place with zero flicker.
func (r *Renderer) writeKittyImage(img *image.RGBA, col, row, cellCols, cellRows int) {
	r.pngBuf.Reset()
	if err := r.hdEnc.Encode(&r.pngBuf, img); err != nil {
		return
	}
	raw := r.pngBuf.Bytes()
	encLen := base64.StdEncoding.EncodedLen(len(raw))
	if cap(r.b64Buf) < encLen {
		r.b64Buf = make([]byte, encLen)
	} else {
		r.b64Buf = r.b64Buf[:encLen]
	}
	base64.StdEncoding.Encode(r.b64Buf, raw)

	r.moveCursor(row, col)
	const chunk = 4096
	for off := 0; off < encLen; off += chunk {
		end := off + chunk
		more := 1
		if end >= encLen {
			end = encLen
			more = 0
		}
		if off == 0 {
			r.buf.WriteString("\x1b_Ga=T,f=100,t=d,i=1,p=1,q=2,C=1,c=")
			r.buf.Write(strconv.AppendInt(r.num[:0], int64(cellCols), 10))
			r.buf.WriteString(",r=")
			r.buf.Write(strconv.AppendInt(r.num[:0], int64(cellRows), 10))
			r.buf.WriteString(",m=")
			r.buf.Write(strconv.AppendInt(r.num[:0], int64(more), 10))
			r.buf.WriteByte(';')
		} else {
			r.buf.WriteString("\x1b_Gm=")
			r.buf.Write(strconv.AppendInt(r.num[:0], int64(more), 10))
			r.buf.WriteByte(';')
		}
		r.buf.Write(r.b64Buf[off:end])
		r.buf.WriteString("\x1b\\")
	}
}

// sampleFX evaluates color + luminance + optional edge gradient at normalized coords (u, v) in [0, 1]
// after applying the active FX distortion/animation.
func (r *Renderer) sampleFX(u, v float32, t float64, audio AudioState, cfg RenderConfig) (c RGB, lum float32, gx, gy, mag float32) {
	fb := r.fb
	su, sv := u, v
	fx := cfg.FX
	str := cfg.FXStrength
	if str <= 0 {
		str = 1.0
	}
	bass := audio.Bass
	beat := audio.Beat
	mid := audio.Mid
	treb := audio.Treble

	screenAspect := float32((float64(r.artCols) * cfg.CellAspect) / float64(maxInt(1, r.artRows)))
	dx := (u - r.focalCropX) * screenAspect
	dy := v - r.focalCropY
	dist := float32(math.Sqrt(float64(dx*dx + dy*dy)))
	glow := float32(0)
	var tint RGB
	var seam float32 = 1.0
	useMirror := false
	chromaSplit := float32(0)
	chromaDirX, chromaDirY := float32(1.0), float32(0.0)
	crtDark := float32(1.0)
	reliefCamX, reliefCamY := float32(0), float32(0)

	switch fx {
	case FXRipple:
		wave := float32(math.Sin(float64(dist*26.0) - t*4.2))
		falloff := float32(math.Exp(float64(-dist * 1.15)))
		amp := (0.005 + 0.012*bass + 0.008*beat) * falloff * str
		if dist > 1e-4 {
			nx := dx / dist
			ny := dy / dist
			su -= (nx / screenAspect) * wave * amp
			sv -= ny * wave * amp
		}
		glow = ((wave*0.5+0.5)*falloff*(0.07+0.13*beat+0.08*bass) - 0.03*falloff) * str

	case FXFlow:
		// Smoothly advect pixels along the cover's extracted edge-tangent vector field.
		useMirror = true
		flowX, flowY, _, depth := sampleAnalysis(fb, u, v)
		flowMag := clamp01(float32(math.Sqrt(float64(flowX*flowX + flowY*flowY))))
		wave1 := float32(math.Sin(t*1.85 + float64(dist*8.0+depth*2.2)))
		wave2 := float32(math.Cos(t*2.9 - float64(u*6.5-v*5.2)))
		phase := 0.65*wave1 + 0.35*wave2
		step := (0.032 + 0.044*bass + 0.030*beat) * phase * str
		// Midpoint sample keeps curved contours flowing silkily instead of shearing linearly.
		mx := mirror01(u - (flowX/screenAspect)*step*0.5)
		my := mirror01(v - flowY*step*0.5)
		mfx, mfy, _, _ := sampleAnalysis(fb, mx, my)
		mMag := clamp01(float32(math.Sqrt(float64(mfx*mfx + mfy*mfy))))
		if mMag > 0.05 {
			flowX = 0.45*flowX + 0.55*mfx
			flowY = 0.45*flowY + 0.55*mfy
			flowMag = 0.45*flowMag + 0.55*mMag
		}
		su = u - (flowX/screenAspect)*step
		sv = v - flowY*step
		crest := wave1*0.5 + 0.5
		glow = flowMag * crest * (0.05 + 0.08*mid + 0.07*beat) * str
		tintMix := flowMag * crest * (0.08 + 0.12*beat) * str
		pal := r.paletteGradient(clamp01(0.5+0.5*wave2), 0.85)
		tint.R = pal.R * tintMix
		tint.G = pal.G * tintMix
		tint.B = pal.B * tintMix

	case FXContours:
		// Anchor geometry so extracted edge contours stay razor sharp; lighting happens post-sample.

	case FXAccent:
		// Selective vivid accent highlight, hue-shift, and bloom happen post-sample using FrameBuffer.Accent.

	case FXRelief:
		// Treat smoothed pseudo-depth heightmap as parallax relief driven by an orbiting camera tilt.
		useMirror = true
		camX := float32(math.Cos(t*0.95))*0.75 + float32(math.Sin(t*0.43))*0.25
		camY := float32(math.Sin(t*0.72))*0.65 + float32(math.Cos(t*0.31))*0.20
		pAmp := (0.026 + 0.030*bass + 0.026*beat) * str
		_, _, _, d0 := sampleAnalysis(fb, u, v)
		h0 := d0 - 0.35
		u1 := mirror01(u - (camX/screenAspect)*h0*pAmp*0.55)
		v1 := mirror01(v - camY*h0*pAmp*0.55)
		_, _, _, d1 := sampleAnalysis(fb, u1, v1)
		h := 0.35*h0 + 0.65*(d1-0.35)
		su = u - (camX/screenAspect)*h*pAmp
		sv = v - camY*h*pAmp
		punch := float32(1.0) - (0.035*bass+0.045*beat)*(0.4+0.6*d1)*str
		su = r.focalCropX + (su-r.focalCropX)*punch
		sv = r.focalCropY + (sv-r.focalCropY)*punch
		reliefCamX = camX
		reliefCamY = camY

	case FXSwirl:
		// Oscillating psychedelic whirlpool twist centered between image center and focal point.
		useMirror = true
		cx := 0.5 + (r.focalCropX-0.5)*0.35
		cy := 0.5 + (r.focalCropY-0.5)*0.35
		sdx := (u - cx) * screenAspect
		sdy := v - cy
		sdist := float32(math.Sqrt(float64(sdx*sdx + sdy*sdy)))
		angle := math.Atan2(float64(sdy), float64(sdx))
		falloff := math.Exp(float64(-sdist * 2.15))
		twist := falloff * (1.25*math.Sin(t*1.15) + 0.65*float64(bass) + 0.45*float64(beat)) * float64(str)
		newAngle := angle + twist
		pull := 1.0 - float32(falloff)*0.07*beat*str
		rad := sdist * pull
		su = cx + (rad*float32(math.Cos(newAngle)))/screenAspect
		sv = cy + rad*float32(math.Sin(newAngle))
		glow = float32(falloff) * (0.06 + 0.14*beat + 0.08*bass) * str

	case FXWave:
		// Full-frame flowing silk/ocean waves across both axes (no round circle center).
		useMirror = true
		amp := (0.014 + 0.024*bass + 0.016*beat) * str
		wx := float32(math.Sin(float64(v*11.0) - t*3.6))
		wy := float32(math.Cos(float64(u*9.0) - t*2.7))
		su = u + wx*amp
		sv = v + wy*amp*0.72
		crest := 0.5*wx + 0.5*wy
		glow = crest * (0.07 + 0.10*mid + 0.07*beat) * str

	case FXKaleido:
		// Rotating 6-fold mirrored radial kaleidoscope centered on image, aimed at the cover's hero focal point.
		useMirror = true
		cdx := (u - 0.5) * screenAspect
		cdy := v - 0.5
		cdist := float32(math.Sqrt(float64(cdx*cdx + cdy*cdy)))
		angle := math.Atan2(float64(cdy), float64(cdx)) + t*0.32*float64(str)
		const sector = math.Pi / 3.0 // 60 degrees -> 6-fold symmetry
		folded := math.Mod(angle, sector)
		if folded < 0 {
			folded += sector
		}
		if folded > sector*0.5 {
			folded = sector - folded
		}
		// Aim wedge center directly along vector from image center toward the focal point so the hero repeats in every petal.
		heroAngle := math.Atan2(float64(r.focalCropY-0.5), float64((r.focalCropX-0.5)*screenAspect))
		sampleAngle := heroAngle + (folded - sector*0.25)
		zoom := float32(0.95 - 0.12*bass - 0.07*beat)
		rad := cdist * zoom
		su = 0.5 + (rad*float32(math.Cos(sampleAngle)))/screenAspect
		sv = 0.5 + rad*float32(math.Sin(sampleAngle))
		glow = (0.05 + 0.12*beat) * float32(math.Exp(float64(-cdist*1.15))) * str

	case FXGlitch:
		// Horizontal VHS slice tears, block jitter, and beat-reactive RGB separation.
		tick := int(math.Floor(t * 13.0))
		band := int(math.Floor(float64(v * 18.0)))
		h1 := hash2(band, tick)
		// More slices activate during beats/bass.
		thresh := float32(0.72 - 0.28*beat - 0.18*bass)
		if h1 > thresh {
			shift := (hash2(band+31, tick)*2.0 - 1.0) * (0.045 + 0.09*beat + 0.04*bass) * str
			su = u + shift
			useMirror = true
			chromaSplit = (0.010 + 0.028*beat + 0.012*bass) * str
			chromaDirX = 1.0 / screenAspect
			chromaDirY = 0.0
			glow = (0.05 + 0.10*beat) * str
		} else if hash2(int(v*54.0), tick+7) > 0.94-0.06*treb {
			// Fine horizontal static tear line.
			glow = 0.16 * str
			su = u + (hash2(band+9, tick)-0.5)*0.02*str
		}
		// Subtle vertical roll snap on strong beat hits.
		if beat > 0.65 && hash2(3, tick) > 0.55 {
			sv = float32(math.Mod(float64(v)+0.04*float64(str), 1.0))
		}

	case FXShatter:
		// Audio-reactive 8x8 tile grid breathing independently with frequency bands.
		const gridN = 8
		tx := clampInt(int(u*gridN), 0, gridN-1)
		ty := clampInt(int(v*gridN), 0, gridN-1)
		lu := u*gridN - float32(tx)
		lv := v*gridN - float32(ty)
		var energy float32 = audio.Energy
		if len(audio.Bands) > 0 {
			bIdx := (tx * len(audio.Bands)) / gridN
			if bIdx >= len(audio.Bands) {
				bIdx = len(audio.Bands) - 1
			}
			energy = audio.Bands[bIdx]
		}
		phase := float32(tx)*0.75 + float32(ty)*1.15
		bobX := float32(math.Sin(t*2.4+float64(phase))) * (0.012 + 0.022*energy) * str
		bobY := float32(math.Cos(t*2.0+float64(phase))) * (0.012 + 0.022*energy) * str
		tileZoom := float32(1.0 + (0.24*energy+0.14*beat)*str)
		su = (float32(tx)+0.5+(lu-0.5)*tileZoom)/gridN + bobX
		sv = (float32(ty)+0.5+(lv-0.5)*tileZoom)/gridN + bobY
		useMirror = true
		// Crisp bevel seam between tiles.
		edgeDist := minFloat(minFloat(lu, 1.0-lu), minFloat(lv, 1.0-lv))
		if edgeDist < 0.08 {
			seam = 0.54 + (edgeDist/0.08)*0.46
		}
		glow = (energy*0.10 + beat*0.06) * str

	case FXPixelate:
		// Dynamic mosaic resolution pulsing cleanly with beat & smooth wave.
		pulse := float32(0.5+0.5*math.Sin(t*1.6))*0.55 + 0.45*beat
		cellsX := float32(42.0 - 28.0*clamp01(pulse*str))
		if cellsX < 8.0 {
			cellsX = 8.0
		}
		cellsY := cellsX / screenAspect
		if cellsY < 6.0 {
			cellsY = 6.0
		}
		su = (float32(math.Floor(float64(u*cellsX))) + 0.5) / cellsX
		sv = (float32(math.Floor(float64(v*cellsY))) + 0.5) / cellsY
		glow = 0.06 * beat * str

	case FXChroma:
		// Stronger radial prismatic RGB split radiating outward from focal point.
		zoom := float32(1.0 - (0.045*bass+0.04*beat)*str)
		su = r.focalCropX + (u-r.focalCropX)*zoom
		sv = r.focalCropY + (v-r.focalCropY)*zoom
		chromaSplit = (0.010 + 0.028*beat + 0.014*bass) * str
		if dist > 1e-4 {
			chromaDirX = dx / dist / screenAspect
			chromaDirY = dy / dist
		} else {
			chromaDirX, chromaDirY = 1.0/screenAspect, 0.25
		}
		glow = 0.06 * beat * str

	case FXShimmer:
		// Vivid traveling iridescent aurora ribbons sweeping diagonally across the cover.
		diag := float32(math.Sin(float64((u*1.1+v*0.7)*13.0) - t*3.4))
		spark := float32(math.Cos(float64((u*0.6-v*1.2)*19.0) + t*2.3))
		amp := (0.14*diag*(0.45+0.75*mid) + 0.08*spark*treb) * str
		glow = amp
		// Iridescent color shift along ribbon crests.
		if amp > 0 {
			tint.R = amp * (0.45 + 0.35*float32(math.Sin(t*1.4+float64(u*4.0))))
			tint.G = amp * (0.20 + 0.25*float32(math.Sin(t*1.4+float64(u*4.0)+2.1)))
			tint.B = amp * (0.50 + 0.35*float32(math.Sin(t*1.4+float64(u*4.0)+4.2)))
		}
		zoom := float32(1.0 - (0.03*bass+0.02*beat)*str)
		su = r.focalCropX + (u-r.focalCropX)*zoom
		sv = r.focalCropY + (v-r.focalCropY)*zoom

	case FXPulse:
		// Punchy heartbeat zoom + focal spotlight bloom + rhythmic vignette.
		zoom := float32(1.0 - (0.11*bass+0.09*beat)*str)
		su = r.focalCropX + (u-r.focalCropX)*zoom
		sv = r.focalCropY + (v-r.focalCropY)*zoom
		spotlight := float32(math.Exp(float64(-dist * dist * 1.9)))
		glow = ((0.10+0.28*beat+0.12*bass)*spotlight - 0.14*(1.0-spotlight)*bass) * str

	case FXScanline:
		// Subtle CRT barrel curvature + bright rolling phosphor sweep + crisp scanlines.
		cx := u - 0.5
		cy := v - 0.5
		r2 := cx*cx + cy*cy
		curve := float32(1.0) + r2*0.26*str
		su = 0.5 + cx*curve + float32(math.Sin(float64(v*54.0)-t*8.5))*0.004*(0.35+bass)*str
		sv = 0.5 + cy*curve
		if su < 0 || su > 1 || sv < 0 || sv > 1 {
			crtDark = 0.12
		}
		barPos := float32(math.Mod(t*0.36, 1.2) - 0.1)
		bar := float32(math.Exp(-math.Pow(float64(v-barPos), 2) * 28.0))
		glow = bar * (0.20 + 0.18*mid) * str
	}

	if useMirror {
		su = mirror01(su)
		sv = mirror01(sv)
	}

	c, gx, gy, mag = sampleBilinear(fb, su, sv)

	switch fx {
	case FXContours:
		// Compress Sobel magnitude so subtle ribbons and diagonal streaks stay crisp without blowing out highlights.
		edge := clamp01((float32(math.Sqrt(float64(clamp01(mag)))) - 0.16) / 0.50)
		edge = edge * edge * (3.0 - 2.0*edge)
		dimAmt := clamp01((0.46 + 0.14*bass) * str)
		if dimAmt > 0.72 {
			dimAmt = 0.72
		}
		interior := 1.0 - dimAmt*(1.0-edge)
		c.R *= interior
		c.G *= interior
		c.B *= interior
		angle := float32(math.Atan2(float64(gy), float64(gx)))
		waveA := float32(0.5 + 0.5*math.Sin(float64(u*10.0+v*7.0)-t*4.2+float64(angle*1.2)))
		waveB := float32(0.5 + 0.5*math.Cos(float64(dist*18.0)-t*3.1))
		pulse := 0.35 + 0.65*(0.6*waveA+0.4*waveB)
		palPos := float32(math.Mod(float64(u*0.7+v*0.5)+t*0.18+float64(dist*0.4), 1.0))
		if palPos < 0 {
			palPos += 1.0
		}
		neon := r.paletteGradient(palPos, 0.78+0.45*beat+0.25*treb)
		// Soft-shoulder neon blend keeps vivid hue on bright edges instead of clipping white.
		mixAmt := clamp01(edge * pulse * (0.62 + 0.36*beat + 0.22*mid) * str)
		c.R = clamp01(c.R*(1.0-mixAmt*0.35) + neon.R*mixAmt*(1.0-c.R*0.45))
		c.G = clamp01(c.G*(1.0-mixAmt*0.35) + neon.G*mixAmt*(1.0-c.G*0.45))
		c.B = clamp01(c.B*(1.0-mixAmt*0.35) + neon.B*mixAmt*(1.0-c.B*0.45))

	case FXAccent:
		_, _, mask, _ := sampleAnalysis(fb, su, sv)
		bOff := float32(0.016+0.012*beat) * str
		_, _, mL, _ := sampleAnalysis(fb, su-bOff/screenAspect, sv)
		_, _, mR, _ := sampleAnalysis(fb, su+bOff/screenAspect, sv)
		_, _, mU, _ := sampleAnalysis(fb, su, sv-bOff)
		_, _, mD, _ := sampleAnalysis(fb, su, sv+bOff)
		halo := (mL + mR + mU + mD) * 0.25
		bloom := clamp01(halo - mask*0.35)

		// Sample neighboring accent color so each ribbon keeps its own hue (crimson stays ruby, gold stays gold).
		hR, _, _, _ := sampleBilinear(fb, mirror01(su+bOff/screenAspect), sv)
		hL, _, _, _ := sampleBilinear(fb, mirror01(su-bOff/screenAspect), sv)
		hU, _, _, _ := sampleBilinear(fb, su, mirror01(sv-bOff))
		hD, _, _, _ := sampleBilinear(fb, su, mirror01(sv+bOff))
		mSum := mL + mR + mU + mD
		var localAC RGB
		if mSum > 0.01 {
			localAC = RGB{
				R: (hL.R*mL + hR.R*mR + hU.R*mU + hD.R*mD) / mSum,
				G: (hL.G*mL + hR.G*mR + hU.G*mU + hD.G*mD) / mSum,
				B: (hL.B*mL + hR.B*mR + hU.B*mU + hD.B*mD) / mSum,
			}
		}

		bgFade := clamp01((0.32 + 0.14*bass) * str)
		if bgFade > 0.58 {
			bgFade = 0.58
		}
		bgScale := 1.0 - bgFade*(1.0-mask)
		lumBase := 0.2126*c.R + 0.7152*c.G + 0.0722*c.B
		desat := clamp01((1.0 - mask) * 0.42 * str)
		c.R = (lumBase + (c.R-lumBase)*(1.0-desat)) * bgScale
		c.G = (lumBase + (c.G-lumBase)*(1.0-desat)) * bgScale
		c.B = (lumBase + (c.B-lumBase)*(1.0-desat)) * bgScale

		ac := r.Cover.AccentColor
		if ac.R+ac.G+ac.B < 0.05 {
			ac = r.paletteGradient(0.5, 1.0)
		}
		if mSum > 0.01 {
			ac = RGB{
				R: localAC.R*0.72 + ac.R*0.28,
				G: localAC.G*0.72 + ac.G*0.28,
				B: localAC.B*0.72 + ac.B*0.28,
			}
		}
		if mask > 0.01 {
			hueAmt := float32(0.32*math.Sin(t*2.4+float64(u*3.5+v*2.5))) * mask * (0.55 + 0.65*mid + 0.45*beat) * str
			c = rotateHueRGB(c, hueAmt)
			shimmer := float32(0.5 + 0.5*math.Sin(t*3.8-float64(dist*9.0)))
			lift := mask * (0.30 + 0.52*beat + 0.26*bass + 0.16*shimmer) * str
			c.R = clamp01(c.R*(1.0+lift*0.65) + ac.R*lift*0.14)
			c.G = clamp01(c.G*(1.0+lift*0.65) + ac.G*lift*0.14)
			c.B = clamp01(c.B*(1.0+lift*0.65) + ac.B*lift*0.14)
		}
		if bloom > 0.005 {
			bloomGain := bloom * (0.36 + 0.56*beat + 0.26*bass) * str
			c.R = clamp01(c.R + ac.R*bloomGain)
			c.G = clamp01(c.G + ac.G*bloomGain)
			c.B = clamp01(c.B + ac.B*bloomGain)
		}

	case FXRelief:
		stepU := float32(0.014) / screenAspect
		stepV := float32(0.014)
		_, _, _, dC := sampleAnalysis(fb, su, sv)
		_, _, _, dL := sampleAnalysis(fb, mirror01(su-stepU), sv)
		_, _, _, dR := sampleAnalysis(fb, mirror01(su+stepU), sv)
		_, _, _, dU := sampleAnalysis(fb, su, mirror01(sv-stepV))
		_, _, _, dD := sampleAnalysis(fb, su, mirror01(sv+stepV))
		nx := (dL - dR) * 10.0
		ny := (dU - dD) * 10.0
		nz := float32(1.0)
		invLen := float32(1.0 / math.Sqrt(float64(nx*nx+ny*ny+nz*nz)))
		nx *= invLen
		ny *= invLen
		nz *= invLen
		lx := reliefCamX*0.65 + 0.35
		ly := reliefCamY*0.65 - 0.35
		lz := float32(0.72)
		lInv := float32(1.0 / math.Sqrt(float64(lx*lx+ly*ly+lz*lz)))
		dot := nx*(lx*lInv) + ny*(ly*lInv) + nz*(lz*lInv)
		rim := float32(math.Sqrt(float64(clamp01(1.0 - nz*nz))))
		// Center depth shading around mid-depth so shadows stay deep and highlights keep crisp modeling.
		shade := 0.90 + 0.44*(dC-0.5) + 0.34*(dot-0.72)*str
		if shade < 0.52 {
			shade = 0.52
		}
		rimGlow := rim * (0.11 + 0.17*beat + 0.08*mid) * clamp01(0.4+dot) * str
		c.R = clamp01(c.R*shade + rimGlow*0.85*(1.0-c.R*0.4))
		c.G = clamp01(c.G*shade + rimGlow*0.88*(1.0-c.G*0.4))
		c.B = clamp01(c.B*shade + rimGlow*0.95*(1.0-c.B*0.4))
	}

	if chromaSplit > 0 {
		ru, rv := su-chromaDirX*chromaSplit, sv-chromaDirY*chromaSplit
		bu, bv := su+chromaDirX*chromaSplit, sv+chromaDirY*chromaSplit
		if useMirror {
			ru, rv = mirror01(ru), mirror01(rv)
			bu, bv = mirror01(bu), mirror01(bv)
		}
		cr, _, _, _ := sampleBilinear(fb, ru, rv)
		cb, _, _, _ := sampleBilinear(fb, bu, bv)
		c.R = cr.R
		c.B = cb.B
	}

	if fx == FXScanline {
		scan := float32(0.84 + 0.16*math.Sin(float64(v*float32(r.artRows)*2.0*math.Pi)))
		c.R *= scan * crtDark
		c.G *= scan * crtDark
		c.B *= scan * crtDark
	}

	if seam < 1.0 {
		c.R *= seam
		c.G *= seam
		c.B *= seam
	}

	if glow != 0 {
		scale := 1.0 + glow
		if glow > 0 {
			c.R = clamp01(c.R*scale + glow*0.18 + tint.R)
			c.G = clamp01(c.G*scale + glow*0.18 + tint.G)
			c.B = clamp01(c.B*scale + glow*0.22 + tint.B)
		} else {
			c.R = clamp01(c.R * scale)
			c.G = clamp01(c.G * scale)
			c.B = clamp01(c.B * scale)
		}
	}

	c = r.gradeColor(c, t, cfg)
	lum = 0.2126*c.R + 0.7152*c.G + 0.0722*c.B
	return c, lum, gx, gy, mag
}

// mirror01 reflects normalized coordinates seamlessly back into [0, 1].
func mirror01(v float32) float32 {
	m := math.Mod(float64(v), 2.0)
	if m < 0 {
		m += 2.0
	}
	if m > 1.0 {
		m = 2.0 - m
	}
	return float32(m)
}

// hash2 returns a fast deterministic pseudo-random float32 in [0, 1).
func hash2(a, b int) float32 {
	h := uint32(a)*374761393 + uint32(b)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float32(h&0xFFFF) / 65536.0
}

func minFloat(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

// rotateHueRGB rotates c around the neutral gray axis by radians using Rodrigues' formula.
func rotateHueRGB(c RGB, rad float32) RGB {
	cosA := float32(math.Cos(float64(rad)))
	sinA := float32(math.Sin(float64(rad)))
	const k = float32(0.57735027) // 1/sqrt(3)
	m00 := cosA + (1-cosA)/3
	m01 := (1-cosA)/3 - k*sinA
	m02 := (1-cosA)/3 + k*sinA
	return RGB{
		R: clamp01(c.R*m00 + c.G*m01 + c.B*m02),
		G: clamp01(c.R*m02 + c.G*m00 + c.B*m01),
		B: clamp01(c.R*m01 + c.G*m02 + c.B*m00),
	}
}

func (r *Renderer) gradeColor(c RGB, t float64, cfg RenderConfig) RGB {
	gamma := cfg.Gamma
	if gamma <= 0 {
		gamma = 1.06
	}
	contrast := cfg.Contrast
	if contrast <= 0 {
		contrast = 1.18
	}
	sat := cfg.Saturation
	if sat < 0 {
		sat = 1.32
	}
	if cfg.Theme == ThemeVivid {
		sat *= 1.38
		contrast *= 1.14
	}

	// Keep HD, quad, and halfblock true to the cover's real contrast; apply gentle floor stretch only for glyph/dot modes.
	if (cfg.Mode == ModeColorASCII || cfg.Mode == ModeFlowASCII || cfg.Mode == ModeMono || cfg.Mode == ModeBraille) && r.fb != nil {
		span := r.fb.LumHi - r.fb.LumLo
		if span > 0.25 {
			floor := r.fb.LumLo * 0.35
			ceil := r.fb.LumHi * 1.05
			if ceil > 1.0 {
				ceil = 1.0
			}
			scale := 1.0 / (ceil - floor)
			c.R = clamp01((c.R - floor) * scale)
			c.G = clamp01((c.G - floor) * scale)
			c.B = clamp01((c.B - floor) * scale)
		}
	}

	if gamma != 1.0 {
		c.R = float32(math.Pow(float64(clamp01(c.R)), float64(gamma)))
		c.G = float32(math.Pow(float64(clamp01(c.G)), float64(gamma)))
		c.B = float32(math.Pow(float64(clamp01(c.B)), float64(gamma)))
	}

	c.R = clamp01((c.R-0.5)*contrast + 0.5)
	c.G = clamp01((c.G-0.5)*contrast + 0.5)
	c.B = clamp01((c.B-0.5)*contrast + 0.5)

	l := 0.2126*c.R + 0.7152*c.G + 0.0722*c.B
	c.R = clamp01(l + (c.R-l)*sat)
	c.G = clamp01(l + (c.G-l)*sat)
	c.B = clamp01(l + (c.B-l)*sat)

	switch cfg.Theme {
	case ThemeSynthwave:
		shift := float32(0.5 + 0.5*math.Sin(t*0.8))
		tr := float32(0.98)*shift + float32(0.25)*(1-shift)
		tg := float32(0.22) + float32(0.25)*(1-shift)
		tb := float32(0.95)
		c.R = clamp01(c.R*0.45 + l*tr*0.85)
		c.G = clamp01(c.G*0.45 + l*tg*0.75)
		c.B = clamp01(c.B*0.45 + l*tb*0.90)
	case ThemeEmerald:
		c.R = clamp01(l*0.22 + c.R*0.25)
		c.G = clamp01(l*1.05 + c.G*0.25)
		c.B = clamp01(l*0.30 + c.B*0.20)
	case ThemeAmber:
		c.R = clamp01(l*1.08 + c.R*0.18)
		c.G = clamp01(l*0.76 + c.G*0.15)
		c.B = clamp01(l*0.20 + c.B*0.12)
	}
	return c
}

// renderQuadRow computes the mathematically optimal 2-color Unicode quadrant block (2x2 subpixels per cell)
// by evaluating all 7 distinct non-trivial bipartitions of the 4 subpixel RGB colors.
func (r *Renderer) renderQuadRow(artRow int, t float64, audio AudioState, cfg RenderConfig) {
	cols := r.artCols
	subW := float32(cols * 2)
	subH := float32(r.artRows * 2)
	v0 := (float32(artRow*2) + 0.5) / subH
	v1 := (float32(artRow*2+1) + 0.5) / subH

	var prevFG, prevBG rgb8
	hasPrev := false

	for col := 0; col < cols; col++ {
		u0 := (float32(col*2) + 0.5) / subW
		u1 := (float32(col*2+1) + 0.5) / subW

		var p [4]RGB
		p[0], _, _, _, _ = r.sampleFX(u0, v0, t, audio, cfg) // TL
		p[1], _, _, _, _ = r.sampleFX(u1, v0, t, audio, cfg) // TR
		p[2], _, _, _, _ = r.sampleFX(u0, v1, t, audio, cfg) // BL
		p[3], _, _, _, _ = r.sampleFX(u1, v1, t, audio, cfg) // BR

		bestMask := 0
		bestErr := float32(1e9)
		var bestFG, bestBG RGB

		// Test masks 1..7 (masks 8..14 are exact fg/bg complements).
		for mask := 1; mask <= 7; mask++ {
			var fgSum, bgSum RGB
			var fgCnt, bgCnt float32
			for i := 0; i < 4; i++ {
				if (mask>>i)&1 != 0 {
					fgSum.R += p[i].R
					fgSum.G += p[i].G
					fgSum.B += p[i].B
					fgCnt++
				} else {
					bgSum.R += p[i].R
					bgSum.G += p[i].G
					bgSum.B += p[i].B
					bgCnt++
				}
			}
			fgMean := RGB{fgSum.R / fgCnt, fgSum.G / fgCnt, fgSum.B / fgCnt}
			bgMean := RGB{bgSum.R / bgCnt, bgSum.G / bgCnt, bgSum.B / bgCnt}
			var errSum float32
			for i := 0; i < 4; i++ {
				if (mask>>i)&1 != 0 {
					errSum += dist2(p[i], fgMean)
				} else {
					errSum += dist2(p[i], bgMean)
				}
			}
			if errSum < bestErr {
				bestErr = errSum
				bestMask = mask
				bestFG = fgMean
				bestBG = bgMean
			}
		}

		// Collapse nearly uniform cells to a solid full block for cleaner visuals & fewer escapes.
		meanAll := RGB{
			(p[0].R + p[1].R + p[2].R + p[3].R) * 0.25,
			(p[0].G + p[1].G + p[2].G + p[3].G) * 0.25,
			(p[0].B + p[1].B + p[2].B + p[3].B) * 0.25,
		}
		allErr := dist2(p[0], meanAll) + dist2(p[1], meanAll) + dist2(p[2], meanAll) + dist2(p[3], meanAll)
		var ch rune
		var fg, bg rgb8
		if allErr < 0.008 || bestMask == 0 {
			ch = '█'
			fg = toRGB8(meanAll)
			bg = fg
		} else {
			ch = quadGlyphs[bestMask]
			fg = toRGB8(bestFG)
			bg = toRGB8(bestBG)
		}

		if !hasPrev || fg != prevFG {
			r.writeFG(fg)
			prevFG = fg
		}
		if ch != '█' && (!hasPrev || bg != prevBG) {
			r.writeBG(bg)
			prevBG = bg
		}
		hasPrev = true
		r.buf.WriteRune(ch)
	}
}

func (r *Renderer) renderASCIIRow(artRow int, ramp []rune, t float64, audio AudioState, cfg RenderConfig, colorize, flow bool) {
	cols := r.artCols
	rows := r.artRows
	v := (float32(artRow) + 0.5) / float32(rows)

	var prev rgb8
	hasPrev := false
	rampMax := float32(len(ramp) - 1)
	if !colorize {
		r.buf.WriteString("\x1b[38;2;232;228;242m")
	}

	for col := 0; col < cols; col++ {
		u := (float32(col) + 0.5) / float32(cols)
		c, lum, gx, gy, mag := r.sampleFX(u, v, t, audio, cfg)

		asciiLum := float32(math.Pow(float64(clamp01((lum-0.03)/0.97)), 1.18))
		var ch rune
		if flow && mag > 0.11 && lum > 0.07 {
			tx := -gy * float32(cfg.CellAspect)
			ty := gx
			angle := math.Atan2(float64(ty), float64(tx))
			if angle < 0 {
				angle += math.Pi
			}
			switch {
			case angle < math.Pi/8 || angle >= 7*math.Pi/8:
				if asciiLum > 0.60 {
					ch = '='
				} else {
					ch = '-'
				}
			case angle < 3*math.Pi/8:
				ch = '\\'
			case angle < 5*math.Pi/8:
				if asciiLum > 0.64 {
					ch = 'I'
				} else {
					ch = '|'
				}
			default:
				ch = '/'
			}
			if asciiLum < 0.16 && mag < 0.22 {
				ch = '.'
			}
		} else {
			idx := int(asciiLum*rampMax + 0.5)
			ch = ramp[idx]
		}

		if colorize {
			if ch == ' ' {
				r.buf.WriteByte(' ')
				continue
			}
			boost := float32(1.24)
			cur := toRGB8(RGB{
				R: clamp01(c.R * boost),
				G: clamp01(c.G * boost),
				B: clamp01(c.B * boost),
			})
			if !hasPrev || cur != prev {
				r.writeFG(cur)
				prev = cur
				hasPrev = true
			}
		}
		r.buf.WriteRune(ch)
	}
}

func (r *Renderer) renderHalfBlockRow(artRow int, t float64, audio AudioState, cfg RenderConfig) {
	cols := r.artCols
	rows := r.artRows
	vTop := (float32(artRow*2) + 0.5) / float32(rows*2)
	vBot := (float32(artRow*2+1) + 0.5) / float32(rows*2)

	var prevFG, prevBG rgb8
	hasPrev := false

	for col := 0; col < cols; col++ {
		u := (float32(col) + 0.5) / float32(cols)
		ct, _, _, _, _ := r.sampleFX(u, vTop, t, audio, cfg)
		cb, _, _, _, _ := r.sampleFX(u, vBot, t, audio, cfg)
		fg := toRGB8(ct)
		bg := toRGB8(cb)
		if !hasPrev || fg != prevFG {
			r.writeFG(fg)
			prevFG = fg
		}
		if !hasPrev || bg != prevBG {
			r.writeBG(bg)
			prevBG = bg
		}
		hasPrev = true
		r.buf.WriteRune('▀')
	}
}

func (r *Renderer) renderBrailleRow(artRow int, t float64, audio AudioState, cfg RenderConfig) {
	cols := r.artCols
	subW := float32(cols * 2)
	subH := float32(r.artRows * 4)

	var prev rgb8
	hasPrev := false

	for col := 0; col < cols; col++ {
		var mask rune
		var sr, sg, sb float32
		var onCount float32
		var ar, ag, ab float32

		for dy := 0; dy < 4; dy++ {
			sy := artRow*4 + dy
			v := (float32(sy) + 0.5) / subH
			for dx := 0; dx < 2; dx++ {
				sx := col*2 + dx
				u := (float32(sx) + 0.5) / subW
				c, lum, _, _, _ := r.sampleFX(u, v, t, audio, cfg)
				ar += c.R
				ag += c.G
				ab += c.B

				thresh := bayer4[sy&3][sx&3]*0.64 + 0.12
				if lum > thresh {
					mask |= brailleBits[dy][dx]
					sr += c.R
					sg += c.G
					sb += c.B
					onCount++
				}
			}
		}

		if mask == 0 {
			r.buf.WriteByte(' ')
			continue
		}
		var out RGB
		if onCount > 0 {
			out = RGB{sr / onCount, sg / onCount, sb / onCount}
		} else {
			out = RGB{ar / 8, ag / 8, ab / 8}
		}
		cur := toRGB8(RGB{clamp01(out.R * 1.15), clamp01(out.G * 1.15), clamp01(out.B * 1.15)})
		if !hasPrev || cur != prev {
			r.writeFG(cur)
			prev = cur
			hasPrev = true
		}
		r.buf.WriteRune(0x2800 + mask)
	}
}

func (r *Renderer) renderSidePanel(rows int, audio AudioState, cfg RenderConfig) {
	for row := 0; row < rows; row++ {
		r.moveCursor(row+1, r.panelX+1)
		r.renderSidePanelRow(row, rows, audio, cfg)
		r.buf.WriteString("\x1b[0m\x1b[K")
	}
}

func (r *Renderer) renderSidePanelRow(row, rows int, audio AudioState, cfg RenderConfig) {
	w := r.panelW
	if w < 10 {
		return
	}
	// Vertical layout inside right panel:
	// top pad, title, artist/source, palette swatches, blank, spectrum block, blank, meters, tags, keys.
	top := r.offsetY
	if top < 0 {
		top = 0
	}
	rel := row - top
	accent := r.paletteGradient(0.35, 1.0)
	dim := "\x1b[38;2;145;140;170m"
	bright := "\x1b[38;2;242;238;250m"

	specStart := 5
	footerStart := r.artRows - 4
	if footerStart < specStart+3 {
		footerStart = r.artRows - 3
	}
	specH := footerStart - specStart - 1
	if specH > 12 {
		specH = 12
		specStart = 5 + (footerStart-1-specStart-specH)/2
	}

	switch {
	case rel == 0:
		title := strings.ToUpper(r.Cover.Track.Title)
		if r.Cover.Track.Artist != "" {
			title = strings.ToUpper(r.Cover.Track.Artist)
		}
		r.writeFG(toRGB8(accent))
		r.buf.WriteString(truncateRunes(title, w))

	case rel == 1:
		sub := r.Cover.Track.Title
		if r.Cover.Track.Artist == "" {
			sub = fmt.Sprintf("%dx%d · %s", r.Cover.SrcW, r.Cover.SrcH, audio.SourceName)
		}
		r.buf.WriteString(bright)
		r.buf.WriteString(truncateRunes(sub, w))

	case rel == 2:
		// Palette bar made of solid cover swatches.
		swatches := len(r.Cover.Palette)
		if swatches > 0 {
			sw := maxInt(2, minInt(5, (w-swatches)/swatches))
			for i, c := range r.Cover.Palette {
				r.writeFG(toRGB8(c))
				for k := 0; k < sw; k++ {
					r.buf.WriteRune('━')
				}
				if i < swatches-1 {
					r.buf.WriteByte(' ')
				}
			}
		}

	case rel == 3:
		// Thin divider.
		r.buf.WriteString("\x1b[38;2;64;58;82m")
		for i := 0; i < w; i++ {
			r.buf.WriteRune('─')
		}

	case cfg.Spectrum != SpecOff && specH >= 2 && rel >= specStart && rel < specStart+specH:
		sy := rel - specStart
		r.renderPanelSpectrumRow(sy, specH, w, audio, cfg)

	case rel == footerStart:
		// Bass / Mid / High live meters.
		if audio.Duration > 0 {
			r.writeMeterLine(w, fmt.Sprintf("%s/%s", fmtTime(audio.Progress), fmtTime(audio.Duration)), float32(audio.Progress/audio.Duration), 0.75)
		} else {
			r.writeTripleMeters(w, audio)
		}

	case rel == footerStart+1:
		status := cfg.Notice
		if status == "" {
			status = fmt.Sprintf("[%s] [%s] [%s]", cfg.Mode.String(), cfg.FX.String(), cfg.Theme.String())
			if audio.Paused {
				status += " PAUSED"
			}
		}
		r.writeFG(toRGB8(r.paletteGradient(0.75, 0.95)))
		r.buf.WriteString(truncateRunes(status, w))

	case rel == footerStart+2:
		r.buf.WriteString(dim)
		r.buf.WriteString(truncateRunes("m/1-7:mode e/E:fx a:auto [/]:amt", w))

	case rel == footerStart+3:
		r.buf.WriteString(dim)
		r.buf.WriteString(truncateRunes("s:spec v:layout c:theme q:quit", w))
	}
}

func (r *Renderer) renderPanelSpectrumRow(sy, rows, width int, audio AudioState, cfg RenderConfig) {
	bands := audio.Bands
	peaks := audio.Peaks
	if len(bands) == 0 {
		return
	}
	if cfg.Spectrum == SpecWave {
		if sy == rows/2 {
			for x := 0; x < width; x++ {
				bIdx := (x * len(bands)) / width
				val := clamp01(bands[bIdx])
				r.writeFG(toRGB8(r.paletteGradient(float32(x)/float32(maxInt(1, width-1)), 0.5+0.5*val)))
				r.buf.WriteRune(barBlocks[clampInt(int(val*8.0+0.49), 0, 8)])
			}
		}
		return
	}

	if cfg.Spectrum == SpecMirror {
		midCol := float32(width) / 2.0
		halfSpan := maxInt(1, width/2)
		midRow := float32(rows) / 2.0
		for x := 0; x < width; x++ {
			distFromCenter := float32(math.Abs(float64(float32(x)+0.5-midCol))) / float32(halfSpan)
			bIdx := int(clamp01(distFromCenter) * float32(len(bands)-1))
			val := clamp01(bands[bIdx])
			rowDist := float32(math.Abs(float64(float32(sy)+0.5-midRow))) / midRow
			level := val*1.08 - rowDist
			if level > 0.06 {
				r.writeFG(toRGB8(r.paletteGradient(distFromCenter, 0.35+0.65*val)))
				if sy < rows/2 {
					r.buf.WriteRune(barBlocks[clampInt(int(level*8.5), 1, 8)])
				} else {
					r.buf.WriteRune('█')
				}
			} else if sy == rows/2 {
				r.writeFG(toRGB8(r.paletteGradient(distFromCenter, 0.32)))
				r.buf.WriteRune('─')
			} else {
				r.buf.WriteByte(' ')
			}
		}
		return
	}

	rowBot := float32(rows - 1 - sy)
	var prev rgb8
	hasPrev := false
	for x := 0; x < width; x++ {
		if width >= 22 && x%2 == 1 {
			r.buf.WriteByte(' ')
			continue
		}
		bIdx := (x * len(bands)) / width
		val := clamp01(bands[bIdx]) * float32(rows)
		peak := val
		if bIdx < len(peaks) {
			peak = clamp01(peaks[bIdx]) * float32(rows)
		}
		u := float32(x) / float32(maxInt(1, width-1))
		fill := val - rowBot
		if fill >= 1.0 {
			cur := toRGB8(r.paletteGradient(u, clamp01((rowBot+0.8)/float32(rows))))
			if !hasPrev || cur != prev {
				r.writeFG(cur)
				prev = cur
				hasPrev = true
			}
			r.buf.WriteRune('█')
		} else if fill > 0.06 {
			cur := toRGB8(r.paletteGradient(u, clamp01((rowBot+fill)/float32(rows))))
			if !hasPrev || cur != prev {
				r.writeFG(cur)
				prev = cur
				hasPrev = true
			}
			r.buf.WriteRune(barBlocks[clampInt(int(fill*8.0+0.49), 1, 8)])
		} else if peak >= rowBot && peak < rowBot+1.0 && peak > 0.4 {
			c := r.paletteGradient(u, 1.0)
			cur := toRGB8(RGB{clamp01(c.R*1.2 + 0.15), clamp01(c.G*1.2 + 0.15), clamp01(c.B*1.2 + 0.15)})
			if !hasPrev || cur != prev {
				r.writeFG(cur)
				prev = cur
				hasPrev = true
			}
			r.buf.WriteRune('▔')
		} else if rowBot == 0 {
			cur := toRGB8(scaleRGB(r.paletteGradient(u, 0.25), 0.45))
			if !hasPrev || cur != prev {
				r.writeFG(cur)
				prev = cur
				hasPrev = true
			}
			r.buf.WriteRune('▁')
		} else {
			r.buf.WriteByte(' ')
		}
	}
}

func (r *Renderer) writeTripleMeters(w int, audio AudioState) {
	seg := (w - 4) / 3
	if seg < 4 {
		r.writeMeterLine(w, "LVL", audio.Energy, 0.5)
		return
	}
	parts := []struct {
		lbl string
		val float32
		pos float32
	}{
		{"B", audio.Bass, 0.1},
		{"M", audio.Mid, 0.5},
		{"H", audio.Treble, 0.9},
	}
	for i, p := range parts {
		barW := seg - 2
		if i == 2 {
			// Absorb rounding remainder so the right meter aligns flush with the divider.
			barW = w - 2*seg - 4 - 2
			if barW < seg-2 {
				barW = seg - 2
			}
		}
		filled := clampInt(int(clamp01(p.val)*float32(barW)+0.5), 0, barW)
		r.buf.WriteString("\x1b[38;2;165;160;188m")
		r.buf.WriteString(p.lbl)
		r.buf.WriteByte(' ')
		r.writeFG(toRGB8(r.paletteGradient(p.pos, 0.55+0.45*p.val)))
		for k := 0; k < barW; k++ {
			if k < filled {
				r.buf.WriteRune('━')
			} else {
				r.buf.WriteString("\x1b[38;2;64;58;82m")
				r.buf.WriteRune('━')
			}
		}
		if i < 2 {
			r.buf.WriteString("  ")
		}
	}
}

func (r *Renderer) writeMeterLine(w int, label string, frac, colorPos float32) {
	barW := w - utf8.RuneCountInString(label) - 1
	if barW < 4 {
		r.buf.WriteString(truncateRunes(label, w))
		return
	}
	filled := clampInt(int(clamp01(frac)*float32(barW)+0.5), 0, barW)
	r.buf.WriteString("\x1b[38;2;180;175;200m")
	r.buf.WriteString(label)
	r.buf.WriteByte(' ')
	r.writeFG(toRGB8(r.paletteGradient(colorPos, 1.0)))
	for i := 0; i < barW; i++ {
		if i < filled {
			r.buf.WriteRune('━')
		} else {
			r.buf.WriteString("\x1b[38;2;52;48;68m")
			r.buf.WriteRune('━')
		}
	}
}

func (r *Renderer) renderSpectrum(startRow, cols int, audio AudioState, cfg RenderConfig, interactive bool) {
	rows := r.specRows
	width := r.artCols
	if width < 8 {
		width = cols
	}
	padLeft := (cols - width) / 2
	if padLeft < 0 {
		padLeft = 0
	}

	bands := audio.Bands
	peaks := audio.Peaks
	if len(bands) == 0 {
		return
	}

	switch cfg.Spectrum {
	case SpecWave:
		if interactive {
			r.moveCursor(startRow+1, 1)
		}
		r.writePad(padLeft)
		for x := 0; x < width; x++ {
			bIdx := (x * len(bands)) / width
			val := clamp01(bands[bIdx])
			col := r.paletteGradient(float32(x)/float32(maxInt(1, width-1)), 0.5+0.5*val)
			r.writeFG(toRGB8(col))
			r.buf.WriteRune(barBlocks[clampInt(int(val*8.0+0.49), 0, 8)])
		}
		if interactive {
			r.buf.WriteString("\x1b[0m\x1b[K")
		} else {
			r.buf.WriteString("\x1b[0m\n")
		}

	case SpecMirror:
		midCol := float32(width) / 2.0
		halfSpan := maxInt(1, width/2)
		for sy := 0; sy < rows; sy++ {
			if interactive {
				r.moveCursor(startRow+sy+1, 1)
			}
			r.writePad(padLeft)
			for x := 0; x < width; x++ {
				distFromCenter := float32(math.Abs(float64(float32(x)+0.5-midCol))) / float32(halfSpan)
				bIdx := int(clamp01(distFromCenter) * float32(len(bands)-1))
				val := clamp01(bands[bIdx])
				midRow := float32(rows) / 2.0
				rowDist := float32(math.Abs(float64(float32(sy)+0.5-midRow))) / midRow
				level := val*1.05 - rowDist
				if level > 0.08 {
					r.writeFG(toRGB8(r.paletteGradient(distFromCenter, 0.35+0.65*val)))
					if sy < rows/2 {
						r.buf.WriteRune(barBlocks[clampInt(int(level*8.5), 1, 8)])
					} else {
						r.buf.WriteRune('█')
					}
				} else if sy == rows/2 {
					r.writeFG(toRGB8(r.paletteGradient(distFromCenter, 0.35)))
					r.buf.WriteRune('─')
				} else {
					r.buf.WriteByte(' ')
				}
			}
			if interactive {
				r.buf.WriteString("\x1b[0m\x1b[K")
			} else {
				r.buf.WriteString("\x1b[0m\n")
			}
		}

	default: // SpecBars
		for sy := 0; sy < rows; sy++ {
			if interactive {
				r.moveCursor(startRow+sy+1, 1)
			}
			r.writePad(padLeft)
			rowBot := float32(rows - 1 - sy)
			var prev rgb8
			hasPrev := false
			for x := 0; x < width; x++ {
				if width >= 40 && (x%2 == 1) {
					r.buf.WriteByte(' ')
					continue
				}
				bIdx := (x * len(bands)) / width
				val := clamp01(bands[bIdx]) * float32(rows)
				peak := val
				if bIdx < len(peaks) {
					peak = clamp01(peaks[bIdx]) * float32(rows)
				}
				u := float32(x) / float32(maxInt(1, width-1))
				fill := val - rowBot
				if fill >= 1.0 {
					cur := toRGB8(r.paletteGradient(u, clamp01((rowBot+0.8)/float32(rows))))
					if !hasPrev || cur != prev {
						r.writeFG(cur)
						prev = cur
						hasPrev = true
					}
					r.buf.WriteRune('█')
				} else if fill > 0.06 {
					cur := toRGB8(r.paletteGradient(u, clamp01((rowBot+fill)/float32(rows))))
					if !hasPrev || cur != prev {
						r.writeFG(cur)
						prev = cur
						hasPrev = true
					}
					r.buf.WriteRune(barBlocks[clampInt(int(fill*8.0+0.49), 1, 8)])
				} else if peak >= rowBot && peak < rowBot+1.0 && peak > 0.35 {
					c := r.paletteGradient(u, 1.0)
					cur := toRGB8(RGB{clamp01(c.R*1.2 + 0.15), clamp01(c.G*1.2 + 0.15), clamp01(c.B*1.2 + 0.15)})
					if !hasPrev || cur != prev {
						r.writeFG(cur)
						prev = cur
						hasPrev = true
					}
					r.buf.WriteRune('▔')
				} else if rowBot == 0 {
					cur := toRGB8(scaleRGB(r.paletteGradient(u, 0.25), 0.45))
					if !hasPrev || cur != prev {
						r.writeFG(cur)
						prev = cur
						hasPrev = true
					}
					r.buf.WriteRune('▁')
				} else {
					r.buf.WriteByte(' ')
				}
			}
			if interactive {
				r.buf.WriteString("\x1b[0m\x1b[K")
			} else {
				r.buf.WriteString("\x1b[0m\n")
			}
		}
	}
}

func (r *Renderer) renderHUD(cols int, audio AudioState, cfg RenderConfig) {
	var leftPlain strings.Builder
	var leftANSI strings.Builder

	for i, c := range r.Cover.Palette {
		if i >= 5 {
			break
		}
		leftANSI.WriteString(fmt.Sprintf("\x1b[38;2;%d;%d;%dm●", u8(c.R), u8(c.G), u8(c.B)))
		leftPlain.WriteString("●")
	}
	leftANSI.WriteString("\x1b[0m ")
	leftPlain.WriteString(" ")

	title := r.Cover.Track.Title
	if r.Cover.Track.Artist != "" {
		title = r.Cover.Track.Artist + " — " + title
	}
	if audio.Duration > 0 {
		title += fmt.Sprintf("  %s/%s", fmtTime(audio.Progress), fmtTime(audio.Duration))
	} else if audio.SourceName != "" {
		title += "  [" + audio.SourceName + "]"
	}
	if audio.Paused {
		title += " [PAUSED]"
	}
	if cfg.Notice != "" {
		title = cfg.Notice
	} else if audio.Status != "" {
		title += " · " + audio.Status
	}

	right := fmt.Sprintf("[%s] [%s] [%s]  m:mode e/E:fx a:auto s:spec q:quit",
		cfg.Mode.String(), cfg.FX.String(), cfg.Spectrum.String())

	rightLen := utf8.RuneCountInString(right)
	maxLeft := cols - rightLen - 2
	if maxLeft < 8 {
		right = fmt.Sprintf("[%s·%s] q:quit", cfg.Mode.String(), cfg.FX.String())
		rightLen = utf8.RuneCountInString(right)
		maxLeft = cols - rightLen - 2
	}
	if maxLeft < 4 {
		r.buf.WriteString("\x1b[38;2;200;200;210m")
		r.buf.WriteString(truncateRunes(title, cols))
		return
	}

	swatchLen := utf8.RuneCountInString(leftPlain.String())
	availTitle := maxLeft - swatchLen
	if availTitle < 0 {
		availTitle = 0
	}
	truncTitle := truncateRunes(title, availTitle)

	r.buf.WriteString(leftANSI.String())
	r.buf.WriteString("\x1b[38;2;232;228;242m")
	r.buf.WriteString(truncTitle)

	used := swatchLen + utf8.RuneCountInString(truncTitle)
	gap := cols - used - rightLen
	if gap < 1 {
		gap = 1
	}
	for i := 0; i < gap; i++ {
		r.buf.WriteByte(' ')
	}
	r.buf.WriteString("\x1b[38;2;150;145;172m")
	r.buf.WriteString(right)
}

func (r *Renderer) paletteGradient(u, intensity float32) RGB {
	pal := r.Cover.Palette
	if len(pal) == 0 {
		return RGB{0.75, 0.45, 0.98}
	}
	if len(pal) == 1 {
		return scaleRGB(pal[0], 0.55+0.65*intensity)
	}
	pos := clamp01(u) * float32(len(pal)-1)
	i0 := int(pos)
	i1 := i0 + 1
	if i1 >= len(pal) {
		i1 = len(pal) - 1
	}
	f := pos - float32(i0)
	c := RGB{
		R: pal[i0].R + (pal[i1].R-pal[i0].R)*f,
		G: pal[i0].G + (pal[i1].G-pal[i0].G)*f,
		B: pal[i0].B + (pal[i1].B-pal[i0].B)*f,
	}
	return scaleRGB(c, 0.58+0.68*intensity)
}

func sampleBilinear(fb *FrameBuffer, u, v float32) (RGB, float32, float32, float32) {
	if fb == nil || fb.W == 0 || fb.H == 0 {
		return RGB{}, 0, 0, 0
	}
	fx := clamp01(u) * float32(fb.W-1)
	fy := clamp01(v) * float32(fb.H-1)
	x0 := int(fx)
	y0 := int(fy)
	x1 := x0 + 1
	y1 := y0 + 1
	if x1 >= fb.W {
		x1 = fb.W - 1
	}
	if y1 >= fb.H {
		y1 = fb.H - 1
	}
	tx := fx - float32(x0)
	ty := fy - float32(y0)
	w00 := (1 - tx) * (1 - ty)
	w10 := tx * (1 - ty)
	w01 := (1 - tx) * ty
	w11 := tx * ty

	i00 := y0*fb.W + x0
	i10 := y0*fb.W + x1
	i01 := y1*fb.W + x0
	i11 := y1*fb.W + x1

	c := RGB{
		R: fb.R[i00]*w00 + fb.R[i10]*w10 + fb.R[i01]*w01 + fb.R[i11]*w11,
		G: fb.G[i00]*w00 + fb.G[i10]*w10 + fb.G[i01]*w01 + fb.G[i11]*w11,
		B: fb.B[i00]*w00 + fb.B[i10]*w10 + fb.B[i01]*w01 + fb.B[i11]*w11,
	}
	gx := fb.Gx[i00]*w00 + fb.Gx[i10]*w10 + fb.Gx[i01]*w01 + fb.Gx[i11]*w11
	gy := fb.Gy[i00]*w00 + fb.Gy[i10]*w10 + fb.Gy[i01]*w01 + fb.Gy[i11]*w11
	mag := fb.Mag[i00]*w00 + fb.Mag[i10]*w10 + fb.Mag[i01]*w01 + fb.Mag[i11]*w11
	return c, gx, gy, mag
}

// sampleAnalysis bilinearly interpolates image-extracted tangent flow, vivid accent mask,
// and pseudo-depth heightmap at normalized coords (u, v). Returns zeros safely when a slice
// is missing or does not match fb.W*fb.H.
func sampleAnalysis(fb *FrameBuffer, u, v float32) (flowX, flowY, accent, depth float32) {
	if fb == nil || fb.W == 0 || fb.H == 0 {
		return 0, 0, 0, 0
	}
	n := fb.W * fb.H
	hasFlow := len(fb.FlowX) == n && len(fb.FlowY) == n
	hasAccent := len(fb.Accent) == n
	hasDepth := len(fb.Depth) == n
	if !hasFlow && !hasAccent && !hasDepth {
		return 0, 0, 0, 0
	}
	fx := clamp01(u) * float32(fb.W-1)
	fy := clamp01(v) * float32(fb.H-1)
	x0 := int(fx)
	y0 := int(fy)
	x1 := x0 + 1
	y1 := y0 + 1
	if x1 >= fb.W {
		x1 = fb.W - 1
	}
	if y1 >= fb.H {
		y1 = fb.H - 1
	}
	tx := fx - float32(x0)
	ty := fy - float32(y0)
	w00 := (1 - tx) * (1 - ty)
	w10 := tx * (1 - ty)
	w01 := (1 - tx) * ty
	w11 := tx * ty

	i00 := y0*fb.W + x0
	i10 := y0*fb.W + x1
	i01 := y1*fb.W + x0
	i11 := y1*fb.W + x1

	if hasFlow {
		flowX = fb.FlowX[i00]*w00 + fb.FlowX[i10]*w10 + fb.FlowX[i01]*w01 + fb.FlowX[i11]*w11
		flowY = fb.FlowY[i00]*w00 + fb.FlowY[i10]*w10 + fb.FlowY[i01]*w01 + fb.FlowY[i11]*w11
	}
	if hasAccent {
		accent = fb.Accent[i00]*w00 + fb.Accent[i10]*w10 + fb.Accent[i01]*w01 + fb.Accent[i11]*w11
	}
	if hasDepth {
		depth = fb.Depth[i00]*w00 + fb.Depth[i10]*w10 + fb.Depth[i01]*w01 + fb.Depth[i11]*w11
	}
	return flowX, flowY, accent, depth
}

func (r *Renderer) writeFG(c rgb8) {
	r.buf.WriteString("\x1b[38;2;")
	r.writeByteNum(c.r)
	r.buf.WriteByte(';')
	r.writeByteNum(c.g)
	r.buf.WriteByte(';')
	r.writeByteNum(c.b)
	r.buf.WriteByte('m')
}

func (r *Renderer) writeBG(c rgb8) {
	r.buf.WriteString("\x1b[48;2;")
	r.writeByteNum(c.r)
	r.buf.WriteByte(';')
	r.writeByteNum(c.g)
	r.buf.WriteByte(';')
	r.writeByteNum(c.b)
	r.buf.WriteByte('m')
}

func (r *Renderer) moveCursor(row, col int) {
	r.buf.WriteString("\x1b[")
	r.buf.Write(strconv.AppendInt(r.num[:0], int64(row), 10))
	r.buf.WriteByte(';')
	r.buf.Write(strconv.AppendInt(r.num[:0], int64(col), 10))
	r.buf.WriteByte('H')
}

func (r *Renderer) writeByteNum(v uint8) {
	r.buf.Write(strconv.AppendUint(r.num[:0], uint64(v), 10))
}

func (r *Renderer) writePad(n int) {
	for i := 0; i < n; i++ {
		r.buf.WriteByte(' ')
	}
}

func toRGB8(c RGB) rgb8 {
	return rgb8{u8(c.R), u8(c.G), u8(c.B)}
}

func u8(v float32) uint8 {
	x := int(clamp01(v)*255.0 + 0.5)
	if x < 0 {
		return 0
	}
	if x > 255 {
		return 255
	}
	return uint8(x)
}

func scaleRGB(c RGB, s float32) RGB {
	return RGB{clamp01(c.R * s), clamp01(c.G * s), clamp01(c.B * s)}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func fmtTime(sec float64) string {
	s := int(sec)
	if s < 0 {
		s = 0
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

func truncateRunes(s string, max int) string {
	if max <= 0 {
		return ""
	}
	rs := []rune(s)
	if len(rs) <= max {
		return s
	}
	if max <= 1 {
		return "…"
	}
	return string(rs[:max-1]) + "…"
}
