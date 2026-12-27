package bridge

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

/*
The software there is to download: the disks of the activities of the
documentation, from where the activities send their readers, each checked with
its SHA-256. Nothing of it is distributed with the application.
*/

// bitsavers are the places the files of Bitsavers are fetched from, the first
// that answers wins
var bitsavers = []string{
	"https://bitsavers.org/bits/Apple/Lisa/",
	"https://bitsavers.mirrorservice.org/bits/Apple/Lisa/",
}

const (
	bitsaversPage = "https://bitsavers.org/bits/Apple/Lisa/"
	cpmRelease    = "https://github.com/ivanizag/cpm68kmac/releases/"
	ehBasic       = "https://github.com/ivanizag/EhBasicLisa/releases/"

	// downloadStall is how long nothing may come before it is given up
	downloadStall = 30 * time.Second
	downloadLimit = 100 * 1024 * 1024
)

// software is one thing to download, on one or more disks
type software struct {
	// Name is what it is called, and what it is known by
	Name  string `json:"name"`
	Group string `json:"group"`
	About string `json:"about"`

	// Disks are the names its disks get. They are names of files as well,
	// with nothing in them a file can not have
	Disks []string `json:"disks"`

	// IsDiskette, IsMac and SizeKb are of the disks, as in Disk
	IsDiskette bool `json:"isDiskette"`
	IsMac      bool `json:"isMac"`
	SizeKb     int  `json:"sizeKb"`

	// Activity is its page of the documentation, with no extension
	Activity string `json:"activity"`

	// Source is where it comes from, and SourceURL its page there
	Source    string `json:"source"`
	SourceURL string `json:"sourceUrl"`

	// DownloadKb is the size of its files
	DownloadKb int `json:"downloadKb"`

	files []remote
}

// remote is a file to download: a whole URL, or a path in Bitsavers
type remote struct {
	url    string
	sha256 string

	// images are the files to take out of an archive, by the start of their
	// names, in the order of the disks
	images []string
}

const (
	groupOffice      = "The Office System"
	groupProgramming = "Programming"
	groupMac         = "The Macintosh XL"
	groupOthers      = "Other systems"
	groupMachine     = "The machine"
)

// diskettes is a thing that comes on several diskettes of 400K of Bitsavers
func diskettes(group string, name string, about string, activity string, folder string, files ...remote) software {
	s := software{
		Name: name, Group: group, About: about, Activity: activity,
		IsDiskette: true, SizeKb: 400, DownloadKb: 410 * len(files),
		Source: "Bitsavers", SourceURL: bitsaversPage + folder,
	}
	for i, file := range files {
		file.url = folder + file.url
		s.files = append(s.files, file)
		disk := name
		if len(files) > 1 {
			disk = fmt.Sprintf("%v %v", name, i+1)
		}
		s.Disks = append(s.Disks, disk)
	}
	return s
}

func file(name string, sha256 string) remote {
	return remote{url: name, sha256: sha256}
}

// ReadyOffice is the name of the hard disk that starts with no more to do, and
// OfficeDiskettes that of the diskettes of the system, whose first is
// OfficeInstaller. MacWorks is for the Macintosh XL, on a diskette and its
// System on another
const (
	ReadyOffice     = "Office System with EhBASIC"
	OfficeDiskettes = "Office System 3.1 and its tools"
	OfficeInstaller = "Office System 1"
	MacWorks        = "MacWorks XL"
)

