package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// RGB holds normalized floating-point color channels in [0, 1].
type RGB struct {
	R, G, B float32
}

// TrackInfo holds optional metadata displayed in the HUD.
type TrackInfo struct {
	Title    string
	Artist   string
	Album    string
	Source   string
	Duration float64 // seconds; 0 if unknown
}

// ImageStats summarizes image-driven visual metrics extracted from a cover.
type ImageStats struct {
	EdgeDensity    float32 // fraction of strong edges [0, 1]
	AvgSaturation  float32 // average saturation [0, 1]
	AccentCoverage float32 // fraction of pixels matching primary accent mask [0, 1]
	ContrastSpan   float32 // p97 - p04 luminance spread [0, 1]
	FocalStrength  float32 // how concentrated the hero focal cluster is [0, 1]
	SuggestedFX    string  // one of: "flow", "contours", "accent", "relief", "ripple"
}

// CoverImage keeps the decoded cover, extracted palette, analysis stats, and auto focal point.
type CoverImage struct {
	Img                image.Image
	SrcW               int
	SrcH               int
	Palette            []RGB
	AccentColor        RGB
	Stats              ImageStats
	FocalX             float32 // normalized [0, 1]
	FocalY             float32 // normalized [0, 1]
	Track              TrackInfo
	FilePath           string
	secondaryAccent    RGB
	hasSecondaryAccent bool
}

// SuggestFXName returns the cover's recommended image-driven FX name.
func (c *CoverImage) SuggestFXName() string {
	if c == nil || c.Stats.SuggestedFX == "" {
		return "flow"
	}
	return c.Stats.SuggestedFX
}

// FrameBuffer stores a resampled cover image at working resolution (e.g., W x H samples).
type FrameBuffer struct {
	W, H   int
	R      []float32
	G      []float32
	B      []float32
	Lum    []float32
	Gx     []float32 // horizontal Sobel gradient
	Gy     []float32 // vertical Sobel gradient
	Mag    []float32 // normalized edge magnitude [0, 1]
	FlowX  []float32 // smoothed tangent flow X in [-1, 1]
	FlowY  []float32 // smoothed tangent flow Y in [-1, 1]
	Accent []float32 // soft vivid accent mask [0, 1]
	Depth  []float32 // smoothed luminance pseudo-depth heightmap [0, 1]
	LumLo  float32   // 4th percentile luminance (for contrast-stretched ASCII)
	LumHi  float32   // 97th percentile luminance
}

var audioExtensions = map[string]bool{
	".mp3":  true,
	".flac": true,
	".m4a":  true,
	".ogg":  true,
	".opus": true,
	".wav":  true,
	".aac":  true,
	".wma":  true,
	".aiff": true,
	".mp4":  true,
	".mkv":  true,
	".webm": true,
}

func IsAudioFile(path string) bool {
	return audioExtensions[strings.ToLower(filepath.Ext(path))]
}

// LoadCover loads an image file or extracts embedded artwork from an audio file.
func LoadCover(path string) (*CoverImage, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%s is a directory, not an image or audio file", path)
	}

	var img image.Image
	track := TrackInfo{
		Title:  strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)),
		Source: filepath.Base(path),
	}

	if IsAudioFile(path) {
		track = ProbeAudioMetadata(path, track)
		img, err = extractEmbeddedCover(path)
		if err != nil {
			img = generateVinylPlaceholder(512, 512)
			track.Source = filepath.Base(path) + " (generated art)"
		}
	} else {
		img, err = decodeImageNative(path)
		if err != nil {
			img, err = decodeImageFFmpeg(path)
			if err != nil {
				return nil, fmt.Errorf("failed to decode image %s: %w", path, err)
			}
		}
	}

	b := img.Bounds()
	palette := ExtractPalette(img, 5)
	cover := &CoverImage{
		Img:      img,
		SrcW:     b.Dx(),
		SrcH:     b.Dy(),
		Palette:  palette,
		Track:    track,
		FilePath: path,
	}
	cover.populateAnalysis()
	return cover, nil
}

// NewDemoCover builds a vibrant procedural spiral cover when no input file exists.
func NewDemoCover() *CoverImage {
	img := generateVinylPlaceholder(512, 512)
	b := img.Bounds()
	cover := &CoverImage{
		Img:     img,
		SrcW:    b.Dx(),
		SrcH:    b.Dy(),
		Palette: ExtractPalette(img, 5),
		Track: TrackInfo{
			Title:  "Currents Groove (Demo)",
			Artist: "flex",
			Source: "procedural demo",
		},
	}
	cover.populateAnalysis()
	return cover
}

func decodeImageNative(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}

func decodeImageFFmpeg(path string) (image.Image, error) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return nil, fmt.Errorf("ffmpeg not found: %w", err)
	}
	cmd := exec.Command("ffmpeg", "-v", "error", "-i", path, "-frames:v", "1", "-f", "image2pipe", "-vcodec", "png", "-")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return png.Decode(bytes.NewReader(out))
}

func extractEmbeddedCover(audioPath string) (image.Image, error) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return nil, err
	}
	cmd := exec.Command("ffmpeg", "-v", "error", "-i", audioPath, "-map", "0:v:0", "-an", "-vcodec", "png", "-frames:v", "1", "-f", "image2pipe", "-")
	out, err := cmd.Output()
	if err != nil || len(out) == 0 {
		return nil, fmt.Errorf("no embedded cover art")
	}
	return png.Decode(bytes.NewReader(out))
}

