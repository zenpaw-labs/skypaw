package ui

import (
	"image/color"
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/zenpaw-labs/skypaw/utils/cfg"
)

const sceneFrameInterval = 100 * time.Millisecond

type SceneTickMsg time.Time

func sceneInterval(c cfg.UserConfig) time.Duration {
	return time.Second / time.Duration(c.Animation.FPS)
}

func DoSceneTick(c cfg.UserConfig) tea.Cmd {
	return tea.Tick(sceneInterval(c), func(t time.Time) tea.Msg {
		return SceneTickMsg(t)
	})
}

type canvas struct {
	w, h  int
	cells []uv.Cell
}

func newCanvas(w, h int) *canvas {
	c := &canvas{w: w, h: h, cells: make([]uv.Cell, w*h)}
	for i := range c.cells {
		c.cells[i] = uv.EmptyCell
	}
	return c
}

func (c *canvas) set(x, y int, r rune, col color.Color) {
	if x >= 0 && x < c.w && y >= 0 && y < c.h {
		c.cells[y*c.w+x] = uv.Cell{Content: string(r), Width: 1, Style: uv.Style{Fg: col}}
	}
}

func (c *canvas) empty(x, y int) bool {
	return x < 0 || x >= c.w || y < 0 || y >= c.h || c.cells[y*c.w+x].Content == " "
}

func (c *canvas) row(from, to, y int, r rune, col color.Color) {
	for x := from; x <= to; x++ {
		c.set(x, y, r, col)
	}
}

func (c *canvas) sprite(x, y int, lines []string, col color.Color) {
	for dy, line := range lines {
		start := len(line) - len(strings.TrimLeft(line, " "))
		for dx, r := range strings.TrimRight(line, " ") {
			if dx >= start {
				c.set(x+dx, y+dy, r, col)
			}
		}
	}
}

func (c *canvas) text(x, y int, s string) {
	w, h := lipgloss.Size(s)
	buf := uv.NewScreenBuffer(w, h)
	uv.NewStyledString(s).Draw(buf, buf.Bounds())
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			if cell := buf.CellAt(dx, dy); cell != nil && x+dx >= 0 && x+dx < c.w && y+dy >= 0 && y+dy < c.h {
				c.cells[(y+dy)*c.w+x+dx] = *cell
			}
		}
	}
}

func (c *canvas) continuation(x, y int) bool {
	return x >= 0 && x < c.w && y >= 0 && y < c.h && c.cells[y*c.w+x].Width == 0
}

func (c *canvas) card(x, y int, s string) {
	w, h := lipgloss.Size(s)
	for i := y; i < y+h; i++ {
		if c.continuation(x-1, i) {
			c.set(x-2, i, ' ', nil)
		}
		if c.continuation(x+w+1, i) {
			c.set(x+w+1, i, ' ', nil)
		}
		c.row(x-1, x+w, i, ' ', nil)
	}
	c.text(x, y, s)
}

func (c *canvas) render(colorful bool) string {
	var sb strings.Builder
	for y := 0; y < c.h; y++ {
		if y > 0 {
			sb.WriteByte('\n')
		}
		for x := 0; x < c.w; {
			first := &c.cells[y*c.w+x]
			var run strings.Builder
			for x < c.w && c.cells[y*c.w+x].Style.Equal(&first.Style) {
				if cell := &c.cells[y*c.w+x]; cell.Width > 0 {
					run.WriteString(cell.Content)
				}
				x++
			}
			if colorful && !first.Style.IsZero() {
				sb.WriteString(first.Style.Styled(run.String()))
			} else {
				sb.WriteString(run.String())
			}
		}
	}
	return sb.String()
}

func shade(c color.Color, k float64) color.Color {
	r, g, b, _ := c.RGBA()
	f := func(v uint32) uint8 {
		x := float64(v) / 257
		if k > 1 {
			return uint8(x + (255-x)*math.Min(k-1, 1))
		}
		return uint8(x * k)
	}
	return color.RGBA{f(r), f(g), f(b), 255}
}

type perspective struct {
	left, right int
	horizon     float64
	shrink      float64
}

func (p perspective) at(y float64, x int) float64 {
	k := float64(x-p.left) / float64(p.right-p.left)
	return p.horizon + (y-p.horizon)*(1-(1-p.shrink)*k)
}

func (p perspective) middle() int {
	return p.left + int(math.Round(float64(p.right-p.left)/(1+p.shrink)))
}

