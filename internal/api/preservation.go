package api

import "net/http"

type scheduleCheckRequest struct {
	RequestedBy string `json:"requested_by"`
}
type completeCheckRequest struct {
	Specialist  string `json:"specialist"`
	Observation string `json:"observation"`
	Passed      bool   `json:"passed"`
}

func (s *Server) scheduleCheck(w http.ResponseWriter, r *http.Request, id string) {
	var request scheduleCheckRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if request.RequestedBy == "" {
		writeError(w, http.StatusUnprocessableEntity, "requested_by is required")
		return
	}
	check, err := s.catalog.ScheduleCheck(id, request.RequestedBy)
	if err != nil {
		writeError(w, statusFor(err), err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"check": check, "message": "preservation check scheduled"})
}
func (s *Server) completeCheck(w http.ResponseWriter, r *http.Request, id string) {
	var request completeCheckRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	check, err := s.catalog.CompleteCheck(id, request.Specialist, request.Observation, request.Passed)
	if err == nil {
		writeJSON(w, http.StatusOK, map[string]any{"check": check, "outcome": checkInstruction(request.Passed)})
		return
	}
	writeError(w, statusFor(err), err.Error())
}
func checkInstruction(passed bool) string {
	if passed {
		return "inspection passed"
	}
	return "inspection requires attention"
}
func (s *Server) openCheckCount() int { return s.catalog.OpenCheckCount() }
