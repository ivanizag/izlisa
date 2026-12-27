package library

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/frontend/shared/claim"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// sources is where the tests are: Open goes to another folder
var sources, _ = os.Getwd()

func open(t *testing.T) *Library {
	t.Helper()
	t.Chdir(t.TempDir())
	// The claims are not those of the user
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	l, err := Open("a [library]")
	must(t, err)
	t.Cleanup(func() { l.Close() })
	return l
}

func file(t *testing.T, name string) string {
	return filepath.Join(t.TempDir(), name)
}

func blank(t *testing.T, l *Library, name string, sizeKb int) Disk {
	t.Helper()
	disk, err := l.Create(file(t, name), sizeKb)
	must(t, err)
	return disk
}

func TestSetups(t *testing.T) {
	l := open(t)
	var last Setup
	for _, name := range []string{"Lisa 10", "Lisa 9", "Another"} {
		last = l.NewSetup(izlisa.Model25)
		last.Name = name
		must(t, l.Put(last))
	}
	// Another izlisa on the same folder sees them, and does not undo what this
	// one does
	other, err := Open(l.Folder())
	must(t, err)
	defer other.Close()
	setups := other.Setups()
	if len(setups) != 3 || setups[0].Name != "Another" || setups[1].Name != "Lisa 9" {
		t.Fatalf("they are %v", setups)
	}
	setups[1].RamKb = 512
	must(t, other.Put(setups[1]))
	must(t, l.Remove(last))
	if s, there := l.Setup(setups[1].ID); !there || s.RamKb != 512 || len(other.Setups()) != 2 {
		t.Error("one izlisa undoes what the other does")
	}
	copied, err := l.Duplicate(setups[1])
	must(t, err)
	if copied.Name != "Lisa 9 2" || copied.ID == setups[1].ID {
		t.Errorf("the copy is %+v", copied)
	}
	// One that can not be read does not take the others with it
	must(t, os.WriteFile(l.setupFile("BAD"), []byte("{"), 0o600))
	if len(l.Setups()) != 3 {
		t.Error("they are lost with a damaged one")
	}
}

func TestDisks(t *testing.T) {
	l := open(t)
	hard, diskette := blank(t, l, "ProFile.dc42", 5*1024), blank(t, l, "Diskette.dc42", 400)
	if hard.IsDiskette || hard.Size() != "5 MB" || !diskette.IsDiskette || diskette.Size() != "400K" || hard.Name() != "ProFile" {
		t.Errorf("they are %v and %v", hard, diskette)
	}
	// In place of another
	replaced, err := l.Create(hard.File, 10*1024)
	must(t, err)
	if replaced.Size() != "10 MB" {
		t.Errorf("it is of %v", replaced.Size())
	}
	bad := file(t, "Bad.dc42")
	must(t, os.WriteFile(bad, []byte("no disk"), 0o600))
	if _, err := l.Disk(bad); err == nil || !strings.Contains(err.Error(), "Bad.dc42") {
		t.Errorf("of a damaged one it says %v", err)
	}

	archive := file(t, "Disks.zip")
	out, err := os.Create(archive)
	must(t, err)
	z := zip.NewWriter(out)
	for _, name := range []string{"One.dc42", "read me.txt"} {
		w, err := z.Create(name)
		must(t, err)
		data, err := os.ReadFile(diskette.File)
		must(t, err)
		w.Write(data)
	}
	must(t, z.Close())
	must(t, out.Close())
	folder := t.TempDir()
	disks, err := l.Extract(archive, folder)
	must(t, err)
	if len(disks) != 1 || disks[0].File != filepath.Join(folder, "One.dc42") {
		t.Errorf("there came out %v", disks)
	}
	if l.Find(folder, []string{"One"}) == nil || l.Find(folder, []string{"One", "Two"}) != nil {
		t.Error("what is in a folder is not found")
	}
	if free := FreeFile(folder, "One", ".dc42"); filepath.Base(free) != "One 2.dc42" {
		t.Errorf("a free name is %v", free)
	}

	s := l.NewSetup(izlisa.Model25)
	s.Diskette, s.HardDisks = diskette.File, []string{hard.File}
	if was := s.HardDisks; s.Replaced(hard.File, "new").HardDisks[0] != "new" || was[0] != hard.File {
		t.Error("a disk is not replaced, or in both")
	}
	if !s.Has(hard.File) || s.Has(disks[0].File) {
		t.Error("it does not know its disks")
	}
}

