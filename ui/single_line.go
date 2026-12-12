package ui

import (
	"errors"
	"strings"

	"github.com/zenpaw-labs/skypaw/utils/cfg"
)

func SingleLine(c cfg.UserConfig, version string) (string, error) {
	m := InitialModel(c, version)
	fetch := m.startUpdate()
	for waiting := true; waiting; {
		msg := fetch()
		next, cmd := m.Update(msg)
		m, fetch = next.(Model), cmd
		_, waiting = msg.(GeocodingMsg)
		if _, ok := msg.(ForecastMsg); ok {
			m.saveCache()
		}
	}
	if m.Err != nil {
		return "", errors.New(m.errorText())
	}
	out := strings.ReplaceAll(m.execTemplate(m.tmplSingle, m.outputData()), "\r", "")
	return strings.ReplaceAll(out, "\n", " "), nil
}