func (p perspective) edge(c *canvas, from, to int, y float64, col color.Color) {
	for x := from; x <= to; x++ {
		p.dash(c, x, y, col)
	}
}

func (p perspective) dash(c *canvas, x int, y float64, col color.Color) {
	if level := int(math.Round(p.at(y, x) * 2)); level%2 == 0 {
		c.set(x, level/2-1, '_', col)
	} else {
		c.set(x, level/2, '-', col)
	}
}

func (p perspective) post(c *canvas, x int, bottom float64, col color.Color) {
	for y := 0; y < int(math.Round(p.at(bottom, x))); y++ {
		c.set(x, y, '|', col)
	}
}

type sceneLayout struct {
	window    int
	sill      float64
	catBase   int
	catHeight int

	code     int
	isDay    bool
	moon     int
	southern bool
	frame    int
	sleep    float64
	textures bool
	cat      cfg.CatConfig
	scene    cfg.SceneConfig

	snow    bool
	floor   int
	desk    *deskClock
	garland *garland
	tree    *christmasTree
}

func catWidth(height int) int {
	return int(math.Ceil(float64(height)*1.3)) + 6
}

func sleepLeft(center, height int) int {
	return center - int(math.Ceil(float64(height)*0.74)) - 2
}

func drawScene(c *canvas, l sceneLayout) {
	weather := configuredSky(l.code, l.scene, l.snow)
	weather.moon, weather.southern, weather.colorful = l.moon, l.southern, l.textures
	glow := 1.0
	if weather.flash(l.frame) {
		glow = 1.75
	}

	rows := float64(c.h)
	p := perspective{left: l.window, horizon: rows * 0.16, shrink: 0.72}
	p.right = c.w - 5 - int((rows-l.sill*0.8)*0.6)
	if p.right-p.left < 12 || c.h < 8 {
		return
	}

	if l.textures && l.scene.Wallpaper {
		drawWallpaper(c, glow)
	}

	cornice := newCornice(p, c.h)
	hangs := l.garland != nil && !l.garland.onCat && c.h >= minCorniceRows
	hasCornice := hangs || l.scene.Cornice && c.h >= minCorniceRows
	if hasCornice {
		weather.top = cornice.row + 1
	}
	if hangs && c.h >= 24 {
		weather.top += l.garland.rows(c.h)
	}

	weather.sun = (p.middle() - p.left + 1) / 2
	glass := newCanvas(p.right-p.left-1, c.h)
	weather.draw(glass, l.isDay, l.frame, func(x int) int {
		return int(math.Round(p.at(l.sill, p.left+1+x)))
	})
	for x := 0; x < glass.w; x++ {
		for y := 0; float64(y)+0.5 < p.at(l.sill, p.left+1+x) && y < c.h; y++ {
			c.cells[y*c.w+p.left+1+x] = glass.cells[y*glass.w+x]
		}
	}
	drawWindow(c, p, l.sill, glow)

	if hasCornice {
		cornice.draw(c, glow)
	}

	drawSill(c, p, l, glow)
	if hangs {
		l.garland.hang(c, cornice, glow)
	}

	center := c.w - int(math.Ceil(float64(l.catHeight)*0.69)) - 5
	free, catLeft := p.left+5, center-int(float64(l.catHeight)*0.6)
	if l.desk != nil {
		x := free
		space := catLeft - x - 1
		w, h := l.desk.size(true)
		big := !l.desk.small && w <= space && float64(h+4) <= l.sill
		if !big {
			w, _ = l.desk.size(false)
		}
		l.desk.draw(c, x, int(math.Round(p.at(l.sill, x+w/2)))+2, big)
		free = x + w + 1
	}
	if l.tree != nil {
		base := func(x int) int {
			surface := int(math.Round(p.at(l.sill, x)))
			return max(surface, min(surface+2, l.floor))
		}
		top, to := cornice.row+1, min(catLeft, p.right)-1
		if l.cat.Sleep != cfg.SleepNever && l.catHeight >= minCatRows {
			asleep := min(sleepLeft(center, l.catHeight), p.right) - 1
			if _, _, fits := l.tree.measure(free, asleep, top, l.sill, base); fits {
				to = asleep
			}
		}
		l.tree.draw(c, free, to, top, l.sill, base, glow)
	}
	drawCat(c, center, l, glow)
}

