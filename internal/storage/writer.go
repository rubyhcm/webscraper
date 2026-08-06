package storage

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"go.uber.org/zap"
)

type Writer struct {
	logger    *zap.Logger
	outputDir string
}

type PageData struct {
	URL       string
	Title     string
	Content   string
	ScrapedAt time.Time
}

func NewWriter(logger *zap.Logger, outputDir string) *Writer {
	return &Writer{
		logger:    logger,
		outputDir: outputDir,
	}
}

func (w *Writer) Save(page PageData) error {
	u, err := url.Parse(page.URL)
	if err != nil {
		return fmt.Errorf("invalid url %s: %w", page.URL, err)
	}

	domain := u.Host
	if domain == "" {
		return fmt.Errorf("could not extract domain from %s", page.URL)
	}

	// Create directory for domain
	domainDir := filepath.Join(w.outputDir, domain)
	if err := os.MkdirAll(domainDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", domainDir, err)
	}

	// Slugify path to create filename
	filename := slugify(u.Path)
	if filename == "" {
		filename = "index"
	}
	filePath := filepath.Join(domainDir, filename+".md")

	// Prepare content with frontmatter
	frontmatter := fmt.Sprintf(`---
url: "%s"
title: "%s"
scraped_at: "%s"
domain: "%s"
---

`, page.URL, escapeQuotes(page.Title), page.ScrapedAt.Format(time.RFC3339), domain)

	fullContent := frontmatter + page.Content + fmt.Sprintf("\n\n---\n*Scraped from: %s*\n", page.URL)

	err = os.WriteFile(filePath, []byte(fullContent), 0644)
	if err != nil {
		return fmt.Errorf("failed to write file %s: %w", filePath, err)
	}

	w.logger.Info("Saved markdown", zap.String("url", page.URL), zap.String("file", filePath))
	return nil
}

var nonAlphanumericRegex = regexp.MustCompile(`[^a-zA-Z0-9]+`)

func slugify(text string) string {
	text = strings.ToLower(text)
	text = nonAlphanumericRegex.ReplaceAllString(text, "-")
	text = strings.Trim(text, "-")
	return text
}

func escapeQuotes(text string) string {
	return strings.ReplaceAll(text, `"`, `\"`)
}
