package activities

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bodgit/sevenzip"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/operator"
)

/*
The screenshots of the activities in doc/activities, made by taking a machine
through what each page tells its reader to do. It is not a test: it does
nothing unless asked for with IZLISA_ACTIVITY_SCREENSHOTS, and then writes the
images of each page in build/activities/images, so that they can be made again
when the emulator or the instructions change.

	IZLISA_ACTIVITY_SCREENSHOTS=1 go test -count=1 -run TestActivityScreenshots ./activities

What they need is downloaded from Bitsavers into build/cache the first time,
the same files the pages send their reader to.
*/
func TestActivityScreenshots(t *testing.T) {
	if os.Getenv("IZLISA_ACTIVITY_SCREENSHOTS") == "" {
		t.Skip("this makes the screenshots of doc/activities")
	}
	t.Run("installing", installingScreenshots)
	t.Run("first-steps", firstStepsScreenshots)
	t.Run("lisatest", lisaTestScreenshots)
	t.Run("lisainfo", lisaInfoScreenshots)
	t.Run("lisawrite", lisaWriteScreenshots)
	t.Run("lisacalc", lisaCalcScreenshots)
	t.Run("lisadraw", lisaDrawScreenshots)
	t.Run("lisaproject", lisaProjectScreenshots)
	t.Run("lisalist", lisaListScreenshots)
	t.Run("international", internationalScreenshots)
	t.Run("printing", printingScreenshots)
	t.Run("two-profiles", twoProfilesScreenshots)
	t.Run("workshop", workshopScreenshots)
	t.Run("basic", basicScreenshots)
	t.Run("ehbasic", ehBasicScreenshots)
	t.Run("xenix", xenixScreenshots)
	t.Run("cpm", cpmScreenshots)
	t.Run("cpm-wordstar", cpmWordStarScreenshots)
	t.Run("cpm-zork", cpmZorkScreenshots)
	t.Run("cpm-c", cpmAlcyonCScreenshots)
	t.Run("lisaguide", lisaGuideScreenshots)
	t.Run("macintosh-xl", macXLScreenshots)
	t.Run("macpaint", macPaintScreenshots)
}

var (
	buildFolder    = filepath.Join("..", "build")
	cacheFolder    = filepath.Join(buildFolder, "cache")
	activityImages = filepath.Join(buildFolder, "activities", "images")
)

// activityStart is the time on the clock of every machine of the activities,
// so that the pictures are the same on every run: the first of April of 1985,
// at ten in the morning, the year of the Office System 3.1. The clock counts
// its year from 2020 and Apple's software from 1980, so 2025 is what it shows
// as 1985
var activityStart = time.Date(2025, time.April, 1, 10, 0, 0, 0, time.UTC)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// testConfig is a Lisa 2/5 with 1Mb, the ROM downloaded into the cache, a
// blank parameter memory and the clock at activityStart
func testConfig(t *testing.T) *izlisa.Configuration {
	t.Helper()
	config := izlisa.NewConfiguration()
	config.RomFile = filepath.Join(cacheFolder, izlisa.DefaultRomFile)
	must(t, os.MkdirAll(cacheFolder, 0o755))
	must(t, izlisa.DownloadRom(config.RomFile, io.Discard))
	config.PramFile = ""
	config.ClockStart = activityStart
	return config
}

func buildTestLisa(t *testing.T, config *izlisa.Configuration) *izlisa.Lisa {
	t.Helper()
	l, err := izlisa.NewLisa(config)
	must(t, err)
	return l
}

// The files of Bitsavers the activities use, with their SHA-256
const (
	bitsavers = "https://bitsavers.org/bits/Apple/Lisa/"

	officeSystemArchive = "Lisa_Office_System_3.1.7z"
	officeSystemURL     = bitsavers + "office_3.x/" + officeSystemArchive
	officeSystemSHA256  = "0c446952ead54bb65d601ae5ba086db0919a46afb4f9bd5a32dd80487c517702"

	lisaTestDiskette = "077-0140_lisa2_sys_dia_3.0.dc42"
	lisaTestURL      = bitsavers + "diagnostics/" + lisaTestDiskette
	lisaTestSHA256   = "62b92b5f0a0114a3dcbccdeb958a4c9f2dd0ee8786583de337b539a269c0db3c"
)

// The diskettes of the Office System 3.1, by the names they have in its
// archive, without the .dc42
const (
	officeSystem1 = "682-0096-B_Office_System_3.1_1"
	officeSystem2 = "682-0097-B_Office_System_3.1_2"
	officeSystem3 = "682-0097-B_Office_System_3.1_3"
	officeSystem4 = "682-0099-B_Office_System_3.1_4"
	officeSystem5 = "682-0100-B_Office_System_3.1_5"
	lisaCalc      = "682-0088-A_LisaCalc_3.0"
	lisaDraw      = "682-0089-A_LisaDraw_3.0"
	lisaGraph     = "682-0090-A_LisaGraph_3.0"
	lisaList      = "682-0091-A_LisaList_3.0"
	lisaProject   = "682-0092-B_LisaProject_3.1"
	lisaWrite1    = "682-0093-B_LisaWrite1_3.1"
	lisaWrite2    = "682-0094-A_LisaWrite2_3.0"
)

