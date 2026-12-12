//go:build windows && amd64

package rfb

import (
	"context"
	"errors"
	"os"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user       = windows.NewLazySystemDLL("user32.dll")
	gdi        = windows.NewLazySystemDLL("gdi32.dll")
	errDesktop = errors.New("interactive console unavailable")
)

//go:uintptrescapes
func win(fn string, args ...uintptr) uintptr {
	v, _, _ := user.NewProc(fn).Call(args...)
	return v
}

//go:uintptrescapes
func graphics(fn string, args ...uintptr) uintptr {
	v, _, _ := gdi.NewProc(fn).Call(args...)
	return v
}

type consolePipe struct{}

func (consolePipe) Read(p []byte) (int, error)  { return os.Stdin.Read(p) }
func (consolePipe) Write(p []byte) (int, error) { return os.Stdout.Write(p) }
func (consolePipe) Close() error                { return errors.Join(os.Stdin.Close(), os.Stdout.Close()) }

type console struct {
	session       uint32
	width, height uintptr
	pixels        []byte
	buttons       byte
	held          map[uint32]uint16
}

func (c *console) unlocked() bool {
	if windows.WTSGetActiveConsoleSessionId() != c.session {
		return false
	}
	desktop := win("OpenInputDesktop", 0, 0, 1)
	if desktop == 0 {
		return false
	}
	defer win("CloseDesktop", desktop)
	var name [64]uint16
	var needed uint32
	return win("GetUserObjectInformationW", desktop, 2, uintptr(unsafe.Pointer(&name[0])), unsafe.Sizeof(name), uintptr(unsafe.Pointer(&needed))) != 0 && windows.UTF16ToString(name[:]) == "Default"
}

// RunConsole is an interactive child of the target UI. Only inherited pipes
// carry RFB. Session 0, elevated processes and secure desktops are ineligible.
// The native prompt also protects against invoking the helper by itself.
func RunConsole(control bool) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	c := &console{held: map[uint32]uint16{}}
	if windows.ProcessIdToSessionId(uint32(os.Getpid()), &c.session) != nil || c.session == 0 || windows.GetCurrentProcessToken().IsElevated() || !c.unlocked() {
		return errDesktop
	}
	for _, f := range []*os.File{os.Stdin, os.Stdout} {
		typ, err := windows.GetFileType(windows.Handle(f.Fd()))
		if err != nil || typ != windows.FILE_TYPE_PIPE {
			return errDesktop
		}
	}
	win("SetProcessDPIAware")
	question := "Разрешить просмотр основного экрана в этом сеансе EndlessNet?"
	label := "EndlessNet · Просмотр · Остановить"
	if control {
		question = "Разрешить просмотр основного экрана и управление мышью и клавиатурой в этом сеансе EndlessNet?"
		label = "EndlessNet · Управление · Остановить"
	}
	title, _ := windows.UTF16PtrFromString("EndlessNet · Удалённая помощь")
	text, _ := windows.UTF16PtrFromString(question)
	answer, err := windows.MessageBox(0, text, title, windows.MB_YESNO|windows.MB_DEFBUTTON2|windows.MB_TOPMOST)
	if err != nil || answer != 6 /* IDYES */ || !c.unlocked() {
		return errDesktop
	}
	c.width, c.height = win("GetSystemMetrics", 0), win("GetSystemMetrics", 1)
	if c.width == 0 || c.height == 0 || c.width > 8192 || c.height > 8192 || c.width*c.height > 1<<24 {
		return errDesktop
	}
	c.pixels = make([]byte, 4*c.width*c.height)
	class, _ := windows.UTF16PtrFromString("BUTTON")
	caption, _ := windows.UTF16PtrFromString(label)
	// WS_EX_TOPMOST | WS_EX_TOOLWINDOW, WS_POPUP | WS_VISIBLE.
	hwnd := win("CreateWindowExW", 0x88, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(caption)), 0x90000000, (c.width-min(360, c.width))/2, 0, min(360, c.width), 40, 0, 0, 0, 0)
	runtime.KeepAlive(class)
	runtime.KeepAlive(caption)
	if hwnd == 0 {
		return errDesktop
	}
	defer win("DestroyWindow", hwnd)
	win("UpdateWindow", hwnd)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer clear(c.pixels)
		err := Serve(ctx, consolePipe{}, c, uint16(c.width), uint16(c.height), control)
		c.release()
		done <- err
	}()
	// Do not leave an interactive helper running if synchronous pipe I/O
	// cannot be interrupted by Close. Returning exits this dedicated process.
	shutdown := func() error {
		cancel()
		select {
		case err := <-done:
			return err
		case <-time.After(150 * time.Millisecond):
			return context.Canceled
		}
	}
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case err := <-done:
			return err
		case <-ticker.C:
			var msg struct {
				window  uintptr
				id      uint32
				wp, lp  uintptr
				stamp   uint32
				x, y    int32
				private uint32
			}
			for win("PeekMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 1) != 0 {
				switch msg.id {
				case 0x201, 0x10, 0x12, 0x100:
					return shutdown()
				}
				win("TranslateMessage", uintptr(unsafe.Pointer(&msg)))
				win("DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
			}
			if win("IsWindowVisible", hwnd) == 0 || win("IsIconic", hwnd) != 0 || !c.unlocked() {
				return shutdown()
			}
		}
	}
}

