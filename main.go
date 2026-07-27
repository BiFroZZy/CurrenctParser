package main

import (
	"embed"

	"parser/internal/models"
	logs "parser/internal/logger"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)


var (
	//go:embed all:frontend/dist
	assets embed.FS
	emptyRes models.Conversion_rates
	logger = logs.InitLogger()
)

func main(){
	app := New()

	if err := wails.Run(&options.App{
        Title:  "Atlas",
        Width:  1024,
        Height: 768,
        AssetServer: &assetserver.Options{
            Assets: assets,
        },
        BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
        OnStartup:        app.Start,
        Bind:             []interface{}{app},
    }); err != nil {
        logger.Err(err).Msg("Failed to start app")
    }
}
