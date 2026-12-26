package ui

import (
	"math"

	"github.com/zenpaw-labs/skypaw/utils/cfg"
)

const (
	minTreeRows = 4
	minTreeHalf = 3
	treeStand   = 2
)

var (
	treeNeedles = []rune{'/', '\\', '^', '\'', '|'}
	bigGift     = []string{`.-8-.`, `|_|_|`}
	smallGift   = []string{`[+]`}
)

type christmasTree struct {
	lights
	size, position int
	star, gifts    bool
}

func newChristmasTree(c cfg.UserConfig, frame int) *christmasTree {
	return &christmasTree{
		lights:   newLights(c, c.Tree.LightsConfig, frame),
		size:     c.Tree.Size,
		position: c.Tree.Position,
		star:     c.Tree.Star,
		gifts:    c.Tree.Gifts,
	}
}

func (t *christmasTree) measure(from, to, top int, sill float64, base func(x int) int) (rows, half int, fits bool) {
	const slope = 0.6
	rows = min(int(sill*0.62), base((from+to)/2)-top-treeStand) * t.size / 100
	half = min(int(math.Round(float64(rows)*slope)), (to-from)/2)
	rows = min(rows, int(float64(half)/slope)+2)
	return rows, half, rows >= minTreeRows && half >= minTreeHalf
}

func (t *christmasTree) draw(c *canvas, from, to, top int, sill float64, base func(x int) int, glow float64) {
	rows, half, fits := t.measure(from, to, top, sill, base)
	if !fits {
		return
	}
	x := from + half + (to-from-2*half)*t.position/100
	bottom := base(x)
	crown := bottom - treeStand - rows + 1

	t.drawStand(c, x, bottom, glow)
	if t.gifts {
		t.drawGifts(c, x, bottom, half, from-1, to+1, glow)
	}
	t.drawBranches(c, x, crown, rows, half, glow)
	t.lights.draw(c, dotLit, dotUnlit)
	if t.star {
		c.set(x, crown-1, '★', shade(ColorTreeStar, glow))
	}
}

func (t *christmasTree) drawStand(c *canvas, x, bottom int, glow float64) {
	c.row(x-1, x+1, bottom-1, ' ', nil)
	c.set(x-1, bottom-1, '|', shade(ColorTreeStand, 0.8*glow))
	c.set(x+1, bottom-1, '|', shade(ColorTreeStand, 0.8*glow))
	c.sprite(x-2, bottom, []string{`\___/`}, shade(ColorTreeStand, glow))
}

func (t *christmasTree) drawGifts(c *canvas, x, bottom, half, from, to int, glow float64) {
	gift := bigGift
	if half < 8 {
		gift = smallGift
	}
	width := len(gift[0])
	for i, left := range [...]int{x - 3 - width, x + 4} {
		if left < from || left+width-1 > to {
			continue
		}
		y := bottom - len(gift) + 1
		for row := range gift {
			c.row(left, left+width-1, y+row, ' ', nil)
		}
		c.sprite(left, y, gift, shade(t.color(i*2), 0.85*glow))
	}
}

func (t *christmasTree) drawBranches(c *canvas, x, crown, rows, half int, glow float64) {
	tiers := min(4, max(2, rows/4))
	spacing := t.spacing(5, 3)
	width := func(row int) int {
		tier := row * tiers / rows
		first := (tier*rows + tiers - 1) / tiers
		last := ((tier+1)*rows - 1) / tiers
		from := float64(tier) * 0.55 / float64(tiers)
		to := float64(tier+1) / float64(tiers)
		k := float64(row-first+1) / float64(last-first+1)
		return max(1, int(math.Round((from+(to-from)*k)*float64(half))))
	}

	number := 0
	for row := 0; row < rows; row++ {
		y, w := crown+row, width(row)
		edge := shade(ColorTree, glow)
		for dx := -w + 1; dx < w; dx++ {
			random := noise(dx*7+row*131, 53)
			r := treeNeedles[int(random>>4)%len(treeNeedles)]
			if random%4 == 0 {
				r = ' '
			}
			c.set(x+dx, y, r, shade(ColorTree, (0.4+0.1*float64((random>>8)%4))*glow))
		}
		c.set(x-w, y, '/', edge)
		c.set(x+w, y, '\\', edge)

		if row == 0 || row%2 == 0 && row != rows-1 {
			continue
		}
		shift := row / 2 % 2 * spacing / 2
		for dx := shift - (w-1+shift)/spacing*spacing; dx < w; dx += spacing {
			t.add(x+dx, y, number)
			number++
		}
	}
}
