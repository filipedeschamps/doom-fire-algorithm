// Command fire-sixel renders the classic DOOM fire effect (as described in
// Fabien Sanglard's "How DOOM fire was done", PSX version) inside a terminal
// using the kitty graphics protocol.
//
// Algorithm (from https://fabiensanglard.net/doom_fire_psx/):
//   - A framebuffer of values in [0, 36] covers the screen.
//   - Index 0..36 index a palette going from white through yellow/orange/red
//     down to black.
//   - The bottom row is seeded with 36 (the "source" of the fire) and never
//     updated.
//   - Each pixel's heat propagates upward with a random decay and a random
//     sideways drift.
//
// The sources are split by purpose: fire.go (simulation), palette.go (color
// palettes), kitty.go (kitty graphics protocol encoding and probing),
// tty.go (raw-mode terminal plumbing).
package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	fireWidthMax  = 640
	fireHeightMax = 400
	fireMaxColor  = 36 // hottest palette index
	paletteSize   = fireMaxColor + 1
)

// controlsLine is drawn on the terminal's bottom row each frame (kept clear
// by placing the fire one row short). Kept short so it fits an 80-col
// terminal without wrapping.
const controlsLine = " ← → wind   ↑ ↓ heat   Home max / End burn out   b/g/s/r palette   q quit"

func main() {
	var (
		width   = flag.Int("width", 0, "screen width of the fire area in pixels (0 = fill the terminal)")
		height  = flag.Int("height", 0, "screen height of the fire area in pixels (0 = fill the terminal)")
		scale   = flag.Int("scale", 1, "screen pixels per fire pixel: fire auto-resolution shrinks as scale grows so the fire keeps filling the window (kitty scales the image via placement cells)")
		fps     = flag.Int("fps", 30, "frames per second")
		check   = flag.Bool("check", false, "report kitty graphics support and exit")
		showErr = flag.Bool("show-errors", false, "let the terminal report kitty graphics errors (q=1) and print them on exit")
		test    = flag.Bool("test", false, "display a 2x2 red test image and exit (bypasses the fire renderer)")
	)
	flag.Parse()

	if *check {
		if printProtocolCheck() == "" {
			os.Exit(1) // exit code 1: not supported
		}
		return
	}

	if *test {
		runKittyTestImage()
		return
	}

	if !probeProtocol() {
		fmt.Fprintln(os.Stderr, "warning: terminal did not acknowledge kitty graphics support; trying anyway (tmux? image-storage-limit=0?)")
	}

	// -width/-height are SCREEN dimensions of the fire area; 0 = fill the
	// terminal window (queried via TIOCGWINSZ), falling back to the 640x400
	// maximum when the size can't be determined (not a tty / no pixel size
	// reported). Fire resolution = screen size / scale: one fire pixel
	// occupies `zoom` screen pixels.
	zoom := *scale
	if zoom < 1 {
		zoom = 1
	}
	cols, rows, cellW, cellH, err := terminalSize()
	if err != nil || cols <= 0 || rows <= 0 {
		cols, rows = 0, 0
	}
	if cellW <= 0 || cellH <= 0 {
		// Terminal reports cell counts but not pixel sizes: assume a common
		// 10x20 px cell.
		cellW, cellH = 10, 20
	}
	sw, sh := *width, *height
	if sw <= 0 {
		if cols > 0 {
			sw = cols * cellW
		} else {
			sw = fireWidthMax * zoom
		}
	}
	if sh <= 0 {
		if rows > 0 {
			sh = rows * cellH
		} else {
			sh = fireHeightMax * zoom
		}
	}
	w, h := sw/zoom, sh/zoom // fire resolution in fire pixels
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if w > fireWidthMax {
		w = fireWidthMax
	}
	if h > fireHeightMax {
		h = fireHeightMax
	}
	// Display: the fire occupies sw×sh screen pixels. The image is
	// transmitted at the fire's own w×h and the terminal scales it into
	// cells spanning sw×sh screen pixels (kitty c/r placement).
	cellCols := (sw + cellW - 1) / cellW
	cellRows := (sh + cellH - 1) / cellH

	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	sim := newFire(w, h)
	frame := new(bytes.Buffer)

	// Enter alternate screen, hide cursor. Restore on Ctrl-C.
	fmt.Fprint(os.Stdout, "\x1b[?1049h\x1b[?25l")
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigs
		shutdown(*showErr)
		os.Exit(0)
	}()

	q := 2 // kitty quiet level: suppress all responses
	if *showErr {
		q = 1 // report errors (OK acks stay suppressed)
	}

	// Raw mode so arrow keys arrive immediately (cooked mode line-buffers).
	// ISIG stays off in raw mode, so Ctrl-C arrives as byte 0x03 and the key
	// reader handles quitting.
	if t, err := enterRaw(os.Stdin.Fd(), 1, 0); err == nil {
		savedTermios = t
	}

	// Key reader: translates escape sequences into wind/heat changes.
	go func() {
		const (
			windMax    = 800 // milli-units: ±8 pixels of drift per row
			windStep   = 25  // 0.25 per press: wind reacts slowly
			levelMax   = 10
			heatRepeat = 100 * time.Millisecond // ↑/↓ repeat rate while held
			windRepeat = 250 * time.Millisecond // ←/→ repeat rate while held (slower: wind is touchy)
		)
		var lastWind, lastHeat time.Time
		b := make([]byte, 32)
		for {
			n, err := os.Stdin.Read(b)
			if err != nil {
				return
			}
			for i := 0; i < n; i++ {
				switch c := b[i]; {
				case c == 'b' || c == 'B': // blue palette
					sim.pal.Store(1)
				case c == 'g' || c == 'G': // green palette
					sim.pal.Store(2)
				case c == 's' || c == 'S': // smoke palette (white->yellow->orange->red->grey->black)
					sim.pal.Store(3)
				case c == 'r' || c == 'R': // original fire palette
					sim.pal.Store(0)
				case c == 3 || c == 'q' || c == 'Q': // Ctrl-C, q
					shutdown(*showErr)
					os.Exit(0)
				case c == 0x1b && i+2 < n && (b[i+1] == '[' || b[i+1] == 'O'):
					now := time.Now()
					relightMax := func() { // Home semantics: relight + max heat
						if now.Sub(lastHeat) >= heatRepeat {
							lastHeat = now
							if !sim.lit.Load() {
								sim.ignite()
								sim.lit.Store(true)
							}
							sim.level.Store(levelMax)
						}
					}
					switch b[i+2] {
					case 'C': // right: wind right, gently
						if now.Sub(lastWind) >= windRepeat {
							lastWind = now
							if w := sim.windv.Load(); w < windMax {
								sim.windv.Store(w + windStep)
							}
						}
					case 'D': // left: wind left, gently
						if now.Sub(lastWind) >= windRepeat {
							lastWind = now
							if w := sim.windv.Load(); w > -windMax {
								sim.windv.Store(w - windStep)
							}
						}
					case 'A': // up: more heat (relights the fire if extinguished)
						if now.Sub(lastHeat) >= heatRepeat {
							lastHeat = now
							if !sim.lit.Load() {
								sim.ignite()
								sim.lit.Store(true)
							}
							if l := sim.level.Load(); l < levelMax {
								sim.level.Store(l + 1)
							}
						}
					case 'B': // down: less heat
						if now.Sub(lastHeat) >= heatRepeat {
							lastHeat = now
							if l := sim.level.Load(); l > 0 {
								sim.level.Store(l - 1)
							}
						}
					case 'H': // Home: max fire (relights if burnt out)
						relightMax()
					case 'F': // End: cut the fuel, let the fire burn out
						sim.extinguish()
					case '1', '7': // Home (CSI 1~/7~)
						if i+3 < n && b[i+3] == '~' {
							relightMax()
							i++
						}
					case '4', '8': // End (CSI 4~/8~)
						if i+3 < n && b[i+3] == '~' {
							sim.extinguish()
							i++
						}
					}
					i += 2 // consume the whole sequence
				}
			}
		}
	}()

	frameID := 0
	delay := time.Second / time.Duration(*fps)
	for {
		sim.doFire()
		px := sim.pixels
		// Placement cells scale the image to the full sw×sh fire area. Needed
		// even at zoom 1 whenever the fire resolution is capped at 640x400
		// but the terminal is larger — without c/r the image draws at its
		// native pixel size and the fire would not fill the window width.
		// One terminal row at the bottom is left free for the controls line.
		kc, kr := cellCols, cellRows
		if kr > 1 {
			kr--
		}

		frame.Reset()
		frame.WriteByte('\r')          // guard against wrap artifacts
		frame.WriteString("\x1b[1;1H") // home cursor: redraw in place
		prev := frameID
		frameID++
		sim.encodeKitty(frame, px, kc, kr, frameID, prev, q)
		// Status line on top of the (transparent) cold top rows.
		fmt.Fprintf(frame, "\x1b[1;1H\x1b[90m wind %+.1f  heat %d/10  %s \x1b[0m",
			float64(sim.windv.Load())/100, sim.level.Load(),
			paletteNames[sim.pal.Load()])
		// Controls line on the terminal's last row, kept clear by the
		// one-row-shorter image placement above.
		if rows > 0 {
			fmt.Fprintf(frame, "\x1b[%d;1H\x1b[90m%s\x1b[0m", rows, controlsLine)
		}

		out.Write(frame.Bytes())
		if out.Flush() != nil {
			return // stdout gone; exit quietly
		}
		time.Sleep(delay)
	}
}

