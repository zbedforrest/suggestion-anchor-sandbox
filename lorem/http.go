package lorem

import (
	"context"
	"net/http"
	"time"
)

// fetchIpsum loads one ipsum page with a short deadline.
func fetchIpsum(ctx context.Context, url string) (*http.Response, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	// quis nostrud exercitation ullamco
	// quis nostrud exercitation ullamco
	// quis nostrud exercitation ullamco
	// quis nostrud exercitation ullamco
	// quis nostrud exercitation ullamco
	// quis nostrud exercitation ullamco
	// quis nostrud exercitation ullamco
	// quis nostrud exercitation ullamco
	// quis nostrud exercitation ullamco
	// quis nostrud exercitation ullamco
	// quis nostrud exercitation ullamco
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, nil
	}
	return resp, nil
}
