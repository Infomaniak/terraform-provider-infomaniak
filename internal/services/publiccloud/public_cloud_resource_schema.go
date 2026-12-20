package publiccloud

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"terraform-provider-infomaniak/internal/utils"
)

// notClearableDescription documents a live-API limitation shared by the three
// writable attributes of the product.
const notClearableDescription = "The API rejects empty values and cannot clear this attribute once set: " +
	"removing it from the configuration keeps the current value."

func getPublicCloudResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Manages an Infomaniak Public Cloud product. " +
			"Public Cloud products cannot be ordered through the Infomaniak public API; this resource " +
			"can only manage products that already exist. Order the product via the Manager UI, then run " +
			"`terraform import infomaniak_public_cloud.<name> <public_cloud_id>` to bring it under Terraform. " +
			"Removing the resource only clears Terraform state — the product remains billed at Infomaniak.",
		Attributes: map[string]schema.Attribute{
			"id": utils.WithDescription(schema.Int64Attribute{
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			}, "Unique identifier of the Public Cloud product. Set during import."),
			"customer_name": utils.WithDescription(schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Validators:    []validator.String{stringvalidator.LengthBetween(2, 40)},
			}, "Customer-defined name for the Public Cloud product. Between 2 and 40 characters. "+notClearableDescription),
			"description": utils.WithDescription(schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Validators:    []validator.String{stringvalidator.LengthAtLeast(2)},
			}, "Free-form description. Minimum 2 characters. "+notClearableDescription),
			"bill_reference": utils.WithDescription(schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Validators:    []validator.String{stringvalidator.LengthAtLeast(2)},
			}, "Billing reference set on the product. Minimum 2 characters. "+notClearableDescription),
			"account_id": utils.WithDescription(schema.Int64Attribute{
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			}, "Identifier of the Infomaniak account owning the product."),
			"service_id": utils.WithDescription(schema.Int64Attribute{
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			}, "Identifier of the Infomaniak service for Public Cloud."),
			"service_name": utils.WithDescription(schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			}, "Service name."),
			"internal_name": utils.WithDescription(schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			}, "Internal Infomaniak identifier. May be empty."),
			"created_at": utils.WithDescription(schema.Int64Attribute{
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			}, "Creation timestamp (Unix seconds)."),
			"expired_at":                utils.WithDescription(schema.Int64Attribute{Computed: true}, "Expiration timestamp (Unix seconds)."),
			"is_free":                   utils.WithDescription(schema.BoolAttribute{Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}, "Is the product billed at zero (free tier)."),
			"is_zero_price":             utils.WithDescription(schema.BoolAttribute{Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}, "Is the product priced at zero."),
			"is_trial":                  utils.WithDescription(schema.BoolAttribute{Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}, "Is the product currently in trial mode."),
			"is_locked":                 utils.WithDescription(schema.BoolAttribute{Computed: true}, "Is the product locked."),
			"has_maintenance":           utils.WithDescription(schema.BoolAttribute{Computed: true}, "Is a maintenance currently active."),
			"has_operation_in_progress": utils.WithDescription(schema.BoolAttribute{Computed: true}, "Is an asynchronous operation currently running."),
		},
	}
}
