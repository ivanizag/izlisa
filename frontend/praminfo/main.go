/*
Praminfo tells what a parameter memory says: in a file of izlisa's, as -pram
keeps it, or in the copy the Lisa OS keeps in the volume header of a disk, a
ProFile or a diskette.

	go run ./frontend/praminfo izlisa_pram.bin LOS.image disk.dc42
*/
package main

import (
	"fmt"
	"os"

	"github.com/ivanizag/izlisa"
)

func main() {
	files := os.Args[1:]
	if len(files) == 0 || files[0] == "-h" || files[0] == "-help" || files[0] == "--help" {
		fmt.Fprintf(os.Stderr, "Usage: %v FILE...\n", os.Args[0])
		fmt.Fprintln(os.Stderr, "Tells what the parameter memory in each file says: a file of -pram, or the")
		fmt.Fprintln(os.Stderr, "copy the Lisa OS keeps on a ProFile, a Widget or a diskette.")
		os.Exit(2)
	}
	failed := false
	for i, filename := range files {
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
	}
	if failed {
		os.Exit(1)
	}
}
