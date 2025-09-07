package main

import (
	"log"
	"time"

	"github.com/harshvardha/go-microservice-proj/account"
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

	var repo account.Repository
	retry.ForeverSleep(2*time.Second, func(i int) error {
		repo, err = account.NewPostgresRepository(cfg.DatabaseURL)
		if err != nil {
			log.Println(err)
		}
		return nil
	})
	defer repo.Close()
	log.Println("Listening on port 8080...")
	service := account.NewService(repo)
	log.Fatal(account.ListenGRPC(service, 8080))
}
