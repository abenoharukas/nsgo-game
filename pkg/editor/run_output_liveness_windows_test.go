//go:build windows

package editor_test

import (
	"errors"
	"syscall"
)

// testProcessAlive reports whether pid is a process that has not exited. os.FindProcess cannot tell on Windows: it opens a handle to any process object that still exists, an exited one included, and the handle it keeps until garbage collection holds that object, and with it the PID, alive.
func testProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	h, err := syscall.OpenProcess(syscall.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		// Access denied still means a process holds the PID.
		return errors.Is(err, syscall.ERROR_ACCESS_DENIED)
	}
	defer syscall.CloseHandle(h)
	ev, _ := syscall.WaitForSingleObject(h, 0)
	return ev == uint32(syscall.WAIT_TIMEOUT)
}
