package app

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"
)

// healthcheckTimeout is above the server's own 2 s database deadline.
const healthcheckTimeout = 3 * time.Second

// Healthcheck GETs the local health endpoint. Only the port of httpAddr
// matters: the probe always targets 127.0.0.1, whatever interface the server
// binds. It returns nil on 200 and an error otherwise.
func Healthcheck(ctx context.Context, httpAddr string) error {
	_, port, err := net.SplitHostPort(httpAddr)
	if err != nil {
		return fmt.Errorf("parsing HTTP_ADDR %q: %w", httpAddr, err)
	}
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return fmt.Errorf("HTTP_ADDR %q has no numeric port", httpAddr)
	}

	ctx, cancel := context.WithTimeout(ctx, healthcheckTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:"+port+"/api/v1/health", nil)
	if err != nil {
		return fmt.Errorf("building request: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("health request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health returned status %d", resp.StatusCode)
	}
	return nil
}
