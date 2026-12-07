package common

import (
	"errors"
	"fmt"
	"net/http"

	avassasdk "github.com/avassa-systems/avassa-go-sdk"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func IsETagMismatch(err error) bool {
	var apiErr *avassasdk.APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusPreconditionFailed
}

func AppendAPIError(diags *diag.Diagnostics, err error) {
	if err == nil || diags == nil {
		return
	}

	var apiErr *avassasdk.APIError
	if errors.As(err, &apiErr) {
		if apiErr.StatusCode == http.StatusPreconditionFailed {
			diags.AddError(
				"ETag mismatch",
				fmt.Sprintf("The resource has changed remotely. Refresh state and retry. Details: %s", apiErr.Message),
			)
		} else {
			diags.AddError(
				"Avassa API error",
				fmt.Sprintf("Request %s %s failed (HTTP %d): %s", apiErr.Method, apiErr.Endpoint, apiErr.StatusCode, apiErr.Message),
			)
		}
		return
	}

	var requestErr *avassasdk.RequestError
	if errors.As(err, &requestErr) {
		diags.AddError("API request failed", requestErr.Error())
		return
	}

	diags.AddError("API request failed", err.Error())
}
