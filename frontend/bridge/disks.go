package bridge

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/bodgit/sevenzip"

	"github.com/ivanizag/izlisa"
)

// Disk is what there is to say of a disk image
type Disk struct {
	// IsDiskette tells the ones for the drive from the hard disks
	IsDiskette bool

	// IsMac tells the ones for the Macintosh XL
	IsMac bool

	// SizeKb is what fits in it, 400 or 800 for a diskette
	SizeKb int
}

// ReadDisk looks at a disk image, and fails with what is none
func ReadDisk(filename string) (*Disk, error) {
	info, err := izlisa.ExamineDisk(filename)
	if err != nil {
		return nil, err
	}
	return &Disk{IsDiskette: info.Diskette, IsMac: info.Mac, SizeKb: info.Blocks / 2}, nil
}

/*
DiskContents is what lisainfo lists of a disk, as JSON: its name on the
Desktop, the icons, each followed by the ones in it, the files and the blocks.
It fails with a disk of another system.
*/
func DiskContents(filename string) (string, error) {
	info, err := izlisa.ReadPramInfo(filename)
	if err != nil || !info.IsDisk() {
		return "", errors.New("it has no files of the Lisa: it is blank, or of another system")
	}
	icons, files, free, blocks := info.Contents()
	data, err := json.Marshal(map[string]any{
		"name":  info.DesktopName,
		"icons": append([]izlisa.DiskIcon{}, icons...),
		"files": append([]izlisa.DiskFile{}, files...),
		"free":  free, "blocks": blocks,
	})
	return string(data), err
}

// extensions are those of the disk images. The one of .image matters, as it
// says how the blocks are kept.
var extensions = map[string]bool{
	".dc42": true, ".image": true, ".dsk": true, ".img": true, ".bin": true, ".raw": true,
}

// imageLimit is well over the biggest disk
const imageLimit = 64 * 1024 * 1024

/*
ImportDisks puts the disk images a file holds in a folder, and returns their
names there, one to a line. The file is a disk image, or a zip or a 7z archive
with some in it: what else there is in an archive is left.
*/
func ImportDisks(filename string, folder string) (string, error) {
	var added []string
	take := func(name string, content io.Reader) error {
		image, err := addImage(folder, name, content)
		if err == nil {
			added = append(added, image)
		}
		return err
	}

	isArchive, err := eachFile(filename, func(name string, open func() (io.ReadCloser, error)) error {
		if !isImageName(name) {
			return nil
		}
		content, err := open()
		if err != nil {
			return err
		}
		defer content.Close()
		if err := take(name, content); err != nil && !errors.Is(err, errNoDisk) {
			return err
		}
		return nil
	})
	if isArchive {
		if err == nil && len(added) == 0 {
			err = fmt.Errorf("there are no disks of the Lisa in %v", filepath.Base(filename))
		}
		return strings.Join(added, "\n"), err
	}

	content, err := os.Open(filename)
	if err != nil {
		return "", err
	}
	defer content.Close()
	err = take(filepath.Base(filename), content)
	return strings.Join(added, "\n"), err
}

func isImageName(name string) bool {
	return extensions[strings.ToLower(path.Ext(name))] && !strings.HasPrefix(path.Base(name), ".") &&
		!strings.Contains(name, "__MACOSX/")
}

// eachFile goes through the files of an archive, zip or 7z, or tells that a
// file is no archive
func eachFile(filename string, do func(name string, open func() (io.ReadCloser, error)) error) (bool, error) {
	if archive, err := zip.OpenReader(filename); err == nil {
		defer archive.Close()
		for _, file := range archive.File {
			if err := do(file.Name, file.Open); err != nil {
				return true, err
			}
		}
		return true, nil
	}
	if archive, err := sevenzip.OpenReader(filename); err == nil {
		defer archive.Close()
		for _, file := range archive.File {
			if err := do(file.Name, file.Open); err != nil {
				return true, err
			}
		}
		return true, nil
	}
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".zip", ".7z":
		return true, fmt.Errorf("the archive “%v” is damaged, or is not one", filepath.Base(filename))
	}
	return false, nil
}

var errNoDisk = errors.New("it is not a disk of the Lisa")

