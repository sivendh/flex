package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"math/cmplx"
	"os/exec"
	"strings"
	"sync"
	"time"
)

const (
	fftSize    = 1024
	sampleRate = 44100
)

// AudioState holds smoothed real-time spectrum bands and beat detectors.
type AudioState struct {
	Bands      []float32 // normalized [0, 1]
	Peaks      []float32 // peak-hold caps [0, 1]
	Bass       float32
	Mid        float32
	Treble     float32
	Energy     float32
	Beat       float32 // impulse decaying from 1 on detected kicks/beats
	Progress   float64 // seconds elapsed (if known)
	Duration   float64 // seconds total (0 if unknown)
	SourceName string
	Status     string
	Paused     bool
}

// SpectrumAnalyzer performs pure-Go Hann-windowed radix-2 FFT and smooth band mapping.
type SpectrumAnalyzer struct {
	numBands int
	window   []float64
	work     []complex128
	bands    []float32
	peaks    []float32
	peakHold []int
	bassAvg  float32
	bass     float32
	mid      float32
	treble   float32
	energy   float32
	beat     float32
}

func NewSpectrumAnalyzer(numBands int) *SpectrumAnalyzer {
	if numBands < 8 {
		numBands = 8
	}
	win := make([]float64, fftSize)
	for i := 0; i < fftSize; i++ {
		win[i] = 0.5 * (1.0 - math.Cos(2.0*math.Pi*float64(i)/float64(fftSize-1)))
	}
	return &SpectrumAnalyzer{
		numBands: numBands,
		window:   win,
		work:     make([]complex128, fftSize),
		bands:    make([]float32, numBands),
		peaks:    make([]float32, numBands),
		peakHold: make([]int, numBands),
	}
}

func (a *SpectrumAnalyzer) ResizeBands(numBands int) {
	if numBands < 8 || numBands == a.numBands {
		return
	}
	a.numBands = numBands
	a.bands = make([]float32, numBands)
	a.peaks = make([]float32, numBands)
	a.peakHold = make([]int, numBands)
}

// ProcessPCM analyzes fftSize samples of mono float32 PCM and updates smoothed bands & beat energy.
func (a *SpectrumAnalyzer) ProcessPCM(samples []float32, dt float64) {
	for i := 0; i < fftSize; i++ {
		var s float64
		if i < len(samples) {
			s = float64(samples[i])
		}
		a.work[i] = complex(s*a.window[i], 0)
	}
	fftInPlace(a.work)

	half := fftSize / 2
	// Map FFT bins logarithmically from ~35 Hz to ~14 kHz.
	const minFreq = 35.0
	const maxFreq = 14000.0
	logMin := math.Log(minFreq)
	logMax := math.Log(maxFreq)

	rawBands := make([]float32, a.numBands)
	for b := 0; b < a.numBands; b++ {
		f0 := math.Exp(logMin + (logMax-logMin)*float64(b)/float64(a.numBands))
		f1 := math.Exp(logMin + (logMax-logMin)*float64(b+1)/float64(a.numBands))
		bin0 := int(f0 * fftSize / sampleRate)
		bin1 := int(math.Ceil(f1 * fftSize / sampleRate))
		if bin0 < 1 {
			bin0 = 1
		}
		if bin1 <= bin0 {
			bin1 = bin0 + 1
		}
		if bin1 > half {
			bin1 = half
		}
		var sum float64
		for k := bin0; k < bin1; k++ {
			sum += cmplx.Abs(a.work[k])
		}
		avg := sum / float64(bin1-bin0)
		// Subtle treble tilt compensation + soft compression.
		tilt := 1.0 + 1.8*float64(b)/float64(a.numBands)
		val := float32(math.Log1p(avg*0.36*tilt) / 2.2)
		rawBands[b] = clamp01(val)
	}

	a.applyRawBands(rawBands, dt)
}

