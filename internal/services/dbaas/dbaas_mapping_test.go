package dbaas

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"

	"terraform-provider-infomaniak/internal/apis/dbaas"
)

func TestDbaasToApi(t *testing.T) {
	testCases := map[string]struct {
		model    DBaasModel
		packId   int64
		expected *dbaas.DBaaS
	}{
		"full model": {
			model: DBaasModel{
				PublicCloudId:        types.Int64Value(41),
				PublicCloudProjectId: types.Int64Value(50),
				Name:                 types.StringValue("test"),
				Region:               types.StringValue("dc1"),
				Type:                 types.StringValue("mysql"),
				Version:              types.StringValue("8.0"),
			},
			packId: 7,
			expected: &dbaas.DBaaS{
				Project: dbaas.DBaaSProject{PublicCloudId: 41, ProjectId: 50},
				Name:    "test",
				Region:  "dc1",
				Type:    "mysql",
				Version: "8.0",
				PackId:  7,
			},
		},
		"null and unknown values become zero values": {
			model: DBaasModel{
				PublicCloudId:        types.Int64Null(),
				PublicCloudProjectId: types.Int64Unknown(),
				Name:                 types.StringNull(),
				Region:               types.StringUnknown(),
				Type:                 types.StringNull(),
				Version:              types.StringUnknown(),
			},
			expected: &dbaas.DBaaS{},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			got := dbaasToApi(tc.model, tc.packId)

			assert.Equal(t, tc.expected, got)
		})
	}
}

func TestDbaasFromApi(t *testing.T) {
	testCases := map[string]struct {
		object   *dbaas.DBaaS
		current  DBaasModel
		expected DBaasModel
	}{
		"api fields override the model, caller-owned fields carry over": {
			object: &dbaas.DBaaS{
				Id:                   3,
				Name:                 "renamed",
				Region:               "dc5",
				Type:                 "pgsql",
				Version:              "16",
				KubernetesIdentifier: "kube-1",
				Pack:                 &dbaas.DBaaSPack{Id: 7, Name: "standard"},
				Connection: &dbaas.DBaaSConnectionInfo{
					Host:     "host",
					Port:     "5432",
					User:     "admin",
					Ca:       "ca",
					Password: "api-password",
				},
			},
			current: DBaasModel{
				PublicCloudId:          types.Int64Value(41),
				PublicCloudProjectId:   types.Int64Value(50),
				Id:                     types.Int64Value(2),
				KubernetesIdentifier:   types.StringValue("old-kube"),
				Name:                   types.StringValue("old"),
				PackName:               types.StringValue("starter"),
				Region:                 types.StringValue("dc1"),
				Type:                   types.StringValue("mysql"),
				Version:                types.StringValue("8.0"),
				Host:                   types.StringValue("old-host"),
				Port:                   types.StringValue("3306"),
				User:                   types.StringValue("old-admin"),
				Password:               types.StringValue("keep"),
				Ca:                     types.StringValue("old-ca"),
				AllowedCIDRs:           types.ListNull(types.StringType),
				Configuration:          types.DynamicNull(),
				EffectiveConfiguration: types.DynamicNull(),
			},
			expected: DBaasModel{
				PublicCloudId:          types.Int64Value(41),
				PublicCloudProjectId:   types.Int64Value(50),
				Id:                     types.Int64Value(3),
				KubernetesIdentifier:   types.StringValue("kube-1"),
				Name:                   types.StringValue("renamed"),
				PackName:               types.StringValue("standard"),
				Region:                 types.StringValue("dc5"),
				Type:                   types.StringValue("pgsql"),
				Version:                types.StringValue("16"),
				Host:                   types.StringValue("host"),
				Port:                   types.StringValue("5432"),
				User:                   types.StringValue("admin"),
				Password:               types.StringValue("keep"),
				Ca:                     types.StringValue("ca"),
				AllowedCIDRs:           types.ListNull(types.StringType),
				Configuration:          types.DynamicNull(),
				EffectiveConfiguration: types.DynamicNull(),
			},
		},
		"null connection keeps the connection fields and the password": {
			object: &dbaas.DBaaS{
				Id:                   3,
				Name:                 "renamed",
				Region:               "dc5",
				Type:                 "mysql",
				Version:              "8.0",
				KubernetesIdentifier: "kube-1",
				Pack:                 &dbaas.DBaaSPack{Id: 7, Name: "standard"},
			},
			current: DBaasModel{
				PublicCloudId:          types.Int64Value(41),
				PublicCloudProjectId:   types.Int64Value(50),
				Id:                     types.Int64Value(2),
				KubernetesIdentifier:   types.StringValue("old-kube"),
				Name:                   types.StringValue("old"),
				PackName:               types.StringValue("starter"),
				Region:                 types.StringValue("dc1"),
				Type:                   types.StringValue("mysql"),
				Version:                types.StringValue("8.0"),
				Host:                   types.StringNull(),
				Port:                   types.StringNull(),
				User:                   types.StringNull(),
				Password:               types.StringNull(),
				Ca:                     types.StringNull(),
				AllowedCIDRs:           types.ListNull(types.StringType),
				Configuration:          types.DynamicNull(),
				EffectiveConfiguration: types.DynamicNull(),
			},
			expected: DBaasModel{
				PublicCloudId:          types.Int64Value(41),
				PublicCloudProjectId:   types.Int64Value(50),
				Id:                     types.Int64Value(3),
				KubernetesIdentifier:   types.StringValue("kube-1"),
				Name:                   types.StringValue("renamed"),
				PackName:               types.StringValue("standard"),
				Region:                 types.StringValue("dc5"),
				Type:                   types.StringValue("mysql"),
				Version:                types.StringValue("8.0"),
				Host:                   types.StringNull(),
				Port:                   types.StringNull(),
				User:                   types.StringNull(),
				Password:               types.StringNull(),
				Ca:                     types.StringNull(),
				AllowedCIDRs:           types.ListNull(types.StringType),
				Configuration:          types.DynamicNull(),
				EffectiveConfiguration: types.DynamicNull(),
			},
		},
		"password is taken while the model holds none": {
			object: &dbaas.DBaaS{
				Id:   3,
				Pack: &dbaas.DBaaSPack{Id: 7, Name: "standard"},
				Connection: &dbaas.DBaaSConnectionInfo{
					Host:     "host",
					Port:     "5432",
					User:     "admin",
					Ca:       "ca",
					Password: "api-password",
				},
			},
			current: DBaasModel{
				Password: types.StringNull(),
			},
			expected: DBaasModel{
				Id:                   types.Int64Value(3),
				PackName:             types.StringValue("standard"),
				Host:                 types.StringValue("host"),
				Port:                 types.StringValue("5432"),
				User:                 types.StringValue("admin"),
				Ca:                   types.StringValue("ca"),
				Password:             types.StringValue("api-password"),
				KubernetesIdentifier: types.StringValue(""),
				Region:               types.StringValue(""),
				Type:                 types.StringValue(""),
				Version:              types.StringValue(""),
				Name:                 types.StringValue(""),
			},
		},
		"unknown password is replaced": {
			object: &dbaas.DBaaS{
				Id:   3,
				Pack: &dbaas.DBaaSPack{Id: 7, Name: "standard"},
				Connection: &dbaas.DBaaSConnectionInfo{
					Host:     "host",
					Port:     "5432",
					User:     "admin",
					Ca:       "ca",
					Password: "api-password",
				},
			},
			current: DBaasModel{
				Password: types.StringUnknown(),
			},
			expected: DBaasModel{
				Id:                   types.Int64Value(3),
				PackName:             types.StringValue("standard"),
				Host:                 types.StringValue("host"),
				Port:                 types.StringValue("5432"),
				User:                 types.StringValue("admin"),
				Ca:                   types.StringValue("ca"),
				Password:             types.StringValue("api-password"),
				KubernetesIdentifier: types.StringValue(""),
				Region:               types.StringValue(""),
				Type:                 types.StringValue(""),
				Version:              types.StringValue(""),
				Name:                 types.StringValue(""),
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			got := dbaasFromApi(tc.object, tc.current)

			assert.Equal(t, tc.expected, got)
		})
	}
}

