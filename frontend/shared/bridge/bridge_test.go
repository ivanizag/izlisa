package bridge

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ivanizag/izlisa"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func wait(t *testing.T, what string, seconds int, done func() bool) {
	t.Helper()
	until := time.Now().Add(time.Duration(seconds) * time.Second)
	for !done() {
		if time.Now().After(until) {
			t.Fatal("waited too long for ", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestDisks(t *testing.T) {
	folder := t.TempDir()
	first, err := CreateDisk(folder, "My/disk", 400)
	must(t, err)
	second, err := CreateDisk(folder, "My/disk", 10*1024)
	must(t, err)
	if first != "My-disk.dc42" || second != "My-disk 2.dc42" {
		t.Errorf("they are %v and %v", first, second)
	}
	for name, want := range map[string]Disk{first: {IsDiskette: true, SizeKb: 400}, second: {SizeKb: 9728}} {
		disk, err := ReadDisk(filepath.Join(folder, name))
		must(t, err)
		if *disk != want {
			t.Errorf("%v is %v", name, *disk)
		}
	}

	renamed, err := RenameDisk(filepath.Join(folder, second), "Other")
	must(t, err)
	if renamed != "Other.dc42" {
		t.Errorf("it is %v now", renamed)
	}
}

func TestImport(t *testing.T) {
	from, folder := t.TempDir(), t.TempDir()
	must(t, izlisa.CreateDiskette(filepath.Join(from, "a.dc42")))
	diskette, err := os.ReadFile(filepath.Join(from, "a.dc42"))
	must(t, err)

	archive := filepath.Join(from, "disks.zip")
	file, err := os.Create(archive)
	must(t, err)
	z := zip.NewWriter(file)
	for name, data := range map[string][]byte{
		"../../one.DC42": diskette, "in/two.dc42": diskette, "readme.txt": []byte("hello"),
		"bad.dsk": []byte("no disk"), "__MACOSX/in/two.dc42": diskette,
	} {
		w, err := z.Create(name)
		must(t, err)
		w.Write(data)
	}
	must(t, z.Close())
	must(t, file.Close())

	names, err := ImportDisks(archive, folder)
	must(t, err)
	if len(lines(names)) != 2 {
		t.Errorf("out of the archive came %q", names)
	}
	entries, _ := os.ReadDir(folder)
	if len(entries) != 2 {
		t.Errorf("there is %v in the folder", entries)
	}

	name, err := ImportDisks(filepath.Join(from, "a.dc42"), folder)
	must(t, err)
	if name != "a.dc42" {
		t.Errorf("it came as %q", name)
	}
	bad := filepath.Join(from, "bad.txt")
	must(t, os.WriteFile(bad, []byte("hello"), 0o600))
	if _, err := ImportDisks(bad, folder); err == nil {
		t.Error("a text came in as a disk")
	}
}

func TestCatalogue(t *testing.T) {
	text, err := Catalogue()
	must(t, err)
	var list []software
	must(t, json.Unmarshal([]byte(text), &list))

	names, disks := map[string]bool{}, map[string]bool{}
	for _, s := range catalogue {
		if names[s.Name] {
			t.Errorf("there are two %v", s.Name)
		}
		names[s.Name] = true
		for _, disk := range s.Disks {
			if disks[disk] || fileNameFor(disk) != disk {
				t.Errorf("%v is no name for a disk", disk)
			}
			disks[disk] = true
		}
		count := 0
		for _, r := range s.files {
			count += max(1, len(r.images))
			if len(r.sha256) != 64 {
				t.Errorf("%v has no digest", r.url)
			}
		}
		if count != len(s.Disks) {
			t.Errorf("%v: %v files for %v disks", s.Name, count, len(s.Disks))
		}
		page := filepath.Join("..", "..", "..", "doc", "activities", s.Activity+".md")
		if _, err := os.Stat(page); err != nil {
			t.Error(err)
		}
	}
	if !names[ReadyOffice] || !names[OfficeDiskettes] || !disks[OfficeInstaller] {
		t.Error("what the application offers to begin with is not there")
	}
}

func TestSetup(t *testing.T) {
	folder := t.TempDir()
	hard, err := CreateDisk(folder, "hard", 5*1024)
	must(t, err)
	hard = filepath.Join(folder, hard)
	for _, model := range []string{"2/5", "2/10", "xl"} {
		s := NewSetup()
		s.Model = model
		s.HardDisks = hard
		config, err := s.configuration()
		must(t, err)
		if at := config.Profile + config.Widget; at != hard {
			t.Errorf("the hard disk of the %v is %q", model, at)
		}
	}
	if CheckSerial("00100168") != nil || CheckSerial("") != nil || CheckSerial("9x") == nil {
		t.Error("the serial numbers are not checked")
	}
	if len(lines(Keyboards())) < 10 {
		t.Errorf("the keyboards are %q", Keyboards())
	}
}

/*
TestOfficeSystem goes through a session: the desktop comes, the pointer goes
where it is put, the lights blink, the keys are there, and it shuts down by its
power switch.
*/
func TestOfficeSystem(t *testing.T) {
	folder := t.TempDir()
	must(t, SetUp(folder, "Europe/Madrid"))
	t.Chdir(folder)
	profile := cached(t, folder, "profile-office.dc42")
	cached(t, folder, izlisa.DefaultRomFile)

	s := NewSetup()
	s.HardDisks = profile
	s.StateFile = filepath.Join(folder, "state.bin")
	m, err := s.Start()
	must(t, err)
	defer m.Stop()
	m.SetFullSpeed(true)
	if !m.Uses(profile) || m.Diskette() != "" || m.Width() != 720 || m.PixelHeight() != 1.5 {
		t.Error("it is not the Lisa it was told to be")
	}

	// It is there once the disk has been used and left for a while, with the
	// keys being read
	var used time.Time
	wait(t, "the desktop", 60, func() bool {
		if m.HardDiskLightOf(profile + ".other") {
			t.Fatal("a disk that is not there is in use")
		}
		if m.HardDiskLightOf(profile) {
			used = time.Now()
		}
		return m.lisaOS() && !used.IsZero() && time.Since(used) > 2*time.Second
	})
	m.SetFullSpeed(false)

	for _, p := range [][2]int{{10, 10}, {700, 350}, {333, 111}} {
		start := time.Now()
		m.Point(p[0], p[1])
		wait(t, "the pointer", 5, func() bool { return m.PointerX() == p[0] && m.PointerY() == p[1] })
		t.Logf("to %v in %v", p, time.Since(start))
	}
	if !m.IsPlaced() {
		t.Error("the pointer can't be placed")
	}

	// The application is ended in the background, and goes on in another run
	start := time.Now()
	must(t, m.Suspend())
	t.Logf("suspended in %v", time.Since(start))
	left := make([]byte, len(m.pixels))
	m.ReadScreen(left)
	must(t, m.PutAside())
	start = time.Now()
	again, err := s.Start()
	must(t, err)
	t.Logf("went on in %v", time.Since(start))
	if !again.WentOn() || again.StartNote() != "" {
		t.Fatalf("it did not go on: %q", again.StartNote())
	}
	must(t, again.Suspend())
	screen := make([]byte, len(again.pixels))
	again.ReadScreen(screen)
	// It has run for a moment
	changed := 0
	for i := range left {
		if left[i] != screen[i] {
			changed++
		}
	}
	t.Logf("%v of %v changed", changed, len(left))
	if changed > len(left)/100 || again.PointerX() != 333 || again.PointerY() != 111 {
		t.Error("the screen is not the one it was left with")
	}
	m = again
	m.Resume()
	m.PutKey("A", true)
	m.PutKey("A", false)
	if left := m.Paste("ab☃"); left != "☃" {
		t.Errorf("left out %q", left)
	}
	wait(t, "the paste", 10, func() bool { return m.PasteLeft() == 0 })

	m.ShutDown()
	wait(t, "it to switch off", 60, m.SwitchedOff)
	if !m.lisa.IsPoweredOff() {
		t.Error("it had to be cut off")
	}
	must(t, m.Stop())
	must(t, m.Stop())
	if _, err := os.Stat(s.StateFile); err == nil {
		t.Error("its state is there once it is off")
	}
	m.Point(1, 1)
}

func (m *Machine) lisaOS() bool {
	is := false
	m.do(func() { _, is = m.lisa.KeysWaiting() })
	return is
}

// home has moved the working directory, so the cache is found from the
// folder of the sources
var sources, _ = os.Getwd()

func cached(t *testing.T, folder string, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(sources, "..", "..", "..", "build", "cache", name))
	if err != nil {
		t.Skip("needs a file of the activities: ", err)
	}
	filename := filepath.Join(folder, name)
	must(t, os.WriteFile(filename, data, 0o600))
	return filename
}

func TestDownload(t *testing.T) {
	if os.Getenv("IZLISA_DOWNLOADS") == "" {
		t.Skip("this downloads all there is in the catalogue")
	}
	home = t.TempDir()
	for _, s := range catalogue {
		t.Run(s.Name, func(t *testing.T) {
			folder := t.TempDir()
			names, err := DownloadSoftware(s.Name, folder)
			must(t, err)
			if got := len(lines(names)); got != len(s.Disks) {
				t.Errorf("%v disks: %q", got, names)
			}
			for i, name := range lines(names) {
				disk, err := ReadDisk(filepath.Join(folder, name))
				must(t, err)
				if !strings.HasPrefix(name, s.Disks[i]) || disk.IsDiskette != s.IsDiskette ||
					disk.IsMac != s.IsMac || disk.SizeKb != s.SizeKb {
					t.Errorf("%v is %v", name, *disk)
				}
			}
			if kb := DownloadedKb(); kb < s.DownloadKb*95/100 || kb > s.DownloadKb*105/100 {
				t.Errorf("it is a download of %v Kb", kb)
			}
		})
	}
}

// A startup disk that is not there is forgotten, and one that is, kept
func TestMissingStartup(t *testing.T) {
	folder := t.TempDir()
	disks := []string{}
	for _, name := range []string{"a", "b", "c"} {
		disk, err := CreateDisk(folder, name, 5*1024)
		must(t, err)
		disks = append(disks, filepath.Join(folder, disk))
	}
	for _, test := range []struct {
		device, disks int
		isKept        bool
	}{
		{0, 1, true}, {1, 1, true}, {15, 1, true},
		{3, 1, false}, {3, 2, true}, {4, 2, false}, {4, 3, true}, {5, 3, false}, {7, 3, false},
	} {
		s := NewSetup()
		s.HardDisks = strings.Join(disks[:test.disks], "\n")
		s.PramFile = filepath.Join(folder, "pram.bin")
		pram := make([]byte, 80)
		pram[16+4] = byte(test.device << 4)
		must(t, os.WriteFile(s.PramFile, pram, 0o600))
		config, err := s.configuration()
		must(t, err)
		must(t, forgetMissingStartup(config))
		if _, err := os.Stat(s.PramFile); (err == nil) != test.isKept {
			t.Errorf("starting from %v with %v disks: kept is %v", test.device, test.disks, err == nil)
		}
	}
}

func TestDiskContents(t *testing.T) {
	folder := t.TempDir()
	blank, err := CreateDisk(folder, "blank", 400)
	must(t, err)
	if _, err := DiskContents(filepath.Join(folder, blank)); err == nil {
		t.Error("a blank disk has contents")
	}
	text, err := DiskContents(cached(t, folder, "profile-office.dc42"))
	must(t, err)
	for _, part := range []string{`"name":"Disk"`, `"Clock"`, `"Calculator"`, `"free":`} {
		if !strings.Contains(text, part) {
			t.Errorf("%v is not in %.300v", part, text)
		}
	}
}

func TestParameterMemory(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "pram.bin")
	expect := func(part string) {
		t.Helper()
		text, err := ParameterMemory(filename)
		must(t, err)
		if !strings.Contains(text, part) {
			t.Errorf("%v is not in %v", part, text)
		}
	}
	expect(`"State":"blank","Settings":[],"Devices":[]`)

	pram := bytes.Repeat([]byte{0xff}, 80)
	must(t, os.WriteFile(filename, pram, 0644))
	expect(`"State":"blank"`)

	// Version 4, starting from the ProFile, and then the checksum
	pm := pram[16:]
	copy(pm, []byte{0, 4, 0, 0, 0x28})
	must(t, os.WriteFile(filename, pram, 0644))
	expect(`"State":"ignored"`)
	sum := uint16(0)
	for i := 0; i < 62; i += 2 {
		sum += uint16(pm[i])<<8 | uint16(pm[i+1])
		sum = sum<<1 | sum>>15
	}
	pm[62], pm[63] = byte(-sum>>8), byte(-sum)
	must(t, os.WriteFile(filename, pram, 0644))
	expect(`"State":"valid"`)
	expect(`{"Name":"Start up from","Value":"2, the ProFile`)
	expect(`{"Name":"Contrast","Value":"8,`)
}

func TestForgetDamagedPram(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "pram.bin")
	must(t, forgetDamagedPram(filename))
	must(t, os.WriteFile(filename, make([]byte, pramSize), 0644))
	must(t, forgetDamagedPram(filename))
	if _, err := os.Stat(filename); err != nil {
		t.Error("a good one is gone")
	}
	must(t, os.WriteFile(filename, nil, 0644))
	must(t, forgetDamagedPram(filename))
	if _, err := os.Stat(filename); err == nil {
		t.Error("a damaged one is still there")
	}
}

