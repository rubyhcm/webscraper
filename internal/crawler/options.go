package crawler

import (
	"time"
)

type Options struct {
	Timeout     time.Duration
	UserAgent   string
	Headless    bool
	ScrollDelay time.Duration
}
