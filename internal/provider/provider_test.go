package provider

import "testing"

func TestUserAgent(t *testing.T) {
	const base = "terraform-provider-avassa/1.2.3 (+https://github.com/avassa-systems/terraform-provider-avassa)"
	if got := userAgent("1.2.3", "1.11.0"); got != base+" Terraform/1.11.0" {
		t.Errorf("got %q", got)
	}
	if got := userAgent("1.2.3", ""); got != base {
		t.Errorf("without Terraform version: got %q", got)
	}
}
