package ui

import (
	"image/color"
	"math"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
)

var digits = map[rune][3]string{
	'0': {" _ ", "| |", "|_|"},
	'1': {"   ", "  |", "  |"},
	'2': {" _ ", " _|", "|_ "},
	'3': {" _ ", " _|", " _|"},
	'4': {"   ", "|_|", "  |"},
	'5': {" _ ", "|_ ", " _|"},
	'6': {" _ ", "|_ ", "|_|"},
	'7': {" _ ", "  |", "  |"},
	'8': {" _ ", "|_|", "|_|"},
	'9': {" _ ", "|_|", " _|"},
	':': {" ", ".", "."},
	'.': {" ", " ", "."},
	'-': {"   ", " _ ", "   "},
	' ': {" ", " ", " "},
}

func bigText(s string) []string {
	var lines [3]strings.Builder
	for i, r := range []rune(s) {
		glyph, ok := digits[r]
		if !ok {
			glyph = [3]string{" ", " ", string(r)}
		}
		for j := range lines {
			if i > 0 && ok {
				lines[j].WriteByte(' ')
			}
			lines[j].WriteString(glyph[j])
		}
	}
	return []string{lines[0].String(), lines[1].String(), lines[2].String()}
}

type deskClock struct {
	time, date  string
	flat, small bool
}

func (d deskClock) lines(big bool) []string {
	lines := []string{d.time}
	if big {
		lines = bigText(d.time)
	}
	if d.date != "" {
		lines = append(lines, d.date)
	}
	return lines
}

func (d deskClock) depth(big bool) int {
	if d.flat {
		return 0
	}
	if big {
		return 2
	}
	return 1
}

func (d deskClock) frontSize(big bool) (w, h int) {
	lines := d.lines(big)
	for _, l := range lines {
		w = max(w, len([]rune(l)))
	}
	return w + 4, len(lines) + 2
}

func (d deskClock) size(big bool) (w, h int) {
	w, h = d.frontSize(big)
	return w + d.depth(big), h + d.depth(big)
}

func (d deskClock) draw(c *canvas, x, base int, big bool) {
	lines := d.lines(big)
	w, h := d.frontSize(big)
	depth := d.depth(big)
	top, right := base-h+1, x+w-1
	front := shade(ColorClock, 1.25)
	lid := shade(ColorClock, 0.9)
	side := shade(ColorClock, 0.6)

	for k := 0; k <= depth; k++ {
		for y := top + 1 - k; y <= base-k; y++ {
			c.row(x+k, right+k, y, ' ', nil)
		}
	}

	c.row(x+depth+1, right+depth-1, top-depth, '_', lid)
	for k := 0; k < depth; k++ {
		c.set(x+k, top-k, '/', lid)
		c.set(right+k, top-k, '/', lid)
		c.set(right+k+1, base-k, '/', side)
	}
	for y := top - depth + 1; y <= base-depth; y++ {
		c.set(right+depth, y, '|', side)
	}

	c.row(x+1, right-1, top, '_', front)
	c.row(x+1, right-1, base, '_', front)
	for y := top + 1; y <= base; y++ {
		c.set(x, y, '|', front)
		c.set(right, y, '|', front)
	}
	for i, l := range lines {
		col := ColorTime
		if d.date != "" && i == len(lines)-1 {
			col = ColorDate
		}
		text := []rune(l)
		from := x + (w-len(text))/2
		for j, r := range text {
			if r != ' ' {
				c.set(from+j, top+1+i, r, col)
			}
		}
	}
}

type dial struct {
	c          *canvas
	x, y       int
	cols, rows int
	dots       []rune
}

func newDial(c *canvas, x, y, cols, rows int) *dial {
	return &dial{c: c, x: x, y: y, cols: cols, rows: rows, dots: make([]rune, cols*rows)}
}

func (d *dial) dot(dx, dy float64, col color.Color) {
	x := int(math.Round(float64(d.cols) - 0.5 + dx))
	y := int(math.Round(float64(d.rows)*2 - 0.5 + dy))
	if x < 0 || x >= d.cols*2 || y < 0 || y >= d.rows*4 {
		return
	}
	bits := [4][2]rune{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}
	cell := y/4*d.cols + x/2
	d.dots[cell] |= bits[y%4][x%2]
	d.c.set(d.x+x/2, d.y+y/4, 0x2800+d.dots[cell], col)
}

func (d *dial) point(x, y float64, col color.Color) {
	d.dot(math.Round(x)-float64(d.cols)+0.5, math.Round(y)-float64(d.rows)*2+0.5, col)
}

func (d *dial) circle(radius float64, col color.Color) {
	steps := int(radius * 16)
	for i := 0; i < steps; i++ {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(steps))
		d.dot(radius*cos, radius*sin, col)
	}
}

func (d *dial) hand(turn, length float64, thick bool, col color.Color) {
	sin, cos := math.Sincos(turn * 2 * math.Pi)
	for k := 0.0; k <= length; k += 0.25 {
		if thick {
			d.dot(k*sin-cos/2, -k*cos-sin/2, col)
			d.dot(k*sin+cos/2, -k*cos+sin/2, col)
		} else {
			d.dot(k*sin, -k*cos, col)
		}
	}
}

func drawWallClock(c *canvas, cx, top, size int, now time.Time, seconds bool, labels []string) {
	for i := 0; i < size; i++ {
		c.row(cx-size, cx+size, top+i, ' ', nil)
	}
	d := newDial(c, cx-size, top, 2*size+1, size)
	radius := float64(size)*2 - 0.5
	d.circle(radius, shade(ColorClock, 1.1))

	minutes := float64(now.Minute()) / 60
	hours := (float64(now.Hour()%12) + minutes) / 12
	d.hand(minutes, radius*0.7, false, ColorClockMinute)
	d.hand(hours, radius*0.45, true, ColorClockHour)
	if seconds {
		d.hand(float64(now.Second())/60, radius*0.7, false, ColorClockSecond)
	}

	if len(labels) == 4 && size >= 7 {
		marks := shade(ColorTime, 0.6)
		c.text(cx-lipgloss.Width(labels[0])/2, top+1, colored(labels[0], marks))
		c.text(cx+size-1-lipgloss.Width(labels[1]), top+size/2, colored(labels[1], marks))
		c.text(cx-lipgloss.Width(labels[2])/2, top+size-2, colored(labels[2], marks))
		c.text(cx-size+2, top+size/2, colored(labels[3], marks))
	}
}
