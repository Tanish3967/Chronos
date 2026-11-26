package main

import (
	"encoding/json"
	"log"
	"net/http"
	"path/filepath"

	"github.com/kiit/chronos/services/scheduler"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/schedule", schedule)
	mux.Handle("GET /", http.FileServer(http.Dir(filepath.FromSlash("apps/web"))))
	log.Println("Chronos planner running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", securityHeaders(mux)))
}

func schedule(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var request struct {
		Tasks []scheduler.Task `json:"tasks"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid schedule request: " + err.Error()})
		return
	}
	result, err := scheduler.Calculate(request.Tasks)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
