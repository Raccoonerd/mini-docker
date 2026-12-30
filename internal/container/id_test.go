package container

import "testing"

func TestNewIDLength(t *testing.T) {
	id := newID()
	want := 12

	if len(id) != want {
		t.Errorf("len(newID()) = %d, want %d", len(id), want)
	}
}

func TestNewIDUnique(t *testing.T) {
	a := newID()
	b := newID()

	if a == b {
		t.Errorf("ID: %q = ID: %q", a, b)
	}
}
