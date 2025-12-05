package sdk

import "strings"

type SystemVolume struct {
	Name string  `json:"name"`
	Path string  `json:"path"`
	Mode *string `json:"mode,omitempty"`
}

func (sv *SystemVolume) Sanitize() {
	sv.Name = strings.TrimSpace(sv.Name)
	sv.Path = strings.TrimSpace(sv.Path)
	if sv.Mode != nil {
		trimmed := strings.TrimSpace(*sv.Mode)
		sv.Mode = &trimmed
	}
}

type DeviceLabel struct {
	Label        string   `json:"label"`
	UdevPatterns []string `json:"udev-patterns,omitempty"`
}

func (dl *DeviceLabel) Sanitize() {
	dl.Label = strings.TrimSpace(dl.Label)
	for i := range dl.UdevPatterns {
		dl.UdevPatterns[i] = strings.TrimSpace(dl.UdevPatterns[i])
	}
}

type GPULabel struct {
	Label         string   `json:"label"`
	MaxNumberGPUs *int32   `json:"max-number-gpus,omitempty"`
	All           *bool    `json:"all,omitempty"`
	GPUPatterns   []string `json:"gpu-patterns,omitempty"`
}

func (gl *GPULabel) Sanitize() {
	gl.Label = strings.TrimSpace(gl.Label)
	for i := range gl.GPUPatterns {
		gl.GPUPatterns[i] = strings.TrimSpace(gl.GPUPatterns[i])
	}
}
