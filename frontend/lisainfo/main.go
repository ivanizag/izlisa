/*
Lisainfo tells what a disk of the Lisa has: its names, its serial numbers, the
copy of the parameter memory the Lisa OS keeps in its volume header and, with
-list, what it has on the Desktop and its system files. It also tells what a file of the parameter
memory says, as -pram keeps it.

	go run ./frontend/lisainfo izlisa_pram.bin LOS.image disk.dc42
	go run ./frontend/lisainfo -list disk.dc42
*/
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/frontend/shared/version"
)

func main() {
	list := flag.Bool("list", false, "list also what each disk has on the Desktop, and its system files")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %v [-list] FILE...\n", os.Args[0])
		fmt.Fprintln(os.Stderr, "Tells what is on a ProFile, a Widget or a diskette, and what its copy of the")
		fmt.Fprintln(os.Stderr, "parameter memory says, or a file of -pram.")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVersion {
		fmt.Println("lisainfo", version.String())
		return
	}
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	failed := false
	for i, filename := range flag.Args() {
		if i > 0 {
			fmt.Println()
		}
		fmt.Printf("%v\n", filename)
		info, err := izlisa.ReadPramInfo(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			failed = true
			continue
		}
		info.Describe(os.Stdout)
		if *list {
			info.List(os.Stdout)
		}
	}
	if failed {
		os.Exit(1)
	}
}
