package claim

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestClaims(t *testing.T) {
	locks, disks := t.TempDir(), t.TempDir()
	one, err := in(locks)
	if err != nil {
		t.Fatal(err)
	}
	other, _ := in(locks)
	a, b := filepath.Join(disks, "a"), filepath.Join(disks, "b")
	os.WriteFile(a, nil, 0o600)
	if err := errors.Join(one.Take(a), one.Take(a)); err != nil {
		t.Fatal(err)
	}
	if !other.IsTaken(a) || one.IsTaken(a) || other.IsTaken(b) {
		t.Error("it is not told who has them")
	}
	// All or none, and also by another name
	link := filepath.Join(disks, "link")
	if err := os.Symlink(a, link); err != nil {
		link = a
	}
	if err := other.Take(b, link); !errors.Is(err, ErrTaken) {
		t.Errorf("two have it: %v", err)
	}
	if one.IsTaken(b) {
		t.Error("it kept one of them")
	}
	// The file is another after it is written
	os.WriteFile(b, nil, 0o600)
	os.Rename(b, a)
	if !other.IsTaken(a) {
		t.Error("it is lost when it is written")
	}
	one.Keep()
	if err := other.Take(a); err != nil {
		t.Error(err)
	}
}
