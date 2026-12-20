package publiccloud

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
)

const inviteReplaceDescription = "Forces replacement when the creation mode recorded in state changes. " +
	"An imported resource has no recorded creation mode, so setting `invite` on it is not a replacement."

// inviteRequiresReplace forces replacement when `invite` changes, except when
// state holds no value for it. `invite` only selects the creation endpoint and
// is never returned by the API, so it is null after `terraform import`: without
// this guard the attribute default alone would plan the destruction of the
// freshly imported resource.
func inviteRequiresReplace() planmodifier.Bool {
	return boolplanmodifier.RequiresReplaceIf(
		func(_ context.Context, req planmodifier.BoolRequest, resp *boolplanmodifier.RequiresReplaceIfFuncResponse) {
			resp.RequiresReplace = !req.StateValue.IsNull()
		},
		inviteReplaceDescription,
		inviteReplaceDescription,
	)
}
