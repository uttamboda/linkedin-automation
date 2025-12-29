package auth

import (
	"context"
	"os"

	"linkedin-automation/internal/logger"
)

type LinkedInAuth struct {
	Email    string
	Password string
}

func NewLinkedInAuth() *LinkedInAuth {
	return &LinkedInAuth{
		Email:    os.Getenv("LINKEDIN_EMAIL"),
		Password: os.Getenv("LINKEDIN_PASSWORD"),
	}
}

func (a *LinkedInAuth) Login(ctx context.Context) error {
	logger.Info("Starting login flow (POC)")

	if a.Email == "" || a.Password == "" {
		logger.Error("Credentials missing in env")
		return nil
	}

	logger.Info("Login flow simulated successfully")
	return nil
}

func (a *LinkedInAuth) RestoreSession(ctx context.Context) (bool, error) {
	logger.Info("Checking existing session (simulated)")
	return false, nil
}

func (a *LinkedInAuth) SaveSession(ctx context.Context) error {
	logger.Info("Saving session (simulated)")
	return nil
}
