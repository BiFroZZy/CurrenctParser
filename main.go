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
        AssetServer: &assetserver.Options{
            Assets: assets,
        },
        Bind:             []interface{}{app},
    }); err != nil {
        logger.Err(err).Msg("Failed to start app")
    }
}
