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

// CoverImage keeps the decoded cover, extracted palette, and auto focal point.
type CoverImage struct {
	Img      image.Image
	SrcW     int
	SrcH     int
	Palette  []RGB
	FocalX   float32 // normalized [0, 1]
	FocalY   float32 // normalized [0, 1]
	Track    TrackInfo
	FilePath string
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
	fx, fy := FindFocalPoint(img)

	return &CoverImage{
		Img:      img,
		SrcW:     b.Dx(),
		SrcH:     b.Dy(),
		Palette:  palette,
		FocalX:   fx,
		FocalY:   fy,
		Track:    track,
		FilePath: path,
	}, nil
}

// NewDemoCover builds a vibrant procedural spiral cover when no input file exists.
func NewDemoCover() *CoverImage {
	img := generateVinylPlaceholder(512, 512)
	b := img.Bounds()
	fx, fy := FindFocalPoint(img)
	return &CoverImage{
		Img:     img,
		SrcW:    b.Dx(),
		SrcH:    b.Dy(),
		Palette: ExtractPalette(img, 5),
		FocalX:  fx,
		FocalY:  fy,
		Track: TrackInfo{
			Title:  "Currents Groove (Demo)",
			Artist: "flex",
			Source: "procedural demo",
		},
	}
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
		W:   dstW,
		H:   dstH,
		R:   make([]float32, n),
		G:   make([]float32, n),
		B:   make([]float32, n),
		Lum: make([]float32, n),
		Gx:  make([]float32, n),
		Gy:  make([]float32, n),
		Mag: make([]float32, n),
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
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w < 8 || h < 8 {
		return 0.5, 0.5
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

	for gy := 1; gy < g-1; gy++ {
		for gx := 1; gx < g-1; gx++ {
			idx := gy*g + gx
			sat := sats[idx]
			lum := lums[idx]
			// Mild center prior to avoid corners.
			nx := float32(gx)/float32(g-1) - 0.5
			ny := float32(gy)/float32(g-1) - 0.5
			centerWeight := 1.0 - 0.6*(nx*nx+ny*ny)
			scores[idx] = sat * sat * (0.35 + lum) * centerWeight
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
	return (float32(bestX) + 0.5) / float32(g), (float32(bestY) + 0.5) / float32(g)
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
