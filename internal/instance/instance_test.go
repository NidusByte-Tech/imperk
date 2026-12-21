package instance

import (
	"errors"
	"testing"
)

func TestOnlyOneCopyHoldsTheLock(t *testing.T) {
	dir := t.TempDir()
	first, err := Acquire(dir, "imperk")
	if err != nil {
		t.Fatal(err)
	}
	defer first.Release()
	if _, err := Acquire(dir, "imperk"); !errors.Is(err, ErrRunning) {
		t.Fatalf("a second copy got %v, want ErrRunning", err)
	}
	dryRun, err := Acquire(dir, "imperk-dry-run")
	if err != nil {
		t.Fatalf("another lock name was blocked: %v", err)
	}
	dryRun.Release()

	first.Release()
	updated, err := Acquire(dir, "imperk")
	if err != nil {
		t.Fatalf("the lock was not released: %v", err)
	}
	if err := first.Reacquire(); !errors.Is(err, ErrRunning) {
		t.Fatalf("Reacquire while held = %v", err)
	}
	updated.Release()
	if err := first.Reacquire(); err != nil {
		t.Fatal(err)
	}
}

func TestShowRequestIsSeenOnce(t *testing.T) {
	dir := t.TempDir()
	if err := RequestShow(dir, "imperk"); err != nil {
		t.Fatal(err)
	}
	lock, err := Acquire(dir, "imperk")
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Release()
	if lock.ShowRequested() {
		t.Fatal("a request from before the start was kept")
	}
	if err := RequestShow(dir, "imperk"); err != nil {
		t.Fatal(err)
	}
	if !lock.ShowRequested() || lock.ShowRequested() {
		t.Fatal("the request was not reported exactly once")
	}
}
