package main

import "testing"

func TestParseProbeResponse(t *testing.T) {
	cases := []struct {
		name  string
		resp  string
		kitty bool
	}{
		{"empty", "", false},
		{"kitty ack", "\x1b_Gi=31;OK\x1b\\", true},
		{"kitty ack after da1", "\x1b[?62c\x1b_Gi=31;OK\x1b\\", true},
		{"kitty error not ok", "\x1b_Gi=31;EB:1\x1b\\", false},
		{"garbage", "\x1b[?62;4c", false},
	}
	for _, c := range cases {
		if got := parseProbeResponse(c.resp); got != c.kitty {
			t.Errorf("%s: got kitty=%v, want %v", c.name, got, c.kitty)
		}
	}
}

// TestSpreadFireWind pins wind behaviour: positive wind pushes the flame
// right, negative left, and large winds clamp at the edges instead of
// wrapping or panicking.
func TestSpreadFireWind(t *testing.T) {
	f := newFire(10, 4)
	// Seed a pixel in row 2; with no wind the random drift lands in row 1
	// within 2 columns of the source.
	f.pixels[2*10+5] = 20
	f.spreadFire(2*10+5, 0, 1)
	found := false
	for x := 3; x <= 7; x++ {
		if p := f.pixels[1*10+x]; p > 0 {
			found = true
		}
	}
	if !found {
		t.Fatal("no wind: heat should land in row 1 near col 5")
	}

	f = newFire(10, 4)
	f.pixels[2*10+1] = 20
	f.spreadFire(2*10+1, 100, 1) // extreme right wind: clamps at right edge
	if f.pixels[1*10+9] == 0 {
		t.Fatal("right wind: heat should clamp at right edge (col 9)")
	}

	f = newFire(10, 4)
	f.pixels[2*10+8] = 20
	f.spreadFire(2*10+8, -100, 1) // extreme left wind: clamps at left edge
	if f.pixels[1*10+0] == 0 {
		t.Fatal("left wind: heat should clamp at left edge (col 0)")
	}
}

// TestDecayNoUnderflow checks cold pixels stop at 0 instead of wrapping to 255.
func TestDecayNoUnderflow(t *testing.T) {
	f := newFire(8, 8)
	f.pixels[4*8+4] = 1 // nearly cold
	for i := 0; i < 1000; i++ {
		f.spreadFire(4*8+4, 3, 3) // max cooling, wild wind
	}
	for _, p := range f.pixels {
		if p > fireMaxColor {
			t.Fatalf("pixel value out of range: %d", p)
		}
	}
}

// TestExtinguishBurnout checks that Home (extinguish) fades the source row
// gradually (no instant detachment), burns everything out completely, and
// that ignite relights the source.
func TestExtinguishBurnout(t *testing.T) {
	f := newFire(40, 30)
	f.windv.Store(200) // 2.0 wind
	for i := 0; i < 10; i++ {
		f.doFire()
	}
	f.extinguish()
	// The source must NOT vanish in one frame: one doFire later it is still
	// (mostly) lit, just cooler.
	f.doFire()
	src := f.maxPixelRow(f.h - 1)
	if src == 0 || src >= fireMaxColor {
		t.Fatalf("source row should fade gradually, got %d (want 0 < src < %d)", src, fireMaxColor)
	}
	// Everything must burn out completely.
	for i := 0; i < 500 && f.maxPixel() > 0; i++ {
		f.doFire()
	}
	if p := f.maxPixel(); p != 0 {
		t.Fatalf("fire did not burn out: max pixel %d after 500 iterations", p)
	}
	// ...and the source must be fully dark by then.
	for x := 0; x < 40; x++ {
		if f.pixels[(f.h-1)*40+x] != 0 {
			t.Fatal("burnt-out source row must stay cold")
		}
	}
	f.ignite()
	if f.pixels[(f.h-1)*40] != fireMaxColor {
		t.Fatal("ignite: source row must be relit")
	}
}

// TestPalettes checks both palettes: 37 entries, cold end black, hot end
// white-ish; the blue palette must be blue-dominant mid-curve.
func TestPalettes(t *testing.T) {
	for pi, pal := range palettes {
		if len(pal) != paletteSize {
			t.Fatalf("palette %d: wrong size %d", pi, len(pal))
		}
		// Coldest (index 0) must be near black.
		for c := 0; c < 3; c++ {
			if pal[0][c] > 16 {
				t.Errorf("palette %d: coldest entry not near black: %v", pi, pal[0])
				break
			}
		}
		// Hottest (index 36) must be near white — except the smoke palette,
		// which deliberately tops out at warm white to keep yellow dominant.
		if pi == 3 {
			if pal[fireMaxColor][0] < 240 || pal[fireMaxColor][1] < 220 {
				t.Errorf("palette %d: hottest entry not warm white: %v", pi, pal[fireMaxColor])
			}
		} else {
			for c := 0; c < 3; c++ {
				if pal[fireMaxColor][c] < 200 {
					t.Errorf("palette %d: hottest entry not near white: %v", pi, pal[fireMaxColor])
					break
				}
			}
		}
	}
	// Blue palette mid-curve: blue channel dominates red.
	mid := bluePalette[20]
	if mid[2] <= mid[0] {
		t.Errorf("blue palette mid entry not blue-dominant: %v", mid)
	}
	// Green palette mid-curve: green channel dominates red.
	midg := greenPalette[20]
	if midg[1] <= midg[0] {
		t.Errorf("green palette mid entry not green-dominant: %v", midg)
	}
	// Smoke palette: red phase (index ~20) is red-dominant; the grey phase
	// (index ~3) is neutral with all channels close together.
	mids := smokePalette[20]
	if mids[0] <= mids[1] || mids[0] <= mids[2] {
		t.Errorf("smoke palette red phase not red-dominant: %v", mids)
	}
	grey := smokePalette[1]
	if abs(int(grey[0])-int(grey[1])) > 12 || abs(int(grey[1])-int(grey[2])) > 12 {
		t.Errorf("smoke palette grey phase not neutral: %v", grey)
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// TestKittyDetection pins the precedence check: the probe must report kitty
// support only when the terminal acks the graphics query with OK.
func TestKittyDetection(t *testing.T) {
	if !parseProbeResponse("\x1b_Gi=31;OK\x1b\\") {
		t.Fatal("kitty ack should be detected")
	}
	if parseProbeResponse("\x1b_Gi=31;EB:1\x1b\\") {
		t.Fatal("kitty error reply must not count as support")
	}
}
