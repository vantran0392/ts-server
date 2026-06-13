package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"tsonline-server/internal/config"
	"tsonline-server/internal/database"
	"tsonline-server/internal/server"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds | log.Lshortfile)
	log.Println("TS Online Server - Starting...")

	cfg := config.Load()

	if err := database.OpenAccountDB(cfg.AccountDBPath); err != nil {
		log.Printf("Warning: could not open account database: %v", err)
		log.Println("Server will start without database connection.")
	} else {
		defer database.ConnAccount.Close()
		log.Printf("Account database opened: %s", cfg.AccountDBPath)

		if err := database.InitTables(database.ConnAccount); err != nil {
			log.Printf("Warning: could not init tables: %v", err)
		}
		database.SeedDefaultData(database.ConnAccount)
	}

	log.Printf("Loading game data from: %s", cfg.DataDir)
	database.LoadAllData(cfg.DataDir)

	addr := cfg.ListenAddr()
	srv := server.NewServer(addr)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		if err := srv.Start(ctx); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}()

	log.Printf("Server listening on %s", addr)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	sig := <-sigCh
	log.Printf("Received signal %v, shutting down...", sig)

	srv.Stop()
	database.CloseAll()
	log.Println("Server stopped successfully.")
}
