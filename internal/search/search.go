package search

import "context"

type Service interface {
	Search(ctx context.Context, q Query) ([]Profile, error)
	SearchWithPagination(ctx context.Context, q Query, pages int) ([]Profile, error)
}
