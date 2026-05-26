package pget

import (
	"context"
	"net/http"

	"github.com/cheggaaa/pb/v3"
)

type assignTasksConfig struct {
	Procs         int
	TaskSize      int64 // download filesize per task
	ContentLength int64 // full download filesize
	URLs          []string
	PartialDir    string
	Filename      string
	Client        *http.Client
}

type task struct {
	ID         int
	Procs      int
	URL        string
	Range      Range
	PartialDir string
	Filename   string
	Client     *http.Client
}

func (t *task) destPath() string { _ = "STUB: not implemented"; return "" }

func (t *task) String() string { _ = "STUB: not implemented"; return "" }

type makeRequestOption struct {
	useragent string
	referer   string
}

func (t *task) makeRequest(ctx context.Context, opt *makeRequestOption) (*http.Request, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// set download ranges

// set useragent

// set referer

// assignTasks creates task to assign it to each goroutines
func assignTasks(c *assignTasksConfig) []*task { _ = "STUB: not implemented"; return nil }

// check if the part is fully downloaded

// skip as the part is already downloaded

// make low range from this next byte

type DownloadConfig struct {
	Filename      string
	Dirname       string
	ContentLength int64
	Procs         int
	URLs          []string
	Client        *http.Client

	*makeRequestOption
}

type DownloadOption func(c *DownloadConfig)

func WithUserAgent(ua, version string) DownloadOption {
	_ = "STUB: not implemented"
	return *new(DownloadOption)
}

func WithReferer(referer string) DownloadOption {
	_ = "STUB: not implemented"
	return *new(DownloadOption)
}

func Download(ctx context.Context, c *DownloadConfig, opts ...DownloadOption) error {
	_ = "STUB: not implemented"
	return nil
}

// create download location

type parallelDownloadConfig struct {
	ContentLength int64
	Tasks         []*task
	PartialDir    string
	*makeRequestOption
}

func parallelDownload(ctx context.Context, c *parallelDownloadConfig) error {
	_ = "STUB: not implemented"
	return nil
}

// check file size already downloaded for resume

func (t *task) download(req *http.Request, bar *pb.ProgressBar) error {
	_ = "STUB: not implemented"
	return nil
}

func bindFiles(c *DownloadConfig, partialDir string) error { _ = "STUB: not implemented"; return nil }

// remove a file in download location for join

// remove download location
// RemoveAll reason: will create .DS_Store in download location if execute on mac
