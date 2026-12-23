package server

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"go-start-layout-kratos/internal/biz"
)

func TestHTTP(t *testing.T) {
	srv := NewHTTP("127.0.0.1:0", biz.NewGreeter("Hello"))
	for _, tc := range []struct {
		method, path, body string
		status, code       int
		value              string
	}{
		{"GET", "/health", "", 200, 0, "ok"},
		{"POST", "/hello", `{"name":" Go "}`, 200, 0, "Hello, Go!"},
		{"POST", "/hello", `{"name":" "}`, 400, 40002, "name is required"},
		{"POST", "/hello", `{}{}`, 400, 40001, "expected a JSON object with a name"},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		srv.ServeHTTP(w, r)
		var out struct {
			Code            int
			Status, Message string
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Code != tc.status || out.Code != tc.code || out.Status+out.Message != tc.value {
			t.Errorf("%s %s %q: status %d body %s", tc.method, tc.path, tc.body, w.Code, w.Body.String())
		}
	}
}
