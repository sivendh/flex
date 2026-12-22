package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// KeyType represents decoded terminal keyboard input.
type KeyType int

const (
	KeyNone KeyType = iota
	KeyChar
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeySpace
	KeyEsc
	KeyEnter
	KeyCtrlC
	KeyResize
)

type Key struct {
	Type KeyType
	Char rune
}

// Terminal manages raw mode, alt-screen, cursor visibility, and key events.
type Terminal struct {
	mu       sync.Mutex
	fd       int
	orig     *syscall.Termios
	alt      bool
	raw      bool
	restored bool
	stopCh   chan struct{}
}

func NewTerminal() *Terminal {
	return &Terminal{
		fd:     int(os.Stdin.Fd()),
		stopCh: make(chan struct{}),
	}
}

// linuxWinsize mirrors struct winsize from <sys/ioctl.h>.
type linuxWinsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

func (t *Terminal) IsTTY() bool {
	var ws linuxWinsize
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		os.Stdout.Fd(),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&ws)),
	)
	return errno == 0
}

// Size returns terminal width (cols) and height (rows).
func TermSize() (int, int) {
	var ws linuxWinsize
	for _, fd := range []uintptr{os.Stdout.Fd(), os.Stdin.Fd(), os.Stderr.Fd()} {
		_, _, errno := syscall.Syscall(
			syscall.SYS_IOCTL,
			fd,
			uintptr(syscall.TIOCGWINSZ),
			uintptr(unsafe.Pointer(&ws)),
		)
		if errno == 0 && ws.Col > 0 && ws.Row > 0 {
			return int(ws.Col), int(ws.Row)
		}
	}
	return 100, 32
}

// TermSizePixels returns pixel dimensions (width, height) from TIOCGWINSZ if reported.
func TermSizePixels() (int, int) {
	var ws linuxWinsize
	for _, fd := range []uintptr{os.Stdout.Fd(), os.Stdin.Fd(), os.Stderr.Fd()} {
		_, _, errno := syscall.Syscall(
			syscall.SYS_IOCTL,
			fd,
			uintptr(syscall.TIOCGWINSZ),
			uintptr(unsafe.Pointer(&ws)),
		)
		if errno == 0 && ws.Xpixel > 0 && ws.Ypixel > 0 {
			return int(ws.Xpixel), int(ws.Ypixel)
		}
	}
	return 0, 0
}

// CellPixelAspect returns the terminal's actual glyph width/height aspect ratio when reported,
// falling back to 0.50 for typical monospace fonts.
func CellPixelAspect() float64 {
	var ws linuxWinsize
	for _, fd := range []uintptr{os.Stdout.Fd(), os.Stdin.Fd(), os.Stderr.Fd()} {
		_, _, errno := syscall.Syscall(
			syscall.SYS_IOCTL,
			fd,
			uintptr(syscall.TIOCGWINSZ),
			uintptr(unsafe.Pointer(&ws)),
		)
		if errno == 0 && ws.Col > 0 && ws.Row > 0 && ws.Xpixel > 0 && ws.Ypixel > 0 {
			cw := float64(ws.Xpixel) / float64(ws.Col)
			ch := float64(ws.Ypixel) / float64(ws.Row)
			if ch > 0 {
				a := cw / ch
				if a >= 0.30 && a <= 0.80 {
					return a
				}
			}
		}
	}
	return 0.50
}

// DetectKittyGraphics probes whether the connected terminal supports the Kitty graphics protocol.
// Must be called before StartKeyReader while in raw mode (or temporarily sets raw mode itself).
func (t *Terminal) DetectKittyGraphics() bool {
	if !t.IsTTY() {
		return false
	}
	// Fast negative for obviously non-graphic terms.
	termEnv := strings.ToLower(os.Getenv("TERM"))
	if termEnv == "" || termEnv == "dumb" || termEnv == "linux" {
		return false
	}

	// Temporarily enable non-canonical timed reads so query cannot hang.
	var orig syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(t.fd), uintptr(syscall.TCGETS), uintptr(unsafe.Pointer(&orig)))
	if errno != 0 {
		return false
	}
	probe := orig
	probe.Lflag &^= syscall.ECHO | syscall.ICANON
	probe.Cc[syscall.VMIN] = 0
	probe.Cc[syscall.VTIME] = 1 // 100ms per read
	_, _, _ = syscall.Syscall(syscall.SYS_IOCTL, uintptr(t.fd), uintptr(syscall.TCSETS), uintptr(unsafe.Pointer(&probe)))
	defer func() {
		_, _, _ = syscall.Syscall(syscall.SYS_IOCTL, uintptr(t.fd), uintptr(syscall.TCSETS), uintptr(unsafe.Pointer(&orig)))
	}()

	// Send Kitty query + DA1 sentinel; terminal replies to Kitty first if supported, then DA1.
	_, _ = os.Stdout.WriteString("\x1b_Gi=31,s=1,v=1,a=q,t=d,f=24;AAAA\x1b\\\x1b[c")

	var resp strings.Builder
	buf := make([]byte, 128)
	deadline := time.Now().Add(250 * time.Millisecond)
	for time.Now().Before(deadline) {
		n, err := os.Stdin.Read(buf)
		if n > 0 {
			resp.Write(buf[:n])
			s := resp.String()
			if strings.Contains(s, "\x1b_Gi=31;OK") {
				// Drain trailing DA1 if not arrived yet briefly.
				if !strings.Contains(s, "c") {
					n2, _ := os.Stdin.Read(buf)
					if n2 > 0 {
						resp.Write(buf[:n2])
					}
				}
				return true
			}
			// DA1 response ends with 'c' after "\x1b[?".
			if strings.Contains(s, "\x1b[?") && strings.Contains(s, "c") {
				return false
			}
		} else if err != nil {
			break
		}
	}
	return strings.Contains(resp.String(), "\x1b_Gi=31;OK")
}

