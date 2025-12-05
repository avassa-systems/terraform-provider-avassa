package clients

import (
	"context"
	"fmt"
	"strings"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi"
	"github.com/avassa-systems/terraform-provider-avassa/avassaapi/sdk"
)

func CreateTenant(ctx context.Context, client *Client, tenant *sdk.Tenant) (*avassaapi.TenantResult, error) {
	if tenant == nil {
		return nil, fmt.Errorf("tenant payload must be provided")
	}

	service := avassaapi.NewTenantService(&tenantExecutor{client: client})
	result, err := service.Create(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("failed to create tenant %q: %w", strings.TrimSpace(tenant.Name), err)
	}

	return result, nil
}

func GetTenant(ctx context.Context, client *Client, name string) (*avassaapi.TenantResult, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, fmt.Errorf("tenant name must be provided")
	}

	service := avassaapi.NewTenantService(&tenantExecutor{client: client})
	result, err := service.Get(ctx, trimmed)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant %q: %w", trimmed, err)
	}

	return result, nil
}

func UpdateTenant(ctx context.Context, client *Client, tenant *sdk.Tenant, ifMatch string) (*avassaapi.TenantResult, error) {
	if tenant == nil {
		return nil, fmt.Errorf("tenant payload must be provided")
	}

	trimmed := strings.TrimSpace(tenant.Name)
	if trimmed == "" {
		return nil, fmt.Errorf("tenant name must be provided")
	}

	service := avassaapi.NewTenantService(&tenantExecutor{client: client})
	result, err := service.Update(ctx, tenant, ifMatch)
	if err != nil {
		return nil, fmt.Errorf("failed to update tenant %q: %w", trimmed, err)
	}

	return result, nil
}

func DeleteTenant(ctx context.Context, client *Client, name string, ifMatch string) (*avassaapi.TenantResult, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, fmt.Errorf("tenant name must be provided")
	}

	service := avassaapi.NewTenantService(&tenantExecutor{client: client})
	result, err := service.Delete(ctx, trimmed, ifMatch)
	if err != nil {
		return nil, fmt.Errorf("failed to delete tenant %q: %w", trimmed, err)
	}

	return result, nil
}

type tenantExecutor struct {
	client *Client
}

func (e *tenantExecutor) Do(ctx context.Context, method, path string, payload []byte, opts avassaapi.RequestOptions) (*avassaapi.Result, error) {
	resp, err := e.client.Do(ctx, method, path, payload, opts)
	if err != nil {
		return nil, err
	}

	return &avassaapi.Result{
		StatusCode: resp.StatusCode,
		ETag:       resp.ETag,
		Body:       resp.Body,
		NotFound:   resp.NotFound,
	}, nil
}
