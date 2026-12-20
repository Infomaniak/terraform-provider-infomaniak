package publiccloud

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"terraform-provider-infomaniak/internal/utils"
)

func getPublicCloudProjectDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Reads a Public Cloud project by id.",
		Attributes: map[string]schema.Attribute{
			"public_cloud_id":  utils.WithDescription(schema.Int64Attribute{Required: true}, "Identifier of the parent Public Cloud product."),
			"id":               utils.WithDescription(schema.Int64Attribute{Required: true}, "Identifier of the project."),
			"name":             utils.WithDescription(schema.StringAttribute{Computed: true}, "Project name."),
			"open_stack_name":  utils.WithDescription(schema.StringAttribute{Computed: true}, "Underlying OpenStack tenant name."),
			"status":           utils.WithDescription(schema.StringAttribute{Computed: true}, "Lifecycle status (`creating`, `ok`, `error`, …)."),
			"price":            utils.WithDescription(schema.Float64Attribute{Computed: true}, "Current cumulative cost of the project."),
			"resource_level":   utils.WithDescription(schema.Int64Attribute{Computed: true}, "Resource-level limit of the project."),
			"user_count":       utils.WithDescription(schema.Int64Attribute{Computed: true}, "Total number of users in the project."),
			"created_at":       utils.WithDescription(schema.Int64Attribute{Computed: true}, "Creation timestamp (Unix seconds)."),
			"updated_at":       utils.WithDescription(schema.Int64Attribute{Computed: true}, "Last update timestamp (Unix seconds)."),
			"billing_start_at": utils.WithDescription(schema.Int64Attribute{Computed: true}, "Start of the current billing window."),
			"billing_end_at":   utils.WithDescription(schema.Int64Attribute{Computed: true}, "End of the current billing window."),
			"price_updated_at": utils.WithDescription(schema.Int64Attribute{Computed: true}, "Last time the price was recomputed."),
		},
	}
}
