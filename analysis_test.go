package main

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func makeCoverFromImage(img image.Image) *CoverImage {
	b := img.Bounds()
	c := &CoverImage{
		Img:     img,
		SrcW:    b.Dx(),
		SrcH:    b.Dy(),
		Palette: ExtractPalette(img, 5),
	}
	c.populateAnalysis()
	return c
}

func isValidSuggestedFX(name string) bool {
	switch name {
	case "flow", "contours", "accent", "relief", "ripple":
		return true
	default:
		return false
	}
}

func checkFrameBufferInvariants(t *testing.T, fb *FrameBuffer) {
	t.Helper()
	n := fb.W * fb.H
	if len(fb.FlowX) != n || len(fb.FlowY) != n || len(fb.Accent) != n || len(fb.Depth) != n {
		t.Fatalf("slice length mismatch for %dx%d: FlowX=%d FlowY=%d Accent=%d Depth=%d",
			fb.W, fb.H, len(fb.FlowX), len(fb.FlowY), len(fb.Accent), len(fb.Depth))
	}
	for i := 0; i < n; i++ {
		fx, fy, ac, dp := fb.FlowX[i], fb.FlowY[i], fb.Accent[i], fb.Depth[i]
		if math.IsNaN(float64(fx)) || fx < -1.0001 || fx > 1.0001 {
			t.Fatalf("FlowX[%d]=%v out of [-1,1]", i, fx)
		}
		if math.IsNaN(float64(fy)) || fy < -1.0001 || fy > 1.0001 {
			t.Fatalf("FlowY[%d]=%v out of [-1,1]", i, fy)
		}
		if math.IsNaN(float64(ac)) || ac < -0.0001 || ac > 1.0001 {
			t.Fatalf("Accent[%d]=%v out of [0,1]", i, ac)
		}
		if math.IsNaN(float64(dp)) || dp < -0.0001 || dp > 1.0001 {
			t.Fatalf("Depth[%d]=%v out of [0,1]", i, dp)
		}
	}
}

func TestAnalysisFlatImageStaysCalm(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.SetRGBA(x, y, color.RGBA{120, 120, 120, 255})
		}
	}
	c := makeCoverFromImage(img)
	fb := c.Resample(0, 0, 64, 64, 48, 48)
	checkFrameBufferInvariants(t, fb)

	for i := range fb.FlowX {
		if math.Abs(float64(fb.FlowX[i])) > 1e-4 || math.Abs(float64(fb.FlowY[i])) > 1e-4 {
			t.Fatalf("expected zero flow on flat image, got (%f, %f) at %d", fb.FlowX[i], fb.FlowY[i], i)
		}
	}
	if c.Stats.EdgeDensity > 0.01 {
		t.Fatalf("expected near-zero EdgeDensity on flat image, got %f", c.Stats.EdgeDensity)
	}
	if c.Stats.ContrastSpan > 0.02 {
		t.Fatalf("expected near-zero ContrastSpan on flat image, got %f", c.Stats.ContrastSpan)
	}
	if c.Stats.FocalStrength > 0.01 {
		t.Fatalf("expected near-zero FocalStrength on flat image, got %f", c.Stats.FocalStrength)
	}
	if !isValidSuggestedFX(c.SuggestFXName()) {
		t.Fatalf("invalid SuggestedFX: %q", c.SuggestFXName())
	}
}

