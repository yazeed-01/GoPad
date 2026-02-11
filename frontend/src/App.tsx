import { useEffect, useState } from 'react'
import {
  GetDevices,
  GetConfig,
  SaveConfig,
  SaveMapping,
  GetNumpadKeys,
  StartListening,
  StopListening,
  StartDeviceDetection,
  StopDeviceDetection,
  MinimizeToTray,
  EmitKeyPressed,
  PickApplication,
  type DeviceInfo,
  type Config,
} from '../wailsjs/go/app/App'
import { Environment } from '../wailsjs/runtime/runtime'

type KeyActionType = 'application' | 'command'

function isPathLike(value: string): boolean {
  if (!value.trim()) return false
  return (
    value.includes('/') ||
    value.includes('\\') ||
    /\.(desktop|exe|app|sh|bat|cmd)$/i.test(value)
  )
}

function shortPath(path: string, maxLen = 28): string {
  if (path.length <= maxLen) return path
  const start = path.slice(0, 10)
  const end = path.slice(-(maxLen - 10 - 3))
  return `${start}…${end}`
}

function isRunnableAppPath(path: string, platform: string | null): boolean {
  if (!path.trim() || !platform) return true
  const p = path.trim().toLowerCase()
  if (platform === 'windows') {
    return /\.(exe|bat|cmd|ps1)$/.test(p)
  }
  return /\.(desktop|sh)$/.test(p) || !/\.[a-z0-9]+$/.test(p)
}

const DEFAULT_KEYS = [
  'NumLock', 'NumpadDivide', 'NumpadMultiply', 'NumpadSubtract',
  'Numpad7', 'Numpad8', 'Numpad9', 'NumpadAdd',
  'Numpad4', 'Numpad5', 'Numpad6',
  'Numpad1', 'Numpad2', 'Numpad3', 'NumpadEnter',
  'Numpad0', 'NumpadDecimal',
]

// Realistic numpad layout: row, col, optional rowSpan/colSpan
const NUMPAD_LAYOUT: { key: string; label: string; row: number; col: number; rowSpan?: number; colSpan?: number }[] = [
  { key: 'NumLock', label: 'Num Lock', row: 1, col: 1 },
  { key: 'NumpadDivide', label: '/', row: 1, col: 2 },
  { key: 'NumpadMultiply', label: '*', row: 1, col: 3 },
  { key: 'NumpadSubtract', label: '−', row: 1, col: 4 },
  { key: 'Numpad7', label: '7', row: 2, col: 1 },
  { key: 'Numpad8', label: '8', row: 2, col: 2 },
  { key: 'Numpad9', label: '9', row: 2, col: 3 },
  { key: 'NumpadAdd', label: '+', row: 2, col: 4, rowSpan: 2 },
  { key: 'Numpad4', label: '4', row: 3, col: 1 },
  { key: 'Numpad5', label: '5', row: 3, col: 2 },
  { key: 'Numpad6', label: '6', row: 3, col: 3 },
  { key: 'Numpad1', label: '1', row: 4, col: 1 },
  { key: 'Numpad2', label: '2', row: 4, col: 2 },
  { key: 'Numpad3', label: '3', row: 4, col: 3 },
  { key: 'NumpadEnter', label: 'Enter', row: 4, col: 4, rowSpan: 2 },
  { key: 'Numpad0', label: '0', row: 5, col: 1, colSpan: 2 },
  { key: 'NumpadDecimal', label: '.', row: 5, col: 3 },
]