func (a *SpectrumAnalyzer) applyRawBands(raw []float32, dt float64) {
	if dt <= 0 || dt > 0.25 {
		dt = 0.033
	}
	attack := float32(1.0 - math.Exp(-dt*24.0))
	decay := float32(1.0 - math.Exp(-dt*7.5))
	peakDrop := float32(dt * 0.48)

	var bassSum, midSum, trebSum float32
	bassEnd := a.numBands / 5
	if bassEnd < 1 {
		bassEnd = 1
	}
	midEnd := (a.numBands * 3) / 5
	if midEnd <= bassEnd {
		midEnd = bassEnd + 1
	}

	for i := 0; i < a.numBands; i++ {
		target := raw[i]
		if target > a.bands[i] {
			a.bands[i] += (target - a.bands[i]) * attack
		} else {
			a.bands[i] += (target - a.bands[i]) * decay
		}
		if a.bands[i] >= a.peaks[i] {
			a.peaks[i] = a.bands[i]
			a.peakHold[i] = 8
		} else if a.peakHold[i] > 0 {
			a.peakHold[i]--
		} else {
			a.peaks[i] -= peakDrop
			if a.peaks[i] < a.bands[i] {
				a.peaks[i] = a.bands[i]
			}
		}

		if i < bassEnd {
			bassSum += a.bands[i]
		} else if i < midEnd {
			midSum += a.bands[i]
		} else {
			trebSum += a.bands[i]
		}
	}

	a.bass = bassSum / float32(bassEnd)
	a.mid = midSum / float32(midEnd-bassEnd)
	if a.numBands > midEnd {
		a.treble = trebSum / float32(a.numBands-midEnd)
	} else {
		a.treble = a.mid
	}
	a.energy = clamp01(0.5*a.bass + 0.35*a.mid + 0.15*a.treble)

	// Adaptive beat pulse tracker.
	a.bassAvg += (a.bass - a.bassAvg) * float32(1.0-math.Exp(-dt*2.4))
	if a.bass > a.bassAvg*1.26 && a.bass > 0.25 && a.beat < 0.45 {
		a.beat = 1.0
	} else {
		a.beat *= float32(math.Exp(-dt * 8.0))
		if a.beat < 0.01 {
			a.beat = 0
		}
	}
}

func (a *SpectrumAnalyzer) State(name, status string, progress, duration float64, paused bool) AudioState {
	return AudioState{
		Bands:      a.bands,
		Peaks:      a.peaks,
		Bass:       a.bass,
		Mid:        a.mid,
		Treble:     a.treble,
		Energy:     a.energy,
		Beat:       a.beat,
		Progress:   progress,
		Duration:   duration,
		SourceName: name,
		Status:     status,
		Paused:     paused,
	}
}

