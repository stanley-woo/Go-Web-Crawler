package http

import (
	"bytes"
	"context"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"

	"go-web-crawler/api"
	"golang.org/x/net/html"
)

type Fetcher struct {
	client *http.Client
}

func NewFetcher() *Fetcher {
	return &Fetcher{
		client: &http.Client{},
	}
}

func (f *Fetcher) Fetch(ctx context.Context, rawURL string) (*api.CrawlResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "StanleyCrawler/1.0")

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// We pass the bytes to multiple readers so we can parse links AND content
	links := f.extractLinks(bytes.NewReader(body), rawURL)
	content := f.extractHTML(bytes.NewReader(body))

	return &api.CrawlResult{
		OriginalUrl: rawURL,
		Links:       links,
		Content:     content,
		// RequestId is omitted; it will default to an empty string
	}, nil
}

func (f *Fetcher) extractLinks(body io.Reader, baseURL string) []string {
	var links []string
	base, _ := url.Parse(baseURL)
	tokenizer := html.NewTokenizer(body)
	for {
		tokenType := tokenizer.Next()

		if tokenType == html.ErrorToken {
			err := tokenizer.Err() // Changed from tokenType.Err() to tokenizer.Err()
			if err == io.EOF {
				return links
			}
			log.Printf("error tokenizing HTML: %v", err)
			return links
		}
		if tokenType == html.StartTagToken {
			token := tokenizer.Token()
			if token.Data == "a" {
				for _, attr := range token.Attr {
					if attr.Key == "href" {
						val, err := url.Parse(attr.Val)
						if err == nil {
							// Resolves relative links like '/about' to absolute URLs
							links = append(links, base.ResolveReference(val).String())
						}
						break
					}
				}
			}
		}
	}
}

func (f *Fetcher) extractHTML(body io.Reader) string {
	var builder strings.Builder
	tokenizer := html.NewTokenizer(body)

	for {
		tokenType := tokenizer.Next()

		if tokenType == html.ErrorToken {
			break // tokenizer.Err() handles the EOF internally here
		}

		// Logic Fix: Content exists in TextTokens, not StartTagTokens
		if tokenType == html.TextToken {
			data := strings.TrimSpace(tokenizer.Token().Data)
			if data != "" {
				builder.WriteString(data + " ")
			}
		}

		if builder.Len() >= 2000 { // Check Len() to ensure we have enough for a 500-rune slice
			break
		}
	}

	res := builder.String()
	runes := []rune(res) // Convert to runes to count characters, not bytes
	if len(runes) > 500 {
		return string(runes[:500])
	}
	return string(runes)
}

func (f *Fetcher) Close() error {
	f.client = nil
	return nil
}