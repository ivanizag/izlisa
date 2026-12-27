package library

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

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
the command line, with a name. The disks are the names of their files.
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

	// Held are the disks it had when it was left where it was: the diskette
	// in the drive may be another by then
	Held []string `json:"held,omitempty"`
	// Left are the settings it had then. It goes on only with the same ones.
	Left *Setup `json:"left,omitempty"`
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

// SameMachine tells if two are the same but for what does not need a restart
func (s Setup) SameMachine(as Setup) bool {
	return s.Model == as.Model && s.RamKb == as.RamKb && s.Diskette == as.Diskette &&
		s.NextDiskette == as.NextDiskette && slices.Equal(s.HardDisks, as.HardDisks) &&
		s.Printer == as.Printer && s.Keyboard == as.Keyboard && s.Serial == as.Serial
}

// AsLeft are the settings it had when it was left where it was, with the name it
// has now
func (s Setup) AsLeft() Setup {
	if s.Left == nil {
		return s
	}
	as := *s.Left
	as.Name, as.FullSpeed, as.Held, as.Left = s.Name, s.FullSpeed, s.Held, s.Left
	return as
}

const setupsFile = "lisas.json"

func (l *Library) loadSetups() error {
	data, err := os.ReadFile(filepath.Join(l.folder, setupsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &l.setups); err != nil {
		return fmt.Errorf("the list of Lisas, %v, can not be read: %w", filepath.Join(l.folder, setupsFile), err)
	}
	return nil
}

func (l *Library) saveSetups() error {
	data, err := json.MarshalIndent(l.setups, "", "\t")
	if err != nil {
		return err
	}
	return writeWhole(filepath.Join(l.folder, setupsFile), data)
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

// Setups are all the Lisas
func (l *Library) Setups() []Setup {
	return slices.Clone(l.setups)
}

// Setup is the one with an ID, if it is there
func (l *Library) Setup(id string) (Setup, bool) {
	at := l.indexOf(id)
	if at < 0 {
		return Setup{}, false
	}
	return l.setups[at], true
}

func (l *Library) indexOf(id string) int {
	return slices.IndexFunc(l.setups, func(s Setup) bool { return s.ID == id })
}

// Put adds a Lisa, or changes the one with its ID
func (l *Library) Put(s Setup) error {
	if at := l.indexOf(s.ID); at >= 0 {
		l.setups[at] = s
		if on := l.on[s.ID]; on != nil {
			// These do not wait for it to restart
			on.Setup.Name, on.Setup.FullSpeed = s.Name, s.FullSpeed
		}
	} else {
		l.setups = append(l.setups, s)
	}
	return l.saveSetups()
}

// Duplicate is another Lisa with the settings and the disks of one
func (l *Library) Duplicate(s Setup) (Setup, error) {
	s.ID, s.Name, s.Held = rand.Text(), l.FreeName(s.Name), nil
	s.Left = nil
	s.HardDisks = slices.Clone(s.HardDisks)
	return s, l.Put(s)
}

// Remove forgets a Lisa that is not on, with its parameter memory and where it
// was left. Its disks stay.
func (l *Library) Remove(s Setup) error {
	if l.On(s.ID) != nil {
		return errors.New("the Lisa is on")
	}
	os.Remove(l.PramFile(s))
	os.Remove(l.stateFile(s))
	l.setups = slices.DeleteFunc(l.setups, func(other Setup) bool { return other.ID == s.ID })
	return l.saveSetups()
}

// Using are the Lisas that have a disk in their settings
func (l *Library) Using(disk Disk) []Setup {
	var using []Setup
	for _, s := range l.setups {
		if slices.Contains(s.disks(), disk.ID()) {
			using = append(using, s)
		}
	}
	return using
}

// FreeName is a name no other Lisa has, by adding a number to it
func (l *Library) FreeName(name string) string {
	free := name
	for i := 2; slices.ContainsFunc(l.setups, func(s Setup) bool { return s.Name == free }); i++ {
		free = fmt.Sprintf("%v %v", name, i)
	}
	return free
}

// diskRenamed tells the Lisas that a disk has another name, or none if it is
// not there any more
func (l *Library) diskRenamed(from string, to string) error {
	rename := func(disk string) string {
		if disk == from {
			return to
		}
		return disk
	}
	all := []*Setup{}
	for i := range l.setups {
		all = append(all, &l.setups[i])
		if left := l.setups[i].Left; left != nil {
			all = append(all, left)
		}
	}
	for _, s := range all {
		s.Diskette, s.NextDiskette = rename(s.Diskette), rename(s.NextDiskette)
		if s.Diskette == "" {
			s.Diskette, s.NextDiskette = s.NextDiskette, ""
		}
		var hardDisks []string
		for _, disk := range s.HardDisks {
			if disk = rename(disk); disk != "" {
				hardDisks = append(hardDisks, disk)
			}
		}
		s.HardDisks = hardDisks
	}
	return l.saveSetups()
}
