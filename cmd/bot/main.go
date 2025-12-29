package main

import (
	"context"

	"github.com/joho/godotenv"

	"linkedin-automation/internal/auth"
	"linkedin-automation/internal/browser"
	"linkedin-automation/internal/connect"
	"linkedin-automation/internal/logger"
	"linkedin-automation/internal/message"
	"linkedin-automation/internal/search"
	"linkedin-automation/internal/stealth"
	"linkedin-automation/internal/storage"
)

func main() {
	logger.Info("Starting LinkedIn Automation Bot")

	// Load environment variables (.env)
	_ = godotenv.Load()

	// ---------------- STATE PERSISTENCE ----------------
	store := storage.NewJSONStore("state.json")

	// ---------------- BROWSER ----------------
	b, err := browser.New(false)
	if err != nil {
		logger.Error("Failed to start browser")
		return
	}
	defer b.Close()

	logger.Info("Browser started successfully")

	// ---------------- ADVANCED STEALTH ----------------
	fingerprint := stealth.NewFingerprint()
	fingerprint.Apply()

	mouse := stealth.NewMouse()
	mouse.MoveBezier()

	hover := stealth.NewHover()
	hover.RandomHover()

	scroll := stealth.NewScroll()
	scroll.RandomScroll()

	// ---------------- AUTH (POC) ----------------
	authService := auth.NewLinkedInAuth()
	_, _ = authService.RestoreSession(context.Background())
	_ = authService.Login(context.Background())

	// ---------------- BASIC STEALTH ----------------
	stealthController := stealth.NewHumanLike()
	stealthController.RandomDelay()

	// ---------------- SEARCH (PAGINATION + DEDUPE POC) ----------------
	searchService := search.NewLinkedInSearch()

	results, _ := searchService.SearchWithPagination(
		context.Background(),
		search.Query{
			Title:    "Software Engineer",
			Company:  "Any",
			Location: "India",
		},
		3,
	)

	for _, profile := range results {
		logger.Info("Collected profile: " + profile.Name + " | " + profile.URL)
	}

	// ---------------- RATE LIMIT ----------------
	limiter := storage.NewRateLimiter(1000) // 1 second delay

	// ---------------- CONNECT (PERSISTENT) ----------------
	connector := connect.NewLinkedInConnector(5, store)

	for _, profile := range results {
		limiter.Wait()

		_ = connector.Send(
			context.Background(),
			profile.URL,
			"Hi, would love to connect!",
		)
	}

	// ---------------- MESSAGING (PERSISTENT) ----------------
	messenger := message.NewLinkedInMessenger(store)

	accepted, _ := messenger.CheckAcceptedConnections(context.Background())

	for _, profileURL := range accepted {
		_ = messenger.SendMessage(
			context.Background(),
			profileURL,
			"Hi {{name}}, thanks for connecting! Looking forward to staying in touch.",
		)
	}

	logger.Info("Application flow completed successfully")
}