// fftInPlace computes an iterative radix-2 Cooley-Tukey FFT on a power-of-2 slice.
func fftInPlace(buf []complex128) {
	n := len(buf)
	if n <= 1 {
		return
	}
	// Bit-reversal permutation.
	j := 0
	for i := 1; i < n; i++ {
		bit := n >> 1
		for j&bit != 0 {
			j ^= bit
			bit >>= 1
		}
		j |= bit
		if i < j {
			buf[i], buf[j] = buf[j], buf[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		half := size >> 1
		angle := -2.0 * math.Pi / float64(size)
		wStep := complex(math.Cos(angle), math.Sin(angle))
		for start := 0; start < n; start += size {
			w := complex(1, 0)
			for k := 0; k < half; k++ {
				u := buf[start+k]
				v := buf[start+k+half] * w
				buf[start+k] = u + v
				buf[start+k+half] = u - v
				w *= wStep
			}
		}
	}
}

// AudioSource feeds AudioState snapshots every frame.
type AudioSource interface {
	Update(t, dt float64, bands int) AudioState
	Close()
}

// SynthSource creates a lush psychedelic pulse synced to BPM when viewing a cover image.
type SynthSource struct {
	BPM      float64
	Analyzer *SpectrumAnalyzer
	raw      []float32
}

func NewSynthSource(bpm float64, bands int) *SynthSource {
	if bpm <= 0 {
		bpm = 118
	}
	return &SynthSource{
		BPM:      bpm,
		Analyzer: NewSpectrumAnalyzer(bands),
		raw:      make([]float32, bands),
	}
}

func (s *SynthSource) Update(t, dt float64, bands int) AudioState {
	s.Analyzer.ResizeBands(bands)
	if len(s.raw) != bands {
		s.raw = make([]float32, bands)
	}
	beatPeriod := 60.0 / s.BPM
	phase := math.Mod(t, beatPeriod) / beatPeriod
	barPhase := math.Mod(t, beatPeriod*4.0) / (beatPeriod * 4.0)

	// Four-on-the-floor warm kick + snappy off-beat clap/snare + shimmering hats.
	kick := math.Exp(-phase * 6.5)
	snarePhase := math.Mod(barPhase+0.25, 0.5)
	snare := math.Exp(-snarePhase * 24.0)
	hatPhase := math.Mod(phase*2.0, 1.0)
	hat := math.Exp(-hatPhase * 12.0)

	for i := 0; i < bands; i++ {
		u := float64(i) / float64(maxInt(1, bands-1))
		bassShape := math.Exp(-u*3.6) * (0.35 + 0.65*kick)
		midWave := math.Exp(-math.Pow((u-0.44+0.14*math.Sin(t*0.9))/0.26, 2)) * (0.34 + 0.52*snare + 0.28*math.Sin(t*3.1+u*9.0))
		trebSparkle := math.Exp(-math.Pow((u-0.78)/0.24, 2)) * (0.20 + 0.52*hat*(0.5+0.5*math.Sin(t*13.0+u*21.0)))
		ripple := 0.20 * (0.5 + 0.5*math.Sin(u*14.0-t*4.5)) * (0.5 + 0.5*math.Cos(t*1.1+u*5.0))
		s.raw[i] = clamp01(float32(bassShape + midWave + trebSparkle + ripple))
	}
	s.Analyzer.applyRawBands(s.raw, dt)
	return s.Analyzer.State(fmt.Sprintf("synth groove %.0f BPM", s.BPM), "", 0, 0, false)
}

func (s *SynthSource) Close() {}

// PCMStreamSource wraps a streaming float32 PCM process (ffmpeg, parec, pw-record).
type PCMStreamSource struct {
	mu       sync.Mutex
	ring     []float32
	writePos int
	filled   int
	done     bool
	errMsg   string
	name     string
	duration float64
	start    time.Time

	decodeCmd *exec.Cmd
	playCmd   *exec.Cmd
	analyzer  *SpectrumAnalyzer
	windowBuf []float32
}

func newPCMStreamSource(name string, duration float64, decodeCmd *exec.Cmd, playCmd *exec.Cmd, bands int) (*PCMStreamSource, error) {
	stdout, err := decodeCmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := decodeCmd.Start(); err != nil {
		return nil, err
	}
	if playCmd != nil {
		_ = playCmd.Start()
	}
	src := &PCMStreamSource{
		ring:      make([]float32, fftSize*4),
		name:      name,
		duration:  duration,
		start:     time.Now(),
		decodeCmd: decodeCmd,
		playCmd:   playCmd,
		analyzer:  NewSpectrumAnalyzer(bands),
		windowBuf: make([]float32, fftSize),
	}

	go src.readLoop(stdout)
	return src, nil
}

func (p *PCMStreamSource) readLoop(r io.ReadCloser) {
	defer r.Close()
	buf := make([]byte, 4096)
	samplePace := strings.Contains(p.name, "audio file")
	var totalSamples int64

	for {
		n, err := r.Read(buf)
		if n > 0 {
			aligned := n - (n % 4)
			p.mu.Lock()
			for i := 0; i < aligned; i += 4 {
				bits := binary.LittleEndian.Uint32(buf[i : i+4])
				sample := math.Float32frombits(bits)
				p.ring[p.writePos] = sample
				p.writePos = (p.writePos + 1) % len(p.ring)
				if p.filled < len(p.ring) {
					p.filled++
				}
				totalSamples++
			}
			p.mu.Unlock()

			// Pace offline file decoding to match wall-clock playback so FFT stays synced.
			if samplePace {
				expected := time.Duration(float64(totalSamples) / float64(sampleRate) * float64(time.Second))
				elapsed := time.Since(p.start)
				if expected > elapsed+15*time.Millisecond {
					time.Sleep(expected - elapsed)
				}
			}
		}
		if err != nil {
			p.mu.Lock()
			p.done = true
			if err != io.EOF {
				p.errMsg = err.Error()
			}
			p.mu.Unlock()
			return
		}
	}
}

func (p *PCMStreamSource) Update(_ float64, dt float64, bands int) AudioState {
	p.analyzer.ResizeBands(bands)
	p.mu.Lock()
	filled := p.filled
	done := p.done
	errMsg := p.errMsg
	if filled >= fftSize {
		start := (p.writePos - fftSize + len(p.ring)) % len(p.ring)
		for i := 0; i < fftSize; i++ {
			p.windowBuf[i] = p.ring[(start+i)%len(p.ring)]
		}
	} else {
		for i := range p.windowBuf {
			p.windowBuf[i] = 0
		}
	}
	p.mu.Unlock()

	p.analyzer.ProcessPCM(p.windowBuf, dt)
	elapsed := time.Since(p.start).Seconds()
	if p.duration > 0 && elapsed > p.duration {
		elapsed = p.duration
	}
	status := ""
	if errMsg != "" {
		status = "stream stopped: " + errMsg
	} else if done && p.duration == 0 {
		status = "audio stream ended"
	}
	return p.analyzer.State(p.name, status, elapsed, p.duration, false)
}

func (p *PCMStreamSource) Alive() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return !p.done || p.filled > 0
}

func (p *PCMStreamSource) Close() {
	if p.decodeCmd != nil && p.decodeCmd.Process != nil {
		_ = p.decodeCmd.Process.Kill()
		_, _ = p.decodeCmd.Process.Wait()
	}
	if p.playCmd != nil && p.playCmd.Process != nil {
		_ = p.playCmd.Process.Kill()
		_, _ = p.playCmd.Process.Wait()
	}
}

// NewFileAudioSource decodes audioPath with ffmpeg and plays it with ffplay/mpv if available.
func NewFileAudioSource(audioPath string, duration float64, playAudio bool, bands int) (*PCMStreamSource, error) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return nil, fmt.Errorf("ffmpeg required for audio file decoding: %w", err)
	}
	dec := exec.Command("ffmpeg", "-v", "error", "-i", audioPath, "-vn", "-ac", "1", "-ar", fmt.Sprintf("%d", sampleRate), "-f", "f32le", "-")
	var play *exec.Cmd
	if playAudio {
		if _, err := exec.LookPath("ffplay"); err == nil {
			play = exec.Command("ffplay", "-nodisp", "-autoexit", "-loglevel", "quiet", audioPath)
		} else if _, err := exec.LookPath("mpv"); err == nil {
			play = exec.Command("mpv", "--no-video", "--really-quiet", audioPath)
		}
	}
	return newPCMStreamSource("audio file", duration, dec, play, bands)
}

