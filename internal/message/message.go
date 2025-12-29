package message

import "context"

type Service interface {
	CheckAcceptedConnections(ctx context.Context) ([]string, error)
	SendMessage(ctx context.Context, profileURL string, template string) error
}
