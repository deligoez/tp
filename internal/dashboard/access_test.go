package dashboard_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/deligoez/tp/internal/dashboard"
)

// status is the handler's answer to a GET of / under host, for a handler
// bound to testPort with access.
func status(access dashboard.Access, host string) int {
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/", http.NoBody)
	req.Host = host
	rec := httptest.NewRecorder()
	dashboard.Handler(testPort, "", nil, access).ServeHTTP(rec, req)
	return rec.Code
}

// An allowed name serves with any port or none, since a proxy in front sends
// its own; a name nobody allowed stays refused, on an exposed bind too.
func TestHandler_ServesAnAllowedHostName(t *testing.T) {
	t.Parallel()
	access := dashboard.Access{Listen: "0.0.0.0", Hosts: []string{"mini.local"}}
	for _, host := range []string{"mini.local:7377", "MINI.local:7377", "mini.local", "mini.local:443", "127.0.0.1:7377", "localhost:7377"} {
		assert.Equal(t, http.StatusOK, status(access, host), host)
	}
	for _, host := range []string{"evil.example:7377", "evil.example", "mini.local.evil.example:7377", "localhost:8080", ""} {
		assert.Equal(t, http.StatusForbidden, status(access, host), host)
	}
}

// DNS rebinding needs a name, so a bind off loopback serves an IP literal on
// the bound port; a loopback bind keeps refusing one that is not its own.
func TestHandler_ServesAnIPLiteralOnlyWhenExposed(t *testing.T) {
	t.Parallel()
	for _, host := range []string{"192.168.1.5:7377", "100.64.0.1:7377", "[fe80::1]:7377"} {
		assert.Equal(t, http.StatusOK, status(dashboard.Access{Listen: "0.0.0.0"}, host), host)
		assert.Equal(t, http.StatusForbidden, status(dashboard.Access{Hosts: []string{"mini.local"}}, host), host)
	}
	assert.Equal(t, http.StatusForbidden, status(dashboard.Access{Listen: "0.0.0.0"}, "192.168.1.5:7378"))
	assert.Equal(t, http.StatusOK, status(dashboard.Access{Listen: "::1"}, "[::1]:7377"))
}
