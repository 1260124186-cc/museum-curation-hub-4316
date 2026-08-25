package api

import (
	"example.com/museum-curation-hub/internal/archive"
	"net/http"
)

type createArtifactRequest struct {
	Accession string `json:"accession"`
	Title     string `json:"title"`
	Era       string `json:"era"`
	Medium    string `json:"medium"`
}
type noteRequest struct {
	Author string `json:"author"`
	Body   string `json:"body"`
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
func (s *Server) metrics(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.catalog.Metrics())
}
func (s *Server) createArtifact(w http.ResponseWriter, r *http.Request) {
	var request createArtifactRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.catalog.Register(request.Accession, request.Title, request.Era, request.Medium)
	respondResult(w, item, err, http.StatusCreated)
}
func (s *Server) getArtifact(w http.ResponseWriter, r *http.Request, id string) {
	item, err := s.catalog.Get(id)
	respondResult(w, item, err, http.StatusOK)
}
func (s *Server) listArtifacts(w http.ResponseWriter, r *http.Request) {
	stage := archive.ArtifactStage(r.URL.Query().Get("stage"))
	writeJSON(w, http.StatusOK, s.catalog.List(stage))
}
func (s *Server) addNote(w http.ResponseWriter, r *http.Request, id string) {
	var request noteRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.catalog.AddNote(id, request.Author, request.Body)
	respondResult(w, item, err, http.StatusCreated)
}
