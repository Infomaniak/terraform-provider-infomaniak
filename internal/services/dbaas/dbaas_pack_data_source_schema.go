package dbaas

import "github.com/hashicorp/terraform-plugin-framework/datasource/schema"

func getDbaasPacksDataSourceSchema() schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Database engine type name, available in `infomaniak_dbaas_constants` [data source](./dbaas_constants.md#read-only).",
			},
			"id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Unique identifier for the package.",
			},
			"group": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Package group category (e.g., \"essential\", \"business\", \"enterprise\").",
			},
			"name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Package name identifier (e.g., \"essential-db-4\", \"business-db-16\").",
			},
			"instances": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Number of database instances included in the package.",
			},
			"cpu": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Number of CPU cores allocated to the database instance.",
			},
			"ram": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Amount of RAM in GB allocated to the database instance.",
			},
			"storage": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Storage capacity in GB allocated to the database instance.",
			},
			"rates": schema.SingleNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Pricing information for the package in different currencies.",
				Attributes: map[string]schema.Attribute{
					"chf": pricingSchema("Pricing in Swiss Francs."),
					"eur": pricingSchema("Pricing in Euros."),
				},
			},
		},
	}
}

func pricingSchema(description string) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed:            true,
		MarkdownDescription: description,
		Attributes: map[string]schema.Attribute{
			"hour_excl_tax": schema.Float64Attribute{
				Computed:            true,
				MarkdownDescription: "Hourly price excluding tax.",
			},
			"hour_incl_tax": schema.Float64Attribute{
				Computed:            true,
				MarkdownDescription: "Hourly price including tax.",
			},
		},
	}
}
