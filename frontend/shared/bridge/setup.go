package bridge

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/ivanizag/izlisa"
)

/*
Setup is a Lisa to start: what the other frontends take on the command line,
in the types that cross. The application changes what its user has changed in
the one of NewSetup.
*/
type Setup struct {
	// Model is 2/5, 2/10 or xl
	Model string
	RamKb int

	// Diskette is a path, or nothing. HardDisks are paths, one to a line: the
	// first is the ProFile of a 2/5, or the Widget of the others, and the
	// rest ProFiles on cards.
	Diskette  string
	HardDisks string

	// NextDiskette goes in when Diskette is ejected, as the System of the
	// Macintosh does after MacWorks. A path, or nothing
	NextDiskette string

	// Printer is an ImageWriter on the serial port B, which leaves its pages
	// in the folder given to SetUp
	Printer bool

	// Keyboard is one of -keyboard, and Serial as in -serial
	Keyboard string
	Serial   string

	// PagePrefix is what the names of its pages start with, for each Lisa that
	// is on to have its own
	PagePrefix string

	// StartAfresh forgets the state in StateFile once it has started, for when
	// it is known to be of other settings
	StartAfresh bool

	// PramFile is where its parameter memory is kept, what Preferences sets,
	// so that each Lisa has its own
	PramFile string

	// StateFile is where it is left when it is suspended, and where Start
	// goes on from if it is there. Empty, it always starts from the beginning
	StateFile string
}

// PagePrefix is what the names of the pages of the printer start with
const PagePrefix = "izlisa_page"

// NewSetup is a Lisa 2/5 as it comes
func NewSetup() *Setup {
	config := izlisa.NewConfiguration()
	return &Setup{
		Model:    izlisa.Model25,
		RamKb:    config.RamKb,
		Printer:  true,
		Keyboard: izlisa.DefaultKeyboard,
		PramFile: config.PramFile,

		PagePrefix: PagePrefix,
	}
}

