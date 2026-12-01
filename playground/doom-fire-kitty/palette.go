package main

// firePalette is the classic 37-entry DOOM fire palette from flames.html on
// fabiensanglard.net (white -> yellow -> orange -> red -> black).
var firePalette = [paletteSize][3]uint8{
	{0x07, 0x07, 0x07}, {0x1F, 0x07, 0x07}, {0x2F, 0x0F, 0x07}, {0x47, 0x0F, 0x07},
	{0x57, 0x17, 0x07}, {0x67, 0x1F, 0x07}, {0x77, 0x1F, 0x07}, {0x8F, 0x27, 0x07},
	{0x9F, 0x2F, 0x07}, {0xAF, 0x3F, 0x07}, {0xBF, 0x47, 0x07}, {0xC7, 0x47, 0x07},
	{0xDF, 0x4F, 0x07}, {0xDF, 0x57, 0x07}, {0xDF, 0x57, 0x07}, {0xD7, 0x5F, 0x07},
	{0xD7, 0x5F, 0x07}, {0xD7, 0x67, 0x0F}, {0xCF, 0x6F, 0x0F}, {0xCF, 0x77, 0x0F},
	{0xCF, 0x7F, 0x0F}, {0xCF, 0x87, 0x17}, {0xC7, 0x87, 0x17}, {0xC7, 0x8F, 0x17},
	{0xC7, 0x97, 0x1F}, {0xBF, 0x9F, 0x1F}, {0xBF, 0x9F, 0x1F}, {0xBF, 0xA7, 0x27},
	{0xBF, 0xA7, 0x27}, {0xBF, 0xAF, 0x2F}, {0xB7, 0xAF, 0x2F}, {0xB7, 0xB7, 0x2F},
	{0xB7, 0xB7, 0x37}, {0xCF, 0xCF, 0x6F}, {0xDF, 0xDF, 0x9F}, {0xEF, 0xEF, 0xC7},
	{0xFF, 0xFF, 0xFF},
}

// bluePalette goes white -> light blue -> blue -> deep blue -> black,
// interpolated through the stops below.
var bluePalette = buildGradient([]gradientStop{
	{0.00, [3]uint8{255, 255, 255}}, // white hot
	{0.20, [3]uint8{170, 216, 255}}, // pale blue
	{0.40, [3]uint8{64, 140, 255}},  // bright blue
	{0.60, [3]uint8{20, 70, 220}},   // blue
	{0.80, [3]uint8{8, 25, 120}},    // deep blue
	{1.00, [3]uint8{0, 0, 0}},       // black
})

// greenPalette goes white -> light green -> green -> deep green -> black.
var greenPalette = buildGradient([]gradientStop{
	{0.00, [3]uint8{255, 255, 255}}, // white hot
	{0.20, [3]uint8{190, 255, 180}}, // pale green
	{0.40, [3]uint8{90, 240, 100}},  // bright green
	{0.60, [3]uint8{30, 200, 70}},   // green
	{0.80, [3]uint8{10, 100, 30}},   // deep green
	{1.00, [3]uint8{0, 0, 0}},       // black
})

// smokePalette goes white -> yellow -> orange -> red -> grey -> black,
// mimicking a smoldering fire dying into ash.
var smokePalette = buildGradient([]gradientStop{
	{0.00, [3]uint8{255, 245, 180}}, // warm white tip (little pure white)
	{0.10, [3]uint8{255, 228, 90}},  // yellow rises fast
	{0.25, [3]uint8{255, 210, 60}},  // golden yellow (wider band)
	{0.45, [3]uint8{255, 140, 30}},  // orange
	{0.68, [3]uint8{210, 50, 20}},   // red
	{0.95, [3]uint8{120, 120, 120}}, // grey (ash) — very narrow band
	{1.00, [3]uint8{0, 0, 0}},       // black
})

type gradientStop struct {
	t float64 // position in [0, 1], 0 = hottest
	c [3]uint8
}

// buildGradient interpolates stops linearly into paletteSize entries,
// entry 0 = t=0 (hottest), entry 36 = t=1 (coldest), matching the layout of
// the DOOM palette (index 36 = white, index 0 = black).
func buildGradient(stops []gradientStop) [paletteSize][3]uint8 {
	var out [paletteSize][3]uint8
	for i := 0; i < paletteSize; i++ {
		t := 1 - float64(i)/fireMaxColor // index 0 -> t=1 (black), 36 -> t=0 (white)
		// Find the surrounding stops.
		lo, hi := stops[0], stops[len(stops)-1]
		for s := 0; s+1 < len(stops); s++ {
			if t >= stops[s].t && t <= stops[s+1].t {
				lo, hi = stops[s], stops[s+1]
				break
			}
		}
		span := hi.t - lo.t
		f := 0.0
		if span > 0 {
			f = (t - lo.t) / span
		}
		for c := 0; c < 3; c++ {
			v := float64(lo.c[c]) + f*(float64(hi.c[c])-float64(lo.c[c]))
			out[i][c] = uint8(v + 0.5)
		}
	}
	return out
}

// palettes is indexed by the palette selector (0 = fire, 1 = blue, 2 = green,
// 3 = smoke).
var palettes = [4][paletteSize][3]uint8{firePalette, bluePalette, greenPalette, smokePalette}

var paletteNames = [4]string{"fire", "blue", "green", "smoke"}
