package stealth

import (
	"math/rand"
	"time"

	"linkedin-automation/internal/logger"
)

type Mouse struct{}

func NewMouse() *Mouse {
	rand.Seed(time.Now().UnixNano())
	return &Mouse{}
}

func (m *Mouse) MoveBezier() {
	// ⚠️ Real Bezier math skipped (POC)
	logger.Info("Moving mouse using Bezier curve (POC)")
	time.Sleep(time.Duration(200+rand.Intn(300)) * time.Millisecond)
	logger.Info("Mouse overshoot and correction applied (POC)")
}
