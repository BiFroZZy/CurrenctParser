package main

import (
	"embed"

	"parser/cmd/server"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main(){
	srv, err := server.New()
	if err != nil{
		return 
	}
	if err := srv.Start(); err !=nil{
		return
	}
	app := NewApp()

	if err := wails.Run(&options.App{
        Title:  "Parser",
        Width:  1024,
        Height: 768,
        AssetServer: &assetserver.Options{
            Assets: assets,
        },
        BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
        OnStartup:        app.startup,
        Bind:             []interface{}{app},
    }); err != nil {
        println("Error:", err.Error())
    }
}
