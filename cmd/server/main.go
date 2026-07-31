// Package main starts the HTTP API server.
package main

import (
	"log"

	"gin_demo/internal/config"
	"gin_demo/internal/platform/database"
	"gin_demo/internal/router"
)

// @title		Gin Demo API
// @version	1.0
// @description	Gin, GORM and PostgreSQL service API.
// @BasePath	/
// @schemes	http https
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := database.NewPostgres(cfg.Database)
	if err != nil {
		log.Fatalf("connect to PostgreSQL: %v", err)
	}

	engine := router.New(db)
	if err := engine.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("start server: %v", err)
	}
}
