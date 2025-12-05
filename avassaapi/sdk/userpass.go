package sdk

import "strings"

type UserPass struct {
	Name                   string            `json:"name"`
	Fullname               *string           `json:"fullname,omitempty"`
	PasswordMinLength      *int              `json:"password-min-length,omitempty"`
	EnforcePasswordPolicy  *bool             `json:"enforce-password-policy,omitempty"`
	Password               string            `json:"password,omitempty"`
	TOTP                   *string           `json:"totp,omitempty"`
	Metadata               map[string]string `json:"metadata,omitempty"`
	NoTOTPTokenPolicies    []string          `json:"no-totp-token-policies,omitempty"`
	NoPasskeyTokenPolicies []string          `json:"no-passkey-token-policies,omitempty"`
	TokenTTL               *string           `json:"token-ttl,omitempty"`
	TokenMaxTTL            *string           `json:"token-max-ttl,omitempty"`
	TokenPolicies          []string          `json:"token-policies,omitempty"`
	TokenAutoBoundCIDRs    *string           `json:"token-auto-bound-cidrs,omitempty"`
	TokenBoundCIDRs        []string          `json:"token-bound-cidrs,omitempty"`
	TokenExplicitMaxTTL    *string           `json:"token-explicit-max-ttl,omitempty"`
	TokenNoDefaultPolicy   *bool             `json:"token-no-default-policy,omitempty"`
	TokenNumUses           *int              `json:"token-num-uses,omitempty"`
	TokenPeriod            *string           `json:"token-period,omitempty"`
	TokenType              *string           `json:"token-type,omitempty"`
	TokenRenewable         *bool             `json:"token-renewable,omitempty"`
	Distribute             *Distribute       `json:"distribute,omitempty"`
}

type Distribute struct {
	To          *string  `json:"to,omitempty"`
	Sites       []string `json:"sites,omitempty"`
	Deployments []string `json:"deployments,omitempty"`
}

func (d *Distribute) Sanitize() {
	if d.To != nil {
		trimmed := strings.TrimSpace(*d.To)
		d.To = &trimmed
	}
	for i := range d.Sites {
		d.Sites[i] = strings.TrimSpace(d.Sites[i])
	}
	for i := range d.Deployments {
		d.Deployments[i] = strings.TrimSpace(d.Deployments[i])
	}
}

func (u *UserPass) Sanitize() {
	u.Name = strings.TrimSpace(u.Name)
	if u.Fullname != nil {
		trimmed := strings.TrimSpace(*u.Fullname)
		u.Fullname = &trimmed
	}
	u.Password = strings.TrimSpace(u.Password)

	if u.TOTP != nil {
		trimmed := strings.TrimSpace(*u.TOTP)
		u.TOTP = &trimmed
	}

	for k, v := range u.Metadata {
		u.Metadata[k] = strings.TrimSpace(v)
	}

	for i := range u.NoTOTPTokenPolicies {
		u.NoTOTPTokenPolicies[i] = strings.TrimSpace(u.NoTOTPTokenPolicies[i])
	}
	for i := range u.NoPasskeyTokenPolicies {
		u.NoPasskeyTokenPolicies[i] = strings.TrimSpace(u.NoPasskeyTokenPolicies[i])
	}

	if u.TokenTTL != nil {
		trimmed := strings.TrimSpace(*u.TokenTTL)
		u.TokenTTL = &trimmed
	}
	if u.TokenMaxTTL != nil {
		trimmed := strings.TrimSpace(*u.TokenMaxTTL)
		u.TokenMaxTTL = &trimmed
	}
	for i := range u.TokenPolicies {
		u.TokenPolicies[i] = strings.TrimSpace(u.TokenPolicies[i])
	}
	if u.TokenAutoBoundCIDRs != nil {
		trimmed := strings.TrimSpace(*u.TokenAutoBoundCIDRs)
		u.TokenAutoBoundCIDRs = &trimmed
	}
	for i := range u.TokenBoundCIDRs {
		u.TokenBoundCIDRs[i] = strings.TrimSpace(u.TokenBoundCIDRs[i])
	}
	if u.TokenExplicitMaxTTL != nil {
		trimmed := strings.TrimSpace(*u.TokenExplicitMaxTTL)
		u.TokenExplicitMaxTTL = &trimmed
	}
	if u.TokenPeriod != nil {
		trimmed := strings.TrimSpace(*u.TokenPeriod)
		u.TokenPeriod = &trimmed
	}
	if u.TokenType != nil {
		trimmed := strings.TrimSpace(*u.TokenType)
		u.TokenType = &trimmed
	}
	if u.Distribute != nil {
		u.Distribute.Sanitize()
	}
}
