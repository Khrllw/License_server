package client

import (
	"LicenseService/internal/domain/models"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGenerateLicense_InvalidCases(t *testing.T) {
	// Мок-сервер
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/admin/generate", func(w http.ResponseWriter, r *http.Request) {
		adminToken := r.Header.Get("X-Admin-Token")
		if adminToken == "" {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "admin token required"})
			return
		}

		var req models.GenerateLicenseRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid request"})
			return
		}

		if req.MaxCount <= 0 || req.LicensedObject != "machine" {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid license data"})
			return
		}

		resp := models.GenerateLicenseResponse{
			LicenseKey: req.SystemName + "-MOCK-KEY",
			ValidFrom:  TimeParser("2024-06-01T00:00:00Z"),
			ValidTo:    TimeParser("2025-06-01T00:00:00Z"),
			MaxCount:   req.MaxCount,
			SystemName: req.SystemName,
			Contractor: req.Contractor,
		}
		_ = json.NewEncoder(w).Encode(resp)
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	ctx := context.Background()

	// --- Сценарий 1: нет админского токена ---
	genReq := models.GenerateLicenseRequest{
		SystemName:     "MES-Test",
		Contractor:     "Test Inc.",
		LicensedObject: "machine",
		MaxCount:       10,
		ValidDays:      365,
	}

	// Создаем запрос вручную без токена
	reqBody, _ := json.Marshal(genReq)
	httpReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/api/v1/admin/generate", bytes.NewBuffer(reqBody))
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized, got %d", resp.StatusCode)
	}

	// --- Сценарий 2: некорректные данные ---
	genReq.MaxCount = 1 // некорректное значение
	reqBody, _ = json.Marshal(genReq)
	httpReq, _ = http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/api/v1/admin/generate", bytes.NewBuffer(reqBody))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Admin-Token", getEnv("ADMIN_TOKEN", ""))
	resp, err = http.DefaultClient.Do(httpReq)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request, got %d", resp.StatusCode)
	}
}