func ProbeAudioMetadata(path string, fallback TrackInfo) TrackInfo {
	if _, err := exec.LookPath("ffprobe"); err != nil {
		return fallback
	}
	cmd := exec.Command(
		"ffprobe", "-v", "error",
		"-show_entries", "format_tags=title,artist,album:format=duration",
		"-of", "default=noprint_wrappers=1",
		path,
	)
	out, err := cmd.Output()
	if err != nil {
		return fallback
	}
	for _, line := range strings.Split(string(out), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || v == "" {
			continue
		}
		switch strings.ToLower(k) {
		case "tag:title":
			fallback.Title = v
		case "tag:artist":
			fallback.Artist = v
		case "tag:album":
			fallback.Album = v
		case "duration":
			if d, err := strconv.ParseFloat(v, 64); err == nil && d > 0 {
				fallback.Duration = d
			}
		}
	}
	return fallback
}

func generateVinylPlaceholder(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	cx, cy := float64(w)*0.62, float64(h)*0.56
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx := (float64(x) - cx) / float64(w)
			dy := (float64(y) - cy) / float64(h)
			dist := math.Sqrt(dx*dx + dy*dy)
			wave := 0.5 + 0.5*math.Sin((float64(x)*0.09+float64(y)*0.045)+math.Exp(-dist*5.5)*8.0*math.Sin(dist*22))
			r := 0.14 + 0.52*wave
			g := 0.08 + 0.34*wave
			b := 0.24 + 0.58*wave
			if dist < 0.13 {
				shade := 0.55 + 0.45*math.Cos((dx*7+dy*7)*1.4)
				r, g, b = 0.22*shade, 0.92*shade, 0.16*shade
			} else if math.Abs(float64(x)-float64(y)*0.75-float64(w)*0.18) < 4.5 && dist > 0.12 {
				r, g, b = 0.98, 0.18, 0.32
			}
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(clamp01(float32(r)) * 255),
				G: uint8(clamp01(float32(g)) * 255),
				B: uint8(clamp01(float32(b)) * 255),
				A: 255,
			})
		}
	}
	return img
}

// ComputeViewport determines pixel destination bounds (in terminal cells) preserving aspect ratio
// when fill is false, or cropping source region when fill is true.
// cellAspect is glyph width / height (~0.5 for standard monospace fonts).
func ComputeViewport(srcW, srcH, termCols, termRows int, cellAspect float64, fill bool) (cropX, cropY, cropW, cropH, dstW, dstH int) {
	if srcW <= 0 || srcH <= 0 || termCols <= 0 || termRows <= 0 {
		return 0, 0, srcW, srcH, termCols, termRows
	}
	if cellAspect <= 0 {
		cellAspect = 0.5
	}

	// Visual aspect ratios (width / height in real screen space).
	srcAspect := float64(srcW) / float64(srcH)
	dstAspect := (float64(termCols) * cellAspect) / float64(termRows)

	if fill {
		dstW, dstH = termCols, termRows
		if srcAspect > dstAspect {
			// Source is wider than terminal: crop left/right.
			cropH = srcH
			cropW = int(math.Round(float64(srcH) * dstAspect))
			if cropW > srcW {
				cropW = srcW
			}
			cropX = (srcW - cropW) / 2
			cropY = 0
		} else {
			// Source is taller than terminal: crop top/bottom.
			cropW = srcW
			cropH = int(math.Round(float64(srcW) / dstAspect))
			if cropH > srcH {
				cropH = srcH
			}
			cropX = 0
			cropY = (srcH - cropH) / 2
		}
		return cropX, cropY, cropW, cropH, dstW, dstH
	}

	cropX, cropY, cropW, cropH = 0, 0, srcW, srcH
	if srcAspect > dstAspect {
		dstW = termCols
		dstH = int(math.Round((float64(termCols) * cellAspect) / srcAspect))
	} else {
		dstH = termRows
		dstW = int(math.Round((float64(termRows) * srcAspect) / cellAspect))
	}
	if dstW < 1 {
		dstW = 1
	}
	if dstH < 1 {
		dstH = 1
	}
	if dstW > termCols {
		dstW = termCols
	}
	if dstH > termRows {
		dstH = termRows
	}
	return cropX, cropY, cropW, cropH, dstW, dstH
}

