package pget

type causer interface {
	Cause() error
}

type ignore struct {
	err error
}

func makeIgnoreErr() ignore { _ = "STUB: not implemented"; return *new(ignore) }

// Error for options: version, usage
func (i ignore) Error() string { _ = "STUB: not implemented"; return "" }

func (i ignore) Cause() error {
	_ = "STUB: not implemented"

	// errTop get important message from wrapped error message
	return nil
}

func errTop(err error) error { _ = "STUB: not implemented"; return nil }
