package clients

import (
	"context"
	"fmt"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi"
	"github.com/avassa-systems/terraform-provider-avassa/avassaapi/sdk"
)

func GetSystemSettings(ctx context.Context, client *Client) (*avassaapi.SystemSettingsResult, error) {
	if client == nil {
		return nil, fmt.Errorf("avassa client is not configured")
	}

	service := avassaapi.NewSystemSettingsService(&systemSettingsExecutor{client: client})
	result, err := service.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get system settings: %w", err)
	}

	return result, nil
}

func UpdateSystemSettings(ctx context.Context, client *Client, settings *sdk.SystemSettings, ifMatch string) (*avassaapi.SystemSettingsResult, error) {
	if settings == nil {
		return nil, fmt.Errorf("system settings payload must be provided")
	}

	service := avassaapi.NewSystemSettingsService(&systemSettingsExecutor{client: client})
	result, err := service.Update(ctx, settings, ifMatch)
	if err != nil {
		return nil, fmt.Errorf("failed to update system settings: %w", err)
	}

	return result, nil
}

func DeleteSystemSettings(ctx context.Context, client *Client, ifMatch string) (*avassaapi.SystemSettingsResult, error) {
	service := avassaapi.NewSystemSettingsService(&systemSettingsExecutor{client: client})
	result, err := service.Delete(ctx, ifMatch)
	if err != nil {
		return nil, fmt.Errorf("failed to delete system settings: %w", err)
	}

	return result, nil
}

type systemSettingsExecutor struct {
	client *Client
}

func (e *systemSettingsExecutor) Do(ctx context.Context, method, path string, payload []byte, opts avassaapi.RequestOptions) (*avassaapi.Result, error) {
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