// Resample crops img to (cropX,cropY,cropW,cropH) and area-averages into a W x H FrameBuffer.
// Uses squared-channel averaging (gamma ~2.0) to preserve crisp thin bright lines on dark backgrounds.
func (c *CoverImage) Resample(cropX, cropY, cropW, cropH, dstW, dstH int) *FrameBuffer {
	if dstW < 1 {
		dstW = 1
	}
	if dstH < 1 {
		dstH = 1
	}
	n := dstW * dstH
	fb := &FrameBuffer{
		W:      dstW,
		H:      dstH,
		R:      make([]float32, n),
		G:      make([]float32, n),
		B:      make([]float32, n),
		Lum:    make([]float32, n),
		Gx:     make([]float32, n),
		Gy:     make([]float32, n),
		Mag:    make([]float32, n),
		FlowX:  make([]float32, n),
		FlowY:  make([]float32, n),
		Accent: make([]float32, n),
		Depth:  make([]float32, n),
	}

	bounds := c.Img.Bounds()
	x0Base := bounds.Min.X + cropX
	y0Base := bounds.Min.Y + cropY

	// For very large images (e.g. 4096x2731), cap per-cell sample stride to stay instant
	// while still performing smooth area averaging with zero moiré.
	stepX := float64(cropW) / float64(dstW)
	stepY := float64(cropH) / float64(dstH)
	subX := int(math.Ceil(stepX))
	subY := int(math.Ceil(stepY))
	strideX := 1
	strideY := 1
	if subX > 10 {
		strideX = subX / 10
	}
	if subY > 10 {
		strideY = subY / 10
	}

	// Fast path for *image.YCbCr / *image.RGBA / *image.NRGBA via generic helper.
	ycbcr, isYCbCr := c.Img.(*image.YCbCr)
	rgba, isRGBA := c.Img.(*image.RGBA)
	nrgba, isNRGBA := c.Img.(*image.NRGBA)

	for dy := 0; dy < dstH; dy++ {
		sy0 := y0Base + int(math.Floor(float64(dy)*stepY))
		sy1 := y0Base + int(math.Ceil(float64(dy+1)*stepY))
		if sy1 <= sy0 {
			sy1 = sy0 + 1
		}
		if sy0 < bounds.Min.Y {
			sy0 = bounds.Min.Y
		}
		if sy1 > bounds.Max.Y {
			sy1 = bounds.Max.Y
		}
		rowOff := dy * dstW
		for dx := 0; dx < dstW; dx++ {
			sx0 := x0Base + int(math.Floor(float64(dx)*stepX))
			sx1 := x0Base + int(math.Ceil(float64(dx+1)*stepX))
			if sx1 <= sx0 {
				sx1 = sx0 + 1
			}
			if sx0 < bounds.Min.X {
				sx0 = bounds.Min.X
			}
			if sx1 > bounds.Max.X {
				sx1 = bounds.Max.X
			}

			var sumR, sumG, sumB float64
			var count float64

			for sy := sy0; sy < sy1; sy += strideY {
				for sx := sx0; sx < sx1; sx += strideX {
					var rf, gf, bf float64
					switch {
					case isYCbCr:
						yy := ycbcr.Y[ycbcr.YOffset(sx, sy)]
						ci := ycbcr.COffset(sx, sy)
						cb := ycbcr.Cb[ci]
						cr := ycbcr.Cr[ci]
						r8, g8, b8 := color.YCbCrToRGB(yy, cb, cr)
						rf = float64(r8) / 255.0
						gf = float64(g8) / 255.0
						bf = float64(b8) / 255.0
					case isRGBA:
						off := rgba.PixOffset(sx, sy)
						rf = float64(rgba.Pix[off]) / 255.0
						gf = float64(rgba.Pix[off+1]) / 255.0
						bf = float64(rgba.Pix[off+2]) / 255.0
					case isNRGBA:
						off := nrgba.PixOffset(sx, sy)
						rf = float64(nrgba.Pix[off]) / 255.0
						gf = float64(nrgba.Pix[off+1]) / 255.0
						bf = float64(nrgba.Pix[off+2]) / 255.0
					default:
						r16, g16, b16, _ := c.Img.At(sx, sy).RGBA()
						rf = float64(r16) / 65535.0
						gf = float64(g16) / 65535.0
						bf = float64(b16) / 65535.0
					}
					sumR += rf
					sumG += gf
					sumB += bf
					count++
				}
			}

			if count > 0 {
				r := float32(sumR / count)
				g := float32(sumG / count)
				b := float32(sumB / count)
				idx := rowOff + dx
				fb.R[idx] = r
				fb.G[idx] = g
				fb.B[idx] = b
				fb.Lum[idx] = 0.2126*r + 0.7152*g + 0.0722*b
			}
		}
	}

	fb.computeLocalContrastAndStats()
	fb.computeSobel()
	fb.computeFlow()
	accent := c.AccentColor
	if accent == (RGB{}) && len(c.Palette) > 0 {
		accent = pickAccentColor(c.Palette)
	}
	fb.computeAccentMask(accent, c.secondaryAccent, c.hasSecondaryAccent)
	fb.computeDepth()
	return fb
}

func (fb *FrameBuffer) computeLocalContrastAndStats() {
	n := len(fb.Lum)
	if n == 0 {
		return
	}
	// Compute percentile bounds (ignoring pure-black letterbox pixels? Keep all so blacks stay black).
	hist := make([]int, 256)
	for i := 0; i < n; i++ {
		bin := clampInt(int(clamp01(fb.Lum[i])*255.0+0.5), 0, 255)
		hist[bin]++
	}
	loTarget := int(float64(n) * 0.05)
	hiTarget := int(float64(n) * 0.97)
	var acc int
	fb.LumLo = 0.0
	fb.LumHi = 1.0
	loSet := false
	for b := 0; b < 256; b++ {
		acc += hist[b]
		if !loSet && acc >= loTarget {
			fb.LumLo = float32(b) / 255.0
			loSet = true
		}
		if acc >= hiTarget {
			fb.LumHi = float32(b) / 255.0
			break
		}
	}
	if fb.LumHi-fb.LumLo < 0.20 {
		fb.LumLo = 0.0
		fb.LumHi = 1.0
	}

	// Mild 3x3 unsharp mask on RGB so fine ripples, ball panels, and ribbon edges stay crisp.
	w, h := fb.W, fb.H
	if w < 4 || h < 4 {
		return
	}
	sr := make([]float32, n)
	sg := make([]float32, n)
	sb := make([]float32, n)
	const amount = float32(0.14)
	for y := 0; y < h; y++ {
		y0 := maxInt(0, y-1)
		y1 := minInt(h-1, y+1)
		for x := 0; x < w; x++ {
			x0 := maxInt(0, x-1)
			x1 := minInt(w-1, x+1)
			var br, bg, bb, cnt float32
			for yy := y0; yy <= y1; yy++ {
				row := yy * w
				for xx := x0; xx <= x1; xx++ {
					k := row + xx
					br += fb.R[k]
					bg += fb.G[k]
					bb += fb.B[k]
					cnt++
				}
			}
			idx := y*w + x
			inv := 1.0 / cnt
			r := clamp01(fb.R[idx] + amount*(fb.R[idx]-br*inv))
			g := clamp01(fb.G[idx] + amount*(fb.G[idx]-bg*inv))
			b := clamp01(fb.B[idx] + amount*(fb.B[idx]-bb*inv))
			sr[idx] = r
			sg[idx] = g
			sb[idx] = b
		}
	}
	for i := 0; i < n; i++ {
		fb.R[i] = sr[i]
		fb.G[i] = sg[i]
		fb.B[i] = sb[i]
		fb.Lum[i] = 0.2126*sr[i] + 0.7152*sg[i] + 0.0722*sb[i]
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (fb *FrameBuffer) computeSobel() {
	w, h := fb.W, fb.H
	if w < 3 || h < 3 {
		return
	}
	lum := func(x, y int) float32 {
		if x < 0 {
			x = 0
		} else if x >= w {
			x = w - 1
		}
		if y < 0 {
			y = 0
		} else if y >= h {
			y = h - 1
		}
		return fb.Lum[y*w+x]
	}

	var maxMag float32
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			tl := lum(x-1, y-1)
			tc := lum(x, y-1)
			tr := lum(x+1, y-1)
			ml := lum(x-1, y)
			mr := lum(x+1, y)
			bl := lum(x-1, y+1)
			bc := lum(x, y+1)
			br := lum(x+1, y+1)

			gx := (tr + 2*mr + br) - (tl + 2*ml + bl)
			gy := (bl + 2*bc + br) - (tl + 2*tc + tr)
			mag := float32(math.Sqrt(float64(gx*gx + gy*gy)))
			idx := y*w + x
			fb.Gx[idx] = gx
			fb.Gy[idx] = gy
			fb.Mag[idx] = mag
			if mag > maxMag {
				maxMag = mag
			}
		}
	}
	if maxMag > 1e-4 {
		inv := 1.0 / maxMag
		for i := range fb.Mag {
			fb.Mag[i] *= inv
		}
	}
}

