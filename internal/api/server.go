package api

import (
	"example.com/museum-curation-hub/internal/archive"
	"net/http"
	"strings"
)

type Server struct {
	catalog *archive.Catalog
	mux     *http.ServeMux
}

func NewServer(catalog *archive.Catalog) *Server {
	server := &Server{catalog: catalog, mux: http.NewServeMux()}
	server.routes()
	return server
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }
func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.health)
	s.mux.HandleFunc("GET /api/metrics", s.metrics)
	s.mux.HandleFunc("POST /api/artifacts", s.createArtifact)
	s.mux.HandleFunc("GET /api/artifacts", s.listArtifacts)
	s.mux.HandleFunc("/api/artifacts/", s.artifactRoute)
	s.mux.HandleFunc("POST /api/reviews/", s.reviewRoute)
	s.mux.HandleFunc("POST /api/preservation-checks/", s.checkRoute)
}
func pathParts(path string) []string {
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "/")
}
func (s *Server) artifactRoute(w http.ResponseWriter, r *http.Request) {
	parts := pathParts(r.URL.Path)
	if len(parts) < 3 {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}
	id := parts[2]
	if len(parts) == 3 && r.Method == http.MethodGet {
		s.getArtifact(w, r, id)
		return
	}
	if len(parts) == 4 && parts[3] == "notes" && r.Method == http.MethodPost {
		s.addNote(w, r, id)
		return
	}
	if len(parts) == 4 && parts[3] == "submit-review" && r.Method == http.MethodPost {
		s.submitReview(w, r, id)
		return
	}
	if len(parts) == 4 && parts[3] == "preservation-checks" && r.Method == http.MethodPost {
		s.scheduleCheck(w, r, id)
		return
	}
	writeError(w, http.StatusNotFound, "route not found")
}
func (s *Server) reviewRoute(w http.ResponseWriter, r *http.Request) {
	parts := pathParts(r.URL.Path)
	if len(parts) == 4 && parts[3] == "decision" {
		s.decideReview(w, r, parts[2])
		return
	}
	writeError(w, http.StatusNotFound, "route not found")
}
func (s *Server) checkRoute(w http.ResponseWriter, r *http.Request) {
	parts := pathParts(r.URL.Path)
	if len(parts) == 4 && parts[3] == "complete" {
		s.completeCheck(w, r, parts[2])
		return
	}
	writeError(w, http.StatusNotFound, "route not found")
}
