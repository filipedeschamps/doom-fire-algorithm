# doom-fire-kitty

The classic [DOOM PSX fire effect](https://fabiensanglard.net/doom_fire_psx/)
rendered live in your terminal using the kitty graphics protocol — no external
dependencies, pure Go standard library.

Original source repository: https://github.com/nicholasdille/doom-fire-kitty

## Requirements

- A terminal with the [kitty graphics protocol](https://sw.kovidgoyal.net/kitty/graphics-protocol/):
  ghostty (1.4+ recommended), kitty, wezterm
- No tmux in between unless you know how to make it pass escape sequences
  through (it swallows the protocol by default).
- Linux (uses `TIOCGWINSZ`/termios ioctls directly; no cgo, no deps).

## Build & run

```
go build -o doom-fire-kitty .
./doom-fire-kitty
```

The fire auto-sizes to fill your terminal window; `-scale` trades fire
resolution for pixel size (see Flags below).

## Keybindings

| Key        | Action                                          |
|------------|-------------------------------------------------|
| `←` / `→`  | wind left / right — nudges 0.25 px of drift per press, so it reacts gently (rate-limited key repeat) |
| `↑` / `↓`  | more / less heat (relights a burnt-out fire)    |
| `Home`     | max fire (relights the source if burnt out)     |
| `End`      | cut the fuel — the fire burns out gradually     |
| `b` / `g` / `s` / `r` | blue / green / smoke / original fire palette |
| `q`, `Ctrl-C` | quit                                        |

A status line at the top shows current wind (one decimal), heat and palette.

## Palettes

| Key | Name | Gradient (hot → cold) |
|---|---|---|
| `r` | fire | white → yellow → orange → red → black (the original PSX DOOM palette) |
| `b` | blue | white → pale blue → bright blue → deep blue → black |
| `g` | green | white → pale green → bright green → deep green → black |
| `s` | smoke | warm white → golden yellow → orange → red → single ash step → black |

The blue, green and smoke palettes are interpolated through hand-picked
gradient stops; the fire palette is the verbatim 37-color table from the
PSX DOOM reverse engineering. Switching is atomic and instant, even mid-frame.

## Flags

```
-fps int          frames per second (default 30)
-width int        screen width of the fire area in pixels (0 = auto)
-height int       screen height of the fire area in pixels (0 = auto)
-scale int        screen pixels per fire pixel: fire auto-resolution shrinks as
                  scale grows so the fire keeps filling the window (the image
                  is scaled at draw time via kitty placement cells)
-check            report kitty graphics support and exit
-test             display a 2x2 red test image and exit
                  (bypasses the renderer; first stop when troubleshooting)
-show-errors      let the terminal report kitty graphics errors (q=1)
                  and print them on exit
```

Examples:

```
./doom-fire-kitty -fps 60              # native resolution, fast
./doom-fire-kitty -width 300 -height 120 -scale 3   # 300x120 screen area, 100x40 fire, 3px blocks
./doom-fire-kitty -width 320 -height 120
```
