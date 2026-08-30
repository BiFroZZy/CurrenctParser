package configs

import (
	"os"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T){
	envMap, err := godotenv.Read(".env")
	require.NoError(t, err)
	expectedAPI := envMap["API_KEY"]
	require.NotEmpty(t, expectedAPI, "API_KEY should be in .env file")

	tests := []struct {
		name       string
		envContent string
		wantAPI    string
		wantErr    bool
		isRealEnv  bool 
	}{
		{
			name:       "successful loading configs",
			envContent: "",
			wantAPI:    expectedAPI,
			wantErr:    false,
			isRealEnv:  true,
		},
		{
			name:       "custom api key",
			envContent: "API_KEY=test-api-key-123",
			wantAPI:    "test-api-key-123",
			wantErr:    false,
			isRealEnv:  false,
		},
		{
			name:       "empty api key",
			envContent: "API_KEY=",
			wantAPI:    "",
			wantErr:    true,
			isRealEnv:  false,
		},
		{
			name:       "missing api key",
			envContent: "",
			wantAPI:    "",
			wantErr:    true,
			isRealEnv:  false,
		},
		{
			name:       "invalid content",
			envContent: "INVALID_CONTENT",
			wantAPI:    "",
			wantErr:    true,
			isRealEnv:  false,
		},
		{
			name:       "short api key",
			envContent: "API_KEY=short",
			wantAPI:    "",
			wantErr:    true, 
			isRealEnv:  false,
		},
	} // тест-кейсы

	for _, test := range tests{
		t.Run(test.name, func(t *testing.T){
			os.Clearenv()
			defer os.Clearenv()

			var (
				cfg *Config
				err error
			)
			
			if test.isRealEnv {
				cfg, err = Load()
			} else {
				cfg, err = LoadFromString(test.envContent)
			}
			if test.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, cfg)
			assert.Equal(t, test.wantAPI, cfg.API_KEY)
		})
	}
}
func TestLoad_RealEnvFile(t *testing.T) {
	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)
	assert.NotEmpty(t, cfg.API_KEY)
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			name:    "valid config",
			cfg:     Config{API_KEY: "valid-api-key-123"},
			wantErr: false,
		},
		{
			name:    "empty api key",
			cfg:     Config{API_KEY: ""},
			wantErr: true,
		},
		{
			name:    "spaces only",
			cfg:     Config{API_KEY: "   "},
			wantErr: true,
		},
		{
			name:    "short api key",
			cfg:     Config{API_KEY: "short"},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.cfg.Validate()
			if test.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}