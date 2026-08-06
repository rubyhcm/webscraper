package parser

import (
	"bytes"
	"fmt"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
	"webscraper/internal/config"
)

type Parser struct {
	selectors config.Selectors
}

func NewParser(cfg config.Selectors) *Parser {
	return &Parser{
		selectors: cfg,
	}
}

func (p *Parser) Parse(rawHTML string) (string, string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(rawHTML))
	if err != nil {
		return "", "", err
	}

	title := doc.Find("title").First().Text()
	title = strings.TrimSpace(title)

	// Exclude unwanted elements
	for _, sel := range p.selectors.Exclude {
		doc.Find(sel).Remove()
	}

	// Try to find main content
	var mainContent *goquery.Selection
	for _, sel := range p.selectors.Include {
		main := doc.Find(sel)
		if main.Length() > 0 {
			fmt.Printf("Found %d elements for selector %s\n", main.Length(), sel)
			// Wrap all matched nodes in a div to keep them together
			wrapper := goquery.NewDocumentFromNode(&html.Node{
				Type: html.ElementNode,
				Data: "div",
			}).Selection
			
			main.Each(func(i int, s *goquery.Selection) {
				wrapper.AppendSelection(s.Clone())
			})
			mainContent = wrapper
			break
		}
	}

	if mainContent == nil {
		fmt.Println("No include selectors found, fallback to body")
		// Fallback to body if none of the include selectors found
		mainContent = doc.Find("body")
	}

	// Clean up empty elements, but leave <pre> alone if it has text
	mainContent.Find("*").Each(func(i int, s *goquery.Selection) {
		if s.Is("pre") || s.Is("img") || s.Is("br") || s.Is("hr") {
			return
		}
		if strings.TrimSpace(s.Text()) == "" && s.Children().Length() == 0 {
			s.Remove()
		}
	})

	var buf bytes.Buffer
	for _, node := range mainContent.Nodes {
		err := html.Render(&buf, node)
		if err != nil {
			return "", "", err
		}
	}
	
	renderedHTML := buf.String()
	fmt.Printf("Rendered HTML length: %d\n", len(renderedHTML))

	return title, renderedHTML, nil
}

func (p *Parser) ExtractLinks(rawHTML string, baseURL string) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(rawHTML))
	if err != nil {
		return nil, err
	}

	base, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}

	var links []string
	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists {
			return
		}

		u, err := url.Parse(href)
		if err != nil {
			return
		}

		// Resolve relative URLs
		resolved := base.ResolveReference(u)
		
		// Remove fragments
		resolved.Fragment = ""

		// Only include links from the same host and http/https
		if resolved.Host == base.Host && (resolved.Scheme == "http" || resolved.Scheme == "https") {
			links = append(links, resolved.String())
		}
	})

	return links, nil
}
