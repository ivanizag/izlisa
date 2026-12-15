package izlisa

import (
	"flag"
	"fmt"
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
	// Macintosh XL: a 2/10 with the boot ROM 3A and the screen kit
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

	// ClockStart is the time the clock of the Lisa starts at; the zero time
	// is the host's time when the machine is made
	ClockStart time.Time
}

// NewConfiguration returns the defaults: a Lisa 2/5 with 1Mb
func NewConfiguration() *Configuration {
	return &Configuration{
		Model:     Model25,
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
			"or xl, the Macintosh XL: a 2/10 with the boot ROM 3A and square pixels")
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
	fs.IntVar(&c.ProfileMb, "profilesize", c.ProfileMb,
		"size in Mb of the blank ProFile made when its file is missing: 5 or 10;\n"+
			"an image there already keeps its size")
}

// MachineName is the name of the model, as Apple sold it
func (c *Configuration) MachineName() string {
	if c.Model == ModelXL {
		return "Macintosh XL"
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

// AddFiles takes the disk images named after the options
func (c *Configuration) AddFiles(files []string) {
	c.Diskettes = append(c.Diskettes, files...)
}

// Validate checks the options
func (c *Configuration) Validate() error {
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
