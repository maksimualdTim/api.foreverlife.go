package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"api.foreverlire.pro/internal/auth/model"
	"api.foreverlire.pro/internal/auth/phone"
	"api.foreverlire.pro/internal/auth/repository"
	"api.foreverlire.pro/internal/auth/service"
	"api.foreverlire.pro/internal/config"
	"api.foreverlire.pro/internal/database"
	"golang.org/x/term"
)

func main() {
	var (
		firstName  string
		lastName   string
		phoneValue string
	)

	flag.StringVar(
		&firstName,
		"first-name",
		"",
		"User first name",
	)

	flag.StringVar(
		&lastName,
		"last-name",
		"",
		"User last name",
	)

	flag.StringVar(
		&phoneValue,
		"phone",
		"",
		"User phone number",
	)

	flag.Parse()

	firstName = strings.TrimSpace(firstName)
	lastName = strings.TrimSpace(lastName)
	phoneValue = strings.TrimSpace(phoneValue)

	if firstName == "" {
		log.Fatal("first-name is required")
	}

	if lastName == "" {
		log.Fatal("last-name is required")
	}

	if phoneValue == "" {
		log.Fatal("phone is required")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf(
			"load config: %v",
			err,
		)
	}

	normalizedPhone, err := phone.Normalize(
		phoneValue,
		"UZ",
	)
	if err != nil {
		log.Fatalf(
			"invalid phone: %v",
			err,
		)
	}

	password, err := readPassword()
	if err != nil {
		log.Fatalf(
			"read password: %v",
			err,
		)
	}

	if err := service.ValidatePassword(
		password,
	); err != nil {
		log.Fatalf(
			"invalid password: %v",
			err,
		)
	}

	passwordHash, err := service.HashPassword(
		password,
	)
	if err != nil {
		log.Fatalf(
			"hash password: %v",
			err,
		)
	}

	ctx := context.Background()

	pool, err := database.NewPostgres(
		ctx,
		cfg.DatabaseURL,
	)
	if err != nil {
		log.Fatalf(
			"connect database: %v",
			err,
		)
	}
	defer pool.Close()

	executor := database.NewExecutor(pool)

	users := repository.NewUserRepository(
		executor,
	)

	transactor := database.NewTransactor(
		pool,
	)

	publicIDs := service.NewPublicIDGenerator(
		cfg.User.PublicIdSecret,
	)

	var createdUser *model.User

	err = transactor.WithinTransaction(
		ctx,
		func(ctx context.Context) error {
			createdUser, err = users.Create(
				ctx,
				model.CreateParams{
					FirstName:    firstName,
					LastName:     lastName,
					Phone:        normalizedPhone,
					PasswordHash: passwordHash,
					SponsorID:    nil,
					Status:       model.StatusActive,
				},
			)
			if err != nil {
				return fmt.Errorf(
					"create user: %w",
					err,
				)
			}

			publicID, err := publicIDs.Generate(
				createdUser.ID,
			)
			if err != nil {
				return fmt.Errorf(
					"generate public id: %w",
					err,
				)
			}

			if err := users.SetPublicID(
				ctx,
				createdUser.ID,
				publicID,
			); err != nil {
				return fmt.Errorf(
					"set public id: %w",
					err,
				)
			}

			createdUser.PublicID = publicID

			return nil
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println()
	fmt.Println("User created successfully")
	fmt.Printf(
		"ID:        %d\n",
		createdUser.ID,
	)
	fmt.Printf(
		"Public ID: %s\n",
		createdUser.PublicID,
	)
	fmt.Printf(
		"Phone:     %s\n",
		createdUser.Phone,
	)
	fmt.Printf(
		"Status:    %s\n",
		createdUser.Status,
	)
}

func readPassword() (
	string,
	error,
) {
	fmt.Print("Password: ")

	passwordBytes, err := term.ReadPassword(
		int(os.Stdin.Fd()),
	)

	fmt.Println()

	if err != nil {
		return "", err
	}

	password := string(passwordBytes)

	fmt.Print("Confirm password: ")

	confirmationBytes, err := term.ReadPassword(
		int(os.Stdin.Fd()),
	)

	fmt.Println()

	if err != nil {
		return "", err
	}

	if password != string(confirmationBytes) {
		return "", errors.New(
			"password confirmation does not match",
		)
	}

	return password, nil
}
