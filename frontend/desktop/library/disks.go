package library

import (
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ivanizag/izlisa/frontend/shared/bridge"
)

// Disk is a disk image of the library, that the Lisas write to
type Disk struct {
	File string
	bridge.Disk
}

// knownDisk is what was read of a file, as long as it is as it was
type knownDisk struct {
	modified time.Time
	size     int64
	disk     *bridge.Disk
}

// ID is what it goes by in the setups, the name of its file
func (d Disk) ID() string { return filepath.Base(d.File) }

// Name is what it is called
func (d Disk) Name() string { return strings.TrimSuffix(d.ID(), filepath.Ext(d.File)) }

// Size is what fits in it
func (d Disk) Size() string { return SizeOf(d.SizeKb) }

// Fits tells if a Lisa takes it
func (d Disk) Fits(s Setup) bool { return s.IsMac() || !d.IsMac }

// SizeOf says a size. The hard disks have a little less than 5 and 10 MB, and
// go by those.
func SizeOf(kb int) string {
	if kb < 1024 {
		return fmt.Sprintf("%vK", kb)
	}
	return fmt.Sprintf("%v MB", (kb+512)/1024)
}

// Disks are all the disks, by their names. It can be called on any goroutine.
func (l *Library) Disks() []Disk {
	entries, _ := os.ReadDir(l.DisksFolder())
	var disks []Disk
	for _, entry := range entries {
		if disk, ok := l.Disk(entry.Name()); ok {
			disks = append(disks, disk)
		}
	}
	slices.SortStableFunc(disks, func(a, b Disk) int { return naturalOrder(a.Name(), b.Name()) })
	return disks
}

// Damaged are the files among the disks that can not be read as one
func (l *Library) Damaged() []string {
	entries, _ := os.ReadDir(l.DisksFolder())
	var names []string
	for _, entry := range entries {
		if _, ok := l.Disk(entry.Name()); !ok && !entry.IsDir() && !strings.HasSuffix(entry.Name(), ".part") {
			names = append(names, entry.Name())
		}
	}
	return names
}

// Disk is one of the disks, by its ID, if it is there
func (l *Library) Disk(id string) (Disk, bool) {
	if id == "" {
		return Disk{}, false
	}
	file := filepath.Join(l.DisksFolder(), id)
	info, err := os.Stat(file)
	if err != nil || info.IsDir() {
		return Disk{}, false
	}
	l.knownMutex.Lock()
	defer l.knownMutex.Unlock()
	known, there := l.known[file]
	if !there || known.modified != info.ModTime() || known.size != info.Size() {
		// It goes through all of the file
		read, err := bridge.ReadDisk(file)
		if err != nil {
			read = nil
		}
		known = knownDisk{info.ModTime(), info.Size(), read}
		l.known[file] = known
	}
	if known.disk == nil {
		return Disk{}, false
	}
	return Disk{file, *known.disk}, true
}

func (l *Library) named(names string, err error) ([]Disk, error) {
	var disks []Disk
	for _, name := range strings.Split(names, "\n") {
		if disk, ok := l.Disk(name); ok {
			disks = append(disks, disk)
		}
	}
	return disks, err
}

// Import copies images in, unpacking the archives, and returns the ones added,
// also when some fail. It can be called on any goroutine, as the ones below that
// add disks.
func (l *Library) Import(files []string) ([]Disk, error) {
	var all []Disk
	var errs []error
	for _, file := range files {
		disks, err := l.named(bridge.ImportDisks(file, l.DisksFolder()))
		all = append(all, disks...)
		if err != nil {
			// Some say already which one it is
			if name := filepath.Base(file); !strings.Contains(err.Error(), name) {
				err = fmt.Errorf("%v: %w", name, err)
			}
			errs = append(errs, err)
		}
	}
	return all, errors.Join(errs...)
}

// Create makes a blank disk, of 400K a diskette and of 5 or 10 MB a hard one
func (l *Library) Create(name string, sizeKb int) (Disk, error) {
	disks, err := l.named(bridge.CreateDisk(l.DisksFolder(), name, sizeKb))
	if err != nil {
		return Disk{}, err
	}
	return disks[0], nil
}

// Download fetches software of the catalogue, on disks of the library
func (l *Library) Download(name string) ([]Disk, error) {
	return l.named(bridge.DownloadSoftware(name, l.DisksFolder()))
}

// Rename gives another name to a disk that is in no Lisa that is on, and tells
// the ID it has then
func (l *Library) Rename(disk Disk, name string) (string, error) {
	if s, held := l.Holder(disk); held {
		return disk.ID(), fmt.Errorf("%v is in %v", disk.Name(), s.Name)
	}
	renamed, err := bridge.RenameDisk(disk.File, name)
	if err != nil {
		return disk.ID(), err
	}
	return renamed, l.diskRenamed(disk.ID(), renamed)
}

// Delete deletes a disk that is in no Lisa that is on
func (l *Library) Delete(disk Disk) error {
	if s, held := l.Holder(disk); held {
		return fmt.Errorf("%v is in %v", disk.Name(), s.Name)
	}
	if err := os.Remove(disk.File); err != nil {
		return err
	}
	return l.diskRenamed(disk.ID(), "")
}

/*
Copy copies a disk to a file. If a Lisa has it, it is stopped meanwhile with
everything written back, so that the copy is all of a piece.
*/
func (l *Library) Copy(disk Disk, to string) error {
	for _, on := range l.on {
		if on.Machine != nil && on.Uses(disk.File) {
			was := on.IsSuspended()
			err := on.Suspend()
			if !was {
				defer on.Resume()
			}
			if err != nil {
				return err
			}
		}
	}
	return copyFile(disk.File, to)
}

// CopyName is a file for a copy of a disk in the library
func (l *Library) CopyName(disk Disk) string {
	for i := 2; ; i++ {
		file := filepath.Join(l.DisksFolder(), fmt.Sprintf("%v %v%v", disk.Name(), i, filepath.Ext(disk.File)))
		if _, err := os.Stat(file); err != nil {
			return file
		}
	}
}

func copyFile(from string, to string) error {
	if a, err := os.Stat(from); err == nil {
		if b, err := os.Stat(to); err == nil && os.SameFile(a, b) {
			return fmt.Errorf("%v is the disk itself", to)
		}
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	data, err := io.ReadAll(in)
	if err != nil {
		return err
	}
	return writeWhole(to, data)
}

var digitsOrNot = regexp.MustCompile(`\d+|\D+`)

// naturalOrder is how people order names: the 10 goes after the 9
func naturalOrder(a, b string) int {
	left := digitsOrNot.FindAllString(strings.ToLower(a), -1)
	right := digitsOrNot.FindAllString(strings.ToLower(b), -1)
	for i := range min(len(left), len(right)) {
		m, isM := new(big.Int).SetString(left[i], 10)
		n, isN := new(big.Int).SetString(right[i], 10)
		order := strings.Compare(left[i], right[i])
		if isM && isN {
			order = m.Cmp(n)
		}
		if order != 0 {
			return order
		}
	}
	return len(left) - len(right)
}
