// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package image

import (
	"fmt"
	"io"
	"net/http"
)

// maxTokenResponseSize caps the body of one auth token response.
//
// A registry names any token server in its WWW-Authenticate header, and containerd
// decodes that server's JSON reply without a limit. Real token responses are a few KiB.
const maxTokenResponseSize = 256 * 1024

// limitBodyTransport fails reading a response body past limit bytes.
type limitBodyTransport struct {
	base  http.RoundTripper
	limit int64
}

// RoundTrip implements [http.RoundTripper].
func (t *limitBodyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}

	resp.Body = &limitedBody{
		body:  resp.Body,
		r:     io.LimitReader(resp.Body, t.limit+1),
		limit: t.limit,
	}

	return resp, nil
}

// CloseIdleConnections closes idle connections of the base transport.
//
// It is called by [http.Client.CloseIdleConnections].
func (t *limitBodyTransport) CloseIdleConnections() {
	if closer, ok := t.base.(interface{ CloseIdleConnections() }); ok {
		closer.CloseIdleConnections()
	}
}

type limitedBody struct {
	body  io.ReadCloser
	r     io.Reader
	limit int64
	read  int64

	// err is set once the limit is exceeded, and returned by every later Read.
	err error
}

func (b *limitedBody) Read(p []byte) (int, error) {
	if b.err != nil {
		return 0, b.err
	}

	n, err := b.r.Read(p)
	b.read += int64(n)

	if b.read > b.limit {
		b.err = fmt.Errorf("response body exceeded %d bytes", b.limit)

		// r reads at most limit+1 bytes, so this drops only the one byte past the limit
		return n - int(b.read-b.limit), b.err
	}

	return n, err
}

func (b *limitedBody) Close() error {
	return b.body.Close()
}
