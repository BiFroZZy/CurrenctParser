package configs

import (
	"context"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	log "parser/internal/logger"
)
var logger = log.InitLogger()

type Config struct{
	API_KEY 			string `envconfig:"API_KEY"`
	Title 				string
	Width 				int
	Height 				int
	AssetServer 		*assetserver.Options
	BackgroundColour 	*options.RGBA
	OnStartup        	func(context.Context)
	Bind             	[]interface{}
}

func Load() (Config, error){
	var cfg Config
	if err := godotenv.Load(); err != nil{
		logger.Error().Err(err).Msg("Failed to load .env")
		return cfg, err
	}
	if err := envconfig.Process("", &cfg); err != nil{
		logger.Error().Err(err).Msg("Failed to load configs")
		return cfg, err
	}
	return cfg, nil
}