package api

import (
	"net/http/httptest"
	"testing"
)

func TestServe(t *testing.T) {
	expectedCode := 200
	expectedBody := "[]\n"

	req := httptest.NewRequest("GET", "/containers", nil)
	rec := httptest.NewRecorder()
	newHandler().ServeHTTP(rec, req)

	if rec.Code != expectedCode || rec.Body.String() != expectedBody {
		t.Errorf(
			"Serve: expected code: %d, got: %d"+"\texpected body: %q, got: %q",
			expectedCode, rec.Code, expectedBody, rec.Body.String())
	}
}
