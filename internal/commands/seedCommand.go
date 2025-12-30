package commands

import (
	"fmt"
	"interviewLiveCode/internal/infra/db"
	"interviewLiveCode/internal/infra/repository"
	"interviewLiveCode/internal/scripts"
	"log"

	"github.com/spf13/cobra"
)

// NewSeedCmd returns a new seed command.
// It requires the database connection config (you can inject dependencies if needed).
func NewSeedCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "seed",
		Short: "Seed the database with initial data",
		Long:  "Insert sample data into the database (e.g., default users).",
		Run: func(cmd *cobra.Command, args []string) {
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
			// defer database.Close()

			seeder := scripts.NewSeederImpl(repository.NewUserRepository(database), database)

			seeder.SeedUsers()

			fmt.Println("Database seeded successfully!")
		},
	}
}
