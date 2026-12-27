package izlisa

import (
	"flag"
	"fmt"
	"strings"
	"time"
)

// The models
const (
	Model25  = "2/5"
	Model210 = "2/10"
	ModelXL  = "xl"
)

// Configuration is what the machine is built from
type Configuration struct {
	// Model is the Lisa: "2/5", with the ProFile on its built-in parallel
	// port, "2/10", with the Widget inside on that port, or "xl", the
	// Macintosh XL: a 2/10 with the boot ROM 3A and the screen kit. Empty,
	// it is worked out from the files, see settle.
	Model string

	RomFile   string
	RamKb     int
	Trace     bool
	Diskettes []string
	Profile   string
	ProfileMb int
	PramFile  string

	// Widget is the image of the hard disk inside the Lisa 2/10
	Widget string

	// SerialA and SerialB are what is on the host side of the two serial
	// ports, see serialPorts.go
	SerialA string
	SerialB string

	// ParallelPrinter puts an ImageWriter on the built-in parallel port, in
	// place of the ProFile, writing pages named after it
	ParallelPrinter string

	// Slots are what is in the three expansion slots, see card.go, and
	// CardRomFile the ROM of the 2-port card
	Slots       [slotCount]string
	CardRomFile string

	// Keyboard is the keyboard, by its legends: us, uk, de, fr... See
	// keyboardLayouts.go
	Keyboard string

	// Serial is the serial number of the Lisa, its eight digits or the
	// number the Lisa OS keeps, see parseSerial; 12345678 if empty
	Serial string

	// ClockStart is the time the clock of the Lisa starts at; the zero time
	// is the host's time when the machine is made
	ClockStart time.Time

	// hardDisks are the hard disk images named after the options, and
	// macFiles tells if any file named there is for the Macintosh XL
	hardDisks []string
	macFiles  bool
	settled   bool
}

// NewConfiguration returns the defaults: a Lisa 2/5 with 1Mb
func NewConfiguration() *Configuration {
	return &Configuration{
		RamKb:     1024,
		ProfileMb: 10,
		PramFile:  DefaultPramFile,

		CardRomFile: DefaultCardRomFile,
	}
}

// AddFlags adds the options common to every frontend
func (c *Configuration) AddFlags(fs *flag.FlagSet) {
	fs.StringVar(&c.Model, "model", c.Model,
		"the Lisa: 2/5, with a ProFile on its parallel port, 2/10, with the Widget inside,\n"+
			"or xl, the Macintosh XL: a 2/10 with the boot ROM 3A and square pixels.\n"+
			"By default xl for Macintosh disks, MacWorks or the ROM 3A, 2/10 with -widget,\n"+
			"and 2/5 otherwise")
	fs.StringVar(&c.RomFile, "rom", c.RomFile,
		"boot ROM, a 16Kb image; by default the model's, revision H or 3A for the XL,\n"+
			"downloaded if missing")
	fs.IntVar(&c.RamKb, "ram", c.RamKb, "RAM in Kb: 512, 1024, 1536 or 2048")
	fs.BoolVar(&c.Trace, "trace", c.Trace, "trace every instruction")
	fs.StringVar(&c.PramFile, "pram", c.PramFile,
		"file to keep the parameter memory in, the startup disk and the preferences;\n"+
			"empty for a blank one at each start. The Office System keeps a copy on\n"+
			"its disk and puts it back, see doc/plan.md")
	fs.StringVar(&c.Profile, "profile", c.Profile,
		"ProFile hard disk image, Disk Copy 4.2 or bare; made blank if missing")
	fs.StringVar(&c.Widget, "widget", c.Widget,
		"the hard disk inside the Lisa 2/10 and the XL, Disk Copy 4.2 or bare;\n"+
			"made blank if missing")
	fs.StringVar(&c.ParallelPrinter, "parallel-printer", c.ParallelPrinter,
		"an ImageWriter on the built-in parallel port in place of the ProFile:\n"+
			"the prefix of its PNG pages")
	fs.StringVar(&c.SerialA, "serial-a", c.SerialA,
		"what is on serial port A: file:PATH for what the Lisa sends,\n"+
			"tcp:HOST:PORT to connect to a server, listen:ADDRESS to wait for one,\n"+
			"imagewriter[:PREFIX] for an ImageWriter printing PNG pages")
	fs.StringVar(&c.SerialB, "serial-b", c.SerialB,
		"what is on serial port B, as -serial-a")
	for i := range c.Slots {
		fs.StringVar(&c.Slots[i], fmt.Sprintf("slot%v", i+1), c.Slots[i],
			fmt.Sprintf("the card in the expansion slot %v: parallel, the 2-port card, with\n"+
				"what is on its connectors, as parallel,lower=profile:FILE,upper=imagewriter:PREFIX", i+1))
	}
	fs.StringVar(&c.CardRomFile, "cardrom", c.CardRomFile,
		"ROM of the 2-port parallel card, 341-0193-A; downloaded if missing")
	fs.StringVar(&c.Keyboard, "keyboard", c.Keyboard,
		"the keyboard the Lisa has, by its keycaps: "+KeyboardNames()+";\n"+
			"us by default. Its keys are where they are on the computer's")
	fs.StringVar(&c.Serial, "serial", c.Serial,
		"the serial number of the Lisa, as 00100168 or $000100A8, as lisainfo shows it;\n"+
			"12345678 by default. The tools installed on a Lisa open only on its number")
	fs.IntVar(&c.ProfileMb, "profilesize", c.ProfileMb,
		"size in Mb of the blank ProFile made when its file is missing: 5 or 10;\n"+
			"an image there already keeps its size")
}

