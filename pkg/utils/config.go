package utils

import (
	"fmt"
	
	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type cfg struct {
	Port             string `env:"PORT" envDefault:"8080"`
	PostgresHost     string `env:"POSTGRES_HOST,notEmpty"`
	PostgresPort     string `env:"POSTGRES_PORT,notEmpty"`
	PostgresUser     string `env:"POSTGRES_USER,notEmpty"`
	PostgresPassword string `env:"POSTGRES_PASSWORD,notEmpty"`
	PostgresDB       string `env:"POSTGRES_DB,notEmpty"`
	RedisHost        string `env:"REDIS_HOST" envDefault:"127.0.0.1"`
	RedisPort        string `env:"REDIS_PORT" envDefault:"6379"`
	RedisPassword    string `env:"REDIS_PASSWORD"`
	JwtSecret        string `env:"JWT_SECRET,notEmpty"` //jWT_SECRET = devsoc_secret
	CookieSecure     bool   `env:"COOKIE_SECURE" envDefault:"true"`
}

var Config cfg

func LoadConfig() {
	if err := godotenv.Load(); err != nil {
		fmt.Errorf("No .env file found")
	}

	if err := env.Parse(&Config); err != nil {
		fmt.Errorf("%+v", err)
	}

	fmt.Printf("Configuration successfully loaded\n")
}