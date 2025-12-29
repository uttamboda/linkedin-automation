package connect

import (
	"context"
	"fmt"

	"linkedin-automation/internal/logger"
	"linkedin-automation/internal/storage"
)

type LinkedInConnector struct {
	DailyLimit int
	Store      *storage.JSONStore
}

func NewLinkedInConnector(limit int, store *storage.JSONStore) *LinkedInConnector {
	return &LinkedInConnector{
		DailyLimit: limit,
		Store:      store,
	}
}

func (c *LinkedInConnector) Send(ctx context.Context, profileURL string, note string) error {
	if c.Store.State.SentConnections[profileURL] {
		logger.Info("Connection already sent to: " + profileURL)
		return nil
	}

	if len(c.Store.State.SentConnections) >= c.DailyLimit {
		logger.Info("Daily connection limit reached")
		return nil
	}

	logger.Info("Sending connection request (POC): " + profileURL)
	if note != "" {
		logger.Info("With note: " + note)
	}

	c.Store.State.SentConnections[profileURL] = true
	c.Store.Save()

	logger.Info(fmt.Sprintf("Connections sent today: %d", len(c.Store.State.SentConnections)))
	return nil
}
