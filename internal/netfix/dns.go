package netfix

import (
	"bufio"
	"context"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ConfigureAndroidDNS installs a pure-Go DNS fallback when /etc/resolv.conf is
// missing (typical on non-rooted Android / Termux with CGO_ENABLED=0 binaries).
// It checks $PREFIX/etc/resolv.conf first and falls back to Cloudflare/Google DNS.
func ConfigureAndroidDNS(logger *slog.Logger) {
	if _, err := os.Stat("/etc/resolv.conf"); err == nil {
		return
	}

	servers := loadNameserversFromPrefix(os.Getenv("PREFIX"))
	if len(servers) == 0 {
		servers = []string{"1.1.1.1:53", "8.8.8.8:53"}
	}

	dialer := &net.Dialer{Timeout: 5 * time.Second}
	net.DefaultResolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var lastErr error
			for _, srv := range servers {
				conn, err := dialer.DialContext(ctx, network, srv)
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			return nil, lastErr
		},
	}

	if logger != nil {
		logger.Info("configured fallback DNS resolver (no /etc/resolv.conf detected)", "nameservers", servers)
	}
}

func loadNameserversFromPrefix(prefix string) []string {
	if strings.TrimSpace(prefix) == "" {
		return nil
	}
	return parseResolvConf(filepath.Join(prefix, "etc", "resolv.conf"))
}

func parseResolvConf(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	var servers []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "nameserver" {
			ip := strings.TrimSpace(fields[1])
			if net.ParseIP(ip) != nil {
				servers = append(servers, net.JoinHostPort(ip, "53"))
			}
		}
	}
	return servers
}
