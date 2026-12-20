package publiccloud

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"terraform-provider-infomaniak/internal/utils"
)

func getPublicCloudUserDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Reads a Public Cloud user (OpenStack identity) by id.",
		Attributes: map[string]schema.Attribute{
			"public_cloud_id":         utils.WithDescription(schema.Int64Attribute{Required: true}, "Identifier of the parent Public Cloud product."),
			"public_cloud_project_id": utils.WithDescription(schema.Int64Attribute{Required: true}, "Identifier of the parent project."),
			"id":                      utils.WithDescription(schema.Int64Attribute{Required: true}, "Identifier of the user."),
			"open_stack_name":         utils.WithDescription(schema.StringAttribute{Computed: true}, "Underlying OpenStack user name."),
			"description":             utils.WithDescription(schema.StringAttribute{Computed: true}, "Free-form description."),
			"status":                  utils.WithDescription(schema.StringAttribute{Computed: true}, "Lifecycle status."),
			"created_at":              utils.WithDescription(schema.Int64Attribute{Computed: true}, "Creation timestamp (Unix seconds)."),
			"updated_at":              utils.WithDescription(schema.Int64Attribute{Computed: true}, "Last update timestamp (Unix seconds)."),
		},
	}
}
