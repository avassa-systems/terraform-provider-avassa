package sdk

import (
	"testing"
)

func TestSystemVolume_Sanitize(t *testing.T) {
	tests := []struct {
		name     string
		input    SystemVolume
		expected SystemVolume
	}{
		{
			name: "trims all string fields",
			input: SystemVolume{
				Name: "  volume-name  ",
				Path: "  /path/to/volume  ",
				Mode: ptr("  read-only  "),
			},
			expected: SystemVolume{
				Name: "volume-name",
				Path: "/path/to/volume",
				Mode: ptr("read-only"),
			},
		},
		{
			name: "handles no mode",
			input: SystemVolume{
				Name: "  volume-name  ",
				Path: "  /path  ",
			},
			expected: SystemVolume{
				Name: "volume-name",
				Path: "/path",
				Mode: nil,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.input.Sanitize()
			if tc.input.Name != tc.expected.Name {
				t.Errorf("Name mismatch: got %q, want %q", tc.input.Name, tc.expected.Name)
			}
			if tc.input.Path != tc.expected.Path {
				t.Errorf("Path mismatch: got %q, want %q", tc.input.Path, tc.expected.Path)
			}
			if tc.input.Mode != nil && tc.expected.Mode != nil {
				if *tc.input.Mode != *tc.expected.Mode {
					t.Errorf("Mode mismatch: got %q, want %q", *tc.input.Mode, *tc.expected.Mode)
				}
			} else if tc.input.Mode != tc.expected.Mode {
				t.Errorf("Mode mismatch: got %v, want %v", tc.input.Mode, tc.expected.Mode)
			}
		})
	}
}

