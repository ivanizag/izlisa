package izlisa

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteWhole(t *testing.T) {
	folder := t.TempDir()
	filename := filepath.Join(folder, "disk")
	expect := func(content string) {
		t.Helper()
		data, err := os.ReadFile(filename)
		if err != nil || string(data) != content {
			t.Errorf("%q, %v, and not %q", data, err, content)
		}
		if _, err := os.Stat(filename + partExtension); err == nil {
			t.Error("the other file is still there")
		}
	}
	if err := writeWholeData(filename, []uint8("one")); err != nil {
		t.Fatal(err)
	}
	expect("one")

	// What fails half way leaves it as it was
	failure := errors.New("failure")
	err := writeWhole(filename, func(w io.Writer) error {
		w.Write([]uint8("tw"))
		return failure
	})
	if !errors.Is(err, failure) {
		t.Error(err)
	}
	expect("one")

	// Through a link, which stays
	link := filepath.Join(folder, "link")
	if err := os.Symlink(filename, link); err != nil {
		t.Skip("no links here")
	}
	if err := writeWholeData(link, []uint8("three")); err != nil {
		t.Fatal(err)
	}
	expect("three")
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Error("the link is gone")
	}
}
