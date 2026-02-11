//go:build windows

package input

import (
	"errors"
	"log"
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
	"gopad/internal/exec"
)

const (
	RIM_TYPEKEYBOARD   = 1
	RIDI_DEVICENAME   = 0x20000007
	RIDI_DEVICEINFO   = 0x2000000b
	RID_HEADER        = 0x10000000
	RID_INPUT         = 0x10000003
	RI_KEY_BREAK      = 0x01
	RIDEV_INPUTSINK   = 0x00000100
	WM_INPUT          = 0x00FF
	WH_KEYBOARD_LL    = 13
	WM_USER_KEY       = 0x8000 + 1
	INPUT_KEYBOARD    = 1
	KEYEVENTF_KEYUP   = 0x0002
	KEYEVENTF_SCANCODE = 0x0008
	WM_QUIT           = 0x0012
)

var (
	user32                       = windows.NewLazySystemDLL("user32.dll")
	procGetRawInputDeviceList    = user32.NewProc("GetRawInputDeviceList")
	procGetRawInputDeviceInfo    = user32.NewProc("GetRawInputDeviceInfoW")
	procRegisterRawInputDevices  = user32.NewProc("RegisterRawInputDevices")
	procGetRawInputData          = user32.NewProc("GetRawInputData")
	procSetWindowsHookEx         = user32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx      = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx           = user32.NewProc("CallNextHookEx")
	procSendInput                = user32.NewProc("SendInput")
	procPostMessageW             = user32.NewProc("PostMessageW")
	procCreateWindowExW          = user32.NewProc("CreateWindowExW")
	procDefWindowProcW           = user32.NewProc("DefWindowProcW")
	procRegisterClassExW         = user32.NewProc("RegisterClassExW")
	procGetMessageW              = user32.NewProc("GetMessageW")
	procTranslateMessage         = user32.NewProc("TranslateMessage")
	procDispatchMessageW         = user32.NewProc("DispatchMessageW")
	procDestroyWindow            = user32.NewProc("DestroyWindow")
	procGetModuleHandleW         = user32.NewProc("GetModuleHandleW")
)

type rawInputDeviceList struct {
	HDevice uintptr
	Type    uint32
}

type rawInputDevice struct {
	UsagePage uint16
	Usage     uint16
	Flags     uint32
	Target    windows.HWND
}

type rawInputHeader struct {
	Type   uint32
	Size   uint32
	Device uintptr
}

type rawInput struct {
	Header rawInputHeader
	Data   [40]byte
}

// rawKeyboard is the keyboard part of RAWINPUT.data (after header).
type rawKeyboard struct {
	MakeCode          uint16
	Flags             uint16
	Reserved          uint16
	VKey              uint16
	Message           uint32
	ExtraInformation  uint32
}

type kbdLLHookStruct struct {
	VkCode    uint32
	ScanCode  uint32
	Flags     uint32
	Time      uint32
	ExtraInfo uintptr
}

type keyInput struct {
	Type uint32
	Ki   struct {
		VkCode    uint16
		ScanCode  uint16
		Flags     uint32
		Time      uint32
		ExtraInfo uintptr
	}
}

type windowsListener struct {
	mu                  sync.Mutex
	deviceID            string
	mappings            map[string]string
	stopCh              chan struct{}
	hwnd                windows.HWND
	hook                uintptr
	pendingKey          *keyInput
	pendingMu           sync.Mutex
	onKeyPressed        KeyPressedFunc
	isDetectionMode     bool
	detectionCallback   func(DeviceInfo)
	detectionResultCh   chan DeviceInfo
}

func NewListener() Listener {
	return &windowsListener{}
}

