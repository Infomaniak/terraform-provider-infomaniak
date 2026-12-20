package utils_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"terraform-provider-infomaniak/internal/utils"
)

func dynamicFromMap(t *testing.T, attrs map[string]attr.Value) types.Dynamic {
	t.Helper()

	ctx := context.Background()
	attrTypes := make(map[string]attr.Type, len(attrs))
	for name, value := range attrs {
		attrTypes[name] = value.Type(ctx)
	}

	object, diags := types.ObjectValue(attrTypes, attrs)
	require.False(t, diags.HasError())

	return types.DynamicValue(object)
}

func objectAttributes(t *testing.T, dynamic types.Dynamic) map[string]attr.Value {
	t.Helper()

	object, ok := dynamic.UnderlyingValue().(basetypes.ObjectValue)
	require.True(t, ok)

	return object.Attributes()
}

func TestObjectStateManagerNullInputs(t *testing.T) {
	ctx := context.Background()

	effectiveMap, localMap, diags := utils.ObjectStateManager(ctx, types.DynamicNull(), types.DynamicNull(), types.DynamicNull())

	require.False(t, diags.HasError())
	assert.True(t, effectiveMap.IsNull())
	assert.True(t, localMap.IsNull())
}

func TestObjectStateManager(t *testing.T) {
	testCases := map[string]struct {
		newEffective      map[string]attr.Value
		stateEffective    map[string]attr.Value
		userDefined       map[string]attr.Value
		expectedLocal     map[string]attr.Value
		expectedEffective map[string]attr.Value
	}{
		"preserves user defined settings that match API values": {
			newEffective: map[string]attr.Value{
				"setting1": types.StringValue("value1"),
				"setting2": types.StringValue("value2"),
			},
			stateEffective: map[string]attr.Value{
				"setting1": types.StringValue("value1"),
				"setting2": types.StringValue("value2"),
			},
			userDefined: map[string]attr.Value{
				"setting1": types.StringValue("value1"),
				"setting2": types.StringValue("value2"),
			},
			expectedLocal: map[string]attr.Value{
				"setting1": types.StringValue("value1"),
				"setting2": types.StringValue("value2"),
			},
			expectedEffective: map[string]attr.Value{
				"setting1": types.StringValue("value1"),
				"setting2": types.StringValue("value2"),
			},
		},
		"updates user defined settings with new API values": {
			newEffective: map[string]attr.Value{
				"setting1": types.StringValue("new_value1"),
				"setting2": types.StringValue("value2"),
			},
			stateEffective: map[string]attr.Value{
				"setting1": types.StringValue("old_value1"),
				"setting2": types.StringValue("value2"),
			},
			userDefined: map[string]attr.Value{
				"setting1": types.StringValue("old_value1"),
				"setting2": types.StringValue("value2"),
			},
			expectedLocal: map[string]attr.Value{
				"setting1": types.StringValue("new_value1"),
				"setting2": types.StringValue("value2"),
			},
			expectedEffective: map[string]attr.Value{
				"setting1": types.StringValue("new_value1"),
				"setting2": types.StringValue("value2"),
			},
		},
		"preserves API values for non-user managed settings": {
			newEffective: map[string]attr.Value{
				"setting1": types.StringValue("value1"),
				"setting2": types.StringValue("value2"),
				"setting3": types.StringValue("value3"),
			},
			stateEffective: map[string]attr.Value{
				"setting1": types.StringValue("value1"),
				"setting2": types.StringValue("value2"),
				"setting3": types.StringValue("value3"),
			},
			userDefined: map[string]attr.Value{
				"setting1": types.StringValue("value1"),
			},
			expectedLocal: map[string]attr.Value{
				"setting1": types.StringValue("value1"),
			},
			expectedEffective: map[string]attr.Value{
				"setting1": types.StringValue("value1"),
				"setting2": types.StringValue("value2"),
				"setting3": types.StringValue("value3"),
			},
		},
		"includes new user settings in the result": {
			newEffective: map[string]attr.Value{
				"setting1": types.StringValue("value1"),
				"setting2": types.StringValue("value2"),
			},
			stateEffective: map[string]attr.Value{
				"setting1": types.StringValue("value1"),
				"setting2": types.StringValue("value2"),
			},
			userDefined: map[string]attr.Value{
				"setting1": types.StringValue("value1"),
				"setting2": types.StringValue("value2"),
				"setting3": types.StringValue("user_value3"),
			},
			expectedLocal: map[string]attr.Value{
				"setting1": types.StringValue("value1"),
				"setting2": types.StringValue("value2"),
				"setting3": types.StringValue("user_value3"),
			},
			expectedEffective: map[string]attr.Value{
				"setting1": types.StringValue("value1"),
				"setting2": types.StringValue("value2"),
			},
		},
		"updates both local and effective maps when the API changed the value outside Terraform": {
			newEffective: map[string]attr.Value{
				"setting1": types.StringValue("api_changed_value"),
				"setting2": types.StringValue("value2"),
			},
			stateEffective: map[string]attr.Value{
				"setting1": types.StringValue("terraform_value"),
				"setting2": types.StringValue("value2"),
			},
			userDefined: map[string]attr.Value{
				"setting2": types.StringValue("value2"),
			},
			expectedLocal: map[string]attr.Value{
				"setting1": types.StringValue("api_changed_value"),
				"setting2": types.StringValue("value2"),
			},
			expectedEffective: map[string]attr.Value{
				"setting1": types.StringValue("api_changed_value"),
				"setting2": types.StringValue("value2"),
			},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()

			effectiveMap, localMap, diags := utils.ObjectStateManager(
				ctx,
				dynamicFromMap(t, testCase.newEffective),
				dynamicFromMap(t, testCase.stateEffective),
				dynamicFromMap(t, testCase.userDefined),
			)

			require.False(t, diags.HasError())
			assert.Equal(t, testCase.expectedLocal, objectAttributes(t, localMap))
			assert.Equal(t, testCase.expectedEffective, objectAttributes(t, effectiveMap))
		})
	}
}
