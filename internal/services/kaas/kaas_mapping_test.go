package kaas

import (
	"context"
	"net/netip"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"

	"terraform-provider-infomaniak/internal/apis/kaas"
)

func stringPtr(s string) *string {
	return &s
}

func TestKaasToApi(t *testing.T) {
	testCases := map[string]struct {
		model    KaasModel
		packId   int64
		expected kaas.Kaas
	}{
		"full model": {
			model: KaasModel{
				PublicCloudId:        types.Int64Value(41),
				PublicCloudProjectId: types.Int64Value(50),
				Name:                 types.StringValue("test"),
				Region:               types.StringValue("dc1"),
				KubernetesVersion:    types.StringValue("1.30"),
			},
			packId: 7,
			expected: kaas.Kaas{
				Project:           kaas.KaasProject{PublicCloudId: 41, ProjectId: 50},
				Name:              "test",
				Region:            "dc1",
				KubernetesVersion: "1.30",
				PackId:            7,
			},
		},
		"null and unknown values become zero values": {
			model: KaasModel{
				PublicCloudId:        types.Int64Null(),
				PublicCloudProjectId: types.Int64Unknown(),
				Name:                 types.StringNull(),
				Region:               types.StringUnknown(),
				KubernetesVersion:    types.StringNull(),
			},
			expected: kaas.Kaas{},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			got := kaasToApi(tc.model, tc.packId)

			assert.Equal(t, tc.expected, got)
		})
	}
}

func TestKaasFromApi(t *testing.T) {
	testCases := map[string]struct {
		object   kaas.Kaas
		current  KaasModel
		expected KaasModel
	}{
		"api fields override the model, caller-owned fields carry over": {
			object: kaas.Kaas{
				Id:                3,
				Name:              "renamed",
				Region:            "dc5",
				KubernetesVersion: "1.31",
				Pack:              &kaas.KaasPack{Id: 7, Name: "standard"},
			},
			current: KaasModel{
				PublicCloudId:        types.Int64Value(41),
				PublicCloudProjectId: types.Int64Value(50),
				Id:                   types.Int64Value(2),
				Name:                 types.StringValue("old"),
				Region:               types.StringValue("dc1"),
				KubernetesVersion:    types.StringValue("1.30"),
				PackName:             types.StringValue("starter"),
				Kubeconfig:           types.StringValue("kubeconfig"),
				Apiserver:            &ApiserverModel{Params: types.MapNull(types.StringType)},
			},
			expected: KaasModel{
				PublicCloudId:        types.Int64Value(41),
				PublicCloudProjectId: types.Int64Value(50),
				Id:                   types.Int64Value(3),
				Name:                 types.StringValue("renamed"),
				Region:               types.StringValue("dc5"),
				KubernetesVersion:    types.StringValue("1.31"),
				PackName:             types.StringValue("standard"),
				Kubeconfig:           types.StringValue("kubeconfig"),
				Apiserver:            &ApiserverModel{Params: types.MapNull(types.StringType)},
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			got := kaasFromApi(&tc.object, tc.current)

			assert.Equal(t, tc.expected, got)
		})
	}
}

