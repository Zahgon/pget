package pget

import (
	"context"
)

// Pget structs
type Pget struct {
	Trace  bool
	Output string
	Procs  int
	URLs   []string

	args      []string
	timeout   int
	useragent string
	referer   string
}

// New for pget package
func New() *Pget { _ = "STUB: not implemented"; return nil }

// default

// Run execute methods in pget package
func (pget *Pget) Run(ctx context.Context, version string, args []string) error {
	_ = "STUB: not implemented"
	return nil
}

// TODO(codehex): calc maxIdleConnsPerHost

const (
	warningNumConnection = 4
	warningMessage       = "[WARNING] Using a large number of connections to 1 URL can lead to DOS attacks.\n" +
		"In most cases, `4` or less is enough. In addition, the case is increasing that if you use multiple connections to 1 URL does not increase the download speed with the spread of CDNs.\n" +
		"See: https://github.com/Code-Hex/pget#disclaimer\n" +
		"\n" +
		"Would you execute knowing these?\n"
)

// Ready method define the variables required to Download.
func (pget *Pget) Ready(version string, args []string) error { _ = "STUB: not implemented"; return nil }

func (pget *Pget) parseOptions(argv []string, version string) (*Options, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (pget *Pget) parseURLs() error {
	_ = "STUB: not implemented"

	// find url in args
	return nil
}

// scanning url from stdin
