// file.go is how this package keeps its JSON files: one place for the
// missing-file case, the indentation and the permissions.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// DataDir is the folder the window keeps its own files in: the settings,
// the hosts, the snippets and the rest. A copy with a data directory beside
// the executable keeps them there instead, which is what makes it portable.
func DataDir() (string, error) {
	if dir := portableDir(); dir != "" {
		return dir, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sshterm"), nil
}

// Portable reports whether this copy keeps its files beside the executable.
func Portable() bool {
	return portableDir() != ""
}

// portableDir is the data directory beside the executable, and "" when there
// is none. The directory being there is the whole test, which is what a copy
// that travels on a stick is told apart by: nothing else says so.
func portableDir() string {
	dir, err := exeDir()
	if err != nil {
		return ""
	}
	data := filepath.Join(dir, "data")
	if st, err := os.Stat(data); err != nil || !st.IsDir() {
		return ""
	}
	return data
}

// exeDir is the folder the program was started from, links followed: a copy
// started through a link still keeps its files beside the one that is there.
// It is a variable so a test can put a data directory beside a program of its
// own instead of beside the test binary.
var exeDir = func() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return filepath.Dir(exe), nil
}

// dataPath is where a file of the window's own state lives: in DataDir.
func dataPath(name string) (string, error) {
	dir, err := DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

// loadFile reads the file called name into T, with the zero T for a file
// that is not there yet, which is how every caller takes a fresh start.
func loadFile[T any](name string) (T, error) {
	var v T
	path, err := dataPath(name)
	if err != nil {
		return v, err
	}
	err = readJSON(path, &v)
	return v, err
}

// saveFile writes v to the file called name, readable by this account only.
func saveFile[T any](name string, v T) error {
	path, err := dataPath(name)
	if err != nil {
		return err
	}
	return writeJSON(path, v)
}

// readJSON reads path into v. A file that is not there is not an error: it
// leaves v as it came, which is how every caller takes a fresh start.
//
// A file that is there and cannot be read is an error, and it is left exactly
// as it is: the bytes may be a file this build cannot read and the next can,
// and anything written in their place is written over the only copy
// (ADR-78). It is the caller's part not to treat that as a fresh start.
func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// writeJSON writes v to path with indentation a person can read, and the
// permissions of a file only this account opens.
//
// The write is one step: the bytes go to path.tmp, which is flushed and then
// renamed over the file being saved, so a program stopped halfway leaves the
// file it had and not half of the one it was writing. The file the rename
// replaces is kept beside it as path.bak, since an atomic write says nothing
// about whether the list it wrote was the right one (ADR-78).
func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := writeSynced(tmp, append(data, '\n')); err != nil {
		os.Remove(tmp)
		return err
	}
	if _, err := os.Stat(path); err == nil {
		// A copy that is not there has nothing to keep, and a rename over
		// an old one would take it out of reach on Windows besides.
		if err := os.Rename(path, path+".bak"); err != nil {
			os.Remove(tmp)
			return err
		}
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// writeSynced writes data at path and waits for the disk to have it, so that a
// rename over the file being saved cannot put a name on bytes the disk does
// not hold yet.
func writeSynced(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
