package stealth

import (
	"math/rand"
	"time"
)

type HumanLike struct{}

func NewHumanLike() *HumanLike {
	rand.Seed(time.Now().UnixNano())
	return &HumanLike{}
}

func (h *HumanLike) RandomDelay() {
	time.Sleep(time.Duration(800+rand.Intn(1200)) * time.Millisecond)
}

func (h *HumanLike) TypeDelay() {
	time.Sleep(time.Duration(100+rand.Intn(200)) * time.Millisecond)
}

func (h *HumanLike) ScrollDelay() {
	time.Sleep(time.Duration(500+rand.Intn(800)) * time.Millisecond)
}
