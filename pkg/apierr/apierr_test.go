package apierr

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWrite(t *testing.T) {
	w := httptest.NewRecorder()
	Write(w, http.StatusBadRequest, CodeInvalidRequest, "bad input")

	if w.Code != http.StatusBadRequest {
		t.Errorf("status: got %d, want 400", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type: got %q, want application/json", ct)
	}

	var resp errResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Error.Code != CodeInvalidRequest {
		t.Errorf("code: got %q, want %q", resp.Error.Code, CodeInvalidRequest)
	}
	if resp.Error.Message != "bad input" {
		t.Errorf("message: got %q, want %q", resp.Error.Message, "bad input")
	}
}

func TestWriteInternal(t *testing.T) {
	w := httptest.NewRecorder()
	WriteInternal(w)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status: got %d, want 500", w.Code)
	}
	var resp errResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Error.Code != CodeInternal {
		t.Errorf("code: got %q, want %q", resp.Error.Code, CodeInternal)
	}
}

func TestJSON(t *testing.T) {
	w := httptest.NewRecorder()
	JSON(w, http.StatusOK, map[string]string{"key": "value"})

	if w.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", w.Code)
	}
	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["key"] != "value" {
		t.Errorf("body: got %v", resp)
	}
}