// ExtractPalette runs deterministic k-means on saturated sample pixels to extract vibrant accent colors.
func ExtractPalette(img image.Image, k int) []RGB {
	if k < 1 {
		k = 5
	}
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	const grid = 48
	var vibrant []RGB
	var all []RGB
	for gy := 0; gy < grid; gy++ {
		y := bounds.Min.Y + (gy*h)/grid
		for gx := 0; gx < grid; gx++ {
			x := bounds.Min.X + (gx*w)/grid
			r16, g16, b16, _ := img.At(x, y).RGBA()
			c := RGB{
				R: float32(r16) / 65535.0,
				G: float32(g16) / 65535.0,
				B: float32(b16) / 65535.0,
			}
			all = append(all, c)
			maxC := max3(c.R, c.G, c.B)
			minC := min3(c.R, c.G, c.B)
			sat := float32(0)
			if maxC > 0.01 {
				sat = (maxC - minC) / maxC
			}
			lum := 0.2126*c.R + 0.7152*c.G + 0.0722*c.B
			if sat > 0.22 && lum > 0.08 && lum < 0.94 {
				vibrant = append(vibrant, c)
			}
		}
	}
	samples := vibrant
	if len(samples) < k*4 {
		samples = all
	}
	if len(samples) == 0 {
		return []RGB{{0.75, 0.45, 0.98}, {0.35, 0.92, 0.22}, {0.96, 0.22, 0.36}, {0.98, 0.74, 0.22}}
	}

	// Deterministic farthest-point seeding (k-means++-like without randomness).
	centers := make([]RGB, 0, k)
	firstIdx := 0
	bestScore := float32(-1)
	for i, s := range samples {
		score := saturationOf(s) * (0.3 + lumOf(s))
		if score > bestScore {
			bestScore = score
			firstIdx = i
		}
	}
	centers = append(centers, samples[firstIdx])

	for len(centers) < k {
		var farthestIdx int
		farthestDist := float32(-1)
		for i, s := range samples {
			minD := float32(1e9)
			for _, c := range centers {
				d := dist2(s, c)
				if d < minD {
					minD = d
				}
			}
			// Slightly favor saturated distinct colors over muted grays.
			score := minD * (0.45 + saturationOf(s))
			if score > farthestDist {
				farthestDist = score
				farthestIdx = i
			}
		}
		centers = append(centers, samples[farthestIdx])
	}

	// 8 iterations of k-means.
	counts := make([]int, k)
	sums := make([]RGB, k)
	for iter := 0; iter < 8; iter++ {
		for i := range counts {
			counts[i] = 0
			sums[i] = RGB{}
		}
		for _, s := range samples {
			best := 0
			bestD := dist2(s, centers[0])
			for j := 1; j < k; j++ {
				if d := dist2(s, centers[j]); d < bestD {
					bestD = d
					best = j
				}
			}
			counts[best]++
			sums[best].R += s.R
			sums[best].G += s.G
			sums[best].B += s.B
		}
		for j := 0; j < k; j++ {
			if counts[j] > 0 {
				inv := 1.0 / float32(counts[j])
				centers[j] = RGB{sums[j].R * inv, sums[j].G * inv, sums[j].B * inv}
			}
		}
	}

	type weightedColor struct {
		c     RGB
		score float32
	}
	wc := make([]weightedColor, k)
	for i := 0; i < k; i++ {
		// Lift dark palette entries slightly so spectrum bars read clearly on dark terminals.
		c := liftColor(centers[i], 0.35)
		wc[i] = weightedColor{
			c:     c,
			score: (0.4 + saturationOf(c)) * (0.35 + lumOf(c)),
		}
	}
	sort.Slice(wc, func(i, j int) bool {
		return wc[i].score > wc[j].score
	})
	out := make([]RGB, k)
	for i := range wc {
		out[i] = wc[i].c
	}
	return out
}