var catalogue = []software{
	{
		Name: ReadyOffice, Group: groupOffice, Activity: "ehbasic",
		About: "A hard disk with the Office System 3.1 installed, ready to start, and Lee Davison's EhBASIC on it",
		Disks: []string{ReadyOffice}, SizeKb: 9728,
		Source: "The release of EhBasicLisa", SourceURL: ehBasic + "tag/v1.0", DownloadKb: 10108,
		files: []remote{file(ehBasic+"download/v1.0/EhBASIC.image",
			"406ec8dc06d3b2984090ef6a9bfade9b213e9ffd11fdee2763e05107688601dd")},
	},
	{
		Name: OfficeDiskettes, Group: groupOffice, Activity: "installing",
		About: "The five diskettes that install the system, the seven tools, from LisaWrite to LisaTerminal, and LisaGuide, that teaches the Lisa",
		Disks: []string{
			OfficeInstaller, "Office System 2", "Office System 3", "Office System 4", "Office System 5",
			"LisaCalc", "LisaDraw", "LisaGraph", "LisaList", "LisaProject",
			"LisaWrite 1", "LisaWrite 2", "LisaTerminal", "LisaGuide",
		},
		IsDiskette: true, SizeKb: 400,
		Source: "Bitsavers", SourceURL: bitsaversPage + "office_3.x/", DownloadKb: 62069,
		files: []remote{{
			url:    "office_3.x/Lisa_Office_System_3.1.7z",
			sha256: "0c446952ead54bb65d601ae5ba086db0919a46afb4f9bd5a32dd80487c517702",
			images: []string{
				"682-0096-B", "682-0097-B_Office_System_3.1_2", "682-0097-B_Office_System_3.1_3",
				"682-0099-B", "682-0100-B", "682-0088-A", "682-0089-A", "682-0090-A", "682-0091-A",
				"682-0092-B", "682-0093-B", "682-0094-A", "682-0095-A", "682-0102-A",
			},
		}},
	},

	diskettes(groupProgramming, "Pascal Workshop 3.0", "Apple's development system: an editor, Pascal and an assembler",
		"workshop", "workshop_3.0/",
		file("688-0036_Pascal_Workshop_3.0_1.dc42", "e6ed166c82e7c1ab1ed77b31dd01ead7d74afcfada5582e313dd1e0ef6af6128"),
		file("688-0037_Pascal_Workshop_3.0_2.dc42", "6c63ac47e4b6138cd0289dff6ff13f58e110a02082da15a2e67bfab8143352b4"),
		file("688-0038_Pascal_Workshop_3.0_3.dc42", "6cf5ac79f0d9a69bf5d01df79b8c39d3b641dd5cb8094369da665279bfb73d83"),
		file("688-0039_Pascal_Workshop_3.0_4.dc42", "71de642aa0035fa8f4c9376546df6800acfa2e297efebc3ed7d31e3d9db19b77"),
		file("688-0040_Pascal_Workshop_3.0_5.dc42", "f1e01497d8485fe6f637afb19a5605fd64401e0f10adf03af31c30085c6c0019"),
		file("688-0041_Pascal_Workshop_3.0_6.dc42", "f5bd8f18c8e60c9db0088ca1e919b0f9969eaff35a30ae9049a17ef5a2e23544")),
	diskettes(groupProgramming, "BASIC-Plus 2.0", "The BASIC of the Lisa, in a Workshop of its own",
		"basic", "basic-plus_2.0/",
		file("basic_plus_1.dc42", "8606186c3268e95131f351ff16efbc13f88e38a3333cf307e75f13a7f67369ef"),
		file("basic_plus_2.dc42", "29a6e96a911bacf5ed3654e64523abe9879e88bcc7b71c34fe07f3b19c6a4aef"),
		file("basic_plus_3.dc42", "f8d495da659ae43d32f853fac395676bdfdb8a164700bac05fd973e16dbcf315"),
		file("basic_plus_4.dc42", "1a4d378bd255b91c0d2f22cb56dd74f70110cce716eef63bc99a2aa75cbd40f1")),
	{
		Name: "EhBASIC", Group: groupProgramming, Activity: "ehbasic",
		About: "Lee Davison's BASIC as a tool, to install on a Lisa with the Office System",
		Disks: []string{"EhBASIC"}, IsDiskette: true, SizeKb: 400,
		Source: "The release of EhBasicLisa", SourceURL: ehBasic + "tag/v1.0", DownloadKb: 410,
		files: []remote{file(ehBasic+"download/v1.0/EhBASIC.dc42",
			"1c87085e23c819667e1dbf85662ce0881b13b9c6bd0c947e7aaad1b782d087d7")},
	},

	{
		Name: "CP/M-68K", Group: groupOthers, Activity: "cpm",
		About: "Digital Research's CP/M for the 68000. The diskette starts by itself",
		Disks: []string{"CP-M 68K"}, IsDiskette: true, SizeKb: 400,
		Source: "The release of cpm68kmac", SourceURL: cpmRelease + "tag/v1.2", DownloadKb: 410,
		files: []remote{file(cpmRelease+"download/v1.2/cpm68klisa_floppy.dc42",
			"db30bd71747d4c3295caf395f9803a1421c4eaa7e9ef491ca673421702f36269")},
	},
	{
		Name: "Software for CP/M-68K", Group: groupOthers, Activity: "cpm-zork",
		About: "A hard disk with WordStar, a C compiler, Zork I and more, for the diskette of CP/M-68K",
		Disks: []string{"CP-M 68K software"}, SizeKb: 9728,
		Source: "The release of cpm68kmac", SourceURL: cpmRelease + "tag/v1.2", DownloadKb: 10108,
		files: []remote{file(cpmRelease+"download/v1.2/cpm68klisa_software.image",
			"bb1b5a197dade632f0eaa6bd6b5b10a35698d0dd26788fd0181cda4ec628de05")},
	},
	diskettes(groupOthers, "Xenix 3.0", "Microsoft's Unix, to install on a hard disk. Start with the first",
		"xenix", "xenix_3.0_rel1.0/Xenix_3.0_rel_1_%2340067/",
		file("boot.dc42", "302241881ec4e64ebfc4d6f23a557cbabd570d672ac095ddb896ca1c538c7fb6"),
		file("disk01.dc42", "4a27a0d731d63c148403d6f42b33cee6d0d953ce5bf2789f753258d2ecc90c57"),
		file("disk02.dc42", "128c74e0f255afbf53b6d762edc6c1ce7c9af2b22f151ce69ce1a07e20ee547e"),
		file("disk03.dc42", "a14c96fc24cfce35e60d6afab2547a9700403a96f58a0635eb141390f4c701c7"),
		file("disk04.dc42", "d0a614c51ca57b239318bf6c3941b86974fe908253cad583facf1375c240139d"),
		file("disk05.dc42", "29384aae23ae0d82651c6e4923b47de113fb1143678d90e7ed721648224fc599"),
		file("disk06.dc42", "7932e53bfdafbd26c780cf4a748ada267c4ab63ab18f4e8e56bffcbff95e3a7e"),
		file("disk07.dc42", "53020eae39ed1b8d586aad357e5b363707f6236f00e482b6a680959ec82003c7")),
	forMac(diskettes(groupMac, MacWorks, "What makes a Macintosh of the Macintosh XL. Its System diskette goes in after it",
		"macintosh-xl", "macworks_xl/",
		file("MacWorksXL_3.0_May1985.dc42", "9634e6a5f681a426708cf03df3f2c47c17c179fbe38d6228dab0d5f62c57f992"),
		file("MacWorksXL_Sys_Disk.dc42", "ae226187107e7f6d66d5d7e1f4e58d8fba71660d82048311c5f2d18802eb8c50"))),
	forMac(software{
		Name: "MacPaint 1.5", Group: groupMac, Activity: "macpaint",
		About: "For the Macintosh XL, with MacWorks",
		Disks: []string{"MacPaint 1.5"}, IsDiskette: true, SizeKb: 400,
		Source: "The Internet Archive", SourceURL: "https://archive.org/details/mac_Paint_2", DownloadKb: 400,
		files: []remote{file("https://archive.org/download/mac_Paint_2/Paint_2.dsk",
			"735b0f5c557937f7177ef64b94d85b702074ef59d71f67c6a0c95c099d99e483")},
	}),

	diskettes(groupMachine, "LisaTest 3.0", "Apple's diagnostics, that test every board. The diskette starts by itself",
		"lisatest", "diagnostics/",
		file("077-0140_lisa2_sys_dia_3.0.dc42", "62b92b5f0a0114a3dcbccdeb958a4c9f2dd0ee8786583de337b539a269c0db3c")),
}

