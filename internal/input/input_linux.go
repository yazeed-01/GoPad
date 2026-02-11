//go:build linux

package input

import (
	"sync"

	"github.com/holoplot/go-evdev"
	"gopad/internal/exec"
)

type linuxListener struct {
	mu               sync.Mutex
	device           *evdev.InputDevice
	stopCh           chan struct{}
	mappings         map[string]string
	onKeyPressed     KeyPressedFunc
	detectionMu         sync.Mutex
	detectionStopCh      chan struct{}
	detectionCloseOnce   *sync.Once
	detectionDevices     []*evdev.InputDevice
	detectionInfos       []DeviceInfo
}

// NewListener returns the Linux evdev-based listener.
func NewListener() Listener {
	return &linuxListener{}
}

// evdev key code -> normalized PhysicalKey id (for config/UI)
var evdevToKeyID = map[evdev.EvCode]string{
	evdev.KEY_KP0: "Numpad0", evdev.KEY_KP1: "Numpad1", evdev.KEY_KP2: "Numpad2",
	evdev.KEY_KP3: "Numpad3", evdev.KEY_KP4: "Numpad4", evdev.KEY_KP5: "Numpad5",
	evdev.KEY_KP6: "Numpad6", evdev.KEY_KP7: "Numpad7", evdev.KEY_KP8: "Numpad8",
	evdev.KEY_KP9: "Numpad9",
	evdev.KEY_KPDOT:    "NumpadDecimal",
	evdev.KEY_KPENTER:  "NumpadEnter",
	evdev.KEY_KPPLUS:   "NumpadAdd",
	evdev.KEY_KPMINUS:  "NumpadSubtract",
	evdev.KEY_KPASTERISK: "NumpadMultiply",
	evdev.KEY_KPSLASH:  "NumpadDivide",
	evdev.KEY_NUMLOCK:  "NumLock",
}

func (l *linuxListener) ListDevices() ([]DeviceInfo, error) {
	paths, err := evdev.ListDevicePaths()
	if err != nil {
		return nil, err
	}
	var out []DeviceInfo
	var openErr error
	for _, p := range paths {
		dev, err := evdev.Open(p.Path)
		if err != nil {
			openErr = err
			continue
		}
		name, _ := dev.Name()
		hasKey := false
		for _, t := range dev.CapableTypes() {
			if t == evdev.EV_KEY {
				hasKey = true
				break
			}
		}
		evdev.DestroyDevice(dev)
		if !hasKey {
			continue
		}
		out = append(out, DeviceInfo{
			ID:   p.Path,
			Name: name,
			Path: p.Path,
		})
	}
	if len(out) == 0 && len(paths) > 0 && openErr != nil {
		return nil, openErr
	}
	return out, nil
}

func (l *linuxListener) SetKeyPressedCallback(f KeyPressedFunc) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.onKeyPressed = f
}

func (l *linuxListener) StartListening(deviceID string, mappings map[string]string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.device != nil {
		l.StopListening()
	}
	dev, err := evdev.Open(deviceID)
	if err != nil {
		return err
	}
	if err := dev.Grab(); err != nil {
		dev.Close()
		return err
	}
	l.device = dev
	l.mappings = mappings
	l.stopCh = make(chan struct{})
	go l.readLoop()
	return nil
}

func (l *linuxListener) readLoop() {
	for {
		select {
		case <-l.stopCh:
			return
		default:
		}
		ev, err := l.device.ReadOne()
		if err != nil {
			return
		}
		if ev.Type != evdev.EV_KEY {
			continue
		}
		// 0 = release, 1 = press, 2 = repeat
		if ev.Value != 1 {
			continue
		}
		l.mu.Lock()
		mappings := l.mappings
		l.mu.Unlock()
		keyID := evdevToKeyID[evdev.EvCode(ev.Code)]
		if keyID == "" {
			continue
		}
		l.mu.Lock()
		cb := l.onKeyPressed
		l.mu.Unlock()
		if cb != nil {
			cb(keyID)
		}
		cmd := mappings[keyID]
		if cmd != "" {
			_ = exec.Run(cmd)
		}
	}
}

func (l *linuxListener) StopListening() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.device == nil {
		return nil
	}
	if l.stopCh != nil {
		close(l.stopCh)
		l.stopCh = nil
	}
	_ = l.device.Ungrab()
	err := l.device.Close()
	l.device = nil
	l.mappings = nil
	return err
}

func (l *linuxListener) StartDeviceDetection(onDetected func(DeviceInfo)) error {
	l.detectionMu.Lock()
	if l.detectionStopCh != nil {
		l.detectionMu.Unlock()
		return nil
	}
	devices, err := l.ListDevices()
	if err != nil || len(devices) == 0 {
		l.detectionMu.Unlock()
		return err
	}
	var openDevs []*evdev.InputDevice
	var openInfos []DeviceInfo
	for _, info := range devices {
		dev, err := evdev.Open(info.Path)
		if err != nil {
			for _, d := range openDevs {
				d.Close()
			}
			l.detectionMu.Unlock()
			return err
		}
		openDevs = append(openDevs, dev)
		openInfos = append(openInfos, info)
	}
	l.detectionDevices = openDevs
	l.detectionInfos = openInfos
	l.detectionStopCh = make(chan struct{})
	l.detectionCloseOnce = &sync.Once{}
	stopCh := l.detectionStopCh
	closeOnce := l.detectionCloseOnce
	l.detectionMu.Unlock()

	cleanup := func() {
		closeOnce.Do(func() { close(stopCh) })
	}

	go func() {
		<-stopCh
		l.detectionMu.Lock()
		for _, dev := range l.detectionDevices {
			dev.Close()
		}
		l.detectionDevices = nil
		l.detectionInfos = nil
		l.detectionStopCh = nil
		l.detectionCloseOnce = nil
		l.detectionMu.Unlock()
	}()

	for i := range openDevs {
		dev := openDevs[i]
		info := openInfos[i]
		go func() {
			for {
				select {
				case <-stopCh:
					return
				default:
				}
				ev, err := dev.ReadOne()
				if err != nil {
					return
				}
				if ev.Type != evdev.EV_KEY || ev.Value != 1 {
					continue
				}
				if evdevToKeyID[evdev.EvCode(ev.Code)] == "" {
					continue
				}
				onDetected(info)
				cleanup()
				return
			}
		}()
	}
	return nil
}

func (l *linuxListener) StopDeviceDetection() error {
	l.detectionMu.Lock()
	ch := l.detectionStopCh
	once := l.detectionCloseOnce
	l.detectionMu.Unlock()
	if once != nil && ch != nil {
		once.Do(func() { close(ch) })
	}
	return nil
}
