package client_test

import (
	"LicenseService/internal/domain/models"
	"LicenseService/pkg/client"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

const testSecretKey = "test-secret-key"

func TestClientAPI_HMAC(t *testing.T) {
	// Мок-сервер
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/check", func(w http.ResponseWriter, r *http.Request) {
		var req models.CheckLicenseRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}

		resp := models.CheckLicenseResponse{
			Status:    "active",
			Allowed:   true,
			MaxCount:  req.CurrentCount,
			ValidFrom: client.TimeParser("2025-06-01T00:00:00Z"),
			ValidTo:   client.TimeParser("2025-06-01T00:00:00Z"),
		}

		// Генерация HMAC-SHA256
		data, _ := json.Marshal(resp) // канонический JSON без signature
		h := hmac.New(sha256.New, []byte(testSecretKey))
		h.Write(data)
		resp.Signature = hex.EncodeToString(h.Sum(nil))

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	c := client.NewClient(server.URL)

	ctx := context.Background()
	checkReq := models.CheckLicenseRequest{
		LicenseKey:   "MACH-TEST-KEY",
		CurrentCount: 5,
	}

	checkResp, err := c.CheckLicense(ctx, checkReq)
	if err != nil {
		t.Fatalf("CheckLicense failed: %v", err)
	}

	// --- Проверка HMAC ---
	signature := checkResp.Signature
	respCopy := *checkResp
	respCopy.Signature = "" // убираем поле signature
	data, _ := json.Marshal(respCopy)
	h := hmac.New(sha256.New, []byte(testSecretKey))
	h.Write(data)
	expectedSig := hex.EncodeToString(h.Sum(nil))

	if signature != expectedSig {
		t.Fatalf("invalid HMAC signature: got %s, want %s", signature, expectedSig)
	}
}