func lines(text string) []string {
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

// configuration is the setup as izlisa takes it
func (s *Setup) configuration() (*izlisa.Configuration, error) {
	config := izlisa.NewConfiguration()
	config.Model = s.Model
	config.RamKb = s.RamKb
	config.Keyboard = s.Keyboard
	config.Serial = s.Serial
	config.PramFile = s.PramFile
	if s.Printer {
		config.SerialB = "imagewriter:" + s.PagePrefix
	}
	if s.Diskette != "" {
		config.Diskettes = []string{s.Diskette}
		if s.NextDiskette != "" {
			config.Diskettes = append(config.Diskettes, s.NextDiskette)
		}
	}
	if err := config.AddFiles(lines(s.HardDisks)); err != nil {
		return nil, err
	}
	return config, config.Validate()
}

/*
Start builds the machine and sets it running. The ROM is downloaded the first
time, so it can take a while and is not to be called on the thread of the
screen.
*/
func (s *Setup) Start() (*Machine, error) {
	if err := forgetDamagedPram(s.PramFile); err != nil {
		return nil, err
	}
	note := ""
	if s.StateFile != "" {
		if _, err := os.Stat(s.StateFile); err == nil && s.StartAfresh {
			note = izlisa.ErrStateMachine.Error()
		} else if err == nil {
			lisa, err := s.goOn()
			if err == nil {
				m := newMachine(lisa, lines(s.HardDisks))
				m.stateFile = s.StateFile
				m.wentOn = true
				return m, nil
			}
			// The disks are named by their files, which say nothing here
			note = err.Error()
			for _, known := range []error{izlisa.ErrStateVersion, izlisa.ErrStateMachine,
				izlisa.ErrStateDisks, izlisa.ErrStateDamaged} {
				if errors.Is(err, known) {
					note = known.Error()
				}
			}
		}
	}

	config, err := s.configuration()
	if err != nil {
		return nil, err
	}
	if err := forgetMissingStartup(config); err != nil {
		return nil, err
	}
	lisa, err := izlisa.NewLisa(config)
	if err != nil {
		return nil, err
	}
	if note != "" {
		// It is no use any more
		os.Remove(s.StateFile)
	}
	m := newMachine(lisa, lines(s.HardDisks))
	m.stateFile = s.StateFile
	m.startNote = note
	return m, nil
}

// goOn is the Lisa where it was suspended
func (s *Setup) goOn() (*izlisa.Lisa, error) {
	config, err := s.configuration()
	if err != nil {
		return nil, err
	}
	lisa, err := izlisa.NewLisa(config)
	if err != nil {
		return nil, err
	}
	if err := lisa.LoadStateFile(s.StateFile); err != nil {
		return nil, err
	}
	return lisa, nil
}

// forgetDamagedPram deletes a parameter memory cut short, which would not let
// the Lisa start: the telephone may have run out of battery as it was written
func forgetDamagedPram(filename string) error {
	info, err := os.Stat(filename)
	if err != nil || info.Size() == pramSize {
		return nil
	}
	return os.Remove(filename)
}

// pramSize is that of the files of izlisa for it
const pramSize = 80

/*
forgetMissingStartup deletes the parameter memory if it says to start from a
disk on a card that is not there, which the boot ROM stops at, with the error
90. A disk taken off does it, and so does a hard disk made on a Lisa with other
cards, as the one with EhBASIC: the system finds the memory blank and puts there
the copy that the disk has. It does it again now, once it has started from the
first hard disk, so the rest of the Preferences are kept.
*/
func forgetMissingStartup(config *izlisa.Configuration) error {
	info, err := izlisa.ReadPramInfo(config.PramFile)
	if err != nil {
		// There is none yet, or it is not one, which the machine tells
		return nil
	}
	const firstOnCard, perCard = 3, 3
	device := info.StartupDevice() - firstOnCard
	if device < 0 || device/perCard >= len(config.Slots) {
		return nil
	}
	slot := config.Slots[device/perCard]
	for i, connector := range []string{"lower=profile:", "upper=profile:"} {
		if device%perCard == i && strings.Contains(slot, connector) {
			return nil
		}
	}
	return os.Remove(config.PramFile)
}

/*
ParameterMemory is what the parameter memory in a file of a setup says, as JSON:
its state, "blank", "ignored" if the Lisa would not take it, or "valid", and the
settings and the devices in it, each with its name and its value. There is no
file until the Lisa has changed something, and that is a blank one.
*/
func ParameterMemory(filename string) (string, error) {
	contents := struct {
		State             string
		Settings, Devices []izlisa.PramSetting
	}{"blank", []izlisa.PramSetting{}, []izlisa.PramSetting{}}
	info, err := izlisa.ReadPramInfo(filename)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return "", err
	case !info.Blank():
		contents.State = "ignored"
		if info.Valid() {
			contents.State = "valid"
			contents.Settings = append(contents.Settings, info.Settings()...)
			// What can be read of a damaged list is all there is to show
			devices, _ := info.DeviceSettings()
			contents.Devices = append(contents.Devices, devices...)
		}
	}
	data, err := json.Marshal(contents)
	return string(data), err
}

// CheckSerial says what is wrong with a serial number, if something is
func CheckSerial(serial string) error {
	config := izlisa.NewConfiguration()
	config.Serial = serial
	return config.Validate()
}

// Keyboards are the names of the keyboards there are, one to a line
func Keyboards() string {
	return strings.ReplaceAll(izlisa.KeyboardNames(), ", ", "\n")
}

// romFile is where the ROM of a model is kept
func romFile(model string) string {
	if model == izlisa.ModelXL {
		return izlisa.DefaultRomFile3A
	}
	return izlisa.DefaultRomFile
}

// HasROM tells whether the ROM of a model is here, or is still to be downloaded
func HasROM(model string) bool {
	_, err := os.Stat(romFile(model))
	return err == nil
}

/*
ImportROM takes a ROM from a file, for a telephone with no network to download
it with, and keeps it where the model looks for its own. A file that is not a
ROM of that model is refused and what was there is left.
*/
func ImportROM(filename string, model string) error {
	info, err := os.Stat(filename)
	if err != nil {
		return err
	}
	if info.Size() != 16*1024 {
		return errors.New("that is not a boot ROM of the Lisa: it is one file of 16K, the two chips together")
	}
	config := izlisa.NewConfiguration()
	config.Model = model
	config.RomFile = filename
	if err := config.Validate(); err != nil {
		return fmt.Errorf("that is not the ROM of this model")
	}
	return copyFile(filename, romFile(model))
}

// ForgetROM deletes the ROM of a model, for it to be downloaded again
func ForgetROM(model string) error {
	if err := os.Remove(romFile(model)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// copyFile copies a file, which is there whole or not at all
func copyFile(from string, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	return writeWhole(to, in)
}

func writeWhole(filename string, content io.Reader) error {
	part, err := os.CreateTemp(filepath.Dir(filename), ".part*")
	if err != nil {
		return err
	}
	_, err = io.Copy(part, content)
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
