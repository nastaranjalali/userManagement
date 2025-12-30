package scripts

import (
	"fmt"
	"log"

	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"

	"interviewLiveCode/internal/infra/models"
	"interviewLiveCode/internal/infra/repository"
)

type SeederImpl struct {
	userRepo repository.UserRepositoy
	db       *gorm.DB
}

func NewSeederImpl(userRepo repository.UserRepositoy, db *gorm.DB) *SeederImpl {
	return &SeederImpl{
		userRepo: userRepo,
		db:       db,
	}
}

func (s *SeederImpl) SeedUsers() error {
	err := InitTables(s.db)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("im running")
	users, err := readUsersFromFile("internal/scripts/users_data.json")
	if err != nil {
		return err
	}

	log.Printf("Starting to seed %d users...\n", len(users))

	// Semaphore channel for limiting max 10 concurrent goroutines
	sem := make(chan struct{}, 10)

	var g errgroup.Group

	for _, u := range users {
		u := u            // capture loop variable
		sem <- struct{}{} // acquire slot

		g.Go(func() error {
			defer func() { <-sem }() // release slot

			addresses := make([]models.Address, len(u.Addresses))
			for i, a := range u.Addresses {
				addresses[i] = models.Address{
					Street:  a.Street,
					City:    a.City,
					State:   a.State,
					ZipCode: a.ZipCode,
					Country: a.Country,
				}
			}

			err := s.userRepo.CreateUser(&models.User{
				Username:    u.ID,
				Email:       u.Email,
				PhoneNumber: u.PhoneNumber,
				Addresses:   addresses,
			})

			if err != nil {
				log.Printf("Failed to insert user %s: %v\n", u.ID, err)
			} else {
				log.Printf("Inserted user %s successfully\n", u.ID)
			}

			return nil
		})
	}

	// Wait for all goroutines to finish
	if err := g.Wait(); err != nil {
		return err
	}

	log.Println("Seeding completed.")
	return nil
}
