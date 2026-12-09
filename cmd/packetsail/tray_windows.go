package main

import (
	"errors"
	"fmt"
	"log"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	wmNull         = 0x0000
	wmClose        = 0x0010
	wmContextMenu  = 0x007B
	wmLeftButtonUp = 0x0202
	wmTray         = 0x8001
	ninKeySelect   = 0x0401

	nimAdd        = 0
	nimDelete     = 2
	nimSetVersion = 4
	nifMessage    = 1
	nifIcon       = 2
	nifTip        = 4
	nifShowTip    = 0x80
	trayVersion   = 4

	tpmRightButton = 0x0002
	tpmBottomAlign = 0x0020
	tpmNoNotify    = 0x0080
	tpmReturnCmd   = 0x0100
	exitMenuID     = 1
	idiApplication = 32512
)

var (
	user32                = syscall.NewLazyDLL("user32.dll")
	shell32               = syscall.NewLazyDLL("shell32.dll")
	kernel32              = syscall.NewLazyDLL("kernel32.dll")
	getModuleHandle       = kernel32.NewProc("GetModuleHandleW")
	registerClass         = user32.NewProc("RegisterClassW")
	unregisterClass       = user32.NewProc("UnregisterClassW")
	createWindow          = user32.NewProc("CreateWindowExW")
	destroyWindow         = user32.NewProc("DestroyWindow")
	defWindowProc         = user32.NewProc("DefWindowProcW")
	registerWindowMessage = user32.NewProc("RegisterWindowMessageW")
	postMessage           = user32.NewProc("PostMessageW")
	postQuitMessage       = user32.NewProc("PostQuitMessage")
	getMessage            = user32.NewProc("GetMessageW")
	translateMessage      = user32.NewProc("TranslateMessage")
	dispatchMessage       = user32.NewProc("DispatchMessageW")
	loadIcon              = user32.NewProc("LoadIconW")
	getCursorPos          = user32.NewProc("GetCursorPos")
	createPopupMenu       = user32.NewProc("CreatePopupMenu")
	appendMenu            = user32.NewProc("AppendMenuW")
	destroyMenu           = user32.NewProc("DestroyMenu")
	setForegroundWindow   = user32.NewProc("SetForegroundWindow")
	trackPopupMenu        = user32.NewProc("TrackPopupMenu")
	endMenu               = user32.NewProc("EndMenu")
	shellNotifyIcon       = shell32.NewProc("Shell_NotifyIconW")
)

// These types mirror WNDCLASSW, POINT, MSG and NOTIFYICONDATAW.
type windowClass struct {
	style                   uint32
	windowProc              uintptr
	classExtra, windowExtra int32
	instance, icon, cursor  uintptr
	background              uintptr
	menuName, className     *uint16
}

type screenPoint struct{ x, y int32 }

type windowMessage struct {
	window         uintptr
	message        uint32
	wParam, lParam uintptr
	time           uint32
	point          screenPoint
	private        uint32
}

type notificationIcon struct {
	size      uint32
	window    uintptr
	id        uint32
	flags     uint32
	callback  uint32
	icon      uintptr
	tip       [128]uint16
	state     uint32
	stateMask uint32
	info      [256]uint16
	version   uint32
	infoTitle [64]uint16
	infoFlags uint32
	guid      [16]byte
	balloon   uintptr
}

func (icon *notificationIcon) add() error {
	if result, _, _ := shellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(icon))); result == 0 {
		return errors.New("Windows could not add the PacketSail tray icon")
	}
	if result, _, _ := shellNotifyIcon.Call(nimSetVersion, uintptr(unsafe.Pointer(icon))); result == 0 {
		icon.remove()
		return errors.New("Windows could not set the PacketSail tray icon version")
	}
	return nil
}

func (icon *notificationIcon) remove() {
	shellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(icon)))
}

func startTray(onExit func()) (func(), error) {
	ready := make(chan uintptr)
	done := make(chan struct{})
	failure := make(chan error, 1)
	go func() {
		defer close(done)
		if err := runTray(ready, onExit); err != nil {
			failure <- err
			return
		}
		onExit()
	}()

	select {
	case window := <-ready:
		return func() {
			select {
			case <-done:
				return
			default:
				postMessage.Call(window, wmClose, 0, 0)
			}
			<-done
		}, nil
	case err := <-failure:
		return nil, err
	}
}

