package browser

import (
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

type Browser struct {
	Rod *rod.Browser
}

func New(headless bool) (*Browser, error) {
	u := launcher.New().
		Headless(false). // 👈 force VISIBLE browser
		MustLaunch()

	browser := rod.New().ControlURL(u).MustConnect()
	return &Browser{Rod: browser}, nil
}

func (b *Browser) Close() {
	b.Rod.MustClose()
}
