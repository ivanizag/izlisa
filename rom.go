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

The ROM runs at $FE0000, through the MMU segment 127 or with the setup bit
on, but its vectors are read at address 0 at reset: the setup mode decodes
the ROM over every segment. See memoryManager.go.
*/

const (
	romSize     = 16 * 1024
	romChipSize = romSize / 2

	// DefaultRomFile is where the merged image of the revision H is kept
	DefaultRomFile = "lisa_boot_rom_h.bin"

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
ensureRom downloads the revision H when the ROM wanted is the default one and
it is not there yet. Any other file has to be there already.
*/
func ensureRom(filename string, out io.Writer) error {
	if filename != DefaultRomFile {
		return nil
	}
	return DownloadRom(filename, out)
}

// DownloadRom downloads the boot ROM revision H to a file, if it is not there
// yet, telling so on out
func DownloadRom(filename string, out io.Writer) error {
	if _, err := os.Stat(filename); err == nil {
		return nil
	}

	fmt.Fprintf(out, "Downloading the Lisa boot ROM revision H from bitsavers\n")
	var chips [2][]uint8
	for i, chip := range romChipsH {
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
