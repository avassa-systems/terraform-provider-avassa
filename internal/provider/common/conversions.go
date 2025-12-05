package common

import (
	"github.com/avassa-systems/terraform-provider-avassa/avassaapi/sdk"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func ListValueFromSystemVolumes(values []sdk.SystemVolume) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics

	if len(values) == 0 {
		return types.ListNull(SystemVolumeObjectType), diags
	}

	items := make([]attr.Value, 0, len(values))
	for _, volume := range values {
		attrs := map[string]attr.Value{
			"name": types.StringValue(volume.Name),
			"path": types.StringValue(volume.Path),
			"mode": types.StringNull(),
		}
		attrs["mode"] = types.StringPointerValue(volume.Mode)

		obj, objDiags := types.ObjectValue(SystemVolumeAttrTypes, attrs)
		diags.Append(objDiags...)
		if diags.HasError() {
			return types.ListNull(SystemVolumeObjectType), diags
		}

		items = append(items, obj)
	}

	listValue, listDiags := types.ListValue(SystemVolumeObjectType, items)
	diags.Append(listDiags...)

	return listValue, diags
}

func ListValueFromDeviceLabels(values []sdk.DeviceLabel) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics

	if len(values) == 0 {
		return types.ListNull(DeviceLabelObjectType), diags
	}

	items := make([]attr.Value, 0, len(values))
	for _, label := range values {
		attrs := map[string]attr.Value{
			"label":         types.StringValue(label.Label),
			"udev_patterns": types.ListNull(types.StringType),
		}

		if len(label.UdevPatterns) > 0 {
			patternValues := make([]attr.Value, 0, len(label.UdevPatterns))
			for _, pattern := range label.UdevPatterns {
				patternValues = append(patternValues, types.StringValue(pattern))
			}

			listValue, listDiags := types.ListValue(types.StringType, patternValues)
			diags.Append(listDiags...)
			if diags.HasError() {
				return types.ListNull(DeviceLabelObjectType), diags
			}

			attrs["udev_patterns"] = listValue
		}

		obj, objDiags := types.ObjectValue(DeviceLabelAttrTypes, attrs)
		diags.Append(objDiags...)
		if diags.HasError() {
			return types.ListNull(DeviceLabelObjectType), diags
		}

		items = append(items, obj)
	}

	listValue, listDiags := types.ListValue(DeviceLabelObjectType, items)
	diags.Append(listDiags...)

	return listValue, diags
}

func ListValueFromGPULabels(values []sdk.GPULabel) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics

	if len(values) == 0 {
		return types.ListNull(GPULabelObjectType), diags
	}

	items := make([]attr.Value, 0, len(values))
	for _, label := range values {
		attrs := map[string]attr.Value{
			"label": types.StringValue(label.Label),
			// "gpu_patterns":    types.ListNull(types.StringType),
			"all":             types.BoolPointerValue(label.All),
			"max_number_gpus": types.Int32PointerValue(label.MaxNumberGPUs),
		}

		if len(label.GPUPatterns) > 0 {
			patternValues := make([]attr.Value, 0, len(label.GPUPatterns))
			for _, pattern := range label.GPUPatterns {
				patternValues = append(patternValues, types.StringValue(pattern))
			}

			listValue, listDiags := types.ListValue(types.StringType, patternValues)
			diags.Append(listDiags...)
			if diags.HasError() {
				return types.ListNull(GPULabelObjectType), diags
			}

			attrs["gpu_patterns"] = listValue
		}

		obj, objDiags := types.ObjectValue(GPULabelAttrTypes, attrs)
		diags.Append(objDiags...)
		if diags.HasError() {
			return types.ListNull(GPULabelObjectType), diags
		}

		items = append(items, obj)
	}

	listValue, listDiags := types.ListValue(GPULabelObjectType, items)
	diags.Append(listDiags...)

	return listValue, diags
}
