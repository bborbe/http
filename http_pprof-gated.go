// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package http

import (
	"crypto/subtle"
	"net"
	"net/http"
	"net/http/pprof"
	"strings"

	"github.com/golang/glog"
	"github.com/gorilla/mux"
)

// IsLoopbackListen reports whether a "host:port" listen address binds to a
// loopback interface.
//
// An address that cannot be parsed or resolved is reported as not loopback:
// "cannot prove loopback" must withhold a debug surface, never expose it.
func IsLoopbackListen(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "" {
		// An empty host binds every interface, so it is not loopback.
		return false
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback()
	}
	resolved, err := net.ResolveIPAddr("ip", host)
	if err != nil {
		return false
	}
	return resolved.IP.IsLoopback()
}

// IsLoopbackAddr reports whether a request's remote "host:port" address is a
// loopback address.
//
// An address that cannot be parsed is reported as not loopback: "cannot prove
// loopback" must withhold the debug surface, never expose it.
func IsLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		ip := net.ParseIP(addr)
		if ip == nil {
			return false
		}
		return ip.IsLoopback()
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	return ip.IsLoopback()
}

// RegisterPprofIfLoopback mounts the pprof endpoints on router when listen is
// a loopback address, and reports whether it did.
func RegisterPprofIfLoopback(router *mux.Router, listen string) bool {
	if router == nil {
		glog.Warningf("pprof registration skipped for listen %q: nil router", listen)
		return false
	}
	if !IsLoopbackListen(listen) {
		glog.Warningf(
			"pprof endpoints not registered for listen %q: /debug/pprof/cmdline would publish this process's argv to every interface bound",
			listen,
		)
		return false
	}
	glog.Infof("registering pprof endpoints for loopback listen %q", listen)
	registerPprofPaths(router, nil)
	return true
}

// RegisterPprofWithAuth mounts the pprof endpoints on router behind a bearer
// token gate, and reports whether it mounted. An empty token mounts nothing.
func RegisterPprofWithAuth(router *mux.Router, token string) bool {
	if router == nil {
		glog.Warningf("pprof registration skipped: nil router")
		return false
	}
	trimmedToken := strings.TrimSpace(token)
	if trimmedToken == "" {
		glog.Warningf(
			"pprof endpoints not registered: an empty token would publish the profile surface unauthenticated",
		)
		return false
	}
	glog.Infof("registering pprof endpoints behind bearer token")
	registerPprofPaths(router, func(next http.Handler) http.Handler {
		return NewPprofAuthHandler(next, trimmedToken)
	})
	return true
}

// RegisterPprofIfLoopbackRequest mounts the pprof endpoints on router and
// answers 404 to every request that does not come from a loopback address.
// Use it for a server that binds all interfaces and cannot be rebound.
//
// A reverse proxy, sidecar or port-forward running on the same host connects
// from a loopback address, so every request it forwards passes this gate. The
// helper is safe only when nothing loopback-originating fronts the server; use
// RegisterPprofWithAuth when it does.
func RegisterPprofIfLoopbackRequest(router *mux.Router) bool {
	if router == nil {
		glog.Warningf("pprof registration skipped: nil router")
		return false
	}
	glog.Infof("registering pprof endpoints with per-request loopback check")
	registerPprofPaths(router, func(next http.Handler) http.Handler {
		return NewPprofLoopbackHandler(next)
	})
	return true
}

// NewPprofLoopbackHandler wraps next so a request whose connection remote
// address is not loopback is answered 404 before next runs.
//
// Only the connection's remote address is consulted. Forwarded headers such as
// X-Forwarded-For and X-Real-IP are attacker-controlled and deliberately
// ignored: honouring them would let a remote caller claim to be local.
//
// A reverse proxy, sidecar or port-forward running on the same host connects
// from a loopback address, so every request it forwards passes this gate. The
// handler is safe only when nothing loopback-originating fronts the server; use
// NewPprofAuthHandler via RegisterPprofWithAuth when it does.
func NewPprofLoopbackHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(resp http.ResponseWriter, req *http.Request) {
		if !IsLoopbackAddr(req.RemoteAddr) {
			http.NotFound(resp, req)
			return
		}
		next.ServeHTTP(resp, req)
	})
}

// NewPprofAuthHandler wraps next so a request without
// "Authorization: Bearer <token>" is answered 401 before next runs.
func NewPprofAuthHandler(next http.Handler, token string) http.Handler {
	expected := []byte("Bearer " + strings.TrimSpace(token))
	return http.HandlerFunc(func(resp http.ResponseWriter, req *http.Request) {
		presented := []byte(req.Header.Get("Authorization"))
		if subtle.ConstantTimeCompare(presented, expected) != 1 {
			resp.Header().Set("WWW-Authenticate", "Bearer")
			resp.WriteHeader(http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(resp, req)
	})
}

func registerPprofPaths(router *mux.Router, wrap func(http.Handler) http.Handler) {
	if wrap == nil {
		wrap = func(handler http.Handler) http.Handler {
			return handler
		}
	}
	router.PathPrefix("/debug/pprof/cmdline").Handler(wrap(http.HandlerFunc(pprof.Cmdline)))
	router.PathPrefix("/debug/pprof/profile").Handler(wrap(http.HandlerFunc(pprof.Profile)))
	router.PathPrefix("/debug/pprof/symbol").Handler(wrap(http.HandlerFunc(pprof.Symbol)))
	router.PathPrefix("/debug/pprof/trace").Handler(wrap(http.HandlerFunc(pprof.Trace)))
	router.PathPrefix("/debug/pprof/").Handler(wrap(http.HandlerFunc(pprof.Index)))
}
