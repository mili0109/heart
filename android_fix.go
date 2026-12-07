//go:build androidapp

package main

import (
	"context"
	"net"
	"time"

	// Embeds root CAs: Android has no /etc/ssl/certs, so Go would reject every HTTPS request.
	_ "golang.org/x/crypto/x509roots/fallback"
)

// Android has no /etc/resolv.conf, so the pure-Go resolver would fail without this.
func init() {
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	net.DefaultResolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			conn, err := dialer.DialContext(ctx, network, "1.1.1.1:53")
			if err != nil {
				return dialer.DialContext(ctx, network, "8.8.8.8:53")
			}
			return conn, nil
		},
	}
}
