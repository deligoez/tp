package cli_test

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// With --listen off loopback the dashboard answers on the network under the
// names --allow-host lists, prints both addresses, warns on stderr, and keeps
// its port to itself.
func TestDashboard_ListenOpensItToTheNetwork(t *testing.T) {
	t.Parallel()
	dir := epicGraphDir(t, epicChainWithGate)
	port := freePort(t)

	cmd := exec.Command(binaryPath, "--json", "dashboard", "--port", strconv.Itoa(port),
		"--listen", "0.0.0.0", "--allow-host", "mini.test")
	cmd.Dir = dir
	cmd.Env = dashboardEnv(false)
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	stderr := &lockedBuffer{}
	cmd.Stderr = stderr
	require.NoError(t, cmd.Start())
	t.Cleanup(func() {
		_ = cmd.Process.Signal(os.Interrupt)
		_ = cmd.Wait()
	})
	var printed struct {
		URL         string   `json:"url"`
		NetworkURLs []string `json:"network_urls"`
	}
	require.NoError(t, json.NewDecoder(stdout).Decode(&printed), "stderr: %s", stderr.String())
	assert.Equal(t, fmt.Sprintf("http://127.0.0.1:%d/", port), printed.URL)
	assert.Equal(t, []string{fmt.Sprintf("http://mini.test:%d/", port)}, printed.NetworkURLs)

	req, err := http.NewRequest(http.MethodGet, printed.URL, http.NoBody) //nolint:noctx // the test's own child
	require.NoError(t, err)
	req.Host = "mini.test:" + strconv.Itoa(port)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, stderr.String(), "no password")

	if ip := nonLoopbackIPv4(t); ip != "" {
		status, _ := getPage(t, "http://"+net.JoinHostPort(ip, strconv.Itoa(port))+"/")
		assert.Equal(t, http.StatusOK, status)
	}

	// A loopback dashboard on the same port would take 127.0.0.1 from this one.
	msg, code := runDashboardOnce(t, dir, false, "--port", strconv.Itoa(port))
	require.Equal(t, 1, code, "stderr: %s", msg)
	assert.Contains(t, msg, "taken")
}

// The reverse order: an exposed dashboard never shares a loopback one's port.
func TestDashboard_ListenRefusesAPortALoopbackDashboardHolds(t *testing.T) {
	t.Parallel()
	dir := epicGraphDir(t, epicChainWithGate)
	port := freePort(t)
	startDashboard(t, dir, port)

	msg, code := runDashboardOnce(t, dir, false, "--port", strconv.Itoa(port), "--listen", "0.0.0.0")
	require.Equal(t, 1, code, "stderr: %s", msg)
	assert.Contains(t, msg, "taken")
}

func TestDashboard_RefusesAMalformedListenOrAllowHost(t *testing.T) {
	t.Parallel()
	dir := epicGraphDir(t, epicChainWithGate)
	for _, args := range [][]string{
		{"--listen", "mini.local"},
		{"--listen", ""},
		{"--allow-host", "*"},
		{"--allow-host", "mini.local:7377"},
		{"--allow-host", "http://mini.local"},
		{"--allow-host", ""},
	} {
		msg, code := runDashboardOnce(t, dir, false, args...)
		assert.Equal(t, 2, code, "%q: %s", args, msg)
	}
}