// forMac is a thing for the Macintosh XL, whose disks say what they are
func forMac(s software) software {
	s.IsMac = true
	if len(s.Disks) == 2 {
		s.Disks = []string{s.Name, s.Name + " System"}
	}
	return s
}

// DownloadPrefix is what the names of the files half downloaded start with, in
// the folder given to SetUp: one that ended in the middle leaves them there
const DownloadPrefix = "download"

// Catalogue is the software there is to download, as a list in JSON of what is
// in software
func Catalogue() (string, error) {
	list, err := json.Marshal(catalogue)
	return string(list), err
}

// What is being downloaded, for DownloadedKb
var downloaded atomic.Int64

// ErrCancelled is what a download cut by CancelDownloads fails with
var ErrCancelled = errors.New("the download was cancelled")

// cancelling is closed, and made again, by CancelDownloads
var (
	cancelMutex sync.Mutex
	cancelling  = make(chan struct{})
)

// CancelDownloads stops what is being downloaded, which fails
func CancelDownloads() {
	cancelMutex.Lock()
	defer cancelMutex.Unlock()
	close(cancelling)
	cancelling = make(chan struct{})
}

func cancelled() <-chan struct{} {
	cancelMutex.Lock()
	defer cancelMutex.Unlock()
	return cancelling
}

// DownloadedKb is how much there is of the software being downloaded
func DownloadedKb() int {
	return int(downloaded.Load() / 1024)
}

/*
DownloadSoftware fetches something of the catalogue, by its name, leaves its
disks in a folder and returns the names of their files, one to a line. It is
all of it or nothing.
*/
func DownloadSoftware(name string, folder string) (string, error) {
	downloaded.Store(0)
	cancel := cancelled()
	for _, s := range catalogue {
		if s.Name == name {
			names, err := s.download(folder, cancel)
			if err != nil {
				for _, name := range names {
					os.Remove(path.Join(folder, name))
				}
				return "", err
			}
			return strings.Join(names, "\n"), nil
		}
	}
	return "", fmt.Errorf("there is no %v to download", name)
}

