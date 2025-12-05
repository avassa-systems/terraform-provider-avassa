package clients

import (
	"context"
	"fmt"
	"strings"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi"
	"github.com/avassa-systems/terraform-provider-avassa/avassaapi/sdk"
)

func CreateSiteProfile(ctx context.Context, client *Client, profile *sdk.SiteProfile) (*avassaapi.SystemSiteProfileResult, error) {
	if profile == nil {
		return nil, fmt.Errorf("site profile payload must be provided")
	}

	service := avassaapi.NewSystemSiteProfileService(&systemSiteProfileExecutor{client: client})
	result, err := service.Create(ctx, profile)
	if err != nil {
		return nil, fmt.Errorf("failed to create site profile %q: %w", strings.TrimSpace(profile.Name), err)
	}

	return result, nil
}

func GetSiteProfile(ctx context.Context, client *Client, name string) (*avassaapi.SystemSiteProfileResult, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, fmt.Errorf("site profile name must be provided")
	}

	service := avassaapi.NewSystemSiteProfileService(&systemSiteProfileExecutor{client: client})
	result, err := service.Get(ctx, trimmed)
	if err != nil {
		return nil, fmt.Errorf("failed to get site profile %q: %w", trimmed, err)
	}

	return result, nil
}

func UpdateSiteProfile(ctx context.Context, client *Client, profile *sdk.SiteProfile, ifMatch string) (*avassaapi.SystemSiteProfileResult, error) {
	if profile == nil {
		return nil, fmt.Errorf("site profile payload must be provided")
	}

	trimmed := strings.TrimSpace(profile.Name)
	if trimmed == "" {
		return nil, fmt.Errorf("site profile name must be provided")
	}

	service := avassaapi.NewSystemSiteProfileService(&systemSiteProfileExecutor{client: client})
	result, err := service.Update(ctx, profile, ifMatch)
	if err != nil {
		return nil, fmt.Errorf("failed to update site profile %q: %w", trimmed, err)
	}

	return result, nil
}

func DeleteSiteProfile(ctx context.Context, client *Client, name string, ifMatch string) (*avassaapi.SystemSiteProfileResult, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, fmt.Errorf("site profile name must be provided")
	}

	service := avassaapi.NewSystemSiteProfileService(&systemSiteProfileExecutor{client: client})
	result, err := service.Delete(ctx, trimmed, ifMatch)
	if err != nil {
		return nil, fmt.Errorf("failed to delete site profile %q: %w", trimmed, err)
	}

	return result, nil
}

type systemSiteProfileExecutor struct {
	client *Client
}

func (e *systemSiteProfileExecutor) Do(ctx context.Context, method string, path string, payload []byte, opts avassaapi.RequestOptions) (*avassaapi.Result, error) {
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
