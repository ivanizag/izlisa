package library

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/frontend/shared/bridge"
)

// MaxHardDisks is the one on its own port, and two on each of two cards. There
// is a third slot, where the card fails the test of the boot ROM.
const MaxHardDisks = 5

// Memories is what fits in any of the models, in K
var Memories = []int{512, 1024, 1536, 2048}

/*
Setup is a Lisa of the user's: what the simple frontend is told with options on
the command line, with a name. The disks are the paths of their files.
*/
type Setup struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Model string `json:"model"`
	RamKb int    `json:"ram"`

	Diskette string `json:"diskette"`
	// NextDiskette goes in when Diskette is ejected
	NextDiskette string   `json:"nextDiskette"`
	HardDisks    []string `json:"hardDisks"`

	Printer  bool   `json:"printer"`
	Keyboard string `json:"keyboard"`
	// Serial is empty for the one of izlisa
	Serial    string `json:"serial"`
	FullSpeed bool   `json:"fullSpeed"`
}

// NewSetup is a Lisa as it comes. It is not in the library until Put.
func (l *Library) NewSetup(model string) Setup {
	is := bridge.NewSetup()
	return Setup{
		ID: rand.Text(), Name: l.FreeName(ModelName(model)), Model: model,
		RamKb: is.RamKb, Printer: is.Printer, Keyboard: is.Keyboard,
	}
}

// ModelName is what a model is called
func ModelName(model string) string {
	switch model {
	case izlisa.ModelXL:
		return "Macintosh XL"
	default:
		return "Lisa " + model
	}
}

// IsMac tells the model that runs the software of the Macintosh, and nothing
// of the Lisa
func (s Setup) IsMac() bool {
	return s.Model == izlisa.ModelXL
}

func (s Setup) disks() []string {
	var all []string
	for _, disk := range append([]string{s.Diskette, s.NextDiskette}, s.HardDisks...) {
		if disk != "" {
			all = append(all, disk)
		}
	}
	return all
}

// Has tells whether a disk is in it
func (s Setup) Has(file string) bool {
	info, err := os.Stat(file)
	return slices.ContainsFunc(s.disks(), func(disk string) bool {
		if disk == file {
			return true
		}
		// It can be named in other ways
		other, failed := os.Stat(disk)
		return err == nil && failed == nil && os.SameFile(info, other)
	})
}

// Replaced has a disk in place of another, wherever it is
func (s Setup) Replaced(from, to string) Setup {
	if s.Diskette == from {
		s.Diskette = to
	}
	if s.NextDiskette == from {
		s.NextDiskette = to
	}
	s.HardDisks = slices.Clone(s.HardDisks)
	for i, disk := range s.HardDisks {
		if disk == from {
			s.HardDisks[i] = to
		}
	}
	return s
}

// SameMachine tells if two are the same but for what does not need a restart
func (s Setup) SameMachine(as Setup) bool {
	return s.Model == as.Model && s.RamKb == as.RamKb && s.Diskette == as.Diskette &&
		s.NextDiskette == as.NextDiskette && slices.Equal(s.HardDisks, as.HardDisks) &&
		s.Printer == as.Printer && s.Keyboard == as.Keyboard && s.Serial == as.Serial
}

// writeWhole replaces a file once all of the new one is on the disk
func writeWhole(filename string, data []byte) error {
	part, err := os.CreateTemp(filepath.Dir(filename), "*.part")
	if err != nil {
		return err
	}
	_, err = part.Write(data)
	if err == nil {
		err = part.Sync()
	}
	if closed := part.Close(); err == nil {
		err = closed
	}
	if err == nil {
		err = os.Rename(part.Name(), filename)
	}
	if err != nil {
		os.Remove(part.Name())
	}
	return err
}

// Setups are all the Lisas, by their names, also the ones that another izlisa
// has just made. Each is in a file, for two of them not to undo each other.
func (l *Library) Setups() []Setup {
	files, _ := os.ReadDir(l.setupsFolder())
	var setups []Setup
	for _, file := range files {
		if id, is := strings.CutSuffix(file.Name(), ".json"); is {
			if s, there := l.Setup(id); there {
				setups = append(setups, s)
			}
		}
	}
	slices.SortStableFunc(setups, func(a, b Setup) int { return naturalOrder(a.Name, b.Name) })
	return setups
}

// Setup is the one with an ID, if it is there
func (l *Library) Setup(id string) (Setup, bool) {
	data, err := os.ReadFile(l.setupFile(id))
	if err != nil {
		return Setup{}, false
	}
	var s Setup
	if err := json.Unmarshal(data, &s); err != nil {
		fmt.Fprintf(os.Stderr, "%v can not be read: %v\n", l.setupFile(id), err)
		return Setup{}, false
	}
	s.ID = id
	return s, true
}

// Put adds a Lisa, or changes the one with its ID
func (l *Library) Put(s Setup) error {
	data, err := json.MarshalIndent(s, "", "\t")
	if err != nil {
		return err
	}
	if err := writeWhole(l.setupFile(s.ID), data); err != nil {
		return err
	}
	if l.IsOn(s) {
		// These do not wait for it to restart
		l.on.Setup.Name, l.on.Setup.FullSpeed = s.Name, s.FullSpeed
	}
	return nil
}

// Duplicate is another Lisa with the settings of one, and the same disks
func (l *Library) Duplicate(s Setup) (Setup, error) {
	s.ID, s.Name = rand.Text(), l.FreeName(s.Name)
	return s, l.Put(s)
}

// Remove forgets a Lisa that is not on, with its parameter memory. Its disks
// stay.
func (l *Library) Remove(s Setup) error {
	if l.IsOn(s) || l.IsElsewhere(s) {
		return errors.New("the Lisa is on")
	}
	os.Remove(l.PramFile(s))
	return os.Remove(l.setupFile(s.ID))
}

// FreeName is a name no other Lisa has, by adding a number to it
func (l *Library) FreeName(name string) string {
	setups := l.Setups()
	free := name
	for i := 2; slices.ContainsFunc(setups, func(s Setup) bool { return s.Name == free }); i++ {
		free = fmt.Sprintf("%v %v", name, i)
	}
	return free
}
