package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/deligoez/tp/internal/dashboard"
	"github.com/deligoez/tp/internal/output"
)

var (
	dashboardListen     string
	dashboardAllowHosts []string
)

// dashboardAccess reads --listen and --allow-host, exiting 2 on a value that
// is not an IP address or not a bare host name.
func dashboardAccess() dashboard.Access {
	if net.ParseIP(dashboardListen) == nil {
		output.Error(ExitUsage, fmt.Sprintf("--listen %q is not an IP address", dashboardListen),
			"pass an address of this machine, or 0.0.0.0 for all of them; names go to --allow-host")
		os.Exit(ExitUsage)
	}
	for _, h := range dashboardAllowHosts {
		if h == "" || strings.ContainsAny(h, "*:/ ") {
			output.Error(ExitUsage, fmt.Sprintf("--allow-host %q is not a host name", h),
				"pass a bare name such as mini.local, without scheme, port or wildcard")
			os.Exit(ExitUsage)
		}
	}
	return dashboard.Access{Listen: dashboardListen, Hosts: dashboardAllowHosts}
}

// loopbackOf is the address a browser on this machine opens for a server
// bound to addr.
func loopbackOf(addr string) string {
	if ip := net.ParseIP(addr); ip != nil && ip.IsUnspecified() {
		return dashboard.Host
	}
	return addr
}

// listenOn binds addr on port, reporting a port something already answers on
// as taken. The dial is needed because macOS lets a wildcard bind and a
// loopback bind share a port, and one of the two then shadows the other.
func listenOn(ctx context.Context, addr string, port int) (net.Listener, error) {
	if port != 0 {
		d := net.Dialer{Timeout: time.Second}
		conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(loopbackOf(addr), strconv.Itoa(port)))
		if err == nil {
			_ = conn.Close()
			return nil, &net.OpError{Op: "listen", Net: "tcp", Err: os.NewSyscallError("bind", syscall.EADDRINUSE)}
		}
	}
	lc := &net.ListenConfig{}
	return lc.Listen(ctx, "tcp", net.JoinHostPort(addr, strconv.Itoa(port)))
}

// listenDashboard binds addr on port. A port the caller did not choose that is
// taken falls back to a free port the system picks, and fellBack says so; a
// chosen port is bound as asked or fails as itself.
func listenDashboard(ctx context.Context, addr string, port int, chosen bool) (ln net.Listener, fellBack bool, err error) {
	ln, err = listenOn(ctx, addr, port)
	if err == nil || chosen || !errors.Is(err, syscall.EADDRINUSE) {
		return ln, false, err
	}
	ln, err = listenOn(ctx, addr, 0)
	return ln, err == nil, err
}

// printDashboardURLs prints the URL this machine opens and, when the bind is
// exposed, one per allowed name, warning on stderr who can now read the page.
func printDashboardURLs(access dashboard.Access, port int) {
	address := func(name string) string {
		return "http://" + net.JoinHostPort(name, strconv.Itoa(port)) + "/"
	}
	url := address(loopbackOf(access.Listen))
	var network []string
	if access.Exposed() {
		for _, h := range access.Hosts {
			network = append(network, address(h))
		}
		output.Notice(fmt.Sprintf("listening on %s: anyone who can reach it reads this repository's specs, tasks and evidence; there is no password and no TLS",
			net.JoinHostPort(access.Listen, strconv.Itoa(port))))
	}
	if !output.IsJSON() {
		fmt.Println(strings.Join(append([]string{url}, network...), "\n"))
		return
	}
	result := map[string]any{"url": url}
	if len(network) > 0 {
		result["network_urls"] = network
	}
	printResultOrExit(result)
}