func runTray(ready chan<- uintptr, onExit func()) error {
	// All window and menu calls belong to the thread that owns the message loop.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	menu, _, err := createPopupMenu.Call()
	if menu == 0 {
		return fmt.Errorf("create Exit menu: %w", err)
	}
	defer destroyMenu.Call(menu)
	exitLabel, _ := syscall.UTF16PtrFromString("Exit")
	if ok, _, err := appendMenu.Call(menu, 0, exitMenuID, uintptr(unsafe.Pointer(exitLabel))); ok == 0 {
		return fmt.Errorf("add Exit to the menu: %w", err)
	}

	icon := notificationIcon{id: 1, callback: wmTray, flags: nifMessage | nifIcon | nifTip | nifShowTip, version: trayVersion}
	icon.size = uint32(unsafe.Sizeof(icon))
	icon.icon, _, err = loadIcon.Call(0, idiApplication)
	if icon.icon == 0 {
		return fmt.Errorf("load tray icon: %w", err)
	}
	tooltip, _ := syscall.UTF16FromString("PacketSail")
	copy(icon.tip[:], tooltip)

	taskbarName, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	taskbarCreated, _, err := registerWindowMessage.Call(uintptr(unsafe.Pointer(taskbarName)))
	if taskbarCreated == 0 {
		return fmt.Errorf("register taskbar restart notification: %w", err)
	}

	menuOpen := false
	windowProc := syscall.NewCallback(func(window, message, wParam, lParam uintptr) uintptr {
		switch message {
		case wmTray:
			if menuOpen {
				return 0
			}
			point := screenPoint{x: int32(int16(wParam)), y: int32(int16(wParam >> 16))}
			switch uint16(lParam) {
			case wmLeftButtonUp, ninKeySelect:
			case wmContextMenu:
				getCursorPos.Call(uintptr(unsafe.Pointer(&point)))
			default:
				return 0
			}

			menuOpen = true
			setForegroundWindow.Call(window)
			selected, _, _ := trackPopupMenu.Call(menu, tpmReturnCmd|tpmNoNotify|tpmRightButton|tpmBottomAlign,
				uintptr(point.x), uintptr(point.y), 0, window, 0)
			menuOpen = false
			// Let subsequent popups dismiss when the user clicks outside the menu.
			postMessage.Call(window, wmNull, 0, 0)
			if selected == exitMenuID {
				onExit()
			}
			return 0
		case taskbarCreated:
			if icon.window != 0 {
				if err := icon.add(); err != nil {
					log.Printf("Restore tray icon: %v", err)
					onExit()
				}
			}
			return 0
		case wmClose:
			if menuOpen {
				endMenu.Call()
			}
			postQuitMessage.Call(0)
			return 0
		}
		result, _, _ := defWindowProc.Call(window, message, wParam, lParam)
		return result
	})

	className, _ := syscall.UTF16PtrFromString("PacketSailTrayWindow")
	instance, _, err := getModuleHandle.Call(0)
	if instance == 0 {
		return fmt.Errorf("get PacketSail module handle: %w", err)
	}
	class := windowClass{windowProc: windowProc, instance: instance, className: className}
	if atom, _, err := registerClass.Call(uintptr(unsafe.Pointer(&class))); atom == 0 {
		return fmt.Errorf("register tray window class: %w", err)
	}
	defer func() {
		unregisterClass.Call(uintptr(unsafe.Pointer(className)), instance)
	}()

	// A hidden top-level window receives broadcasts such as TaskbarCreated.
	window, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(className)), 0, 0, 0, 0, 0, 0, 0, 0, instance, 0)
	if window == 0 {
		return fmt.Errorf("create tray message window: %w", err)
	}
	defer destroyWindow.Call(window)
	icon.window = window
	if err := icon.add(); err != nil {
		return err
	}
	defer icon.remove()

	ready <- window
	var message windowMessage
	for {
		result, _, err := getMessage.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
		switch int32(result) {
		case 0:
			return nil
		case -1:
			log.Printf("Read tray window message: %v", err)
			return nil
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&message)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&message)))
	}
}