// FindFocalPoint locates the most visually prominent saturated/contrasty region (e.g. hero subject).
func FindFocalPoint(img image.Image) (float32, float32) {
	fx, fy, _ := findFocalPointAndStrength(img)
	return fx, fy
}

func findFocalPointAndStrength(img image.Image) (float32, float32, float32) {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w < 8 || h < 8 {
		return 0.5, 0.5, 0
	}
	const g = 36
	scores := make([]float32, g*g)
	lums := make([]float32, g*g)
	sats := make([]float32, g*g)

	for gy := 0; gy < g; gy++ {
		y := bounds.Min.Y + (gy*h)/g
		for gx := 0; gx < g; gx++ {
			x := bounds.Min.X + (gx*w)/g
			r16, g16, b16, _ := img.At(x, y).RGBA()
			c := RGB{float32(r16) / 65535.0, float32(g16) / 65535.0, float32(b16) / 65535.0}
			idx := gy*g + gx
			lums[idx] = lumOf(c)
			sats[idx] = saturationOf(c)
		}
	}

	var scoreSum float32
	var scoreCount int
	for gy := 1; gy < g-1; gy++ {
		for gx := 1; gx < g-1; gx++ {
			idx := gy*g + gx
			sat := sats[idx]
			lum := lums[idx]
			// Mild center prior to avoid corners.
			nx := float32(gx)/float32(g-1) - 0.5
			ny := float32(gy)/float32(g-1) - 0.5
			centerWeight := 1.0 - 0.6*(nx*nx+ny*ny)
			sc := sat * sat * (0.35 + lum) * centerWeight
			scores[idx] = sc
			scoreSum += sc
			scoreCount++
		}
	}

	// 5x5 box smooth so a compact glowing object beats a thin line.
	var bestX, bestY int = g / 2, g / 2
	var bestScore float32 = -1
	for gy := 2; gy < g-2; gy++ {
		for gx := 2; gx < g-2; gx++ {
			var sum float32
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					sum += scores[(gy+dy)*g+(gx+dx)]
				}
			}
			if sum > bestScore {
				bestScore = sum
				bestX = gx
				bestY = gy
			}
		}
	}

	var strength float32
	if scoreCount > 0 && bestScore > 0 {
		peakMean := bestScore / 25.0
		avgScore := scoreSum / float32(scoreCount)
		if peakMean > 1e-4 {
			ratio := peakMean / (avgScore + 1e-4)
			rel := clamp01((ratio - 1.2) / 4.5)
			abs := clamp01((peakMean - 0.015) / 0.22)
			strength = clamp01(rel * (0.35 + 0.65*abs))
		}
	}
	return (float32(bestX) + 0.5) / float32(g), (float32(bestY) + 0.5) / float32(g), strength
}

func (c *CoverImage) populateAnalysis() {
	if c.Img == nil {
		c.AccentColor = RGB{0.92, 0.92, 0.92}
		c.FocalX, c.FocalY = 0.5, 0.5
		c.Stats = ImageStats{SuggestedFX: "flow"}
		return
	}
	c.AccentColor = pickAccentColor(c.Palette)
	c.FocalX, c.FocalY, c.Stats.FocalStrength = findFocalPointAndStrength(c.Img)

	b := c.Img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		c.Stats.SuggestedFX = "flow"
		return
	}
	const maxAnalysisDim = 96
	aw, ah := w, h
	if aw > maxAnalysisDim || ah > maxAnalysisDim {
		if aw >= ah {
			ah = maxInt(1, (ah*maxAnalysisDim)/aw)
			aw = maxAnalysisDim
		} else {
			aw = maxInt(1, (aw*maxAnalysisDim)/ah)
			ah = maxAnalysisDim
		}
	}

	// Sample the image once at analysis resolution to select any selective secondary accent.
	probe := c.Resample(0, 0, w, h, aw, ah)
	c.secondaryAccent, c.hasSecondaryAccent = pickSecondaryAccent(probe, c.Palette, c.AccentColor)
	if c.hasSecondaryAccent {
		probe.computeAccentMask(c.AccentColor, c.secondaryAccent, true)
	}

	n := len(probe.Lum)
	if n == 0 {
		c.Stats.SuggestedFX = "flow"
		return
	}

	// Exact p97 - p04 luminance spread (without the contrast-stretch floor reset).
	p04, p97 := luminancePercentiles(probe.Lum, 0.04, 0.97)
	contrastSpan := clamp01(p97 - p04)

	var strongEdges, accentCount int
	var satSum, coherenceSum, coherenceWeight float32
	for i := 0; i < n; i++ {
		s := saturationOf(RGB{probe.R[i], probe.G[i], probe.B[i]})
		satSum += s
		if probe.Accent[i] > 0.35 {
			accentCount++
		}
		rawMag := float32(math.Hypot(float64(probe.Gx[i]), float64(probe.Gy[i])))
		if probe.Mag[i] > 0.20 && rawMag > 0.30 {
			strongEdges++
			flowMag := float32(math.Hypot(float64(probe.FlowX[i]), float64(probe.FlowY[i])))
			coherenceSum += flowMag
			coherenceWeight++
		}
	}

	avgCoherence := float32(0)
	if coherenceWeight > 0 {
		avgCoherence = coherenceSum / coherenceWeight
	}

	c.Stats = ImageStats{
		EdgeDensity:    clamp01(float32(strongEdges) / float32(n)),
		AvgSaturation:  clamp01(satSum / float32(n)),
		AccentCoverage: clamp01(float32(accentCount) / float32(n)),
		ContrastSpan:   contrastSpan,
		FocalStrength:  c.Stats.FocalStrength,
	}
	c.Stats.SuggestedFX = suggestFXFromStats(c.Stats, saturationOf(c.AccentColor), avgCoherence)
}

