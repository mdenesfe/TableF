package startmenu

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// setup returns a shortcut whose link file just holds its target.
func setup(t *testing.T) shortcut {
	dir := t.TempDir()
	s := shortcut{
		exe:    filepath.Join(dir, "TableF.exe"),
		link:   filepath.Join(dir, "TableF.lnk"),
		record: filepath.Join(dir, "data", "start-menu"),
		create: func(link, exe string) error { return os.WriteFile(link, []byte(exe), 0o600) },
	}
	write(t, s.exe, "")
	return s
}

func ensure(t *testing.T, s shortcut) {
	t.Helper()
	if err := s.ensure(); err != nil {
		t.Fatal(err)
	}
}

func wantLink(t *testing.T, s shortcut, want string) {
	t.Helper()
	b, _ := os.ReadFile(s.link)
	if string(b) != want {
		t.Errorf("link points to %q, want %q", b, want)
	}
}

func TestFirstStartAddsLink(t *testing.T) {
	s := setup(t)
	ensure(t, s)
	wantLink(t, s, s.exe)
}

func TestKeepsLinkTheUserMade(t *testing.T) {
	s := setup(t)
	write(t, s.link, "theirs")
	ensure(t, s)
	wantLink(t, s, "theirs")
}

func TestDeletedLinkStaysDeleted(t *testing.T) {
	s := setup(t)
	ensure(t, s)
	os.Remove(s.link)
	ensure(t, s)
	wantLink(t, s, "")

	// Also after the exe is moved.
	moved := s
	moved.exe = filepath.Join(filepath.Dir(s.exe), "moved.exe")
	if err := os.Rename(s.exe, moved.exe); err != nil {
		t.Fatal(err)
	}
	ensure(t, moved)
	wantLink(t, moved, "")
}

func TestLinkFollowsMovedExe(t *testing.T) {
	s := setup(t)
	ensure(t, s)
	moved := s
	moved.exe = filepath.Join(filepath.Dir(s.exe), "moved.exe")
	if err := os.Rename(s.exe, moved.exe); err != nil {
		t.Fatal(err)
	}
	ensure(t, moved)
	wantLink(t, moved, moved.exe)
}

func TestSecondCopyLeavesLinkAlone(t *testing.T) {
	s := setup(t)
	ensure(t, s)
	other := s
	other.exe = filepath.Join(filepath.Dir(s.exe), "copy.exe")
	write(t, other.exe, "")
	ensure(t, other)
	wantLink(t, other, s.exe)
}

func TestWithin(t *testing.T) {
	dir := t.TempDir()
	if !within(filepath.Join(dir, "Temp1_TableF.zip", "TableF.exe"), dir) {
		t.Error("a file in the folder should be within it")
	}
	if within(dir+"2", dir) {
		t.Error("a sibling with the same prefix shouldn't be within the folder")
	}
}
