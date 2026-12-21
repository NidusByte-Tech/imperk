package power

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync/atomic"

	"github.com/NidusByte-Tech/imperk/internal/timer"
)

// dryRunEnvironmentVariable turns native power actions off when set to "1".
const dryRunEnvironmentVariable = "IMPERK_DRY_RUN"

var ErrDisabled = errors.New("Dry-run mode is on (IMPERK_DRY_RUN=1), so the power action was not run.")

type commandRunner interface {
	Run(context.Context, string, ...string) error
}

// nativeCalls holds the actions made through a system API, not a program.
var nativeCalls = map[string]func() error{}

type execRunner struct{}

func (execRunner) Run(ctx context.Context, name string, args ...string) error {
	if call := nativeCalls[name]; call != nil {
		return call()
	}
	return exec.CommandContext(ctx, name, args...).Run()
}

// Service executes one of the platform-specific, statically allowlisted power
// commands. It never invokes a shell or accepts command names or arguments
// from callers.
type Service struct {
	enabled    bool
	forceClose atomic.Bool
	runner     commandRunner
}

// SetForceClose makes shutdown and restart close open apps without waiting
// for them, on platforms that support it. Sleep is never affected.
func (s *Service) SetForceClose(force bool) { s.forceClose.Store(force) }

// New returns a safe, disabled service for tests and dry runs.
func New() *Service {
	return &Service{runner: execRunner{}}
}

// NewFromEnvironment returns the production service. Native actions are
// enabled unless IMPERK_DRY_RUN is exactly "1".
func NewFromEnvironment() *Service {
	service := New()
	service.enabled = os.Getenv(dryRunEnvironmentVariable) != "1"
	return service
}

// Enabled reports whether the service runs native power commands.
func (s *Service) Enabled() bool { return s.enabled }

func (s *Service) Execute(ctx context.Context, action timer.Action) error {
	if err := action.Validate(); err != nil {
		return err
	}
	if !s.enabled {
		return ErrDisabled
	}
	if s.runner == nil {
		return errors.New("power command runner is not configured")
	}

	command, err := commandFor(action, s.forceClose.Load())
	if err != nil {
		return err
	}
	if err := s.runner.Run(ctx, command.name, command.args...); err != nil {
		return fmt.Errorf("The system could not start the %s (%w). Check that your account is allowed to do this.", action, err)
	}
	return nil
}

type nativeCommand struct {
	name string
	args []string
}
