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

const tenantsPath = "/v1/config/tenants"

type TenantService struct {
	executor RequestExecutor
}

func NewTenantService(executor RequestExecutor) *TenantService {
	return &TenantService{executor: executor}
}

type TenantResult struct {
	StatusCode int
	ETag       string
	Body       []byte
	NotFound   bool
	Tenant     *sdk.Tenant
}

func (s *TenantService) Create(ctx context.Context, tenant *sdk.Tenant) (*TenantResult, error) {
	if err := ensureTenantExecutor(s); err != nil {
		return nil, err
	}

	tenant.Sanitize()

	payload, err := marshalTenant(tenant)
	if err != nil {
		return nil, err
	}

	op := fmt.Sprintf("create tenant %q", strings.TrimSpace(tenant.Name))
	result, err := s.executor.Do(ctx, http.MethodPost, tenantsPath, payload, RequestOptions{})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusCreated, http.StatusAccepted) {
		return nil, unexpectedStatusError(op, result.StatusCode, result.Body)
	}

	tenantModel, err := decodeTenant(result.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &TenantResult{
		StatusCode: result.StatusCode,
		ETag:       result.ETag,
		Body:       result.Body,
		NotFound:   result.NotFound,
		Tenant:     tenantModel,
	}, nil
}

func (s *TenantService) Get(ctx context.Context, name string) (*TenantResult, error) {
	if err := ensureTenantExecutor(s); err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, fmt.Errorf("tenant name must be provided")
	}

	path := fmt.Sprintf("%s/%s", tenantsPath, url.PathEscape(trimmed))
	result, err := s.executor.Do(ctx, http.MethodGet, path, nil, RequestOptions{AllowNotFound: true})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusNotFound) {
		return nil, unexpectedStatusError(fmt.Sprintf("get tenant %q", trimmed), result.StatusCode, result.Body)
	}

	tenantModel, err := decodeTenant(result.Body)
	if err != nil {
		return nil, fmt.Errorf("get tenant %q: %w", trimmed, err)
	}

	return &TenantResult{
		StatusCode: result.StatusCode,
		ETag:       result.ETag,
		Body:       result.Body,
		NotFound:   result.NotFound,
		Tenant:     tenantModel,
	}, nil
}

func (s *TenantService) Update(ctx context.Context, tenant *sdk.Tenant, ifMatch string) (*TenantResult, error) {
	if err := ensureTenantExecutor(s); err != nil {
		return nil, err
	}

	tenant.Sanitize()

	payload, err := marshalTenant(tenant)
	if err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(tenant.Name)
	path := fmt.Sprintf("%s/%s", tenantsPath, url.PathEscape(trimmed))

	op := fmt.Sprintf("update tenant %q", trimmed)
	result, err := s.executor.Do(ctx, http.MethodPut, path, payload, RequestOptions{IfMatch: strings.TrimSpace(ifMatch)})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusAccepted, http.StatusNoContent) {
		return nil, unexpectedStatusError(op, result.StatusCode, result.Body)
	}

	tenantModel, err := decodeTenant(result.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &TenantResult{
		StatusCode: result.StatusCode,
		ETag:       result.ETag,
		Body:       result.Body,
		NotFound:   result.NotFound,
		Tenant:     tenantModel,
	}, nil
}

func (s *TenantService) Delete(ctx context.Context, name string, ifMatch string) (*TenantResult, error) {
	if err := ensureTenantExecutor(s); err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, fmt.Errorf("tenant name must be provided")
	}

	path := fmt.Sprintf("%s/%s", tenantsPath, url.PathEscape(trimmed))
	result, err := s.executor.Do(ctx, http.MethodDelete, path, nil, RequestOptions{IfMatch: strings.TrimSpace(ifMatch), AllowNotFound: true})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusNoContent, http.StatusAccepted, http.StatusNotFound) {
		return nil, unexpectedStatusError(fmt.Sprintf("delete tenant %q", trimmed), result.StatusCode, result.Body)
	}

	return &TenantResult{
		StatusCode: result.StatusCode,
		ETag:       result.ETag,
		Body:       result.Body,
		NotFound:   result.NotFound,
	}, nil
}

func ensureTenantExecutor(s *TenantService) error {
	if s == nil || s.executor == nil {
		return fmt.Errorf("tenant service is not configured")
	}

	return nil
}

func marshalTenant(tenant *sdk.Tenant) ([]byte, error) {
	if tenant == nil {
		return nil, fmt.Errorf("tenant payload must be provided")
	}

	trimmedName := strings.TrimSpace(tenant.Name)
	if trimmedName == "" {
		return nil, fmt.Errorf("tenant name must be provided")
	}

	sanitised := *tenant
	sanitised.Name = trimmedName

	return json.Marshal(sanitised)
}

func decodeTenant(data []byte) (*sdk.Tenant, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, nil
	}

	var tenant sdk.Tenant
	if err := json.Unmarshal(trimmed, &tenant); err != nil {
		return nil, err
	}

	return &tenant, nil
}
