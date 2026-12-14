package activities

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/operator"
)

// CP/M-68K for the Lisa 2, from the v1.2 release of cpm68kmac: its boot
// diskette and its software disk, a ProFile, with their SHA-256
const (
	cpmRelease = "https://github.com/ivanizag/cpm68kmac/releases/download/v1.2/"

	cpmDisketteURL    = cpmRelease + "cpm68klisa_floppy.dc42"
	cpmDisketteSHA256 = "db30bd71747d4c3295caf395f9803a1421c4eaa7e9ef491ca673421702f36269"
	cpmSoftwareURL    = cpmRelease + "cpm68klisa_software.image"
	cpmSoftwareSHA256 = "bb1b5a197dade632f0eaa6bd6b5b10a35698d0dd26788fd0181cda4ec628de05"
)

// cpmDiskette is a copy, for one machine, of the boot diskette of CP/M-68K
func cpmDiskette(t *testing.T) string {
	t.Helper()
	return copyOf(t, fetch(t, cpmDisketteURL, cpmDisketteSHA256))
}

// cpmSoftware is a copy, for one machine, of the software disk of CP/M-68K,
// a 10 MB ProFile
func cpmSoftware(t *testing.T) string {
	t.Helper()
	return copyOf(t, fetch(t, cpmSoftwareURL, cpmSoftwareSHA256))
}

// cpmFromSoftware is a Lisa started from the software disk, with no
// diskette, at the prompt of C:
func cpmFromSoftware(t *testing.T) (*izlisa.Lisa, *operator.Operator) {
	t.Helper()
	config := testConfig(t)
	config.Profile = cpmSoftware(t)
	l := buildTestLisa(t, config)
	o := operator.New(l)
	o.Run(3000)
	return l, o
}

// cpmCommand types a line at the prompt, and gives the machine some frames
func cpmCommand(t *testing.T, o *operator.Operator, line string, frames int) {
	t.Helper()
	must(t, o.TypeString(line+"\n"))
	o.Run(frames)
}

/*
cpmScreenshots is CP/M-68K for the Lisa 2 started from its boot diskette: the
start recorded, the files of the diskette, the free space, a file written in
ED, typed, copied with PIP and erased. CP/M reads the keyboard and writes the
screen itself, so fixed waits are enough.
*/
func cpmScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "cpm"))
	config := testConfig(t)
	config.Diskettes = []string{cpmDiskette(t)}
	l := buildTestLisa(t, config)
	o := operator.New(l)

	// The start, from switching on: the self test of the boot ROM, the
	// diskette read, and CP/M's own screen
	starting := Record(o)
	starting.Run(2400, 6)
	must(t, album.SaveRecording(starting, "starting", 300))
	command := func(line string, frames int) { cpmCommand(t, o, line, frames) }

	// What is on the diskette, and how much room is left on it
	command("DIR", 300)
	must(t, album.Screenshot(l, "dir"))
	command("STAT", 300)
	must(t, album.Screenshot(l, "stat"))

	// A file of two lines written in ED: i to insert, Apple-Z, which is
	// Control-Z, to end it, and E to save and leave
	command("ED HELLO.TXT", 300)
	command("i", 60)
	must(t, o.TypeString("Hello from CP/M-68K\non a Lisa 2.\n"))
	o.Run(60)
	must(t, album.Screenshot(l, "ed"))
	must(t, o.Chord("Apple+Z"))
	o.Run(60)
	command("e", 400)

	// The file typed, copied with PIP, and the copy erased
	command("TYPE HELLO.TXT", 200)
	command("PIP COPY.TXT=HELLO.TXT", 400)
	command("DIR *.TXT", 200)
	must(t, album.Screenshot(l, "pip"))
	command("ERA COPY.TXT", 300)
	command("DIR *.TXT", 200)
	must(t, album.Screenshot(l, "era"))
}

/*
cpmZorkScreenshots is Zork I, Infocom's CP/M-80 version, run from the
software disk under COM, the 8080 emulator of CP/M-68K: the opening, the
first moves into the house, the game saved on the disk and left, and
restored in a new game.
*/
func cpmZorkScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "cpm-zork"))
	l, o := cpmFromSoftware(t)
	must(t, album.Screenshot(l, "drives"))
	command := func(line string, frames int) { cpmCommand(t, o, line, frames) }

	command("H:", 120)
	command("ZORK1", 1500)
	must(t, album.Screenshot(l, "started"))

	command("open mailbox", 400)
	command("read leaflet", 600)
	must(t, album.Screenshot(l, "leaflet"))

	command("north", 400)
	command("east", 400)
	command("open window", 400)
	command("enter house", 600)
	must(t, album.Screenshot(l, "kitchen"))

	// Saved under the name it proposes, and the game left
	command("save", 600)
	command("", 600)
	command("", 900)
	command("quit", 400)
	command("y", 900)
	command("DIR ZORK1.*", 300)
	must(t, album.Screenshot(l, "saved"))

	// A new game, and the saved one restored into it
	command("ZORK1", 1500)
	command("restore", 600)
	command("", 600)
	command("", 900)
	command("look", 600)
	must(t, album.Screenshot(l, "restored"))
}

