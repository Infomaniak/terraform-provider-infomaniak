package utils_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"terraform-provider-infomaniak/internal/utils"
)

func validSettingDynamic(t *testing.T) types.Dynamic {
	t.Helper()

	object, diags := types.ObjectValue(map[string]attr.Type{
		"setting1": types.StringType,
	}, map[string]attr.Value{
		"setting1": types.StringValue("value1"),
	})
	require.False(t, diags.HasError())

	return types.DynamicValue(object)
}

func TestObjectStateManagerInvalidInputs(t *testing.T) {
	invalidDynamic := types.DynamicValue(types.StringValue("not-an-object"))

	testCases := map[string]struct {
		newEffective   types.Dynamic
		stateEffective types.Dynamic
		userDefined    types.Dynamic
	}{
		"stops when new effective is not an object": {
			newEffective:   invalidDynamic,
			stateEffective: validSettingDynamic(t),
			userDefined:    types.DynamicNull(),
		},
		"stops when state effective is not an object": {
			newEffective:   validSettingDynamic(t),
			stateEffective: invalidDynamic,
			userDefined:    validSettingDynamic(t),
		},
		"stops when user defined is not an object": {
			newEffective:   validSettingDynamic(t),
			stateEffective: validSettingDynamic(t),
			userDefined:    invalidDynamic,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()

			effectiveMap, localMap, diags := utils.ObjectStateManager(ctx, testCase.newEffective, testCase.stateEffective, testCase.userDefined)

			require.True(t, diags.HasError())
			assert.True(t, effectiveMap.IsNull())
			assert.True(t, localMap.IsNull())
		})
	}
}
