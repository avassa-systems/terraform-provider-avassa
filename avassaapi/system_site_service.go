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

const systemSitesPath = "/v1/config/system/sites"

type SystemSiteService struct {
	executor RequestExecutor
}

func NewSystemSiteService(executor RequestExecutor) *SystemSiteService {
	return &SystemSiteService{executor: executor}
}

type SystemSiteResult struct {
	StatusCode int
	ETag       string
	Body       []byte
	NotFound   bool
	Site       *sdk.Site
}

func (s *SystemSiteService) Create(ctx context.Context, site *sdk.Site) (*SystemSiteResult, error) {
	if err := ensureSystemSiteExecutor(s); err != nil {
		return nil, err
	}

	site.Sanitize()

	payload, err := marshalSystemSite(site)
	if err != nil {
		return nil, err
	}

	op := fmt.Sprintf("create system site %q", strings.TrimSpace(site.Name))
	result, err := s.executor.Do(ctx, http.MethodPost, systemSitesPath, payload, RequestOptions{})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusCreated, http.StatusAccepted) {
		return nil, unexpectedStatusError(op, result.StatusCode, result.Body)
	}

	siteModel, err := decodeSystemSite(result.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &SystemSiteResult{
		StatusCode: result.StatusCode,
		ETag:       result.ETag,
		Body:       result.Body,
		NotFound:   result.NotFound,
		Site:       siteModel,
	}, nil
}

func (s *SystemSiteService) Get(ctx context.Context, name string) (*SystemSiteResult, error) {
	if err := ensureSystemSiteExecutor(s); err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, fmt.Errorf("site name must be provided")
	}

	path := fmt.Sprintf("%s/%s", systemSitesPath, url.PathEscape(trimmed))
	result, err := s.executor.Do(ctx, http.MethodGet, path, nil, RequestOptions{AllowNotFound: true})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusNotFound) {
		return nil, unexpectedStatusError(fmt.Sprintf("get system site %q", trimmed), result.StatusCode, result.Body)
	}

	siteModel, err := decodeSystemSite(result.Body)
	if err != nil {
		return nil, fmt.Errorf("get system site %q: %w", trimmed, err)
	}

	return &SystemSiteResult{
		StatusCode: result.StatusCode,
		ETag:       result.ETag,
		Body:       result.Body,
		NotFound:   result.NotFound,
		Site:       siteModel,
	}, nil
}

func (s *SystemSiteService) Update(ctx context.Context, site *sdk.Site, ifMatch string) (*SystemSiteResult, error) {
	if err := ensureSystemSiteExecutor(s); err != nil {
		return nil, err
	}

	site.Sanitize()

	payload, err := marshalSystemSite(site)
	if err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(site.Name)
	path := fmt.Sprintf("%s/%s", systemSitesPath, url.PathEscape(trimmed))

	op := fmt.Sprintf("update system site %q", trimmed)
	result, err := s.executor.Do(ctx, http.MethodPut, path, payload, RequestOptions{IfMatch: strings.TrimSpace(ifMatch)})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusAccepted, http.StatusNoContent) {
		return nil, unexpectedStatusError(op, result.StatusCode, result.Body)
	}

	siteModel, err := decodeSystemSite(result.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &SystemSiteResult{
		StatusCode: result.StatusCode,
		ETag:       result.ETag,
		Body:       result.Body,
		NotFound:   result.NotFound,
		Site:       siteModel,
	}, nil
}

func (s *SystemSiteService) Delete(ctx context.Context, name string, ifMatch string) (*SystemSiteResult, error) {
	if err := ensureSystemSiteExecutor(s); err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, fmt.Errorf("site name must be provided")
	}

	path := fmt.Sprintf("%s/%s", systemSitesPath, url.PathEscape(trimmed))
	result, err := s.executor.Do(ctx, http.MethodDelete, path, nil, RequestOptions{IfMatch: strings.TrimSpace(ifMatch), AllowNotFound: true})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusNoContent, http.StatusAccepted, http.StatusNotFound) {
		return nil, unexpectedStatusError(fmt.Sprintf("delete system site %q", trimmed), result.StatusCode, result.Body)
	}

	return &SystemSiteResult{
		StatusCode: result.StatusCode,
		ETag:       result.ETag,
		Body:       result.Body,
		NotFound:   result.NotFound,
	}, nil
}

func ensureSystemSiteExecutor(s *SystemSiteService) error {
	if s == nil || s.executor == nil {
		return fmt.Errorf("system site service is not configured")
	}

	return nil
}

func marshalSystemSite(site *sdk.Site) ([]byte, error) {
	if site == nil {
		return nil, fmt.Errorf("site payload must be provided")
	}

	trimmedName := strings.TrimSpace(site.Name)
	if trimmedName == "" {
		return nil, fmt.Errorf("site name must be provided")
	}

	sanitised := *site
	sanitised.Name = trimmedName

	return json.Marshal(sanitised)
}

func decodeSystemSite(data []byte) (*sdk.Site, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, nil
	}

	var site sdk.Site
	if err := json.Unmarshal(trimmed, &site); err != nil {
		return nil, err
	}

	return &site, nil
}

