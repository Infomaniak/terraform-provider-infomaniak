package dbaas

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-infomaniak/internal/utils"
)

func getDbaasConstantsDataSourceSchema() schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"types": utils.WithDescription(schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": utils.WithDescription(schema.StringAttribute{
							Computed: true,
						}, "Database engine name."),
						"versions": utils.WithDescription(schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
						}, "Available versions for `name` Database engine."),
					},
				},
				Computed: true,
			}, "Available DBaaS types."),
			"regions": utils.WithDescription(schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
			}, "Available DBaaS regions."),
		},
	}
}
