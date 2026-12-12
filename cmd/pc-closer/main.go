package main

import (
	"io"
	"os"

	"go.codnect.io/procyon"
	"go.codnect.io/procyon/component"
	procyonruntime "go.codnect.io/procyon/runtime"

	"github.com/berksemerci/pc-closer/internal/bootstrap"
)

func init() {
	component.Register(bootstrap.NewRunner, component.AsSingleton())
}

func main() {
	application := procyon.New()
	application.SetBannerPrinter(desktopBanner{})
	if err := application.Run(os.Args[1:]...); err != nil {
		os.Exit(1)
	}
}

// A GUI executable can start with no stdout handle. Procyon normally treats
// a failed write of its startup banner as a fatal startup error.
type desktopBanner struct{}

func (desktopBanner) Print(procyonruntime.Environment, io.Writer) error { return nil }
