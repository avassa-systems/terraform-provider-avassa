package sdk

import "strings"

type SystemSettings struct {
	ResourceProfile *string              `json:"resource-profile,omitempty"`
	Sites           *SystemSettingsSites `json:"sites,omitempty"`
	SystemVolumes   []SystemVolume       `json:"system-volumes,omitempty"`
	DeviceLabels    []DeviceLabel        `json:"device-labels,omitempty"`
	GPULabels       []GPULabel           `json:"gpu-labels,omitempty"`
}

func (ss *SystemSettings) Sanitize() {
	if ss.ResourceProfile != nil {
		trimmed := strings.TrimSpace(*ss.ResourceProfile)
		ss.ResourceProfile = &trimmed
	}
	ss.Sites.Sanitize()
	for i := range ss.SystemVolumes {
		ss.SystemVolumes[i].Sanitize()
	}
	for i := range ss.DeviceLabels {
		ss.DeviceLabels[i].Sanitize()
	}
	for i := range ss.GPULabels {
		ss.GPULabels[i].Sanitize()
	}
}

type SystemSettingsSites struct {
	DisconnectedGracePeriod            *string `json:"disconnected-grace-period,omitempty"`
	ApplicationOwnerLocationResolution *int    `json:"application-owner-location-resolution,omitempty"`
	LocationPublishInterval            *string `json:"location-publish-interval,omitempty"`
	LocationPersistInterval            *string `json:"location-persist-interval,omitempty"`
}

func (sss *SystemSettingsSites) Sanitize() {
	if sss.DisconnectedGracePeriod != nil {
		trimmed := strings.TrimSpace(*sss.DisconnectedGracePeriod)
		sss.DisconnectedGracePeriod = &trimmed
	}
	if sss.LocationPublishInterval != nil {
		trimmed := strings.TrimSpace(*sss.LocationPublishInterval)
		sss.LocationPublishInterval = &trimmed
	}
	if sss.LocationPersistInterval != nil {
		trimmed := strings.TrimSpace(*sss.LocationPersistInterval)
		sss.LocationPersistInterval = &trimmed
	}
}
