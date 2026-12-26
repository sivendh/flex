package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func main() {
	modeFlag := flag.String("mode", "auto", "render mode: auto, hd (kitty pixels), quad (2x2), braille (2x4), halfblock, color-ascii, flow-ascii, mono")
	layoutFlag := flag.String("layout", "auto", "layout: auto, side, bottom")
	fxFlag := flag.String("fx", "auto", "effect: auto (picked from cover stats), ripple, flow, contours, accent, relief, swirl, wave, kaleido, glitch, shatter, pixelate, chroma, shimmer, pulse, scanline, still")
	fxStrengthFlag := flag.Float64("fx-strength", 1.0, "effect intensity multiplier (0.25-2.0)")
	fxCycleFlag := flag.Float64("fx-cycle", 0, "auto-cycle effects every N seconds (0 = off; toggle with 'a')")
	specFlag := flag.String("spec", "bars", "spectrum style: bars, mirror, wave, off")
	themeFlag := flag.String("theme", "cover", "color theme: cover, vivid, synthwave, emerald, amber")
	audioFlag := flag.String("audio", "", "audio file to decode/play and sync visualizer to")
	noPlay := flag.Bool("no-play", false, "analyze -audio file without audio playback")
	liveFlag := flag.Bool("live", false, "capture live system audio (parec/pw-record) and poll MPRIS metadata")
	bpmFlag := flag.Float64("bpm", 118, "demo groove BPM when no audio source is active")
	fpsFlag := flag.Int("fps", 30, "target frames per second (1-120)")
	fillFlag := flag.Bool("fill", false, "crop cover to fill terminal edge-to-edge")
	simpleFlag := flag.Bool("simple", false, "use compact 10-character ASCII ramp")
	noHUD := flag.Bool("no-hud", false, "hide bottom HUD bar")
	staticFlag := flag.Bool("static", false, "render a single frame to stdout and exit")
	widthFlag := flag.Int("width", 0, "override output width in columns (0 = auto)")
	heightFlag := flag.Int("height", 0, "override output height in rows (0 = auto)")
	contrastFlag := flag.Float64("contrast", 1.18, "contrast factor")
	satFlag := flag.Float64("sat", 1.32, "saturation boost factor")
	gammaFlag := flag.Float64("gamma", 1.06, "gamma curve (<1 lifts shadows, >1 deepens blacks)")
	aspectFlag := flag.Float64("aspect", 0, "terminal glyph width/height ratio (0 = auto-detect)")
	flag.Parse()

	autoMode := strings.EqualFold(strings.TrimSpace(*modeFlag), "auto")
	mode := ModeQuad
	if !autoMode {
		var ok bool
		mode, ok = ParseRenderMode(*modeFlag)
		if !ok {
			fatalf("unknown -mode %q (valid: auto, hd, quad, braille, halfblock, color-ascii, flow-ascii, mono)", *modeFlag)
		}
	}
	layout, ok := ParseLayoutMode(*layoutFlag)
	if !ok {
		fatalf("unknown -layout %q (valid: auto, side, bottom)", *layoutFlag)
	}
	autoFX := strings.EqualFold(strings.TrimSpace(*fxFlag), "auto")
	fx := FXFlow
	if !autoFX {
		var ok bool
		fx, ok = ParseFXMode(*fxFlag)
		if !ok {
			fatalf("unknown -fx %q (valid: auto, ripple, flow, contours, accent, relief, swirl, wave, kaleido, glitch, shatter, pixelate, chroma, shimmer, pulse, scanline, still)", *fxFlag)
		}
	}
	spec, ok := ParseSpectrumMode(*specFlag)
	if !ok {
		fatalf("unknown -spec %q (valid: bars, mirror, wave, off)", *specFlag)
	}
	theme := parseTheme(*themeFlag)
	fps := clampInt(*fpsFlag, 1, 120)

	inputPath := ""
	if flag.NArg() > 0 {
		inputPath = flag.Arg(0)
	} else {
		inputPath = detectDefaultCover()
	}

	var cover *CoverImage
	var err error
	if inputPath != "" {
		cover, err = LoadCover(inputPath)
		if err != nil {
			fatalf("error loading %s: %v", inputPath, err)
		}
	} else {
		cover = NewDemoCover()
	}

	fxNotice := ""
	if autoFX {
		var ok bool
		fx, ok = ParseFXMode(cover.SuggestFXName())
		if !ok {
			fx = FXFlow
		}
		fxNotice = fmt.Sprintf("auto fx (%d/%d): %s", int(fx)+1, int(fxCount), fx.String())
	}

	audioPath := *audioFlag
	if audioPath == "" && inputPath != "" && IsAudioFile(inputPath) {
		audioPath = inputPath
	}
	if audioPath != "" && cover.Track.Duration == 0 {
		cover.Track = ProbeAudioMetadata(audioPath, cover.Track)
	}

	aspect := *aspectFlag
	if aspect <= 0 {
		aspect = CellPixelAspect()
	}
	pxW, pxH := TermSizePixels()

	ramp := DefaultASCIIRamp
	if *simpleFlag {
		ramp = SimpleASCIIRamp
	}
	cfg := RenderConfig{
		Mode:       mode,
		Layout:     layout,
		FX:         fx,
		FXStrength: clampRange(float32(*fxStrengthFlag), 0.25, 2.0),
		Spectrum:   spec,
		Theme:      theme,
		Fill:       *fillFlag,
		ShowHUD:    !*noHUD,
		Contrast:   float32(*contrastFlag),
		Saturation: float32(*satFlag),
		Gamma:      float32(*gammaFlag),
		CellAspect: aspect,
		TermPxW:    pxW,
		TermPxH:    pxH,
		Ramp:       ramp,
	}

	renderer := NewRenderer(cover)
	cols, rows := resolveSize(*widthFlag, *heightFlag)
	bands := clampInt(cols/2, 16, 64)

	if *staticFlag {
		state := warmSynth(*bpmFlag, bands)
		out := renderer.Render(cols, rows, 0.52, state, cfg, false)
		_, _ = os.Stdout.Write(out)
		return
	}

	term := NewTerminal()
	if !term.IsTTY() {
		state := warmSynth(*bpmFlag, bands)
		out := renderer.Render(cols, rows, 0.52, state, cfg, false)
		_, _ = os.Stdout.Write(out)
		return
	}

	// Auto-detect Kitty graphics protocol for literal HD pixel clarity without zooming out.
	if autoMode {
		if term.DetectKittyGraphics() {
			cfg.Mode = ModeHD
			cfg.Notice = "auto: hd pixel mode"
		} else {
			cfg.Mode = ModeQuad
			cfg.Notice = "auto: 2x2 quad mode"
		}
		if autoFX {
			cfg.Notice += " · " + fxNotice
		} else if cfg.Mode == ModeHD {
			cfg.Notice += " (press m to switch)"
		} else {
			cfg.Notice += " (press m/3 for braille)"
		}
	} else if autoFX {
		cfg.Notice = fxNotice
	}

	var src AudioSource
	liveActive := false
	synthFallback := func() AudioSource {
		return NewSynthSource(*bpmFlag, bands)
	}

	switch {
	case audioPath != "":
		fs, ferr := NewFileAudioSource(audioPath, cover.Track.Duration, !*noPlay, bands)
		if ferr != nil {
			cfg.Notice = "audio disabled: " + ferr.Error()
			src = synthFallback()
		} else {
			src = fs
		}
	case *liveFlag:
		ls, lerr := NewLiveAudioSource(bands)
		if lerr != nil {
			cfg.Notice = "live audio unavailable; using synth groove"
			src = synthFallback()
		} else {
			src = ls
			liveActive = true
		}
	default:
		src = synthFallback()
	}
	defer func() {
		if src != nil {
			src.Close()
		}
	}()

	if err := term.Enter(); err != nil {
		fatalf("terminal init failed: %v", err)
	}
	defer term.Restore()

	keys := term.StartKeyReader()
	sigWinch := make(chan os.Signal, 2)
	signal.Notify(sigWinch, syscall.SIGWINCH)
	sigQuit := make(chan os.Signal, 2)
	signal.Notify(sigQuit, os.Interrupt, syscall.SIGTERM)

	frameInterval := time.Second / time.Duration(fps)
	ticker := time.NewTicker(frameInterval)
	defer ticker.Stop()

	var mprisTick <-chan time.Time
	var mprisTicker *time.Ticker
	if liveActive {
		mprisTicker = time.NewTicker(3 * time.Second)
		mprisTick = mprisTicker.C
		defer mprisTicker.Stop()
		go refreshMPRIS(cover)
	}

	start := time.Now()
	lastFrame := start
	animTime := 0.0
	paused := false
	autoCycle := *fxCycleFlag > 0
	cycleInterval := time.Duration(*fxCycleFlag * float64(time.Second))
	if cycleInterval <= 0 {
		cycleInterval = 6 * time.Second
	}
	nextCycle := start.Add(cycleInterval)
	noticeUntil := time.Time{}
	if cfg.Notice != "" {
		noticeUntil = time.Now().Add(3500 * time.Millisecond)
	}

	setNotice := func(msg string) {
		cfg.Notice = msg
		noticeUntil = time.Now().Add(2 * time.Second)
	}

	firstState := src.Update(animTime, 0.033, bands)
	_, _ = os.Stdout.Write(renderer.Render(cols, rows, animTime, firstState, cfg, true))

	for {
		select {
		case <-sigQuit:
			return

		case <-sigWinch:
			if *widthFlag <= 0 || *heightFlag <= 0 {
				cols, rows = resolveSize(*widthFlag, *heightFlag)
				if *aspectFlag <= 0 {
					cfg.CellAspect = CellPixelAspect()
				}
				cfg.TermPxW, cfg.TermPxH = TermSizePixels()
				bands = clampInt(cols/2, 16, 64)
				renderer.Invalidate()
			}

		case <-mprisTick:
			if liveActive {
				go refreshMPRIS(cover)
			}

		case k := <-keys:
			switch k.Type {
			case KeyCtrlC, KeyEsc:
				return
			case KeySpace:
				paused = !paused
				if paused {
					setNotice("paused")
				} else {
					setNotice("resumed")
				}
			case KeyChar:
				switch k.Char {
				case 'q', 'Q':
					return
				case 'm', 'M':
					cfg.Mode = (cfg.Mode + 1) % modeCount
					setNotice("mode: " + cfg.Mode.String())
				case '1':
					cfg.Mode = ModeHD
					setNotice("mode: hd (kitty pixels)")
				case '2':
					cfg.Mode = ModeQuad
					setNotice("mode: quad (2x2)")
				case '3':
					cfg.Mode = ModeBraille
					setNotice("mode: braille (2x4)")
				case '4':
					cfg.Mode = ModeHalfBlock
					setNotice("mode: halfblock")
				case '5':
					cfg.Mode = ModeColorASCII
					setNotice("mode: color-ascii")
				case '6':
					cfg.Mode = ModeFlowASCII
					setNotice("mode: flow-ascii")
				case '7':
					cfg.Mode = ModeMono
					setNotice("mode: mono")
				case 'v', 'V':
					cfg.Layout = (cfg.Layout + 1) % layoutCount
					setNotice("layout: " + cfg.Layout.String())
				case 'e':
					cfg.FX = (cfg.FX + 1) % fxCount
					setNotice(fmt.Sprintf("fx (%d/%d): %s", int(cfg.FX)+1, int(fxCount), cfg.FX.String()))
				case 'E':
					cfg.FX = (cfg.FX - 1 + fxCount) % fxCount
					setNotice(fmt.Sprintf("fx (%d/%d): %s", int(cfg.FX)+1, int(fxCount), cfg.FX.String()))
				case 'a', 'A':
					autoCycle = !autoCycle
					nextCycle = time.Now().Add(cycleInterval)
					if autoCycle {
						setNotice(fmt.Sprintf("fx auto-cycle: on (%.0fs)", cycleInterval.Seconds()))
					} else {
						setNotice("fx auto-cycle: off")
					}
				case '[':
					cfg.FXStrength = clampRange(cfg.FXStrength-0.15, 0.25, 2.0)
					setNotice(fmt.Sprintf("fx strength: %.2f", cfg.FXStrength))
				case ']':
					cfg.FXStrength = clampRange(cfg.FXStrength+0.15, 0.25, 2.0)
					setNotice(fmt.Sprintf("fx strength: %.2f", cfg.FXStrength))
				case 's', 'S':
					cfg.Spectrum = (cfg.Spectrum + 1) % specCount
					setNotice("spectrum: " + cfg.Spectrum.String())
				case 'c', 'C':
					cfg.Theme = (cfg.Theme + 1) % themeCount
					setNotice("theme: " + cfg.Theme.String())
				case 'b', 'B':
					cfg.Fill = !cfg.Fill
					if cfg.Fill {
						setNotice("crop: fill")
					} else {
						setNotice("crop: fit")
					}
				case 'h', 'H':
					cfg.ShowHUD = !cfg.ShowHUD
				case 'r', 'R':
					if cfg.Ramp == DefaultASCIIRamp {
						cfg.Ramp = SimpleASCIIRamp
						setNotice("ramp: simple")
					} else {
						cfg.Ramp = DefaultASCIIRamp
						setNotice("ramp: detailed")
					}
				case 'p', 'P':
					paused = !paused
				case '+', '=':
					cfg.Contrast = clampRange(cfg.Contrast+0.08, 0.7, 2.0)
					cfg.Saturation = clampRange(cfg.Saturation+0.10, 0.0, 2.4)
					setNotice(fmt.Sprintf("contrast %.2f · sat %.2f", cfg.Contrast, cfg.Saturation))
				case '-', '_':
					cfg.Contrast = clampRange(cfg.Contrast-0.08, 0.7, 2.0)
					cfg.Saturation = clampRange(cfg.Saturation-0.10, 0.0, 2.4)
					setNotice(fmt.Sprintf("contrast %.2f · sat %.2f", cfg.Contrast, cfg.Saturation))
				case 'l', 'L':
					src.Close()
					if liveActive {
						liveActive = false
						if mprisTicker != nil {
							mprisTicker.Stop()
							mprisTick = nil
						}
						src = synthFallback()
						setNotice("source: synth groove")
					} else {
						ls, lerr := NewLiveAudioSource(bands)
						if lerr != nil {
							src = synthFallback()
							setNotice("live audio unavailable; staying on synth")
						} else {
							src = ls
							liveActive = true
							mprisTicker = time.NewTicker(3 * time.Second)
							mprisTick = mprisTicker.C
							go refreshMPRIS(cover)
							setNotice("source: live system audio")
						}
					}
				}
			}

		case now := <-ticker.C:
			dt := now.Sub(lastFrame).Seconds()
			lastFrame = now
			if dt <= 0 || dt > 0.25 {
				dt = frameInterval.Seconds()
			}
			if !paused {
				animTime += dt
				if autoCycle && now.After(nextCycle) {
					// Cycle through animated effects, skipping still.
					cfg.FX = (cfg.FX + 1) % (fxCount - 1)
					setNotice(fmt.Sprintf("fx (%d/%d): %s", int(cfg.FX)+1, int(fxCount), cfg.FX.String()))
					nextCycle = now.Add(cycleInterval)
				}
			}
			if cfg.Notice != "" && now.After(noticeUntil) {
				cfg.Notice = ""
			}
			state := src.Update(animTime, dt, bands)
			state.Paused = paused
			_, _ = os.Stdout.Write(renderer.Render(cols, rows, animTime, state, cfg, true))
		}
	}
}