func TestAnalysisFlowDirections(t *testing.T) {
	// Horizontal stripes -> tangent should run horizontally (|FlowX| >> |FlowY|).
	hImg := image.NewRGBA(image.Rect(0, 0, 96, 96))
	for y := 0; y < 96; y++ {
		v := uint8(127 + 115*math.Sin(float64(y)*0.55))
		for x := 0; x < 96; x++ {
			hImg.SetRGBA(x, y, color.RGBA{v, v, v, 255})
		}
	}
	hc := makeCoverFromImage(hImg)
	hfb := hc.Resample(0, 0, 96, 96, 64, 64)
	checkFrameBufferInvariants(t, hfb)

	var sumAX, sumAY float64
	var cnt int
	for y := 8; y < 56; y++ {
		for x := 8; x < 56; x++ {
			i := y*hfb.W + x
			sumAX += math.Abs(float64(hfb.FlowX[i]))
			sumAY += math.Abs(float64(hfb.FlowY[i]))
			cnt++
		}
	}
	if sumAX/float64(cnt) < 0.55 || sumAY/float64(cnt) > 0.12 {
		t.Fatalf("horizontal stripes expected horizontal tangent flow, got mean |fx|=%.3f |fy|=%.3f",
			sumAX/float64(cnt), sumAY/float64(cnt))
	}

	// Vertical stripes -> tangent should run vertically (|FlowY| >> |FlowX|).
	vImg := image.NewRGBA(image.Rect(0, 0, 96, 96))
	for y := 0; y < 96; y++ {
		for x := 0; x < 96; x++ {
			v := uint8(127 + 115*math.Sin(float64(x)*0.55))
			vImg.SetRGBA(x, y, color.RGBA{v, v, v, 255})
		}
	}
	vc := makeCoverFromImage(vImg)
	vfb := vc.Resample(0, 0, 96, 96, 64, 64)
	checkFrameBufferInvariants(t, vfb)

	sumAX, sumAY, cnt = 0, 0, 0
	for y := 8; y < 56; y++ {
		for x := 8; x < 56; x++ {
			i := y*vfb.W + x
			sumAX += math.Abs(float64(vfb.FlowX[i]))
			sumAY += math.Abs(float64(vfb.FlowY[i]))
			cnt++
		}
	}
	if sumAY/float64(cnt) < 0.55 || sumAX/float64(cnt) > 0.12 {
		t.Fatalf("vertical stripes expected vertical tangent flow, got mean |fx|=%.3f |fy|=%.3f",
			sumAX/float64(cnt), sumAY/float64(cnt))
	}

	// Concentric circles -> tangent should be perpendicular to radial direction.
	rImg := image.NewRGBA(image.Rect(0, 0, 96, 96))
	for y := 0; y < 96; y++ {
		for x := 0; x < 96; x++ {
			dist := math.Hypot(float64(x)-47.5, float64(y)-47.5)
			v := uint8(127 + 115*math.Sin(dist*0.55))
			rImg.SetRGBA(x, y, color.RGBA{v, v, v, 255})
		}
	}
	rc := makeCoverFromImage(rImg)
	rfb := rc.Resample(0, 0, 96, 96, 64, 64)
	checkFrameBufferInvariants(t, rfb)

	var dotSum, magSum float64
	var rCnt int
	for y := 6; y < 58; y++ {
		for x := 6; x < 58; x++ {
			dx := float64(x) - 31.5
			dy := float64(y) - 31.5
			r := math.Hypot(dx, dy)
			if r < 10 || r > 26 {
				continue
			}
			i := y*rfb.W + x
			fx, fy := float64(rfb.FlowX[i]), float64(rfb.FlowY[i])
			fm := math.Hypot(fx, fy)
			if fm < 0.2 {
				continue
			}
			dot := math.Abs((fx*dx + fy*dy) / (fm * r))
			dotSum += dot
			magSum += fm
			rCnt++
		}
	}
	if rCnt < 200 || dotSum/float64(rCnt) > 0.22 {
		t.Fatalf("concentric rings expected tangent perpendicular to radius: count=%d mean|dot|=%.3f meanMag=%.3f",
			rCnt, dotSum/float64(maxInt(1, rCnt)), magSum/float64(maxInt(1, rCnt)))
	}
}

func TestAnalysisMonochromeDepthAndAccentFallback(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 96, 96))
	for y := 0; y < 96; y++ {
		for x := 0; x < 96; x++ {
			dist := math.Hypot(float64(x)-48, float64(y)-48)
			if dist < 20 {
				img.SetRGBA(x, y, color.RGBA{235, 235, 235, 255})
			} else {
				img.SetRGBA(x, y, color.RGBA{24, 24, 24, 255})
			}
		}
	}
	c := makeCoverFromImage(img)
	fb := c.Resample(0, 0, 96, 96, 64, 64)
	checkFrameBufferInvariants(t, fb)

	if saturationOf(c.AccentColor) > 0.15 {
		t.Fatalf("expected monochrome accent fallback, got %+v (sat=%.3f)", c.AccentColor, saturationOf(c.AccentColor))
	}
	centerIdx := 32*fb.W + 32
	cornerIdx := 4*fb.W + 4
	if fb.Accent[centerIdx] < 0.7 || fb.Accent[cornerIdx] > 0.15 {
		t.Fatalf("monochrome accent highlight fallback failed: center=%.3f corner=%.3f",
			fb.Accent[centerIdx], fb.Accent[cornerIdx])
	}
	if fb.Depth[centerIdx] < 0.75 || fb.Depth[cornerIdx] > 0.25 {
		t.Fatalf("depth map failed to lift bright center orb: center=%.3f corner=%.3f",
			fb.Depth[centerIdx], fb.Depth[cornerIdx])
	}
	if c.Stats.ContrastSpan < 0.7 {
		t.Fatalf("expected high ContrastSpan, got %.3f", c.Stats.ContrastSpan)
	}
	if c.SuggestFXName() != "relief" {
		t.Fatalf("expected relief suggestion for high-contrast soft-edge monochrome orb, got %q (stats=%+v)",
			c.SuggestFXName(), c.Stats)
	}
}

