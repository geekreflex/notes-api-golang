package main

import (
	"log"

	"github.com/geekreflex/notes-api/config"
	"github.com/geekreflex/notes-api/internal/database"
	"github.com/geekreflex/notes-api/internal/routes"
)

func main() {
	cfg := config.Load()

	database.Connect(cfg.DBPath)

	router := routes.Setup(database.DB)

	addr := ":" + cfg.AppPort
	log.Printf("Server running on http://localhost%s", addr)

	if err := router.Run(addr); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