func drawWallpaper(c *canvas, glow float64) {
	col := shade(ColorWallpaper, 0.3*glow)
	for y := 1; y < c.h; y += 3 {
		for x := 1 + (y/3%2)*5; x < c.w; x += 10 {
			c.sprite(x, y, []string{`\|/`}, col)
		}
	}
}

func drawWindow(c *canvas, p perspective, sill, glow float64) {
	outer := shade(ColorWindow, glow)
	inner := shade(ColorWindow, 0.62*glow)

	for _, x := range [...]int{p.left + 1, p.left + 2, p.right - 1} {
		for y := 0; y < int(math.Round(p.at(sill, x))); y++ {
			c.set(x, y, ' ', nil)
		}
	}
	middle := p.middle()
	for _, x := range [...]int{p.left + 3, middle, middle + 1, p.right - 2} {
		p.post(c, x, sill, inner)
	}
	p.post(c, p.left, sill, outer)
	p.post(c, p.right, sill, shade(ColorWindow, 0.8*glow))
}

func drawSill(c *canvas, p perspective, l sceneLayout, glow float64) {
	for y := 0; y < c.h; y++ {
		for x := 0; x < c.w; x++ {
			if float64(y)+0.5 > p.at(l.sill, x) {
				c.set(x, y, ' ', nil)
			}
		}
	}

	if l.textures && l.scene.SillTexture {
		wood := shade(ColorSill, 0.38*glow)
		for i, y := 1, l.sill+1.6; p.at(y, c.w) < float64(c.h); i, y = i+1, y+1.9 {
			for x := 0; x < c.w; x++ {
				if noise((x+i*5)/11, i)%5 >= 2 {
					p.dash(c, x, y, wood)
				}
			}
		}
	}
	p.edge(c, 0, c.w-1, l.sill, shade(ColorSill, glow))
}

var (
	catFront = [][2]float64{
		{0.00, -0.225}, {0.06, -0.235}, {0.12, -0.270}, {0.23, -0.260}, {0.30, -0.175}, {0.35, -0.155},
		{0.45, -0.175}, {0.64, -0.195}, {0.80, -0.215}, {0.91, -0.205}, {1.00, -0.280},
	}
	catBack = [][2]float64{
		{0.00, 0.085}, {0.12, 0.095}, {0.25, 0.060}, {0.30, 0.060}, {0.38, 0.110}, {0.47, 0.180},
		{0.57, 0.260}, {0.68, 0.320}, {0.80, 0.345}, {0.90, 0.330}, {1.00, 0.265},
	}

	sleepFront = [][2]float64{{0.00, 0.000}, {0.15, -0.080}, {0.40, -0.150}, {1.00, -0.200}}
	sleepBack  = [][2]float64{{0.00, 0.170}, {0.12, 0.250}, {0.35, 0.330}, {0.70, 0.370}, {1.00, 0.330}}
)

const (
	neck        = 0.3
	sleepHeight = 0.36
)

func interpolate(points [][2]float64, t float64) float64 {
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		if t <= b[0] {
			return a[1] + (b[1]-a[1])*(t-a[0])/(b[0]-a[0])
		}
	}
	return points[len(points)-1][1]
}

const minCatRows = 6

