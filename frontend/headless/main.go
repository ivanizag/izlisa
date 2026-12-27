package main

import (
	"flag"
	"fmt"
	"image/png"
	"os"
	"runtime/pprof"
	"strconv"
	"strings"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/frontend/shared/version"
	"github.com/ivanizag/izlisa/operator"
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
	wavFile := fs.String("wav", "", "file to write the sound to as a WAV file")
	disasm := fs.String("disasm", "", "address to disassemble after the run, in hex")
	disasmCount := fs.Int("disasmcount", 16, "instructions to disassemble")
	floppyBoot := fs.Bool("floppyboot", false,
		"press Command-2 once the frames have run, at the boot menu: start up from the diskette")
	after := fs.Uint64("after", 600, "frames to run after -floppyboot")
	script := fs.String("script", "",
		"steps to run after the frames, separated by spaces: a number of frames,\n"+
			"idle=N,MAX to run until the disks, once used, are quiet N frames, MAX at most,\n"+
			"cmd-N to press Command and a digit, click=X,Y to click the mouse on a\n"+
			"point of the screen, key=K+K to press keys together, named as on the\n"+
			"layout (Apple+Shift+S), down=X,Y and up=X,Y to press and let go the\n"+
			"button, dclick=X,Y to double-click it, drag=X,Y,X2,Y2 to\n"+
			"press the button on one point and let it go on another, as for a menu,\n"+
			"disk=FILE to insert a diskette once the drive is empty, png=FILE to\n"+
			"write the screen, power to press the power switch, or forget to find\n"+
			"the pointer again from the corner, as the system puts it back in the\n"+
			"middle when it starts")

	cpuProfile := fs.String("cpuprofile", "", "file to write a CPU profile of the run to")
	showVersion := fs.Bool("version", false, "print the version and exit")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *showVersion {
		fmt.Println("izlisa-headless", version.String())
		return nil
	}
	if *cpuProfile != "" {
		f, err := os.Create(*cpuProfile)
		if err != nil {
			return err
		}
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			return err
		}
		defer pprof.StopCPUProfile()
	}
	if err := config.AddFiles(fs.Args()); err != nil {
		return err
	}
	if err := config.Validate(); err != nil {
		return err
	}

	l, err := izlisa.NewLisa(config)
	if err != nil {
		return err
	}

	var recorder *wavRecorder
	if *wavFile != "" {
		recorder = &wavRecorder{}
		l.SetAudioSink(recorder)
	}

	l.RunFrames(*frames)
	if *floppyBoot {
		pressCommand(l, '2')
		l.RunFrames(*after)
	}
	if err := runScript(l, *script); err != nil {
		return err
	}
	fmt.Println(l.Summary())
	if recorder != nil {
		if err := recorder.write(*wavFile); err != nil {
			return err
		}
	}
	if l.IsPoweredOff() {
		fmt.Println("The Lisa is off")
	}
	if err := l.Close(); err != nil {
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
		return writePNG(l, *pngFile)
	}
	return nil
}

func writePNG(l *izlisa.Lisa, filename string) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, l.Screen())
}

// The keycodes of the digits, as the boot ROM has them, without the bit of
// the key going down
var digitKeys = map[rune]uint8{
	'1': 0x74, '2': 0x71, '3': 0x72, '4': 0x73, '5': 0x64,
	'6': 0x61, '7': 0x62, '8': 0x63, '9': 0x50, '0': 0x51,
}

const commandKey = 0x7f

func pressCommand(l *izlisa.Lisa, digit rune) {
	key := digitKeys[digit]
	l.KeyEvent(commandKey, true)
	l.KeyEvent(key, true)
	l.RunFrames(10)
	l.KeyEvent(key, false)
	l.KeyEvent(commandKey, false)
}

// runScript runs the steps of -script, see operator.RunScript
func runScript(l *izlisa.Lisa, script string) error {
	return operator.New(l).RunScript(script, func(name string) error {
		return writePNG(l, name)
	}, func(step string) bool {
		if strings.HasPrefix(step, "cmd-") && len(step) == 5 {
			digit := rune(step[4])
			if _, ok := digitKeys[digit]; ok {
				pressCommand(l, digit)
				return true
			}
		}
		return false
	})
}
