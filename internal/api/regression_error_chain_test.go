package api

import (
	"bytes"
	"example.com/museum-curation-hub/internal/archive"
	"net/http"
	"net/http/httptest"
	"testing"
)

func expectRuleRejection(t *testing.T, s *Server, m, target, body string) {
	t.Helper()
	req := httptest.NewRequest(m, target, bytes.NewBufferString(body))
	res := httptest.NewRecorder()
	s.ServeHTTP(res, req)
	if res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("%s %s status=%d body=%s", m, target, res.Code, res.Body.String())
	}
}
func TestWorkflowRejectionsKeepTheirHTTPClassification(t *testing.T) {
	s := NewServer(archive.NewCatalog(archive.RealClock{}))
	expectRuleRejection(t, s, http.MethodPost, "/api/artifacts", `{"accession":"","title":"","era":"","medium":""}`)
	create := httptest.NewRequest(http.MethodPost, "/api/artifacts", bytes.NewBufferString(`{"accession":"ERR-20","title":"Ink Landscape","era":"1906","medium":"ink"}`))
	created := httptest.NewRecorder()
	s.ServeHTTP(created, create)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status=%d", created.Code)
	}
	expectRuleRejection(t, s, http.MethodPost, "/api/artifacts/ERR-20/notes", `{"author":"","body":"short"}`)
	expectRuleRejection(t, s, http.MethodPost, "/api/artifacts/ERR-20/submit-review", `{"submitted_by":"Li"}`)
	expectRuleRejection(t, s, http.MethodPost, "/api/artifacts/ERR-20/preservation-checks", `{"requested_by":"Bo"}`)
}