func drawCat(c *canvas, center int, l sceneLayout, glow float64) {
	height, sill := l.catHeight, l.catBase
	if height < minCatRows {
		return
	}
	mix := func(sitting, sleeping float64) float64 {
		return sitting + (sleeping-sitting)*l.sleep
	}
	columns := func(x float64) int {
		return int(math.Round(x * float64(height) * 2))
	}

	ears := max(2, int(math.Round(float64(height)*0.12)))
	full := height - ears
	headRows := int(math.Round(float64(full) * neck))
	sitting := full - headRows
	bodyRows := int(math.Round(mix(float64(sitting), math.Max(float64(height)*sleepHeight, float64(headRows+1)))))
	bodyTop := sill - bodyRows + 1
	headTop := int(math.Round(mix(float64(sill-full+1), float64(sill-headRows+1))))
	headShift := columns(mix(0, -0.10))

	line := func(y int) color.Color {
		top := min(bodyTop, headTop-ears)
		k := 1.12 - 0.35*float64(y-top)/float64(sill-top+1)
		return shade(ColorCat, k*glow)
	}

	start := float64(headRows) / float64(full)
	body := func(sit, sleep [][2]float64) func(row int) int {
		return func(row int) int {
			t := float64(row) / float64(bodyRows)
			return center + columns(mix(interpolate(sit, start+(1-start)*t), interpolate(sleep, t)))
		}
	}
	bodyFront, bodyBack := body(catFront, sleepFront), body(catBack, sleepBack)
	c.row(bodyFront(0)+1, bodyBack(0)-1, bodyTop-1, '_', line(bodyTop))
	drawFur(c, bodyTop, bodyRows, bodyFront, bodyBack, glow, l.textures && l.cat.Fur)
	c.row(bodyFront(bodyRows), bodyBack(bodyRows), sill, '_', line(sill))
	drawSides(c, bodyTop, bodyRows, bodyFront, bodyBack, line)
	if l.garland != nil && l.garland.onCat {
		l.garland.wrap(c, catBody{bodyTop, bodyRows, bodyFront, bodyBack}, height, glow)
	}

	head := func(points [][2]float64) func(row int) int {
		return func(row int) int {
			return center + headShift + columns(interpolate(points, float64(row)/float64(full)))
		}
	}
	headFront, headBack := head(catFront), head(catBack)
	left, right := min(headFront(0), headBack(0)-4*ears), headBack(0)
	front := func(row int) int {
		if row == 0 {
			return left
		}
		return headFront(row)
	}
	drawFur(c, headTop, headRows, front, headBack, glow, l.textures && l.cat.Fur)
	if headTop+headRows-1 == sill {
		c.row(front(headRows), headBack(headRows), sill, '_', line(sill))
	}
	drawSides(c, headTop, headRows, front, headBack, line)
	if turned := (l.sleep - faceAppears) / (1 - faceAppears); turned > 0 && l.cat.SleepFace {
		drawFace(c, headTop, headRows, front, headBack, turned, glow)
	}

	for i := 0; i < ears; i++ {
		y := headTop - ears + i
		for _, tip := range [...]int{left + ears - 1, right - ears} {
			c.row(tip-i+1, tip+i, y, ' ', nil)
			if l.cat.EarTwitch && i == 0 && tip == right-ears && l.frame%70 < 3 {
				c.set(tip+1, y, '_', line(y))
				continue
			}
			c.set(tip-i, y, '/', line(y))
			c.set(tip+1+i, y, '\\', line(y))
		}
		if i == ears-1 {
			c.row(left+2*ears, right-2*ears, y, '_', line(y))
		}
	}

	tail := catTail{
		mid:   center + columns(mix(0.15, 0.22)),
		sill:  sill,
		rows:  int(math.Round(mix(float64(min(c.h-1-sill, max(1, max(7, height*2/5)*l.cat.TailLength/100))), 1))),
		wrap:  mix(0, float64(columns(0.46))*math.Min(float64(l.cat.TailLength)/100, 1)),
		sway:  1 - l.sleep,
		frame: l.frame,
	}
	if l.cat.TailLength > 0 {
		tail.draw(c, line(sill))
	}
	if l.sleep == 1 && l.cat.Snore {
		drawSnore(c, right, min(headTop-ears, bodyTop-1)-1, height/3, l.frame, l.cat.SnoreLetters)
	}
}

func drawFur(c *canvas, top, rows int, front, back func(row int) int, glow float64, fur bool) {
	for i := 0; i < rows; i++ {
		y, from, to := top+i, min(front(i), front(i+1)), max(back(i), back(i+1))
		c.row(from, to, y, ' ', nil)
		for x := from + 2; fur && x < to-1; x++ {
			if mod(x+y*3, 7) != 0 {
				continue
			}
			r := '|'
			if k := float64(x-from) / float64(to-from); k < 0.36 {
				r = '/'
			} else if k > 0.64 {
				r = '\\'
			}
			c.set(x, y, r, shade(ColorCat, 0.36*glow))
		}
	}
}

func drawSides(c *canvas, top, rows int, front, back func(row int) int, line func(y int) color.Color) {
	for i := 0; i < rows; i++ {
		drawEdge(c, front(i), front(i+1), top+i, line(top+i))
		drawEdge(c, back(i), back(i+1), top+i, line(top+i))
	}
}

const faceAppears = 0.6

