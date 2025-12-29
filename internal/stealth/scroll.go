package stealth

import (
	"math/rand"
	"time"

	"linkedin-automation/internal/logger"
)

type Scroll struct{}

func NewScroll() *Scroll {
	rand.Seed(time.Now().UnixNano())
	return &Scroll{}
}

func (s *Scroll) RandomScroll() {
	logger.Info("Scrolling page naturally (POC)")
	time.Sleep(time.Duration(300+rand.Intn(500)) * time.Millisecond)
	logger.Info("Scroll-back adjustment applied (POC)")
}
