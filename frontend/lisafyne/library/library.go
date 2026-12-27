/*
Package library keeps the Lisas of the user, their disks and what they print,
in a folder, and knows which are on. It has nothing of the windows in it.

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

	"github.com/gofrs/flock"

	"github.com/ivanizag/izlisa/frontend/shared/bridge"
)

// Library is the folder with everything
type Library struct {
	folder string
	lock   *flock.Flock
	setups []Setup
	on     map[string]*Machine

	knownMutex sync.Mutex
	known      map[string]knownDisk
}

// Machine is a Lisa that is on, or on its way
type Machine struct {
	// Setup is what it was started with, and starting the disks it has until
	// it is on
	Setup    Setup
	starting []string

	// Machine is nil while it is starting
	*bridge.Machine
}

// ErrInUse is that there is another izlisa with the library
var ErrInUse = errors.New("izlisa is open already")

// Open opens the library in a folder, which it makes if it is not there. There
// is one for the whole program, as izlisa works in its folder.
func Open(folder string) (*Library, error) {
	folder, err := filepath.Abs(folder)
	if err != nil {
		return nil, err
	}
	l := &Library{folder: folder, on: map[string]*Machine{}, known: map[string]knownDisk{}}
	for _, needed := range []string{l.DisksFolder(), l.pagesFolder()} {
		if err := os.MkdirAll(needed, 0o700); err != nil {
			return nil, err
		}
	}
	// Two of them would write on the same disks
	l.lock = flock.New(filepath.Join(folder, "lock"))
	if locked, err := l.lock.TryLock(); err != nil {
		return nil, err
	} else if !locked {
		return nil, ErrInUse
	}
	// What was being written when it was cut short: the ones before are there
	for _, left := range []string{
		filepath.Join(escapeGlob(folder), "*.part"),
		filepath.Join(escapeGlob(l.DisksFolder()), "*.part"),
		filepath.Join(escapeGlob(folder), bridge.DownloadPrefix+"*"),
	} {
		parts, _ := filepath.Glob(left)
		for _, part := range parts {
			os.Remove(part)
		}
	}
	if err := l.loadSetups(); err != nil {
		l.lock.Unlock()
		return nil, err
	}
	if err := bridge.SetUp(folder, "Local"); err != nil {
		l.lock.Unlock()
		return nil, err
	}
	return l, nil
}

// escapeGlob has a folder found by its name, whatever it has in it
func escapeGlob(folder string) string {
	if os.PathSeparator == '\\' {
		// There is no way to do it there, nor many names that need it
		return folder
	}
	return strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `[`, `\[`).Replace(folder)
}

// Close lets another izlisa open the library
func (l *Library) Close() error {
	return l.lock.Unlock()
}

// Folder is where everything is
func (l *Library) Folder() string { return l.folder }

// DisksFolder is where the images of the disks are
func (l *Library) DisksFolder() string { return filepath.Join(l.folder, "disks") }

func (l *Library) pagesFolder() string { return filepath.Join(l.folder, "pages") }

// PramFile is the parameter memory of a Lisa. That of one that is on is in it,
// and the file is as it was before.
func (l *Library) PramFile(s Setup) string {
	return filepath.Join(l.folder, "pram_"+s.ID+".bin")
}

func (l *Library) stateFile(s Setup) string {
	return filepath.Join(l.folder, "state_"+s.ID+".bin")
}

// The Lisas that are on

// On is a Lisa if it is on or on its way, and nil if not
func (l *Library) On(id string) *Machine {
	return l.on[id]
}

// AllOn are all the ones that are on or on their way
func (l *Library) AllOn() []*Machine {
	var all []*Machine
	for _, s := range l.setups {
		if on := l.on[s.ID]; on != nil {
			all = append(all, on)
		}
	}
	return all
}

// IsAsleep tells that a Lisa was left where it was, and goes on from there
func (l *Library) IsAsleep(s Setup) bool {
	_, err := os.Stat(l.stateFile(s))
	return err == nil && l.on[s.ID] == nil
}

// StartsAfresh tells that a Lisa was left where it was, but can not go on, as
// its settings are others by now
func (l *Library) StartsAfresh(s Setup) bool {
	return l.IsAsleep(s) && s.Left != nil && !s.SameMachine(*s.Left)
}

// disksOf are the disks a Lisa has: the ones in it if it is on, or the ones it
// was left with, that nobody else can have meanwhile
func (l *Library) disksOf(s Setup) []string {
	if on := l.on[s.ID]; on != nil {
		if on.Machine == nil {
			return on.starting
		}
		disks := slices.Clone(on.Setup.HardDisks)
		for _, diskette := range []string{on.Diskette(), on.NextDiskette()} {
			if diskette != "" {
				disks = append(disks, filepath.Base(diskette))
			}
		}
		return disks
	}
	if l.IsAsleep(s) && s.Held != nil {
		return s.Held
	}
	return s.disks()
}

// startsWith are the disks a Lisa will have when it is turned on
func (l *Library) startsWith(s Setup) []string {
	if l.on[s.ID] == nil && l.StartsAfresh(s) {
		return s.disks()
	}
	return l.disksOf(s)
}

/*
SharesDisk is another Lisa, on or left where it was, that has a disk of this
one, if there is one. Only one can have it: two would ruin it, and the one left
where it was could not go on, as it is not the disk it knows any more.
*/
func (l *Library) SharesDisk(s Setup) (Setup, bool) {
	disks := l.startsWith(s)
	for _, other := range l.setups {
		if other.ID == s.ID || l.on[other.ID] == nil && !l.IsAsleep(other) {
			continue
		}
		for _, disk := range l.disksOf(other) {
			if slices.Contains(disks, disk) {
				return other, true
			}
		}
	}
	return Setup{}, false
}

