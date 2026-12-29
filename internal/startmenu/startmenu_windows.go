package startmenu

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/go-ole/go-ole"
	"golang.org/x/sys/windows"
)

// Ensure adds TableF to the current user's Start menu the first time it runs
// and keeps the entry working when the exe is moved. Its state is kept in dataDir.
func Ensure(dataDir string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	// Opened straight from the zip, the exe sits in a temp folder that goes away.
	if within(exe, os.TempDir()) {
		return nil
	}
	programs, err := windows.KnownFolderPath(windows.FOLDERID_Programs, 0)
	if err != nil {
		return err
	}
	return shortcut{
		exe:    exe,
		link:   filepath.Join(programs, "TableF.lnk"),
		record: filepath.Join(dataDir, "start-menu"),
		create: createLink,
	}.ensure()
}

var (
	clsidShellLink  = ole.NewGUID("{00021401-0000-0000-C000-000000000046}")
	iidShellLinkW   = ole.NewGUID("{000214F9-0000-0000-C000-000000000046}")
	iidPersistFile  = ole.NewGUID("{0000010B-0000-0000-C000-000000000046}")
	errChangedMode  = uintptr(windows.RPC_E_CHANGED_MODE)
	linkDescription = "Free and open source database client"
)

// Method positions in the COM vtables of IShellLinkW and IPersistFile.
const (
	shellLinkSetDescription      = 7
	shellLinkSetWorkingDirectory = 9
	shellLinkSetPath             = 20
	persistFileSave              = 6
)

// createLink writes a .lnk file for exe, replacing the one at link. It uses
// IShellLinkW rather than WScript.Shell, which fails on paths outside the
// system's ANSI code page.
func createLink(link, exe string) error {
	// COM is set up per thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED); err == nil {
		defer ole.CoUninitialize()
	} else if oe, ok := err.(*ole.OleError); ok && oe.Code() == 1 { // S_FALSE: already set up, still counted
		defer ole.CoUninitialize()
	} else if !ok || oe.Code() != errChangedMode {
		return fmt.Errorf("starting COM: %w", err)
	}

	sl, err := ole.CreateInstance(clsidShellLink, iidShellLinkW)
	if err != nil {
		return fmt.Errorf("creating the shortcut: %w", err)
	}
	defer sl.Release()
	for _, p := range []struct {
		method int
		value  string
	}{
		{shellLinkSetPath, exe},
		{shellLinkSetWorkingDirectory, filepath.Dir(exe)},
		{shellLinkSetDescription, linkDescription},
	} {
		v, err := windows.UTF16PtrFromString(p.value)
		if err != nil {
			return err
		}
		hr, _, _ := syscall.SyscallN(method(sl, p.method), uintptr(unsafe.Pointer(sl)), uintptr(unsafe.Pointer(v)))
		if int32(hr) < 0 {
			return fmt.Errorf("filling in the shortcut: %w", ole.NewError(hr))
		}
	}

	file, err := sl.QueryInterface(iidPersistFile)
	if err != nil {
		return fmt.Errorf("saving the shortcut: %w", err)
	}
	defer file.Release()
	to, err := windows.UTF16PtrFromString(link)
	if err != nil {
		return err
	}
	hr, _, _ := syscall.SyscallN(method(&file.IUnknown, persistFileSave), uintptr(unsafe.Pointer(file)), uintptr(unsafe.Pointer(to)), 1)
	if int32(hr) < 0 {
		return fmt.Errorf("saving the shortcut: %w", ole.NewError(hr))
	}
	return nil
}

// method returns the address of the i-th method in obj's vtable.
func method(obj *ole.IUnknown, i int) uintptr {
	return (*[shellLinkSetPath + 1]uintptr)(unsafe.Pointer(obj.RawVTable))[i]
}
