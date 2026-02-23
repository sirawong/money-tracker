package config

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"

	"github.com/siraphopw/money-tracker/pkg/logger"
)

var Service = Config{}

type Config struct {
	DBSource            string        `envconfig:"DB_SOURCE" required:"true"`
	ServerAddress       string        `envconfig:"SERVER_ADDRESS" default:"0.0.0.0:8080"`
	TokenSymmetricKey   string        `envconfig:"TOKEN_SYMMETRIC_KEY" required:"true"`
	AccessTokenDuration time.Duration `envconfig:"ACCESS_TOKEN_DURATION" default:"15m"`
	AppEnv              string        `envconfig:"APP_ENV" default:"development"`
	GinMode             string        `envconfig:"GIN_MODE" default:"debug"`
}

func loadConfig(l *logger.Logger, envFilePath ...string) {
	existsFiles := make([]string, 0, len(envFilePath))
	for _, file := range envFilePath {
		if _, err := os.Stat(file); err == nil {
			existsFiles = append(existsFiles, file)
		} else {
			l.Warn("Warning: Could not find " + file + " file")
		}
	}

	if len(existsFiles) > 0 {
		err := godotenv.Load(existsFiles...)
		if err != nil {
			l.Error("Warning: Could not load "+strings.Join(existsFiles, ", ")+" file though it exists", err)
		} else {
			l.Info("Loaded configuration from " + strings.Join(existsFiles, ", ") + " file")
		}
	}
}

func ProvideConfig(l *logger.Logger, path string) (Config, error) {
	l.Info("Initializing service properties from environment variables...")

	// Default to .env in the provided path or current directory
	envFile := ".env"
	if path != "" && path != "." {
		envFile = path + "/.env"
	}

	loadConfig(l, envFile)

	err := envconfig.Process("", &Service)
	if err != nil {
		log.Fatalf("FATAL: Error processing environment variables: %v", err)
		return Config{}, err
	}

	if Service.AppEnv == "production" {
		Service.GinMode = "release"
	}

	l.Info("Service properties initialized successfully.")
	return Service, nil
}
