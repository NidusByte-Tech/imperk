package ui

import (
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

const aboutWidth, aboutHeight = 520, 418

func (d *Desktop) showAbout() {
	if d.aboutWindow != nil {
		showRoundedWindow(d.aboutWindow)
		d.aboutWindow.RequestFocus()
		return
	}
	window := createWindow(d.app, T("About Imperk"))
	d.aboutWindow = window
	window.SetPadded(false)
	window.SetFixedSize(true)
	window.SetOnClosed(func() {
		if d.aboutWindow == window {
			d.aboutWindow = nil
		}
	})
	note := func(text string) fyne.CanvasObject { return textLine(text, 12, current.muted, false) }
	heading := container.NewBorder(nil, nil, nil, container.NewCenter(brandMark(44, current.ink)),
		container.New(layout.NewCustomPaddedVBoxLayout(5),
			textLine(brandName, sizeSection, current.ink, true),
			textLine(brandAttribution, 10, attributionColor(), true),
			note(brandMotto+"  ·  "+Tf("Version %s · Developed by Berk Semerci", d.services.Version)),
		))
	built := glassPanel(container.New(layout.NewCustomPaddedVBoxLayout(4),
		container.NewBorder(nil, nil, container.NewCenter(textLine(T("Built with Go, Fyne, and Codnect"), sizeCardTitle, current.ink, true)),
			aboutLink(T("Codnect on GitHub"), "https://github.com/codnect")),
		note(T("Procyon runs the app, Chrono schedules actions, and Logy handles logging.")),
		container.NewBorder(nil, nil, container.NewCenter(note(T("Typefaces: Space Grotesk and Manrope."))),
			aboutLink("Google Fonts", "https://fonts.google.com/specimen/Space+Grotesk")),
	), 16, 10, 14)
	licenses := glassPanel(container.New(layout.NewCustomPaddedVBoxLayout(3),
		textLine(T("Licenses"), sizeCardTitle, current.ink, true),
		note(T("Project license: none published. Fyne: BSD 3-Clause.")),
		note(T("Procyon and Logy: Apache 2.0. Chrono: MIT.")),
		note(T("Space Grotesk and Manrope: SIL Open Font License 1.1.")),
	), 16, 10, 14)
	content := container.New(layout.NewCustomPaddedVBoxLayout(10),
		heading,
		note(T("Schedule a shutdown, restart, or sleep. Follow it in the compact widget.")),
		built,
		licenses,
		aboutLink(T("Support on Buy Me a Coffee"), "https://buymeacoffee.com/berksemerci"),
	)
	close := newIconControl("x", T("Close About"), window.Close)
	header := inset(container.NewBorder(nil, nil, nil, container.New(layout.NewCustomPaddedLayout(7, 7, 0, 0), close),
		newWindowTitle(window, T("About"))), 0, 12)
	root := container.NewStack(background(),
		container.NewBorder(header, nil, nil, nil, container.New(layout.NewCustomPaddedLayout(2, 14, 16, 16), content)))
	setRoundedWindowContent(window, root)
	fitToContent(window, root, aboutWidth)
	window.CenterOnScreen()
	showRoundedWindow(window)
}

func aboutLink(label, link string) *widget.Hyperlink {
	target, err := url.Parse(link)
	if err != nil {
		panic(err)
	}
	return widget.NewHyperlink(label, target)
}