func warmSynth(bpm float64, bands int) AudioState {
	synth := NewSynthSource(bpm, bands)
	var state AudioState
	for i := 0; i < 18; i++ {
		t := float64(i) * 0.03
		state = synth.Update(t, 0.03, bands)
	}
	return state
}

func refreshMPRIS(cover *CoverImage) {
	if title, artist, ok := PollMPRIS(); ok {
		cover.Track.Title = title
		cover.Track.Artist = artist
	}
}

func resolveSize(w, h int) (int, int) {
	tc, tr := TermSize()
	if w > 0 {
		tc = w
	}
	if h > 0 {
		tr = h
	}
	return tc, tr
}

func detectDefaultCover() string {
	entries, err := os.ReadDir(".")
	if err != nil {
		return ""
	}
	var fallbackAudio string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		ext := strings.ToLower(filepath.Ext(name))
		switch ext {
		case ".jpg", ".jpeg", ".png", ".webp", ".avif":
			return name
		}
		if fallbackAudio == "" && IsAudioFile(name) {
			fallbackAudio = name
		}
	}
	return fallbackAudio
}

func parseTheme(s string) ColorTheme {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "vivid":
		return ThemeVivid
	case "synthwave", "synth", "neon":
		return ThemeSynthwave
	case "emerald", "green", "matrix":
		return ThemeEmerald
	case "amber", "gold", "warm":
		return ThemeAmber
	default:
		return ThemeCover
	}
}

func clampRange(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