func (l *windowsListener) ListDevices() ([]DeviceInfo, error) {
	var num uint32
	r, _, _ := procGetRawInputDeviceList.Call(0, uintptr(unsafe.Pointer(&num)), unsafe.Sizeof(rawInputDeviceList{}))
	if r == 0xFFFFFFFF {
		return nil, windows.GetLastError()
	}
	if num == 0 {
		return []DeviceInfo{}, nil
	}
	buf := make([]rawInputDeviceList, num)
	r, _, _ = procGetRawInputDeviceList.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&num)), unsafe.Sizeof(rawInputDeviceList{}))
	if r == 0xFFFFFFFF {
		return nil, windows.GetLastError()
	}
	var out []DeviceInfo
	for i := uint32(0); i < num; i++ {
		if buf[i].Type != RIM_TYPEKEYBOARD {
			continue
		}
		var nameSize uint32
		procGetRawInputDeviceInfo.Call(buf[i].HDevice, uintptr(RIDI_DEVICENAME), 0, uintptr(unsafe.Pointer(&nameSize)))
		if nameSize == 0 {
			continue
		}
		nameBuf := make([]uint16, nameSize)
		r, _, _ = procGetRawInputDeviceInfo.Call(buf[i].HDevice, uintptr(RIDI_DEVICENAME), uintptr(unsafe.Pointer(&nameBuf[0])), uintptr(unsafe.Pointer(&nameSize)))
		if r == 0 || r == 0xFFFFFFFF {
			continue
		}
		path := windows.UTF16ToString(nameBuf)
		out = append(out, DeviceInfo{ID: path, Name: path, Path: path})
	}
	return out, nil
}

func (l *windowsListener) SetKeyPressedCallback(f KeyPressedFunc) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.onKeyPressed = f
}

func (l *windowsListener) StartListening(deviceID string, mappings map[string]string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.stopCh != nil {
		l.StopListening()
	}
	l.deviceID = deviceID
	l.mappings = mappings
	l.isDetectionMode = false
	l.detectionCallback = nil
	l.stopCh = make(chan struct{})
	go l.runMessageLoop()
	return nil
}

func (l *windowsListener) StartDeviceDetection(onDetected func(DeviceInfo)) error {
	l.mu.Lock()
	if l.stopCh != nil {
		l.mu.Unlock()
		return errors.New("stop listening before detecting device")
	}
	l.isDetectionMode = true
	l.detectionCallback = onDetected
	l.detectionResultCh = make(chan DeviceInfo, 1)
	l.stopCh = make(chan struct{})
	l.mu.Unlock()
	go l.runDetectionReader(onDetected)
	go l.runMessageLoop()
	return nil
}

func (l *windowsListener) StopDeviceDetection() error {
	l.mu.Lock()
	hwnd := l.hwnd
	isDet := l.isDetectionMode
	l.mu.Unlock()
	if isDet && hwnd != 0 {
		procPostMessageW.Call(uintptr(hwnd), WM_QUIT, 0, 0)
	}
	return nil
}

// runDetectionReader runs in a normal goroutine and calls onDetected for each device received.
// This avoids invoking app code from the Windows message-loop thread (which can crash).
func (l *windowsListener) runDetectionReader(onDetected func(DeviceInfo)) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("gopad: device detection callback panic: %v", r)
		}
	}()
	for info := range l.detectionResultCh {
		onDetected(info)
	}
}

type wndClassExW struct {
	Size, Style                       uint32
	WndProc                            uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Bg         uintptr
	MenuName, ClassName                *uint16
	IconSm                             uintptr
}

