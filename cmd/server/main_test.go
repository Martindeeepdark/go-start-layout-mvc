package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"go-start-layout-mvc/internal/repository"
)

func TestUserLifecycle(t *testing.T) {
	r := newRouter(repository.NewMemory())
	for _, tc := range []struct {
		action, body string
		code         int
		want         string
	}{
		{"create", `{"username":"alex","email":"alex@example.org"}`, 0, `"id":1`},
		{"create", `{"username":"alex","email":"other@example.org"}`, 10006, ""},
		{"detail", `{"id":1}`, 0, `"username":"alex"`},
		{"update", `{"id":1,"username":"alexander"}`, 0, `"username":"alexander"`},
		{"list", `{}`, 0, `"total":1`},
		{"delete", `{"id":1}`, 0, ""},
		{"detail", `{"id":1}`, 10005, ""},
		{"list", `{}`, 0, `"total":0`},
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/api/v1/users/"+tc.action, strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		var v struct{ Code int }
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || w.Code != 200 || v.Code != tc.code || !strings.Contains(w.Body.String(), tc.want) {
			t.Fatalf("%s: %d %s", tc.action, w.Code, w.Body.String())
		}
	}
}
