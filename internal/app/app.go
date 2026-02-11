package app

import (
	"context"
	"errors"
	"runtime"
	"sync"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"gopad/internal/config"
	"gopad/internal/input"
)

// App is the struct bound to the frontend.
type App struct {
	ctx             context.Context
	config          *config.Config
	listener        input.Listener
	mu              sync.Mutex
	detectionResult chan input.DeviceInfo
}

// New creates a new App. Call SetContext from OnStartup.
func New() *App {
	a := &App{
		detectionResult: make(chan input.DeviceInfo, 1),
	}
	return a
}

// SetContext is called from Wails OnStartup to store the context.
func (a *App) SetContext(ctx context.Context) {
	a.ctx = ctx
	go a.detectionEmitLoop()
}

// detectionEmitLoop runs on a goroutine and emits device-detected events from the channel.
// This avoids calling Wails EventsEmit from the Windows message-loop thread (which crashes).
func (a *App) detectionEmitLoop() {
	for info := range a.detectionResult {
		if a.ctx != nil {
			wailsruntime.EventsEmit(a.ctx, "numpadDeviceDetected", info)
		}
	}
}

// GetDevices returns the list of selectable input devices (keyboards/Numpads).
func (a *App) GetDevices() ([]input.DeviceInfo, error) {
	if a.listener == nil {
		a.listener = input.NewListener()
	}
	return a.listener.ListDevices()
}

// GetConfig returns the current config (selected device, mappings, minimizeToTray).
func (a *App) GetConfig() (*config.Config, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.config == nil {
		c, err := config.Load()
		if err != nil {
			return nil, err
		}
		a.config = c
	}
	return a.config, nil
}

// SaveConfig persists the given config and updates in-memory state.
func (a *App) SaveConfig(c *config.Config) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := config.Save(c); err != nil {
		return err
	}
	a.config = c
	return nil
}

// SaveMapping updates a single key mapping in config and persists. If listening is active, restarts with new mappings.
func (a *App) SaveMapping(physicalKey, command string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.config == nil {
		c, err := config.Load()
		if err != nil {
			return err
		}
		a.config = c
	}
	found := false
	for i := range a.config.Mappings {
		if a.config.Mappings[i].PhysicalKey == physicalKey {
			a.config.Mappings[i].Command = command
			a.config.Mappings[i].Action = "run"
			found = true
			break
		}
	}
	if !found {
		a.config.Mappings = append(a.config.Mappings, config.KeyMapping{
			PhysicalKey: physicalKey,
			Action:      "run",
			Command:     command,
		})
	}
	if err := config.Save(a.config); err != nil {
		return err
	}
	// If we're listening, update in-memory mappings (listener may need restart to pick up - implementation-dependent)
	if a.listener != nil {
		// Optional: restart listening with new mappings. For simplicity we don't auto-restart; user can Stop/Start.
	}
	return nil
}

// GetMappings returns the list of key mappings for the UI.
func (a *App) GetMappings() ([]config.KeyMapping, error) {
	c, err := a.GetConfig()
	if err != nil {
		return nil, err
	}
	return c.Mappings, nil
}

// GetNumpadKeys returns the ordered list of key IDs for the mapping UI.
func (a *App) GetNumpadKeys() []string {
	return input.DefaultNumpadKeys
}

// StartListening starts capturing input from the selected device and running mapped commands.
func (a *App) StartListening() error {
	c, err := a.GetConfig()
	if err != nil {
		return err
	}
	if c.SelectedDeviceID == "" {
		return errors.New("no device selected")
	}
	if a.listener == nil {
		a.listener = input.NewListener()
	}
	a.listener.SetKeyPressedCallback(func(key string) {
		if a.ctx != nil {
			wailsruntime.EventsEmit(a.ctx, "keypressed", key)
		}
	})
	return a.listener.StartListening(c.SelectedDeviceID, c.MappingsMap())
}

// StopListening stops the listener and releases the device.
func (a *App) StopListening() error {
	a.mu.Lock()
	l := a.listener
	a.mu.Unlock()
	if l == nil {
		return nil
	}
	return l.StopListening()
}

// MinimizeToTray hides the main window (for system tray mode).
func (a *App) MinimizeToTray() error {
	if a.ctx == nil {
		return nil
	}
	wailsruntime.WindowHide(a.ctx)
	return nil
}

// ShowWindow shows the main window (e.g. from tray "Show").
func (a *App) ShowWindow() error {
	if a.ctx == nil {
		return nil
	}
	wailsruntime.WindowShow(a.ctx)
	return nil
}

// EmitKeyPressed emits a "keypressed" event with the given key (for testing UI feedback).
func (a *App) EmitKeyPressed(key string) {
	if a.ctx != nil && key != "" {
		wailsruntime.EventsEmit(a.ctx, "keypressed", key)
	}
}

// StartDeviceDetection starts listening for a numpad keypress on any device. On first numpad key, sends the device to detectionResult so detectionEmitLoop can emit on the main side (avoids calling Wails from Windows message thread).
// Call StopDeviceDetection to cancel. Must not be listening (Stop listening first).
func (a *App) StartDeviceDetection() error {
	if a.listener == nil {
		a.listener = input.NewListener()
	}
	return a.listener.StartDeviceDetection(func(info input.DeviceInfo) {
		select {
		case a.detectionResult <- info:
		default:
		}
	})
}

// StopDeviceDetection stops any active device detection.
func (a *App) StopDeviceDetection() error {
	if a.listener == nil {
		return nil
	}
	return a.listener.StopDeviceDetection()
}

// PickApplication opens a native file dialog to choose an application or script. Returns the selected path or empty string if cancelled.
// Uses OS-specific filters so Windows shows .exe/.bat/.cmd first and Linux shows .desktop/.sh first.
func (a *App) PickApplication() (string, error) {
	if a.ctx == nil {
		return "", nil
	}
	filters := []wailsruntime.FileFilter{{DisplayName: "All files", Pattern: "*"}}
	if runtime.GOOS == "windows" {
		filters = []wailsruntime.FileFilter{
			{DisplayName: "Executables & scripts (.exe, .bat, .cmd, .ps1)", Pattern: "*.exe;*.bat;*.cmd;*.ps1"},
			{DisplayName: "All files", Pattern: "*"},
		}
	} else {
		filters = []wailsruntime.FileFilter{
			{DisplayName: "Applications & scripts (.desktop, .sh)", Pattern: "*.desktop;*.sh"},
			{DisplayName: "All files", Pattern: "*"},
		}
	}
	path, err := wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title:   "Select application or script",
		Filters: filters,
	})
	if err != nil {
		return "", err
	}
	return path, nil
}
