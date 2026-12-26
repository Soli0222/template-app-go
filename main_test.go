package main

import (
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	for _, tc := range []struct {
		path string
		code int
		body string
	}{
		{"/healthz", 200, "ok\n"},
		{"/", 200, "{\"service\":\"__APP_NAME__\"}\n"},
		{"/missing", 404, "404 page not found\n"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			handler().ServeHTTP(recorder, httptest.NewRequest("GET", tc.path, nil))
			if recorder.Code != tc.code || recorder.Body.String() != tc.body {
				t.Fatalf("got %d %q; want %d %q", recorder.Code, recorder.Body.String(), tc.code, tc.body)
			}
		})
	}
}
