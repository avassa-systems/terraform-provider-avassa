package common

import (
	"context"
	"fmt"

	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

type BaseResource struct {
	client *clients.Client
}

func (br *BaseResource) Client() *clients.Client {
	return br.client
}

func (br *BaseResource) ConfigureResource(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*clients.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *clients.Client, got %T", req.ProviderData),
		)
		return
	}

	br.client = client
}

func (br *BaseResource) ConfigureDataSource(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*clients.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected DataSource Configure Type",
			fmt.Sprintf("Expected *clients.Client, got %T", req.ProviderData),
		)
		return
	}

	br.client = client
}
