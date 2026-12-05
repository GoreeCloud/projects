package preview

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func call(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Projects-Preview", "synthetic")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func TestAPI(t *testing.T) {
	h := Handler(New())
	cases := []struct {
		method, path, body string
		code               int
	}{
		{"GET", "/v1/workspace", "", 200},
		{"POST", "/v1/issues", `{"title":"New example","priority":"High"}`, 201},
		{"PATCH", "/v1/issues/DEMO-4/status", `{"status":"In progress","revision":1}`, 200},
		{"PATCH", "/v1/issues/DEMO-4/status", `{"status":"Completed","revision":1}`, 409},
		{"PATCH", "/v1/issues/missing/status", `{"status":"Completed","revision":1}`, 404},
		{"POST", "/v1/issues", `{"title":"","priority":"High"}`, 422},
		{"POST", "/v1/issues", `{"title":"A","priority":"High","unknown":true}`, 400},
		{"POST", "/v1/issues", `{} {}`, 400},
	}
	for _, c := range cases {
		w := call(h, c.method, c.path, c.body)
		if w.Code != c.code {
			t.Errorf("%s %s: %d %s", c.method, c.path, w.Code, w.Body.String())
		}
	}
	w := call(h, "GET", "/v1/workspace", "")
	if !strings.Contains(w.Body.String(), `"planeConnected":false`) || !strings.Contains(w.Body.String(), "New example") {
		t.Fatal(w.Body.String())
	}
}
func TestAPIDenials(t *testing.T) {
	h := Handler(New())
	r := httptest.NewRequest("POST", "/v1/issues", strings.NewReader("{}"))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	r = httptest.NewRequest("POST", "/v1/issues", strings.NewReader("{}"))
	r.Header.Set("X-Projects-Preview", "synthetic")
	r.Header.Set("Origin", "https://unrelated.invalid")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	if call(h, "POST", "/v1/issues", strings.Repeat(" ", 9000)+"{}").Code != 400 {
		t.Fatal("body bound")
	}
}
