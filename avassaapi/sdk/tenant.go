package sdk

import "strings"

// Tenant represents a tenant payload returned by the Avassa API.
type Tenant struct {
	Name            string   `json:"name"`
	DescriptiveName *string  `json:"descriptive-name,omitempty"`
	Kind            string   `json:"kind"`
	Policies        []string `json:"policies,omitempty"`
	ResourceProfile *string  `json:"resource-profile,omitempty"`
}

// Sanitize trims all string fields in Tenant.
func (t *Tenant) Sanitize() {
	t.Name = strings.TrimSpace(t.Name)
	t.Kind = strings.TrimSpace(t.Kind)
	if t.DescriptiveName != nil {
		trimmed := strings.TrimSpace(*t.DescriptiveName)
		t.DescriptiveName = &trimmed
	}
	if t.ResourceProfile != nil {
		trimmed := strings.TrimSpace(*t.ResourceProfile)
		t.ResourceProfile = &trimmed
	}
	for i := range t.Policies {
		t.Policies[i] = strings.TrimSpace(t.Policies[i])
	}
}
