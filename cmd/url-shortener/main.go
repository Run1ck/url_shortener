package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"url_shortener/internal/config"
	"url_shortener/internal/http-server/handlers/url/save"
	"url_shortener/internal/storage/sqlite"
	"url_shortener/pkg/logger"

	mwLogger "url_shortener/internal/http-server/middleware/logger"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	cfg := config.MustLoad()
	fmt.Println(cfg)

	log := logger.Init(cfg.Env)

	log.Info("bebra")
	log.Debug("debug bebra")

	storage, err := sqlite.New(cfg.StoragePath)
	absPath, _ := filepath.Abs(cfg.StoragePath)
	log.Info("database physical location", slog.String("path", absPath))

	if err != nil {
		log.Error("failed to init storage", logger.Err(err))
		os.Exit(1)
	}

	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(mwLogger.New(log))
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)

	router.Post("/url", save.New(log, storage))

	log.Info("starting server", slog.String("address", cfg.Address))

	srv := &http.Server{
		Addr:         cfg.Address,
		Handler:      router,
		ReadTimeout:  cfg.HTTPServer.Timeout,
		WriteTimeout: cfg.HTTPServer.Timeout,
		IdleTimeout:  cfg.HTTPServer.IdleTimeout,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil {
			log.Error("failed to start server")
		}
	}()

	log.Info("server started")
	//
	//<-done
	//log.Info("stopping server")
	//
	//// TODO: move timeout to config
	//ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	//defer cancel()
	//
	//if err := srv.Shutdown(ctx); err != nil {
	//	log.Error("failed to stop server", logger.Err(err))
	//
	//	return
	//}
	//
	//// TODO: close storage
	//
	//log.Info("server stopped")
}
