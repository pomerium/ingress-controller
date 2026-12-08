// Package version reports the version of this build.
package version

import (
	"runtime/debug"
)

const pomeriumModulePath = "github.com/pomerium/pomerium"

var (
	// Version is the module version of this build.
	Version = "v0.0.0"
	// GitCommit is the full git commit hash this binary was built from.
	GitCommit = ""
	// PomeriumVersion is the version of the pomerium module this binary was
	// built with.
	PomeriumVersion = ""

	// officialBuild is set to "1" with -ldflags -X for official builds.
	officialBuild = "0"
)

func init() {
	if info, ok := debug.ReadBuildInfo(); ok {
		setFromBuildInfo(info)
	}
}

// setFromBuildInfo populates the version variables from the module and
// version control information the go command embeds in binaries it builds.
func setFromBuildInfo(info *debug.BuildInfo) {
	if v := info.Main.Version; v != "" && v != "(devel)" {
		Version = v
	}
	for _, dep := range info.Deps {
		if dep.Path != pomeriumModulePath {
			continue
		}
		PomeriumVersion = dep.Version
		if dep.Replace != nil && dep.Replace.Version != "" {
			PomeriumVersion = dep.Replace.Version
		}
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" {
			GitCommit = s.Value
		}
	}
}

// IsOfficialBuild returns true if this is an official build.
func IsOfficialBuild() bool {
	return officialBuild == "1"
}

// License returns the name and URL of the license governing this build.
func License() (name, url string) {
	if IsOfficialBuild() {
		return "Pomerium Community Edition License 1.0",
			"https://github.com/pomerium/ingress-controller/blob/main/licenses/POMERIUM-COMMUNITY-LICENSE-1.0.txt"
	}
	return "Apache License 2.0", "https://github.com/pomerium/ingress-controller/blob/main/LICENSE"
}

// FullVersion returns a version string including the pomerium version.
func FullVersion() string {
	return Version + ", pomerium : " + PomeriumVersion
}