func drawFace(c *canvas, top, rows int, front, back func(row int) int, turned, glow float64) {
	eyes, nose := []string{`\_/   \_/`}, []string{"v"}
	eyesRow := max(1, rows/2-1)
	noseRow := eyesRow + 1
	whisker := 3
	if back(eyesRow)-front(eyesRow) >= 24 {
		eyes, nose = []string{`\___/     \___/`}, []string{`\_/`, ` | `, `\_|_/`}
		eyesRow = rows/2 - 2
		noseRow = eyesRow + 2
		whisker = 6
	}

	inside := func(x, row int) bool {
		return x > max(front(row), front(row+1)) && x < min(back(row), back(row+1))
	}
	for row := eyesRow; row < min(noseRow+len(nose), rows-1); row++ {
		for x := front(row); x <= back(row); x++ {
			if inside(x, row) {
				c.set(x, top+row, ' ', nil)
			}
		}
	}

	width := back(eyesRow) - front(eyesRow)
	middle := front(eyesRow) + width/2 - int(math.Round((1-turned)*float64(width)/2))
	part := func(row int, lines []string, k float64) {
		for i, line := range lines {
			for j, r := range line {
				x := middle - len(line)/2 + j
				if r != ' ' && row+i < rows-1 && inside(x, row+i) {
					c.set(x, top+row+i, r, shade(ColorCat, k*turned*glow))
				}
			}
		}
	}
	part(eyesRow, eyes, 1.2)
	part(noseRow, nose, 1.4)

	length := int(math.Round(float64(whisker) * turned))
	for row := noseRow; row < min(noseRow+2, rows-1); row++ {
		left, right := min(front(row), front(row+1)), max(back(row), back(row+1))
		for i := 1; i <= length; i++ {
			for _, x := range [...]int{left - i + whisker/2 + 1, right + i - whisker/2 - 1} {
				onOutline := (x == left || x == right) && !c.empty(x, top+row)
				if !onOutline {
					c.set(x, top+row, '-', shade(ColorCat, 1.5*turned*glow))
				}
			}
		}
	}
}

func drawSnore(c *canvas, x, bottom, rows, frame int, text []string) {
	const letters, period = 3, 60
	for i := 0; i < letters; i++ {
		k := float64(mod(frame+i*period/letters, period)) / period
		letter := text[0]
		if k > 0.4 {
			letter = text[1]
		}
		c.text(x+int(k*float64(rows)*1.5), bottom-int(k*float64(rows)), colored(letter, shade(ColorMoon, 1-0.7*k)))
	}
}

func drawEdge(c *canvas, x, next, y int, col color.Color) {
	switch {
	case next < x:
		c.set(next, y, '/', col)
		c.row(next+1, x-1, y-1, '_', col)
	case next > x:
		c.set(x, y, '\\', col)
		c.row(x+1, next-1, y, '_', col)
	default:
		c.set(x, y, '|', col)
	}
}

type catTail struct {
	mid, sill, rows, frame int
	wrap, sway             float64
}

func (t catTail) column(row int) int {
	seconds := float64(t.frame) * sceneFrameInterval.Seconds()
	k := float64(row) / float64(t.rows)
	swing := t.sway * float64(t.rows) * 0.85 * k * math.Sin(seconds*1.6-k*1.3)
	wrap := t.wrap * k * (1 + 0.05*math.Sin(seconds*0.8))
	return t.mid + int(math.Round(swing-wrap))
}

func (t catTail) draw(c *canvas, col color.Color) {
	if t.rows < 1 {
		return
	}
	reach := 1 + int(math.Ceil(t.wrap*1.1))

	c.row(t.mid, t.mid+2, t.sill, ' ', nil)
	x := t.mid
	for i := 1; i <= t.rows; i++ {
		y := t.sill + i
		next := max(x-reach, min(x+1, t.column(i)))
		r := '|'
		switch {
		case next < x:
			r = '/'
		case next > x:
			r = '\\'
		}
		right := max(next+3, x+2)
		c.row(next, right-1, y, ' ', nil)
		c.row(next+4, right-1, y, '_', col)
		if i > 1 {
			c.row(next, x-2, y-1, '_', col)
		}
		c.set(next-1, y, r, col)
		c.set(right, y, r, col)
		if i == t.rows {
			c.set(next-1, y, '\\', col)
			c.row(next, right-1, y, '_', col)
			c.set(right, y, '/', col)
		}
		x = next
	}
}

func colored(s string, col color.Color) string {
	return lipgloss.NewStyle().Foreground(col).Render(s)
}
