package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/smartcraze/todo/internal/config"
	"github.com/smartcraze/todo/internal/db"
	"github.com/smartcraze/todo/internal/handlers"
	"github.com/smartcraze/todo/internal/repository"
	"github.com/smartcraze/todo/internal/service"
)

func main() {
	cfg := config.MustLoad()
	db, err := db.ConnectDB(cfg.DatabaseURL)

	if err != nil {
		fmt.Printf("Error connecting to database: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Connected to database successfully")
	r := gin.Default()

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	todoRepository := repository.NewTodoRepository(db)
	todoService := service.NewTodoService(todoRepository)
	todoHandler := handlers.NewTodoHandler(todoService)

	r.GET("/todos", todoHandler.GetTodos)

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})

	go func() {
		fmt.Println("Server running on port", cfg.Port)

		if err := server.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			fmt.Printf("Server error: %v\n", err)
		}
	}()

	// Wait for shutdown signal
	stop := make(chan os.Signal, 1)

	signal.Notify(
		stop,
		os.Interrupt,
		syscall.SIGTERM,
	)

	<-stop

	fmt.Println("Shutting down server...")

	// Give existing requests time to finish
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		fmt.Printf("Server forced to shutdown: %v\n", err)
	}

	fmt.Println("Server stopped")
}
