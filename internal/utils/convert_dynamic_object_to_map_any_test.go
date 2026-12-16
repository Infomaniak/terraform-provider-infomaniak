package utils_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"terraform-provider-infomaniak/internal/utils"
)

func TestConvertDynamicObjectToMapAny(t *testing.T) {
	object, objectDiags := types.ObjectValue(map[string]attr.Type{
		"setting1": types.StringType,
		"setting2": types.StringType,
	}, map[string]attr.Value{
		"setting1": types.StringValue("value1"),
		"setting2": types.StringValue("value2"),
	})
	require.False(t, objectDiags.HasError())

	converted, diags := utils.ConvertDynamicObjectToMapAny(types.DynamicValue(object))

	require.False(t, diags.HasError())
	assert.Equal(t, map[string]any{
		"setting1": "value1",
		"setting2": "value2",
	}, converted)
}

func TestConvertDynamicObjectToMapAnyInvalidInput(t *testing.T) {
	converted, diags := utils.ConvertDynamicObjectToMapAny(types.DynamicValue(types.StringValue("not-an-object")))

	require.True(t, diags.HasError())
	assert.Nil(t, converted)
}
