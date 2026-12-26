package ui

import (
	"image/color"
	"math"

	"charm.land/lipgloss/v2"
	"github.com/zenpaw-labs/skypaw/utils/cfg"
)

const (
	comboSeconds = 12.0
	comboBlend   = 1.0

	lampWidth = 2
	lampRows  = 2
)

var (
	comboLights = []string{
		cfg.LightsWaves,
		cfg.LightsTwinkle,
		cfg.LightsSequential,
		cfg.LightsGlow,
		cfg.LightsChase,
		cfg.LightsFade,
		cfg.LightsSteady,
	}

	lampLit   = []string{`▐▌`, `▝▘`}
	lampUnlit = []string{`||`, `''`}
	dotLit    = []string{`●`}
	dotUnlit  = []string{`○`}
)

type bulb struct {
	x, y, number int
}

type lights struct {
	mode     string
	seconds  float64
	density  int
	colors   []color.Color
	glow     bool
	colorful bool
	bulbs    []bulb
}

func newLights(c cfg.UserConfig, options cfg.LightsConfig, frame int) lights {
	l := lights{
		mode:     options.Animation,
		seconds:  float64(frame) * sceneFrameInterval.Seconds() * float64(options.Speed) / 100,
		density:  options.Density,
		glow:     options.Glow && c.ColorfulTUI,
		colorful: c.ColorfulTUI,
	}
	if !c.Animation.Enabled {
		l.mode = cfg.LightsSteady
	}
	for _, hex := range options.Colors {
		l.colors = append(l.colors, lipgloss.Color(hex))
	}
	return l
}

func (l *lights) spacing(columns, least int) int {
	return max(least, int(math.Round(float64(columns)*100/float64(l.density))))
}

func (l *lights) add(x, y, number int) {
	l.bulbs = append(l.bulbs, bulb{x, y, number})
}

func (l *lights) color(number int) color.Color {
	return l.colors[number%len(l.colors)]
}

func (l *lights) draw(c *canvas, lit, unlit []string) {
	levels := make([]float64, len(l.bulbs))
	for i, b := range l.bulbs {
		levels[i] = l.level(b.number)
		if l.glow {
			c.tint(b.x, b.y, l.color(b.number), 0.6*levels[i])
		}
	}
	for i, b := range l.bulbs {
		shape := lit
		if !l.colorful && levels[i] < 0.5 {
			shape = unlit
		}
		for y, line := range shape {
			for x, r := range []rune(line) {
				c.set(b.x+x, b.y+y, r, shade(l.color(b.number), 0.3+0.9*levels[i]))
			}
		}
	}
}

func (l *lights) level(number int) float64 {
	if l.mode != cfg.LightsCombo {
		return l.pattern(l.mode, number)
	}
	step := int(l.seconds / comboSeconds)
	level := l.pattern(comboLights[step%len(comboLights)], number)
	left := comboSeconds - math.Mod(l.seconds, comboSeconds)
	if left < comboBlend {
		next := l.pattern(comboLights[(step+1)%len(comboLights)], number)
		level += (next - level) * (1 - left/comboBlend)
	}
	return level
}

func (l *lights) pattern(mode string, number int) float64 {
	circuits := len(l.colors)
	if circuits < 2 {
		circuits = 4
	}
	circuit := number % circuits
	wave := func(turns float64) float64 {
		return 0.5 + 0.5*math.Cos(2*math.Pi*turns)
	}

	switch mode {
	case cfg.LightsWaves:
		return wave(float64(number)/10 - l.seconds/2.5)
	case cfg.LightsSequential:
		if int(l.seconds/0.8)%circuits == circuit {
			return 1
		}
		return 0
	case cfg.LightsGlow:
		return math.Pow(wave(float64(circuit)/float64(circuits)-l.seconds/6), 1.5)
	case cfg.LightsChase:
		return [...]float64{1, 0.45, 0.15, 0}[mod(int(l.seconds*5)-number, 4)]
	case cfg.LightsFade:
		return wave(l.seconds / 5)
	case cfg.LightsTwinkle:
		moment := l.seconds/1.2 + float64(noise(number, 41)%100)/100
		if noise(number*977+int(moment), 42)%3 == 0 {
			return wave(math.Mod(moment, 1))
		}
	}
	return 1
}

func (c *canvas) tint(x, y int, col color.Color, k float64) {
	const width, height = 5, 3
	for row := max(0, y-height+1); row < min(c.h, y+height); row++ {
		for column := max(0, x-width+1); column < min(c.w, x+width); column++ {
			style := &c.cells[row*c.w+column].Style
			near := 1 - math.Hypot(float64(column-x)/width, float64(row-y)/height)
			if style.Fg != nil && near > 0 {
				style.Fg = blend(style.Fg, col, k*near)
			}
		}
	}
}

func blend(from, to color.Color, k float64) color.Color {
	r1, g1, b1, _ := from.RGBA()
	r2, g2, b2, _ := to.RGBA()
	f := func(a, b uint32) uint8 {
		return uint8((float64(a) + (float64(b)-float64(a))*k) / 257)
	}
	return color.RGBA{f(r1, r2), f(g1, g2), f(b1, b2), 255}
}
