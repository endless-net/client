package control

import (
	"net/http"
	"time"
)

// enrollmentResponseTime is scoped to one RPC over the restricted HTTPS
// transport. Date is not a credential. It can only advance the expiry check,
// never restore validity, replace signature checks or change the system clock.
func enrollmentResponseTime(h http.Header, issued, local time.Time, elapsed time.Duration) (time.Time, bool) {
	dates := h.Values("Date")
	if len(dates) == 0 {
		return local, !issued.After(local)
	}
	if len(dates) != 1 {
		return time.Time{}, false
	}
	server, err := http.ParseTime(dates[0])
	if err != nil || !issued.Before(server.Add(time.Second)) {
		return time.Time{}, false
	}
	// HTTP dates truncate fractional seconds. Charge the full round trip too,
	// including time spent waiting for the response body.
	upper := server.Add(time.Second).Add(elapsed)
	if upper.After(local) {
		return upper, true
	}
	return local, true
}
