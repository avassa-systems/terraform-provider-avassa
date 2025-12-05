package avassaapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi/sdk"
)

const systemSiteProfilesPath = "/v1/config/system/site-profiles"

type SystemSiteProfileService struct {
	executor RequestExecutor
}

func NewSystemSiteProfileService(executor RequestExecutor) *SystemSiteProfileService {
	return &SystemSiteProfileService{executor: executor}
}

type SystemSiteProfileResult struct {
	StatusCode  int
	ETag        string
	Body        []byte
	NotFound    bool
	SiteProfile *sdk.SiteProfile
}

func (s *SystemSiteProfileService) Create(ctx context.Context, profile *sdk.SiteProfile) (*SystemSiteProfileResult, error) {
	if err := ensureSystemSiteProfileExecutor(s); err != nil {
		return nil, err
	}

	profile.Sanitize()

	payload, err := marshalSystemSiteProfile(profile)
	if err != nil {
		return nil, err
	}

	op := fmt.Sprintf("create site profile %q", strings.TrimSpace(profile.Name))
	result, err := s.executor.Do(ctx, http.MethodPost, systemSiteProfilesPath, payload, RequestOptions{})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusCreated, http.StatusAccepted) {
		return nil, unexpectedStatusError(op, result.StatusCode, result.Body)
	}

	profileModel, err := decodeSystemSiteProfile(result.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &SystemSiteProfileResult{
		StatusCode:  result.StatusCode,
		ETag:        result.ETag,
		Body:        result.Body,
		NotFound:    result.NotFound,
		SiteProfile: profileModel,
	}, nil
}

func (s *SystemSiteProfileService) Get(ctx context.Context, name string) (*SystemSiteProfileResult, error) {
	if err := ensureSystemSiteProfileExecutor(s); err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, fmt.Errorf("site profile name must be provided")
	}

	path := fmt.Sprintf("%s/%s", systemSiteProfilesPath, url.PathEscape(trimmed))
	result, err := s.executor.Do(ctx, http.MethodGet, path, nil, RequestOptions{AllowNotFound: true})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusNotFound) {
		return nil, unexpectedStatusError(fmt.Sprintf("get site profile %q", trimmed), result.StatusCode, result.Body)
	}

	profileModel, err := decodeSystemSiteProfile(result.Body)
	if err != nil {
		return nil, fmt.Errorf("get site profile %q: %w", trimmed, err)
	}

	return &SystemSiteProfileResult{
		StatusCode:  result.StatusCode,
		ETag:        result.ETag,
		Body:        result.Body,
		NotFound:    result.NotFound,
		SiteProfile: profileModel,
	}, nil
}

func (s *SystemSiteProfileService) Update(ctx context.Context, profile *sdk.SiteProfile, ifMatch string) (*SystemSiteProfileResult, error) {
	if err := ensureSystemSiteProfileExecutor(s); err != nil {
		return nil, err
	}

	profile.Sanitize()

	payload, err := marshalSystemSiteProfile(profile)
	if err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(profile.Name)
	path := fmt.Sprintf("%s/%s", systemSiteProfilesPath, url.PathEscape(trimmed))

	op := fmt.Sprintf("update site profile %q", trimmed)
	result, err := s.executor.Do(ctx, http.MethodPut, path, payload, RequestOptions{IfMatch: strings.TrimSpace(ifMatch)})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusAccepted, http.StatusNoContent) {
		return nil, unexpectedStatusError(op, result.StatusCode, result.Body)
	}

	profileModel, err := decodeSystemSiteProfile(result.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &SystemSiteProfileResult{
		StatusCode:  result.StatusCode,
		ETag:        result.ETag,
		Body:        result.Body,
		NotFound:    result.NotFound,
		SiteProfile: profileModel,
	}, nil
}

func (s *SystemSiteProfileService) Delete(ctx context.Context, name string, ifMatch string) (*SystemSiteProfileResult, error) {
	if err := ensureSystemSiteProfileExecutor(s); err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, fmt.Errorf("site profile name must be provided")
	}

	path := fmt.Sprintf("%s/%s", systemSiteProfilesPath, url.PathEscape(trimmed))
	result, err := s.executor.Do(ctx, http.MethodDelete, path, nil, RequestOptions{IfMatch: strings.TrimSpace(ifMatch), AllowNotFound: true})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusNoContent, http.StatusAccepted, http.StatusNotFound) {
		return nil, unexpectedStatusError(fmt.Sprintf("delete site profile %q", trimmed), result.StatusCode, result.Body)
	}

	return &SystemSiteProfileResult{
		StatusCode: result.StatusCode,
		ETag:       result.ETag,
		Body:       result.Body,
		NotFound:   result.NotFound,
	}, nil
}

func ensureSystemSiteProfileExecutor(s *SystemSiteProfileService) error {
	if s == nil || s.executor == nil {
		return fmt.Errorf("system site profile service is not configured")
	}

	return nil
}

func marshalSystemSiteProfile(profile *sdk.SiteProfile) ([]byte, error) {
	if profile == nil {
		return nil, fmt.Errorf("site profile payload must be provided")
	}

	trimmedName := strings.TrimSpace(profile.Name)
	if trimmedName == "" {
		return nil, fmt.Errorf("site profile name must be provided")
	}

	sanitised := *profile
	sanitised.Name = trimmedName

	return json.Marshal(sanitised)
}

func decodeSystemSiteProfile(data []byte) (*sdk.SiteProfile, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, nil
	}

	var profile sdk.SiteProfile
	if err := json.Unmarshal(trimmed, &profile); err != nil {
		return nil, err
	}

	return &profile, nil
}
