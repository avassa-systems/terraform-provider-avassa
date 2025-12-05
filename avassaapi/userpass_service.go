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

const userPassPath = "/v1/config/strongbox/authentication/userpass"

type UserPassService struct {
	executor RequestExecutor
}

func NewUserPassService(executor RequestExecutor) *UserPassService {
	return &UserPassService{executor: executor}
}

type UserPassResult struct {
	StatusCode int
	ETag       string
	Body       []byte
	NotFound   bool
	UserPass   *sdk.UserPass
}

func (s *UserPassService) Create(ctx context.Context, userPass *sdk.UserPass) (*UserPassResult, error) {
	if err := ensureUserPassExecutor(s); err != nil {
		return nil, err
	}

	userPass.Sanitize()

	payload, err := marshalUserPass(userPass)
	if err != nil {
		return nil, err
	}

	op := fmt.Sprintf("create userpass %q", strings.TrimSpace(userPass.Name))
	result, err := s.executor.Do(ctx, http.MethodPost, userPassPath, payload, RequestOptions{})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusCreated, http.StatusAccepted) {
		return nil, unexpectedStatusError(op, result.StatusCode, result.Body)
	}

	userPassModel, err := decodeUserPass(result.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &UserPassResult{
		StatusCode: result.StatusCode,
		ETag:       result.ETag,
		Body:       result.Body,
		NotFound:   result.NotFound,
		UserPass:   userPassModel,
	}, nil
}

func (s *UserPassService) Get(ctx context.Context, name string) (*UserPassResult, error) {
	if err := ensureUserPassExecutor(s); err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, fmt.Errorf("userpass name must be provided")
	}

	path := fmt.Sprintf("%s/%s", userPassPath, url.PathEscape(trimmed))
	result, err := s.executor.Do(ctx, http.MethodGet, path, nil, RequestOptions{AllowNotFound: true})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusNotFound) {
		return nil, unexpectedStatusError(fmt.Sprintf("get userpass %q", trimmed), result.StatusCode, result.Body)
	}

	userPassModel, err := decodeUserPass(result.Body)
	if err != nil {
		return nil, fmt.Errorf("get userpass %q: %w", trimmed, err)
	}

	return &UserPassResult{
		StatusCode: result.StatusCode,
		ETag:       result.ETag,
		Body:       result.Body,
		NotFound:   result.NotFound,
		UserPass:   userPassModel,
	}, nil
}

func (s *UserPassService) Update(ctx context.Context, userPass *sdk.UserPass, ifMatch string) (*UserPassResult, error) {
	if err := ensureUserPassExecutor(s); err != nil {
		return nil, err
	}

	userPass.Sanitize()

	payload, err := marshalUserPass(userPass)
	if err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(userPass.Name)
	path := fmt.Sprintf("%s/%s", userPassPath, url.PathEscape(trimmed))

	op := fmt.Sprintf("update userpass %q", trimmed)
	result, err := s.executor.Do(ctx, http.MethodPatch, path, payload, RequestOptions{IfMatch: strings.TrimSpace(ifMatch)})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusAccepted, http.StatusNoContent) {
		return nil, unexpectedStatusError(op, result.StatusCode, result.Body)
	}

	userPassModel, err := decodeUserPass(result.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &UserPassResult{
		StatusCode: result.StatusCode,
		ETag:       result.ETag,
		Body:       result.Body,
		NotFound:   result.NotFound,
		UserPass:   userPassModel,
	}, nil
}

func (s *UserPassService) Delete(ctx context.Context, name string, ifMatch string) (*UserPassResult, error) {
	if err := ensureUserPassExecutor(s); err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, fmt.Errorf("userpass name must be provided")
	}

	path := fmt.Sprintf("%s/%s", userPassPath, url.PathEscape(trimmed))
	result, err := s.executor.Do(ctx, http.MethodDelete, path, nil, RequestOptions{IfMatch: strings.TrimSpace(ifMatch), AllowNotFound: true})
	if err != nil {
		return nil, err
	}

	if !allowedStatus(result.StatusCode, http.StatusOK, http.StatusNoContent, http.StatusAccepted, http.StatusNotFound) {
		return nil, unexpectedStatusError(fmt.Sprintf("delete userpass %q", trimmed), result.StatusCode, result.Body)
	}

	return &UserPassResult{
		StatusCode: result.StatusCode,
		ETag:       result.ETag,
		Body:       result.Body,
		NotFound:   result.NotFound,
	}, nil
}

func ensureUserPassExecutor(s *UserPassService) error {
	if s == nil || s.executor == nil {
		return fmt.Errorf("userpass service is not configured")
	}

	return nil
}

func marshalUserPass(userPass *sdk.UserPass) ([]byte, error) {
	if userPass == nil {
		return nil, fmt.Errorf("userpass payload must be provided")
	}

	trimmedName := strings.TrimSpace(userPass.Name)
	if trimmedName == "" {
		return nil, fmt.Errorf("userpass name must be provided")
	}

	sanitised := *userPass
	sanitised.Name = trimmedName

	return json.Marshal(sanitised)
}

func decodeUserPass(data []byte) (*sdk.UserPass, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, nil
	}

	var userPass sdk.UserPass
	if err := json.Unmarshal(trimmed, &userPass); err != nil {
		return nil, err
	}

	return &userPass, nil
}
