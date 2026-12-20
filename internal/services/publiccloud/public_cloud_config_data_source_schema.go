package publiccloud

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"terraform-provider-infomaniak/internal/utils"
)

func getPublicCloudConfigDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Reads the Public Cloud configuration of the given account (free tier, resource level, validity window).\n\n" +
			"~> **Note:** this endpoint requires a token with account-level rights. A token only scoped to `public_cloud` " +
			"is answered `Access denied` here, even though it can read the other Public Cloud data sources.",
		Attributes: map[string]schema.Attribute{
			"account_id": utils.WithDescription(schema.Int64Attribute{
				Required: true,
			}, accountIdDescription),
			"free_tier":              utils.WithDescription(schema.Float64Attribute{Computed: true}, "Free-tier amount limit, in the account currency."),
			"free_tier_used":         utils.WithDescription(schema.Float64Attribute{Computed: true}, "Free-tier amount already consumed."),
			"account_resource_level": utils.WithDescription(schema.Int64Attribute{Computed: true}, "Resource level of the account (1–4)."),
			"project_count":          utils.WithDescription(schema.Int64Attribute{Computed: true}, "Number of projects currently owned by the account."),
			"valid_from":             utils.WithDescription(schema.Int64Attribute{Computed: true}, "Timestamp this configuration became valid. May be 0 when the API returns null."),
			"valid_to":               utils.WithDescription(schema.Int64Attribute{Computed: true}, "Timestamp this configuration expires. May be 0 when the API returns null."),
		},
	}
}
