package input

// DeviceInfo describes an input device for UI selection.
type DeviceInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path,omitempty"` // Linux: /dev/input/eventX
}

// KeyPressedFunc is called when a numpad key is pressed (for UI feedback).
type KeyPressedFunc func(key string)

// Listener is the OS-agnostic interface for device listing and key listening.
// Implementations live in input_windows.go and input_linux.go.
type Listener interface {
	// ListDevices returns keyboard devices the user can select (e.g. Numpad).
	ListDevices() ([]DeviceInfo, error)
	// StartListening starts capturing keys from the given device and running mapped commands.
	StartListening(deviceID string, mappings map[string]string) error
	// StopListening releases the device and stops the listener.
	StopListening() error
	// SetKeyPressedCallback sets an optional callback invoked when a numpad key is pressed.
	SetKeyPressedCallback(f KeyPressedFunc)
	// StartDeviceDetection listens for a numpad keypress on any device; on first numpad key calls onDetected with that device and stops.
	StartDeviceDetection(onDetected func(DeviceInfo)) error
	// StopDeviceDetection stops any active device detection.
	StopDeviceDetection() error
}
