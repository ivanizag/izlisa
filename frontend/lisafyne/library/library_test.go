package library

import (
	"bytes"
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
	"github.com/ivanizag/izlisa/frontend/shared/bridge"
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
	l, err := Open("a [library]")
	must(t, err)
	t.Cleanup(func() { l.Close() })
	return l
}

func TestSetupsAreKept(t *testing.T) {
	l := open(t)
	s := l.NewSetup(izlisa.Model25)
	s.HardDisks = []string{"one", "two"}
	must(t, l.Put(s))
	other, err := l.Duplicate(s)
	must(t, err)
	if s.Name != "Lisa 2/5" || other.Name != "Lisa 2/5 2" || other.ID == s.ID {
		t.Errorf("they are %q and %q", s.Name, other.Name)
	}
	if _, err := Open(l.Folder()); err != ErrInUse {
		t.Errorf("a second one got %v", err)
	}
	must(t, l.Close())

	again, err := Open(l.Folder())
	must(t, err)
	defer again.Close()
	if got, ok := again.Setup(s.ID); !ok || !got.SameMachine(s) || got.Name != s.Name {
		t.Errorf("it has come back as %+v", got)
	}
	must(t, again.Remove(s))
	if _, ok := again.Setup(s.ID); ok || len(again.Setups()) != 1 {
		t.Error("it was not removed")
	}
}

func TestDisks(t *testing.T) {
	l := open(t)
	for _, name := range []string{"Disk 10", "Disk 9", "With spaces  in it"} {
		_, err := l.Create(name, 400)
		must(t, err)
	}
	hard, err := l.Create("ProFile", 5*1024)
	must(t, err)
	disks := l.Disks()
	if len(disks) != 4 || disks[0].Name() != "Disk 9" || disks[1].Name() != "Disk 10" {
		t.Fatalf("they are %v", disks)
	}
	if hard.IsDiskette || hard.Size() != "5 MB" || !disks[0].IsDiskette || disks[0].Size() != "400K" {
		t.Errorf("a hard disk of %v and a diskette of %v", hard.Size(), disks[0].Size())
	}

	s := l.NewSetup(izlisa.Model25)
	s.Diskette, s.NextDiskette, s.HardDisks = disks[0].ID(), disks[1].ID(), []string{hard.ID()}
	must(t, l.Put(s))
	renamed, err := l.Rename(hard, "Another")
	must(t, err)
	if renamed != "Another.dc42" {
		t.Errorf("it is %q now", renamed)
	}
	must(t, l.Delete(disks[0]))
	s, _ = l.Setup(s.ID)
	if s.HardDisks[0] != "Another.dc42" || s.Diskette != disks[1].ID() || s.NextDiskette != "" {
		t.Errorf("the Lisa has %+v", s)
	}

	hard, ok := l.Disk("Another.dc42")
	if !ok || len(l.Using(hard)) != 1 {
		t.Error("it is not known by its new name")
	}
	out := filepath.Join(t.TempDir(), "out.dc42")
	must(t, l.Copy(hard, out))
	added, err := l.Import([]string{out})
	must(t, err)
	if len(added) != 1 || added[0].SizeKb != hard.SizeKb {
		t.Errorf("it came back as %v", added)
	}
	if err := l.Copy(hard, hard.File); err == nil {
		t.Error("it was copied over itself")
	}
}

