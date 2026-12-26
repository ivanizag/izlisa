/*
Collects the licences of what goes in the application, which most of them ask to
be given with it, in bridge/licences.json. Run it in frontend/android when the
libraries change, as a test of the bridge tells:

	go run ./licences
*/
package main

import (
	"encoding/json"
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

const output = "bridge/licences.json"

func main() {
	if err := collect(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func collect() error {
	// The bridge has it inside, and is not listed without it
	if _, err := os.Stat(output); err != nil {
		if err := os.WriteFile(output, []byte("[]\n"), 0o644); err != nil {
			return err
		}
	}

	folders := map[string]string{}
	for _, arch := range []string{"arm64", "amd64"} {
		// What gomobile adds is in golang.org/x/mobile/bind/seq
		cmd := exec.Command("go", "list", "-deps",
			"-f", "{{with .Module}}{{.Path}}\t{{.Dir}}{{end}}", "./bridge", "golang.org/x/mobile/bind/seq")
		cmd.Env = append(os.Environ(), "GOOS=android", "GOARCH="+arch, "CGO_ENABLED=1")
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if err != nil {
			return err
		}
		for _, line := range strings.Split(string(out), "\n") {
			if module, folder, ok := strings.Cut(line, "\t"); ok {
				folders[module] = folder
			}
		}
	}
	// The application is part of izlisa
	delete(folders, "github.com/ivanizag/izlisa/frontend/android")

	var list []licence
	for module, folder := range folders {
		text, err := licenceIn(folder)
		if err != nil {
			return err
		}
		list = append(list, licence{module, "https://pkg.go.dev/" + module, text})
	}
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return err
	}
	text, err := licenceIn(strings.TrimSpace(string(root)))
	if err != nil {
		return err
	}
	list = append(list, licence{"Go", "https://go.dev", text})

	// Kotlin is under the Apache License 2.0, whose text go4.org has whole
	apache, err := licenceIn(folders["go4.org"])
	if err != nil {
		return err
	}
	if !strings.Contains(apache, "Version 2.0, January 2004") {
		return fmt.Errorf("the licence of go4.org is not the Apache License 2.0")
	}
	list = append(list, licence{"Kotlin", "https://github.com/JetBrains/kotlin",
		"Kotlin Standard Library and JetBrains annotations\nCopyright JetBrains s.r.o. and Kotlin Programming Language contributors\n\n" + apache})

	sort.Slice(list, func(i, j int) bool { return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name) })
	data, err := json.MarshalIndent(list, "", "\t")
	if err != nil {
		return err
	}
	return os.WriteFile(output, append(data, '\n'), 0o644)
}

// licenceIn is the text of the licence in a folder, and of its patents
func licenceIn(folder string) (string, error) {
	var texts []string
	for _, pattern := range []string{"LICENSE*", "NOTICE*", "PATENTS*"} {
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
