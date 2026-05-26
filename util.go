package pget

func getPartialDirname(targetDir, filename string, procs int) string {
	_ = "STUB: not implemented"
	return ""
}

// getPartialFilePath returns the path of the partial file
func getPartialFilePath(targetDir, filename string, id, procs int) string {
	_ = "STUB: not implemented"
	return ""
}

// checkProgress In order to confirm the degree of progress
func checkProgress(dirname string) (int64, error) { _ = "STUB: not implemented"; return 0, nil }

func subDirsize(dirname string) (int64, error) { _ = "STUB: not implemented"; return 0, nil }

func makeRange(i, procs int, rangeSize, contentLength int64) Range {
	_ = "STUB: not implemented"
	return *new(Range)
}

func (r Range) BytesRange() string { _ = "STUB: not implemented"; return "" }
