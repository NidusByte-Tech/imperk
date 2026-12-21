package power

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/NidusByte-Tech/imperk/internal/timer"
)

type runnerCall struct {
	name string
	args []string
}

type fakeRunner struct {
	calls []runnerCall
	err   error
}

func (r *fakeRunner) Run(_ context.Context, name string, args ...string) error {
	r.calls = append(r.calls, runnerCall{name: name, args: append([]string(nil), args...)})
	return r.err
}

func TestDefaultServiceNeverRunsCommand(t *testing.T) {
	runner := &fakeRunner{}
	service := New()
	service.runner = runner

	err := service.Execute(context.Background(), timer.ActionShutdown)
	if !errors.Is(err, ErrDisabled) {
		t.Fatalf("Execute() error = %v, want ErrDisabled", err)
	}
	if len(runner.calls) != 0 {
		t.Fatalf("disabled service executed commands: %#v", runner.calls)
	}
}

func TestEnvironmentEnablesUnlessExactDryRun(t *testing.T) {
	for _, test := range []struct {
		value string
		want  bool
	}{
		{value: "", want: true},
		{value: "0", want: true},
		{value: "true", want: true},
		{value: "1", want: false},
	} {
		t.Run(test.value, func(t *testing.T) {
			t.Setenv(dryRunEnvironmentVariable, test.value)
			if got := NewFromEnvironment().enabled; got != test.want {
				t.Fatalf("enabled = %v, want %v", got, test.want)
			}
		})
	}
}

func TestEnabledServiceUsesFixedAllowlist(t *testing.T) {
	for _, action := range []timer.Action{timer.ActionShutdown, timer.ActionRestart, timer.ActionSleep} {
		t.Run(string(action), func(t *testing.T) {
			want, err := commandFor(action, false)
			if err != nil {
				t.Fatal(err)
			}
			runner := &fakeRunner{}
			service := &Service{enabled: true, runner: runner}

			if err := service.Execute(context.Background(), action); err != nil {
				t.Fatal(err)
			}
			if len(runner.calls) != 1 {
				t.Fatalf("calls = %#v, want one", runner.calls)
			}
			got := runner.calls[0]
			if got.name != want.name || !reflect.DeepEqual(got.args, want.args) {
				t.Fatalf("command = %#v, want %#v", got, want)
			}
		})
	}
}

func TestInvalidActionIsRejectedBeforeRunner(t *testing.T) {
	runner := &fakeRunner{}
	service := &Service{enabled: true, runner: runner}

	if err := service.Execute(context.Background(), timer.Action("custom")); err == nil {
		t.Fatal("Execute() accepted an unknown action")
	}
	if len(runner.calls) != 0 {
		t.Fatalf("invalid action executed commands: %#v", runner.calls)
	}
}

func TestRunnerFailureIsWrapped(t *testing.T) {
	want := errors.New("permission denied")
	service := &Service{enabled: true, runner: &fakeRunner{err: want}}

	err := service.Execute(context.Background(), timer.ActionSleep)
	if !errors.Is(err, want) {
		t.Fatalf("Execute() error = %v, want wrapped %v", err, want)
	}
}

func TestForceCloseChangesOnlyShutdownAndRestart(t *testing.T) {
	for _, action := range []timer.Action{timer.ActionShutdown, timer.ActionRestart, timer.ActionSleep} {
		t.Run(string(action), func(t *testing.T) {
			normal, err := commandFor(action, false)
			if err != nil {
				t.Fatal(err)
			}
			runner := &fakeRunner{}
			service := &Service{enabled: true, runner: runner}
			service.SetForceClose(true)
			if err := service.Execute(context.Background(), action); err != nil {
				t.Fatal(err)
			}
			got := runner.calls[0]
			changed := got.name != normal.name || !reflect.DeepEqual(got.args, normal.args)
			want := ForceCloseSupported && action != timer.ActionSleep
			if changed != want {
				t.Fatalf("force changed command = %v, want %v (%#v)", changed, want, got)
			}
		})
	}
}
