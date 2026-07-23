package configs

import (
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"

	log "parser/internal/logger"
)
var logger = log.InitLogger()

type Config struct{
	API_KEY string `envconfig:"API_KEY"`
}

func Load() (*Config,error){
	var cfg Config
	if err := godotenv.Load(); err != nil{
		logger.Error().Err(err).Msg("Failed to load .env")
		return nil, err
	}
	if err := envconfig.Process("", &cfg); err != nil{
		logger.Error().Err(err).Msg("Failed to load configs")
		return nil, err
	}
	return &cfg, nil
}