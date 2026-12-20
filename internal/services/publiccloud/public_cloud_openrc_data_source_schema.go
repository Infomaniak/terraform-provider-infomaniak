package publiccloud

import (
	"terraform-provider-infomaniak/internal/apis/publiccloud"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"terraform-provider-infomaniak/internal/utils"
)

func getPublicCloudOpenrcDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Reads the `openrc.sh` authentication file for a Public Cloud user.",
		Attributes: map[string]schema.Attribute{
			"public_cloud_id":         utils.WithDescription(schema.Int64Attribute{Required: true}, "Identifier of the parent Public Cloud product."),
			"public_cloud_project_id": utils.WithDescription(schema.Int64Attribute{Required: true}, "Identifier of the parent project."),
			"public_cloud_user_id":    utils.WithDescription(schema.Int64Attribute{Required: true}, "Identifier of the user."),
			"region": utils.WithDescription(schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(publiccloud.RegionPub1, publiccloud.RegionPub2),
				},
			}, "Target region (`pub1` or `pub2`). Defaults to `pub1` server-side."),
			"content": utils.WithDescription(schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
			}, "Raw content of the `openrc.sh` file."),
		},
	}
}
