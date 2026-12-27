package version

import (
	"runtime/debug"
	"testing"
)

func TestDescribe(t *testing.T) {
	commit := []debug.BuildSetting{{Key: "vcs.revision", Value: "3d8606e0c13c7fc43e63e7561d1ae24105e5aaaa"}}
	modified := append(commit[:1:1], debug.BuildSetting{Key: "vcs.modified", Value: "true"})
	for _, c := range []struct {
		release, module string
		settings        []debug.BuildSetting
		want            string
	}{
		{"v0.6.0", "(devel)", commit, "0.6.0 (3d8606e)"},
		{"v0.6.0", "v0.5.1-0.20261227133000-3d8606e0c13c+dirty", modified, "0.6.0 (3d8606e)"},
		{"", "v0.5.1-0.20261227133000-3d8606e0c13c", commit, "in development (3d8606e)"},
		{"", "v0.6.0+dirty", modified, "in development (3d8606e, modified)"},
		{"", "v0.6.0", nil, "0.6.0"},
		{"", "(devel)", nil, "in development"},
	} {
		info := &debug.BuildInfo{Settings: c.settings}
		info.Main.Version = c.module
		if got := describe(c.release, info); got != c.want {
			t.Errorf("release %q, module %q: %q, not %q", c.release, c.module, got, c.want)
		}
	}
}