// TestSeveralOn needs the ROM of the activities, and their disk
func TestSeveralOn(t *testing.T) {
	l := open(t)
	cache := filepath.Join(sources, "..", "..", "..", "build", "cache")
	rom, err := os.ReadFile(filepath.Join(cache, "lisa_boot_rom_h.bin"))
	if err != nil {
		t.Skip("needs the ROM of the activities: ", err)
	}
	must(t, os.WriteFile(izlisa.DefaultRomFile, rom, 0o600))

	hard, err := l.Create("ProFile", 5*1024)
	must(t, err)
	diskette, err := l.Create("Diskette", 400)
	must(t, err)
	one := l.NewSetup(izlisa.Model25)
	one.HardDisks = []string{hard.ID()}
	must(t, l.Put(one))
	two := l.NewSetup(izlisa.Model25)
	two.Diskette = diskette.ID()
	must(t, l.Put(two))
	three, err := l.Duplicate(one)
	must(t, err)

	start := func(s Setup) {
		t.Helper()
		run, err := l.Start(s)
		must(t, err)
		m, err := run()
		must(t, err)
		l.Started(s, m)
	}
	start(one)
	start(two)
	if len(l.AllOn()) != 2 {
		t.Errorf("there are %v on", len(l.AllOn()))
	}
	if other, shares := l.SharesDisk(three); !shares || other.ID != one.ID {
		t.Error("it does not tell that they share a disk")
	}
	if _, err := l.Start(three); err == nil {
		t.Error("two are on with the same disk")
	}
	if err := l.Delete(hard); err == nil {
		t.Error("the disk of one that is on was deleted")
	}

	// A diskette put in is held as well, though the settings do not say it
	inserted, err := l.Create("Inserted", 400)
	must(t, err)
	must(t, l.On(one.ID).Insert(inserted.File))
	must(t, l.PutAside(one.ID))
	one, _ = l.Setup(one.ID)
	if l.On(one.ID) != nil || !l.IsAsleep(one) {
		t.Error("it was not left where it was")
	}
	if holder, held := l.Holder(inserted); !held || holder.ID != one.ID {
		t.Error("nobody has the diskette in its drive")
	}
	start(one)
	if !l.On(one.ID).WentOn() {
		t.Error("it did not go on: ", l.On(one.ID).StartNote())
	}
	must(t, l.Stop(one.ID))
	must(t, l.Stop(two.ID))
	if l.IsAsleep(one) || len(l.AllOn()) != 0 {
		t.Error("they are not off")
	}
	must(t, l.Delete(hard))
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
	write(bridge.PagePrefix+"_001.png", now.Add(-time.Hour))
	write(bridge.PagePrefix+"_002.png", now.Add(-time.Hour+time.Minute))
	if n, err := l.TakePages(); n != 2 || err != nil {
		t.Fatalf("%v pages, %v", n, err)
	}
	// Another run of the Lisa starts the names again, and one is being written
	write(bridge.PagePrefix+"_001.png", now.Add(-time.Minute))
	write(bridge.PagePrefix+"_002.png", now)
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

// turnOn has a Lisa on, at rest
func turnOn(t *testing.T, l *Library, s Setup) *Machine {
	t.Helper()
	run, err := l.Start(s)
	must(t, err)
	m, err := run()
	must(t, err)
	l.Started(s, m)
	return l.On(s.ID)
}

// newLisa has a hard disk of its own
func newLisa(t *testing.T, l *Library, name string) (Setup, Disk) {
	t.Helper()
	disk, err := l.Create(name, 5*1024)
	must(t, err)
	s := l.NewSetup(izlisa.Model25)
	s.HardDisks = []string{disk.ID()}
	must(t, l.Put(s))
	return s, disk
}

// A Lisa left where it was, and given then the disk of another
func TestChangedWhileAsleep(t *testing.T) {
	l := open(t)
	one, _ := newLisa(t, l, "One")
	two, _ := newLisa(t, l, "Two")
	turnOn(t, l, one)
	must(t, l.PutAside(one.ID))
	turnOn(t, l, two)

	one, _ = l.Setup(one.ID)
	was := one.HardDisks
	one.HardDisks = two.HardDisks
	must(t, l.Put(one))
	if !l.StartsAfresh(one) {
		t.Error("it does not tell that it starts afresh")
	}
	if _, err := l.Start(one); err == nil {
		t.Fatal("two are on with the same disk")
	}
	if back := one.AsLeft(); !slices.Equal(back.HardDisks, was) || !back.SameMachine(*one.Left) {
		t.Errorf("it had %v", back.HardDisks)
	}
	must(t, l.Stop(two.ID))
	if on := turnOn(t, l, one); on.WentOn() {
		t.Error("it went on with another disk")
	}
	must(t, l.Stop(one.ID))
}

// A Lisa does not start without a disk, and does not forget where it was
func TestMissingDisk(t *testing.T) {
	l := open(t)
	s, disk := newLisa(t, l, "One")
	turnOn(t, l, s)
	must(t, l.PutAside(s.ID))
	away := disk.File + ".away"
	must(t, os.Rename(disk.File, away))
	s, _ = l.Setup(s.ID)
	if _, err := l.Start(s); err == nil || !strings.Contains(err.Error(), disk.ID()) {
		t.Errorf("it started without its disk: %v", err)
	}
	must(t, os.Rename(away, disk.File))
	if !l.IsAsleep(s) || !turnOn(t, l, s).WentOn() {
		t.Error("it did not go on when the disk was back")
	}
	must(t, l.Stop(s.ID))
}

func TestCopyWhilePaused(t *testing.T) {
	l := open(t)
	s, disk := newLisa(t, l, "One")
	on := turnOn(t, l, s)
	copied := func() {
		t.Helper()
		must(t, l.Copy(disk, filepath.Join(t.TempDir(), "copy.dc42")))
	}
	copied()
	if on.IsSuspended() {
		t.Error("it is stopped after a copy")
	}
	must(t, on.Suspend())
	copied()
	if !on.IsSuspended() {
		t.Error("a copy set a paused Lisa running")
	}

	// What is put in the drive in a pause is saved too
	diskette, err := l.Create("Diskette", 400)
	must(t, err)
	must(t, on.Insert(diskette.File))
	must(t, l.PutAside(s.ID))
	s, _ = l.Setup(s.ID)
	if on = turnOn(t, l, s); on.Diskette() != diskette.File {
		t.Errorf("it has %q in the drive", on.Diskette())
	}
	must(t, l.Stop(s.ID))
}

// If its state can not be saved it is still there, and running
func TestCanNotSave(t *testing.T) {
	l := open(t)
	s, _ := newLisa(t, l, "One")
	on := turnOn(t, l, s)
	// A folder with something in it can not be replaced by a file
	inTheWay := filepath.Join(l.stateFile(s), "in")
	must(t, os.MkdirAll(inTheWay, 0o755))
	if err := l.PutAside(s.ID); err == nil {
		t.Fatal("it says that it was saved")
	}
	if l.On(s.ID) == nil || on.IsSuspended() {
		t.Error("it is not running any more")
	}
	must(t, os.RemoveAll(l.stateFile(s)))
	must(t, l.PutAside(s.ID))
}

// A Lisa goes on from the last checkpoint if the program ends badly
func TestCheckpoint(t *testing.T) {
	l := open(t)
	s, _ := newLisa(t, l, "One")
	on := turnOn(t, l, s)
	for until := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		save, err := l.Checkpoint(s.ID)
		must(t, err)
		done, err := save()
		must(t, err)
		if done {
			break
		} else if time.Now().After(until) {
			t.Fatal("it is always busy")
		}
	}
	if on.IsSuspended() {
		t.Error("it stopped")
	}
	folder := l.Folder()
	on.Discard()
	l.Close()
	l, err := Open(folder)
	must(t, err)
	defer l.Close()
	s, _ = l.Setup(s.ID)
	if !l.IsAsleep(s) || !turnOn(t, l, s).WentOn() {
		t.Error("it does not go on")
	}
	must(t, l.Finish())
	if s, _ = l.Setup(s.ID); !l.IsAsleep(s) || len(l.AllOn()) != 0 {
		t.Error("it was not left where it was at the end")
	}
}

