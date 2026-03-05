package auth

import (
	"fmt"
	"os"
)

func GetToken() (string, error) {
	token := os.Getenv("MONDAY_API_TOKEN")
	if token == "" {
		return "", fmt.Errorf("MONDAY_API_TOKEN environment variable is required")
	}
	return token, nil
}
