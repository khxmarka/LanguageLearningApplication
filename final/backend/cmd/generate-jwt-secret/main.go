package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

func main() {
	// Generate 32 random bytes (256 bits) for JWT secret
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		fmt.Printf("Error generating random bytes: %v\n", err)
		return
	}

	// Encode to base64 for easy use in .env file
	secret := base64.URLEncoding.EncodeToString(bytes)
	fmt.Println("Generated JWT_SECRET:")
	fmt.Println(secret)
	fmt.Println("\nAdd this to your .env file:")
	fmt.Printf("JWT_SECRET=%s\n", secret)
}

