package commands

import (
	"context"
	"interviewLiveCode/internal/app/services"
	"interviewLiveCode/internal/delivery/rest"
	"interviewLiveCode/internal/delivery/rest/handlers"
	"interviewLiveCode/internal/infra/db"
	"interviewLiveCode/internal/infra/repository"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "interviewLiveCode",
	Short: "Interview LiveCode application",
	// If no subcommand is provided, run the HTTP server by default
	Run: func(cmd *cobra.Command, args []string) {
		runServer()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func runServer() {
	cfg := db.Config{
		Host:     "localhost",
		Port:     5432,
		User:     "myuser",
		Password: "mypassword",
		DBName:   "mydb",
		SSLMode:  "disable",
	}

	database, err := db.NewPostgresConnection(cfg)
	if err != nil {
		log.Fatal(err)
	}

	userManagementService := services.NewUserManagementService(repository.NewUserRepository(database))

	restServer := rest.NewRestServer(handlers.NewUserHandler(userManagementService))

	mux := restServer.BuildMux()

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		log.Println("Server is running on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("ListenAndServe error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server stopped gracefully")
}
