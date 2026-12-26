package ui

import (
	"math"

	"github.com/zenpaw-labs/skypaw/utils/cfg"
)

const minCorniceRows = 12

var (
	icicleRows  = []int{2, 4, 3, 5, 3, 4}
	firNeedles  = []rune{'\\', '|', '/'}
	firBranches = []rune{'%', '#', '&', '%'}
)

type cornice struct {
	from, to, row int
}

func newCornice(p perspective, rows int) cornice {
	k := cornice{from: p.left - 2, to: p.right + 4}
	if rows >= 20 {
		k.row = 1
	}
	return k
}

func (k cornice) draw(c *canvas, glow float64) {
	col := shade(ColorCornice, 1.1*glow)
	for y := 0; y < k.row; y++ {
		c.row(k.from, k.to, y, ' ', nil)
	}
	c.row(k.from+1, k.to-1, k.row, '━', col)
	c.set(k.from, k.row, '●', col)
	c.set(k.to, k.row, '●', col)
}

type garland struct {
	lights
	onCat bool
	style string
}

func newGarland(c cfg.UserConfig, frame int, hasCat bool) *garland {
	return &garland{
		lights: newLights(c, c.Garland.LightsConfig, frame),
		onCat:  c.Garland.Place == cfg.PlaceCat && hasCat,
		style:  c.Garland.Style,
	}
}

func (g *garland) rows(screen int) int {
	switch g.style {
	case cfg.StyleIcicles:
		if screen < 30 {
			return 3
		}
		return 5
	case cfg.StyleFir:
		return 1
	}
	return 1 + lampRows
}

func (g *garland) hang(c *canvas, k cornice, glow float64) {
	switch g.style {
	case cfg.StyleIcicles:
		g.hangIcicles(c, k, glow)
	case cfg.StyleFir:
		g.hangFir(c, k, glow)
	default:
		g.hangLamps(c, k, glow)
	}
}

func (g *garland) hangLamps(c *canvas, k cornice, glow float64) {
	const front, high, low, hidden = 0.45, 4.5, 6.0, 3.0
	const steps = 8
	col := shade(ColorGarlandWire, 1.2*glow)
	wire := newDial(c, 0, 0, c.w, k.row+2)
	middle := float64(k.row*4) + 1.5
	spacing := g.spacing(7, 4)
	turns := (k.to - k.from - 4) / spacing
	start := k.to - 2 - turns*spacing

	for i := 0; i <= turns*spacing*steps; i++ {
		_, turn := math.Modf(float64(i) / float64(spacing*steps))
		y := math.Cos(math.Pi * turn / front)
		if turn > front {
			y = -math.Cos(math.Pi * (turn - front) / (1 - front))
		}
		if y > 0 {
			y *= low
		} else {
			y *= high
		}
		if turn <= front || math.Abs(y) >= hidden {
			wire.point(float64(start*2)+float64(i*2)/steps, middle+y, col)
		}
	}
	for i := 0; i <= turns; i++ {
		g.add(start+i*spacing-1, k.row+2, i)
	}
	g.draw(c, lampLit, lampUnlit)
}

func (g *garland) hangIcicles(c *canvas, k cornice, glow float64) {
	wire := shade(ColorGarlandWire, glow)
	spacing := g.spacing(3, 2)
	for i, x := 0, k.from+2; x < k.to-1; i, x = i+1, x+spacing {
		length := min(icicleRows[i%len(icicleRows)], g.rows(c.h))
		for row := 1; row <= length; row++ {
			c.set(x, k.row+row, '┊', wire)
			if (length-row)%2 == 0 {
				g.add(x, k.row+row, i+row)
			}
		}
	}
	g.draw(c, dotLit, dotUnlit)
}

func (g *garland) hangFir(c *canvas, k cornice, glow float64) {
	for x := k.from + 1; x < k.to; x++ {
		for row := -1; row <= 1; row++ {
			random := noise(x*7+row, 91)
			if row != 0 && random%5 == 0 {
				continue
			}
			shapes := firNeedles
			if row == 0 {
				shapes = firBranches
			}
			col := shade(ColorGarlandWire, (0.55+0.12*float64((random>>8)%5))*glow)
			c.set(x, k.row+row, shapes[int(random>>4)%len(shapes)], col)
		}
	}
	spacing := g.spacing(5, 3)
	for i, x := 0, k.from+3; x < k.to-1; i, x = i+1, x+spacing {
		g.add(x, k.row+i%2, i)
	}
	g.draw(c, dotLit, dotUnlit)
}

type catBody struct {
	top, rows   int
	front, back func(row int) int
}

func (b catBody) contains(from, to, y int) bool {
	row := y - b.top
	return row >= 0 && row < b.rows-1 &&
		from > max(b.front(row), b.front(row+1)) && to < min(b.back(row), b.back(row+1))
}

func (b catBody) clear(c *canvas, from, to, y int) {
	if b.contains(from, to, y) {
		c.row(from, to, y, ' ', nil)
	}
}

func (g *garland) wrap(c *canvas, body catBody, catHeight int, glow float64) {
	const steps = 8
	col := shade(ColorGarlandWire, 1.2*glow)
	wire := newDial(c, 0, body.top, c.w, body.rows)
	loops := min(1+catHeight/12, max(1, (body.rows+2)/5))
	gap := float64(body.rows) / float64(loops)

	for i := 0; i < loops; i++ {
		start := (float64(i) + 0.2) * gap
		from, to := body.front(int(start))+1, body.back(int(start))-1
		width := float64(to - from)
		sag := math.Min(gap*0.45, width/8)
		height := func(x float64) float64 {
			t := (x - float64(from)) / width
			return start + sag*(4*t*(1-t)-0.5+0.5*t)
		}
		row := func(x int) int {
			return body.top + int(height(float64(x)+0.5))
		}

		for x := from; x <= to; x++ {
			for y := row(x) - 1; y <= row(x)+1; y++ {
				body.clear(c, x-1, x+1, y)
			}
		}
		for j := from * steps; j < (to+1)*steps; j++ {
			x := float64(j) / steps
			if y := height(x); body.contains(j/steps, j/steps, body.top+int(y)) {
				wire.point(x*2-0.5, y*4-0.5, col)
			}
		}

		spacing := g.spacing(7, 4)
		lamps := max(1, (to-from+2)/spacing)
		for j := 0; j < lamps; j++ {
			x := from + int(math.Round((float64(j)+0.5)/float64(lamps)*(width-1)))
			y := min(row(x)+1, body.top+body.rows-1-lampRows)
			if !body.contains(x-1, x+lampWidth, y) || !body.contains(x-1, x+lampWidth, y+lampRows-1) {
				continue
			}
			for k := 0; k < lampRows; k++ {
				body.clear(c, x-1, x+lampWidth, y+k)
			}
			g.add(x, y, i*3+j)
		}
	}
	g.draw(c, lampLit, lampUnlit)
}