// shutdown restores the terminal, reports any queued graphics error responses
// when -show-errors is on, and for kitty deletes every transmitted image so
// nothing lingers in the scrollback or image storage.
func shutdown(reportErrors bool) {
	restoreTermios()
	if reportErrors {
		for _, msg := range drainGraphicsErrors() {
			fmt.Fprintf(os.Stderr, "kitty graphics error: %s\n", msg)
		}
	}
	// Delete all transmitted images, then show cursor + leave alt screen.
	// Terminals without kitty graphics ignore the APC harmlessly.
	os.Stdout.WriteString("\x1b_Ga=d,d=A,q=2\x1b\\\x1b[?25h\x1b[?1049l")
}

// drainGraphicsErrors reads pending kitty graphics error responses from stdin
// (they only arrive when q=1). Each response looks like
// "\x1b_Gi=3;EINVAL:message\x1b\\"; the payload between ';' and ST is returned.
func drainGraphicsErrors() []string {
	fd := os.Stdin.Fd()
	old, err := enterRaw(fd, 0, 2) // 0.2 s read timeout
	if err != nil {
		return nil
	}
	defer tcSet(fd, old)

	var msgs []string
	buf := make([]byte, 4096)
	for {
		n, err := os.Stdin.Read(buf)
		if n == 0 || err != nil {
			break
		}
		for _, resp := range bytes.Split(buf[:n], []byte("\x1b\\")) {
			resp = bytes.TrimPrefix(resp, []byte("\x1b_G"))
			if i := bytes.IndexByte(resp, ';'); i >= 0 {
				msgs = append(msgs, string(resp[i+1:]))
			}
		}
	}
	return msgs
}
