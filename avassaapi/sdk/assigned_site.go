package sdk

import "strings"

type AssignedSite struct {
	Site         string            `json:"name"`
	Tenant       string            `json:"-"`
	Labels       map[string]string `json:"labels,omitempty"`
	SiteProfiles []string          `json:"site-profiles,omitempty"`
}

func (as *AssignedSite) Sanitize() {
	as.Site = strings.TrimSpace(as.Site)
	as.Tenant = strings.TrimSpace(as.Tenant)
	if as.Labels != nil {
		for k, v := range as.Labels {
			as.Labels[k] = strings.TrimSpace(v)
		}
	}
	for i := range as.SiteProfiles {
		as.SiteProfiles[i] = strings.TrimSpace(as.SiteProfiles[i])
	}
}
