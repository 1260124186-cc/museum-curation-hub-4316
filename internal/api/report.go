package api

import "net/http"

func (s *Server) artifactReport(w http.ResponseWriter, r *http.Request, id string) {
	report, err := s.catalog.Report(id)
	respondResult(w, report, err, http.StatusOK)
}
func (s *Server) exportCatalog(w http.ResponseWriter, r *http.Request) {
	payload, err := s.catalog.ExportJSON()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(payload)
}
func (s *Server) integrity(w http.ResponseWriter, r *http.Request) {
	if err := s.catalog.RequireIntegrity(); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"integrity": "ok"})
}
func reportRouteName(id string) string { return "artifact report for " + id }