func TestAnalysisSelectiveAccentMask(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 128, 128))
	for y := 0; y < 128; y++ {
		for x := 0; x < 128; x++ {
			// Narrow vivid crimson ribbon across muted violet-gray backdrop.
			if math.Abs(float64(y)-(float64(x)*0.45+34)) < 9 {
				img.SetRGBA(x, y, color.RGBA{235, 35, 78, 255})
			} else {
				img.SetRGBA(x, y, color.RGBA{72, 58, 92, 255})
			}
		}
	}
	c := makeCoverFromImage(img)
	fb := c.Resample(0, 0, 128, 128, 64, 64)
	checkFrameBufferInvariants(t, fb)

	if c.AccentColor.R < 0.7 || c.AccentColor.G > 0.4 {
		t.Fatalf("expected crimson AccentColor, got %+v (palette=%+v)", c.AccentColor, c.Palette)
	}
	var ribbonSum, bgSum float64
	var ribbonCnt, bgCnt int
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			dist := math.Abs(float64(y) - (float64(x)*0.45 + 17))
			val := float64(fb.Accent[y*64+x])
			if dist < 2.5 {
				ribbonSum += val
				ribbonCnt++
			} else if dist > 10 {
				bgSum += val
				bgCnt++
			}
		}
	}
	if ribbonSum/float64(ribbonCnt) < 0.65 || bgSum/float64(bgCnt) > 0.10 {
		t.Fatalf("accent mask should isolate ribbon: ribbon=%.3f bg=%.3f cov=%.3f",
			ribbonSum/float64(ribbonCnt), bgSum/float64(bgCnt), c.Stats.AccentCoverage)
	}
	if c.Stats.AccentCoverage < 0.05 || c.Stats.AccentCoverage > 0.30 {
		t.Fatalf("unexpected AccentCoverage=%.3f", c.Stats.AccentCoverage)
	}
	if !isValidSuggestedFX(c.SuggestFXName()) {
		t.Fatalf("invalid SuggestedFX: %q", c.SuggestFXName())
	}
}

func TestAnalysisTinyBuffersAndDemoCover(t *testing.T) {
	demo := NewDemoCover()
	if !isValidSuggestedFX(demo.SuggestFXName()) {
		t.Fatalf("invalid demo SuggestedFX: %q", demo.SuggestFXName())
	}
	if demo.AccentColor == (RGB{}) {
		t.Fatal("demo AccentColor should be populated")
	}
	for _, dim := range [][2]int{{1, 1}, {2, 2}, {3, 2}, {2, 3}} {
		fb := demo.Resample(0, 0, demo.SrcW, demo.SrcH, dim[0], dim[1])
		checkFrameBufferInvariants(t, fb)
	}

	var nilCover *CoverImage
	if got := nilCover.SuggestFXName(); got != "flow" {
		t.Fatalf("nil SuggestFXName() = %q, want \"flow\"", got)
	}
	emptyCover := &CoverImage{}
	if got := emptyCover.SuggestFXName(); got != "flow" {
		t.Fatalf("empty SuggestFXName() = %q, want \"flow\"", got)
	}

	// Direct CoverImage construction without populateAnalysis (matches render_test.go pattern).
	direct := makeTestCover()
	fb := direct.Resample(0, 0, direct.SrcW, direct.SrcH, 48, 32)
	checkFrameBufferInvariants(t, fb)
}

