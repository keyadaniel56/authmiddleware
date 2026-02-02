package tests

import (
	"os"
	"testing"

	"authmiddleware/config"
)

func TestLoadEnv(t *testing.T) {
	// Set test environment variables
	os.Setenv("PORT", "3000")
	os.Setenv("JWT_SECRET", "test-jwt-secret")

	config.LoadEnv()

	if config.AppConfig.Port != "3000" {
		t.Errorf("Expected Port to be '3000', got '%s'", config.AppConfig.Port)
	}

	if config.AppConfig.JWTSecret != "test-jwt-secret" {
		t.Errorf("Expected JWTSecret to be 'test-jwt-secret', got '%s'", config.AppConfig.JWTSecret)
	}
}

func TestLoadEnv_DefaultPort(t *testing.T) {
	// Clear PORT environment variable
	os.Unsetenv("PORT")
	os.Setenv("JWT_SECRET", "test-secret")

	config.LoadEnv()

	if config.AppConfig.Port != "8080" {
		t.Errorf("Expected default Port to be '8080', got '%s'", config.AppConfig.Port)
	}
}