func TestDeviceLabel_Sanitize(t *testing.T) {
	tests := []struct {
		name     string
		input    DeviceLabel
		expected DeviceLabel
	}{
		{
			name: "trims label and patterns",
			input: DeviceLabel{
				Label:        "  device-label  ",
				UdevPatterns: []string{"  pattern1  ", "  pattern2  "},
			},
			expected: DeviceLabel{
				Label:        "device-label",
				UdevPatterns: []string{"pattern1", "pattern2"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.input.Sanitize()
			if tc.input.Label != tc.expected.Label {
				t.Errorf("Label mismatch: got %q, want %q", tc.input.Label, tc.expected.Label)
			}
			if len(tc.input.UdevPatterns) != len(tc.expected.UdevPatterns) {
				t.Errorf("UdevPatterns length mismatch")
			}
			for i, p := range tc.input.UdevPatterns {
				if p != tc.expected.UdevPatterns[i] {
					t.Errorf("UdevPattern %d mismatch: got %q, want %q", i, p, tc.expected.UdevPatterns[i])
				}
			}
		})
	}
}

func TestGPULabel_Sanitize(t *testing.T) {
	tests := []struct {
		name     string
		input    GPULabel
		expected GPULabel
	}{
		{
			name: "trims label and patterns",
			input: GPULabel{
				Label:         "  gpu-label  ",
				GPUPatterns:   []string{"  gpu1  ", "  gpu2  "},
				MaxNumberGPUs: ptrInt(2),
			},
			expected: GPULabel{
				Label:         "gpu-label",
				GPUPatterns:   []string{"gpu1", "gpu2"},
				MaxNumberGPUs: ptrInt(2),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.input.Sanitize()
			if tc.input.Label != tc.expected.Label {
				t.Errorf("Label mismatch: got %q, want %q", tc.input.Label, tc.expected.Label)
			}
			for i, p := range tc.input.GPUPatterns {
				if p != tc.expected.GPUPatterns[i] {
					t.Errorf("GPUPattern %d mismatch: got %q, want %q", i, p, tc.expected.GPUPatterns[i])
				}
			}
			if tc.input.MaxNumberGPUs != nil && tc.expected.MaxNumberGPUs != nil {
				if *tc.input.MaxNumberGPUs != *tc.expected.MaxNumberGPUs {
					t.Errorf("MaxNumberGPUs mismatch: got %d, want %d", *tc.input.MaxNumberGPUs, *tc.expected.MaxNumberGPUs)
				}
			}
		})
	}
}

func TestTenant_Sanitize(t *testing.T) {
	tests := []struct {
		name     string
		input    Tenant
		expected Tenant
	}{
		{
			name: "trims all string fields",
			input: Tenant{
				Name:            "  tenant-name  ",
				Kind:            "  custom  ",
				DescriptiveName: ptr("  Tenant Description  "),
				ResourceProfile: ptr("  default  "),
				Policies:        []string{"  policy1  ", "  policy2  "},
			},
			expected: Tenant{
				Name:            "tenant-name",
				Kind:            "custom",
				DescriptiveName: ptr("Tenant Description"),
				ResourceProfile: ptr("default"),
				Policies:        []string{"policy1", "policy2"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.input.Sanitize()
			if tc.input.Name != tc.expected.Name {
				t.Errorf("Name mismatch: got %q, want %q", tc.input.Name, tc.expected.Name)
			}
			if tc.input.Kind != tc.expected.Kind {
				t.Errorf("Kind mismatch: got %q, want %q", tc.input.Kind, tc.expected.Kind)
			}
			if tc.input.DescriptiveName != nil && tc.expected.DescriptiveName != nil {
				if *tc.input.DescriptiveName != *tc.expected.DescriptiveName {
					t.Errorf("DescriptiveName mismatch: got %q, want %q", *tc.input.DescriptiveName, *tc.expected.DescriptiveName)
				}
			}
			if tc.input.ResourceProfile != nil && tc.expected.ResourceProfile != nil {
				if *tc.input.ResourceProfile != *tc.expected.ResourceProfile {
					t.Errorf("ResourceProfile mismatch: got %q, want %q", *tc.input.ResourceProfile, *tc.expected.ResourceProfile)
				}
			}
		})
	}
}

func TestSiteProfile_Sanitize(t *testing.T) {
	tests := []struct {
		name     string
		input    SiteProfile
		expected SiteProfile
	}{
		{
			name: "trims name and sanitizes windows",
			input: SiteProfile{
				Name: "  profile-name  ",
				MaintenanceWindows: []SiteProfileWindow{
					{
						DaysOfWeek: "  MON,TUE  ",
						StartTime:  "  10:00:00  ",
						Timezone:   "  UTC  ",
						Duration:   ptr("  1h  "),
					},
				},
			},
			expected: SiteProfile{
				Name: "profile-name",
				MaintenanceWindows: []SiteProfileWindow{
					{
						DaysOfWeek: "MON,TUE",
						StartTime:  "10:00:00",
						Timezone:   "UTC",
						Duration:   ptr("1h"),
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.input.Sanitize()
			if tc.input.Name != tc.expected.Name {
				t.Errorf("Name mismatch: got %q, want %q", tc.input.Name, tc.expected.Name)
			}
			if len(tc.input.MaintenanceWindows) > 0 {
				if tc.input.MaintenanceWindows[0].Duration != nil && tc.expected.MaintenanceWindows[0].Duration != nil {
					if *tc.input.MaintenanceWindows[0].Duration != *tc.expected.MaintenanceWindows[0].Duration {
						t.Errorf("Duration mismatch: got %q, want %q", *tc.input.MaintenanceWindows[0].Duration, *tc.expected.MaintenanceWindows[0].Duration)
					}
				}
			}
		})
	}
}

func TestSystemSettings_Sanitize(t *testing.T) {
	tests := []struct {
		name     string
		input    SystemSettings
		expected SystemSettings
	}{
		{
			name: "sanitizes all fields including nested",
			input: SystemSettings{
				ResourceProfile: ptr("  default  "),
				Sites: &SystemSettingsSites{
					DisconnectedGracePeriod: ptr("  5m  "),
				},
				SystemVolumes: []SystemVolume{
					{
						Name: "  vol1  ",
						Path: "  /path1  ",
					},
				},
			},
			expected: SystemSettings{
				ResourceProfile: ptr("default"),
				Sites: &SystemSettingsSites{
					DisconnectedGracePeriod: ptr("5m"),
				},
				SystemVolumes: []SystemVolume{
					{
						Name: "vol1",
						Path: "/path1",
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.input.Sanitize()
			if tc.input.ResourceProfile != nil && tc.expected.ResourceProfile != nil {
				if *tc.input.ResourceProfile != *tc.expected.ResourceProfile {
					t.Errorf("ResourceProfile mismatch: got %q, want %q", *tc.input.ResourceProfile, *tc.expected.ResourceProfile)
				}
			}
		})
	}
}

func TestSite_Sanitize(t *testing.T) {
	tests := []struct {
		name     string
		input    Site
		expected Site
	}{
		{
			name: "sanitizes top-level string fields",
			input: Site{
				Name:            "  site-name  ",
				DescriptiveName: ptr("  Site Description  "),
				Type:            "  system  ",
				Description:     ptr("  A system site  "),
			},
			expected: Site{
				Name:            "site-name",
				DescriptiveName: ptr("Site Description"),
				Type:            "system",
				Description:     ptr("A system site"),
			},
		},
		{
			name: "sanitizes labels",
			input: Site{
				Name: "  site  ",
				Labels: map[string]string{
					"key1": "  value1  ",
					"key2": "  value2  ",
				},
			},
			expected: Site{
				Name: "site",
				Labels: map[string]string{
					"key1": "value1",
					"key2": "value2",
				},
			},
		},
		{
			name: "sanitizes nested structures",
			input: Site{
				Name: "  site  ",
				Location: &SiteLocation{
					Latitude:    ptrFloat(45.5),
					Longitude:   ptrFloat(-122.5),
					Description: ptr("  Portland  "),
				},
			},
			expected: Site{
				Name: "site",
				Location: &SiteLocation{
					Latitude:    ptrFloat(45.5),
					Longitude:   ptrFloat(-122.5),
					Description: ptr("Portland"),
				},
			},
		},
		{
			name: "sanitizes hosts with network interfaces",
			input: Site{
				Name: "  site  ",
				Hosts: []SiteHost{
					{
						HostID: "  host1  ",
						Labels: map[string]string{
							"label": "  value  ",
						},
						NetworkInterfaces: []SiteHostNetworkInterface{
							{
								Name:              "  eth0  ",
								HostInterfaceName: ptr("  enp0s3  "),
								Labels: map[string]string{
									"iface": "  primary  ",
								},
							},
						},
						LocalVolumes: []SiteHostLocalVolume{
							{
								Name: "  volume1  ",
								Path: "  /mnt/vol1  ",
								Size: ptr("  10Gi  "),
								Labels: map[string]string{
									"usage": "  data  ",
								},
							},
						},
					},
				},
			},
			expected: Site{
				Name: "site",
				Hosts: []SiteHost{
					{
						HostID: "host1",
						Labels: map[string]string{
							"label": "value",
						},
						NetworkInterfaces: []SiteHostNetworkInterface{
							{
								Name:              "eth0",
								HostInterfaceName: ptr("enp0s3"),
								Labels: map[string]string{
									"iface": "primary",
								},
							},
						},
						LocalVolumes: []SiteHostLocalVolume{
							{
								Name: "volume1",
								Path: "/mnt/vol1",
								Size: ptr("10Gi"),
								Labels: map[string]string{
									"usage": "data",
								},
							},
						},
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.input.Sanitize()
			if tc.input.Name != tc.expected.Name {
				t.Errorf("Name mismatch: got %q, want %q", tc.input.Name, tc.expected.Name)
			}
			if tc.input.DescriptiveName != nil && tc.expected.DescriptiveName != nil {
				if *tc.input.DescriptiveName != *tc.expected.DescriptiveName {
					t.Errorf("DescriptiveName mismatch: got %q, want %q", *tc.input.DescriptiveName, *tc.expected.DescriptiveName)
				}
			}
			if tc.input.Description != nil && tc.expected.Description != nil {
				if *tc.input.Description != *tc.expected.Description {
					t.Errorf("Description mismatch: got %q, want %q", *tc.input.Description, *tc.expected.Description)
				}
			}
		})
	}
}

// Helper functions.
func ptr(s string) *string {
	return &s
}

func ptrFloat(f float64) *float64 {
	return &f
}

func ptrInt(i int32) *int32 {
	return &i
}
