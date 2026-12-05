package preview

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

func reply(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(data)
}
func fail(w http.ResponseWriter, code int, msg string) {
	reply(w, code, map[string]string{"error": msg})
}
func decode(w http.ResponseWriter, r *http.Request, value any) bool {
	typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || typ != "application/json" {
		fail(w, 415, "JSON required")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(value) != nil || dec.Decode(new(any)) != io.EOF {
		fail(w, 400, "Invalid JSON")
		return false
	}
	return true
}

// Handler exposes synthetic data only; it is not a production authorization boundary.
func Handler(s *Store) http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]string{"mode": "synthetic-preview", "status": "ok"})
	})
	m.HandleFunc("GET /v1/workspace", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]any{"mode": "synthetic-preview", "persistent": false, "planeConnected": false, "issues": s.List(), "statuses": Statuses()})
	})
	m.HandleFunc("POST /v1/issues", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title    string `json:"title"`
			Priority string `json:"priority"`
		}
		if !decode(w, r, &in) {
			return
		}
		i, e := s.Create(in.Title, in.Priority)
		if e != nil {
			fail(w, 422, e.Error())
			return
		}
		reply(w, 201, i)
	})
	m.HandleFunc("PATCH /v1/issues/{id}/status", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Status   string `json:"status"`
			Revision int    `json:"revision"`
		}
		if !decode(w, r, &in) {
			return
		}
		i, e := s.Transition(r.PathValue("id"), in.Status, in.Revision)
		if e != nil {
			code := 422
			if errors.Is(e, ErrMissing) {
				code = 404
			}
			if errors.Is(e, ErrConflict) {
				code = 409
			}
			fail(w, code, e.Error())
			return
		}
		reply(w, 200, i)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" && r.Method != "HEAD" {
			if r.Header.Get("X-Projects-Preview") != "synthetic" || r.Header.Get("Sec-Fetch-Site") == "cross-site" || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+r.Host) {
				fail(w, 403, "Preview request rejected")
				return
			}
		}
		m.ServeHTTP(w, r)
	})
}
