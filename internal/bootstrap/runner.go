package bootstrap

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"

	fyneapp "fyne.io/fyne/v2/app"
	procyonruntime "go.codnect.io/procyon/runtime"

	"github.com/NidusByte-Tech/imperk/assets"
	"github.com/NidusByte-Tech/imperk/internal/autostart"
	"github.com/NidusByte-Tech/imperk/internal/instance"
	"github.com/NidusByte-Tech/imperk/internal/logging"
	"github.com/NidusByte-Tech/imperk/internal/power"
	"github.com/NidusByte-Tech/imperk/internal/scheduler"
	"github.com/NidusByte-Tech/imperk/internal/timer"
	"github.com/NidusByte-Tech/imperk/internal/ui"
	"github.com/NidusByte-Tech/imperk/internal/update"
)

// Runner is the Procyon-owned desktop lifecycle. Its Run method deliberately
// blocks in Fyne's event loop so Procyon's application context remains alive
// until the user exits through the tray menu.
type Runner struct {
	logger  *logging.Logger
	engine  *timer.Engine
	power   *power.Service
	desktop *ui.Desktop
	// instance is nil when the lock could not be checked.
	instance *instance.Lock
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
	background := slices.Contains(os.Args[1:], autostart.BackgroundFlag)
	if running := r.lockInstance(ctx, background); running {
		return nil
	}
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
	// A dry run is for testing, so it leaves the sign-in entry alone.
	if r.power.Enabled() {
		if err := autostart.Refresh(); err != nil {
			r.logger.Warn(ctx, "could not update the sign-in entry: {}", err)
		}
	}
	application := fyneapp.NewWithID(AppID)
	application.SetIcon(assets.AppIcon)
	application.Settings().SetTheme(ui.Theme())
	r.desktop = ui.New(application, r.engine)
	r.desktop.SetForceCloseHandler(r.power.SetForceClose)
	r.desktop.Connect(func(services *ui.Services) {
		services.StartsAtLogin, services.SetStartAtLogin = autostart.Enabled, autostart.Set
		if r.instance != nil {
			services.ShowRequested = r.instance.ShowRequested
			services.ReleaseInstance = r.instance.Release
			services.RetakeInstance = func() { _ = r.instance.Reacquire() }
		}
	})
	r.desktop.Run(background)
	r.logger.Info(ctx, "Fyne desktop lifecycle stopped")
	return nil
}

// lockInstance reports whether another copy is already running, after asking
// it to show its window. A dry run has a lock of its own, so testing never
// brings up the real timer.
func (r *Runner) lockInstance(ctx context.Context, background bool) (running bool) {
	root, err := fyneConfigRoot()
	if err != nil {
		r.logger.Warn(ctx, "could not find the settings folder: {}", err)
		return false
	}
	dir, name := filepath.Join(root, AppID), "imperk"
	if !r.power.Enabled() {
		name = "imperk-dry-run"
	}
	r.instance, err = instance.Acquire(dir, name)
	if errors.Is(err, instance.ErrRunning) {
		r.logger.Info(ctx, "Imperk is already running")
		if !background {
			if err := instance.RequestShow(dir, name); err != nil {
				r.logger.Warn(ctx, "could not show the running copy: {}", err)
			}
		}
		return true
	}
	if err != nil {
		r.logger.Warn(ctx, "could not check for a running copy: {}", err)
	}
	return false
}

func (r *Runner) Dispose() error {
	if r.desktop != nil {
		r.desktop.Close()
	}
	r.engine.Close()
	if r.instance != nil {
		r.instance.Release()
	}
	return nil
}
