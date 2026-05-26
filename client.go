package pget

import (
	"context"
	"net"
	"net/http"
)

func newDownloadClient(maxIdleConnsPerHost int) *http.Client { _ = "STUB: not implemented"; return nil }

// no limit

func newClient(client *http.Client) *http.Client { _ = "STUB: not implemented"; return nil }

// Prevents too many dials happening at once, because we've observed that that increases the thread
// count in the app, to several times more than is actually necessary - presumably due to a blocking OS
// call somewhere. It's tidier to avoid creating those excess OS threads.
// Even our change from Dial (deprecated) to DialContext did not replicate the effect of dialRateLimiter.
//
// see: https://github.com/Azure/azure-storage-azcopy/blob/058bd5bc5b970074520e4ee088b15328d888c483/ste/mgr-JobPartMgr.go#L117-L124
type dialRateLimiter struct {
	dialer *net.Dialer
	sem    chan struct{}
}

func newDialRateLimiter(dialer *net.Dialer) *dialRateLimiter {
	_ = "STUB: not implemented"
	// exact value doesn't matter too much, but too low will be too slow,
	// and too high will reduce the beneficial effect on thread count
	return nil
}

func (d *dialRateLimiter) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	_ = "STUB: not implemented"
	return *new(net.Conn), nil
}
