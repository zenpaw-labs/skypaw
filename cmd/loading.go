package cmd

import (
	"os"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/lipgloss/v2"
	"github.com/zenpaw-labs/skypaw/ui"
)

func withLoading(text string, work func()) {
	info, err := os.Stdout.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		work()
		return
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		work()
	}()

	style := lipgloss.NewStyle().Foreground(ui.ColorLoading)
	frames := spinner.MiniDot.Frames
	ticker := time.NewTicker(spinner.MiniDot.FPS)
	defer ticker.Stop()

	for i := 0; ; i++ {
		line := frames[i%len(frames)] + " " + text
		lipgloss.Print("\r" + style.Render(line))
		select {
		case <-done:
			lipgloss.Print("\r" + strings.Repeat(" ", lipgloss.Width(line)) + "\r")
			return
		case <-ticker.C:
		}
	}
}