// Holder is the Lisa that is on, or was left where it was, with a disk in it
func (l *Library) Holder(disk Disk) (Setup, bool) {
	for _, s := range l.setups {
		if (l.on[s.ID] != nil || l.IsAsleep(s)) && slices.Contains(l.disksOf(s), disk.ID()) {
			return s, true
		}
	}
	return Setup{}, false
}

/*
Start has a Lisa on its way, and returns what is to be called to have it on: it
takes long, as it may download the ROM, and can be called on any goroutine.
What it returns is for Started.
*/
func (l *Library) Start(s Setup) (func() (*bridge.Machine, error), error) {
	if on := l.on[s.ID]; on != nil && on.Machine == nil {
		return nil, fmt.Errorf("%v is still on its way from before. Try again in a moment", s.Name)
	} else if on != nil {
		return nil, fmt.Errorf("%v is on already", s.Name)
	}
	if other, shares := l.SharesDisk(s); shares {
		return nil, fmt.Errorf("%v shares a disk with %v", s.Name, other.Name)
	}
	path := func(disk string) string {
		if disk == "" {
			return ""
		}
		return filepath.Join(l.DisksFolder(), disk)
	}
	// Without one of them it would start as another machine, and forget where it
	// was left
	starting := l.startsWith(s)
	for _, disk := range append(slices.Clone(starting), s.disks()...) {
		if _, err := os.Stat(path(disk)); err != nil {
			return nil, fmt.Errorf("the disk %v is missing from %v. Put it back there, or take it out of the Lisa in its settings",
				disk, l.DisksFolder())
		}
	}
	var hardDisks []string
	for _, disk := range s.HardDisks {
		hardDisks = append(hardDisks, path(disk))
	}
	bridged := bridge.NewSetup()
	bridged.Model, bridged.RamKb = s.Model, s.RamKb
	bridged.Diskette, bridged.NextDiskette = path(s.Diskette), path(s.NextDiskette)
	bridged.HardDisks = strings.Join(hardDisks, "\n")
	bridged.Printer, bridged.Keyboard, bridged.Serial = s.Printer, s.Keyboard, s.Serial
	bridged.PramFile, bridged.StateFile = l.PramFile(s), l.stateFile(s)
	bridged.StartAfresh = l.StartsAfresh(s)
	// The names of the pages say whose they are
	bridged.PagePrefix = bridge.PagePrefix + "_" + s.ID + "_"

	s.Left, s.Held = nil, nil
	l.on[s.ID] = &Machine{Setup: s, starting: starting}
	return func() (*bridge.Machine, error) {
		m, err := bridged.Start()
		if err != nil {
			// The disks are known by their names, not by where they are
			text := strings.ReplaceAll(err.Error(), l.DisksFolder()+string(filepath.Separator), "")
			return nil, errors.New(text)
		}
		return m, nil
	}, nil
}

// Started takes notice of what came of a start: with no machine, it is off
func (l *Library) Started(s Setup, m *bridge.Machine) {
	if m == nil {
		delete(l.on, s.ID)
		return
	}
	l.on[s.ID].Machine = m
	m.SetFullSpeed(s.FullSpeed)
}

