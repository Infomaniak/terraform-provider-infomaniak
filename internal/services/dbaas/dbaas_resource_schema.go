package dbaas

import (
	"terraform-provider-infomaniak/internal/dynamic"
	"terraform-provider-infomaniak/internal/utils"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/dynamicplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func getDbaasResourceSchema() schema.Schema {
	return schema.Schema{
		Version: 1,
		Attributes: map[string]schema.Attribute{
			"public_cloud_id": utils.WithDescription(schema.Int64Attribute{
				Required: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			}, "The id of the Public Cloud where DBaaS is installed."),
			"public_cloud_project_id": utils.WithDescription(schema.Int64Attribute{
				Required: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			}, "The id of the public cloud project where DBaaS is installed."),
			"id": utils.WithDescription(schema.Int64Attribute{
				Computed: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			}, "The unique identifier for the DBaaS instance."),
			"pack_name": utils.WithDescription(schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			}, "The name of the pack associated to the DBaaS project."),
			"type": utils.WithDescription(schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			}, "The type of the database associated with the DBaaS being installed."),
			"version": utils.WithDescription(schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			}, "The version of the database associated with the DBaaS being installed."),
			"name": utils.WithDescription(schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			}, "The name of the DBaaS shown on the manager."),
			"region": utils.WithDescription(schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			}, "The region where the DBaaS will reside."),
			"host": utils.WithDescription(schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			}, "The host to access this database."),
			"port": utils.WithDescription(schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			}, "The port to access this database."),
			"user": utils.WithDescription(schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			}, "The username to access this database."),
			"password": utils.WithDescription(schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			}, "The password to access this database."),
			"ca": utils.WithDescription(schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			}, "The database CA certificate."),
			"allowed_cidrs": utils.WithDescription(schema.ListAttribute{
				Required:    true,
				ElementType: types.StringType,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			}, "The list of allowed CIDRs to access the database."),
			"kube_identifier": utils.WithDescription(schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			}, "The Kubernetes identifier of the DBaaS."),
			"configuration": utils.WithDescription(schema.DynamicAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.Dynamic{
					dynamicplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Dynamic{
					dynamic.NewDynamicObjectValidator(),
				},
			}, "Specific MySQL engine parameters. For available parameters, please refer to [this documentation](https://developer.infomaniak.com/docs/api/put/1/public_clouds/%7Bpublic_cloud_id%7D/projects/%7Bpublic_cloud_project_id%7D/dbaas/%7Bdbaas_id%7D/configurations). It needs to have at least one element."),
			"effective_configuration": utils.WithDescription(schema.DynamicAttribute{
				Computed: true,
			}, "Specific MySQL engine parameters on the API side, this is to account for defaulted values."),
		},
		MarkdownDescription: "The DBaaS resource allows the user to manage a DBaaS project.",
	}
}
