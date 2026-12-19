package bootstrap

import (
	"context"

	fyneapp "fyne.io/fyne/v2/app"
	procyonruntime "go.codnect.io/procyon/runtime"

	"github.com/berksemerci/imperk/assets"
	"github.com/berksemerci/imperk/internal/logging"
	"github.com/berksemerci/imperk/internal/power"
	"github.com/berksemerci/imperk/internal/scheduler"
	"github.com/berksemerci/imperk/internal/timer"
	"github.com/berksemerci/imperk/internal/ui"
	"github.com/berksemerci/imperk/internal/update"
)

// Runner is the Procyon-owned desktop lifecycle. Its Run method deliberately
// blocks in Fyne's event loop so Procyon's application context remains alive
// until the user exits through the tray menu.
type Runner struct {
	logger  *logging.Logger
	engine  *timer.Engine
	power   *power.Service
	desktop *ui.Desktop
}

func NewRunner() *Runner {
	// Logs go to the user's folder so they survive moving the program.
	if dir, err := logging.Dir(); err == nil {
		_ = logging.ConfigureFile(dir)
	}
	schedulerService := scheduler.NewChrono()
	powerService := power.NewFromEnvironment()
	return &Runner{
		logger: logging.New("imperk"),
		engine: timer.NewEngine(timer.SystemClock{}, schedulerService, powerService),
		power:  powerService,
	}
}

func (r *Runner) Run(_ procyonruntime.Context, _ *procyonruntime.Args) error {
	ctx := context.Background()
	r.logger.Info(ctx, "starting Fyne desktop lifecycle")
	if !r.power.Enabled() {
		r.logger.Warn(ctx, "dry-run mode: native power actions are disabled by IMPERK_DRY_RUN=1")
	}

	if root, err := fyneConfigRoot(); err == nil {
		if err := migratePreferences(root); err != nil {
			r.logger.Warn(ctx, "could not copy PC Closer settings: {}", err)
		}
	}
	// A copy updated from PC Closer still has its file name; take Imperk's.
	if moved, err := update.RenameLegacy(assets.AppIcon.Content()); err != nil {
		r.logger.Warn(ctx, "could not rename the PC Closer program: {}", err)
	} else if moved != "" {
		r.logger.Info(ctx, "renamed the PC Closer program to {}", moved)
	}
	application := fyneapp.NewWithID(AppID)
	application.SetIcon(assets.AppIcon)
	application.Settings().SetTheme(ui.Theme())
	r.desktop = ui.New(application, r.engine)
	r.desktop.SetForceCloseHandler(r.power.SetForceClose)
	r.desktop.Run()
	r.logger.Info(ctx, "Fyne desktop lifecycle stopped")
	return nil
}

func (r *Runner) Dispose() error {
	if r.desktop != nil {
		r.desktop.Close()
	}
	r.engine.Close()
	return nil
}
