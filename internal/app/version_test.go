package app

import (
	"encoding/json"
	"os"
	"regexp"
	"testing"
)

// semver is X.Y.Z, then an optional -prerelease and an optional +build, as
// the project's versioning rule has it.
var semver = regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`)

// TestTheVersionIsTheOneThePackagerShips keeps the one place the code reads
// the version and the one place the packager reads it from drifting apart:
// mygo.json is a second copy, not a second source.
func TestTheVersionIsTheOneThePackagerShips(t *testing.T) {
	if !semver.MatchString(Version) {
		t.Errorf("Version = %q, which is not X.Y.Z[-prerelease][+build]", Version)
	}
	raw, err := os.ReadFile("../../mygo.json")
	if err != nil {
		t.Fatalf("reading mygo.json: %v", err)
	}
	var pkg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &pkg); err != nil {
		t.Fatalf("parsing mygo.json: %v", err)
	}
	if pkg.Version != Version {
		t.Errorf("mygo.json says version %q, app.Version says %q; bump both", pkg.Version, Version)
	}
}
