package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pdf-design/internal/config"
	"pdf-design/internal/db"
	"pdf-design/internal/web"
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

	page := &web.StatusPage{DB: sqlDB, Addr: cfg.Server.Addr, Started: time.Now()}
	mux := http.NewServeMux()
	mux.Handle("/", page.Handler())
	mux.Handle("/healthz", page.HealthHandler())

	srv := &http.Server{Addr: cfg.Server.Addr, Handler: mux}
	go func() {
		fmt.Printf("mysql ok: %s:%d/%s\n", cfg.MySQL.Host, cfg.MySQL.Port, cfg.MySQL.Database)
		fmt.Printf("http://127.0.0.1%s\n", cfg.Server.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http: %v", err)
		}
	}()

	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdown)
	fmt.Println("bye")
}
