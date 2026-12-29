package startmenu

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateLink(t *testing.T) {
	// Characters no single ANSI code page covers.
	dir := filepath.Join(t.TempDir(), "Uygulamalarım 数据库")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	exe, link := filepath.Join(dir, "TableF.exe"), filepath.Join(dir, "TableF.lnk")
	write(t, exe, "")
	// Twice: the second call replaces the first link.
	for range 2 {
		if err := createLink(link, exe); err != nil {
			t.Fatal(err)
		}
	}

	// Read it back the way Explorer does.
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command",
		`[Console]::OutputEncoding = [Text.Encoding]::UTF8
		$f = (New-Object -ComObject Shell.Application).NameSpace($env:LINK_DIR)
		$f.ParseName('TableF.lnk').GetLink.Path`)
	cmd.Env = append(os.Environ(), "LINK_DIR="+dir)
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	got := strings.TrimSpace(strings.TrimPrefix(string(out), "\ufeff"))
	// TEMP may be a short (8.3) path, so compare the files rather than the names.
	a, err := os.Stat(got)
	if err != nil {
		t.Fatalf("link target %q: %v", got, err)
	}
	b, err := os.Stat(exe)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(a, b) {
		t.Errorf("link points to %q, want %q", got, exe)
	}
}
