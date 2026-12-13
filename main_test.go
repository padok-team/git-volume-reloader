package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthcheck(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	healthcheck(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestCheckoutGitRepository_InvalidSSHKey(t *testing.T) {
	err := checkoutGitRepository([]byte("not-a-valid-key"), t.TempDir(), "git@github.com:org/repo.git", "refs/heads/main")
	if err == nil {
		t.Fatal("expected error for invalid SSH key, got nil")
	}
	if !strings.Contains(err.Error(), "failed to generate public keys") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUpdateRepository_InvalidSSHKey(t *testing.T) {
	err := updateRepository(t.TempDir(), []byte("not-a-valid-key"))
	if err == nil {
		t.Fatal("expected error for invalid SSH key, got nil")
	}
	if !strings.Contains(err.Error(), "failed to generate public keys") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestHandleGithubWebhook_InvalidPayloadReturnsBadRequest(t *testing.T) {
	handler, err := handleGithubWebhook("refs/heads/main", "test-secret", t.TempDir(), nil)
	if err != nil {
		t.Fatalf("unexpected error creating webhook handler: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`{}`))
	req.Header.Set("X-GitHub-Event", "push")
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestHandleGithubWebhook_NonPushEventSkipsCleanly(t *testing.T) {
	handler, err := handleGithubWebhook("refs/heads/main", "", t.TempDir(), nil)
	if err != nil {
		t.Fatalf("unexpected error creating webhook handler: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`{}`))
	req.Header.Set("X-GitHub-Event", "ping")
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}
