package publiccloud

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"terraform-provider-infomaniak/internal/utils"
)

func getPublicCloudDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Reads an Infomaniak Public Cloud product by id.",
		Attributes: map[string]schema.Attribute{
			"id": utils.WithDescription(schema.Int64Attribute{
				Required: true,
			}, "Unique identifier of the Public Cloud product."),
			"account_id":                utils.WithDescription(schema.Int64Attribute{Computed: true}, "Identifier of the Infomaniak account owning the product."),
			"service_id":                utils.WithDescription(schema.Int64Attribute{Computed: true}, "Identifier of the service (140 for Public Cloud)."),
			"service_name":              utils.WithDescription(schema.StringAttribute{Computed: true}, "Service name."),
			"customer_name":             utils.WithDescription(schema.StringAttribute{Computed: true}, "Customer-defined name for the Public Cloud product."),
			"internal_name":             utils.WithDescription(schema.StringAttribute{Computed: true}, "Internal Infomaniak identifier (PC-...)."),
			"description":               utils.WithDescription(schema.StringAttribute{Computed: true}, "Free-form description."),
			"bill_reference":            utils.WithDescription(schema.StringAttribute{Computed: true}, "Billing reference set on the product."),
			"created_at":                utils.WithDescription(schema.Int64Attribute{Computed: true}, "Creation timestamp (Unix seconds)."),
			"expired_at":                utils.WithDescription(schema.Int64Attribute{Computed: true}, "Expiration timestamp (Unix seconds)."),
			"is_free":                   utils.WithDescription(schema.BoolAttribute{Computed: true}, "Is the product billed at zero (free tier)."),
			"is_zero_price":             utils.WithDescription(schema.BoolAttribute{Computed: true}, "Is the product priced at zero."),
			"is_trial":                  utils.WithDescription(schema.BoolAttribute{Computed: true}, "Is the product currently in trial mode."),
			"is_locked":                 utils.WithDescription(schema.BoolAttribute{Computed: true}, "Is the product locked."),
			"has_maintenance":           utils.WithDescription(schema.BoolAttribute{Computed: true}, "Is a maintenance currently active."),
			"has_operation_in_progress": utils.WithDescription(schema.BoolAttribute{Computed: true}, "Is an asynchronous operation currently running."),
		},
	}
}