func (c *console) BeginFrame(ctx context.Context) error {
	if ctx.Err() != nil || !c.unlocked() || win("GetSystemMetrics", 0) != c.width || win("GetSystemMetrics", 1) != c.height {
		return errDesktop
	}
	dc := win("GetDC", 0)
	if dc == 0 {
		return errDesktop
	}
	defer win("ReleaseDC", 0, dc)
	mem := graphics("CreateCompatibleDC", dc)
	if mem == 0 {
		return errDesktop
	}
	defer graphics("DeleteDC", mem)
	bitmap := graphics("CreateCompatibleBitmap", dc, c.width, c.height)
	if bitmap == 0 {
		return errDesktop
	}
	defer graphics("DeleteObject", bitmap)
	old := graphics("SelectObject", mem, bitmap)
	if old == 0 {
		return errDesktop
	}
	copied := graphics("BitBlt", mem, 0, 0, c.width, c.height, dc, 0, 0, 0x00cc0020)
	if copied != 0 && ctx.Err() == nil {
		drawCursor(mem, c.width, c.height)
	}
	graphics("SelectObject", mem, old)
	if copied == 0 {
		return errDesktop
	}
	info := [11]uint32{40, uint32(c.width), uint32(-int32(c.height)), 1 | 32<<16}
	rows := graphics("GetDIBits", mem, bitmap, 0, c.height, uintptr(unsafe.Pointer(&c.pixels[0])), uintptr(unsafe.Pointer(&info[0])), 0)
	if rows != c.height || !c.unlocked() {
		return errDesktop
	}
	return nil
}

// The visible pointer is part of the shared view, including in view-only mode.
// Use a borrowed cursor handle and free only the bitmaps returned by GetIconInfo.
func drawCursor(dc, width, height uintptr) {
	var ci struct {
		size, flags uint32
		handle      uintptr
		x, y        int32
	}
	ci.size = uint32(unsafe.Sizeof(ci))
	if win("GetCursorInfo", uintptr(unsafe.Pointer(&ci))) == 0 || ci.flags != 1 || ci.handle == 0 || uintptr(ci.x) >= width || uintptr(ci.y) >= height {
		return
	}
	var icon struct {
		isIcon      uint32
		x, y        uint32
		mask, color uintptr
	}
	if win("GetIconInfo", ci.handle, uintptr(unsafe.Pointer(&icon))) == 0 {
		return
	}
	if icon.mask != 0 {
		defer graphics("DeleteObject", icon.mask)
	}
	if icon.color != 0 {
		defer graphics("DeleteObject", icon.color)
	}
	win("DrawIconEx", dc, uintptr(ci.x-int32(icon.x)), uintptr(ci.y-int32(icon.y)), ci.handle, 0, 0, 0, 0, 3)
}

func (c *console) Row(ctx context.Context, x, y uint16, b []byte) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	i := 4 * (int(y)*int(c.width) + int(x))
	copy(b, c.pixels[i:i+len(b)])
	return nil
}
