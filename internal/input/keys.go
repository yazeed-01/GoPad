package input

// NumpadKeyNames maps normalized key IDs (used in config and UI) to display labels.
// Both Windows and Linux implementations map their native codes to these IDs.
var NumpadKeyNames = map[string]string{
	"Numpad0": "0", "Numpad1": "1", "Numpad2": "2", "Numpad3": "3", "Numpad4": "4",
	"Numpad5": "5", "Numpad6": "6", "Numpad7": "7", "Numpad8": "8", "Numpad9": "9",
	"NumpadDecimal": ".", "NumpadEnter": "Enter", "NumpadAdd": "+", "NumpadSubtract": "-",
	"NumpadMultiply": "*", "NumpadDivide": "/", "NumLock": "Num Lock",
}

// DefaultNumpadKeys is the ordered list of key IDs for the mapping UI.
var DefaultNumpadKeys = []string{
	"NumLock", "NumpadDivide", "NumpadMultiply", "NumpadSubtract",
	"Numpad7", "Numpad8", "Numpad9", "NumpadAdd",
	"Numpad4", "Numpad5", "Numpad6",
	"Numpad1", "Numpad2", "Numpad3", "NumpadEnter",
	"Numpad0", "NumpadDecimal",
}
