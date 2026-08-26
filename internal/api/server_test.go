package api

import (
	"bytes"
	"example.com/museum-curation-hub/internal/archive"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestArtifactAPI(t *testing.T) {
	server := NewServer(archive.NewCatalog(archive.RealClock{}))
	request := httptest.NewRequest(http.MethodPost, "/api/artifacts", bytes.NewBufferString(`{"accession":"API-1","title":"Silk Scroll","era":"1932","medium":"silk"}`))
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	read := httptest.NewRequest(http.MethodGet, "/api/artifacts/API-1", nil)
	readResponse := httptest.NewRecorder()
	server.ServeHTTP(readResponse, read)
	if readResponse.Code != http.StatusOK {
		t.Fatalf("status=%d", readResponse.Code)
	}
}
