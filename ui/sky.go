package ui

import (
	"image/color"
	"math"
	"slices"

	"github.com/zenpaw-labs/skypaw/utils/cfg"
)

var (
	sunFrames = [][]string{
		{
			`   \  |  /   `,
			`     .-.     `,
			` --  ( )  -- `,
			`     '-'     `,
			`   /  |  \   `,
		},
		{
			`  \   |   /  `,
			`     .-.     `,
			`--   ( )   --`,
			`     '-'     `,
			`  /   |   \  `,
		},
	}

	bigSunFrames = [][]string{
		{
			`      \    |    /      `,
			`  \     .-----.     /  `,
			`       /       \       `,
			`---   |         |   ---`,
			`       \       /       `,
			`  /     '-----'     \  `,
			`      /    |    \      `,
		},
		{
			`     \     |     /     `,
			`   \    .-----.    /   `,
			`       /       \       `,
			` ---  |         |  --- `,
			`       \       /       `,
			`   /    '-----'    \   `,
			`     /     |     \     `,
		},
	}

	tree = []string{
		`  /\`,
		` /  \`,
		`/____\`,
		`  ||`,
	}

	cloudBig = []string{
		`     ____`,
		`  __/    \_`,
		` /         \__`,
		`/_____________\`,
	}

	cloudSmall = []string{
		`   ___`,
		` _/   \_`,
		`/_______\`,
	}

	bolt = []string{
		`   / /`,
		`  / /_`,
		` /_  /`,
		`  / /`,
		` / /`,
		` |/`,
	}
)

const (
	thunderPeriod = 45
	holidaySnow   = 73
)

var snowCodes = []int{71, 73, 75, 77, 85, 86}

type precipitation struct {
	glyphs  []rune
	color   color.Color
	density int
	speed   float64
	snow    bool
}

type sky struct {
	open    bool
	clouds  int
	fog     bool
	thunder bool
	fall    []precipitation
	scene   cfg.SceneConfig

	top      int
	sun      int
	moon     int
	southern bool
	colorful bool
}

func configuredSky(code int, scene cfg.SceneConfig, snow bool) sky {
	s := skyFor(code)
	if snow && !slices.Contains(snowCodes, code) {
		s.fall = skyFor(holidaySnow).fall
		s.clouds = max(s.clouds, 2)
		s.thunder = false
	}
	s.scene = scene
	s.fog = s.fog && scene.Fog
	s.thunder = s.thunder && scene.Lightning
	if !scene.Clouds {
		s.clouds = 0
	}
	for i := range s.fall {
		s.fall[i].density = s.fall[i].density * scene.Precipitation / 100
	}
	return s
}

func skyFor(code int) sky {
	rain := func(c color.Color, density int, speed float64) precipitation {
		return precipitation{glyphs: []rune{'/'}, color: c, density: density, speed: speed}
	}
	drizzle := func(c color.Color, density int) precipitation {
		return precipitation{glyphs: []rune{'\'', ','}, color: c, density: density, speed: 0.5}
	}
	snow := func(c color.Color, density int, speed float64, glyphs ...rune) precipitation {
		return precipitation{glyphs: glyphs, color: c, density: density, speed: speed, snow: true}
	}

	switch code {
	case 0:
		return sky{open: true}
	case 1:
		return sky{open: true, clouds: 1}
	case 2:
		return sky{open: true, clouds: 3}
	case 3:
		return sky{clouds: 6}
	case 45, 48:
		return sky{fog: true}
	case 51, 53, 55:
		return sky{clouds: 4, fall: []precipitation{drizzle(ColorWeatherDrizzle, 20+8*(code-51))}}
	case 56, 57:
		return sky{clouds: 4, fall: []precipitation{
			drizzle(ColorWeatherFreezingDrizzle, 30),
			snow(ColorWeatherFreezingDrizzle, 15, 0.25, '*'),
		}}
	case 61, 63, 65:
		return sky{clouds: 5, fall: []precipitation{rain(ColorWeatherRain, 25+12*(code-61), 0.7+0.1*float64(code-61))}}
	case 66, 67:
		return sky{clouds: 5, fall: []precipitation{
			rain(ColorWeatherFreezingRain, 35, 0.8),
			snow(ColorWeatherFreezingRain, 20, 0.35, '*'),
		}}
	case 71, 73, 75:
		return sky{clouds: 4, fall: []precipitation{snow(ColorWeatherSnowfall, 25+16*(code-71), 0.16+0.03*float64(code-71), '*', '.')}}
	case 77:
		return sky{clouds: 4, fall: []precipitation{snow(ColorWeatherSnowGrains, 50, 0.35, '.')}}
	case 80, 81, 82:
		return sky{clouds: 5, fall: []precipitation{rain(ColorWeatherRainShowers, 35+25*(code-80), 1.2)}}
	case 85, 86:
		return sky{clouds: 5, fall: []precipitation{snow(ColorWeatherSnowShowers, 55+35*(code-85), 0.4, '*')}}
	case 95:
		return sky{clouds: 6, thunder: true, fall: []precipitation{rain(ColorWeatherRain, 45, 1.2)}}
	case 96, 99:
		return sky{clouds: 6, thunder: true, fall: []precipitation{
			rain(ColorWeatherRain, 35, 1.2),
			snow(ColorWeatherThunderstormHail, 25, 0.7, 'o'),
		}}
	default:
		return sky{clouds: 2, fog: true}
	}
}

func (s *sky) flash(frame int) bool {
	f := frame % thunderPeriod
	return s.thunder && (f < 2 || f == 3)
}

func (s *sky) draw(g *canvas, isDay bool, frame int, ground func(x int) int) {
	focus := g.w * 2 / 5
	big := g.h >= 24 && g.w >= 60

	if s.open && !isDay {
		if s.scene.Stars {
			drawStars(g, frame)
		}
	}
	if s.open && !isDay && s.scene.Moon {
		drawMoon(g, focus, 1+s.top, s.moon, s.southern, big, s.colorful)
	}
	if s.open && isDay && s.scene.Sun {
		frames := sunFrames
		if big {
			frames = bigSunFrames
		}
		sun := frames[frame/8%len(frames)]
		g.sprite(s.sun-len(sun[0])/2, 1+s.top, sun, ColorWeatherClear)
	}
	if s.scene.Landscape {
		s.drawHills(g, isDay, ground)
	}
	if s.fog {
		drawFog(g, frame)
	}
	for i := range s.fall {
		if p := &s.fall[i]; p.snow {
			p.drawSnow(g, frame, i)
		} else {
			p.drawRain(g, frame)
		}
	}
	if s.thunder && frame%thunderPeriod < 5 {
		x := focus - 5 + int(noise(frame/thunderPeriod, 7)%7)
		g.sprite(x, 3+s.top, bolt, shade(ColorWeatherThunderstorm, 1.5))
	}
	s.drawClouds(g, frame)
}

func (s *sky) drawHills(g *canvas, isDay bool, ground func(x int) int) {
	land := ColorLand
	for i := range s.fall {
		if s.fall[i].snow {
			land = ColorWeatherSnowfall
		}
	}
	k := 0.75
	if !isDay {
		k = 0.55
	}

	top := func(x int) int {
		hill := 1 + math.Sin(float64(x)*0.075+1)*0.6 + math.Sin(float64(x)*0.19)*0.3
		return ground(x) - 1 - int(math.Round(hill*float64(g.h)*0.075))
	}
	for x := 5; x < g.w; x += 13 + int(noise(x, 5)%9) {
		g.sprite(x, top(x+2)-len(tree)+2, tree, shade(land, k*0.8))
	}
	for x := 0; x < g.w; x++ {
		y, next := top(x), top(x+1)
		r := '_'
		switch {
		case next < y:
			r = '/'
		case next > y:
			y, r = y+1, '\\'
		}
		g.set(x, y, r, shade(land, k))
		for below := y + 1; below < g.h; below++ {
			r := ' '
			if noise(x*131+below, 6)%9 == 0 {
				r = '\''
			}
			g.set(x, below, r, shade(land, k*0.55))
		}
	}
}

func drawStars(g *canvas, frame int) {
	for i := 0; i < g.w*g.h/22; i++ {
		r, k := '.', 0.55
		if (frame/10+int(noise(i, 3)%7))%7 == 0 {
			r, k = '+', 1
		}
		g.set(int(noise(i, 1)%uint32(g.w)), int(noise(i, 2)%uint32(g.h)), r, shade(ColorMoon, k))
	}
}

func drawFog(g *canvas, frame int) {
	for y := 0; y < g.h; y++ {
		shift := frame / (5 + y%3*2)
		if y%2 == 1 {
			shift = -shift
		}
		col := shade(ColorWeatherFog, 0.5+0.5*float64(y%3)/2)
		for x := 0; x < g.w; x++ {
			if p := mod(x+shift+y*7, 17); p < 7 {
				g.set(x, y, '_', col)
			} else if p > 9 && p < 14 {
				g.set(x, y, '-', col)
			}
		}
	}
}

func (p *precipitation) drawRain(g *canvas, frame int) {
	for y := 0; y < g.h; y++ {
		for x := 0; x < g.w; x++ {
			lane := x + y
			if int(noise(lane, 11)%100) >= p.density {
				continue
			}
			depth := 1.0
			if noise(lane, 13)%2 == 0 {
				depth = 0.6
			}
			period := 5 + int(noise(lane, 14)%4)
			if mod(y-int(float64(frame)*p.speed*(0.4+0.6*depth))+int(noise(lane, 12)%97), period) < 2 {
				g.set(x, y, p.glyphs[y%len(p.glyphs)], shade(p.color, depth))
			}
		}
	}
}

func (p *precipitation) drawSnow(g *canvas, frame, seed int) {
	flakes := g.w * g.h * p.density / 700
	for i := 0; i < flakes; i++ {
		depth := 1.0
		if i%3 == 0 {
			depth = 0.55
		}
		y := (int(float64(frame)*p.speed*(0.5+0.5*depth)) + int(noise(i, 21+seed)%997)) % g.h
		sway := math.Sin(float64(frame)/11 + float64(i))
		x := mod(int(noise(i, 31+seed)%uint32(g.w))+int(math.Round(sway)), g.w)
		g.set(x, y, p.glyphs[i%len(p.glyphs)], shade(p.color, depth))
	}
}

func (s *sky) drawClouds(g *canvas, frame int) {
	col := ColorWeatherOvercast
	if s.open {
		col = ColorWeatherPartlyCloudy
	}

	const margin = 15
	loop := g.w + margin
	for i := s.clouds - 1; i >= 0; i-- {
		shape, y, k := cloudBig, 0, 1.0
		if i%2 == 1 || s.clouds == 1 || g.h < 8 {
			shape, y, k = cloudSmall, i%3, 0.7
		}
		x := (i*loop/s.clouds+frame/6)%loop - margin
		g.sprite(x, y+s.top, shape, shade(col, k))
	}
}

func mod(a, b int) int {
	return (a%b + b) % b
}

func noise(i, seed int) uint32 {
	h := uint32(i)*374761393 + uint32(seed)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	return h ^ (h >> 16)
}
