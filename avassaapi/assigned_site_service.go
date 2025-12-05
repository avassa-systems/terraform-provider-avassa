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

const assignedSitesPathFormat = "/v1/config/tenants/%s/assigned-sites"

type AssignedSiteService struct {
	executor RequestExecutor
}

func NewAssignedSiteService(executor RequestExecutor) *AssignedSiteService {
	return &AssignedSiteService{executor: executor}
}

type AssignedSiteResult struct {
	StatusCode   int
	ETag         string
	Body         []byte
	NotFound     bool
	AssignedSite *sdk.AssignedSite
}

func (s *AssignedSiteService) Create(ctx context.Context, site *sdk.AssignedSite) (*AssignedSiteResult, error) {
	if err := ensureAssignedSiteExecutor(s); err != nil {
		return nil, err
	}

	site.Sanitize()

	payload, err := marshalAssignedSite(site)
	if err != nil {
		return nil, err
	}

	tenant := strings.TrimSpace(site.Tenant)
	if tenant == "" {
		return nil, fmt.Errorf("tenant must be provided")
	}

	path := fmt.Sprintf(assignedSitesPathFormat, url.PathEscape(tenant))
	op := fmt.Sprintf("create assigned site %q for tenant %q", strings.TrimSpace(site.Site), tenant)
	result, err := s.executor.Do(ctx, http.MethodPost, path, payload, RequestOptions{})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusCreated, http.StatusAccepted) {
		return nil, unexpectedStatusError(op, result.StatusCode, result.Body)
	}

	siteModel, err := decodeAssignedSite(result.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &AssignedSiteResult{
		StatusCode:   result.StatusCode,
		ETag:         result.ETag,
		Body:         result.Body,
		NotFound:     result.NotFound,
		AssignedSite: siteModel,
	}, nil
}

func (s *AssignedSiteService) Get(ctx context.Context, tenant, site string) (*AssignedSiteResult, error) {
	if err := ensureAssignedSiteExecutor(s); err != nil {
		return nil, err
	}

	trimmedTenant := strings.TrimSpace(tenant)
	if trimmedTenant == "" {
		return nil, fmt.Errorf("tenant must be provided")
	}

	trimmedSite := strings.TrimSpace(site)
	if trimmedSite == "" {
		return nil, fmt.Errorf("assigned site name must be provided")
	}

	path := fmt.Sprintf(assignedSitesPathFormat+"/%s", url.PathEscape(trimmedTenant), url.PathEscape(trimmedSite))
	result, err := s.executor.Do(ctx, http.MethodGet, path, nil, RequestOptions{AllowNotFound: true})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusNotFound) {
		return nil, unexpectedStatusError(fmt.Sprintf("get assigned site %q for tenant %q", trimmedSite, trimmedTenant), result.StatusCode, result.Body)
	}

	siteModel, err := decodeAssignedSite(result.Body)
	if err != nil {
		return nil, fmt.Errorf("get assigned site %q for tenant %q: %w", trimmedSite, trimmedTenant, err)
	}

	return &AssignedSiteResult{
		StatusCode:   result.StatusCode,
		ETag:         result.ETag,
		Body:         result.Body,
		NotFound:     result.NotFound,
		AssignedSite: siteModel,
	}, nil
}

func (s *AssignedSiteService) Update(ctx context.Context, site *sdk.AssignedSite, ifMatch string) (*AssignedSiteResult, error) {
	if err := ensureAssignedSiteExecutor(s); err != nil {
		return nil, err
	}

	site.Sanitize()

	payload, err := marshalAssignedSite(site)
	if err != nil {
		return nil, err
	}

	trimmedTenant := strings.TrimSpace(site.Tenant)
	if trimmedTenant == "" {
		return nil, fmt.Errorf("tenant must be provided")
	}

	trimmedSite := strings.TrimSpace(site.Site)
	path := fmt.Sprintf(assignedSitesPathFormat+"/%s", url.PathEscape(trimmedTenant), url.PathEscape(trimmedSite))

	op := fmt.Sprintf("update assigned site %q for tenant %q", trimmedSite, trimmedTenant)
	result, err := s.executor.Do(ctx, http.MethodPut, path, payload, RequestOptions{IfMatch: strings.TrimSpace(ifMatch)})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusAccepted, http.StatusNoContent) {
		return nil, unexpectedStatusError(op, result.StatusCode, result.Body)
	}

	siteModel, err := decodeAssignedSite(result.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &AssignedSiteResult{
		StatusCode:   result.StatusCode,
		ETag:         result.ETag,
		Body:         result.Body,
		NotFound:     result.NotFound,
		AssignedSite: siteModel,
	}, nil
}

func (s *AssignedSiteService) Delete(ctx context.Context, tenant, site string, ifMatch string) (*AssignedSiteResult, error) {
	if err := ensureAssignedSiteExecutor(s); err != nil {
		return nil, err
	}

	trimmedTenant := strings.TrimSpace(tenant)
	if trimmedTenant == "" {
		return nil, fmt.Errorf("tenant must be provided")
	}

	trimmedSite := strings.TrimSpace(site)
	if trimmedSite == "" {
		return nil, fmt.Errorf("assigned site name must be provided")
	}

	path := fmt.Sprintf(assignedSitesPathFormat+"/%s", url.PathEscape(trimmedTenant), url.PathEscape(trimmedSite))
	result, err := s.executor.Do(ctx, http.MethodDelete, path, nil, RequestOptions{IfMatch: strings.TrimSpace(ifMatch), AllowNotFound: true})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusNoContent, http.StatusAccepted, http.StatusNotFound) {
		return nil, unexpectedStatusError(fmt.Sprintf("delete assigned site %q for tenant %q", trimmedSite, trimmedTenant), result.StatusCode, result.Body)
	}

	return &AssignedSiteResult{
		StatusCode: result.StatusCode,
		ETag:       result.ETag,
		Body:       result.Body,
		NotFound:   result.NotFound,
	}, nil
}

func ensureAssignedSiteExecutor(s *AssignedSiteService) error {
	if s == nil || s.executor == nil {
		return fmt.Errorf("assigned site service is not configured")
	}

	return nil
}

func marshalAssignedSite(site *sdk.AssignedSite) ([]byte, error) {
	if site == nil {
		return nil, fmt.Errorf("assigned site payload must be provided")
	}

	trimmedSite := strings.TrimSpace(site.Site)
	if trimmedSite == "" {
		return nil, fmt.Errorf("assigned site name must be provided")
	}

	sanitised := *site
	sanitised.Site = trimmedSite

	return json.Marshal(sanitised)
}

func decodeAssignedSite(data []byte) (*sdk.AssignedSite, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, nil
	}

	var site sdk.AssignedSite
	if err := json.Unmarshal(trimmed, &site); err != nil {
		return nil, err
	}

	return &site, nil
}
