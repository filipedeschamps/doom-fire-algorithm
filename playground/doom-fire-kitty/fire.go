package main

import (
	"math/rand"
	"sync/atomic"
)

// fireSim holds the fire framebuffer and its simulation state. The
// intensities are palette indices in [0, fireMaxColor].
type fireSim struct {
	w, h   int
	pixels []uint8
	// wind shifts the flame drift right (positive) or left (negative), in
	// milli-units: 100 = one pixel of drift per row. Key presses nudge it
	// by 25 (0.25) so the wind reacts slowly.
	windv atomic.Int64
	// level is the fire intensity, 0 (dying embers) to 10 (article default).
	level atomic.Int64
	// lit is false once Home has cut the fuel line.
	lit atomic.Bool
	// pal selects the color palette: 0 = fire, 1 = blue, 2 = green, 3 = smoke.
	pal atomic.Int64
}

func newFire(w, h int) *fireSim {
	f := &fireSim{w: w, h: h, pixels: make([]uint8, w*h)}
	f.level.Store(10) // article default: fully intense
	f.lit.Store(true)
	f.ignite()
	return f
}

// ignite seeds the bottom row with the white heat source.
func (f *fireSim) ignite() {
	for x := 0; x < f.w; x++ {
		f.pixels[(f.h-1)*f.w+x] = fireMaxColor
	}
}

// extinguish cuts the fuel: the source row fades out over the next frames
// (instead of vanishing in one, which makes the fire visibly detach and
// slide upward) and the remaining heat burns itself out upward.
func (f *fireSim) extinguish() {
	f.lit.Store(false)
}

// maxPixelRow returns the hottest pixel in one row.
func (f *fireSim) maxPixelRow(y int) uint8 {
	var m uint8
	for _, p := range f.pixels[y*f.w : (y+1)*f.w] {
		if p > m {
			m = p
		}
	}
	return m
}

// maxPixel returns the hottest pixel in the framebuffer.
func (f *fireSim) maxPixel() uint8 {
	var m uint8
	for _, p := range f.pixels {
		if p > m {
			m = p
		}
	}
	return m
}

func (f *fireSim) doFire() {
	wind := int(f.windv.Load() / 100)     // milli-units -> pixels of drift per row
	maxD := 1 + (9-int(f.level.Load()))/3 // level 10..7 -> 1 (article), lower -> faster cooling
	if maxD < 1 {
		maxD = 1
	}
	if !f.lit.Load() {
		// Fuel line cut: fade the source row out one step per frame so the
		// bottom of the fire dies in place instead of lifting off.
		row := f.pixels[(f.h-1)*f.w : f.h*f.w]
		for x, p := range row {
			if p > 0 {
				d := uint8(maxD)
				if d > p {
					d = p
				}
				row[x] = p - d
			}
		}
	}
	for x := 0; x < f.w; x++ {
		for y := 1; y < f.h; y++ { // bottom row is the fuel line
			f.spreadFire(y*f.w+x, wind, maxD)
		}
	}
}

// spreadFire propagates heat from src to the pixel above it. wind biases the
// sideways drift, maxD (derived from the intensity level) is the maximum
// random decay per step: maxD=1 gives the article's exact `- (rand & 1)`,
// larger values cool faster. Direct translation of the article's final
// spreadFire() with wind added (the article leaves wind as an exercise).
func (f *fireSim) spreadFire(src, wind, maxD int) {
	pixel := f.pixels[src]
	if pixel == 0 {
		f.pixels[src-f.w] = 0
		return
	}
	r := rand.Intn(3) & 3 // 0..3, matching Math.round(Math.random()*3.0)&3
	// The target lives in the row above src, in the source column shifted by
	// the random drift plus wind, clamped so it stays inside that row.
	above := src - f.w
	col := above%f.w - r + 1 + wind
	if col < 0 { // wind pinned against the left edge
		col = 0
	}
	if col >= f.w { // wind pinned against the right edge
		col = f.w - 1
	}
	decay := r % (maxD + 1)
	if decay >= int(pixel) {
		decay = int(pixel) // no underflow: cold pixels stop at 0
	}
	dst := above - above%f.w + col
	f.pixels[dst] = pixel - uint8(decay)
}
