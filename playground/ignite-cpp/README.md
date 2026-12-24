# IGNITE — DOOM Fire Algorithm in C++17

A real-time implementation of the DOOM fire effect using C++17 and Raylib.

IGNITE recreates the classic procedural fire effect through a two-dimensional heat grid, with six colour palettes, adjustable fire intensity, and gamepad support.

## Features

- Real-time procedural fire simulation
- Six colour palettes
- Adjustable fire intensity
- Keyboard controls
- Gamepad support through Raylib
- 60 FPS target

## Requirements

- C++17 compatible compiler
- CMake 3.20 or newer
- Raylib

## Build Instructions

### macOS

Install dependencies:

    brew install cmake raylib

Build:

    cmake -S . -B build
    cmake --build build

Run:

    ./build/Doom_Fire_Algorithm

### Other platforms

Install CMake, a C++17 compiler, and Raylib for your platform.

## Controls

| Input | Action |
|---|---|
| Up Arrow / D-pad Up | Increase fire intensity |
| Down Arrow / D-pad Down | Decrease fire intensity |
| Right Arrow / D-pad Right | Next colour palette |
| Left Arrow / D-pad Left | Previous colour palette |
| Window Close | Exit |

## Implementation

The simulation stores heat values in a one-dimensional array representing a two-dimensional grid. Heat propagates upward, gradually loses intensity, and is rendered using the selected colour palette.

## Credits

Created by [Faseeh M. Babar](https://github.com/faseehmbabar).

Inspired by the DOOM fire algorithm and the experiments in this repository.
