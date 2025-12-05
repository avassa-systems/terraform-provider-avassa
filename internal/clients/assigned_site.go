package clients

import (
	"context"
	"fmt"
	"strings"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi"
	"github.com/avassa-systems/terraform-provider-avassa/avassaapi/sdk"
)

func CreateAssignedSite(ctx context.Context, client *Client, site *sdk.AssignedSite) (*avassaapi.AssignedSiteResult, error) {
	if site == nil {
		return nil, fmt.Errorf("assigned site payload must be provided")
	}

	service := avassaapi.NewAssignedSiteService(&assignedSiteExecutor{client: client})
	result, err := service.Create(ctx, site)
	if err != nil {
		return nil, fmt.Errorf("failed to create assigned site %q for tenant %q: %w", strings.TrimSpace(site.Site), strings.TrimSpace(site.Tenant), err)
	}

	return result, nil
}

func GetAssignedSite(ctx context.Context, client *Client, tenant, site string) (*avassaapi.AssignedSiteResult, error) {
	trimmedTenant := strings.TrimSpace(tenant)
	if trimmedTenant == "" {
		return nil, fmt.Errorf("tenant must be provided")
	}

	trimmedSite := strings.TrimSpace(site)
	if trimmedSite == "" {
		return nil, fmt.Errorf("assigned site name must be provided")
	}

	service := avassaapi.NewAssignedSiteService(&assignedSiteExecutor{client: client})
	result, err := service.Get(ctx, trimmedTenant, trimmedSite)
	if err != nil {
		return nil, fmt.Errorf("failed to get assigned site %q for tenant %q: %w", trimmedSite, trimmedTenant, err)
	}

	return result, nil
}

func UpdateAssignedSite(ctx context.Context, client *Client, site *sdk.AssignedSite, ifMatch string) (*avassaapi.AssignedSiteResult, error) {
	if site == nil {
		return nil, fmt.Errorf("assigned site payload must be provided")
	}

	trimmedTenant := strings.TrimSpace(site.Tenant)
	if trimmedTenant == "" {
		return nil, fmt.Errorf("tenant must be provided")
	}

	trimmedSite := strings.TrimSpace(site.Site)
	if trimmedSite == "" {
		return nil, fmt.Errorf("assigned site name must be provided")
	}

	service := avassaapi.NewAssignedSiteService(&assignedSiteExecutor{client: client})
	result, err := service.Update(ctx, site, ifMatch)
	if err != nil {
		return nil, fmt.Errorf("failed to update assigned site %q for tenant %q: %w", trimmedSite, trimmedTenant, err)
	}

	return result, nil
}

func DeleteAssignedSite(ctx context.Context, client *Client, tenant, site string, ifMatch string) (*avassaapi.AssignedSiteResult, error) {
	trimmedTenant := strings.TrimSpace(tenant)
	if trimmedTenant == "" {
		return nil, fmt.Errorf("tenant must be provided")
	}

	trimmedSite := strings.TrimSpace(site)
	if trimmedSite == "" {
		return nil, fmt.Errorf("assigned site name must be provided")
	}

	service := avassaapi.NewAssignedSiteService(&assignedSiteExecutor{client: client})
	result, err := service.Delete(ctx, trimmedTenant, trimmedSite, ifMatch)
	if err != nil {
		return nil, fmt.Errorf("failed to delete assigned site %q for tenant %q: %w", trimmedSite, trimmedTenant, err)
	}

	return result, nil
}

type assignedSiteExecutor struct {
	client *Client
}

func (e *assignedSiteExecutor) Do(ctx context.Context, method string, path string, payload []byte, opts avassaapi.RequestOptions) (*avassaapi.Result, error) {
	if e == nil || e.client == nil {
		return nil, fmt.Errorf("assigned site executor is not configured")
	}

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
