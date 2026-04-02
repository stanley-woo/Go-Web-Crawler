package fetchers

import (
	"context"
	"io"

	"go-web-crawler/api"
)

type (
	Fetcher interface {
		io.Closer
		Fetch(ctx context.Context, url string, timeout int) (*api.CrawlResult, error, error)
	}
)