// MachineName is the name of the model, as Apple sold it
func (c *Configuration) MachineName() string {
	switch c.Model {
	case ModelXL:
		return "Macintosh XL"
	case "":
		return "Lisa " + Model25
	}
	return "Lisa " + c.Model
}

// hasWidget tells if the machine is a 2/10 inside, the XL too: the Widget
// on the built-in parallel port, and the I/O board of the 2/10
func (c *Configuration) hasWidget() bool {
	return c.Model == Model210 || c.Model == ModelXL
}

// romFile is the boot ROM to load, the model's by default
func (c *Configuration) romFile() string {
	switch {
	case c.RomFile != "":
		return c.RomFile
	case c.Model == ModelXL:
		return DefaultRomFile3A
	}
	return DefaultRomFile
}

/*
AddFiles takes the files named after the options, and puts each where it
belongs, from what it is (see files.go): a diskette in the drive, or after
the one before it when that is ejected; a hard disk on the model's own
parallel port, and the next ones on a 2-port card; a boot ROM in place of
the default one.
*/
func (c *Configuration) AddFiles(files []string) error {
	for _, filename := range files {
		file, err := examineFile(filename)
		if err != nil {
			return err
		}
		c.macFiles = c.macFiles || file.mac
		switch file.kind {
		case fileDiskette:
			c.Diskettes = append(c.Diskettes, filename)
		case fileHardDisk:
			c.hardDisks = append(c.hardDisks, filename)
		case fileBootRom:
			if c.RomFile != "" {
				return fmt.Errorf("%v is a boot ROM, and %v is one too", filename, c.RomFile)
			}
			c.RomFile = filename
		}
	}
	return nil
}

