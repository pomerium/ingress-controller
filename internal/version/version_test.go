package version

import (
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/assert"
)

func resetVars(t *testing.T) {
	t.Helper()
	oldVersion, oldGitCommit, oldPomeriumVersion := Version, GitCommit, PomeriumVersion
	t.Cleanup(func() { Version, GitCommit, PomeriumVersion = oldVersion, oldGitCommit, oldPomeriumVersion })
	Version, GitCommit, PomeriumVersion = "v0.0.0", "", ""
}

func TestSetFromBuildInfo(t *testing.T) {
	settings := []debug.BuildSetting{
		{Key: "vcs", Value: "git"},
		{Key: "vcs.revision", Value: "f4e8e07a53e4dfb3c1559b0f732c721d9ee08bc1"},
		{Key: "vcs.time", Value: "2026-12-07T19:30:19Z"},
	}
	deps := []*debug.Module{
		{Path: "k8s.io/api", Version: "v0.34.0"},
		{Path: pomeriumModulePath, Version: "v0.34.1-0.20261204210119-f0dd3f220447"},
	}
	replacedDeps := []*debug.Module{
		{Path: pomeriumModulePath, Version: "v0.34.0", Replace: &debug.Module{Path: "github.com/example/pomerium", Version: "v0.34.2"}},
	}
	localReplacedDeps := []*debug.Module{
		{Path: pomeriumModulePath, Version: "v0.34.0", Replace: &debug.Module{Path: "../pomerium"}},
	}

	for _, tc := range []struct {
		name           string
		mainVersion    string
		deps           []*debug.Module
		settings       []debug.BuildSetting
		expect         string
		expectCommit   string
		expectPomerium string
	}{
		{"release", "v0.32.0", deps, settings, "v0.32.0", "f4e8e07a53e4dfb3c1559b0f732c721d9ee08bc1", "v0.34.1-0.20261204210119-f0dd3f220447"},
		{"pseudo-version", "v0.32.1-0.20261207193019-f4e8e07a53e4", deps, settings, "v0.32.1-0.20261207193019-f4e8e07a53e4", "f4e8e07a53e4dfb3c1559b0f732c721d9ee08bc1", "v0.34.1-0.20261204210119-f0dd3f220447"},
		{"dirty", "v0.32.0+dirty", deps, settings, "v0.32.0+dirty", "f4e8e07a53e4dfb3c1559b0f732c721d9ee08bc1", "v0.34.1-0.20261204210119-f0dd3f220447"},
		{"replaced pomerium", "v0.32.0", replacedDeps, settings, "v0.32.0", "f4e8e07a53e4dfb3c1559b0f732c721d9ee08bc1", "v0.34.2"},
		{"locally replaced pomerium", "v0.32.0", localReplacedDeps, settings, "v0.32.0", "f4e8e07a53e4dfb3c1559b0f732c721d9ee08bc1", "v0.34.0"},
		{"no vcs info", "(devel)", nil, nil, "v0.0.0", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetVars(t)
			setFromBuildInfo(&debug.BuildInfo{
				Main:     debug.Module{Path: "github.com/pomerium/ingress-controller", Version: tc.mainVersion},
				Deps:     tc.deps,
				Settings: tc.settings,
			})
			assert.Equal(t, tc.expect, Version)
			assert.Equal(t, tc.expectCommit, GitCommit)
			assert.Equal(t, tc.expectPomerium, PomeriumVersion)
		})
	}
}

func TestFullVersion(t *testing.T) {
	resetVars(t)
	Version, PomeriumVersion = "v0.32.0", "v0.34.0"
	assert.Equal(t, "v0.32.0, pomerium : v0.34.0", FullVersion())
}