// TestMacWorks starts it with its System after it, and nobody there, and goes on
// in another run before the System is in
func TestMacWorks(t *testing.T) {
	folder := t.TempDir()
	must(t, SetUp(folder, "Europe/Madrid"))
	t.Chdir(folder)
	s := NewSetup()
	s.Model = izlisa.ModelXL
	s.Diskette = cached(t, folder, "MacWorksXL_3.0_May1985.dc42")
	s.NextDiskette = cached(t, folder, "MacWorksXL_Sys_Disk.dc42")
	cached(t, folder, izlisa.DefaultRomFile3A)
	s.PramFile = filepath.Join(folder, "pram.bin")
	s.StateFile = filepath.Join(folder, "state.bin")
	m, err := s.Start()
	must(t, err)
	if m.Diskette() != s.Diskette || !m.Uses(s.NextDiskette) {
		t.Error("the diskettes are not the ones it was given")
	}
	must(t, m.PutAside())
	m, err = s.Start()
	must(t, err)
	defer m.Stop()
	if !m.WentOn() {
		t.Fatal(m.StartNote())
	}
	m.SetFullSpeed(true)
	m.Resume()
	for end := time.Now().Add(20 * time.Second); m.Diskette() != s.NextDiskette; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("the System is not in, but %q", m.Diskette())
		}
	}
}

