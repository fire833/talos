// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package dns

import (
	"strings"
	"testing"

	"github.com/miekg/dns"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestLoggedMsg(t *testing.T) {
	t.Parallel()

	// 4 labels of 63 non-printable bytes: 255 bytes on the wire, ~1000 characters escaped.
	longName := strings.Repeat(strings.Repeat(`\000`, 63)+".", 4)

	msg := new(dns.Msg).SetQuestion(longName, dns.TypeAAAA)
	msg.Id = 42
	msg.Rcode = dns.RcodeNameError
	msg.Answer = make([]dns.RR, 1000)

	enc := zapcore.NewMapObjectEncoder()
	require.NoError(t, loggedMsg{msg}.MarshalLogObject(enc))

	assert.Equal(t, map[string]any{
		"id":         uint16(42),
		"rcode":      "NXDOMAIN",
		"name":       longName[:maxLoggedNameLen] + "...",
		"type":       "AAAA",
		"answer":     1000,
		"authority":  0,
		"additional": 0,
	}, enc.Fields)

	require.NoError(t, loggedMsg{}.MarshalLogObject(zapcore.NewMapObjectEncoder()))
}
