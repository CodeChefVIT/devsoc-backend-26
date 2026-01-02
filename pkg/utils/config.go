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

	ElasticHost       string `env:"ELASTIC_HOST,notEmpty"`
	ElasticPort       int    `env:"ELASTIC_PORT" envDefault:"9200"`
	ElasticScheme     string `env:"ELASTIC_SCHEME" envDefault:"http"`
	ElasticUsername   string `env:"ELASTIC_USERNAME,notEmpty"`
	ElasticPassword   string `env:"ELASTIC_PASSWORD,notEmpty"`
	ElasticIndex      string `env:"ELASTIC_INDEX" envDefault:"logs"`
	ElasticMaxRetries int    `env:"ELASTIC_MAX_RETRIES" envDefault:"3"`
	ElasticInsecure   bool   `env:"ELASTIC_INSECURE" envDefault:"false"`
}

var Config cfg

func LoadConfig() {
	if err := godotenv.Load(); err != nil {
		fmt.Printf("No .env file found")
	}

	if err := env.Parse(&Config); err != nil {
		fmt.Printf("Failed while trying to parse env: %+v", err)
	}

	fmt.Printf("Configuration successfully loaded\n")
}
