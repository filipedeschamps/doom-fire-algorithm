package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
)

// encodeKitty writes the framebuffer as one Kitty graphics protocol image.
// The frame is transmitted as direct RGBA bytes (f=32), base64-encoded and
// chunked at 4096 bytes. Every frame gets a fresh image id; the previous
// image is deleted after the new one is placed (pre-1.4 Ghostty does not
// replace data when an existing id is retransmitted). Placement is at the
// current cursor position (a=T). cw/ch (when > 0) are placement cell counts
// (kitty c/r): the terminal scales the image to fit that many cells — that is
// how -scale zooms without touching the image dimensions. q is the quiet
// level: 1 reports only errors, 2 suppresses all responses.
func (f *fireSim) encodeKitty(buf *bytes.Buffer, px []uint8, cw, ch, id, prev, q int) {
	w, h := f.w, f.h
	pal := palettes[f.pal.Load()]
	raw := make([]byte, w*h*4)
	i := 0
	for _, p := range px {
		if p == 0 {
			// Background: fully transparent so the terminal bg shows through.
			i += 4
			continue
		}
		c := pal[p]
		raw[i], raw[i+1], raw[i+2], raw[i+3] = c[0], c[1], c[2], 0xff
		i += 4
	}
	b64 := base64.StdEncoding.EncodeToString(raw)

	geo := fmt.Sprintf("s=%d,v=%d", w, h)
	if cw > 0 && ch > 0 {
		geo += fmt.Sprintf(",c=%d,r=%d", cw, ch)
	}

	const chunk = 4096
	if len(b64) <= chunk {
		// Fits in a single APC: no m key at all.
		fmt.Fprintf(buf, "\x1b_Ga=T,f=32,i=%d,q=%d,%s;%s\x1b\\", id, q, geo, b64)
	} else {
		fmt.Fprintf(buf, "\x1b_Ga=T,f=32,i=%d,q=%d,%s,m=1;", id, q, geo)
		for len(b64) > chunk {
			buf.WriteString(b64[:chunk])
			b64 = b64[chunk:]
			buf.WriteString("\x1b\\\x1b_Gm=1;") // continue in a new chunk
		}
		// Last chunk: explicit m=0. An empty-key continuation is rejected
		// by Ghostty 1.4 ("invalid data") even though m defaults to 0.
		buf.WriteString("\x1b\\\x1b_Gm=0;")
		buf.WriteString(b64)
		buf.WriteString("\x1b\\")
	}
	if prev > 0 {
		// Free the previous image now that the new one is on screen.
		fmt.Fprintf(buf, "\x1b_Ga=d,d=i,i=%d,q=%d\x1b\\", prev, q)
	}
}

// probeProtocol detects kitty graphics support. It sends a kitty graphics
// query (1x1 RGB pixel, action=query) and checks for the "OK" acknowledgement
// in one raw-mode session.
func probeProtocol() (kitty bool) {
	fd := os.Stdin.Fd()
	old, err := enterRaw(fd, 0, 5) // 0.5 s read timeout
	if err != nil {
		return false
	}
	defer tcSet(fd, old)

	// Kitty graphics support query: 1x1 RGB pixel, action=query.
	os.Stdout.WriteString("\x1b_Gi=31,s=1,v=1,a=q,t=d,f=24;AAAA\x1b\\")
	buf := make([]byte, 256)
	n, _ := os.Stdin.Read(buf)
	return parseProbeResponse(string(buf[:n]))
}

// parseProbeResponse parses the terminal's reply to the kitty graphics query.
// Kitty acks with "\x1b_Gi=31;OK\x1b\\" (or an error reply).
func parseProbeResponse(resp string) (kitty bool) {
	if i := strings.Index(resp, "\x1b_G"); i >= 0 {
		if j := strings.Index(resp[i:], ";OK"); j > 0 {
			kitty = true
		}
	}
	return kitty
}

// printProtocolCheck probes the terminal and reports kitty graphics support.
// Returns "kitty" if supported, "" otherwise.
func printProtocolCheck() string {
	kitty := probeProtocol()
	fmt.Printf("terminal graphics support:\n")
	fmt.Printf("  kitty graphics protocol: %s\n", yesNo(kitty))
	if kitty {
		fmt.Println("would use: kitty")
		return "kitty"
	}
	fmt.Println("would use: none (kitty graphics protocol not detected)")
	return ""
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// runKittyTestImage sends a single 2x2 red RGBA image via the kitty graphics
// protocol (transmit + display at the cursor), then waits for the terminal's
// response. q=0 so BOTH success (OK) and errors are reported — q=1 would
// suppress the OK ack and make success indistinguishable from silence.
// If the red square does not appear, graphics are disabled in the terminal or
// an intermediate layer (tmux, ssh) is eating the escape sequences.
func runKittyTestImage() {
	const (
		w, h = 2, 2
		id   = 99
	)
	// Solid red, opaque, row-major RGBA.
	raw := make([]byte, w*h*4)
	for i := 0; i < w*h; i++ {
		raw[i*4], raw[i*4+1], raw[i*4+2], raw[i*4+3] = 255, 0, 0, 255
	}
	payload := base64.StdEncoding.EncodeToString(raw)
	fmt.Fprintf(os.Stdout, "\x1b_Ga=T,f=32,s=%d,v=%d,i=%d,q=0;%s\x1b\\", w, h, id, payload)

	// Kitty acks success with ESC_Gi=99;OK (suppressed by q=1) and failures
	// with ESC_Gi=99;E... — drain for whatever comes back.
	fd := os.Stdin.Fd()
	old, err := enterRaw(fd, 0, 5) // 0.5 s read timeout
	if err == nil {
		buf := make([]byte, 512)
		n, _ := os.Stdin.Read(buf)
		tcSet(fd, old)
		resp := string(buf[:n])
		switch {
		case strings.Contains(resp, ";OK"):
			fmt.Println("kitty test image: terminal acknowledged success")
		case strings.Contains(resp, ";E"):
			i := strings.Index(resp, ";")
			fmt.Fprintf(os.Stderr, "kitty test image failed: %s\n",
				strings.TrimSuffix(resp[i+1:], "\x1b\\"))
			os.Exit(1)
		default:
			fmt.Fprintln(os.Stderr, "kitty test image: no response — protocol likely unsupported or blocked (tmux? image-storage-limit=0?)")
			os.Exit(1)
		}
	}
	fmt.Println("if no red square appeared above, kitty graphics are not reaching the terminal")
}
