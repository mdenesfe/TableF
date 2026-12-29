// Package startmenu lists TableF in the Windows Start menu. The Windows build
// is a single exe without an installer, so unless the app adds its own
// shortcut, searching for it in Start finds nothing.
package startmenu

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// shortcut keeps the Start menu entry link pointing at exe. record is a file
// that remembers the exe the entry was made for; without it, an entry the user
// deleted would come back on every start.
type shortcut struct {
	exe, link, record string
	create            func(link, exe string) error
}

func (s shortcut) ensure() error {
	b, err := os.ReadFile(s.record)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	known := string(b)
	if strings.EqualFold(known, s.exe) {
		return nil
	}
	linked, err := exists(s.link)
	if err != nil {
		return err
	}
	if known == "" {
		// First start: add the entry, unless the user already made one.
		if !linked {
			if err := s.create(s.link, s.exe); err != nil {
				return err
			}
		}
		return s.remember()
	}
	// Another copy of TableF: the entry stays with the first one while that exists.
	if there, err := exists(known); err != nil || there {
		return err
	}
	// The exe was moved: follow it, unless the user deleted the entry.
	if linked {
		if err := s.create(s.link, s.exe); err != nil {
			return err
		}
	}
	return s.remember()
}

func (s shortcut) remember() error {
	if err := os.MkdirAll(filepath.Dir(s.record), 0o700); err != nil {
		return err
	}
	return os.WriteFile(s.record, []byte(s.exe), 0o600)
}

func exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// within reports whether path is inside dir, ignoring case as Windows does.
func within(path, dir string) bool {
	rel, err := filepath.Rel(strings.ToLower(dir), strings.ToLower(path))
	return err == nil && filepath.IsLocal(rel)
}
