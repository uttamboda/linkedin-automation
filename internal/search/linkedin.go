package search

import (
	"context"
	"fmt"

	"linkedin-automation/internal/logger"
)

type LinkedInSearch struct{}

func NewLinkedInSearch() *LinkedInSearch {
	return &LinkedInSearch{}
}

// Single-page search (existing)
func (s *LinkedInSearch) Search(ctx context.Context, q Query) ([]Profile, error) {
	logger.Info("Searching profiles (POC)")
	logger.Info("Title: " + q.Title)

	return []Profile{
		{Name: "Demo User", URL: "https://linkedin.com/in/demo"},
	}, nil
}

// Pagination + Duplicate Detection (POC)
func (s *LinkedInSearch) SearchWithPagination(
	ctx context.Context,
	q Query,
	pages int,
) ([]Profile, error) {

	logger.Info("Starting paginated search (POC)")

	seen := make(map[string]bool) // duplicate detector
	results := []Profile{}

	for page := 1; page <= pages; page++ {
		logger.Info(fmt.Sprintf("Processing page %d", page))

		// ⚠️ Real pagination intentionally skipped
		mockPageResults := []Profile{
			{Name: "Demo User", URL: "https://linkedin.com/in/demo"},
			{Name: "Demo User 2", URL: "https://linkedin.com/in/demo2"},
		}

		for _, p := range mockPageResults {
			if seen[p.URL] {
				logger.Info("Duplicate skipped: " + p.URL)
				continue
			}

			seen[p.URL] = true
			results = append(results, p)
		}
	}

	logger.Info(fmt.Sprintf("Total unique profiles collected: %d", len(results)))
	return results, nil
}
