package helpers

import (
	"os"

	"github.com/joho/godotenv"
)

type ServerConfig struct {
	Host string
	Port string
}

type DatabaseConfig struct {
	Host     string
	Provider string
	Name     string
	User     string
	Password string
	SSL      string
}

type BearerConfig struct {
	Word string
}

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Bearer   BearerConfig
}

var config *Config

func init() {
	config = GetConfig()
}

/*
Returns value of config field.
If config is null, then called init-function for that field.
Function throws panic if init-function return error or NULL result.
*/
func GetConfig() *Config {

	if config == nil {
		config, e := new_config()

		if e != nil {
			panic(e)
		}

		if config == nil {
			panic("Config is NULL")
		}
	}

	return config
}

func new_config() (*Config, error) {
	ok := godotenv.Load()
	config = &Config{
		Server: ServerConfig{
			Host: extract("SERVER_HOST", "localhost"),
			Port: extract("SERVER_PORT", "8000"),
		},
		Database: DatabaseConfig{
			Host:     extract("DB_HOST", "localhost"),
			Provider: extract("DB_PROVIDER", "postgres"),
			Name:     extract("DB_NAME", ""),
			User:     extract("DB_USER", "postgres"),
			Password: extract("DB_PWD", ""),
			SSL:      extract("DB_SSLMODE", "disable"),
		},
		Bearer: BearerConfig{
			Word: extract("JWT_PWD", ""),
		},
	}

	return config, ok
}

func extract(key string, def string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return def
}
