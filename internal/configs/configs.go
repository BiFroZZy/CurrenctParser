package configs

import (
	"os"
	"strings"
	_ "embed"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"

	log "parser/internal/logger"
)
var logger = log.InitLogger()
//go:embed .env
var envFile string

type Config struct{
	API_KEY string `envconfig:"API_KEY"`
    PGX_URL string `envconfig:"PGX_URL"`
}

func Load() (*Config, error) {
    envMap, err := godotenv.Parse(strings.NewReader(envFile))
    if err != nil {
        logger.Error().Err(err).Msg("Failed to parse .env")
        return nil, err
    }
    for key, value := range envMap {
        os.Setenv(key, value)
    }
    var cfg Config
    if err := envconfig.Process("", &cfg); err != nil {
        logger.Error().Err(err).Msg("Failed to load configs")
        return nil, err
    }

    return &cfg, nil
}