func withROM(t *testing.T) *Library {
	t.Helper()
	l := open(t)
	rom, err := os.ReadFile(filepath.Join(sources, "..", "..", "..", "build", "cache", "lisa_boot_rom_h.bin"))
	if err != nil {
		t.Skip("needs the ROM of the activities: ", err)
	}
	must(t, os.WriteFile(izlisa.DefaultRomFile, rom, 0o600))
	return l
}

func turnOn(t *testing.T, l *Library, s Setup) {
	t.Helper()
	run, err := l.Start(s)
	must(t, err)
	m, err := run()
	must(t, err)
	l.Started(m)
}

// Two izlisas, with the ROM of the activities
func TestTwoIzlisas(t *testing.T) {
	l := withROM(t)
	other, err := Open(l.Folder())
	must(t, err)
	defer other.Close()

	hard, diskette := blank(t, l, "ProFile.dc42", 5*1024), blank(t, l, "Diskette.dc42", 400)
	one := l.NewSetup(izlisa.Model25)
	one.HardDisks = []string{hard.File}
	must(t, l.Put(one))
	two, err := l.Duplicate(one)
	must(t, err)

	turnOn(t, l, one)
	if _, err := l.Start(two); err == nil {
		t.Error("one izlisa has two on")
	}
	if _, err := other.Start(two); !errors.Is(err, claim.ErrTaken) {
		t.Errorf("two are on with the same disk: %v", err)
	}
	if !other.IsElsewhere(one) || other.IsElsewhere(two) || l.IsElsewhere(one) {
		t.Error("it is not told which one is on elsewhere")
	}
	if other.Remove(one) == nil || l.Remove(one) == nil {
		t.Error("one that is on was deleted")
	}
	if _, err := other.Create(hard.File, 5*1024); !errors.Is(err, claim.ErrTaken) {
		t.Errorf("a disk in use was replaced: %v", err)
	}
	if _, err := l.Create(hard.File, 5*1024); err == nil {
		t.Error("the disk of the Lisa was replaced")
	}

	// A diskette is of the one that has it in the drive
	must(t, l.Insert(diskette))
	if !other.IsTaken(diskette.File) {
		t.Error("the diskette in the drive is for anybody")
	}
	if l.Insert(blank(t, l, "Second.dc42", 400)) == nil {
		t.Error("there are two in the drive")
	}
	must(t, l.Stop())
	if other.IsTaken(diskette.File) || other.IsTaken(hard.File) || l.On() != nil {
		t.Error("they are held with the Lisa off")
	}
	turnOn(t, other, two)
	must(t, other.Finish())
}

func TestMissingDisk(t *testing.T) {
	l := withROM(t)
	disk := blank(t, l, "ProFile.dc42", 5*1024)
	s := l.NewSetup(izlisa.Model25)
	s.HardDisks = []string{disk.File}
	must(t, l.Put(s))
	moved := disk.File + ".moved"
	must(t, os.Rename(disk.File, moved))
	if _, err := l.Start(s); err == nil || len(l.Missing(s)) != 1 {
		t.Errorf("it started without its disk: %v", err)
	}
	if _, err := os.Stat(disk.File); err == nil {
		t.Error("a blank one was made in its place")
	}
	turnOn(t, l, s.Replaced(disk.File, moved))
	must(t, l.Stop())
}

