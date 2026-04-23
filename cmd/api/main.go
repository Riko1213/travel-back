package main

import (
	"log"

	"github.com/Riko1213/travel/internal/config"
	"github.com/Riko1213/travel/internal/database"
	"github.com/Riko1213/travel/internal/router"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	r := router.Setup(db, cfg)

	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}