func TestAnalysisRealCoverImage(t *testing.T) {
	const path = "/home/mv33/CODE/flex/cover.jpg"
	cover, err := LoadCover(path)
	if err != nil {
		t.Skipf("cover image not present at %s: %v", path, err)
	}
	fb := cover.Resample(0, 0, cover.SrcW, cover.SrcH, 160, 160)
	checkFrameBufferInvariants(t, fb)

	if !isValidSuggestedFX(cover.SuggestFXName()) {
		t.Fatalf("invalid SuggestedFX for real cover: %q", cover.SuggestFXName())
	}

	var maxFlow, sumFlow, sumAccent, minDepth, maxDepth float64
	minDepth = 1
	for i := range fb.Lum {
		fm := math.Hypot(float64(fb.FlowX[i]), float64(fb.FlowY[i]))
		if fm > maxFlow {
			maxFlow = fm
		}
		sumFlow += fm
		sumAccent += float64(fb.Accent[i])
		d := float64(fb.Depth[i])
		if d < minDepth {
			minDepth = d
		}
		if d > maxDepth {
			maxDepth = d
		}
	}
	n := float64(len(fb.Lum))
	t.Logf("cover=%s (%dx%d)", path, cover.SrcW, cover.SrcH)
	t.Logf("Palette=%+v", cover.Palette)
	t.Logf("AccentColor=%+v (sat=%.3f) hasSecondary=%v secondary=%+v",
		cover.AccentColor, saturationOf(cover.AccentColor), cover.hasSecondaryAccent, cover.secondaryAccent)
	t.Logf("Focal=(%.3f, %.3f)", cover.FocalX, cover.FocalY)
	t.Logf("Stats=%+v SuggestFXName=%q", cover.Stats, cover.SuggestFXName())
	t.Logf("FrameBuffer(160x160): meanFlow=%.3f maxFlow=%.3f meanAccent=%.3f depthRange=[%.3f, %.3f]",
		sumFlow/n, maxFlow, sumAccent/n, minDepth, maxDepth)

	// Check peak accent regions in top half (crimson streak/gold text) and bottom half (pink/amber ribbon).
	var topBest, botBest int
	var topMax, botMax float32 = -1, -1
	var strongAccent, strongFlow int
	for y := 0; y < fb.H; y++ {
		for x := 0; x < fb.W; x++ {
			i := y*fb.W + x
			if fb.Accent[i] > 0.5 {
				strongAccent++
			}
			if math.Hypot(float64(fb.FlowX[i]), float64(fb.FlowY[i])) > 0.5 {
				strongFlow++
			}
			if y < fb.H/2 && fb.Accent[i] > topMax {
				topMax = fb.Accent[i]
				topBest = i
			}
			if y >= fb.H/2 && fb.Accent[i] > botMax {
				botMax = fb.Accent[i]
				botBest = i
			}
		}
	}
	tx, ty := topBest%fb.W, topBest/fb.W
	bx, by := botBest%fb.W, botBest/fb.W
	t.Logf("  strongAccent(>0.5)=%.3f strongFlow(>0.5)=%.3f", float64(strongAccent)/n, float64(strongFlow)/n)
	t.Logf("  topAccentPeak=(%.2f,%.2f): rgb=(%.2f,%.2f,%.2f) accent=%.2f flow=(%+.2f,%+.2f)",
		float32(tx)/float32(fb.W-1), float32(ty)/float32(fb.H-1),
		fb.R[topBest], fb.G[topBest], fb.B[topBest], fb.Accent[topBest], fb.FlowX[topBest], fb.FlowY[topBest])
	t.Logf("  botAccentPeak=(%.2f,%.2f): rgb=(%.2f,%.2f,%.2f) accent=%.2f flow=(%+.2f,%+.2f)",
		float32(bx)/float32(fb.W-1), float32(by)/float32(fb.H-1),
		fb.R[botBest], fb.G[botBest], fb.B[botBest], fb.Accent[botBest], fb.FlowX[botBest], fb.FlowY[botBest])
	t.Logf("  chrome_ball(0.54,0.64) depth=%.2f vs dark_corner(0.94,0.12) depth=%.2f vs purple_bg(0.50,0.20) accent=%.2f",
		fb.Depth[int(0.64*float32(fb.H-1))*fb.W+int(0.54*float32(fb.W-1))],
		fb.Depth[int(0.12*float32(fb.H-1))*fb.W+int(0.94*float32(fb.W-1))],
		fb.Accent[int(0.20*float32(fb.H-1))*fb.W+int(0.50*float32(fb.W-1))])
}