func TestImportGoesOn(t *testing.T) {
	l := open(t)
	from := t.TempDir()
	bad, good := filepath.Join(from, "bad.dc42"), filepath.Join(from, "good.dc42")
	must(t, os.WriteFile(bad, []byte("no disk"), 0o600))
	must(t, izlisa.CreateDiskette(good))
	disks, err := l.Import([]string{bad, good})
	if len(disks) != 1 || disks[0].Name() != "good" {
		t.Errorf("came in %v", disks)
	}
	if err == nil || strings.Count(err.Error(), "bad.dc42") != 1 {
		t.Errorf("of the other it says: %v", err)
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

func TestRenameOnly(t *testing.T) {
	l := open(t)
	s := l.NewSetup(izlisa.Model25)
	must(t, l.Put(s))
	// What does not wait for a restart gets to the one that is on
	l.on[s.ID] = &Machine{Setup: s}
	s.Name, s.FullSpeed, s.RamKb = "Other", true, 2048
	must(t, l.Put(s))
	on := l.on[s.ID].Setup
	if on.Name != "Other" || !on.FullSpeed || on.RamKb == 2048 {
		t.Errorf("the one that is on has %+v", on)
	}
	delete(l.on, s.ID)
}

func TestDamagedFiles(t *testing.T) {
	l := open(t)
	disk, err := l.Create("Good", 400)
	must(t, err)
	must(t, os.WriteFile(filepath.Join(l.DisksFolder(), "Bad.dc42"), []byte("no disk"), 0o600))
	if bad := l.Damaged(); len(bad) != 1 || bad[0] != "Bad.dc42" {
		t.Errorf("the damaged ones are %v", bad)
	}
	archive := filepath.Join(t.TempDir(), "Cut.zip")
	must(t, os.WriteFile(archive, []byte("PK cut short"), 0o600))
	if _, err := l.Import([]string{archive}); err == nil || !strings.Contains(err.Error(), "damaged") {
		t.Errorf("a cut archive says %v", err)
	}
	// The names of the devices of Windows are no names for files there
	renamed, err := l.Rename(disk, "aux")
	must(t, err)
	if renamed != "_aux.dc42" {
		t.Errorf("it is called %q", renamed)
	}
}
