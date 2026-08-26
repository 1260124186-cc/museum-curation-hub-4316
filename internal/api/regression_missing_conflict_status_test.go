package api

import (
	"bytes"
	"example.com/museum-curation-hub/internal/archive"
	"net/http"
	"net/http/httptest"
	"testing"
)

func expectWorkflowStatus(t *testing.T, s *Server, method, target, body string, want int) {
	t.Helper()
	req := httptest.NewRequest(method, target, bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Fatalf("%s %s status=%d want=%d body=%s", method, target, rec.Code, want, rec.Body.String())
	}
}

func TestMissingArtifactRequestsKeepHTTPStatus(t *testing.T) {
	s := NewServer(archive.NewCatalog(archive.RealClock{}))
	expectWorkflowStatus(t, s, http.MethodGet, "/api/artifacts/ABSENT-21", "", http.StatusNotFound)
	expectWorkflowStatus(t, s, http.MethodPost, "/api/artifacts/ABSENT-21/notes", `{"author":"Li","body":"A complete note for an absent artifact"}`, http.StatusNotFound)
}

func TestRepeatedWorkflowRequestsKeepHTTPStatus(t *testing.T) {
	s := NewServer(archive.NewCatalog(archive.RealClock{}))
	expectWorkflowStatus(t, s, http.MethodPost, "/api/artifacts", `{"accession":"STAT-21","title":"Stone Relief","era":"1908","medium":"stone"}`, http.StatusCreated)
	expectWorkflowStatus(t, s, http.MethodPost, "/api/artifacts/STAT-21/notes", `{"author":"Li","body":"A complete note that makes the item reviewable"}`, http.StatusCreated)
	expectWorkflowStatus(t, s, http.MethodPost, "/api/artifacts/STAT-21/submit-review", `{"submitted_by":"Li"}`, http.StatusCreated)
	expectWorkflowStatus(t, s, http.MethodPost, "/api/reviews/review-0001/decision", `{"decision":"approve","reviewer":"Bo","reason":""}`, http.StatusOK)
	expectWorkflowStatus(t, s, http.MethodPost, "/api/reviews/review-0001/decision", `{"decision":"approve","reviewer":"Bo","reason":""}`, http.StatusConflict)
	expectWorkflowStatus(t, s, http.MethodPost, "/api/artifacts/STAT-21/preservation-checks", `{"requested_by":"Bo"}`, http.StatusCreated)
	expectWorkflowStatus(t, s, http.MethodPost, "/api/preservation-checks/check-0001/complete", `{"specialist":"Bo","observation":"surface remains stable","passed":true}`, http.StatusOK)
	expectWorkflowStatus(t, s, http.MethodPost, "/api/preservation-checks/check-0001/complete", `{"specialist":"Bo","observation":"surface remains stable","passed":true}`, http.StatusConflict)
}

func TestMissingAndRepeatedWorkflowRequestsKeepHTTPStatus(t *testing.T) {
	TestMissingArtifactRequestsKeepHTTPStatus(t)
	TestRepeatedWorkflowRequestsKeepHTTPStatus(t)
}