// NewLiveAudioSource captures system monitor audio via parec (PulseAudio/PipeWire) or pw-record.
func NewLiveAudioSource(bands int) (*PCMStreamSource, error) {
	if _, err := exec.LookPath("parec"); err == nil {
		cmd := exec.Command(
			"parec",
			"--format=float32le",
			fmt.Sprintf("--rate=%d", sampleRate),
			"--channels=1",
			"--latency-msec=35",
			"--device=@DEFAULT_MONITOR@",
		)
		src, err := newPCMStreamSource("live audio (parec)", 0, cmd, nil, bands)
		if err == nil {
			// Wait briefly to catch immediate connection errors.
			time.Sleep(80 * time.Millisecond)
			src.mu.Lock()
			failed := src.done
			src.mu.Unlock()
			if !failed {
				return src, nil
			}
			src.Close()
		}
	}
	if _, err := exec.LookPath("pw-record"); err == nil {
		cmd := exec.Command(
			"pw-record",
			fmt.Sprintf("--rate=%d", sampleRate),
			"--channels=1",
			"--format=f32",
			"-",
		)
		src, err := newPCMStreamSource("live audio (pw-record)", 0, cmd, nil, bands)
		if err == nil {
			time.Sleep(80 * time.Millisecond)
			src.mu.Lock()
			failed := src.done
			src.mu.Unlock()
			if !failed {
				return src, nil
			}
			src.Close()
		}
	}
	return nil, fmt.Errorf("no live audio monitor available (parec/pw-record failed)")
}

// PollMPRIS queries the active Linux MPRIS media player title/artist via gdbus if available.
func PollMPRIS() (title, artist string, ok bool) {
	if _, err := exec.LookPath("gdbus"); err != nil {
		return "", "", false
	}
	out, err := exec.Command("gdbus", "call", "--session", "--dest", "org.freedesktop.DBus", "--object-path", "/org/freedesktop/DBus", "--method", "org.freedesktop.DBus.ListNames").Output()
	if err != nil {
		return "", "", false
	}
	var player string
	for _, token := range strings.Split(string(out), "'") {
		if strings.HasPrefix(token, "org.mpris.MediaPlayer2.") {
			player = token
			break
		}
	}
	if player == "" {
		return "", "", false
	}
	metaOut, err := exec.Command("gdbus", "call", "--session", "--dest", player, "--object-path", "/org/mpris/MediaPlayer2", "--method", "org.freedesktop.DBus.Properties.Get", "org.mpris.MediaPlayer2.Player", "Metadata").Output()
	if err != nil {
		return "", "", false
	}
	text := string(metaOut)
	if idx := strings.Index(text, "'xesam:title': <'"); idx >= 0 {
		rest := text[idx+len("'xesam:title': <'"):]
		if end := strings.Index(rest, "'>"); end >= 0 {
			title = rest[:end]
		}
	}
	if idx := strings.Index(text, "'xesam:artist': <['"); idx >= 0 {
		rest := text[idx+len("'xesam:artist': <['"):]
		if end := strings.Index(rest, "']"); end >= 0 {
			artist = rest[:end]
		}
	}
	return title, artist, title != ""
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
