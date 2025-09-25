package client

import (
	"LicenseService/internal/domain/models"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// ClientAPI определяет интерфейс для взаимодействия с сервисом
type ClientAPI interface {
	CheckLicense(context.Context, models.CheckLicenseRequest) (*models.CheckLicenseResponse, error)
	GenerateLicense(context.Context, models.GenerateLicenseRequest) (*models.GenerateLicenseResponse, error)
}

// Client реализует интерфейс ClientAPI
type Client struct {
	service *ClientService
}

// NewClient создает нового клиента
func NewClient(host string) ClientAPI {
	return &Client{
		service: NewClientService(host),
	}
}

func (c *Client) CheckLicense(ctx context.Context, req models.CheckLicenseRequest) (*models.CheckLicenseResponse, error) {
	const endpoint = "/api/v1/check"

	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := c.service.createRequestJSONWithContext(ctx, http.MethodPost, endpoint, nil, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}

	body, _, err := c.service.doRequest(httpReq)
	if err != nil {
		return nil, err
	}

	var resp models.CheckLicenseResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &resp, nil
}

func (c *Client) GenerateLicense(ctx context.Context, req models.GenerateLicenseRequest) (*models.GenerateLicenseResponse, error) {
	const endpoint = "/api/v1/admin/generate"

	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Пример: токен можно получить из клиента или передать в ctx
	headers := map[string]string{
		"X-Admin-Token": c.service.AdminToken, // или взять из ctx
	}

	httpReq, err := c.service.createRequestJSONWithContext(ctx, http.MethodPost, endpoint, headers, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}

	body, _, err := c.service.doRequest(httpReq)
	if err != nil {
		return nil, err
	}

	var resp models.GenerateLicenseResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &resp, nil
}
