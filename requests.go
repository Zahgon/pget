package pget

import (
	"context"
	"net/http"
	"time"
)

// Range struct for range access
type Range struct {
	low  int64
	high int64
}

func isNotLastURL(url, purl string) bool { _ = "STUB: not implemented"; return false }

// CheckConfig is a configuration to check download target.
type CheckConfig struct {
	URLs    []string
	Timeout time.Duration
	Client  *http.Client
}

// Target represensts download target.
type Target struct {
	Filename      string
	ContentLength int64
	URLs          []string
}

// Check checks be able to download from targets
func Check(ctx context.Context, c *CheckConfig) (*Target, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func getMirrorInfos(ctx context.Context, client *http.Client, urls []string) ([]*mirrorInfo, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type mirrorInfo struct {
	RetrievedURL  string
	ContentLength int64
	Filename      string
}

func getMirrorInfo(ctx context.Context, client *http.Client, url string) (*mirrorInfo, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// To perform with the correct "range access"
// get the last url in the redirect

// check contents are the same on each mirrors
func checkEachContent(infos []*mirrorInfo) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
