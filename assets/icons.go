package assets

import (
	"fmt"
	"image/color"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
)

// Outline icons drawn on a 24×24 grid with round caps and joins.
var iconPaths = map[string]string{
	"power":    `<path d="M7 6a7.75 7.75 0 1 0 10 0"/><path d="M12 4v8"/>`,
	"restart":  `<path d="M19.95 11a8 8 0 1 0-.5 4M20 4v7h-7"/>`,
	"moon":     `<path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9z"/>`,
	"timer":    `<circle cx="12" cy="13" r="8"/><path d="M12 9v4l2.5 2M10 2h4"/>`,
	"circlex":  `<circle cx="12" cy="12" r="9"/><path d="M10 10l4 4M14 10l-4 4"/>`,
	"x":        `<path d="M18 6L6 18M6 6l12 12"/>`,
	"minus":    `<path d="M5 12h14"/>`,
	"plus":     `<path d="M12 5v14M5 12h14"/>`,
	"widget":   `<rect x="3" y="13" width="9" height="7" rx="2"/><path d="M11 4h8a2 2 0 0 1 2 2v7"/>`,
	"gear":     `<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>`,
	"info":     `<circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/>`,
	"expand":   `<path d="M15 4h5v5M20 4l-7 7M9 20H4v-5"/>`,
	"refresh":  `<path d="M20 11A8 8 0 0 0 4.5 8.5M4 4v5h5M4 13a8 8 0 0 0 15.5 2.5M20 20v-5h-5"/>`,
	"download": `<path d="M12 4v11M7 10l5 5 5-5M5 20h14"/>`,
	"skip":     `<path d="M6 5l9 7-9 7zM19 5v14"/>`,
	"check":    `<path d="M5 12l5 5L20 7"/>`,
}

// Solid shapes, filled instead of stroked.
var filledPaths = map[string]string{
	"square": `<rect x="4" y="4" width="16" height="16" rx="4"/>`,
}

var (
	iconCache   = map[string]fyne.Resource{}
	iconCacheMu sync.Mutex
)

// Icon returns the named icon drawn in the given color. It panics for an
// unknown name, which is a programming error.
func Icon(name string, shade color.Color) fyne.Resource {
	r, g, b, a := shade.RGBA()
	hex := fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
	opacity := float64(a) / 0xffff
	key := fmt.Sprintf("%s-%s-%.3f", name, hex, opacity)

	iconCacheMu.Lock()
	defer iconCacheMu.Unlock()
	if cached, ok := iconCache[key]; ok {
		return cached
	}
	var body strings.Builder
	body.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24">`)
	if path, ok := iconPaths[name]; ok {
		fmt.Fprintf(&body, `<g fill="none" stroke="%s" stroke-opacity="%.3f" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">%s</g>`, hex, opacity, path)
	} else if path, ok := filledPaths[name]; ok {
		fmt.Fprintf(&body, `<g fill="%s" fill-opacity="%.3f">%s</g>`, hex, opacity, path)
	} else {
		panic("unknown icon " + name)
	}
	body.WriteString(`</svg>`)
	resource := fyne.NewStaticResource(key+".svg", []byte(body.String()))
	iconCache[key] = resource
	return resource
}