// Enter switches into raw mode, alternate screen, hides cursor, and enables mouse/sync safety.
func (t *Terminal) Enter() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	var termios syscall.Termios
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(t.fd),
		uintptr(syscall.TCGETS),
		uintptr(unsafe.Pointer(&termios)),
	)
	if errno == 0 {
		origCopy := termios
		t.orig = &origCopy

		// Raw-ish mode: no echo, no canonical buffering, handle Ctrl+C cleanly via KeyCtrlC,
		// keep OPOST off so \r\n is explicit (we emit \r\n or cursor moves explicitly).
		termios.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP | syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
		termios.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
		termios.Oflag &^= syscall.OPOST
		termios.Cflag &^= syscall.CSIZE | syscall.PARENB
		termios.Cflag |= syscall.CS8
		termios.Cc[syscall.VMIN] = 1
		termios.Cc[syscall.VTIME] = 0

		_, _, errno = syscall.Syscall(
			syscall.SYS_IOCTL,
			uintptr(t.fd),
			uintptr(syscall.TCSETS),
			uintptr(unsafe.Pointer(&termios)),
		)
		if errno != 0 {
			return fmt.Errorf("failed to enable raw mode: %w", errno)
		}
		t.raw = true
	}

	// Alternate screen + hide cursor + clear screen.
	_, _ = os.Stdout.WriteString("\x1b[?1049h\x1b[?25l\x1b[2J\x1b[H")
	t.alt = true
	t.restored = false
	return nil
}

// Restore returns the terminal to its previous state safely (idempotent).
func (t *Terminal) Restore() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.restored {
		return
	}
	t.restored = true
	select {
	case <-t.stopCh:
	default:
		close(t.stopCh)
	}
	if t.alt {
		// Clear any active Kitty graphics images before exiting alternate screen.
		_, _ = os.Stdout.WriteString("\x1b_Ga=d,d=A,q=2\x1b\\\x1b[0m\x1b[?25h\x1b[?1049l")
		t.alt = false
	}
	if t.raw && t.orig != nil {
		_, _, _ = syscall.Syscall(
			syscall.SYS_IOCTL,
			uintptr(t.fd),
			uintptr(syscall.TCSETS),
			uintptr(unsafe.Pointer(t.orig)),
		)
		t.raw = false
	}
}

// StartKeyReader reads stdin bytes in a background goroutine and sends decoded Keys.
func (t *Terminal) StartKeyReader() <-chan Key {
	ch := make(chan Key, 32)
	go func() {
		buf := make([]byte, 32)
		for {
			select {
			case <-t.stopCh:
				return
			default:
			}
			n, err := os.Stdin.Read(buf)
			if err != nil || n == 0 {
				return
			}
			for i := 0; i < n; {
				b := buf[i]
				switch {
				case b == 3: // Ctrl+C
					ch <- Key{Type: KeyCtrlC}
					i++
				case b == ' ':
					ch <- Key{Type: KeySpace}
					i++
				case b == '\r' || b == '\n':
					ch <- Key{Type: KeyEnter}
					i++
				case b == 27: // Escape sequence
					if i+2 < n && buf[i+1] == '[' {
						switch buf[i+2] {
						case 'A':
							ch <- Key{Type: KeyUp}
						case 'B':
							ch <- Key{Type: KeyDown}
						case 'C':
							ch <- Key{Type: KeyRight}
						case 'D':
							ch <- Key{Type: KeyLeft}
						}
						i += 3
					} else {
						ch <- Key{Type: KeyEsc}
						i++
					}
				case b >= 32 && b < 127:
					ch <- Key{Type: KeyChar, Char: rune(b)}
					i++
				default:
					i++
				}
			}
		}
	}()
	return ch
}