/*
cpmWordStarScreenshots is WordStar 3.0, run from the software disk under
COM: WordStar started, a letter typed and wrapped as it goes, and saved. The
8080 is emulated on the 68000, and WordStar takes keys slowly, so the letter
is typed a word at a time. WordStar's own printing goes to the parallel port,
where the ProFile is, so this one does not print.
*/
func cpmWordStarScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "cpm-wordstar"))
	l, o := cpmFromSoftware(t)

	cpmCommand(t, o, "G:", 120)
	cpmCommand(t, o, "WS", 900)
	must(t, album.Screenshot(l, "started"))

	// D for a document, LETTER.TXT, and the letter typed into it
	must(t, o.TypeString("D"))
	o.Run(300)
	cpmCommand(t, o, "LETTER.TXT", 1500)
	cpmCommand(t, o, "Dear Grace,", 300)
	cpmCommand(t, o, "", 200)
	typing := Record(o)
	typing.Capture(50)
	for _, word := range strings.Fields(cpmLetter) {
		must(t, o.TypeString(word+" "))
		o.Run(40)
		typing.Capture(15)
	}
	must(t, o.TypeString("\n\nAda\n"))
	o.Run(600)
	typing.Capture(15)
	must(t, album.SaveRecording(typing, "typing", 300))
	must(t, album.Screenshot(l, "letter"))

	// Saved with ^K D, Apple-K D on the Lisa, back to the menu
	must(t, o.Chord("Apple+K"))
	o.Run(200)
	must(t, o.TypeString("D"))
	o.Run(900)
	must(t, album.Screenshot(l, "saved"))
}

// cpmLetter is the paragraph of the letter typed in WordStar
const cpmLetter = "WordStar was the word processor of CP/M. It wraps the lines " +
	"as they are typed, and every command is a Control key, the Apple key " +
	"of the Lisa."

/*
cpmAlcyonCScreenshots is Alcyon C, Digital Research's C compiler for
CP/M-68K, from the software disk: the example of the drive and the steps of
its SUBMIT file, the example compiled and run, and a program of the page's
own written in MicroEMACS, compiled and run the same way.
*/
func cpmAlcyonCScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "cpm-c"))
	l, o := cpmFromSoftware(t)
	command := func(line string, frames int) { cpmCommand(t, o, line, frames) }

	command("E:", 120)
	command("TYPE HELLO.C", 200)
	must(t, album.Screenshot(l, "example"))
	command("TYPE C.SUB", 200)
	must(t, album.Screenshot(l, "submit"))

	command("SUBMIT C HELLO", 6000)
	command("HELLO", 300)
	must(t, album.Screenshot(l, "hello"))

	// A program of our own, written in MicroEMACS, saved and left with
	// Apple-X Apple-S and Apple-X Apple-C. It is typed at a person's pace:
	// MicroEMACS redraws the screen as it goes, and the BIOS keeps 128
	// bytes of the keyboard, some 30 keys, for it to catch up
	command("D:ME FIB.C", 600)
	for _, line := range strings.SplitAfter(cpmFibonacci, "\n") {
		for _, r := range line {
			must(t, o.TypeString(string(r)))
			o.Run(4)
		}
		o.Run(30)
	}
	o.Run(120)
	must(t, album.Screenshot(l, "microemacs"))
	must(t, o.Chord("Apple+X"))
	must(t, o.Chord("Apple+S"))
	o.Run(300)
	must(t, o.Chord("Apple+X"))
	must(t, o.Chord("Apple+C"))
	o.Run(300)

	command("SUBMIT C FIB", 6000)
	command("FIB", 300)
	must(t, album.Screenshot(l, "fib"))
}

// cpmFibonacci is the program the page writes, in the C of 1983
const cpmFibonacci = `#include <stdio.h>

main()
{
	long a, b, c;
	int i;

	a = 0;
	b = 1;
	for (i = 1; i <= 32; i++) {
		printf("%2d %7ld   ", i, b);
		if (i % 4 == 0)
			printf("\n");
		c = a + b;
		a = b;
		b = c;
	}
}
`
