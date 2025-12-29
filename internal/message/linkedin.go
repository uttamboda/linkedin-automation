package message

import (
	"context"
	"strings"

	"linkedin-automation/internal/logger"
	"linkedin-automation/internal/storage"
)

type LinkedInMessenger struct {
	Store *storage.JSONStore
}

func NewLinkedInMessenger(store *storage.JSONStore) *LinkedInMessenger {
	return &LinkedInMessenger{Store: store}
}

func (m *LinkedInMessenger) CheckAcceptedConnections(ctx context.Context) ([]string, error) {
	logger.Info("Checking accepted connections (POC)")
	return []string{
		"https://linkedin.com/in/demo",
	}, nil
}

func (m *LinkedInMessenger) SendMessage(ctx context.Context, profileURL string, template string) error {
	if m.Store.State.SentMessages[profileURL] {
		logger.Info("Message already sent to: " + profileURL)
		return nil
	}

	message := strings.ReplaceAll(template, "{{name}}", "Demo User")

	logger.Info("Sending follow-up message (POC)")
	logger.Info("To: " + profileURL)
	logger.Info("Message: " + message)

	m.Store.State.SentMessages[profileURL] = true
	m.Store.Save()
	return nil
}
