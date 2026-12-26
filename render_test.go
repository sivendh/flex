package main

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func makeTestCover() *CoverImage {
	img := image.NewRGBA(image.Rect(0, 0, 120, 80))
	for y := 0; y < 80; y++ {
		for x := 0; x < 120; x++ {
			dx := float64(x - 80)
			dy := float64(y - 50)
			if dx*dx+dy*dy < 16*16 {
				img.SetRGBA(x, y, color.RGBA{90, 240, 40, 255}) // neon green sphere
			} else if math.Abs(float64(x)-float64(y)*1.2-10) < 3 {
				img.SetRGBA(x, y, color.RGBA{250, 40, 80, 255}) // red streak
			} else {
				stripe := uint8(100 + 100*math.Sin(float64(x+y)*0.5))
				img.SetRGBA(x, y, color.RGBA{stripe / 2, stripe / 3, stripe, 255})
			}
		}
	}
	fx, fy := FindFocalPoint(img)
	return &CoverImage{
		Img:     img,
		SrcW:    120,
		SrcH:    80,
		Palette: ExtractPalette(img, 5),
		FocalX:  fx,
		FocalY:  fy,
		Track:   TrackInfo{Title: "Test Track", Artist: "Test Artist"},
	}
}

func TestComputeViewportFitAndFill(t *testing.T) {
	cx, cy, cw, ch, dw, dh := ComputeViewport(4096, 2731, 100, 30, 0.5, false)
	if cx != 0 || cy != 0 || cw != 4096 || ch != 2731 {
		t.Fatalf("fit mode should not crop, got (%d,%d,%d,%d)", cx, cy, cw, ch)
	}
	if dw > 100 || dh > 30 || dw < 1 || dh < 1 {
		t.Fatalf("fit dimensions out of bounds: %dx%d", dw, dh)
	}
	cx, cy, cw, ch, dw, dh = ComputeViewport(4096, 2731, 100, 30, 0.5, true)
	if dw != 100 || dh != 30 {
		t.Fatalf("fill mode must match terminal size, got %dx%d", dw, dh)
	}
	if cw <= 0 || ch <= 0 || cx < 0 || cy < 0 || cx+cw > 4096 || cy+ch > 2731 {
		t.Fatalf("fill crop out of bounds: (%d,%d,%d,%d)", cx, cy, cw, ch)
	}
}

func TestFFTDetectsSineTone(t *testing.T) {
	buf := make([]complex128, fftSize)
	const freq = 440.0
	for i := 0; i < fftSize; i++ {
		buf[i] = complex(math.Sin(2.0*math.Pi*freq*float64(i)/sampleRate), 0)
	}
	fftInPlace(buf)
	peakBin := 0
	peakMag := 0.0
	for i := 1; i < fftSize/2; i++ {
		mag := math.Hypot(real(buf[i]), imag(buf[i]))
		if mag > peakMag {
			peakMag = mag
			peakBin = i
		}
	}
	gotFreq := float64(peakBin) * sampleRate / fftSize
	if math.Abs(gotFreq-freq) > 50 {
		t.Fatalf("expected peak near %.0f Hz, got %.1f Hz (bin %d)", freq, gotFreq, peakBin)
	}
}

func TestAllModesAndFXRenderNonEmpty(t *testing.T) {
	cover := makeTestCover()
	if len(cover.Palette) != 5 {
		t.Fatalf("expected 5 palette colors, got %d", len(cover.Palette))
	}
	if cover.FocalX < 0.45 || cover.FocalX > 0.85 {
		t.Fatalf("expected focal point near green sphere (~0.67), got (%.2f, %.2f)", cover.FocalX, cover.FocalY)
	}

	r := NewRenderer(cover)
	synth := NewSynthSource(118, 32)
	state := synth.Update(0.75, 0.033, 32)

	for m := RenderMode(0); m < modeCount; m++ {
		for fx := FXMode(0); fx < fxCount; fx++ {
			for sp := SpectrumMode(0); sp < specCount; sp++ {
				cfg := RenderConfig{
					Mode:       m,
					FX:         fx,
					Spectrum:   sp,
					Theme:      ThemeCover,
					ShowHUD:    true,
					Contrast:   1.15,
					Saturation: 1.25,
					Gamma:      0.9,
					CellAspect: 0.5,
				}
				out := r.Render(60, 22, 0.75, state, cfg, false)
				if len(out) == 0 {
					t.Fatalf("empty render for mode=%s fx=%s spec=%s", m, fx, sp)
				}
				if m == ModeMono && strings.Contains(string(out), "\x1b[48;2;") {
					t.Fatalf("mono mode should not emit background color escapes")
				}
			}
		}
	}
}

