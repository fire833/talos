// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package image

import (
	"bufio"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type staticBodyTransport struct {
	body string
}

func (t staticBodyTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(t.body)),
	}, nil
}

func limitedResponseBody(t *testing.T, body string, limit int64) io.ReadCloser {
	t.Helper()

	transport := &limitBodyTransport{base: staticBodyTransport{body: body}, limit: limit}

	resp, err := transport.RoundTrip(&http.Request{})
	require.NoError(t, err)

	return resp.Body
}

func TestLimitedBody(t *testing.T) {
	t.Parallel()

	const limit = 10

	t.Run("at limit", func(t *testing.T) {
		t.Parallel()

		data, err := io.ReadAll(limitedResponseBody(t, strings.Repeat("a", limit), limit))
		require.NoError(t, err)
		assert.Len(t, data, limit)
	})

	t.Run("over limit", func(t *testing.T) {
		t.Parallel()

		data, err := io.ReadAll(limitedResponseBody(t, strings.Repeat("a", limit+1), limit))
		require.EqualError(t, err, "response body exceeded 10 bytes")
		assert.Len(t, data, limit)
	})

	t.Run("reads after the limit", func(t *testing.T) {
		t.Parallel()

		body := limitedResponseBody(t, strings.Repeat("a", 100), limit)
		buf := make([]byte, 64)

		n, err := body.Read(buf)
		require.Error(t, err)
		assert.Equal(t, limit, n)

		for range 3 {
			n, err = body.Read(buf)
			require.EqualError(t, err, "response body exceeded 10 bytes")
			assert.Zero(t, n)
		}
	})

	t.Run("bufio retries after the error", func(t *testing.T) {
		t.Parallel()

		r := bufio.NewReader(limitedResponseBody(t, strings.Repeat("a", 100), limit))

		_, err := io.ReadAll(r)
		require.Error(t, err)

		// bufio.Reader reads its source again after returning an error, and panics on a negative count
		assert.NotPanics(t, func() {
			_, err := r.Read(make([]byte, 1))
			require.Error(t, err)
		})
	})
}
