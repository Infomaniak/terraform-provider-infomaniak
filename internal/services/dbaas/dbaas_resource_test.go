package dbaas

import (
	"fmt"
	"terraform-provider-infomaniak/internal/apis"
	"terraform-provider-infomaniak/internal/apis/dbaas"
	"terraform-provider-infomaniak/internal/provider"
	"terraform-provider-infomaniak/internal/test"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"
)

func TestDbaasResource_Import(t *testing.T) {
	client := apis.NewMockClient()

	createInfos, err := client.DBaas.CreateDBaaS(&dbaas.DBaaS{
		Project: dbaas.DBaaSProject{
			PublicCloudId: 41,
			ProjectId:     50,
		},
		Region:  "dc4-a",
		Version: "8.0",
		Type:    "mysql",
		Name:    "test",
		PackId:  1,
	})
	require.NoError(t, err)

	resource.Test(t, resource.TestCase{
		IsUnitTest:               true,
		ProtoV6ProviderFactories: provider.ProtoV6ProviderFactoriesWithClient(client),
		Steps: []resource.TestStep{
			{
				ResourceName:  "infomaniak_dbaas.db",
				Config:        test.MustGetTestFile("plan", "resource_dbaas_test_no_changes.tf"),
				ImportState:   true,
				ImportStateId: fmt.Sprintf("41,50,%d", createInfos.Id),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("infomaniak_dbaas.db", "id", fmt.Sprint(createInfos.Id)),
					resource.TestCheckResourceAttr("infomaniak_dbaas.db", "public_cloud_id", "41"),
					resource.TestCheckResourceAttr("infomaniak_dbaas.db", "public_cloud_project_id", "50"),
					resource.TestCheckResourceAttr("infomaniak_dbaas.db", "host", "localhost"),
					resource.TestCheckResourceAttr("infomaniak_dbaas.db", "user", "root"),
					resource.TestCheckResourceAttrSet("infomaniak_dbaas.db", "password"),
					resource.TestCheckResourceAttrSet("infomaniak_dbaas.db", "ca"),
				),
			},
		},
	})
}