func TestApiserverToApi(t *testing.T) {
	testCases := map[string]struct {
		apiserver *ApiserverModel
		expected  *kaas.Apiserver
	}{
		"empty apiserver": {
			apiserver: &ApiserverModel{Params: types.MapNull(types.StringType)},
			expected: &kaas.Apiserver{
				NonSpecificApiServerParams: map[string]string{},
			},
		},
		"unknown params map": {
			apiserver: &ApiserverModel{Params: types.MapUnknown(types.StringType)},
			expected: &kaas.Apiserver{
				NonSpecificApiServerParams: map[string]string{},
			},
		},
		"free-form params only": {
			apiserver: &ApiserverModel{
				Params: types.MapValueMust(types.StringType, map[string]attr.Value{
					"--trace": types.StringValue("true"),
				}),
			},
			expected: &kaas.Apiserver{
				NonSpecificApiServerParams: map[string]string{"--trace": "true"},
			},
		},
		"null and unknown params are dropped": {
			apiserver: &ApiserverModel{
				Params: types.MapValueMust(types.StringType, map[string]attr.Value{
					"--trace": types.StringValue("true"),
					"--null":  types.StringNull(),
					"--unk":   types.StringUnknown(),
				}),
			},
			expected: &kaas.Apiserver{
				NonSpecificApiServerParams: map[string]string{"--trace": "true"},
			},
		},
		"audit only": {
			apiserver: &ApiserverModel{
				Params: types.MapNull(types.StringType),
				Audit: &Audit{
					Policy:        types.StringValue("policy"),
					WebhookConfig: types.StringValue("webhook"),
				},
			},
			expected: &kaas.Apiserver{
				NonSpecificApiServerParams: map[string]string{},
				AuditLogPolicy:             stringPtr("policy"),
				AuditLogWebhook:            stringPtr("webhook"),
			},
		},
		"oidc only": {
			apiserver: &ApiserverModel{
				Params: types.MapNull(types.StringType),
				Oidc: &OidcModel{
					IssuerUrl:      types.StringValue("https://issuer"),
					ClientId:       types.StringValue("client"),
					UsernameClaim:  types.StringValue("sub"),
					UsernamePrefix: types.StringValue("prefix"),
					SigningAlgs:    types.StringValue("RS256"),
					GroupsClaim:    types.StringValue("groups"),
					GroupsPrefix:   types.StringValue("grp-"),
					RequiredClaim:  types.StringValue("iss=example"),
					Ca:             types.StringValue("ca"),
				},
			},
			expected: &kaas.Apiserver{
				NonSpecificApiServerParams: map[string]string{},
				OidcCa:                     stringPtr("ca"),
				Params: &kaas.ApiServerParams{
					IssuerUrl:      stringPtr("https://issuer"),
					ClientId:       stringPtr("client"),
					UsernameClaim:  stringPtr("sub"),
					UsernamePrefix: stringPtr("prefix"),
					SigningAlgs:    stringPtr("RS256"),
					GroupsClaim:    stringPtr("groups"),
					GroupsPrefix:   stringPtr("grp-"),
					RequiredClaim:  stringPtr("iss=example"),
				},
			},
		},
		"audit, oidc and free-form params": {
			apiserver: &ApiserverModel{
				Params: types.MapValueMust(types.StringType, map[string]attr.Value{
					"--trace": types.StringValue("true"),
				}),
				Audit: &Audit{
					Policy:        types.StringValue("policy"),
					WebhookConfig: types.StringNull(),
				},
				Oidc: &OidcModel{
					IssuerUrl: types.StringValue("https://issuer"),
					Ca:        types.StringNull(),
				},
			},
			expected: &kaas.Apiserver{
				NonSpecificApiServerParams: map[string]string{"--trace": "true"},
				AuditLogPolicy:             stringPtr("policy"),
				AuditLogWebhook:            nil,
				OidcCa:                     nil,
				Params: &kaas.ApiServerParams{
					IssuerUrl: stringPtr("https://issuer"),
				},
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			got := apiserverToApi(tc.apiserver)

			assert.Equal(t, tc.expected, got)
		})
	}
}