func (s *software) download(folder string, cancel <-chan struct{}) ([]string, error) {
	var names []string
	for _, r := range s.files {
		filename, err := r.fetch(cancel)
		if err != nil {
			return names, err
		}
		if len(r.images) == 0 {
			var content *os.File
			if content, err = os.Open(filename); err == nil {
				var name string
				name, err = addImage(folder, s.Disks[len(names)]+path.Ext(r.url), content)
				content.Close()
				if err == nil {
					names = append(names, name)
				}
			}
		} else {
			var some []string
			some, err = r.extract(filename, folder, s.Disks)
			names = append(names, some...)
		}
		os.Remove(filename)
		if err != nil {
			return names, err
		}
	}
	return names, nil
}

// extract takes the disks out of an archive, and gives them their names. They
// come as they are in it, which is not the order of the disks.
func (r *remote) extract(filename string, folder string, disks []string) ([]string, error) {
	found := make([]string, len(r.images))
	_, err := eachFile(filename, func(name string, open func() (io.ReadCloser, error)) error {
		if !isImageName(name) {
			return nil
		}
		for i, image := range r.images {
			if found[i] != "" || !strings.HasPrefix(path.Base(name), image) {
				continue
			}
			content, err := open()
			if err != nil {
				return err
			}
			defer content.Close()
			found[i], err = addImage(folder, disks[i]+path.Ext(name), content)
			return err
		}
		return nil
	})
	var names []string
	for i, name := range found {
		if name != "" {
			names = append(names, name)
		} else if err == nil {
			err = fmt.Errorf("%v is not in the archive", disks[i])
		}
	}
	return names, err
}

// fetch downloads a file into a temporary one, and checks it
func (r *remote) fetch(cancel <-chan struct{}) (string, error) {
	urls := []string{r.url}
	if !strings.Contains(r.url, "://") {
		urls = nil
		for _, place := range bitsavers {
			urls = append(urls, place+r.url)
		}
	}
	var err error
	for _, url := range urls {
		before := downloaded.Load()
		var filename string
		if filename, err = fetch(url, r.sha256, cancel); err == nil || errors.Is(err, ErrCancelled) {
			return filename, err
		}
		downloaded.Store(before)
	}
	return "", err
}

// fetch gives up when it is cancelled, or when nothing comes for a while: how
// long it all takes depends on the line
func fetch(address string, sum string, cancel <-chan struct{}) (string, error) {
	ctx, giveUp := context.WithCancelCause(context.Background())
	defer giveUp(nil)
	stall := time.AfterFunc(downloadStall, func() {
		giveUp(fmt.Errorf("%v does not answer", hostOf(address)))
	})
	defer stall.Stop()
	go func() {
		select {
		case <-cancel:
			giveUp(ErrCancelled)
		case <-ctx.Done():
		}
	}()
	// why is the reason it was given up for, if it was
	why := func(err error) error {
		if err != nil && ctx.Err() != nil {
			return context.Cause(ctx)
		}
		return err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", err
	}
	response, err := http.DefaultClient.Do(request)
	if err = why(err); err != nil {
		// It says the address first, which says nothing to who reads it
		var failed *url.Error
		if errors.As(err, &failed) {
			return "", fmt.Errorf("the site %v can not be reached. Is the computer connected to the Internet? (%w)", hostOf(address), failed.Err)
		}
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the site %v answered %v for %v", hostOf(address), response.Status, address)
	}

	file, err := os.CreateTemp(home, DownloadPrefix+"*")
	if err != nil {
		return "", err
	}
	digest := sha256.New()
	_, err = io.Copy(io.MultiWriter(file, digest, counter{stall}), io.LimitReader(response.Body, downloadLimit))
	err = why(err)
	if closed := file.Close(); err == nil {
		err = closed
	}
	if err == nil && hex.EncodeToString(digest.Sum(nil)) != sum {
		err = fmt.Errorf("what came from %v is not what was expected", address)
	}
	if err != nil {
		os.Remove(file.Name())
		return "", err
	}
	return file.Name(), nil
}

func hostOf(address string) string {
	if parsed, err := url.Parse(address); err == nil {
		return parsed.Host
	}
	return address
}

// counter counts what is downloaded, and puts off giving it up
type counter struct{ stall *time.Timer }

func (c counter) Write(data []byte) (int, error) {
	c.stall.Reset(downloadStall)
	downloaded.Add(int64(len(data)))
	return len(data), nil
}
