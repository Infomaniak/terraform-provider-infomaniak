package domain

import (
	"fmt"
	"terraform-provider-infomaniak/internal/apis"
	"terraform-provider-infomaniak/internal/provider"
	"terraform-provider-infomaniak/internal/test"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestRecordResource_Import(t *testing.T) {
	resource.Test(t, resource.TestCase{
		IsUnitTest:               true,
		ProtoV6ProviderFactories: provider.ProtoV6ProviderFactoriesWithClient(apis.NewMockClient()),
		Steps: []resource.TestStep{
			{
				Config: test.MustGetTestFile("plan", "resource_record_good.tf"),
			},
			{
				ResourceName: "infomaniak_record.record",
				Config:       test.MustGetTestFile("plan", "resource_record_good.tf"),
				ImportState:  true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources["infomaniak_record.record"]
					if !ok {
						return "", fmt.Errorf("record not found in state")
					}

					return fmt.Sprintf("%s,%s", rs.Primary.Attributes["zone_fqdn"], rs.Primary.ID), nil
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("infomaniak_record.record", "zone_fqdn", "example.com"),
					resource.TestCheckResourceAttr("infomaniak_record.record", "source", "www"),
					resource.TestCheckResourceAttr("infomaniak_record.record", "type", "A"),
					resource.TestCheckResourceAttr("infomaniak_record.record", "target", "1.2.3.4"),
					resource.TestCheckResourceAttr("infomaniak_record.record", "ttl", "300"),
				),
			},
		},
	})
}
