package autostart

import "testing"

func TestSetTurnsTheEntryOnAndOff(t *testing.T) {
	isolate(t)
	if Enabled() {
		t.Fatal("on before it was set")
	}
	if err := Refresh(); err != nil || Enabled() {
		t.Fatalf("Refresh created an entry (%v)", err)
	}
	if err := Set(true); err != nil || !Enabled() {
		t.Fatalf("turning on: %v", err)
	}
	if err := Refresh(); err != nil || !Enabled() {
		t.Fatalf("Refresh lost the entry (%v)", err)
	}
	if err := Set(false); err != nil || Enabled() {
		t.Fatalf("turning off: %v", err)
	}
	if err := Set(false); err != nil {
		t.Fatalf("turning off twice: %v", err)
	}
}