func TestDbaasDataFromApi(t *testing.T) {
	testCases := map[string]struct {
		object   *dbaas.DBaaS
		current  DBaasDataModel
		expected DBaasDataModel
	}{
		"api fields override the model, caller-owned fields carry over": {
			object: &dbaas.DBaaS{
				Id:                   3,
				Name:                 "renamed",
				Region:               "dc5",
				Type:                 "pgsql",
				Version:              "16",
				KubernetesIdentifier: "kube-1",
				Pack:                 &dbaas.DBaaSPack{Id: 7, Name: "standard"},
				Connection: &dbaas.DBaaSConnectionInfo{
					Host: "host",
					Port: "5432",
					User: "admin",
					Ca:   "ca",
				},
			},
			current: DBaasDataModel{
				PublicCloudId:          types.Int64Value(41),
				PublicCloudProjectId:   types.Int64Value(50),
				Id:                     types.Int64Value(2),
				KubernetesIdentifier:   types.StringValue("old-kube"),
				Name:                   types.StringValue("old"),
				PackName:               types.StringValue("starter"),
				Region:                 types.StringValue("dc1"),
				Type:                   types.StringValue("mysql"),
				Version:                types.StringValue("8.0"),
				Host:                   types.StringValue("old-host"),
				Port:                   types.StringValue("3306"),
				User:                   types.StringValue("old-admin"),
				Ca:                     types.StringValue("old-ca"),
				AllowedCIDRs:           types.ListNull(types.StringType),
				EffectiveConfiguration: types.DynamicNull(),
			},
			expected: DBaasDataModel{
				PublicCloudId:          types.Int64Value(41),
				PublicCloudProjectId:   types.Int64Value(50),
				Id:                     types.Int64Value(2),
				KubernetesIdentifier:   types.StringValue("kube-1"),
				Name:                   types.StringValue("renamed"),
				PackName:               types.StringValue("standard"),
				Region:                 types.StringValue("dc5"),
				Type:                   types.StringValue("pgsql"),
				Version:                types.StringValue("16"),
				Host:                   types.StringValue("host"),
				Port:                   types.StringValue("5432"),
				User:                   types.StringValue("admin"),
				Ca:                     types.StringValue("ca"),
				AllowedCIDRs:           types.ListNull(types.StringType),
				EffectiveConfiguration: types.DynamicNull(),
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			got := dbaasDataFromApi(tc.object, tc.current)

			assert.Equal(t, tc.expected, got)
		})
	}
}
