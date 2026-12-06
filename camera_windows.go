//go:build windows

package main

import (
	"bytes"
	_ "embed"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

//go:embed cam/loanercam.dll
var camDLL []byte

const camCLSID = `{6C6F616E-6572-4A8E-9B1D-2F7A3C5E8D41}`

var errCamBusy = errors.New("Another copy of loaner is already using the camera.")

type camera struct {
	dll    *windows.DLL
	handle uintptr
	send   *windows.Proc
	inUse  *windows.Proc
	del    *windows.Proc
}

func camSupported() bool { return true }

func camPath(dir string) string { return filepath.Join(dir, "loanercam.dll") }

func placeCamDLL(dir string) error {
	path := camPath(dir)
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, camDLL) {
		return nil
	}
	return os.WriteFile(path, camDLL, 0o644)
}

func camInstalled(dir string) bool {
	k, err := registry.OpenKey(registry.CLASSES_ROOT, `CLSID\`+camCLSID+`\InprocServer32`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetStringValue("")
	return err == nil && strings.EqualFold(filepath.Clean(v), filepath.Clean(camPath(dir)))
}

func openCamera(dir string) (*camera, error) {
	dll, err := windows.LoadDLL(camPath(dir))
	if err != nil {
		return nil, err
	}
	c := &camera{dll: dll}
	procs := map[string]**windows.Proc{"scSendFrame": &c.send, "scIsConnected": &c.inUse, "scDeleteCamera": &c.del}
	for name, p := range procs {
		if *p, err = dll.FindProc(name); err != nil {
			dll.Release()
			return nil, err
		}
	}
	create, err := dll.FindProc("scCreateCamera")
	if err != nil {
		dll.Release()
		return nil, err
	}
	c.handle, _, _ = create.Call(uintptr(outW), uintptr(outH), 0)
	if c.handle == 0 {
		dll.Release()
		return nil, errCamBusy
	}
	return c, nil
}

func (c *camera) Send(bgr []byte) {
	c.send.Call(c.handle, uintptr(unsafe.Pointer(&bgr[0])))
	runtime.KeepAlive(bgr)
}

func (c *camera) InUse() bool {
	r, _, _ := c.inUse.Call(c.handle)
	return r&0xff != 0
}

func (c *camera) Close() {
	c.del.Call(c.handle)
	c.dll.Release()
}

func installCamera(dir string, add bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	flag := "--register"
	if !add {
		flag = "--unregister"
	}
	args := flag + ` "` + camPath(dir) + `"`
	return windows.ShellExecute(0, windows.StringToUTF16Ptr("runas"), windows.StringToUTF16Ptr(exe), windows.StringToUTF16Ptr(args), nil, windows.SW_HIDE)
}

func runRegister(path string, add bool) int {
	windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED)
	dll, err := windows.LoadDLL(path)
	if err != nil {
		return 1
	}
	defer dll.Release()
	name := "DllRegisterServer"
	if !add {
		name = "DllUnregisterServer"
	}
	proc, err := dll.FindProc(name)
	if err != nil {
		return 1
	}
	if hr, _, _ := proc.Call(); int32(hr) < 0 {
		return 2
	}
	return 0
}

func declined(err error) bool {
	return errors.Is(err, windows.ERROR_CANCELLED)
}
