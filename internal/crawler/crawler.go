package crawler

import (
	"context"
	"fmt"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
)

type Crawler struct {
	opts Options
}

func NewCrawler(opts Options) *Crawler {
	return &Crawler{
		opts: opts,
	}
}

func (c *Crawler) Fetch(url string) (string, error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", c.opts.Headless),
		chromedp.UserAgent(c.opts.UserAgent),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, c.opts.Timeout)
	defer cancel()

	var htmlContent string

	err := chromedp.Run(ctx,
		emulation.SetDeviceMetricsOverride(1920, 1080, 1, false),
		chromedp.Navigate(url),
		// Wait for body to be present
		chromedp.WaitReady("body", chromedp.ByQuery),
		// Scroll to bottom to trigger lazy loading
		chromedp.Evaluate(`window.scrollTo(0, document.body.scrollHeight);`, nil),
		// Wait a bit for JS to render after scroll
		chromedp.Sleep(c.opts.ScrollDelay),
		// Capture outer HTML
		chromedp.OuterHTML("html", &htmlContent, chromedp.ByQuery),
	)

	if err != nil {
		return "", fmt.Errorf("failed to fetch %s: %w", url, err)
	}

	return htmlContent, nil
}
