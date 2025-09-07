package server

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/Kras0Tanya/todo-scheduler/pkg/api"
)

const defaultPort = "7540"
const webDir = "web"

func Run(db *sql.DB) error {
	absWebDir, err := filepath.Abs(webDir)
	if err != nil {
		return fmt.Errorf("failed to resolve absolute path for web directory: %w", err)
	}

	if _, err := os.Stat(absWebDir); os.IsNotExist(err) {
		return fmt.Errorf("web directory %s does not exist", absWebDir)
	}

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = defaultPort
	}

	mux := http.NewServeMux()

	// register API handlers with database access
	api.Init(mux, db)

	// register static files
	fs := http.FileServer(http.Dir(absWebDir))
	mux.Handle("/", fs)

	addr := fmt.Sprintf(":%s", port)
	fmt.Printf("Server started at http://localhost%s\n", addr)

	server := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	errChan := make(chan error, 1)

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- fmt.Errorf("server failed: %w", err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errChan:
		return err
	case sig := <-sigChan:
		fmt.Printf("Received signal %s, shutting down...\n", sig)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			return fmt.Errorf("server shutdown failed: %w", err)
		}

		fmt.Println("Server gracefully stopped")
		return nil
	}
}
