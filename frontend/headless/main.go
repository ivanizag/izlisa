package main

import (
	"flag"
	"fmt"
	"image/png"
	"os"
	"strconv"

	"github.com/ivanizag/izlisa"
)

func main() {
	if err := run(os.Args[0], os.Args[1:]); err != nil {
		if err == flag.ErrHelp {
			os.Exit(0)
		}
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(name string, args []string) error {
	config := izlisa.NewConfiguration()
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	config.AddFlags(fs)
	frames := fs.Uint64("frames", 60, "frames to run before reporting")
	pngFile := fs.String("png", "", "file to write the screen to as a PNG image")
	disasm := fs.String("disasm", "", "address to disassemble after the run, in hex")
	disasmCount := fs.Int("disasmcount", 16, "instructions to disassemble")
	floppyBoot := fs.Bool("floppyboot", false,
		"press Command-2 once the frames have run, at the boot menu: start up from the diskette")
	after := fs.Uint64("after", 600, "frames to run after -floppyboot")

	if err := fs.Parse(args); err != nil {
		return err
	}
	config.AddFiles(fs.Args())
	if err := config.Validate(); err != nil {
		return err
	}

	l, err := izlisa.NewLisa(config)
	if err != nil {
		return err
	}

	l.RunFrames(*frames)
	if *floppyBoot {
		const command, two = 0x7f, 0x71
		l.KeyEvent(command, true)
		l.KeyEvent(two, true)
		l.RunFrames(10)
		l.KeyEvent(two, false)
		l.KeyEvent(command, false)
		l.RunFrames(*after)
	}
	fmt.Println(l.Summary())
	if err := l.Flush(); err != nil {
		return err
	}

	if *disasm != "" {
		address, err := strconv.ParseUint(*disasm, 16, 32)
		if err != nil {
			return fmt.Errorf("bad address for -disasm: %w", err)
		}
		fmt.Print(l.Disasm(uint32(address), *disasmCount))
	}

	if *pngFile != "" {
		f, err := os.Create(*pngFile)
		if err != nil {
			return err
		}
		defer f.Close()
		return png.Encode(f, l.Screen())
	}
	return nil
}
