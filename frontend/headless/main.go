package main

import (
	"flag"
	"fmt"
	"image/png"
	"os"
	"strconv"
	"strings"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/frontend/lisalayout"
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
			"cmd-N to press Command and a digit, click=X,Y to click the mouse on a\n"+
			"point of the screen, key=K+K to press keys together, named as on the\n"+
			"layout (Apple+Shift+S), down=X,Y and up=X,Y to press and let go the\n"+
			"button, dclick=X,Y to double-click it, drag=X,Y,X2,Y2 to\n"+
			"press the button on one point and let it go on another, as for a menu,\n"+
			"disk=FILE to insert a diskette once the drive is empty, png=FILE to\n"+
			"write the screen, or power to press the power switch")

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

// pressKeys presses keys together, named as on lisalayout.Codes and joined
// by +, as Apple+Shift+S, and lets them go in the reverse order
func pressKeys(l *izlisa.Lisa, keys string) error {
	var codes []uint8
	for _, name := range strings.Split(keys, "+") {
		code, ok := lisalayout.Codes[name]
		if !ok {
			return fmt.Errorf("script: no key %q", name)
		}
		codes = append(codes, code)
	}
	for _, code := range codes {
		l.KeyEvent(code, true)
		l.RunFrames(2)
	}
	l.RunFrames(10)
	for i := len(codes) - 1; i >= 0; i-- {
		l.KeyEvent(codes[i], false)
		l.RunFrames(2)
	}
	return nil
}

// The longest the script waits for the drive to be empty, and the time it
// takes then to insert the diskette
const (
	diskWaitFrames    = 60 * 60 * 30
	insertDelayFrames = 120
)

func runScript(l *izlisa.Lisa, script string) error {
	for _, step := range strings.Fields(script) {
		switch {
		case strings.HasPrefix(step, "cmd-") && len(step) == 5:
			digit := rune(step[4])
			if _, ok := digitKeys[digit]; !ok {
				return fmt.Errorf("script: no digit in %q", step)
			}
			pressCommand(l, digit)
		case strings.HasPrefix(step, "key="):
			if err := pressKeys(l, step[4:]); err != nil {
				return err
			}
		case step == "power":
			l.PowerKey()
		case strings.HasPrefix(step, "click="):
			var x, y int
			if _, err := fmt.Sscanf(step, "click=%d,%d", &x, &y); err != nil {
				return fmt.Errorf("script: %q is not click=X,Y", step)
			}
			click(l, x, y)
		case strings.HasPrefix(step, "dclick="):
			var x, y int
			if _, err := fmt.Sscanf(step, "dclick=%d,%d", &x, &y); err != nil {
				return fmt.Errorf("script: %q is not dclick=X,Y", step)
			}
			click(l, x, y)
			l.MouseButton(true)
			l.RunFrames(5)
			l.MouseButton(false)
			l.RunFrames(10)
		case strings.HasPrefix(step, "drag="):
			var x, y, x2, y2 int
			if _, err := fmt.Sscanf(step, "drag=%d,%d,%d,%d", &x, &y, &x2, &y2); err != nil {
				return fmt.Errorf("script: %q is not drag=X,Y,X2,Y2", step)
			}
			moveMouse(l, -800, -600)
			moveMouse(l, x, y*3/2)
			l.RunFrames(5)
			l.MouseButton(true)
			l.RunFrames(10)
			moveMouse(l, x2-x, (y2-y)*3/2)
			l.RunFrames(10)
			l.MouseButton(false)
			l.RunFrames(10)
		case strings.HasPrefix(step, "down="), strings.HasPrefix(step, "up="):
			var x, y int
			name, at, _ := strings.Cut(step, "=")
			if _, err := fmt.Sscanf(at, "%d,%d", &x, &y); err != nil {
				return fmt.Errorf("script: %q is not %v=X,Y", step, name)
			}
			moveMouse(l, -800, -600)
			moveMouse(l, x, y*3/2)
			l.RunFrames(5)
			l.MouseButton(name == "down")
			l.RunFrames(10)
		case strings.HasPrefix(step, "png="):
			if err := writePNG(l, step[4:]); err != nil {
				return err
			}
		case strings.HasPrefix(step, "disk="):
			waited := 0
			for l.HasDiskette() {
				if waited >= diskWaitFrames {
					return fmt.Errorf("script: the diskette is never ejected for %q", step)
				}
				l.RunFrames(60)
				waited += 60
			}
			// As a person would, and the Office System needs: a diskette
			// that goes in at once after the eject is missed
			l.RunFrames(insertDelayFrames)
			fmt.Printf("frame +%v: inserting %v\n", waited, step[5:])
			if err := l.InsertDiskette(step[5:]); err != nil {
				return err
			}
		default:
			n, err := strconv.ParseUint(step, 10, 64)
			if err != nil {
				return fmt.Errorf("script: %q is not a step", step)
			}
			l.RunFrames(n)
		}
	}
	return nil
}

// mouseStep is the most the mouse moves in a frame, small to keep clear of
// the acceleration of the pointer
const mouseStep = 3

// click takes the pointer to the corner, as only moves reach the Lisa, then
// to the point, and clicks there. The Lisa's pixels are taller than wide, and
// the Office System moves the pointer 2 lines for 3 counts of the mouse.
func click(l *izlisa.Lisa, x int, y int) {
	moveMouse(l, -800, -600)
	moveMouse(l, x, y*3/2)
	l.RunFrames(5)
	l.MouseButton(true)
	l.RunFrames(10)
	l.MouseButton(false)
	l.RunFrames(10)
}

func moveMouse(l *izlisa.Lisa, dx int, dy int) {
	for dx != 0 || dy != 0 {
		sx := max(-mouseStep, min(mouseStep, dx))
		sy := max(-mouseStep, min(mouseStep, dy))
		l.MouseMove(sx, sy)
		l.RunFrames(1)
		dx -= sx
		dy -= sy
	}
}
