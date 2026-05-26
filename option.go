package pget

// Options struct for parse command line arguments
type Options struct {
	Help          bool   `short:"h" long:"help"`
	NumConnection int    `short:"p" long:"procs" default:"1"`
	Output        string `short:"o" long:"output"`
	Timeout       int    `short:"t" long:"timeout" default:"10"`
	UserAgent     string `short:"u" long:"user-agent"`
	Referer       string `short:"r" long:"referer"`
	Update        bool   `long:"check-update"`
	Trace         bool   `long:"trace"`
}

func (opts *Options) parse(argv []string, version string) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (opts Options) usage(version string) []byte { _ = "STUB: not implemented"; return nil }

func (opts Options) isupdate(version string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
