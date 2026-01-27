package utils

import (
	"fmt"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type cfg struct {
	JWTSecret string `env:"JWT_SECRET,notEmpty"`

	Port             string `env:"PORT" envDefault:"8080"`
	PostgresHost     string `env:"POSTGRES_HOST,notEmpty"`
	PostgresPort     string `env:"POSTGRES_PORT,notEmpty"`
	PostgresUser     string `env:"POSTGRES_USER,notEmpty"`
	PostgresPassword string `env:"POSTGRES_PASSWORD,notEmpty"`
	PostgresDB       string `env:"POSTGRES_DB,notEmpty"`

	Port              string `env:"PORT" envDefault:"8080"`
	PostgresHost      string `env:"POSTGRES_HOST,notEmpty"`
	PostgresPort      string `env:"POSTGRES_PORT,notEmpty"`
	PostgresUser      string `env:"POSTGRES_USER,notEmpty"`
	PostgresPassword  string `env:"POSTGRES_PASSWORD,notEmpty"`
	PostgresDB        string `env:"POSTGRES_DB,notEmpty"`
	CookieSecure      bool   `env:"SECURE" envDefault:"false"`
	ElasticHost       string `env:"ELASTIC_HOST,notEmpty"`
	ElasticPort       int    `env:"ELASTIC_PORT" envDefault:"9200"`
	ElasticScheme     string `env:"ELASTIC_SCHEME" envDefault:"http"`
	ElasticUsername   string `env:"ELASTIC_USERNAME,notEmpty"`
	ElasticPassword   string `env:"ELASTIC_PASSWORD,notEmpty"`
	ElasticIndex      string `env:"ELASTIC_INDEX" envDefault:"logs"`
	ElasticMaxRetries int    `env:"ELASTIC_MAX_RETRIES" envDefault:"3"`
	ElasticInsecure   bool   `env:"ELASTIC_INSECURE" envDefault:"false"`
	RedisHost         string `env:"REDIS_HOST" envDefault:"127.0.0.1"`
	RedisPort         string `env:"REDIS_PORT" envDefault:"6379"`
	RedisPassword     string `env:"REDIS_PASSWORD"`
}

var Config cfg

func LoadConfig() error {
	if err := godotenv.Load(); err != nil {
		return fmt.Errorf("No .env file found")
	}

	if err := env.Parse(&Config); err != nil {
		return fmt.Errorf("Failed while trying to parse env: %+v", err)
	}
	fmt.Println(Config.PostgresHost)

	fmt.Printf("Configuration successfully loaded\n")
	return nil
}
