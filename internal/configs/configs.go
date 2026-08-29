package configs

import (
	"os"
	"strings"
    "fmt"
	_ "embed"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"

	log "parser/internal/logger"
)
var (
    //go:embed .env
    embeddedEnvFile string
    envFile = embeddedEnvFile
    logger = log.InitLogger()
)

type Config struct{
	API_KEY string `envconfig:"API_KEY" required:"true"`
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
    if err := cfg.Validate(); err != nil {
		logger.Error().Err(err).Msg("Config validation failed")
		return nil, err
	}
    return &cfg, nil
}

func LoadFromString(content string) (*Config, error) {
	oldEnvFile := envFile
	envFile = content
	defer func() { envFile = oldEnvFile }()
	return Load()
}

func (c *Config) Validate() error {
	if c.API_KEY == "" {
		return fmt.Errorf("API_KEY is required")
	}
	if strings.TrimSpace(c.API_KEY) == "" {
		return fmt.Errorf("API_KEY cannot be empty or whitespace")
	}
	if len(c.API_KEY) < 10 {
		return fmt.Errorf("API_KEY is too short")
	}
	return nil
}