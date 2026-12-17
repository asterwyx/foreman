package gateway

import (
	"net/http"
	"strings"
)

// requestDaemonID returns the multica daemon id a request names. Register and
// claim bodies carry daemon_id; a client may also send it on X-Daemon-Id.
func requestDaemonID(r *http.Request) string {
	if raw := peekJSONBody(r); len(raw) > 0 {
		if id, _ := daemonIdentityFields(raw); strings.TrimSpace(id) != "" {
			return strings.TrimSpace(id)
		}
	}
	return strings.TrimSpace(r.Header.Get("X-Daemon-Id"))
}
