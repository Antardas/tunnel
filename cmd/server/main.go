package main

import (
	"antardas/tcp-tunnel/internal/database"
	"antardas/tcp-tunnel/internal/server"
	"antardas/tcp-tunnel/internal/tunnel"
	"log"
)

func main() {
	pool, err := database.Connect()
	if err != nil {
		log.Fatalf("database connection failed %v", err)
	}
	defer pool.Close()

	repo := tunnel.NewRepository(pool)
	server.Start(repo)
}