/*
settle makes the machine of the options and the files: the model, when it is
not given, from what the files are for; the hard disks named after the
options on the model's own port if it is free, and on 2-port cards in the
free slots otherwise; and on a 2/10 or an XL, whose built-in port is the
Widget's, the ProFile and the printer of -profile and -parallel-printer on a
card too.
*/
func (c *Configuration) settle() error {
	if c.settled {
		return nil
	}
	c.settled = true

	rom3A, romKnown := false, false
	if c.RomFile != "" {
		if file, err := examineFile(c.RomFile); err == nil && file.kind == fileBootRom {
			rom3A, romKnown = file.rom3A, true
		}
	}
	switch {
	case c.Model == "" && (c.macFiles || rom3A):
		c.Model = ModelXL
	case c.Model == "" && c.Widget != "":
		c.Model = Model210
	case c.Model == "":
		c.Model = Model25
	case c.Model == ModelXL && romKnown && !rom3A:
		return fmt.Errorf("the Macintosh XL starts from the boot ROM 3A, and %v is not it", c.RomFile)
	case c.Model != ModelXL && rom3A:
		return fmt.Errorf("%v is the boot ROM 3A of the Macintosh XL: leave -model out, or make it xl",
			c.RomFile)
	}

	disks := c.hardDisks
	if len(disks) > 0 {
		if c.hasWidget() && c.Widget == "" {
			c.Widget, disks = disks[0], disks[1:]
		} else if !c.hasWidget() && c.Profile == "" && c.ParallelPrinter == "" {
			c.Profile, disks = disks[0], disks[1:]
		}
	}
	var devices []string
	if c.hasWidget() && c.Profile != "" {
		devices = append(devices, "profile:"+c.Profile)
		c.Profile = ""
	}
	for _, disk := range disks {
		devices = append(devices, "profile:"+disk)
	}
	if c.hasWidget() && c.ParallelPrinter != "" {
		devices = append(devices, "imagewriter:"+c.ParallelPrinter)
		c.ParallelPrinter = ""
	}
	for i := range c.Slots {
		if len(devices) == 0 {
			break
		}
		if c.Slots[i] != "" {
			continue
		}
		c.Slots[i] = "parallel,lower=" + devices[0]
		devices = devices[1:]
		if len(devices) > 0 {
			c.Slots[i] += ",upper=" + devices[0]
			devices = devices[1:]
		}
	}
	if len(devices) > 0 {
		return fmt.Errorf("no slot is free for %v", strings.Join(devices, ", "))
	}
	return nil
}

// Validate settles the machine of the options and the files, and checks it
func (c *Configuration) Validate() error {
	if err := c.settle(); err != nil {
		return err
	}
	switch c.Model {
	case Model25:
		if c.Widget != "" {
			return fmt.Errorf("the Widget is in the Lisa 2/10: add -model 2/10")
		}
	case Model210, ModelXL:
		if c.Profile != "" || c.ParallelPrinter != "" {
			return fmt.Errorf("the %v's parallel port is for its Widget: "+
				"put the ProFile or the printer on a card, as -slot1 parallel,lower=profile:FILE",
				c.MachineName())
		}
	default:
		return fmt.Errorf("the model is 2/5, 2/10 or xl, not %v", c.Model)
	}
	if _, err := keyboardId(c.Keyboard); err != nil {
		return err
	}
	if _, err := c.serialDigits(); err != nil {
		return err
	}
	if c.ProfileMb != 5 && c.ProfileMb != 10 {
		return fmt.Errorf("the ProFile is 5 or 10 Mb, not %v", c.ProfileMb)
	}
	for i, slot := range c.Slots {
		if _, _, err := parseSlot(slot); err != nil {
			return fmt.Errorf("slot %v: %w", i+1, err)
		}
	}
	switch c.RamKb {
	case 512, 1024, 1536, 2048:
		return nil
	}
	return fmt.Errorf("the Lisa takes 512, 1024, 1536 or 2048 Kb of RAM, not %v", c.RamKb)
}

// serialDigits are the digits of the serial number of -serial
func (c *Configuration) serialDigits() ([8]uint8, error) {
	if c.Serial == "" {
		return defaultSerialDigits, nil
	}
	return parseSerial(c.Serial)
}

// DiskFiles are the images the machine will have, hard disks and diskettes. It
// goes after Validate.
func (c *Configuration) DiskFiles() []string {
	return append(c.HardDiskFiles(), c.Diskettes...)
}

// HardDiskFiles are the images of the hard disks, wherever they are connected
func (c *Configuration) HardDiskFiles() []string {
	var files []string
	for _, file := range []string{c.Profile, c.Widget} {
		if file != "" {
			files = append(files, file)
		}
	}
	for _, slot := range c.Slots {
		if _, connectors, err := parseSlot(slot); err == nil {
			for _, device := range connectors {
				if file, is := strings.CutPrefix(device, "profile:"); is {
					files = append(files, file)
				}
			}
		}
	}
	return files
}
