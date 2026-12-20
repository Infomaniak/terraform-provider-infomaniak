package dbaas

import (
	"terraform-provider-infomaniak/internal/utils"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
)

func getDbaasPacksDataSourceSchema() schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"type": utils.WithDescription(schema.StringAttribute{
				Required: true,
			}, "Database engine type name, available in `infomaniak_dbaas_constants` [data source](./dbaas_constants.md#read-only)."),
			"id": utils.WithDescription(schema.Int64Attribute{
				Computed: true,
			}, "Unique identifier for the package."),
			"group": utils.WithDescription(schema.StringAttribute{
				Optional: true,
			}, "Package group category (e.g., \"essential\", \"business\", \"enterprise\")."),
			"name": utils.WithDescription(schema.StringAttribute{
				Optional: true,
			}, "Package name identifier (e.g., \"essential-db-4\", \"business-db-16\")."),
			"instances": utils.WithDescription(schema.Int64Attribute{
				Optional: true,
			}, "Number of database instances included in the package."),
			"cpu": utils.WithDescription(schema.Int64Attribute{
				Optional: true,
			}, "Number of CPU cores allocated to the database instance."),
			"ram": utils.WithDescription(schema.Int64Attribute{
				Optional: true,
			}, "Amount of RAM in GB allocated to the database instance."),
			"storage": utils.WithDescription(schema.Int64Attribute{
				Optional: true,
			}, "Storage capacity in GB allocated to the database instance."),
			"rates": utils.WithDescription(schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"chf": pricingSchema("Pricing in Swiss Francs."),
					"eur": pricingSchema("Pricing in Euros."),
				},
			}, "Pricing information for the package in different currencies."),
		},
	}
}

func pricingSchema(description string) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed:            true,
		Description:         description,
		MarkdownDescription: description,
		Attributes: map[string]schema.Attribute{
			"hour_excl_tax": utils.WithDescription(schema.Float64Attribute{
				Computed: true,
			}, "Hourly price excluding tax."),
			"hour_incl_tax": utils.WithDescription(schema.Float64Attribute{
				Computed: true,
			}, "Hourly price including tax."),
		},
	}
}