func TestLoadRealCoverImage(t *testing.T) {
	cover, err := LoadCover("cover.jpg")
	if err != nil {
		t.Skipf("cover image not present: %v", err)
	}
	if cover.SrcW != 1600 || cover.SrcH != 1600 {
		t.Fatalf("unexpected dimensions: %dx%d", cover.SrcW, cover.SrcH)
	}
	if len(cover.Palette) != 5 {
		t.Fatalf("expected 5 palette entries, got %d", len(cover.Palette))
	}
	r := NewRenderer(cover)
	synth := NewSynthSource(118, 40)
	state := synth.Update(0.5, 0.033, 40)

	// Side-by-side layout renders cleanly in quad mode.
	out := r.Render(120, 32, 0.5, state, RenderConfig{
		Mode:       ModeQuad,
		Layout:     LayoutAuto,
		FX:         FXRipple,
		Spectrum:   SpecBars,
		ShowHUD:    true,
		Contrast:   1.18,
		Saturation: 1.32,
		Gamma:      1.06,
		CellAspect: 0.5,
	}, true)
	if !strings.Contains(string(out), "\x1b[?2026h") || !strings.Contains(string(out), "\x1b[?2026l") {
		t.Fatal("interactive frame missing synchronized output markers")
	}

	// Verify every FX produces valid, distinct behavior on the real cover image.
	seen := make(map[string]FXMode)
	for fx := FXMode(0); fx < fxCount; fx++ {
		hdImg := r.RenderHDFrame(120, 32, 0.85, state, RenderConfig{
			Mode:       ModeHD,
			Layout:     LayoutAuto,
			FX:         fx,
			FXStrength: 1.0,
			Spectrum:   SpecBars,
			Contrast:   1.18,
			Saturation: 1.32,
			Gamma:      1.06,
			CellAspect: 0.5,
		})
		if hdImg.Bounds().Dx() < 120 || hdImg.Bounds().Dy() < 120 {
			t.Fatalf("HD frame unexpectedly small for fx=%s: %dx%d", fx, hdImg.Bounds().Dx(), hdImg.Bounds().Dy())
		}
		// Sample a small fingerprint across the image so distinct effects actually differ.
		var fp strings.Builder
		for y := 0; y < hdImg.Bounds().Dy(); y += 24 {
			for x := 0; x < hdImg.Bounds().Dx(); x += 24 {
				c := hdImg.RGBAAt(x, y)
				fp.WriteByte(c.R)
				fp.WriteByte(c.G)
				fp.WriteByte(c.B)
			}
		}
		key := fp.String()
		if prev, dup := seen[key]; dup {
			t.Fatalf("fx=%s produced identical frame to fx=%s", fx, prev)
		}
		seen[key] = fx
	}
}

func TestFXHelpersAndAliases(t *testing.T) {
	if got := mirror01(-0.25); math.Abs(float64(got-0.25)) > 1e-5 {
		t.Fatalf("mirror01(-0.25) = %f, want 0.25", got)
	}
	if got := mirror01(1.3); math.Abs(float64(got-0.7)) > 1e-5 {
		t.Fatalf("mirror01(1.3) = %f, want 0.7", got)
	}
	if got := mirror01(2.2); math.Abs(float64(got-0.2)) > 1e-5 {
		t.Fatalf("mirror01(2.2) = %f, want 0.2", got)
	}
	cases := map[string]FXMode{
		"ripple": FXRipple, "circle": FXRipple,
		"flow": FXFlow, "flow-field": FXFlow, "stream": FXFlow, "paint": FXFlow,
		"contours": FXContours, "edges": FXContours, "ridge": FXContours, "ridges": FXContours, "neon-edges": FXContours,
		"accent": FXAccent, "mask": FXAccent, "hue": FXAccent, "selective": FXAccent, "highlight": FXAccent,
		"relief": FXRelief, "depth": FXRelief, "parallax": FXRelief, "3d": FXRelief,
		"swirl": FXSwirl, "vortex": FXSwirl,
		"wave": FXWave, "liquid": FXWave,
		"kaleido": FXKaleido, "mirror": FXKaleido,
		"glitch": FXGlitch, "vhs": FXGlitch,
		"shatter": FXShatter, "tiles": FXShatter,
		"pixelate": FXPixelate, "mosaic": FXPixelate,
		"chroma": FXChroma, "prism": FXChroma,
		"shimmer": FXShimmer, "aurora": FXShimmer,
		"pulse": FXPulse, "scanline": FXScanline, "still": FXStill,
	}
	for name, want := range cases {
		got, ok := ParseFXMode(name)
		if !ok || got != want {
			t.Fatalf("ParseFXMode(%q) = (%v, %v), want (%v, true)", name, got, ok, want)
		}
	}
	// "auto" is resolved at the CLI layer in main.go via CoverImage.SuggestFXName(), not by ParseFXMode.
	if got, ok := ParseFXMode("auto"); ok || got != FXRipple {
		t.Fatalf("ParseFXMode(%q) = (%v, %v), want (FXRipple, false)", "auto", got, ok)
	}
}

