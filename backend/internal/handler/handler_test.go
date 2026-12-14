package handler

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"jaajplayz/backend/internal/service"
)

func testRouter() http.Handler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(service.New(nil), logger, nil)
}

func decodeError(t *testing.T, body []byte) errorEnvelope {
	t.Helper()

	var envelope errorEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("decode error envelope: %v (body %q)", err, string(body))
	}
	return envelope
}

func TestUnknownEndpointReturnsJSONError(t *testing.T) {
	t.Parallel()

	request := httptest.NewRequest(http.MethodGet, "/api/v1/nope", nil)
	response := httptest.NewRecorder()

	testRouter().ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}

	envelope := decodeError(t, response.Body.Bytes())
	if envelope.Error.Code != "NOT_FOUND" {
		t.Fatalf("code = %q, want NOT_FOUND", envelope.Error.Code)
	}
}

func TestWrongMethodReturnsJSONError(t *testing.T) {
	t.Parallel()

	request := httptest.NewRequest(http.MethodPatch, "/api/v1/books", nil)
	response := httptest.NewRecorder()

	testRouter().ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}

	envelope := decodeError(t, response.Body.Bytes())
	if envelope.Error.Code != "METHOD_NOT_ALLOWED" {
		t.Fatalf("code = %q, want METHOD_NOT_ALLOWED", envelope.Error.Code)
	}
}

func TestCreateBookRejectsInvalidJSON(t *testing.T) {
	t.Parallel()

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/books",
		strings.NewReader(`{"title":`),
	)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	testRouter().ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}

	envelope := decodeError(t, response.Body.Bytes())
	if envelope.Error.Code != "INVALID_INPUT" {
		t.Fatalf("code = %q, want INVALID_INPUT", envelope.Error.Code)
	}
}

func TestListBooksRejectsInvalidPagination(t *testing.T) {
	t.Parallel()

	request := httptest.NewRequest(http.MethodGet, "/api/v1/books?page=zero", nil)
	response := httptest.NewRecorder()

	testRouter().ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestBorrowRejectsInvalidDueDate(t *testing.T) {
	t.Parallel()

	body := `{
		"member_name": "Ada Lovelace",
		"member_email": "ada@example.com",
		"due_date": "10/12/2026"
	}`
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/books/550e8400-e29b-41d4-a716-446655440010/borrow",
		strings.NewReader(body),
	)
	response := httptest.NewRecorder()

	testRouter().ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}

	envelope := decodeError(t, response.Body.Bytes())
	if !strings.Contains(envelope.Error.Message, "due_date") {
		t.Fatalf("message = %q, want a due_date error", envelope.Error.Message)
	}
}

func TestHealth(t *testing.T) {
	t.Parallel()

	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	response := httptest.NewRecorder()

	testRouter().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
}
