package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pdf-design/internal/config"
	"pdf-design/internal/db"
)

func main() {
	configPath := flag.String("config", "config/config.yaml", "path to config yaml")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("config: %v\nHint: copy config/config.example.yaml to config/config.yaml and set local MySQL.", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sqlDB, err := db.Open(ctx, cfg.MySQL)
	if err != nil {
		log.Fatalf("database: %v\nHint: start local MySQL and apply migrations/001_init.sql", err)
	}
	defer sqlDB.Close()

	fmt.Printf("mysql ok: %s:%d/%s\n", cfg.MySQL.Host, cfg.MySQL.Port, cfg.MySQL.Database)
	fmt.Printf("listening later on %s (HTTP API not wired yet)\n", cfg.Server.Addr)
	fmt.Println("ready — Ctrl+C to exit")

	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = shutdown
	fmt.Println("bye")
}