func TestSampleAnalysisNilAndMismatched(t *testing.T) {
	checkZero := func(name string, fb *FrameBuffer) {
		t.Helper()
		fx, fy, ac, dp := sampleAnalysis(fb, 0.5, 0.5)
		if fx != 0 || fy != 0 || ac != 0 || dp != 0 {
			t.Fatalf("%s: sampleAnalysis = (%v, %v, %v, %v), want all 0", name, fx, fy, ac, dp)
		}
	}

	checkZero("nil buffer", nil)
	checkZero("zero dims", &FrameBuffer{W: 0, H: 0})
	checkZero("nil slices", &FrameBuffer{W: 2, H: 2})
	checkZero("short slices", &FrameBuffer{
		W: 2, H: 2,
		FlowX:  make([]float32, 3),
		FlowY:  make([]float32, 4),
		Accent: make([]float32, 2),
		Depth:  make([]float32, 5),
	})
	checkZero("FlowY mismatched", &FrameBuffer{
		W: 2, H: 2,
		FlowX: []float32{1, 1, 1, 1},
		FlowY: []float32{1, 1, 1},
	})

	// Valid subset: only Accent matches W*H, FlowX/FlowY/Depth mismatched -> zeros for invalid maps, interpolated Accent.
	partial := &FrameBuffer{
		W: 2, H: 2,
		FlowX:  []float32{1},
		FlowY:  []float32{1},
		Accent: []float32{0.0, 0.4, 0.6, 1.0},
		Depth:  []float32{1, 2},
	}
	fx, fy, ac, dp := sampleAnalysis(partial, 0.5, 0.5)
	if fx != 0 || fy != 0 || dp != 0 {
		t.Fatalf("partial invalid channels should be 0, got flow=(%v,%v) depth=%v", fx, fy, dp)
	}
	if math.Abs(float64(ac-0.5)) > 1e-5 {
		t.Fatalf("partial accent bilinear center = %v, want 0.5", ac)
	}

	// Full valid 2x2 bilinear interpolation and edge clamping.
	full := &FrameBuffer{
		W: 2, H: 2,
		FlowX:  []float32{-1.0, 1.0, -1.0, 1.0},
		FlowY:  []float32{0.0, 0.0, 0.8, 0.8},
		Accent: []float32{0.2, 0.6, 0.2, 0.6},
		Depth:  []float32{0.0, 0.0, 1.0, 1.0},
	}
	fx, fy, ac, dp = sampleAnalysis(full, 0.25, 0.5)
	if math.Abs(float64(fx-(-0.5))) > 1e-5 || math.Abs(float64(fy-0.4)) > 1e-5 ||
		math.Abs(float64(ac-0.3)) > 1e-5 || math.Abs(float64(dp-0.5)) > 1e-5 {
		t.Fatalf("full bilinear sample got (%v,%v,%v,%v), want (-0.5,0.4,0.3,0.5)", fx, fy, ac, dp)
	}
	fx, fy, ac, dp = sampleAnalysis(full, -2.0, 3.0)
	if math.Abs(float64(fx-(-1.0))) > 1e-5 || math.Abs(float64(fy-0.8)) > 1e-5 ||
		math.Abs(float64(ac-0.2)) > 1e-5 || math.Abs(float64(dp-1.0)) > 1e-5 {
		t.Fatalf("clamped sample got (%v,%v,%v,%v), want (-1.0,0.8,0.2,1.0)", fx, fy, ac, dp)
	}
}

func TestCLIStaticFXAuto(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "flex")
	build := exec.Command("go", "build", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}

	autoCmd := exec.Command(bin, "-static", "-width", "80", "-height", "28", "-mode", "quad", "-fx", "auto")
	autoOut, err := autoCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("flex -fx auto failed: %v\n%s", err, autoOut)
	}
	if len(autoOut) == 0 {
		t.Fatal("flex -fx auto produced empty output")
	}

	cover, err := LoadCover("cover.jpg")
	if err != nil {
		t.Skipf("cover.jpg not present for auto-match check: %v", err)
	}
	wantFX := cover.SuggestFXName()
	if !strings.Contains(string(autoOut), "["+wantFX+"]") {
		t.Fatalf("HUD output for -fx auto missing expected [%s]", wantFX)
	}
	wantCmd := exec.Command(bin, "-static", "-width", "80", "-height", "28", "-mode", "quad", "-fx", wantFX, "cover.jpg")
	wantOut, err := wantCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("flex -fx %s failed: %v\n%s", wantFX, err, wantOut)
	}
	if !bytes.Equal(autoOut, wantOut) {
		t.Fatalf("flex -fx auto output differs from explicit -fx %s", wantFX)
	}
}
