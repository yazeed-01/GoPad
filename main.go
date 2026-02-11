package main

import (
	"context"
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"gopad/internal/app"
	"gopad/internal/tray"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIconBytes []byte

func main() {
	application := app.New()

	appOpts := &options.App{
		Title:  "GoPad",
		Width:  900,
		Height: 600,
		BackgroundColour: &options.RGBA{R: 0x1a, G: 0x1b, B: 0x1e, A: 1},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup: func(ctx context.Context) {
			application.SetContext(ctx)
			go tray.Run(ctx, func() { _ = application.ShowWindow() })
		},
		Bind: []interface{}{
			application,
		},
	}
	if len(appIconBytes) > 0 {
		appOpts.Linux = &linux.Options{
			Icon: appIconBytes,
		}
	}

	err := wails.Run(appOpts)

	if err != nil {
		panic(err)
	}
}
