package api

import (
	"encoding/json"
	"errors"
	"example.com/museum-curation-hub/internal/archive"
	"net/http"
)

func decodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if decoder.More() {
		return errors.New("request must contain one JSON object")
	}
	return nil
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
func statusFor(err error) int {
	if err == nil {
		return http.StatusOK
	}
	var rule *archive.RuleError
	if errors.As(err, &rule) {
		if rule.Rule == "conflict" {
			return http.StatusConflict
		}
		if rule.Rule == "artifact not found" || rule.Rule == "review not found" || rule.Rule == "preservation check not found" || rule.Rule == "activity not found" {
			return http.StatusNotFound
		}
		return http.StatusUnprocessableEntity
	}
	return http.StatusInternalServerError
}
func respondResult(w http.ResponseWriter, value any, err error, success int) {
	if err != nil {
		writeError(w, statusFor(err), err.Error())
		return
	}
	writeJSON(w, success, value)
}
