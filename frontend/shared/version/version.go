/*
Package version tells which izlisa this is, for the programs to show it.

The builds of the releases set it from their tag:

	go build -ldflags "-X github.com/ivanizag/izlisa/frontend/shared/version.release=v0.6.0"
*/
package version

import (
	"regexp"
	"runtime/debug"
	"strings"
)

// release is the tag of the release, set by its build
var release string

// Development is the name of what is not a release
const Development = "in development"

// isRelease is a version with nothing after it, as those Go gives to a commit
var isRelease = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// String is the version and the commit it is made from, as "0.6.0 (3d8606e)" or
// "in development (3d8606e, modified)"
func String() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		info = &debug.BuildInfo{}
	}
	return describe(release, info)
}

func describe(release string, info *debug.BuildInfo) string {
	name := Development
	switch {
	case release != "":
		name = strings.TrimPrefix(release, "v")
	case isRelease.MatchString(info.Main.Version):
		// Of go install, or built on the tag
		name = strings.TrimPrefix(info.Main.Version, "v")
	}

	commit, modified := "", ""
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			commit = setting.Value[:min(7, len(setting.Value))]
		case "vcs.modified":
			// The builds of the releases leave files of their own around
			if setting.Value == "true" && release == "" {
				modified = ", modified"
			}
		}
	}
	if commit == "" {
		// go run does not tell
		return name
	}
	return name + " (" + commit + modified + ")"
}
