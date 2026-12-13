package izlisa

import (
	"flag"
	"fmt"
	"time"
)

// Configuration is what the machine is built from
type Configuration struct {
	RomFile   string
	RamKb     int
	Trace     bool
	Diskettes []string
	Profile   string
	ProfileMb int
	PramFile  string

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
		RomFile:   DefaultRomFile,
		RamKb:     1024,
		ProfileMb: 10,
		PramFile:  DefaultPramFile,

		CardRomFile: DefaultCardRomFile,
	}
}

// AddFlags adds the options common to every frontend
func (c *Configuration) AddFlags(fs *flag.FlagSet) {
	fs.StringVar(&c.RomFile, "rom", c.RomFile,
		"boot ROM, a 16Kb image; the revision H is downloaded if missing")
	fs.IntVar(&c.RamKb, "ram", c.RamKb, "RAM in Kb: 512, 1024, 1536 or 2048")
	fs.BoolVar(&c.Trace, "trace", c.Trace, "trace every instruction")
	fs.StringVar(&c.PramFile, "pram", c.PramFile,
		"file to keep the parameter memory in, the startup disk and the preferences;\n"+
			"empty for a blank one at each start. The Office System keeps a copy on\n"+
			"its disk and puts it back, see doc/plan.md")
	fs.StringVar(&c.Profile, "profile", c.Profile,
		"ProFile hard disk image, Disk Copy 4.2 or bare; made blank if missing")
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

// AddFiles takes the disk images named after the options
func (c *Configuration) AddFiles(files []string) {
	c.Diskettes = append(c.Diskettes, files...)
}

// Validate checks the options
func (c *Configuration) Validate() error {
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