func luminancePercentiles(lum []float32, loFrac, hiFrac float64) (float32, float32) {
	n := len(lum)
	if n == 0 {
		return 0, 1
	}
	var hist [256]int
	for _, v := range lum {
		bin := clampInt(int(clamp01(v)*255.0+0.5), 0, 255)
		hist[bin]++
	}
	loTarget := int(float64(n) * loFrac)
	hiTarget := int(float64(n) * hiFrac)
	var acc int
	var lo, hi float32 = 0, 1
	loSet := false
	for b := 0; b < 256; b++ {
		acc += hist[b]
		if !loSet && acc >= loTarget {
			lo = float32(b) / 255.0
			loSet = true
		}
		if acc >= hiTarget {
			hi = float32(b) / 255.0
			break
		}
	}
	return lo, hi
}

func pickAccentColor(palette []RGB) RGB {
	if len(palette) == 0 {
		return RGB{0.92, 0.92, 0.92}
	}
	best := palette[0]
	bestScore := float32(-1)
	bestSat := float32(-1)
	brightest := palette[0]
	bestLum := float32(-1)
	for _, col := range palette {
		sat := saturationOf(col)
		lum := lumOf(col)
		if lum > bestLum {
			bestLum = lum
			brightest = col
		}
		if sat > bestSat {
			bestSat = sat
		}
		score := sat * sat * (0.25 + 0.75*lum)
		if score > bestScore {
			bestScore = score
			best = col
		}
	}
	if bestSat < 0.18 {
		return liftColor(brightest, 0.85)
	}
	return best
}

func pickSecondaryAccent(fb *FrameBuffer, palette []RGB, primary RGB) (RGB, bool) {
	if fb == nil || len(fb.R) == 0 || len(palette) < 2 {
		return RGB{}, false
	}
	h1, s1, _ := rgbToHSV(primary)
	if s1 < 0.25 {
		return RGB{}, false
	}
	n := len(fb.R)
	var best RGB
	var bestScore float32
	found := false
	for _, p := range palette {
		h2, s2, v2 := rgbToHSV(p)
		if s2 < 0.60 || v2 < 0.38 || lumOf(p) < 0.22 {
			continue
		}
		dh := hueDistDeg(h1, h2)
		if dh < 24 || dh > 72 {
			continue
		}
		// Only accept a secondary swatch if it is selective (< 22% of frame) so large backgrounds don't flood the mask.
		var matches int
		satFloor := max3(0.32, s2*0.50, 0)
		satCeil := max3(0.60, s2*0.85, 0)
		for i := 0; i < n; i++ {
			ph, ps, pv := rgbToHSV(RGB{fb.R[i], fb.G[i], fb.B[i]})
			wHue := 1.0 - smoothstep(12, 34, hueDistDeg(ph, h2))
			wSat := smoothstep(satFloor, satCeil, ps)
			wVal := smoothstep(0.14, 0.34, pv)
			if wHue*wSat*wVal > 0.35 {
				matches++
			}
		}
		cov := float32(matches) / float32(n)
		if cov < 0.01 || cov > 0.22 {
			continue
		}
		score := s2 * (0.4 + 0.6*v2) * (1.0 - cov)
		if !found || score > bestScore {
			best = p
			bestScore = score
			found = true
		}
	}
	return best, found
}

func suggestFXFromStats(stats ImageStats, accentSat, avgCoherence float32) string {
	switch {
	case stats.EdgeDensity >= 0.30 && (avgCoherence < 0.58 || stats.AvgSaturation < 0.28):
		return "contours"
	case stats.EdgeDensity >= 0.16 && avgCoherence >= 0.52:
		return "flow"
	case accentSat >= 0.52 && stats.AvgSaturation >= 0.12 && stats.AccentCoverage >= 0.025 && stats.AccentCoverage <= 0.26:
		return "accent"
	case stats.FocalStrength >= 0.38 && stats.EdgeDensity < 0.30:
		return "ripple"
	case stats.ContrastSpan >= 0.50 && stats.EdgeDensity < 0.20:
		return "relief"
	case stats.EdgeDensity >= 0.18:
		return "flow"
	case stats.ContrastSpan >= 0.45:
		return "relief"
	default:
		return "ripple"
	}
}

