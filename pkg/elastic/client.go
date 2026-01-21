package elastic

import (
	"context"
	"fmt"
	"time"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	es "github.com/elastic/go-elasticsearch/v9"
)

var Client *es.Client

func InitElasticClient() {

	cfg := utils.Config

	elasticURL := fmt.Sprintf("%s://%s:%d", cfg.ElasticScheme, cfg.ElasticHost, cfg.ElasticPort)

	esCfg := es.Config{
		Addresses:     []string{elasticURL},
		MaxRetries:    cfg.ElasticMaxRetries,
		RetryOnStatus: []int{502, 503, 504},
		RetryBackoff: func(i int) time.Duration {
			return time.Duration(i) * time.Second
		},
	}

	client, err := es.NewClient(esCfg)
	if err != nil {
		panic(fmt.Sprintf("Failed to create ElasticSearch Client: %v", err))
	}

	res, err := client.Info(client.Info.WithContext(context.Background()))
	if err != nil {
		panic(fmt.Sprintf("ElasticSearch Health Check Faileed: %v", err))
	}
	defer res.Body.Close()

	fmt.Println("ElasticSearch Connected Successfully")
	Client = client
}
