package main

import (
	"os"
	"syscall"
	"unsafe"
)

// --- terminal plumbing (Linux, no external deps) ---

const (
	tiocgwinsz = 0x5413
	tiocgets   = 0x5401
	tiocsets   = 0x5402
)

type winsize struct {
	row, col, xpixel, ypixel uint16
}

type termios struct {
	Iflag, Oflag, Cflag, Lflag uint32
	Line                       uint8
	Cc                         [32]uint8
	Ispeed, Ospeed             uint32
}

func ioctl(fd uintptr, req uintptr, arg unsafe.Pointer) error {
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(arg))
	if e != 0 {
		return e
	}
	return nil
}

func terminalSize() (cols, rows, cellW, cellH int, err error) {
	var ws winsize
	if err = ioctl(os.Stdout.Fd(), tiocgwinsz, unsafe.Pointer(&ws)); err != nil {
		return 0, 0, 0, 0, err
	}
	cols, rows = int(ws.col), int(ws.row)
	if ws.xpixel > 0 && ws.ypixel > 0 && cols > 0 && rows > 0 {
		cellW, cellH = int(ws.xpixel)/cols, int(ws.ypixel)/rows
	}
	return cols, rows, cellW, cellH, nil
}

// enterRaw switches the terminal on fd into raw mode with the given VMIN/VTIME
// (in 0.1 s units) read semantics and returns the previous settings.
func enterRaw(fd uintptr, vmin, vtime byte) (*termios, error) {
	old, err := tcGet(fd)
	if err != nil {
		return nil, err
	}
	raw := *old
	raw.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP |
		syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	raw.Oflag &^= syscall.OPOST
	raw.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Cflag &^= syscall.CSIZE | syscall.PARENB
	raw.Cflag |= syscall.CS8
	raw.Cc[syscall.VMIN] = vmin
	raw.Cc[syscall.VTIME] = vtime
	if err := tcSet(fd, &raw); err != nil {
		tcSet(fd, old)
		return nil, err
	}
	return old, nil
}

// savedTermios holds the terminal settings to restore on exit while the
// interactive key reader keeps stdin in raw mode.
var savedTermios *termios

func restoreTermios() {
	if savedTermios != nil {
		tcSet(os.Stdin.Fd(), savedTermios)
		savedTermios = nil
	}
}

func tcGet(fd uintptr) (*termios, error) {
	var t termios
	if err := ioctl(fd, tiocgets, unsafe.Pointer(&t)); err != nil {
		return nil, err
	}
	return &t, nil
}

func tcSet(fd uintptr, t *termios) error {
	return ioctl(fd, tiocsets, unsafe.Pointer(t))
}