// addImage puts a disk image in a folder, by the name of its file, and
// returns the one it got
func addImage(folder string, name string, content io.Reader) (string, error) {
	name = path.Base(filepath.ToSlash(name))
	extension := strings.ToLower(path.Ext(name))
	if !extensions[extension] {
		extension = ".img"
	} else {
		name = name[:len(name)-len(extension)]
	}
	file, err := createNew(folder, name, extension)
	if err != nil {
		return "", err
	}
	n, err := io.Copy(file, io.LimitReader(content, imageLimit+1))
	if closed := file.Close(); err == nil {
		err = closed
	}
	if err == nil && n > imageLimit {
		err = fmt.Errorf("“%v”: %w, it is too big", name, errNoDisk)
	}
	if err == nil {
		if _, bad := izlisa.ExamineDisk(file.Name()); bad != nil {
			err = fmt.Errorf("“%v”: %w", name, errNoDisk)
		}
	}
	if err != nil {
		os.Remove(file.Name())
		return "", err
	}
	return filepath.Base(file.Name()), nil
}

// CreateDisk makes a blank disk with a name, for the Lisa to initialize, and
// returns the name of its file. A size of 400 is a diskette, and the hard
// disks are of 5 or 10 MB.
func CreateDisk(folder string, name string, sizeKb int) (string, error) {
	file, err := createNew(folder, name, ".dc42")
	if err != nil {
		return "", err
	}
	// The name is free, which is what the file was for
	file.Close()
	os.Remove(file.Name())
	if sizeKb == 400 {
		err = izlisa.CreateDiskette(file.Name())
	} else {
		err = izlisa.CreateHardDisk(file.Name(), sizeKb/1024)
	}
	if err != nil {
		return "", err
	}
	return filepath.Base(file.Name()), nil
}

// RenameDisk gives a disk image another name, with the extension it had, and
// returns the one it got: a number is added if there is one like it
func RenameDisk(filename string, name string) (string, error) {
	extension := filepath.Ext(filename)
	if fileNameFor(name)+extension == filepath.Base(filename) {
		return filepath.Base(filename), nil
	}
	renamed := filepath.Join(filepath.Dir(filename), fileNameFor(name)+extension)
	if there, err := os.Stat(renamed); err == nil {
		// Where the case of the letters does not count, it can be the same file
		if itself, err := os.Stat(filename); err == nil && os.SameFile(there, itself) {
			return filepath.Base(renamed), os.Rename(filename, renamed)
		}
	}
	file, err := createNew(filepath.Dir(filename), name, extension)
	if err != nil {
		return "", err
	}
	file.Close()
	if err := os.Rename(filename, file.Name()); err != nil {
		os.Remove(file.Name())
		return "", err
	}
	return filepath.Base(file.Name()), nil
}

// fileNameFor is a name for a file out of what somebody has typed
func fileNameFor(name string) string {
	const longest = 80
	clean := strings.Map(func(r rune) rune {
		if r < ' ' || strings.ContainsRune(`/\:*?"<>|`, r) {
			return '-'
		}
		return r
	}, strings.TrimSpace(name))
	if runes := []rune(clean); len(runes) > longest {
		clean = string(runes[:longest])
	}
	if clean = strings.TrimLeft(clean, "."); clean == "" {
		return "Untitled"
	}
	// Windows has devices with these names, with any extension
	if device, _, _ := strings.Cut(clean, "."); devices.MatchString(strings.TrimSpace(device)) {
		return "_" + clean
	}
	return clean
}

var devices = regexp.MustCompile(`(?i)^(con|prn|aux|nul|(com|lpt)[1-9])$`)

// createNew creates a file that was not there
func createNew(folder string, name string, extension string) (*os.File, error) {
	name = fileNameFor(name)
	for i := 1; i < 1000; i++ {
		numbered := name
		if i > 1 {
			numbered = fmt.Sprintf("%v %v", name, i)
		}
		file, err := os.OpenFile(filepath.Join(folder, numbered+extension),
			os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if !errors.Is(err, fs.ErrExist) {
			return file, err
		}
	}
	return nil, fmt.Errorf("there are too many disks named %v", name)
}