func (fb *FrameBuffer) computeFlow() {
	w, h := fb.W, fb.H
	n := w * h
	if w < 3 || h < 3 || len(fb.Gx) != n || len(fb.Gy) != n {
		return
	}
	jxx := make([]float32, n)
	jxy := make([]float32, n)
	jyy := make([]float32, n)
	for i := 0; i < n; i++ {
		gx, gy := fb.Gx[i], fb.Gy[i]
		jxx[i] = gx * gx
		jxy[i] = gx * gy
		jyy[i] = gy * gy
	}

	radius := clampInt(minInt(w, h)/48, 2, 5)
	jxx = boxBlurSeparable(boxBlurSeparable(jxx, w, h, radius), w, h, radius)
	jxy = boxBlurSeparable(boxBlurSeparable(jxy, w, h, radius), w, h, radius)
	jyy = boxBlurSeparable(boxBlurSeparable(jyy, w, h, radius), w, h, radius)

	energies := make([]float32, n)
	var maxEnergy float32
	for i := 0; i < n; i++ {
		trace := jxx[i] + jyy[i]
		if trace > 0 {
			e := float32(math.Sqrt(float64(trace)))
			energies[i] = e
			if e > maxEnergy {
				maxEnergy = e
			}
		}
	}
	if maxEnergy < 1e-4 {
		return
	}

	// Minor eigenvector of [[a, b], [b, c]] gives edge tangent perpendicular to gradient.
	weights := make([]float32, n)
	invEnergyScale := 1.0 / (0.38 * maxEnergy)
	for y := 0; y < h; y++ {
		row := y * w
		for x := 0; x < w; x++ {
			i := row + x
			a, b, c := jxx[i], jxy[i], jyy[i]
			trace := a + c
			if trace <= 1e-6 {
				continue
			}
			diff := a - c
			disc := float32(math.Sqrt(float64(diff*diff + 4*b*b)))
			coherence := clamp01(disc / trace)
			magNorm := clamp01(energies[i] * invEnergyScale)
			weight := coherence * smoothstep(0.06, 0.45, magNorm)
			if weight <= 1e-4 {
				continue
			}

			theta := 0.5 * math.Atan2(float64(2*b), float64(diff))
			tx := float32(-math.Sin(theta))
			ty := float32(math.Cos(theta))

			// Align sign smoothly with already-computed left/above neighbors to prevent 180° flips along curves.
			var refX, refY float32
			if x > 0 {
				li := i - 1
				lw := weights[li]
				refX += fb.FlowX[li] * lw
				refY += fb.FlowY[li] * lw
			}
			if y > 0 {
				ui := i - w
				uw := weights[ui]
				refX += fb.FlowX[ui] * uw
				refY += fb.FlowY[ui] * uw
			}
			if refX*refX+refY*refY > 1e-6 {
				if tx*refX+ty*refY < 0 {
					tx = -tx
					ty = -ty
				}
			} else if tx < 0 || (tx == 0 && ty < 0) {
				tx = -tx
				ty = -ty
			}

			weights[i] = weight
			fb.FlowX[i] = tx * weight
			fb.FlowY[i] = ty * weight
		}
	}

	// One light smoothing pass softens any residual seam on closed contours while preserving magnitude.
	fb.FlowX = boxBlurSeparable(fb.FlowX, w, h, 1)
	fb.FlowY = boxBlurSeparable(fb.FlowY, w, h, 1)
	for i := 0; i < n; i++ {
		if fb.FlowX[i] < -1 {
			fb.FlowX[i] = -1
		} else if fb.FlowX[i] > 1 {
			fb.FlowX[i] = 1
		}
		if fb.FlowY[i] < -1 {
			fb.FlowY[i] = -1
		} else if fb.FlowY[i] > 1 {
			fb.FlowY[i] = 1
		}
	}
}

func (fb *FrameBuffer) computeAccentMask(primary, secondary RGB, hasSecondary bool) {
	n := len(fb.Lum)
	if n == 0 {
		return
	}
	h1, s1, _ := rgbToHSV(primary)
	if s1 < 0.18 {
		// Monochrome fallback: softly highlight bright regions relative to contrast bounds.
		span := fb.LumHi - fb.LumLo
		if span < 0.15 {
			span = 1.0
		}
		for i := 0; i < n; i++ {
			normLum := clamp01((fb.Lum[i] - fb.LumLo) / span)
			fb.Accent[i] = smoothstep(0.55, 0.94, normLum)
		}
		return
	}

	var h2, s2 float32
	if hasSecondary {
		h2, s2, _ = rgbToHSV(secondary)
	}
	satLo1 := max3(0.24, s1*0.45, 0)
	satHi1 := max3(0.55, s1*0.82, 0)
	satLo2 := max3(0.32, s2*0.50, 0)
	satHi2 := max3(0.60, s2*0.85, 0)

	for i := 0; i < n; i++ {
		h, s, v := rgbToHSV(RGB{fb.R[i], fb.G[i], fb.B[i]})
		valGate := smoothstep(0.10, 0.32, v)
		w1 := (1.0 - smoothstep(14, 42, hueDistDeg(h, h1))) * smoothstep(satLo1, satHi1, s) * valGate
		m := w1
		if hasSecondary {
			w2 := (1.0 - smoothstep(12, 34, hueDistDeg(h, h2))) * smoothstep(satLo2, satHi2, s) * valGate
			if w2 > m {
				m = w2
			}
		}
		fb.Accent[i] = clamp01(m)
	}

	if fb.W >= 3 && fb.H >= 3 {
		fb.Accent = boxBlurSeparable(fb.Accent, fb.W, fb.H, 1)
		for i := 0; i < n; i++ {
			fb.Accent[i] = clamp01(fb.Accent[i])
		}
	}
}

func (fb *FrameBuffer) computeDepth() {
	w, h := fb.W, fb.H
	n := w * h
	if n == 0 {
		return
	}
	span := fb.LumHi - fb.LumLo
	if span < 0.15 {
		span = 1.0
	}
	raw := make([]float32, n)
	for i := 0; i < n; i++ {
		if fb.LumHi-fb.LumLo < 0.15 {
			raw[i] = clamp01(fb.Lum[i])
		} else {
			raw[i] = clamp01((fb.Lum[i] - fb.LumLo) / span)
		}
	}
	if w < 3 || h < 3 {
		copy(fb.Depth, raw)
		return
	}

	// Edge-aware separable smoothing keeps foreground orbs/text silhouettes crisp without halo bleed.
	ea := edgeAwareSmoothSeparable(raw, fb.Mag, w, h, 2)
	ea = edgeAwareSmoothSeparable(ea, fb.Mag, w, h, 2)

	// Blend a gentle broader multi-pass box blur so large foreground shapes curve smoothly like relief mounds.
	broadR := clampInt(minInt(w, h)/56, 2, 5)
	broad := boxBlurSeparable(boxBlurSeparable(raw, w, h, broadR), w, h, broadR)

	blended := make([]float32, n)
	for i := 0; i < n; i++ {
		blended[i] = 0.72*ea[i] + 0.28*broad[i]
	}
	// Final radius-1 box blur eliminates any jagged 1-cell seams.
	smoothed := boxBlurSeparable(blended, w, h, 1)
	for i := 0; i < n; i++ {
		fb.Depth[i] = clamp01(smoothed[i])
	}
}

