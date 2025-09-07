package main

import (
	"log"
	"time"

	"github.com/harshvardha/go-microservice-proj/catalog"
	"github.com/kelseyhightower/envconfig"
	"github.com/tinrab/retry"
)

type Config struct {
	DatabaseURL string `envconfig:"DATABASE_URL"`
}

func main() {
	cfg := Config{}
	err := envconfig.Process("", &cfg)
	if err != nil {
		log.Fatal(err)
	}

	var repo catalog.Repository
	retry.ForeverSleep(2*time.Second, func(i int) error {
		repo, err = catalog.NewElasticRepository(cfg.DatabaseURL)
		if err != nil {
			log.Println(err)
		}

		return nil
	})
	defer repo.Close()
	log.Println("Listening on port 8080...")
	service := catalog.NewCatalogService(repo)
	log.Fatal(catalog.ListenGRPC(service, 8080))
}
