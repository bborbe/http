// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package http_test

import (
	"net/http"
	"net/http/httptest"

	"github.com/gorilla/mux"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	libhttp "github.com/bborbe/http"
)

func serve(router *mux.Router, target string, authorization string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	return resp
}

var _ = Describe("Pprof gated registration", func() {
	Describe("IsLoopbackListen", func() {
		DescribeTable("classifies the listen address",
			func(addr string, expected bool) {
				Expect(libhttp.IsLoopbackListen(addr)).To(Equal(expected))
			},
			Entry("IPv4 loopback", "127.0.0.1:9090", true),
			Entry("IPv6 loopback", "[::1]:9090", true),
			Entry("localhost resolves to loopback", "localhost:9090", true),
			Entry("empty host binds every interface", ":9090", false),
			Entry("unspecified IPv6 binds every interface", "[::]:9090", false),
			Entry("unspecified IPv4 binds every interface", "0.0.0.0:9090", false),
			Entry("private address is not loopback", "192.168.178.30:9090", false),
			Entry("malformed address", "not-an-address", false),
			Entry("empty address", "", false),
		)
	})

	Describe("RegisterPprofIfLoopback", func() {
		It("does not mount on a non-loopback listen", func() {
			router := mux.NewRouter()
			Expect(libhttp.RegisterPprofIfLoopback(router, ":9090")).To(BeFalse())
			Expect(serve(router, "/debug/pprof/", "").Code).To(Equal(http.StatusNotFound))
		})

		It("mounts on a loopback listen", func() {
			router := mux.NewRouter()
			Expect(libhttp.RegisterPprofIfLoopback(router, "127.0.0.1:9090")).To(BeTrue())
			Expect(serve(router, "/debug/pprof/", "").Code).To(Equal(http.StatusOK))
		})

		It("does not panic on a nil router", func() {
			Expect(libhttp.RegisterPprofIfLoopback(nil, "127.0.0.1:9090")).To(BeFalse())
		})
	})

	Describe("RegisterPprofWithAuth", func() {
		It("mounts nothing for an empty token", func() {
			router := mux.NewRouter()
			Expect(libhttp.RegisterPprofWithAuth(router, "")).To(BeFalse())
			Expect(serve(router, "/debug/pprof/", "").Code).To(Equal(http.StatusNotFound))
		})

		It("does not panic on a nil router", func() {
			Expect(libhttp.RegisterPprofWithAuth(nil, "s3cret")).To(BeFalse())
		})

		It("rejects a request without credentials", func() {
			router := mux.NewRouter()
			Expect(libhttp.RegisterPprofWithAuth(router, "s3cret")).To(BeTrue())
			resp := serve(router, "/debug/pprof/", "")
			Expect(resp.Code).To(Equal(http.StatusUnauthorized))
			Expect(resp.Header().Get("WWW-Authenticate")).To(Equal("Bearer"))
		})

		It("accepts a request with the correct bearer token", func() {
			router := mux.NewRouter()
			Expect(libhttp.RegisterPprofWithAuth(router, "s3cret")).To(BeTrue())
			Expect(serve(router, "/debug/pprof/", "Bearer s3cret").Code).To(Equal(http.StatusOK))
		})

		It("rejects a request with the wrong bearer token", func() {
			router := mux.NewRouter()
			Expect(libhttp.RegisterPprofWithAuth(router, "s3cret")).To(BeTrue())
			resp := serve(router, "/debug/pprof/", "Bearer wrong")
			Expect(resp.Code).To(Equal(http.StatusUnauthorized))
			Expect(resp.Header().Get("WWW-Authenticate")).To(Equal("Bearer"))
		})
	})

	Describe("mounted path set", func() {
		DescribeTable("RegisterPprof mounts every endpoint",
			func(target string) {
				router := mux.NewRouter()
				libhttp.RegisterPprof(router)
				Expect(serve(router, target, "").Code).ToNot(Equal(http.StatusNotFound))
			},
			Entry("/debug/pprof/", "/debug/pprof/"),
			Entry("/debug/pprof/cmdline", "/debug/pprof/cmdline"),
			Entry("/debug/pprof/profile", "/debug/pprof/profile?seconds=1"),
			Entry("/debug/pprof/symbol", "/debug/pprof/symbol"),
			Entry("/debug/pprof/trace", "/debug/pprof/trace?seconds=1"),
		)

		DescribeTable("RegisterPprofIfLoopback mounts every endpoint",
			func(target string) {
				router := mux.NewRouter()
				Expect(libhttp.RegisterPprofIfLoopback(router, "127.0.0.1:9090")).To(BeTrue())
				Expect(serve(router, target, "").Code).ToNot(Equal(http.StatusNotFound))
			},
			Entry("/debug/pprof/", "/debug/pprof/"),
			Entry("/debug/pprof/cmdline", "/debug/pprof/cmdline"),
			Entry("/debug/pprof/profile", "/debug/pprof/profile?seconds=1"),
			Entry("/debug/pprof/symbol", "/debug/pprof/symbol"),
			Entry("/debug/pprof/trace", "/debug/pprof/trace?seconds=1"),
		)
	})

	Describe("auth coverage", func() {
		DescribeTable("gates every endpoint without credentials",
			func(target string) {
				router := mux.NewRouter()
				Expect(libhttp.RegisterPprofWithAuth(router, "s3cret")).To(BeTrue())
				resp := serve(router, target, "")
				Expect(resp.Code).To(Equal(http.StatusUnauthorized))
				Expect(resp.Header().Get("WWW-Authenticate")).To(Equal("Bearer"))
			},
			Entry("/debug/pprof/", "/debug/pprof/"),
			Entry("/debug/pprof/cmdline", "/debug/pprof/cmdline"),
			Entry("/debug/pprof/profile", "/debug/pprof/profile?seconds=1"),
			Entry("/debug/pprof/symbol", "/debug/pprof/symbol"),
			Entry("/debug/pprof/trace", "/debug/pprof/trace?seconds=1"),
		)

		DescribeTable("serves every endpoint with credentials",
			func(target string) {
				router := mux.NewRouter()
				Expect(libhttp.RegisterPprofWithAuth(router, "s3cret")).To(BeTrue())
				Expect(
					serve(router, target, "Bearer s3cret").Code,
				).ToNot(Equal(http.StatusNotFound))
			},
			Entry("/debug/pprof/", "/debug/pprof/"),
			Entry("/debug/pprof/cmdline", "/debug/pprof/cmdline"),
			Entry("/debug/pprof/profile", "/debug/pprof/profile?seconds=1"),
			Entry("/debug/pprof/symbol", "/debug/pprof/symbol"),
			Entry("/debug/pprof/trace", "/debug/pprof/trace?seconds=1"),
		)
	})
})