func boxBlurSeparable(src []float32, w, h, radius int) []float32 {
	if radius <= 0 || w <= 1 || h <= 1 || len(src) != w*h {
		out := make([]float32, len(src))
		copy(out, src)
		return out
	}
	tmp := make([]float32, w*h)
	out := make([]float32, w*h)
	inv := 1.0 / float64(2*radius+1)

	for y := 0; y < h; y++ {
		row := y * w
		var sum float64
		for dx := -radius; dx <= radius; dx++ {
			sum += float64(src[row+clampInt(dx, 0, w-1)])
		}
		for x := 0; x < w; x++ {
			tmp[row+x] = float32(sum * inv)
			addX := clampInt(x+radius+1, 0, w-1)
			subX := clampInt(x-radius, 0, w-1)
			sum += float64(src[row+addX]) - float64(src[row+subX])
		}
	}

	for x := 0; x < w; x++ {
		var sum float64
		for dy := -radius; dy <= radius; dy++ {
			sum += float64(tmp[clampInt(dy, 0, h-1)*w+x])
		}
		for y := 0; y < h; y++ {
			out[y*w+x] = float32(sum * inv)
			addY := clampInt(y+radius+1, 0, h-1)
			subY := clampInt(y-radius, 0, h-1)
			sum += float64(tmp[addY*w+x]) - float64(tmp[subY*w+x])
		}
	}
	return out
}

func edgeAwareSmoothSeparable(src, edgeMag []float32, w, h, radius int) []float32 {
	if radius <= 0 || w <= 1 || h <= 1 || len(src) != w*h || len(edgeMag) != w*h {
		out := make([]float32, len(src))
		copy(out, src)
		return out
	}
	tmp := make([]float32, w*h)
	out := make([]float32, w*h)

	for y := 0; y < h; y++ {
		row := y * w
		for x := 0; x < w; x++ {
			cVal := src[row+x]
			var wSum, vSum float32
			for dx := -radius; dx <= radius; dx++ {
				sx := clampInt(x+dx, 0, w-1)
				idx := row + sx
				diff := src[idx] - cVal
				if diff < 0 {
					diff = -diff
				}
				wt := 1.0 / (1.0 + 6.0*diff + 2.5*edgeMag[idx])
				wSum += wt
				vSum += wt * src[idx]
			}
			tmp[row+x] = vSum / wSum
		}
	}

	for y := 0; y < h; y++ {
		row := y * w
		for x := 0; x < w; x++ {
			cVal := tmp[row+x]
			var wSum, vSum float32
			for dy := -radius; dy <= radius; dy++ {
				sy := clampInt(y+dy, 0, h-1)
				idx := sy*w + x
				diff := tmp[idx] - cVal
				if diff < 0 {
					diff = -diff
				}
				wt := 1.0 / (1.0 + 6.0*diff + 2.5*edgeMag[idx])
				wSum += wt
				vSum += wt * tmp[idx]
			}
			out[row+x] = vSum / wSum
		}
	}
	return out
}

func rgbToHSV(c RGB) (h, s, v float32) {
	mx := max3(c.R, c.G, c.B)
	mn := min3(c.R, c.G, c.B)
	v = mx
	delta := mx - mn
	if mx < 1e-4 {
		return 0, 0, v
	}
	s = delta / mx
	if delta < 1e-4 {
		return 0, 0, v
	}
	switch mx {
	case c.R:
		h = 60.0 * ((c.G - c.B) / delta)
	case c.G:
		h = 60.0 * (2.0 + (c.B-c.R)/delta)
	default:
		h = 60.0 * (4.0 + (c.R-c.G)/delta)
	}
	if h < 0 {
		h += 360.0
	}
	return h, s, v
}

func hueDistDeg(a, b float32) float32 {
	d := float32(math.Abs(float64(a - b)))
	if d > 180 {
		d = 360 - d
	}
	return d
}

func smoothstep(edge0, edge1, x float32) float32 {
	if edge1 <= edge0 {
		if x >= edge1 {
			return 1
		}
		return 0
	}
	t := clamp01((x - edge0) / (edge1 - edge0))
	return t * t * (3.0 - 2.0*t)
}

func liftColor(c RGB, minLum float32) RGB {
	lum := lumOf(c)
	if lum < minLum && lum > 1e-4 {
		scale := minLum / lum
		return RGB{clamp01(c.R * scale), clamp01(c.G * scale), clamp01(c.B * scale)}
	}
	return c
}

func dist2(a, b RGB) float32 {
	dr := a.R - b.R
	dg := a.G - b.G
	db := a.B - b.B
	return dr*dr + dg*dg + db*db
}

func lumOf(c RGB) float32 {
	return 0.2126*c.R + 0.7152*c.G + 0.0722*c.B
}

func saturationOf(c RGB) float32 {
	mx := max3(c.R, c.G, c.B)
	mn := min3(c.R, c.G, c.B)
	if mx < 1e-4 {
		return 0
	}
	return (mx - mn) / mx
}

func max3(a, b, c float32) float32 {
	m := a
	if b > m {
		m = b
	}
	if c > m {
		m = c
	}
	return m
}

func min3(a, b, c float32) float32 {
	m := a
	if b < m {
		m = b
	}
	if c < m {
		m = c
	}
	return m
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
