package izlisa

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

/*
writeWhole replaces a file so that it is there as it was or as it is to be, and
never cut short, whatever stops the host meanwhile: what is new goes to another
file, which takes the name of the first once it is safe on the disk. The disks
of the Lisa are all in one file each, and one emptied to be written again and
then left there would be all of them lost.
*/
func writeWhole(filename string, write func(w io.Writer) error) error {
	// A link goes on being one, and leads to the new file
	if target, err := filepath.EvalSymlinks(filename); err == nil {
		filename = target
	}
	mode := os.FileMode(0644)
	if info, err := os.Stat(filename); err == nil {
		mode = info.Mode().Perm()
	}
	part := filename + partExtension
	f, err := os.OpenFile(part, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	err = write(f)
	if err == nil {
		err = f.Sync()
	}
	err = errors.Join(err, f.Close())
	if err == nil {
		err = os.Rename(part, filename)
	}
	if err != nil {
		os.Remove(part)
	}
	return err
}

// partExtension is added to the name of a file while it is written
const partExtension = ".part"

// writeWholeData is writeWhole for what is in memory. Where no other file can
// be made, as in a folder that can not be written, it writes over the one there.
func writeWholeData(filename string, data []uint8) error {
	err := writeWhole(filename, func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	})
	if errors.Is(err, os.ErrPermission) {
		return os.WriteFile(filename, data, 0644)
	}
	return err
}
