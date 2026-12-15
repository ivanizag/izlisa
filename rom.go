package izlisa

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

/*
The boot ROM of the Lisa is 16Kb on two 8Kb chips, one for the high byte of
each word and the other for the low byte. The revision H, the last for the
Lisa Office System, is 341-0175-H for the high bytes and 341-0176-H for the
low ones. Bitsavers keeps the dumps of both chips. They are fetched on demand,
checked against their known digests, merged and kept as a single image.

The Macintosh XL has the revision 3A, 341-0347-A for the high bytes and
341-0346-A for the low ones: the same machine, with the screen kit's square
pixels (see video.go). It runs MacWorks and nothing else of the Lisa.

The ROM runs at $FE0000, through the MMU segment 127 or with the setup bit
on, but its vectors are read at address 0 at reset: the setup mode decodes
the ROM over every segment. See memoryManager.go.
*/

const (
	romSize     = 16 * 1024
	romChipSize = romSize / 2

	// DefaultRomFile is where the merged image of the revision H is kept,
	// and DefaultRomFile3A that of the 3A
	DefaultRomFile   = "lisa_boot_rom_h.bin"
	DefaultRomFile3A = "lisa_boot_rom_3a.bin"

	romDownloadTimeout = 2 * time.Minute
)

type romChip struct {
	name string
	sha1 string
}

var romChipsH = [2]romChip{
	{"341-0175-H.BIN", "97a89ce1218b8aa38f69f92f6f363f435c887914"}, // high bytes
	{"341-0176-H.BIN", "2a81e4d483f50ae8a2519621daeb7feb440a3e4d"}, // low bytes
}

var romChips3A = [2]romChip{
	{"341-0347-A.BIN", "82215688b778d8c712a8186235f7981e3dc4dd7f"}, // high bytes
	{"341-0346-A.BIN", "b0388ee8dbbc51a2d628473dc29b65ce913fcd76"}, // low bytes
}

// romMirrors are the places the chips are fetched from, the first that
// answers wins
var romMirrors = []string{
	"https://bitsavers.org/bits/Apple/Lisa/firmware/",
	"https://bitsavers.mirrorservice.org/bits/Apple/Lisa/firmware/",
}

// loadRom reads a merged 16Kb ROM image
func loadRom(filename string) ([]uint8, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	if len(data) != romSize {
		return nil, fmt.Errorf("the ROM %v has %v bytes, a Lisa boot ROM has %v",
			filename, len(data), romSize)
	}
	return data, nil
}

// mergeRomChips interleaves the two chips into the image the processor sees
func mergeRomChips(high []uint8, low []uint8) []uint8 {
	data := make([]uint8, 0, len(high)+len(low))
	for i := range high {
		data = append(data, high[i], low[i])
	}
	return data
}

/*
ensureRom downloads the revision H or the 3A when the ROM wanted is the
default one and it is not there yet. Any other file has to be there already.
*/
func ensureRom(filename string, out io.Writer) error {
	switch filename {
	case DefaultRomFile:
		return DownloadRom(filename, out)
	case DefaultRomFile3A:
		return DownloadRom3A(filename, out)
	}
	return nil
}

// DownloadRom downloads the boot ROM revision H to a file, if it is not there
// yet, telling so on out
func DownloadRom(filename string, out io.Writer) error {
	return downloadRom(filename, "H", romChipsH, out)
}

// DownloadRom3A downloads the boot ROM revision 3A of the Macintosh XL, as
// DownloadRom
func DownloadRom3A(filename string, out io.Writer) error {
	return downloadRom(filename, "3A", romChips3A, out)
}

func downloadRom(filename string, revision string, chipNames [2]romChip, out io.Writer) error {
	if _, err := os.Stat(filename); err == nil {
		return nil
	}

	fmt.Fprintf(out, "Downloading the Lisa boot ROM revision %v from bitsavers\n", revision)
	var chips [2][]uint8
	for i, chip := range chipNames {
		data, err := downloadRomChip(chip)
		if err != nil {
			return err
		}
		chips[i] = data
	}

	return os.WriteFile(filename, mergeRomChips(chips[0], chips[1]), 0644)
}

func downloadRomChip(chip romChip) ([]uint8, error) {
	var lastErr error
	for _, mirror := range romMirrors {
		data, err := download(mirror+chip.name, romChipSize+1)
		if err != nil {
			lastErr = err
			continue
		}
		digest := sha1.Sum(data)
		if hex.EncodeToString(digest[:]) != chip.sha1 {
			lastErr = fmt.Errorf("%v from %v is not the expected ROM chip", chip.name, mirror)
			continue
		}
		return data, nil
	}
	return nil, fmt.Errorf("can not download the ROM chip %v: %w", chip.name, lastErr)
}

func download(url string, limit int64) ([]uint8, error) {
	client := &http.Client{Timeout: romDownloadTimeout}
	response, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%v answered %v", url, response.Status)
	}
	return io.ReadAll(io.LimitReader(response.Body, limit))
}
