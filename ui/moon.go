package ui

import (
	"math"
	"slices"
	"strings"
	"time"
)

const (
	moonNew = iota
	moonWaxingCrescent
	moonFirstQuarter
	moonWaxingGibbous
	moonFull
	moonWaningGibbous
	moonLastQuarter
	moonWaningCrescent
	moonPhases
)

var (
	moonShapes = map[int][]string{
		moonFull: {
			`   ___   `,
			` _/   \_ `,
			`/  o    \`,
			`\_    ._/`,
			`  \___/  `,
		},
		moonWaningGibbous: {
			`   ___   `,
			` _/  \   `,
			`/  o  |  `,
			`\_   /   `,
			`  \__/   `,
		},
		moonLastQuarter: {
			`   __    `,
			` _/ |    `,
			`/ o |    `,
			`\_  |    `,
			`  \_|    `,
		},
		moonWaningCrescent: {
			`   __    `,
			` _/ /    `,
			`/  |     `,
			`\_  \    `,
			`  \__\   `,
		},
	}

	bigMoonShapes = map[int][]string{
		moonFull: {
			`    _______    `,
			`  _/       \_  `,
			` /   o       \ `,
			`|         .   |`,
			`|  .    O     |`,
			`|     .       |`,
			` \_       o _/ `,
			`   \_______/   `,
		},
		moonWaningGibbous: {
			`    ______     `,
			`  _/      \    `,
			` /   o     \   `,
			`|         . |  `,
			`|  .    O   |  `,
			`|     .     |  `,
			` \_        /   `,
			`   \______/    `,
		},
		moonLastQuarter: {
			`    ____       `,
			`  _/    |      `,
			` /   o  |      `,
			`|       |      `,
			`|  .    |      `,
			`|     . |      `,
			` \_     |      `,
			`   \____|      `,
		},
		moonWaningCrescent: {
			`    ____       `,
			`  _/  _/       `,
			` /   /         `,
			`|   |          `,
			`| . |          `,
			`|   |          `,
			` \_  \_        `,
			`   \___\       `,
		},
	}

	moonMirror = map[rune]rune{'/': '\\', '\\': '/'}
)

func moonPhase(t time.Time) int {
	j2000 := time.Date(2000, time.January, 1, 12, 0, 0, 0, time.UTC)
	centuries := t.Sub(j2000).Hours() / 24 / 36525
	sin := func(degrees float64) float64 {
		return math.Sin(degrees * math.Pi / 180)
	}

	elongation := 297.8502 + 445267.1114*centuries
	sun := 357.5291 + 35999.0503*centuries
	moon := 134.9634 + 477198.8675*centuries

	angle := elongation +
		6.289*sin(moon) -
		2.100*sin(sun) +
		1.274*sin(2*elongation-moon) +
		0.658*sin(2*elongation) +
		0.214*sin(2*moon) +
		0.110*sin(elongation)
	return mod(int(math.Round(angle/(360/moonPhases))), moonPhases)
}

func mirrorMoon(shape []string) []string {
	mirrored := make([]string, len(shape))
	for i, line := range shape {
		runes := []rune(line)
		slices.Reverse(runes)
		for j, r := range runes {
			if m, ok := moonMirror[r]; ok {
				runes[j] = m
			}
		}
		mirrored[i] = string(runes)
	}
	return mirrored
}

func drawMoon(g *canvas, center, top, phase int, southern, big, colorful bool) {
	shapes := moonShapes
	if big {
		shapes = bigMoonShapes
	}
	disc := shapes[moonFull]
	x := center - len(disc[0])/2

	if colorful {
		outline := make([]string, len(disc))
		for i, line := range disc {
			outline[i] = strings.NewReplacer("o", " ", "O", " ", ".", " ").Replace(line)
		}
		g.sprite(x, top, outline, shade(ColorMoon, 0.3))
	} else {
		for i, line := range disc {
			left := len(line) - len(strings.TrimLeft(line, " "))
			g.row(x+left, x+len(line)-left-1, top+i, ' ', nil)
		}
	}

	if phase == moonNew {
		return
	}
	lit := shapes[max(phase, moonPhases-phase)]
	if (phase < moonFull) != southern && phase != moonFull {
		lit = mirrorMoon(lit)
	}
	g.sprite(x, top, lit, ColorMoon)
}