// A download that is cancelled, or that gets nothing, ends and leaves nothing
func TestCancelDownload(t *testing.T) {
	home = t.TempDir()
	arrived := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("a bit"))
		w.(http.Flusher).Flush()
		arrived <- struct{}{}
		<-r.Context().Done()
	}))
	defer server.Close()
	cancel, ended := cancelled(), make(chan error)
	go func() {
		_, err := fetch(server.URL, "", cancel)
		ended <- err
	}()
	<-arrived
	CancelDownloads()
	select {
	case err := <-ended:
		if !errors.Is(err, ErrCancelled) {
			t.Error(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("it goes on")
	}
	if left, _ := os.ReadDir(home); len(left) != 0 {
		t.Errorf("it left %v", left)
	}
}

// The next diskette is held only until it goes in and out
func TestUsesNextDiskette(t *testing.T) {
	folder := t.TempDir()
	home = folder
	t.Chdir(folder)
	cached(t, folder, izlisa.DefaultRomFile)
	var files []string
	for _, name := range []string{"a", "b", "c"} {
		disk, err := CreateDisk(folder, name, 400)
		must(t, err)
		files = append(files, filepath.Join(folder, disk))
	}
	s := NewSetup()
	s.Diskette, s.NextDiskette = files[0], files[1]
	m, err := s.Start()
	must(t, err)
	defer m.Stop()
	if !m.Uses(files[0]) || !m.Uses(files[1]) || m.Uses(files[2]) || m.Uses("") {
		t.Error("it does not have the two it was given")
	}
}

// At full speed the clock of the Lisa is that of its user while a key is down
func TestFullSpeedHandled(t *testing.T) {
	folder := t.TempDir()
	home = folder
	t.Chdir(folder)
	cached(t, folder, izlisa.DefaultRomFile)
	m, err := NewSetup().Start()
	must(t, err)
	defer m.Stop()
	hurries := func() bool {
		m.mutex.Lock()
		defer m.mutex.Unlock()
		return m.hurries() && !m.lisa.TestingMemory()
	}
	m.SetFullSpeed(true)
	wait(t, "the full speed", 20, hurries)
	m.Button(true)
	if hurries() {
		t.Error("it hurries with the button down")
	}
	m.Button(false)
	wait(t, "the full speed again", 5, hurries)
}

// The power switch pressed while the Lisa starts, when nobody listens to it yet:
// in the boot ROM, and as the system loads
func TestShutDownWhileStarting(t *testing.T) {
	folder := t.TempDir()
	must(t, SetUp(folder, "Europe/Madrid"))
	t.Chdir(folder)
	cached(t, folder, izlisa.DefaultRomFile)
	for _, frames := range []int{100, 1700} {
		s := NewSetup()
		s.HardDisks = cached(t, folder, "profile-office.dc42")
		m, err := s.Start()
		must(t, err)
		m.do(func() {
			for range frames {
				m.frame()
			}
		})
		m.ShutDown()
		wait(t, "it to switch off", 60, m.SwitchedOff)
		if !m.lisa.IsPoweredOff() {
			t.Errorf("told after %v frames, it had to be cut off", frames)
		}
		must(t, m.Stop())
	}
}