export default function App() {
  const [devices, setDevices] = useState<DeviceInfo[]>([])
  const [selectedDeviceId, setSelectedDeviceId] = useState('')
  const [mappings, setMappings] = useState<Record<string, string>>({})
  const [numpadKeys, setNumpadKeys] = useState<string[]>(DEFAULT_KEYS)
  const [listening, setListening] = useState(false)
  const [error, setError] = useState('')
  const [pressedKey, setPressedKey] = useState<string | null>(null)
  const [keyType, setKeyType] = useState<Record<string, KeyActionType>>({})
  const [platform, setPlatform] = useState<string | null>(null)
  const [detectingDevice, setDetectingDevice] = useState(false)

  useEffect(() => {
    Environment()
      .then((env) => setPlatform(env.platform ?? null))
      .catch(() => {})
  }, [])

  // When a device is detected by keypress, set it and save
  useEffect(() => {
    const w = typeof window !== 'undefined' ? (window as any) : undefined
    if (!w?.runtime?.EventsOn) return
    const handler = (info: unknown) => {
      const d = info as { id?: string; name?: string; path?: string }
      const id = typeof d?.id === 'string' ? d.id : typeof d?.path === 'string' ? d.path : ''
      if (id) {
        setSelectedDeviceId(id)
        setDetectingDevice(false)
        setError('')
        GetConfig()
          .then((c: unknown) => {
            const cfg = c as Config | null | undefined
            if (cfg) {
              return SaveConfig({ ...cfg, selectedDeviceId: id })
            }
          })
          .catch(() => {})
      }
    }
    w.runtime.EventsOn('numpadDeviceDetected', handler)
    return () => { if (w.runtime?.EventsOff) w.runtime.EventsOff('numpadDeviceDetected') }
  }, [])

  // Subscribe to numpad keypress events from the backend (retry until runtime is ready)
  useEffect(() => {
    const w = typeof window !== 'undefined' ? (window as any) : undefined
    if (!w) return

    let timeoutId: ReturnType<typeof setTimeout> | null = null
    let clearPressId: ReturnType<typeof setTimeout> | null = null
    let subscribed = false

    const handler = (...args: unknown[]) => {
      const key = typeof args[0] === 'string'
        ? args[0]
        : (args[0] != null && typeof (args[0] as Record<string, unknown>).key === 'string')
          ? (args[0] as Record<string, unknown>).key as string
          : null
      if (key) {
        if (clearPressId) clearTimeout(clearPressId)
        setPressedKey(key)
        clearPressId = setTimeout(() => setPressedKey(null), 250)
      }
    }

    const trySubscribe = () => {
      if (subscribed || !w.runtime?.EventsOn) return
      w.runtime.EventsOn('keypressed', handler)
      subscribed = true
    }

    trySubscribe()
    if (!subscribed) {
      timeoutId = setTimeout(() => {
        trySubscribe()
        if (!subscribed) timeoutId = setTimeout(trySubscribe, 400)
      }, 150)
    }

    return () => {
      if (timeoutId) clearTimeout(timeoutId)
      if (clearPressId) clearTimeout(clearPressId)
      if (subscribed && w.runtime?.EventsOff) w.runtime.EventsOff('keypressed')
    }
  }, [])

  useEffect(() => {
    const load = () => {
      GetDevices()
        .then((d) => setDevices(Array.isArray(d) ? d : []))
        .catch((e) => setError(String(e?.message || e)))
      GetConfig()
        .then((c: unknown) => {
          try {
            const cfg = c as Config | null | undefined
            setSelectedDeviceId(cfg?.selectedDeviceId ?? '')
            const map: Record<string, string> = {}
            const types: Record<string, KeyActionType> = {}
            const list = cfg?.mappings
            if (Array.isArray(list)) {
              for (const m of list) {
                if (m && typeof m.physicalKey === 'string') {
                  const cmd = String(m.command ?? '')
                  map[m.physicalKey] = cmd
                  types[m.physicalKey] = isPathLike(cmd) ? 'application' : 'command'
                }
              }
            }
            setMappings(map)
            setKeyType(types)
          } catch (err) {
            setError(String(err))
          }
        })
        .catch((e) => setError(String(e?.message || e)))
      GetNumpadKeys()
        .then((k) => setNumpadKeys(Array.isArray(k) ? k : DEFAULT_KEYS))
        .catch(() => {})
    }
    const t = setTimeout(load, 200)
    return () => clearTimeout(t)
  }, [])

  const saveConfig = () => {
    const mapList = Object.entries(mappings).map(([physicalKey, command]) => ({
      physicalKey,
      action: 'run',
      command,
    }))
    SaveConfig({
      selectedDeviceId,
      mappings: mapList,
      minimizeToTray: false,
    }).then(() => setError('')).catch((e: Error) => setError(e.message))
  }

  const startListening = () => {
    saveConfig()
    StartListening()
      .then(() => {
        setListening(true)
        // Test that keypress events reach the UI (flash "1" once)
        EmitKeyPressed('Numpad1').catch(() => {})
      })
      .catch((e: Error) => setError(e.message))
  }

  const stopListening = () => {
    StopListening().then(() => setListening(false)).catch((e: Error) => setError(e.message))
  }

  const minimizeToTray = () => {
    MinimizeToTray().catch(() => {})
  }

  const updateMapping = (key: string, command: string) => {
    setMappings((prev) => ({ ...prev, [key]: command }))
    SaveMapping(key, command).catch(() => {})
  }

  const setKeyTypeFor = (key: string, type: KeyActionType) => {
    setKeyType((prev) => ({ ...prev, [key]: type }))
  }

  const handleBrowseFor = (key: string) => {
    PickApplication()
      .then((path) => {
        if (path) {
          updateMapping(key, path)
          setKeyTypeFor(key, 'application')
        }
      })
      .catch((e: Error) => setError(e?.message || 'Failed to open file dialog'))
  }

  const refreshDevices = () => {
    setError('')
    GetDevices()
      .then((d) => setDevices(Array.isArray(d) ? d : []))
      .catch((e) => setError(String(e?.message || e)))
  }

  const startDeviceDetection = () => {
    setError('')
    StartDeviceDetection()
      .then(() => setDetectingDevice(true))
      .catch((e) => setError(String(e?.message || e)))
  }

  const cancelDeviceDetection = () => {
    setDetectingDevice(false)
    StopDeviceDetection().catch(() => {})
  }

  const deviceList = devices || []
  const sortedDeviceList = selectedDeviceId
    ? [
        ...deviceList.filter((d) => d.id === selectedDeviceId),
        ...deviceList.filter((d) => d.id !== selectedDeviceId),
      ]
    : deviceList
  const noDevices = deviceList.length === 0
  const keySet = new Set(numpadKeys)
  const layout = NUMPAD_LAYOUT.filter((cell) => keySet.has(cell.key))

  return (
    <div className="app">
      <header className="app-header">
        <div className="app-brand">
          <img src="./GoPad.png" alt="GoPad" className="app-logo" />
          <h1 className="app-title">GoPad</h1>
        </div>
        <div className="btn-group">
          <button
            type="button"
            className={`btn ${listening ? 'btn-danger' : 'btn-primary'}`}
            onClick={listening ? stopListening : startListening}
          >
            {listening ? 'Stop listening' : 'Start listening'}
          </button>
          <button type="button" className="btn btn-ghost" onClick={minimizeToTray}>
            Minimize to tray
          </button>
        </div>
      </header>

      {error && <div className="error-msg">{error}</div>}

      <section className="card">
        <h2 className="card-title">Device</h2>
        <div className="device-row">
          <span
            className={`status-dot ${listening ? 'active' : selectedDeviceId ? 'connected' : ''}`}
            title={listening ? 'Listening' : selectedDeviceId ? 'Device selected' : 'No device'}
          />
          <span className="status-label">
            {listening ? 'Listening' : selectedDeviceId ? 'Device selected' : 'No device selected'}
          </span>
          {!detectingDevice ? (
            <button
              type="button"
              className="btn btn-primary"
              onClick={startDeviceDetection}
              disabled={listening}
              title="Press any numpad key to auto-select this device"
            >
              Press a numpad key to detect
            </button>
          ) : (
            <div className="device-detect-row">
              <span className="device-detect-msg">Listening… Press any numpad key on your numpad.</span>
              <button type="button" className="btn btn-ghost" onClick={cancelDeviceDetection}>
                Cancel
              </button>
            </div>
          )}
          <button type="button" className="btn btn-ghost" onClick={refreshDevices}>
            Refresh
          </button>
        </div>
        <div className="device-row device-row-select">
          <label className="device-select-label" htmlFor="device-select">Or select manually:</label>
          <select
            id="device-select"
            className="select-device"
            value={selectedDeviceId}
            onChange={(e) => setSelectedDeviceId(e.target.value)}
            onBlur={saveConfig}
          >
            <option value="">Select Numpad…</option>
            {sortedDeviceList.map((d) => (
              <option key={d.id} value={d.id}>
                {d.name && d.name !== (d.path ?? '')
                  ? `${d.name} — ${d.path ?? d.id}`
                  : d.name || d.path || d.id}
              </option>
            ))}
          </select>
        </div>
        {noDevices && (
          <div className="warning-box">
            No input devices found. On Linux: add your user to the <code>input</code> group with{' '}
            <code>sudo usermod -aG input $USER</code>, then log out and back in (or reboot). Plug in your Numpad and click Refresh.
          </div>
        )}
        <p className="hint">
          Press a numpad key to detect your device, or choose from the list. On Linux, the path may change after reboot; use udev rules for a stable device. Your last-used device is shown first.
        </p>
      </section>

      <section className="card numpad-section">
        <h2 className="card-title">Key mappings</h2>
        <p className="hint" style={{ marginBottom: 16 }}>
          For each key choose <strong>App</strong> (pick an application or script) or <strong>Command</strong> (type a shell command). Layout matches a standard numpad.
          {' '}
          <button type="button" className="btn-link" onClick={() => EmitKeyPressed('Numpad1').catch(() => {})} title="Test key highlight">
            Test key highlight
          </button>
        </p>
        <div
          className="numpad-grid"
          style={{
            gridTemplateRows: 'repeat(5, auto)',
          }}
        >
          {layout.map((cell) => {
            const actionType = keyType[cell.key] ?? 'command'
            const value = mappings[cell.key] ?? ''
            return (
              <div
                key={cell.key}
                className={`key-cell ${cell.rowSpan && cell.rowSpan > 1 ? 'span-2-row' : ''} ${cell.colSpan && cell.colSpan > 1 ? 'span-2-col' : ''}`}
                style={{
                  gridRow: cell.rowSpan ? `${cell.row} / span ${cell.rowSpan}` : cell.row,
                  gridColumn: cell.colSpan ? `${cell.col} / span ${cell.colSpan}` : cell.col,
                }}
              >
                <div className={`keycap ${pressedKey === cell.key ? 'pressed' : ''}`}>{cell.label}</div>
                <div className="key-action-row">
                  <div className="action-toggle" role="tablist" aria-label={`Action for ${cell.label}`}>
                    <button
                      type="button"
                      role="tab"
                      aria-selected={actionType === 'application'}
                      className={`action-toggle-btn ${actionType === 'application' ? 'active' : ''}`}
                      onClick={() => setKeyTypeFor(cell.key, 'application')}
                      title="Run an application or script"
                    >
                      App
                    </button>
                    <button
                      type="button"
                      role="tab"
                      aria-selected={actionType === 'command'}
                      className={`action-toggle-btn ${actionType === 'command' ? 'active' : ''}`}
                      onClick={() => setKeyTypeFor(cell.key, 'command')}
                      title="Run a shell command"
                    >
                      Command
                    </button>
                  </div>
                  {actionType === 'application' ? (
                    <div className="key-path-row">
                      <span className="key-path-value" title={value}>
                        {value ? shortPath(value) : 'No app selected'}
                      </span>
                      <button
                        type="button"
                        className="btn btn-browse"
                        onClick={() => handleBrowseFor(cell.key)}
                        title={platform === 'windows' ? 'Choose .exe, .bat, or .cmd' : 'Choose .desktop or script'}
                      >
                        Browse…
                      </button>
                      {value && !isRunnableAppPath(value, platform) && (
                        <span className="key-path-warn" role="status">
                          {platform === 'windows'
                            ? 'On Windows use .exe, .bat, or .cmd. Use Command for other actions.'
                            : 'Use .desktop or .sh for apps, or Command for shell commands.'}
                        </span>
                      )}
                    </div>
                  ) : (
                    <input
                      type="text"
                      className="key-input"
                      value={value}
                      onChange={(e) => updateMapping(cell.key, e.target.value)}
                      placeholder={platform === 'windows' ? 'e.g. notepad or cmd /c script.bat' : 'e.g. code . or xdg-open https://…'}
                      title={cell.key}
                    />
                  )}
                </div>
              </div>
            )
          })}
        </div>
      </section>
    </div>
  )
}