// fetch downloads a file into the cache, if it is not there, and checks it
func fetch(t *testing.T, url string, sha string) string {
	t.Helper()
	path := filepath.Join(cacheFolder, filepath.Base(url))
	if _, err := os.Stat(path); err != nil {
		t.Logf("downloading %v", url)
		response, err := http.Get(url)
		must(t, err)
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("%v: %v", url, response.Status)
		}
		must(t, os.MkdirAll(cacheFolder, 0o755))
		data, err := io.ReadAll(response.Body)
		must(t, err)
		must(t, os.WriteFile(path+".part", data, 0o644))
		must(t, os.Rename(path+".part", path))
	}
	data, err := os.ReadFile(path)
	must(t, err)
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != sha {
		t.Fatalf("%v is not the file expected, delete it to download it again", path)
	}
	return path
}

/*
officeDiskette is a copy, for one machine, of a diskette of the Office System
3.1 archive, taken out of it into the cache the first time
*/
func officeDiskette(t *testing.T, name string) string {
	t.Helper()
	extracted := filepath.Join(cacheFolder, "office", name+".dc42")
	if _, err := os.Stat(extracted); err != nil {
		archive := fetch(t, officeSystemURL, officeSystemSHA256)
		r, err := sevenzip.OpenReader(archive)
		must(t, err)
		defer r.Close()
		must(t, os.MkdirAll(filepath.Dir(extracted), 0o755))
		for _, f := range r.File {
			if !strings.HasSuffix(f.Name, ".dc42") {
				continue
			}
			rc, err := f.Open()
			must(t, err)
			data, err := io.ReadAll(rc)
			rc.Close()
			must(t, err)
			must(t, os.WriteFile(filepath.Join(filepath.Dir(extracted), filepath.Base(f.Name)), data, 0o644))
		}
	}
	return copyOf(t, extracted)
}

// lisaTest is a copy, for one machine, of the LisaTest diskette
func lisaTest(t *testing.T) string {
	t.Helper()
	return copyOf(t, fetch(t, lisaTestURL, lisaTestSHA256))
}

// copyOf is a copy of a file in the test's own folder, for a machine to write
func copyOf(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	must(t, err)
	copied := filepath.Join(t.TempDir(), filepath.Base(path))
	must(t, os.WriteFile(copied, data, 0o644))
	return copied
}

/*
installedProfile is a copy, for one machine, of a 10Mb ProFile with the
Office System 3.1 installed and started once, as the installing activity
leaves it. It is made the first time and kept in the cache.
*/
func installedProfile(t *testing.T) string {
	t.Helper()
	kept := filepath.Join(cacheFolder, "profile-office.dc42")
	if _, err := os.Stat(kept); err != nil {
		made := installOfficeSystem(t, nil)
		data, err := os.ReadFile(made)
		must(t, err)
		must(t, os.WriteFile(kept, data, 0o644))
	}
	return copyOf(t, kept)
}

/*
startOffice starts a Lisa from a ProFile with the Office System installed,
and runs it until the desktop is there
*/
func startOffice(t *testing.T, profile string, diskettes ...string) (*izlisa.Lisa, *operator.Operator) {
	t.Helper()
	config := testConfig(t)
	config.Profile = profile
	config.Diskettes = diskettes
	l := buildTestLisa(t, config)
	op := operator.New(l)
	if !op.WaitUntil(120, func() bool { return showsDesktop(l) }) {
		t.Fatal("the desktop of the Office System did not come")
	}
	op.Run(120)
	return l, op
}

// showsDesktop tells if the menu bar of the desktop is on the screen, by its
// first title, Desk
func showsDesktop(l *izlisa.Lisa) bool {
	return matches(l, deskTitle)
}

// A part of the screen, as text: X is black, anything else white
type pattern struct {
	x, y int
	rows []string
}

// matches tells if the screen has a pattern
func matches(l *izlisa.Lisa, p pattern) bool {
	screen := l.Screen()
	for dy, row := range p.rows {
		for dx, c := range row {
			black := screen.GrayAt(p.x+dx, p.y+dy).Y == 0
			if black != (c == 'X') {
				return false
			}
		}
	}
	return true
}

func (p pattern) String() string {
	return fmt.Sprintf("pattern at %v,%v", p.x, p.y)
}

// deskTitle is the title of the first menu of the desktop, Desk
var deskTitle = pattern{x: 20, y: 4, rows: []string{
	"XXXXXXX................XX",
	"XX....XX...............XX",
	"XX....XX..XXXXX...XXXX.XX..XX",
	"XX....XX.XX...XX.XX....XX.XX.",
	"XX....XX.XXXXXXX..XX...XXXX..",
	"XX....XX.XX........XX..XX.XX.",
	"XX....XX.XX.........XX.XX..XX",
	"XXXXXXX...XXXXX..XXXX..XX...X",
}}
