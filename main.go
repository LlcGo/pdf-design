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

	"pdf-design/internal/api"
	"pdf-design/internal/config"
	"pdf-design/internal/db"
	"pdf-design/internal/schedule"
	"pdf-design/internal/task"
	tpl "pdf-design/internal/template"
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
		log.Fatalf("database: %v\nHint: start local MySQL and apply migrations/*.sql", err)
	}
	defer sqlDB.Close()

	taskStore := &task.Store{DB: sqlDB}
	tplAPI := &api.TemplateAPI{Store: &tpl.Store{DB: sqlDB}}
	sched := schedule.New(taskStore, schedule.StubRunner{})
	taskAPI := &api.TaskAPI{
		Store: taskStore,
		OnChange: func() {
			if err := sched.Reload(context.Background()); err != nil {
				log.Printf("schedule reload: %v", err)
			}
		},
	}

	if err := sched.Start(ctx); err != nil {
		log.Fatalf("schedule: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "web/static/app.html")
	})
	mux.Handle("/healthz", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ok := sqlDB.Ping() == nil
		w.Header().Set("Content-Type", "application/json")
		if !ok {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		fmt.Fprintf(w, `{"ok":%v,"mysql":%v,"service":"pdf-design"}`, ok, ok)
	}))
	mux.HandleFunc("/designer", serveFile("web/static/designer.html"))
	mux.HandleFunc("/tasks", serveFile("web/static/tasks.html"))
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))
	tplAPI.Register(mux)
	taskAPI.Register(mux)

	srv := &http.Server{Addr: cfg.Server.Addr, Handler: mux}
	go func() {
		fmt.Printf("mysql ok: %s:%d/%s\n", cfg.MySQL.Host, cfg.MySQL.Port, cfg.MySQL.Database)
		fmt.Printf("管理后台: http://127.0.0.1%s/\n", cfg.Server.Addr)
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

func serveFile(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, path)
	}
}
