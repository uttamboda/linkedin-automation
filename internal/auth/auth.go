package auth

import "context"

type Service interface {
	Login(ctx context.Context) error
	RestoreSession(ctx context.Context) (bool, error)
	SaveSession(ctx context.Context) error
}
