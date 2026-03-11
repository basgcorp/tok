package version

import "fmt"

var (
	Version   = "dev"
	GitCommit = "unknown"
	GitDirty  = ""
	BuildDate = "unknown"
)

func Full() string {
	v := Version
	if GitCommit != "unknown" {
		short := GitCommit
		if len(short) > 8 {
			short = short[:8]
		}
		v += " (" + short
		if GitDirty != "" {
			v += "-dirty"
		}
		v += ")"
	}
	return v
}

func String() string {
	return fmt.Sprintf("tok %s\ncommit: %s\nbuilt:  %s", Version, GitCommit, BuildDate)
}
