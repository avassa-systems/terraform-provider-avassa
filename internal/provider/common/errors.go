package common

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func AppendAPIError(diags *diag.Diagnostics, err error) {
	if err == nil || diags == nil {
		return
	}

	var apiErr *avassaapi.APIError
	if errors.As(err, &apiErr) {
		if apiErr.StatusCode == http.StatusPreconditionFailed {
			diags.AddError(
				"ETag mismatch",
				fmt.Sprintf("The resource has changed remotely. Refresh state and retry. Details: %s", apiErr.Message),
			)
		} else {
			diags.AddError(
				"Avassa API error",
				fmt.Sprintf("Request %s %s failed: %s", apiErr.Method, apiErr.Endpoint, apiErr.Message),
			)
		}
		return
	}

	var requestErr *avassaapi.RequestError
	if errors.As(err, &requestErr) {
		diags.AddError("API request failed", requestErr.Error())
		return
	}

	diags.AddError("API request failed", err.Error())
}

func MissingClientError(diags *diag.Diagnostics, resourceOrDataSourceType string) {
	diags.AddError(
		"Provider not configured",
		fmt.Sprintf("The Avassa provider client is not configured. Configure the provider before applying to %s.", resourceOrDataSourceType),
	)
}

func AppendDiagnostics(diags *diag.Diagnostics, others diag.Diagnostics) {
	diags.Append(others...)
}
