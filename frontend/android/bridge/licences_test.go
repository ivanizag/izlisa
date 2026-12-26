package bridge

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestLicences fails when there is a library whose licence is not given
func TestLicences(t *testing.T) {
	var list []struct{ Name, Source, Text string }
	must(t, json.Unmarshal([]byte(Licences()), &list))
	given := map[string]bool{}
	for _, l := range list {
		given[l.Name] = l.Source != "" && len(l.Text) > 200
	}
	cmd := exec.Command("go", "list", "-deps", "-f", "{{with .Module}}{{.Path}}{{end}}", ".")
	// SetUp goes to another folder
	cmd.Dir = sources
	cmd.Env = append(os.Environ(), "GOOS=android", "GOARCH=arm64", "CGO_ENABLED=1")
	out, err := cmd.Output()
	must(t, err)
	for _, module := range append(strings.Fields(string(out)), "golang.org/x/mobile", "Go", "Kotlin") {
		if !given[module] && !strings.HasSuffix(module, "/frontend/android") {
			t.Errorf("no licence of %v: run go run ./licences", module)
		}
	}
}
