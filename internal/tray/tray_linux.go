//go:build linux

package tray

import "context"

// Run starts the system tray. On Linux, a no-op is used to avoid
// requiring libayatana-appindicator3 at build time. For a full tray
// on Linux, install libayatana-appindicator3-dev and use a build
// that includes the systray package.
func Run(ctx context.Context, showWindow func()) {}
