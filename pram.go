package izlisa

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

/*
The parameter memory: the top of the shared RAM of the floppy controller,
which the battery keeps while the Lisa is off. Per ROM H, $FCC161 to
$FCC17F is the boot ROM's own area, and $FCC181 to $FCC1FF the system's,
with the startup device, the preferences and a checksum the ROM checks:
the indexes $B0 to $FF of the shared RAM, 80 bytes.

It is kept in a file between runs, read as the emulator starts and written
back as it stops if it changed. Without a file the Lisa starts with it
blank, as with a flat battery: the ROM finds the checksum wrong and starts
up from the ProFile, its device 2, if one answers.

Blank is all $FF, not zeros: zeros pass the ROM's checksum, a sum that must
come to 0, and say the startup device 0, the upper Twiggy drive, which a
Lisa 2 takes as its ProFile too, but with 0 as the boot device in $1B3. The
boot code of Xenix knows the ProFile by the 2, and stops with error 75 on
anything else.
*/

// DefaultPramFile is where the parameter memory is kept if not told
const DefaultPramFile = "izlisa_pram.bin"

const (
	pramStart = 0xb0
	pramEnd   = 0x100
	pramSize  = pramEnd - pramStart
)

// pramBlank is a byte of a parameter memory that lost its battery
const pramBlank = 0xff

type parameterMemory struct {
	filename string
	saved    [pramSize]uint8
}

// loadPram puts the parameter memory from its file in the shared RAM. A
// missing file is a blank memory.
func (f *floppyController) loadPram(filename string) error {
	f.pram.filename = filename
	for i := range f.pram.saved {
		f.pram.saved[i] = pramBlank
		f.shared[pramStart+i] = pramBlank
	}
	if filename == "" {
		return nil
	}
	data, err := os.ReadFile(filename)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(data) != pramSize {
		return fmt.Errorf("%v: the parameter memory is %v bytes, not %v",
			filename, len(data), pramSize)
	}
	copy(f.shared[pramStart:], data)
	copy(f.pram.saved[:], data)
	return nil
}

// savePram writes the parameter memory back if it changed
func (f *floppyController) savePram() error {
	current := f.shared[pramStart:pramEnd]
	if f.pram.filename == "" || bytes.Equal(current, f.pram.saved[:]) {
		return nil
	}
	if err := os.WriteFile(f.pram.filename, current, 0644); err != nil {
		return err
	}
	copy(f.pram.saved[:], current)
	return nil
}
