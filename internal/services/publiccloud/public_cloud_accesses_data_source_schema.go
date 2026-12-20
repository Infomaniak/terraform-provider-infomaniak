package publiccloud

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"terraform-provider-infomaniak/internal/utils"
)

func getPublicCloudAccessesDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Reports the maintenance status of the Public Cloud API surface for the given account. " +
			"Despite the endpoint name, it does not list region accesses.",
		Attributes: map[string]schema.Attribute{
			"account_id": utils.WithDescription(schema.Int64Attribute{
				Required: true,
			}, accountIdDescription),
			"is_maintenance_ongoing": utils.WithDescription(schema.BoolAttribute{
				Computed: true,
			}, "True when a Public Cloud maintenance window is currently active for this account."),
		},
	}
}
