package publiccloud

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"terraform-provider-infomaniak/internal/utils"
)

func getPublicCloudProjectResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Manages a Public Cloud project (OpenStack tenant). Creating a project also " +
			"bootstraps an admin user: either directly with `user_password` (and optional `user_email`), or " +
			"by setting `invite = true` and providing `user_email` so Infomaniak sends an invitation email.",
		Attributes: map[string]schema.Attribute{
			"public_cloud_id": utils.WithDescription(schema.Int64Attribute{
				Required:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			}, "Identifier of the parent Public Cloud product. Forces replacement on change."),
			"id": utils.WithDescription(schema.Int64Attribute{
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			}, "Identifier of the project."),
			"name": utils.WithDescription(schema.StringAttribute{
				Required:   true,
				Validators: []validator.String{stringvalidator.LengthAtMost(250)},
			}, "Project name. Max 250 characters."),
			"invite": utils.WithDescription(schema.BoolAttribute{
				Optional:      true,
				Computed:      true,
				Default:       booldefault.StaticBool(false),
				PlanModifiers: []planmodifier.Bool{inviteRequiresReplace()},
			}, "If `true`, the bootstrap user is created via invitation email instead of "+
				"direct password creation. Forces replacement on change, except on an imported resource where the "+
				"creation mode is unknown."),
			"user_email": utils.WithDescription(schema.StringAttribute{
				Optional:      true,
				Sensitive:     true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			}, "Email address of the bootstrap admin user. Required when creating with `invite = true`. Only used at creation: leave it unset on an imported project. Forces replacement."),
			"user_password": utils.WithDescription(schema.StringAttribute{
				Optional:      true,
				Sensitive:     true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			}, "Initial password for the bootstrap admin user. Required when creating with `invite = false`. "+
				"Only used at creation: leave it unset on an imported project. Stored in Terraform state (sensitive). Forces replacement."),
			"user_description": utils.WithDescription(schema.StringAttribute{
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					stringvalidator.LengthAtMost(250),
					stringvalidator.RegexMatches(descriptionPattern,
						"must contain only letters, numbers, spaces, hyphens, underscores and periods"),
				},
			}, "Description applied to the bootstrap admin user. The API rejects values containing "+
				"characters outside `[A-Za-z0-9 -_.]` and longer than 250 characters. Forces replacement."),
			"open_stack_name":  utils.WithDescription(schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}, "Underlying OpenStack tenant name."),
			"status":           utils.WithDescription(schema.StringAttribute{Computed: true}, "Lifecycle status of the project."),
			"price":            utils.WithDescription(schema.Float64Attribute{Computed: true}, "Current cumulative cost."),
			"resource_level":   utils.WithDescription(schema.Int64Attribute{Computed: true}, "Resource-level limit."),
			"user_count":       utils.WithDescription(schema.Int64Attribute{Computed: true}, "Total number of users."),
			"created_at":       utils.WithDescription(schema.Int64Attribute{Computed: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}}, "Creation timestamp (Unix seconds)."),
			"updated_at":       utils.WithDescription(schema.Int64Attribute{Computed: true}, "Last update timestamp (Unix seconds)."),
			"billing_start_at": utils.WithDescription(schema.Int64Attribute{Computed: true}, "Start of the current billing window."),
			"billing_end_at":   utils.WithDescription(schema.Int64Attribute{Computed: true}, "End of the current billing window."),
			"price_updated_at": utils.WithDescription(schema.Int64Attribute{Computed: true}, "Last time the price was recomputed."),
		},
	}
}
