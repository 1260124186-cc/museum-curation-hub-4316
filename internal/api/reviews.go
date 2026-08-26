package api

import "net/http"

type submitReviewRequest struct {
	SubmittedBy string `json:"submitted_by"`
}
type decisionRequest struct {
	Decision string `json:"decision"`
	Reviewer string `json:"reviewer"`
	Reason   string `json:"reason"`
}

func (s *Server) submitReview(w http.ResponseWriter, r *http.Request, id string) {
	var request submitReviewRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.catalog.SubmitReview(id, request.SubmittedBy)
	respondResult(w, item, err, http.StatusCreated)
}
func (s *Server) decideReview(w http.ResponseWriter, r *http.Request, id string) {
	var request decisionRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.catalog.DecideReview(id, request.Decision, request.Reviewer, request.Reason)
	respondResult(w, item, err, http.StatusOK)
}
func (s *Server) reviewHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"review_integrity": s.catalog.Metrics().Healthy()})
}
func decisionHelp() map[string][]string {
	return map[string][]string{"decisions": {"approve", "revise"}}
}
