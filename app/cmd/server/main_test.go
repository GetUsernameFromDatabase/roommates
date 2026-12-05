package main

import (
	"os"
	"testing"

	"roommates/internal/services"

	"golang.org/x/crypto/bcrypt"
)

func TestMain(m *testing.M) {
	services.BcryptCost = bcrypt.MinCost
	os.Exit(m.Run())
}