func TestApiserverFromApi(t *testing.T) {
	freeFormParams := types.MapValueMust(types.StringType, map[string]attr.Value{
		"--trace": types.StringValue("true"),
	})

	testCases := map[string]struct {
		current   *ApiserverModel
		params    *kaas.Apiserver
		ipFilters []netip.Prefix
		expected  *ApiserverModel
	}{
		"nil current returns nil": {
			current: nil,
			params:  &kaas.Apiserver{},
			ipFilters: []netip.Prefix{
				netip.MustParsePrefix("192.168.0.0/16"),
			},
			expected: nil,
		},
		"unmanaged apiserver is kept, filters are refreshed": {
			current: &ApiserverModel{
				Params:    types.MapNull(types.StringType),
				IpFilters: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("10.0.0.0/8")}),
			},
			params: &kaas.Apiserver{
				AuditLogPolicy: stringPtr("policy"),
				Params:         &kaas.ApiServerParams{IssuerUrl: stringPtr("https://issuer")},
			},
			ipFilters: []netip.Prefix{
				netip.MustParsePrefix("192.168.0.0/16"),
			},
			expected: &ApiserverModel{
				Params: types.MapNull(types.StringType),
				IpFilters: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("192.168.0.0/16"),
				}),
			},
		},
		"unmanaged apiserver keeps its filters when the api returns none": {
			current: &ApiserverModel{
				Params:    types.MapNull(types.StringType),
				IpFilters: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("10.0.0.0/8")}),
			},
			params:    &kaas.Apiserver{},
			ipFilters: nil,
			expected: &ApiserverModel{
				Params:    types.MapNull(types.StringType),
				IpFilters: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("10.0.0.0/8")}),
			},
		},
		"unavailable api params keep the managed apiserver": {
			current: &ApiserverModel{
				Params: freeFormParams,
				IpFilters: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("10.0.0.0/8"),
				}),
				Audit: &Audit{Policy: types.StringValue("policy")},
				Oidc:  &OidcModel{IssuerUrl: types.StringValue("https://issuer")},
			},
			params: nil,
			ipFilters: []netip.Prefix{
				netip.MustParsePrefix("192.168.0.0/16"),
			},
			expected: &ApiserverModel{
				Params: freeFormParams,
				IpFilters: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("192.168.0.0/16"),
				}),
				Audit: &Audit{Policy: types.StringValue("policy")},
				Oidc:  &OidcModel{IssuerUrl: types.StringValue("https://issuer")},
			},
		},
		"audit and oidc are mapped from the api params": {
			current: &ApiserverModel{
				Params:    freeFormParams,
				IpFilters: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("10.0.0.0/8")}),
			},
			params: &kaas.Apiserver{
				AuditLogPolicy:  stringPtr("policy"),
				AuditLogWebhook: stringPtr("webhook"),
				OidcCa:          stringPtr("ca"),
				Params: &kaas.ApiServerParams{
					IssuerUrl:     stringPtr("https://issuer"),
					ClientId:      stringPtr("client"),
					GroupsPrefix:  stringPtr("grp-"),
					RequiredClaim: stringPtr("iss=example"),
				},
			},
			ipFilters: []netip.Prefix{
				netip.MustParsePrefix("1.2.3.4/32"),
				netip.MustParsePrefix("10.0.0.0/8"),
			},
			expected: &ApiserverModel{
				Params: freeFormParams,
				IpFilters: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("1.2.3.4/32"),
					types.StringValue("10.0.0.0/8"),
				}),
				Audit: &Audit{
					Policy:        types.StringValue("policy"),
					WebhookConfig: types.StringValue("webhook"),
				},
				Oidc: &OidcModel{
					IssuerUrl:     types.StringValue("https://issuer"),
					ClientId:      types.StringValue("client"),
					GroupsPrefix:  types.StringValue("grp-"),
					RequiredClaim: types.StringValue("iss=example"),
					Ca:            types.StringValue("ca"),
				},
			},
		},
		"api without oidc wipes the oidc and the free-form params": {
			current: &ApiserverModel{
				Params:    freeFormParams,
				IpFilters: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("10.0.0.0/8")}),
				Oidc:      &OidcModel{IssuerUrl: types.StringValue("https://issuer")},
			},
			params: &kaas.Apiserver{
				AuditLogPolicy: stringPtr("policy"),
			},
			ipFilters: nil,
			expected: &ApiserverModel{
				Params:    types.MapNull(types.StringType),
				IpFilters: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("10.0.0.0/8")}),
				Audit: &Audit{
					Policy:        types.StringValue("policy"),
					WebhookConfig: types.StringNull(),
				},
			},
		},
		"api without anything left drops the apiserver": {
			current: &ApiserverModel{
				Params:    types.MapNull(types.StringType),
				IpFilters: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("10.0.0.0/8")}),
				Oidc:      &OidcModel{IssuerUrl: types.StringValue("https://issuer")},
			},
			params:    &kaas.Apiserver{},
			ipFilters: nil,
			expected:  nil,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			got, diags := apiserverFromApi(context.Background(), tc.params, tc.ipFilters, tc.current)

			assert.Equal(t, tc.expected, got)
			assert.Empty(t, diags)
		})
	}
}
