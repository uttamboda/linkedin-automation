package connect

import "context"

type Service interface {
	Send(ctx context.Context, profileURL string, note string) error
}
