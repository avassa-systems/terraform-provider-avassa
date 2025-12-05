package clients

import (
	"context"
	"fmt"
	"strings"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi"
	"github.com/avassa-systems/terraform-provider-avassa/avassaapi/sdk"
)

func CreateUserPass(ctx context.Context, client *Client, userPass *sdk.UserPass) (*avassaapi.UserPassResult, error) {
	if userPass == nil {
		return nil, fmt.Errorf("userpass payload must be provided")
	}

	service := avassaapi.NewUserPassService(&userPassExecutor{client: client})
	result, err := service.Create(ctx, userPass)
	if err != nil {
		return nil, fmt.Errorf("failed to create userpass %q: %w", strings.TrimSpace(userPass.Name), err)
	}

	return result, nil
}

func GetUserPass(ctx context.Context, client *Client, name string) (*avassaapi.UserPassResult, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, fmt.Errorf("userpass name must be provided")
	}

	service := avassaapi.NewUserPassService(&userPassExecutor{client: client})
	result, err := service.Get(ctx, trimmed)
	if err != nil {
		return nil, fmt.Errorf("failed to get userpass %q: %w", trimmed, err)
	}

	return result, nil
}

func UpdateUserPass(ctx context.Context, client *Client, userPass *sdk.UserPass, ifMatch string) (*avassaapi.UserPassResult, error) {
	if userPass == nil {
		return nil, fmt.Errorf("userpass payload must be provided")
	}

	trimmed := strings.TrimSpace(userPass.Name)
	if trimmed == "" {
		return nil, fmt.Errorf("userpass name must be provided")
	}

	service := avassaapi.NewUserPassService(&userPassExecutor{client: client})
	result, err := service.Update(ctx, userPass, ifMatch)
	if err != nil {
		return nil, fmt.Errorf("failed to update userpass %q: %w", trimmed, err)
	}

	return result, nil
}

func DeleteUserPass(ctx context.Context, client *Client, name string, ifMatch string) (*avassaapi.UserPassResult, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, fmt.Errorf("userpass name must be provided")
	}

	service := avassaapi.NewUserPassService(&userPassExecutor{client: client})
	result, err := service.Delete(ctx, trimmed, ifMatch)
	if err != nil {
		return nil, fmt.Errorf("failed to delete userpass %q: %w", trimmed, err)
	}

	return result, nil
}

type userPassExecutor struct {
	client *Client
}

func (e *userPassExecutor) Do(ctx context.Context, method, path string, payload []byte, opts avassaapi.RequestOptions) (*avassaapi.Result, error) {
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
