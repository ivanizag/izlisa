/*
Package library keeps the settings of the Lisas of the user, their parameter
memories and what they print, in a folder, and runs the one that is on. The
disks are files of the user, wherever they are. It has nothing of the windows
in it.

Several izlisas can have the same folder, each with one Lisa on: a Lisa and its
disks are only of one of them at a time.

Its methods are for the goroutine of the windows, but where it is said. What
takes long is done elsewhere with what they return.
*/
package library

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ivanizag/izlisa/frontend/shared/bridge"
	"github.com/ivanizag/izlisa/frontend/shared/claim"
)

// Library is the folder with everything
type Library struct {
	folder string
	claims *claim.Claims
	on     *Machine
	// printing is the Lisa whose pages are taken: the one that is on, or was
	// the last
	printing string

	knownMutex sync.Mutex
	known      map[string]knownDisk
}

// Machine is the Lisa that is on, or on its way
type Machine struct {
	// Setup is what it was started with
	Setup Setup
	// diskettes are the ones in it the last time it was looked at
	diskettes []string

	// Machine is nil while it is starting
	*bridge.Machine
}

// abandoned is how old what was being written has to be to know that nobody is
// at it any more
const abandoned = 24 * time.Hour

// Open opens the library in a folder, which it makes if it is not there. There
// is one for the whole program, as izlisa works in its folder.
func Open(folder string) (*Library, error) {
	folder, err := filepath.Abs(folder)
	if err != nil {
		return nil, err
	}
	l := &Library{folder: folder, known: map[string]knownDisk{}}
	for _, needed := range []string{l.setupsFolder(), l.pagesFolder()} {
		if err := os.MkdirAll(needed, 0o700); err != nil {
			return nil, err
		}
	}
	if l.claims, err = claim.New(); err != nil {
		return nil, err
	}
	// What was being written when it was cut short: the ones before are there
	for _, left := range []string{
		filepath.Join(escapeGlob(folder), "*.part"),
		filepath.Join(escapeGlob(l.setupsFolder()), "*.part"),
		filepath.Join(escapeGlob(folder), bridge.DownloadPrefix+"*"),
	} {
		parts, _ := filepath.Glob(left)
		for _, part := range parts {
			if info, err := os.Stat(part); err == nil && time.Since(info.ModTime()) > abandoned {
				os.Remove(part)
			}
		}
	}
	return l, bridge.SetUp(folder, "Local")
}

// escapeGlob has a folder found by its name, whatever it has in it
func escapeGlob(folder string) string {
	if os.PathSeparator == '\\' {
		// There is no way to do it there, nor many names that need it
		return folder
	}
	return strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `[`, `\[`).Replace(folder)
}

// Close lets go of what other izlisas may want
func (l *Library) Close() { l.claims.Keep() }

// Folder is where everything is but the disks
func (l *Library) Folder() string { return l.folder }

func (l *Library) setupsFolder() string { return filepath.Join(l.folder, "lisas") }

func (l *Library) pagesFolder() string { return filepath.Join(l.folder, "pages") }

func (l *Library) setupFile(id string) string { return filepath.Join(l.setupsFolder(), id+".json") }

// PramFile is the parameter memory of a Lisa
func (l *Library) PramFile(s Setup) string {
	return filepath.Join(l.folder, "pram_"+s.ID+".bin")
}

// The Lisa that is on

// On is the Lisa that is on or on its way, or nil
func (l *Library) On() *Machine { return l.on }

// IsOn tells if it is the one that is on here
func (l *Library) IsOn(s Setup) bool { return l.on != nil && l.on.Setup.ID == s.ID }

// IsElsewhere tells that a Lisa is on in another izlisa
func (l *Library) IsElsewhere(s Setup) bool { return l.claims.IsTaken(l.setupFile(s.ID)) }

// Missing are the disks of a Lisa that are not where they were
func (l *Library) Missing(s Setup) []string {
	var missing []string
	for _, disk := range s.disks() {
		if _, err := os.Stat(disk); err != nil && !slices.Contains(missing, disk) {
			missing = append(missing, disk)
		}
	}
	return missing
}

/*
Start has a Lisa on its way, and returns what is to be called to have it on: it
takes long, as it may download the ROM, and can be called on any goroutine.
What it returns is for Started.
*/
func (l *Library) Start(s Setup) (func() (*bridge.Machine, error), error) {
	if l.on != nil {
		return nil, fmt.Errorf("“%v” is on already", l.on.Setup.Name)
	}
	if missing := l.Missing(s); len(missing) > 0 {
		return nil, fmt.Errorf("the disk %v is missing", missing[0])
	}
	if l.IsElsewhere(s) {
		return nil, fmt.Errorf("“%v” %w", s.Name, claim.ErrTaken)
	}
	if err := l.claims.Take(l.has(s)...); err != nil {
		return nil, err
	}
	bridged := bridge.NewSetup()
	bridged.Model, bridged.RamKb = s.Model, s.RamKb
	bridged.Diskette, bridged.NextDiskette = s.Diskette, s.NextDiskette
	bridged.HardDisks = strings.Join(s.HardDisks, "\n")
	bridged.Printer, bridged.Keyboard, bridged.Serial = s.Printer, s.Keyboard, s.Serial
	bridged.PramFile = l.PramFile(s)
	// The names of the pages say whose they are
	bridged.PagePrefix = pagesOf(s.ID)

	l.on, l.printing = &Machine{Setup: s}, s.ID
	return bridged.Start, nil
}

// has are the files that are only of the izlisa with a Lisa on
func (l *Library) has(s Setup) []string {
	return append(s.disks(), l.setupFile(s.ID))
}

