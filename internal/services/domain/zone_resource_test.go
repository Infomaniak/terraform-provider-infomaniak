package domain

import (
	"terraform-provider-infomaniak/internal/apis"
	"terraform-provider-infomaniak/internal/provider"
	"terraform-provider-infomaniak/internal/test"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestZoneResource_Import(t *testing.T) {
	resource.Test(t, resource.TestCase{
		IsUnitTest:               true,
		ProtoV6ProviderFactories: provider.ProtoV6ProviderFactoriesWithClient(apis.NewMockClient()),
		Steps: []resource.TestStep{
			{
				Config: test.MustGetTestFile("plan", "resource_zone_good.tf"),
			},
			{
				ResourceName:  "infomaniak_zone.example",
				Config:        test.MustGetTestFile("plan", "resource_zone_good.tf"),
				ImportState:   true,
				ImportStateId: "example.com",
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("infomaniak_zone.example", "fqdn", "example.com"),
					resource.TestCheckResourceAttrSet("infomaniak_zone.example", "id"),
				),
			},
		},
	})
}
