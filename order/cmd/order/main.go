package main

import (
	"log"
	"time"

	"github.com/harshvardha/go-microservice-proj/order"
	"github.com/kelseyhightower/envconfig"
	"github.com/tinrab/retry"
)

type Config struct {
	DatabaseURL string `envconfig:"DATABASE_URL"`
	AccountURL  string `envconfig:"ACCOUNT_SERVICE_URL"`
	CatalogURL  string `envconfig:"CATALOG_SERVICE_URL"`
}

func main() {
	cfg := Config{}
	err := envconfig.Process("", &cfg)
	if err != nil {
		log.Fatal(err)
	}

	var repo order.Repository
	retry.ForeverSleep(2*time.Second, func(i int) error {
		repo, err = order.NewPostgresRepository(cfg.DatabaseURL)
		if err != nil {
			log.Println(err)
		}
		return nil
	})
	defer repo.Close()
	log.Println("Listening on port 8080...")
	service := order.NewOrderService(repo)
	log.Fatal(order.ListenGRPC(service, cfg.AccountURL, cfg.CatalogURL, 8080))
}
