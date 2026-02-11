//go:build windows

package tray

import (
	"context"

	"github.com/getlantern/systray"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Run starts the system tray with Show and Quit menu items.
func Run(ctx context.Context, showWindow func()) {
	systray.Run(func() {
		systray.SetTitle("GoPad")
		mShow := systray.AddMenuItem("Show", "Show window")
		mQuit := systray.AddMenuItem("Quit", "Quit GoPad")
		go func() {
			for range mShow.ClickedCh {
				showWindow()
			}
		}()
		go func() {
			<-mQuit.ClickedCh
			runtime.Quit(ctx)
		}()
	}, nil)
}
