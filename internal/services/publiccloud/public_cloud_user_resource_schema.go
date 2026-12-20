package publiccloud

import (
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"terraform-provider-infomaniak/internal/utils"
)

// descriptionPattern matches the live-API constraint observed on user
// description fields: letters, digits, spaces, hyphens, underscores, periods.
// The OpenAPI spec doesn't document this; we mirror the live error message.
var descriptionPattern = regexp.MustCompile(`^[A-Za-z0-9 \-_.]+$`)

func getPublicCloudUserResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Manages an OpenStack user inside a Public Cloud project. Two creation modes are " +
			"supported: direct (`invite = false`, `password` required) and invitation (`invite = true`, " +
			"`email` required). After creation, `email`, `password` and `description` are independently " +
			"PATCH-able. Sensitive fields are stored in state (the API never returns them, so drift detection " +
			"on those values is not possible).",
		Attributes: map[string]schema.Attribute{
			"public_cloud_id": utils.WithDescription(schema.Int64Attribute{
				Required:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			}, "Identifier of the parent Public Cloud product. Forces replacement on change."),
			"public_cloud_project_id": utils.WithDescription(schema.Int64Attribute{
				Required:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			}, "Identifier of the parent project. Forces replacement on change."),
			"id": utils.WithDescription(schema.Int64Attribute{
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			}, "Identifier of the user."),
			"description": utils.WithDescription(schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Validators: []validator.String{
					stringvalidator.LengthAtMost(250),
					stringvalidator.RegexMatches(descriptionPattern,
						"must contain only letters, numbers, spaces, hyphens, underscores and periods"),
				},
			}, "Free-form description. The API rejects values containing characters "+
				"outside `[A-Za-z0-9 -_.]` and longer than 250 characters."),
			"invite": utils.WithDescription(schema.BoolAttribute{
				Optional:      true,
				Computed:      true,
				Default:       booldefault.StaticBool(false),
				PlanModifiers: []planmodifier.Bool{inviteRequiresReplace()},
			}, "If `true`, the user is created via invitation email instead of direct password "+
				"creation. Forces replacement on change, except on an imported resource where the "+
				"creation mode is unknown."),
			"email": utils.WithDescription(schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
			}, "Email address. Required when creating with `invite = true`. PATCH-able after creation."),
			"password": utils.WithDescription(schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
			}, "Password. Required when creating with `invite = false`; optional on an imported user. PATCH-able after creation. Stored in state."),
			"open_stack_name": utils.WithDescription(schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			}, "Underlying OpenStack user name."),
			"status":     utils.WithDescription(schema.StringAttribute{Computed: true}, "Lifecycle status of the user."),
			"created_at": utils.WithDescription(schema.Int64Attribute{Computed: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}}, "Creation timestamp (Unix seconds)."),
			"updated_at": utils.WithDescription(schema.Int64Attribute{Computed: true}, "Last update timestamp (Unix seconds)."),
		},
	}
}
