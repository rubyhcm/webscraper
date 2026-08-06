package main

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.uber.org/zap"

	"webscraper/internal/config"
	"webscraper/internal/converter"
	"webscraper/internal/crawler"
	"webscraper/internal/parser"
	"webscraper/internal/storage"
)

var (
	cfgFile string
	logger  *zap.Logger
	cfg     *config.Config
)

var rootCmd = &cobra.Command{
	Use:   "scraper",
	Short: "A web scraper that converts web pages to markdown",
}

var fetchCmd = &cobra.Command{
	Use:   "fetch [url]",
	Short: "Fetch a URL and save it as markdown",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var urls []string
		
		inputUrl := ""
		if len(args) > 0 {
			inputUrl = args[0]
		}
		
		inputFlag, _ := cmd.Flags().GetString("input")
		
		if inputUrl != "" {
			urls = append(urls, inputUrl)
		}
		
		if inputFlag != "" {
			// Read urls from file (basic implementation for now)
			content, err := os.ReadFile(inputFlag)
			if err != nil {
				return err
			}
			// not robust but enough for basic testing
			urls = append(urls, string(content))
		}

		if len(urls) == 0 {
			return fmt.Errorf("no URL provided")
		}

		opts := crawler.Options{
			Timeout:     cfg.Timeout,
			UserAgent:   cfg.UserAgent,
			Headless:    cfg.Headless,
			ScrollDelay: 2 * time.Second, // wait for lazy load
		}

		cw := crawler.NewCrawler(opts)
		pr := parser.NewParser(cfg.Selectors)
		cv := converter.NewConverter()
		wr := storage.NewWriter(logger, cfg.OutputDir)

		for _, u := range urls {
			logger.Info("Fetching URL", zap.String("url", u))
			
			rawHTML, err := cw.Fetch(u)
			if err != nil {
				logger.Error("Failed to fetch", zap.Error(err))
				continue
			}

			title, parsedHTML, err := pr.Parse(rawHTML)
			if err != nil {
				logger.Error("Failed to parse HTML", zap.Error(err))
				continue
			}

			markdown, err := cv.Convert(parsedHTML)
			if err != nil {
				logger.Error("Failed to convert to markdown", zap.Error(err))
				continue
			}

			err = wr.Save(storage.PageData{
				URL:       u,
				Title:     title,
				Content:   markdown,
				ScrapedAt: time.Now(),
			})
			if err != nil {
				logger.Error("Failed to save markdown", zap.Error(err))
			}
			
			// Rate limiting
			time.Sleep(cfg.RateLimit)
		}

		return nil
	},
}

var crawlCmd = &cobra.Command{
	Use:   "crawl [url]",
	Short: "Crawl a website starting from a URL",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		startUrl := args[0]
		depth, _ := cmd.Flags().GetInt("depth")

		opts := crawler.Options{
			Timeout:     cfg.Timeout,
			UserAgent:   cfg.UserAgent,
			Headless:    cfg.Headless,
			ScrollDelay: 2 * time.Second,
		}

		cw := crawler.NewCrawler(opts)
		pr := parser.NewParser(cfg.Selectors)
		cv := converter.NewConverter()
		wr := storage.NewWriter(logger, cfg.OutputDir)

		visited := make(map[string]bool)
		
		normalizeURL := func(raw string) string {
			u, err := url.Parse(raw)
			if err != nil {
				return raw
			}
			u.Fragment = ""
			if strings.HasSuffix(u.Path, "/index.html") {
				u.Path = strings.TrimSuffix(u.Path, "index.html")
			}
			if len(u.Path) > 1 && strings.HasSuffix(u.Path, "/") {
				u.Path = strings.TrimSuffix(u.Path, "/")
			}
			return u.String()
		}
		
		startUrl = normalizeURL(startUrl)
		queue := []string{startUrl}
		currentDepth := 0

		for len(queue) > 0 && currentDepth <= depth {
			var nextQueue []string

			for _, u := range queue {
				normalizedU := normalizeURL(u)
				if visited[normalizedU] {
					continue
				}
				visited[normalizedU] = true

				logger.Info("Crawling URL", zap.String("url", u), zap.Int("depth", currentDepth))
				
				rawHTML, err := cw.Fetch(u)
				if err != nil {
					logger.Error("Failed to fetch", zap.Error(err))
					continue
				}

				title, parsedHTML, err := pr.Parse(rawHTML)
				if err != nil {
					logger.Error("Failed to parse HTML", zap.Error(err))
					continue
				}

				markdown, err := cv.Convert(parsedHTML)
				if err != nil {
					logger.Error("Failed to convert to markdown", zap.Error(err))
					continue
				}

				err = wr.Save(storage.PageData{
					URL:       u,
					Title:     title,
					Content:   markdown,
					ScrapedAt: time.Now(),
				})
				if err != nil {
					logger.Error("Failed to save markdown", zap.Error(err))
				}
				
				if currentDepth < depth {
					links, err := pr.ExtractLinks(rawHTML, u)
					if err == nil {
						for _, link := range links {
							if !visited[link] {
								nextQueue = append(nextQueue, link)
							}
						}
					}
				}

				// Rate limiting
				time.Sleep(cfg.RateLimit)
			}
			
			queue = nextQueue
			currentDepth++
		}

		return nil
	},
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is ./config.yaml)")
	
	fetchCmd.Flags().StringP("input", "i", "", "Input file containing URLs")
	rootCmd.AddCommand(fetchCmd)
	
	crawlCmd.Flags().IntP("depth", "d", 1, "Maximum crawl depth")
	rootCmd.AddCommand(crawlCmd)
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.AddConfigPath(".")
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
	}

	viper.AutomaticEnv()

	cfg = config.DefaultConfig()
	if err := viper.ReadInConfig(); err == nil {
		fmt.Println("Using config file:", viper.ConfigFileUsed())
		if err := viper.Unmarshal(cfg); err != nil {
			fmt.Println("Error unmarshaling config:", err)
		}
	}
}

func main() {
	var err error
	logger, err = zap.NewDevelopment()
	if err != nil {
		fmt.Printf("Can't initialize zap logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
