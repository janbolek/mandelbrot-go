# Mandelbrot fractal viewer in Go and Ebitengine

This was an evening project for learning basics of Ebitengine, shaders and Go.

May be helpful while doing some learning for someone else.

## Contents

There are two programs: one using CPU and goroutines for parallelism (`mandelbrot`) and second using shaders (`mandelbrot-shaders`).
They should be merged into one executable with common base plus separate rendering engines, but for this simple stuff I didn't bother.

Clone, build and run:
```bash
go run mandelbrot/mandelbrot.go
```
or
```bash
go run mandelbrot-shaders/mandelbrot-shaders.go
```

There are also binaries built on Ubuntu 22.04 container for Linux and Windows.

## Usage

### Command line options

- `-w`: width of window, pixels, default 800,
- `-h`: height of window, pixels, default 600.

### Interface

- Mouse scroll: zoom in or out.
- Mouse drag: move around (executes only on drop in CPU version).
- Brackets `[` or `]`: change number of iterations.
- `r` to reset view.