// Started takes notice of what came of a start: with no machine, it is off
func (l *Library) Started(m *bridge.Machine) {
	if m == nil {
		l.isOff()
		return
	}
	l.on.Machine = m
	m.SetFullSpeed(l.on.Setup.FullSpeed)
	l.LookAtDrive()
}

func (l *Library) isOff() {
	l.on = nil
	l.claims.Keep()
}

// LookAtDrive lets others have the diskettes that have come out. It is quick,
// to be called all the time.
func (l *Library) LookAtDrive() {
	if l.on == nil || l.on.Machine == nil {
		return
	}
	now := []string{l.on.Diskette(), l.on.NextDiskette()}
	if slices.Equal(now, l.on.diskettes) {
		return
	}
	l.on.diskettes = now
	keep := append([]string{l.setupFile(l.on.Setup.ID)}, l.on.Setup.HardDisks...)
	for _, diskette := range now {
		if diskette != "" {
			keep = append(keep, diskette)
		}
	}
	l.claims.Keep(keep...)
}

// Insert puts a diskette in the drive of the Lisa that is on
func (l *Library) Insert(disk Disk) error {
	if l.on == nil || l.on.Machine == nil {
		return errors.New("the Lisa is off")
	}
	err := l.claims.Take(disk.File)
	if err == nil {
		err = l.on.Insert(disk.File)
	}
	l.on.diskettes = nil
	l.LookAtDrive()
	return err
}

// IsTaken tells whether another izlisa has a file
func (l *Library) IsTaken(file string) bool { return l.claims.IsTaken(file) }

// Uses tells whether the Lisa that is on has a disk
func (l *Library) Uses(file string) bool {
	return l.on != nil && l.on.Machine != nil && l.on.Uses(file)
}

// Stop pulls the plug of the Lisa, or takes notice that it has switched off. If
// its disks can not be written it is still there, to try again or to Discard it.
func (l *Library) Stop() error {
	on := l.on
	if on == nil || on.Machine == nil {
		return nil
	}
	if err := on.Flush(); err != nil {
		return err
	}
	err := on.Stop()
	l.isOff()
	return err
}

// Discard gives up a Lisa whose disks can not be written: they are as they were
// the last time they could
func (l *Library) Discard() {
	if on := l.on; on != nil && on.Machine != nil {
		on.Discard()
		l.isOff()
	}
}

// finishTime is how long Finish waits for a Lisa that is switching off
const finishTime = 5 * time.Second

// Finish is for the end of the program, however it ends: a Lisa that is
// switching off is let do it, and the plug of any other is pulled, with its
// disks written.
func (l *Library) Finish() error {
	on := l.on
	if on == nil || on.Machine == nil {
		// It has not got anywhere yet
		return nil
	}
	if on.IsShuttingDown() {
		for until := time.Now().Add(finishTime); !on.IsOff() && time.Now().Before(until); {
			time.Sleep(20 * time.Millisecond)
		}
	}
	return l.Stop()
}

// The printed pages

func pagesOf(id string) string { return bridge.PagePrefix + "_" + id + "_" }

// settled is how old a page is to be taken for finished: it is written in one
// go when it is
const settled = time.Second

// sameJob is the most between two pages of a job when nothing else tells
const sameJob = 3 * time.Minute

// jobMark goes in the names of the pages before what tells the job
const jobMark = "_job"

/*
TakePages puts away the pages the printer of the Lisa has finished, and tells
how many there were. The names izlisa gives them start again each time: here they
are in the order they came out.
*/
func (l *Library) TakePages() (int, error) {
	if l.printing == "" {
		return 0, nil
	}
	entries, err := os.ReadDir(l.folder)
	if err != nil {
		return 0, err
	}
	taken := 0
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), pagesOf(l.printing)) {
			continue
		}
		info, err := entry.Info()
		if err != nil || time.Since(info.ModTime()) < settled {
			continue
		}
		job := ""
		if l.on != nil && l.on.Machine != nil {
			job = fmt.Sprintf("%v%v-%v", jobMark, l.on.PrintJob(), l.printing)
		}
		name := fmt.Sprintf("%d_%s%s.png", info.ModTime().UnixMilli(), strings.TrimSuffix(entry.Name(), ".png"), job)
		if err := os.Rename(filepath.Join(l.folder, entry.Name()), filepath.Join(l.pagesFolder(), name)); err != nil {
			return taken, err
		}
		taken++
	}
	return taken, nil
}

// Job is what was printed in one go
type Job struct {
	Printed time.Time
	Pages   []string
}

// Jobs is all that was printed, the last first, with the pages of each in order
func (l *Library) Jobs() []Job {
	entries, _ := os.ReadDir(l.pagesFolder())
	var jobs []Job
	var last time.Time
	marked := map[string]int{}
	lastMark := ""
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil || filepath.Ext(entry.Name()) != ".png" {
			continue
		}
		page := filepath.Join(l.pagesFolder(), entry.Name())
		_, mark, _ := strings.Cut(strings.TrimSuffix(entry.Name(), ".png"), jobMark)
		at, known := marked[mark]
		if mark == "" {
			at, known = len(jobs)-1, len(jobs) > 0 && lastMark == "" && info.ModTime().Sub(last) < sameJob
		}
		if known {
			jobs[at].Pages = append(jobs[at].Pages, page)
		} else {
			marked[mark] = len(jobs)
			jobs = append(jobs, Job{Printed: info.ModTime(), Pages: []string{page}})
		}
		last, lastMark = info.ModTime(), mark
	}
	slices.Reverse(jobs)
	return jobs
}
