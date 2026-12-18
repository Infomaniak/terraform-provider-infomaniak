package dbaas

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-infomaniak/internal/utils"
)

func getDbaasDataSourceSchema() schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"public_cloud_id": utils.WithDescription(schema.Int64Attribute{
				Required: true,
			}, "The id of the public cloud where DBaaS is installed."),
			"public_cloud_project_id": utils.WithDescription(schema.Int64Attribute{
				Required: true,
			}, "The id of the public cloud project where DBaaS is installed."),
			"id": utils.WithDescription(schema.Int64Attribute{
				Required: true,
			}, "The id of the DBaaS project."),
			"name": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The name of the DBaaS shown on the manager."),
			"pack_name": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The name of the pack associated to the DBaaS project."),
			"region": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The region where the DBaaS project resides."),
			"type": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The type of the database associated with the DBaaS project."),
			"version": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The version of the database associated with the DBaaS project."),
			"host": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The host to access this database."),
			"port": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The port to access this database."),
			"user": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The username to access this database."),
			"ca": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The database CA certificate."),
			"allowed_cidrs": utils.WithDescription(schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
			}, "The list of allowed CIDRs to access the database."),
			"kube_identifier": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The Kubernetes identifier of the DBaaS."),
			"effective_configuration": utils.WithDescription(schema.DynamicAttribute{
				Computed: true,
			}, "Specific MySQL engine parameters on the API side, this is to account for defaulted values."),
		},
		MarkdownDescription: "The DBaaS data source allows the user to read information about a DBaaS project.",
	}
}
