package library

import (
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/frontend/shared/bridge"
	"github.com/ivanizag/izlisa/frontend/shared/claim"
)

// Disk is a disk image, a file of the user that the Lisas write on
type Disk struct {
	File string
	bridge.Disk
}

// knownDisk is what was read of a file, as long as it is as it was
type knownDisk struct {
	modified time.Time
	size     int64
	disk     bridge.Disk
}

// NameOf is what a disk is called, by its file
func NameOf(file string) string {
	return strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
}

// Name is what it is called
func (d Disk) Name() string { return NameOf(d.File) }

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

// Disk looks at a disk image. It can be called on any goroutine, as the ones
// below that make disks.
func (l *Library) Disk(file string) (Disk, error) {
	info, err := os.Stat(file)
	if err != nil {
		return Disk{}, err
	}
	l.knownMutex.Lock()
	defer l.knownMutex.Unlock()
	known, there := l.known[file]
	if !there || known.modified != info.ModTime() || known.size != info.Size() {
		// It goes through all of the file
		read, err := bridge.ReadDisk(file)
		if err != nil {
			return Disk{}, fmt.Errorf("%v is damaged, or is not a disk of the Lisa", filepath.Base(file))
		}
		known = knownDisk{info.ModTime(), info.Size(), *read}
		l.known[file] = known
	}
	return Disk{file, known.disk}, nil
}

// IsArchive tells the files with disks in them, which have to be taken out
func IsArchive(file string) bool {
	extension := strings.ToLower(filepath.Ext(file))
	return extension == ".zip" || extension == ".7z"
}

// Extract takes the disks out of an archive, into a folder
func (l *Library) Extract(archive string, folder string) ([]Disk, error) {
	return l.put(folder, func() (string, error) { return bridge.ImportDisks(archive, folder) })
}

// Download fetches software of the catalogue into a folder
func (l *Library) Download(name string, folder string) ([]Disk, error) {
	return l.put(folder, func() (string, error) { return bridge.DownloadSoftware(name, folder) })
}

func (l *Library) put(folder string, do func() (string, error)) ([]Disk, error) {
	names, err := do()
	var disks []Disk
	for _, name := range strings.Split(names, "\n") {
		if name == "" {
			continue
		}
		file := filepath.Join(folder, name)
		// They are as any other file of the user
		os.Chmod(file, 0o644)
		if disk, err := l.Disk(file); err == nil {
			disks = append(disks, disk)
		}
	}
	return disks, err
}

// Find are some disks by their names, if all are in a folder
func (l *Library) Find(folder string, names []string) []Disk {
	entries, _ := os.ReadDir(folder)
	var disks []Disk
	for _, name := range names {
		for _, entry := range entries {
			if NameOf(entry.Name()) != name || entry.IsDir() {
				continue
			}
			if disk, err := l.Disk(filepath.Join(folder, entry.Name())); err == nil {
				disks = append(disks, disk)
				break
			}
		}
	}
	if len(disks) < len(names) {
		return nil
	}
	return disks
}

// Create makes a blank disk, of 400K a diskette and of 5 or 10 MB a hard one, in
// place of the file there may be
func (l *Library) Create(file string, sizeKb int) (Disk, error) {
	if l.Uses(file) {
		return Disk{}, errors.New("the Lisa has that disk, and it can not be replaced")
	}
	if l.IsTaken(file) {
		return Disk{}, fmt.Errorf("%v %w", file, claim.ErrTaken)
	}
	if err := os.Remove(file); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Disk{}, err
	}
	var err error
	if sizeKb == 400 {
		err = izlisa.CreateDiskette(file)
	} else {
		err = izlisa.CreateHardDisk(file, sizeKb/1024)
	}
	if err != nil {
		return Disk{}, err
	}
	return l.Disk(file)
}

// FreeFile is a name for a file in a folder that is not there
func FreeFile(folder, name, extension string) string {
	file := filepath.Join(folder, name+extension)
	for i := 2; ; i++ {
		if _, err := os.Lstat(file); err != nil {
			return file
		}
		file = filepath.Join(folder, fmt.Sprintf("%v %v%v", name, i, extension))
	}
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
