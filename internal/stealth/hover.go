package stealth

import (
	"math/rand"
	"time"

	"linkedin-automation/internal/logger"
)

type Hover struct{}

func NewHover() *Hover {
	rand.Seed(time.Now().UnixNano())
	return &Hover{}
}

func (h *Hover) RandomHover() {
	logger.Info("Performing random mouse hover (POC)")
	time.Sleep(time.Duration(150+rand.Intn(300)) * time.Millisecond)
}