func (l *windowsListener) runMessageLoop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	setCurrentListener(l)
	className, _ := windows.UTF16PtrFromString("GoPadInput")
	mod, _, _ := procGetModuleHandleW.Call(0)
	wc := wndClassExW{
		Size:     uint32(unsafe.Sizeof(wndClassExW{})),
		Style:    0,
		WndProc:  windows.NewCallback(wndProc),
		Instance: mod,
		ClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	hwnd, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(className)), 0, 0x80000000, 0, 0, 0, 0, 0, mod, 0)
	if hwnd == 0 {
		return
	}
	l.mu.Lock()
	l.hwnd = windows.HWND(hwnd)
	l.mu.Unlock()
	rid := []rawInputDevice{{UsagePage: 1, Usage: 6, Flags: RIDEV_INPUTSINK, Target: windows.HWND(hwnd)}}
	procRegisterRawInputDevices.Call(uintptr(unsafe.Pointer(&rid[0])), 1, unsafe.Sizeof(rawInputDevice{}))
	// During detection, do not install the hook. The hook runs on the foreground thread (often Wails main thread)
	// and can crash. We get key data from raw input (WM_INPUT) instead.
	l.mu.Lock()
	inDetection := l.isDetectionMode
	l.mu.Unlock()
	if !inDetection {
		hook, _, _ := procSetWindowsHookEx.Call(WH_KEYBOARD_LL, windows.NewCallback(lowLevelKeyboardProc), mod, 0)
		l.hook = hook
	}
	var msg struct{ Hwnd, Message, WParam, LParam uintptr }
	for {
		select {
		case <-l.stopCh:
			goto done
		default:
		}
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if r == 0 || r == ^uintptr(0) {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
done:
	if l.hook != 0 {
		procUnhookWindowsHookEx.Call(l.hook)
		l.hook = 0
	}
	procDestroyWindow.Call(hwnd)
	l.mu.Lock()
	l.hwnd = 0
	l.stopCh = nil
	if l.detectionResultCh != nil {
		close(l.detectionResultCh)
		l.detectionResultCh = nil
	}
	currentWindowsListener = nil
	l.mu.Unlock()
}

func (l *windowsListener) StopListening() error {
	l.mu.Lock()
	ch := l.stopCh
	hwnd := l.hwnd
	l.mu.Unlock()
	if ch != nil {
		close(ch)
		procPostMessageW.Call(uintptr(hwnd), WM_QUIT, 0, 0)
		l.mu.Lock()
		l.stopCh = nil
		l.hwnd = 0
		l.mu.Unlock()
	}
	return nil
}

var currentWindowsListener *windowsListener

func setCurrentListener(l *windowsListener) { currentWindowsListener = l }

func lowLevelKeyboardProc(code int, wParam uintptr, lParam uintptr) uintptr {
	if code >= 0 && currentWindowsListener != nil {
		kbd := (*kbdLLHookStruct)(unsafe.Pointer(lParam))
		ki := &keyInput{Type: INPUT_KEYBOARD}
		ki.Ki.VkCode = uint16(kbd.VkCode)
		ki.Ki.ScanCode = uint16(kbd.ScanCode)
		ki.Ki.Flags = kbd.Flags
		ki.Ki.Time = kbd.Time
		ki.Ki.ExtraInfo = kbd.ExtraInfo
		if wParam == 1 {
			ki.Ki.Flags |= KEYEVENTF_KEYUP
		}
		currentWindowsListener.pendingMu.Lock()
		currentWindowsListener.pendingKey = ki
		currentWindowsListener.pendingMu.Unlock()
		procPostMessageW.Call(uintptr(currentWindowsListener.hwnd), WM_USER_KEY, wParam, lParam)
		return 1
	}
	if currentWindowsListener != nil && currentWindowsListener.hook != 0 {
		r, _, _ := procCallNextHookEx.Call(uintptr(currentWindowsListener.hook), uintptr(code), wParam, lParam)
		return r
	}
	return 0
}

func wndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	l := currentWindowsListener
	if l == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
		return r
	}
	switch msg {
	case WM_USER_KEY:
		return 0
	case WM_INPUT:
		var raw rawInput
		size := uint32(unsafe.Sizeof(raw))
		r, _, _ := procGetRawInputData.Call(lParam, uintptr(RID_INPUT), uintptr(unsafe.Pointer(&raw)), uintptr(unsafe.Pointer(&size)))
		if r == 0 || r == 0xFFFFFFFF {
			l.pendingMu.Lock()
			pending := l.pendingKey
			l.pendingKey = nil
			l.pendingMu.Unlock()
			if pending != nil && !l.isDetectionMode {
				reInject(pending)
			}
			r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
			return r
		}
		l.mu.Lock()
		isDet := l.isDetectionMode
		l.mu.Unlock()
		if isDet {
			// Detection mode: no hook was installed. Get key from raw input only (Linux-like).
			if raw.Header.Type == RIM_TYPEKEYBOARD {
				kb := (*rawKeyboard)(unsafe.Pointer(&raw.Data[0]))
				keyUp := kb.Flags&RI_KEY_BREAK != 0
				keyID := scancodeToKeyID(kb.MakeCode, keyUp)
				if keyID != "" && !keyUp {
					var nameSize uint32
					procGetRawInputDeviceInfo.Call(raw.Header.Device, uintptr(RIDI_DEVICENAME), 0, uintptr(unsafe.Pointer(&nameSize)))
					if nameSize > 0 {
						nameBuf := make([]uint16, nameSize)
						procGetRawInputDeviceInfo.Call(raw.Header.Device, uintptr(RIDI_DEVICENAME), uintptr(unsafe.Pointer(&nameBuf[0])), uintptr(unsafe.Pointer(&nameSize)))
						devPath := windows.UTF16ToString(nameBuf)
						l.mu.Lock()
						l.isDetectionMode = false
						l.detectionCallback = nil
						ch := l.detectionResultCh
						l.mu.Unlock()
						select {
						case ch <- DeviceInfo{ID: devPath, Name: devPath, Path: devPath}:
						default:
						}
						procPostMessageW.Call(uintptr(hwnd), WM_QUIT, 0, 0)
					}
				}
			}
			return 0
		}
		// Normal listening: use pending key from hook.
		l.pendingMu.Lock()
		pending := l.pendingKey
		l.pendingKey = nil
		l.pendingMu.Unlock()
		var nameSize uint32
		procGetRawInputDeviceInfo.Call(raw.Header.Device, uintptr(RIDI_DEVICENAME), 0, uintptr(unsafe.Pointer(&nameSize)))
		if nameSize > 0 {
			nameBuf := make([]uint16, nameSize)
			procGetRawInputDeviceInfo.Call(raw.Header.Device, uintptr(RIDI_DEVICENAME), uintptr(unsafe.Pointer(&nameBuf[0])), uintptr(unsafe.Pointer(&nameSize)))
			devPath := windows.UTF16ToString(nameBuf)
			l.mu.Lock()
			deviceID := l.deviceID
			mappings := l.mappings
			l.mu.Unlock()
			if devPath == deviceID && pending != nil {
				keyID := scancodeToKeyID(pending.Ki.ScanCode, pending.Ki.Flags&KEYEVENTF_KEYUP != 0)
				if keyID != "" && pending.Ki.Flags&KEYEVENTF_KEYUP == 0 {
					l.mu.Lock()
					cb := l.onKeyPressed
					l.mu.Unlock()
					if cb != nil {
						cb(keyID)
					}
					cmd := mappings[keyID]
					if cmd != "" {
						exec.Run(cmd)
					}
				}
			} else if pending != nil {
				reInject(pending)
			}
		} else if pending != nil {
			reInject(pending)
		}
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}

func reInject(ki *keyInput) {
	in := []struct {
		Type uint32
		Ki   struct {
			VkCode    uint16
			ScanCode  uint16
			Flags     uint32
			Time      uint32
			ExtraInfo uintptr
		}
	}{{Type: INPUT_KEYBOARD, Ki: ki.Ki}}
	procSendInput.Call(1, uintptr(unsafe.Pointer(&in[0])), unsafe.Sizeof(in[0]))
}

func scancodeToKeyID(scanCode uint16, keyUp bool) string {
	if keyUp {
		return ""
	}
	sc := uint32(scanCode)
	m := map[uint32]string{
		0x52: "Numpad0", 0x4f: "Numpad1", 0x50: "Numpad2", 0x51: "Numpad3",
		0x4b: "Numpad4", 0x4c: "Numpad5", 0x4d: "Numpad6", 0x47: "Numpad7",
		0x48: "Numpad8", 0x49: "Numpad9", 0x53: "NumpadDecimal", 0x9c: "NumpadEnter",
		0x4e: "NumpadAdd", 0x4a: "NumpadSubtract", 0x37: "NumpadMultiply", 0x35: "NumpadDivide",
		0x45: "NumLock",
	}
	return m[sc]
}
