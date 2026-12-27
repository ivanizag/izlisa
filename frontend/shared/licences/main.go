/*
Licences collects the licences of what goes in an application, which most of
them ask to be given with it, in a file in JSON. The applications run it with go
generate when their libraries change, and with -check it tells if they have to.

	licences -o FILE -on OS/ARCH,... [-check] [-kotlin] PACKAGE...
*/
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type licence struct {
	Name   string
	Source string
	Text   string
}

var (
	output = flag.String("o", "licences.json", "the file to write")
	on     = flag.String("on", "", "the systems it is built for, as linux/amd64,windows/amd64")
	check  = flag.Bool("check", false, "only tell if the file is not up to date")
	kotlin = flag.Bool("kotlin", false, "it has Kotlin in it")
)

func main() {
	flag.Parse()
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run() error {
	list, err := collect(flag.Args())
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(list, "", "\t")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if !*check {
		return os.WriteFile(*output, data, 0o644)
	}
	if was, err := os.ReadFile(*output); err != nil || !bytes.Equal(was, data) {
		return fmt.Errorf("%v is not up to date: run go generate", *output)
	}
	return nil
}

func collect(packages []string) ([]licence, error) {
	folders := map[string]string{}
	for _, system := range strings.Split(*on, ",") {
		goos, goarch, _ := strings.Cut(system, "/")
		// The application is not listed whole, as it embeds the list
		cmd := exec.Command("go", append([]string{"list", "-e", "-deps",
			"-f", "{{with .Module}}{{.Path}}\t{{.Dir}}{{end}}"}, packages...)...)
		cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=1")
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if err != nil {
			return nil, err
		}
		for _, line := range strings.Split(string(out), "\n") {
			if module, folder, ok := strings.Cut(line, "\t"); ok {
				folders[module] = folder
			}
		}
	}

	var list []licence
	for module, folder := range folders {
		// The applications are part of izlisa
		if strings.HasPrefix(module, "github.com/ivanizag/izlisa/") {
			continue
		}
		text, err := licenceIn(folder)
		if err != nil {
			return nil, err
		}
		list = append(list, licence{module, "https://pkg.go.dev/" + module, text})
	}
	for _, p := range parts {
		folder, there := folders[p.module]
		if !there {
			continue
		}
		text, err := licenceIn(filepath.Join(folder, p.folder))
		if err != nil {
			return nil, err
		}
		list = append(list, licence{p.name, p.source, text})
	}

	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return nil, err
	}
	text, err := licenceIn(strings.TrimSpace(string(root)))
	if err != nil {
		return nil, err
	}
	list = append(list, licence{"Go", "https://go.dev", text})

	if *kotlin {
		// It is under the Apache License 2.0, whose text go4.org has whole
		apache, err := licenceIn(folders["go4.org"])
		if err != nil {
			return nil, err
		}
		if !strings.Contains(apache, "Version 2.0, January 2004") {
			return nil, fmt.Errorf("the licence of go4.org is not the Apache License 2.0")
		}
		list = append(list, licence{"Kotlin", "https://github.com/JetBrains/kotlin",
			"Kotlin Standard Library and JetBrains annotations\nCopyright JetBrains s.r.o. and Kotlin Programming Language contributors\n\n" + apache})
	}

	sort.Slice(list, func(i, j int) bool { return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name) })
	return list, nil
}

// parts are the works of others inside a module, with a licence of their own
var parts = []struct{ module, folder, name, source string }{
	{"fyne.io/fyne/v2", "theme/font", "Fonts of Fyne", "https://github.com/fyne-io/fyne/tree/master/theme/font"},
	{"github.com/go-gl/glfw/v3.4/glfw", "glfw", "GLFW", "https://www.glfw.org"},
}

// licenceIn is the text of the licence in a folder, and of its patents
func licenceIn(folder string) (string, error) {
	var texts []string
	for _, pattern := range []string{"LICENSE*", "LICENCE*", "COPYING*", "NOTICE*", "PATENTS*"} {
		files, _ := filepath.Glob(filepath.Join(folder, pattern))
		for _, file := range files {
			data, err := os.ReadFile(file)
			if err != nil {
				return "", err
			}
			texts = append(texts, strings.TrimSpace(strings.ReplaceAll(string(data), "\r\n", "\n")))
		}
	}
	if len(texts) == 0 {
		return "", fmt.Errorf("no licence in %v", folder)
	}
	return strings.Join(texts, "\n\n"), nil
}
