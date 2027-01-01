// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package requestconfig

import (
	"net/http"
	"testing"
	"time"
)

func TestRetryDelay(t *testing.T) {
	// The normal delay before the first retry, with the largest and the smallest jitter.
	const normalMax = time.Duration(0.5 * float64(time.Second))
	const normalMin = normalMax * 3 / 4
	date := func(fromNow time.Duration) string { return time.Now().Add(fromNow).UTC().Format(http.TimeFormat) }
	for _, tc := range []struct {
		header, value string
		min, max      time.Duration
	}{
		{"Retry-After", "0", 0, 0},
		{"Retry-After", "0.25", 250 * time.Millisecond, 250 * time.Millisecond},
		{"Retry-After", "1", time.Second, time.Second},
		{"Retry-After", "60", time.Minute, time.Minute},
		{"Retry-After", date(50 * time.Second), 40 * time.Second, 50 * time.Second},
		{"Retry-After-Ms", "0", 0, 0},
		{"Retry-After-Ms", "100", 100 * time.Millisecond, 100 * time.Millisecond},
		{"Retry-After-Ms", "60000", time.Minute, time.Minute},

		{"Retry-After", "", normalMin, normalMax},
		{"Retry-After", "60.5", normalMin, normalMax},
		{"Retry-After", "3600", normalMin, normalMax},
		{"Retry-After", "1e300", normalMin, normalMax},
		{"Retry-After", "-1", normalMin, normalMax},
		{"Retry-After", "NaN", normalMin, normalMax},
		{"Retry-After", "Inf", normalMin, normalMax},
		{"Retry-After", "soon", normalMin, normalMax},
		{"Retry-After", date(-time.Hour), normalMin, normalMax},
		{"Retry-After", date(time.Hour), normalMin, normalMax},
		{"Retry-After-Ms", "60001", normalMin, normalMax},
		{"Retry-After-Ms", "-1", normalMin, normalMax},
	} {
		res := &http.Response{Header: http.Header{}}
		res.Header.Set(tc.header, tc.value)
		if got := retryDelay(res, 0); got < tc.min || got > tc.max {
			t.Errorf("%s: %q: expected a delay from %s to %s, got %s", tc.header, tc.value, tc.min, tc.max, got)
		}
	}
}
