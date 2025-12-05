package avassaapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi/sdk"
)

const systemSettingsPath = "/v1/config/system/settings"

type SystemSettingsService struct {
	executor RequestExecutor
}

func NewSystemSettingsService(executor RequestExecutor) *SystemSettingsService {
	return &SystemSettingsService{executor: executor}
}

type SystemSettingsResult struct {
	StatusCode int
	ETag       string
	Body       []byte
	NotFound   bool
	Settings   *sdk.SystemSettings
}

func (s *SystemSettingsService) Get(ctx context.Context) (*SystemSettingsResult, error) {
	if err := ensureSystemSettingsExecutor(s); err != nil {
		return nil, err
	}

	result, err := s.executor.Do(ctx, http.MethodGet, systemSettingsPath, nil, RequestOptions{AllowNotFound: true})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusNotFound) {
		return nil, unexpectedStatusError("get system settings", result.StatusCode, result.Body)
	}

	settingsModel, err := decodeSystemSettings(result.Body)
	if err != nil {
		return nil, fmt.Errorf("get system settings: %w", err)
	}

	return &SystemSettingsResult{
		StatusCode: result.StatusCode,
		ETag:       result.ETag,
		Body:       result.Body,
		NotFound:   result.NotFound,
		Settings:   settingsModel,
	}, nil
}

func (s *SystemSettingsService) Update(ctx context.Context, settings *sdk.SystemSettings, ifMatch string) (*SystemSettingsResult, error) {
	if err := ensureSystemSettingsExecutor(s); err != nil {
		return nil, err
	}

	settings.Sanitize()

	payload, err := marshalSystemSettings(settings)
	if err != nil {
		return nil, err
	}

	op := "update system settings"
	result, err := s.executor.Do(ctx, http.MethodPut, systemSettingsPath, payload, RequestOptions{IfMatch: strings.TrimSpace(ifMatch)})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusCreated, http.StatusAccepted, http.StatusNoContent) {
		return nil, unexpectedStatusError(op, result.StatusCode, result.Body)
	}

	settingsModel, err := decodeSystemSettings(result.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &SystemSettingsResult{
		StatusCode: result.StatusCode,
		ETag:       result.ETag,
		Body:       result.Body,
		NotFound:   result.NotFound,
		Settings:   settingsModel,
	}, nil
}

func (s *SystemSettingsService) Delete(ctx context.Context, ifMatch string) (*SystemSettingsResult, error) {
	if err := ensureSystemSettingsExecutor(s); err != nil {
		return nil, err
	}

	result, err := s.executor.Do(ctx, http.MethodDelete, systemSettingsPath, nil, RequestOptions{IfMatch: strings.TrimSpace(ifMatch), AllowNotFound: true})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusNoContent, http.StatusAccepted, http.StatusNotFound) {
		return nil, unexpectedStatusError("delete system settings", result.StatusCode, result.Body)
	}

	return &SystemSettingsResult{
		StatusCode: result.StatusCode,
		ETag:       result.ETag,
		Body:       result.Body,
		NotFound:   result.NotFound,
	}, nil
}

func ensureSystemSettingsExecutor(s *SystemSettingsService) error {
	if s == nil || s.executor == nil {
		return fmt.Errorf("system settings service is not configured")
	}

	return nil
}

func marshalSystemSettings(settings *sdk.SystemSettings) ([]byte, error) {
	if settings == nil {
		return nil, fmt.Errorf("system settings payload must be provided")
	}

	return json.Marshal(settings)
}

func decodeSystemSettings(data []byte) (*sdk.SystemSettings, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, nil
	}

	var settings sdk.SystemSettings
	if err := json.Unmarshal(trimmed, &settings); err != nil {
		return nil, err
	}

	return &settings, nil
}