// The disks that can not be written do not take the Lisa with them. It needs the
// disk of the activities, as with nothing on it nothing is written.
func TestCanNotWrite(t *testing.T) {
	l := withROM(t)
	data, err := os.ReadFile(filepath.Join(sources, "..", "..", "..", "build", "cache", "profile-office.dc42"))
	if err != nil {
		t.Skip("needs the disk of the activities: ", err)
	}
	disk := file(t, "ProFile.dc42")
	must(t, os.WriteFile(disk, data, 0o600))
	// A folder in the way of the new file
	inTheWay := disk + ".part"
	must(t, os.Mkdir(inTheWay, 0o755))
	s := l.NewSetup(izlisa.Model25)
	s.HardDisks, s.FullSpeed = []string{disk}, true
	turnOn(t, l, s)
	for until := time.Now().Add(30 * time.Second); l.On().Flush() == nil; time.Sleep(50 * time.Millisecond) {
		if time.Now().After(until) {
			t.Fatal("there is nothing to write")
		}
	}
	if err := l.Stop(); err == nil || l.On() == nil {
		t.Fatalf("it is off, with something to write: %v", err)
	}
	must(t, os.Remove(inTheWay))
	must(t, l.Stop())
	if now, err := os.ReadFile(disk); err != nil || bytes.Equal(now, data) {
		t.Errorf("it was not written: %v", err)
	}
}

func TestRenameOnly(t *testing.T) {
	l := open(t)
	s := l.NewSetup(izlisa.Model25)
	must(t, l.Put(s))
	// What does not wait for a restart gets to the one that is on
	l.on = &Machine{Setup: s}
	s.Name, s.FullSpeed, s.RamKb = "Other", true, 2048
	must(t, l.Put(s))
	if on := l.on.Setup; on.Name != "Other" || !on.FullSpeed || on.RamKb == 2048 {
		t.Errorf("the one that is on has %+v", on)
	}
	l.on = nil
}

func TestPages(t *testing.T) {
	l := open(t)
	write := func(name string, at time.Time) {
		page := image.NewGray(image.Rect(0, 0, 1152, 1584))
		var data bytes.Buffer
		must(t, png.Encode(&data, page))
		file := filepath.Join(l.Folder(), name)
		must(t, os.WriteFile(file, data.Bytes(), 0o600))
		must(t, os.Chtimes(file, at, at))
	}
	now := time.Now()
	l.printing = "ONE"
	// Another izlisa takes the pages of its Lisa
	write(pagesOf("OTHER")+"001.png", now.Add(-time.Hour))
	write(pagesOf("ONE")+"001.png", now.Add(-time.Hour))
	write(pagesOf("ONE")+"002.png", now.Add(-time.Hour+time.Minute))
	if n, err := l.TakePages(); n != 2 || err != nil {
		t.Fatalf("%v pages, %v", n, err)
	}
	// Another run of the Lisa starts the names again, and one is being written
	write(pagesOf("ONE")+"001.png", now.Add(-time.Minute))
	write(pagesOf("ONE")+"002.png", now)
	if n, err := l.TakePages(); n != 1 || err != nil {
		t.Fatalf("%v pages, %v", n, err)
	}
	jobs := l.Jobs()
	if len(jobs) != 2 || len(jobs[0].Pages) != 1 || len(jobs[1].Pages) != 2 {
		t.Fatalf("the jobs are %v", jobs)
	}
	pdf := filepath.Join(t.TempDir(), "pages.pdf")
	must(t, SavePDF(jobs[1].Pages, pdf))
	data, err := os.ReadFile(pdf)
	must(t, err)
	if !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.Contains(data, []byte("/Count 2")) {
		t.Error("it is no PDF of two pages")
	}
}

// The pages of a job say so, however long they took, and those of two jobs
// printed one after the other are not together
func TestJobsOfPages(t *testing.T) {
	l := open(t)
	must(t, os.MkdirAll(l.pagesFolder(), 0o755))
	now := time.Now().Add(-time.Hour)
	for i, page := range []struct {
		job   string
		after time.Duration
	}{{"100-a", 0}, {"100-a", 5 * time.Minute}, {"200-b", 6 * time.Minute}, {"100-a", 10 * time.Minute}, {"300-a", 11 * time.Minute}} {
		file := filepath.Join(l.pagesFolder(), fmt.Sprintf("%v_p%v.png", now.Add(page.after).UnixMilli(), jobMark+page.job))
		must(t, os.WriteFile(file, []byte{byte(i)}, 0o600))
		must(t, os.Chtimes(file, now.Add(page.after), now.Add(page.after)))
	}
	var pages []int
	for _, job := range l.Jobs() {
		pages = append(pages, len(job.Pages))
	}
	slices.Sort(pages)
	if !slices.Equal(pages, []int{1, 1, 3}) {
		t.Errorf("the jobs are of %v pages", pages)
	}
}
