import React from 'react'

type Props = { children: React.ReactNode }
type State = { hasError: boolean; error: Error | null }

export class ErrorBoundary extends React.Component<Props, State> {
  constructor(props: Props) {
    super(props)
    this.state = { hasError: false, error: null }
  }

  static getDerivedStateFromError(error: Error): State {
    return { hasError: true, error }
  }

  componentDidCatch(error: Error, info: React.ErrorInfo) {
    console.error('GoPad render error:', error, info.componentStack)
  }

  render() {
    if (this.state.hasError && this.state.error) {
      return (
        <div style={{
          padding: 24,
          maxWidth: 720,
          margin: '0 auto',
          color: '#e4e4e7',
          fontFamily: 'system-ui, sans-serif',
        }}>
          <h1 style={{ marginTop: 0, color: '#f87171' }}>Something went wrong</h1>
          <pre style={{
            background: '#27272a',
            padding: 16,
            borderRadius: 8,
            overflow: 'auto',
            fontSize: 12,
            whiteSpace: 'pre-wrap',
            wordBreak: 'break-word',
          }}>
            {this.state.error.message}
          </pre>
          <p style={{ color: '#71717a', fontSize: 12 }}>
            Check the terminal or devtools for more details.
          </p>
        </div>
      )
    }
    return this.props.children
  }
}
