package common

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Note: the attribute maps are shared across multiple resources. Treat them as read-only.
var (
	SystemVolumeAttrTypes = map[string]attr.Type{
		"name": types.StringType,
		"path": types.StringType,
		"mode": types.StringType,
	}

	DeviceLabelAttrTypes = map[string]attr.Type{
		"label":         types.StringType,
		"udev_patterns": types.ListType{ElemType: types.StringType},
	}

	GPULabelAttrTypes = map[string]attr.Type{
		"label":           types.StringType,
		"max_number_gpus": types.Int32Type,
		"all":             types.BoolType,
		"gpu_patterns":    types.ListType{ElemType: types.StringType},
	}

	SystemVolumeObjectType = types.ObjectType{AttrTypes: SystemVolumeAttrTypes}
	DeviceLabelObjectType  = types.ObjectType{AttrTypes: DeviceLabelAttrTypes}
	GPULabelObjectType     = types.ObjectType{AttrTypes: GPULabelAttrTypes}
)
