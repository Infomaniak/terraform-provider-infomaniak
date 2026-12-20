package kaas

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-infomaniak/internal/utils"
)

func getKaasInstancePoolDataSourceSchema() schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"public_cloud_id": utils.WithDescription(schema.Int64Attribute{
				Required: true,
			}, "The id of the public cloud where KaaS is installed."),
			"public_cloud_project_id": utils.WithDescription(schema.Int64Attribute{
				Required: true,
			}, "The id of the public cloud project where KaaS is installed."),
			"kaas_id": utils.WithDescription(schema.Int64Attribute{
				Required: true,
			}, "The id of the KaaS project."),
			"id": utils.WithDescription(schema.Int64Attribute{
				Required: true,
			}, "The unique identifier for the instance pool."),
			"name": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The name of this instance pool."),
			"availability_zone": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The availability zone for the instances in the pool."),
			"flavor_name": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The flavor name of the instance in this instance pool."),
			"min_instances": utils.WithDescription(schema.Int64Attribute{
				Computed: true,
			}, "The minimum amount of instances in the instance pool."),
			"max_instances": utils.WithDescription(schema.Int64Attribute{
				Computed: true,
			}, "The maximum amount of instances in the instance pool."),
			"labels": utils.WithDescription(schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true,
			}, "Kubernetes node labels."),
		},
		MarkdownDescription: "The KaaS instance pool data source allows the user to read information about a KaaS instance pool.",
	}
}
