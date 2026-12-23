package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"

	"go-start-layout-mvc/internal/controller"
	"go-start-layout-mvc/internal/model"
	"go-start-layout-mvc/internal/repository"
	"go-start-layout-mvc/internal/service"
	"go-start-layout-mvc/pkg/database"
)

func newRouter(repo *repository.Repository) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	if err := r.SetTrustedProxies(nil); err != nil {
		panic(err)
	}
	controller.New(service.New(repo)).RegisterRoutes(r)
	return r
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP address")
	config := flag.String("config", "", "database YAML file, omit for in-memory demo")
	migrate := flag.Bool("migrate", false, "create/update the users table, then exit")
	flag.Parse()
	repo := repository.NewMemory()
	if *config != "" {
		b, err := os.ReadFile(*config)
		if err != nil {
			log.Fatal(err)
		}
		var cfg database.Config
		if err = yaml.Unmarshal(b, &cfg); err != nil {
			log.Fatal(err)
		}
		if password, ok := os.LookupEnv("DATABASE_PASSWORD"); ok {
			cfg.Password = password
		}
		db, err := database.New(&cfg)
		if err != nil {
			log.Fatal(err)
		}
		defer db.Close()
		if *migrate {
			if err := db.GormDB().AutoMigrate(&model.User{}); err != nil {
				log.Fatal(err)
			}
			return
		}
		repo = repository.New(db)
	} else {
		if *migrate {
			log.Fatal("-migrate requires -config")
		}
		log.Print("In-memory demo only. Data is cleared on exit.")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv := &http.Server{Addr: *addr, Handler: newRouter(repo), ReadHeaderTimeout: 5 * time.Second}
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	log.Printf("http://%s · GET /health · POST /api/v1/users/create", *addr)
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-ctx.Done():
		timeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(timeout); err != nil {
			log.Print(err)
		}
	}
}
