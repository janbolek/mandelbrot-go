package main

import (
	"flag"
	"runtime"
	"sync"
	"math"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

// golden Inigo Quilez style colormap
func colormap(n, nmax int) (R,G,B byte) {
	if n <= 0 {
		return
	}

	v := float64(n)/float64(nmax)
	if v > 1 {
		v = 1.0
	}

	const a = 0.5
	const b = 0.5
	const c = 1.0
	const d1 = 0.0
	const d2 = 0.1
	const d3 = 0.2
	R = byte(255*(a+b*math.Cos(2*math.Pi*(c*v+d1))))
	G = byte(255*(a+b*math.Cos(2*math.Pi*(c*v+d2))))
	B = byte(255*(a+b*math.Cos(2*math.Pi*(c*v+d3))))

	return
}

func mandelValue(x, y float64, maxiter int) int {
	var zr, zi float64
	ii := 0
	for ii < maxiter {
		a := zr*zr - zi*zi + x
		b := 2*zr*zi + y
		zr = a
		zi = b
		ii = ii + 1
		if zr*zr+zi*zi >= 4 {
			return ii
		}
	}
	return 0
}

type Point struct {
	x, y float64
}

// point in normalized coordinates: pixels to (-0.5, 0.5) range
func (g *Game) canvasPointNormalized(xc, yc int) Point {
	return Point{
		x: float64(xc)/float64(g.w)-0.5,
		y: float64(yc)/float64(g.h)-0.5,
	}
}

type Game struct {
	redraw bool 
	w, h int
	dx, dy float64
	x0, y0 float64
	offset float64
	maxiter_exp int

	canvas *ebiten.Image

	dragging bool
	dragStart Point

	cx, cy int
}

// advance iteration number by one bit, hard limit 13
func (g *Game) maxiterAdvance(direction int) {
	if direction > 0 && g.maxiter_exp < 13 {
		g.maxiter_exp = g.maxiter_exp + 1
	} else if direction < 0 && g.maxiter_exp > 1 {
		g.maxiter_exp = g.maxiter_exp - 1
	}
}

// reset view and iterations
func (g *Game) zeroView() {
	g.dx = 4.0
	g.dy = float64(g.h)/float64(g.w)*g.dx
	g.x0 = 0.0
	g.y0 = 0.0
	g.maxiter_exp = 5
}

// change view by wheel offset (wy) and position of cursor (cx),
// used both for wheel and dragging
func (g *Game) changeView(wy float64, cx, cy int) {
	if g.dragging {
		p := g.canvasPointNormalized(cx, cy)
		a := p.x - g.dragStart.x
		b := p.y - g.dragStart.y
		g.x0 = g.x0 - a * g.dx
		g.y0 = g.y0 - b * g.dy
		g.dragStart = p
	} else {
		p := g.canvasPointNormalized(cx, cy)

		if wy >= 10 {
			wy = 9
		}
		dx_new := g.dx*(1 - wy/10)
		dy_new := g.dy*(1 - wy/10)

		x0_new := p.x*(g.dx-dx_new) + g.x0
		y0_new := p.y*(g.dy-dy_new) + g.y0

		g.dx = dx_new
		g.dy = dy_new
		g.x0 = x0_new
		g.y0 = y0_new
	}
}

// render the Mandelbrot set, here using goroutines
func (g *Game) Render() {
	var wg sync.WaitGroup

	maxiter := 1<<g.maxiter_exp
	buffer := make([]byte, g.h*g.w*4)

	ncpu := runtime.NumCPU()
	chunklen := g.h/ncpu

	for i := range ncpu {
		wg.Add(1)
		start := chunklen*i
		end := chunklen*(i+1)
		if i == ncpu - 1 {
			end = g.h
		}
		go func() {
			defer wg.Done()
			for i := start; i<end; i++ {
				y := (float64(i)/float64(g.h)-0.5)*g.dy + g.y0
				for j := range g.w {
					x := (float64(j)/float64(g.w)-0.5)*g.dx + g.x0
					v := mandelValue(x, y, maxiter)
					R,G,B := colormap(v, maxiter)
					buffer[4*(i*g.w+j) + 0] = R
					buffer[4*(i*g.w+j) + 1] = G
					buffer[4*(i*g.w+j) + 2] = B
					buffer[4*(i*g.w+j) + 3] = 255
				}
			}
		}()
	}
	wg.Wait()
	g.canvas.WritePixels(buffer)
}

func (g *Game) Update() error {

	g.cx, g.cy = ebiten.CursorPosition()
	change := true

	// input parsing
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyBracketRight):
		g.maxiterAdvance(1)
	case inpututil.IsKeyJustPressed(ebiten.KeyBracketLeft):
		g.maxiterAdvance(-1)
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft):
		g.dragging = true
		g.dragStart = g.canvasPointNormalized(g.cx, g.cy)
	case inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft):
		g.dragging = false
	case inpututil.IsKeyJustPressed(ebiten.KeyR):
		g.zeroView()
	default:
		change = false
	}

	_, wy := ebiten.Wheel()
	if wy != 0 || g.dragging {
		change = true
		g.changeView(wy, g.cx, g.cy)
	}

	// render only when we stopped dragging
	if (change || g.redraw) && (! g.dragging) {
		g.Render()
		g.redraw = false
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.DrawImage(g.canvas, nil)

	xa, xb := g.x0-g.dx/2, g.x0+g.dx/2
	ya, yb := g.y0-g.dy/2, g.y0+g.dy/2
	zoom := math.Log10(1/g.dx)
	p := g.canvasPointNormalized(g.cx, g.cy)
	x := g.dx*p.x+g.x0
	y := g.dy*p.y+g.y0
	s := fmt.Sprintf("(%f, %f) x (%f, %f), iter %d, zoom 10^%f, at (%e, %e)", xa, xb, ya, yb, 1<<g.maxiter_exp, zoom, x, y)
	ebitenutil.DebugPrint(screen, s)
}

func (g *Game) Layout(ow, oh int) (sw, sh int) {
	return g.w, g.h
}

func NewGame(w, h int) *Game {
	g := Game{w: w, h: h}
	g.zeroView()
	g.canvas = ebiten.NewImage(w,h)
	g.redraw = true
	return &g
}



func main() {
	flagW := flag.Int("w", 800, "width")
	flagH := flag.Int("h", 600, "height")
	flag.Parse()
	w := *flagW
	h := *flagH
	g := NewGame(w, h)

	ebiten.SetWindowSize(w, h)
	

	if err := ebiten.RunGame(g); err != nil {
		panic(err)
	}
}
