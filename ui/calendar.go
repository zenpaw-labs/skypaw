package ui

import (
	"strconv"
	"time"
)

const calendarWidth = 13

type calendar struct {
	now   time.Time
	month string
	big   bool
}

func (p calendar) height() int {
	if p.big {
		return 6
	}
	return 3
}

func (p calendar) monthName(limit int) string {
	name := []rune(p.month)
	return string(name[:min(len(name), limit)])
}

func (p calendar) draw(c *canvas, x, top int) {
	right, bottom := x+calendarWidth-1, top+p.height()-1

	for y := top; y <= bottom; y++ {
		c.row(x, right, y, ' ', nil)
		if y > top {
			c.set(x, y, '|', ColorCalendar)
			c.set(right, y, '|', ColorCalendar)
		}
	}
	c.row(x+1, right-1, top, '_', ColorCalendar)
	c.row(x+1, right-1, bottom, '_', ColorCalendar)
	c.set(x+2, top, 'o', ColorWindow)
	c.set(right-2, top, 'o', ColorWindow)
	c.set(right, bottom, '/', ColorCalendar)

	center := func(y int, s string, muted float64) {
		text := []rune(s)
		for i, r := range text {
			if r != ' ' {
				c.set(x+(calendarWidth-len(text))/2+i, y, r, shade(ColorDate, muted))
			}
		}
	}
	center(top, strconv.Itoa(p.now.Year()), 0.75)
	day := strconv.Itoa(p.now.Day())
	if !p.big {
		center(top+1, day+" "+p.monthName(3), 1)
		return
	}
	for i, line := range bigText(day) {
		center(top+1+i, line, 1)
	}
	center(bottom-1, p.monthName(calendarWidth-2), 0.75)
}
