package main

import (
	"fmt"
	"os"
	"golang.org/x/crypto/bcrypt"
	"language-learning-app/database"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Println("Usage: go run scripts/create-admin.go <username> <email> <password>")
		os.Exit(1)
	}

	username := os.Args[1]
	email := os.Args[2]
	password := os.Args[3]

	if err := database.InitDB(); err != nil {
		fmt.Printf("Failed to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer database.CloseDB()

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Printf("Failed to hash password: %v\n", err)
		os.Exit(1)
	}

	var userID int
	err = database.DB.QueryRow(
		"INSERT INTO users (username, email, password_hash, role) VALUES ($1, $2, $3, $4) ON CONFLICT (username) DO UPDATE SET password_hash = $3 RETURNING id",
		username, email, string(hashedPassword), "admin",
	).Scan(&userID)

	if err != nil {
		fmt.Printf("Failed to create admin user: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Admin user created/updated successfully! ID: %d\n", userID)
}

