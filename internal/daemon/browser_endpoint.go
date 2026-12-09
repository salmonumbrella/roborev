package daemon

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"

	"go.kenn.io/roborev/internal/config"
)

type BrowserEndpoint struct {
	Listener       net.Listener
	Address        string
	DialAddress    string
	Origin         string
	Enabled        bool
	authentication string
	// proxyListener marks a listener opened for a trusted plain-HTTP reverse
	// proxy, whose Host and Origin are known only per request.
	proxyListener bool
}

func ResolveBrowserEndpoint(ctx context.Context, web config.WebConfig) (BrowserEndpoint, error) {
	if !web.Enabled {
		return BrowserEndpoint{}, nil
	}
	host, _, err := net.SplitHostPort(web.Listen)
	if err != nil {
		return BrowserEndpoint{}, fmt.Errorf("browser listener address: %w", err)
	}
	loopback := isLoopbackListenerHost(host)
	if !loopback && !web.ProxyListener {
		return BrowserEndpoint{}, fmt.Errorf("browser listener must use a loopback address unless proxy_listener is set")
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", web.Listen)
	if err != nil {
		return BrowserEndpoint{}, fmt.Errorf("listen for browser traffic: %w", err)
	}
	address := listener.Addr().String()
	dial := dialAddress(listener.Addr())
	origin := web.PublicOrigin
	if origin == "" {
		origin = "http://" + address
		if !loopback {
			// Name an address the daemon's own host can open.
			origin = "http://" + dial.Host
		}
	}
	authentication := "local"
	if web.AuthMode == config.WebAuthModeProxy {
		authentication = "proxy"
	} else if web.AuthToken != "" || web.AuthTokenFile != "" {
		authentication = "token"
	}
	return BrowserEndpoint{
		Listener:       listener,
		Address:        address,
		DialAddress:    dial.Host,
		Origin:         origin,
		Enabled:        true,
		authentication: authentication,
		proxyListener:  web.ProxyListener,
	}, nil
}

func isLoopbackListenerHost(host string) bool {
	host = strings.Trim(strings.ToLower(host), "[]")
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func dialAddress(address net.Addr) *url.URL {
	host, port, err := net.SplitHostPort(address.String())
	if err != nil {
		return &url.URL{}
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	if ip != nil && ip.IsUnspecified() {
		if ip.To4() != nil {
			host = "127.0.0.1"
		} else {
			host = "::1"
		}
	}
	return &url.URL{Scheme: "http", Host: net.JoinHostPort(host, port)}
}
