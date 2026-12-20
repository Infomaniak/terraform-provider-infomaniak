package publiccloud

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"terraform-provider-infomaniak/internal/utils"
)

// accountIdDescription is shared by the account-scoped data sources. The
// discovery recipe itself lives once, in the infomaniak_public_clouds data
// source description.
const accountIdDescription = "Infomaniak account identifier. See the `infomaniak_public_clouds` data source for how to find it."

func getPublicCloudsDataSourceSchema() schema.Schema {
	itemAttrs := map[string]schema.Attribute{
		"id":                        utils.WithDescription(schema.Int64Attribute{Computed: true}, "Public Cloud product identifier."),
		"account_id":                utils.WithDescription(schema.Int64Attribute{Computed: true}, "Account identifier."),
		"service_id":                utils.WithDescription(schema.Int64Attribute{Computed: true}, "Service identifier."),
		"service_name":              utils.WithDescription(schema.StringAttribute{Computed: true}, "Service name."),
		"customer_name":             utils.WithDescription(schema.StringAttribute{Computed: true}, "Customer-defined name."),
		"internal_name":             utils.WithDescription(schema.StringAttribute{Computed: true}, "Internal Infomaniak identifier."),
		"description":               utils.WithDescription(schema.StringAttribute{Computed: true}, "Free-form description."),
		"bill_reference":            utils.WithDescription(schema.StringAttribute{Computed: true}, "Billing reference."),
		"created_at":                utils.WithDescription(schema.Int64Attribute{Computed: true}, "Creation timestamp (Unix seconds)."),
		"expired_at":                utils.WithDescription(schema.Int64Attribute{Computed: true}, "Expiration timestamp (Unix seconds)."),
		"is_free":                   utils.WithDescription(schema.BoolAttribute{Computed: true}, "Free tier flag."),
		"is_zero_price":             utils.WithDescription(schema.BoolAttribute{Computed: true}, "Zero price flag."),
		"is_trial":                  utils.WithDescription(schema.BoolAttribute{Computed: true}, "Trial flag."),
		"is_locked":                 utils.WithDescription(schema.BoolAttribute{Computed: true}, "Locked flag."),
		"has_maintenance":           utils.WithDescription(schema.BoolAttribute{Computed: true}, "Maintenance flag."),
		"has_operation_in_progress": utils.WithDescription(schema.BoolAttribute{Computed: true}, "Operation-in-progress flag."),
	}

	return schema.Schema{
		MarkdownDescription: "Lists all Public Cloud products owned by the given account.\n\n" +
			"The account identifier can be read from the profile endpoint: " +
			"`curl -s -H \"Authorization: Bearer $INFOMANIAK_TOKEN\" https://api.infomaniak.com/2/profile | jq '.data.preferences.account.current_account_id'`.",
		Attributes: map[string]schema.Attribute{
			"account_id": utils.WithDescription(schema.Int64Attribute{
				Required: true,
			}, accountIdDescription),
			"public_clouds": utils.WithDescription(schema.ListNestedAttribute{
				Computed:     true,
				NestedObject: schema.NestedAttributeObject{Attributes: itemAttrs},
			}, "List of Public Cloud products."),
		},
	}
}