// PutAside leaves a Lisa where it is, to go on from there the next time. If it
// can not be, it is still on.
func (l *Library) PutAside(id string) error {
	on := l.on[id]
	if on == nil {
		return nil
	}
	if on.Machine == nil {
		return fmt.Errorf("%v is still starting", on.Setup.Name)
	}
	if on.IsShuttingDown() {
		return fmt.Errorf("%v is switching off", on.Setup.Name)
	}
	if err := l.noteHeld(id); err != nil {
		return err
	}
	if err := on.PutAside(); err != nil {
		return err
	}
	delete(l.on, id)
	return nil
}

// noteHeld keeps in the settings what a Lisa that is on has now: it is what
// nobody else can have once it is left where it is
func (l *Library) noteHeld(id string) error {
	s, there := l.Setup(id)
	if !there {
		return nil
	}
	held, left := l.disksOf(s), l.on[id].Setup
	if slices.Equal(s.Held, held) && s.Left != nil && s.Left.SameMachine(left) {
		return nil
	}
	s.Held, s.Left = held, &left
	return l.Put(s)
}

/*
Checkpoint saves a Lisa that is on, without stopping it, for it to go on from
there if the application or the computer do not end as they should. What it
returns does it, takes a moment, and can be called on any goroutine: it tells
whether it was done, or has to be tried again as it was busy.
*/
func (l *Library) Checkpoint(id string) (func() (bool, error), error) {
	on := l.on[id]
	if on == nil || on.Machine == nil {
		return nil, errors.New("the Lisa is not on")
	}
	return on.Checkpoint, l.noteHeld(id)
}

// Stop pulls the plug of a Lisa, or takes notice that it has switched off. If
// its disks can not be written it is still there, to try again or to Discard it.
func (l *Library) Stop(id string) error {
	on := l.on[id]
	if on == nil || on.Machine == nil {
		return nil
	}
	if err := on.Flush(); err != nil {
		return err
	}
	delete(l.on, id)
	return on.Stop()
}

// Discard gives up a Lisa whose disks can not be written: they are as they were
// the last time they could, and it goes on from there if it was saved then
func (l *Library) Discard(id string) {
	if on := l.on[id]; on != nil && on.Machine != nil {
		delete(l.on, id)
		on.Discard()
	}
}

// finishTime is how long Finish waits for a Lisa that is switching off
const finishTime = 5 * time.Second

/*
Finish leaves all the Lisas as they should be when the program ends, however it
ends: one that is switching off is let do it, and the others are left where they
are. What can not be saved is in the error.
*/
func (l *Library) Finish() error {
	var errs []error
	for _, on := range l.AllOn() {
		if on.Machine == nil {
			// It has not got anywhere yet
			continue
		}
		var err error
		if on.IsShuttingDown() {
			for until := time.Now().Add(finishTime); !on.IsOff() && time.Now().Before(until); {
				time.Sleep(20 * time.Millisecond)
			}
		}
		if on.IsOff() {
			err = l.Stop(on.Setup.ID)
		} else if err = l.noteHeld(on.Setup.ID); err == nil {
			if err = on.PutAside(); err == nil {
				delete(l.on, on.Setup.ID)
			}
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%v: %w", on.Setup.Name, err))
		}
	}
	return errors.Join(errs...)
}

// ForgetState pulls the plug of a Lisa that was left where it was
func (l *Library) ForgetState(s Setup) error {
	if l.on[s.ID] != nil {
		return errors.New("the Lisa is on")
	}
	return os.Remove(l.stateFile(s))
}

// The printed pages

// settled is how old a page is to be taken for finished: it is written in one
// go when it is
const settled = time.Second

// sameJob is the most between two pages of a job when nothing else tells
const sameJob = 3 * time.Minute

// jobMark goes in the names of the pages before what tells the job
const jobMark = "_job"

/*
TakePages puts away the pages the printers have finished, and tells how many
there were. The names izlisa gives them start again each time: here they are in
the order they came out.
*/
func (l *Library) TakePages() (int, error) {
	entries, err := os.ReadDir(l.folder)
	if err != nil {
		return 0, err
	}
	taken := 0
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), bridge.PagePrefix) {
			continue
		}
		info, err := entry.Info()
		if err != nil || time.Since(info.ModTime()) < settled {
			continue
		}
		// It is of the job of its Lisa, if it is still on
		job := ""
		for _, on := range l.on {
			if on.Machine != nil && strings.HasPrefix(entry.Name(), bridge.PagePrefix+"_"+on.Setup.ID+"_") {
				job = fmt.Sprintf("%v%v-%v", jobMark, on.PrintJob(), on.Setup.ID)
			}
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
