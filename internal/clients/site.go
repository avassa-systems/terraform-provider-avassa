package clients

import (
	"context"
	"fmt"
	"strings"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi"
	"github.com/avassa-systems/terraform-provider-avassa/avassaapi/sdk"
)

func CreateSite(ctx context.Context, client *Client, site *sdk.Site) (*avassaapi.SystemSiteResult, error) {
	if site == nil {
		return nil, fmt.Errorf("site payload must be provided")
	}

	service := avassaapi.NewSystemSiteService(&systemSiteExecutor{client: client})
	result, err := service.Create(ctx, site)
	if err != nil {
		return nil, fmt.Errorf("failed to create site %q: %w", strings.TrimSpace(site.Name), err)
	}

	return result, nil
}

func GetSite(ctx context.Context, client *Client, name string) (*avassaapi.SystemSiteResult, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, fmt.Errorf("site name must be provided")
	}

	service := avassaapi.NewSystemSiteService(&systemSiteExecutor{client: client})
	result, err := service.Get(ctx, trimmed)
	if err != nil {
		return nil, fmt.Errorf("failed to get site %q: %w", trimmed, err)
	}

	return result, nil
}

func UpdateSite(ctx context.Context, client *Client, site *sdk.Site, ifMatch string) (*avassaapi.SystemSiteResult, error) {
	if site == nil {
		return nil, fmt.Errorf("site payload must be provided")
	}

	trimmed := strings.TrimSpace(site.Name)
	if trimmed == "" {
		return nil, fmt.Errorf("site name must be provided")
	}

	service := avassaapi.NewSystemSiteService(&systemSiteExecutor{client: client})
	result, err := service.Update(ctx, site, ifMatch)
	if err != nil {
		return nil, fmt.Errorf("failed to update site %q: %w", trimmed, err)
	}

	return result, nil
}

func DeleteSite(ctx context.Context, client *Client, name string, ifMatch string) (*avassaapi.SystemSiteResult, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, fmt.Errorf("site name must be provided")
	}

	service := avassaapi.NewSystemSiteService(&systemSiteExecutor{client: client})
	result, err := service.Delete(ctx, trimmed, ifMatch)
	if err != nil {
		return nil, fmt.Errorf("failed to delete site %q: %w", trimmed, err)
	}

	return result, nil
}

type systemSiteExecutor struct {
	client *Client
}

func (e *systemSiteExecutor) Do(ctx context.Context, method string, path string, payload []byte, opts avassaapi.RequestOptions) (*avassaapi.Result, error) {
	if e == nil || e.client == nil {
		return nil, fmt.Errorf("system site executor is not configured")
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
