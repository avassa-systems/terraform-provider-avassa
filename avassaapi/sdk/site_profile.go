package sdk

import "strings"

// SiteProfile represents the payload returned by the Avassa API for system site profiles.
type SiteProfile struct {
	Name                      string              `json:"name"`
	MaintenanceWindows        []SiteProfileWindow `json:"maintenance-windows,omitempty"`
	ApplicationUpgradeWindows []SiteProfileWindow `json:"application-upgrade-windows,omitempty"`
}

// Sanitize trims all string fields in SiteProfile and its nested structures.
func (sp *SiteProfile) Sanitize() {
	sp.Name = strings.TrimSpace(sp.Name)
	for i := range sp.MaintenanceWindows {
		sp.MaintenanceWindows[i].Sanitize()
	}
	for i := range sp.ApplicationUpgradeWindows {
		sp.ApplicationUpgradeWindows[i].Sanitize()
	}
}

// SiteProfileWindow captures the configuration for a maintenance or application upgrade window.
type SiteProfileWindow struct {
	DaysOfWeek string  `json:"days-of-week"`
	StartTime  string  `json:"start-time"`
	Timezone   string  `json:"timezone"`
	Duration   *string `json:"duration,omitempty"`
}

// Sanitize trims all string fields in SiteProfileWindow.
func (spw *SiteProfileWindow) Sanitize() {
	spw.DaysOfWeek = strings.TrimSpace(spw.DaysOfWeek)
	spw.StartTime = strings.TrimSpace(spw.StartTime)
	spw.Timezone = strings.TrimSpace(spw.Timezone)
	if spw.Duration != nil {
		trimmed := strings.TrimSpace(*spw.Duration)
		spw.Duration = &trimmed
	}
}
