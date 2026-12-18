package kaas

import (
	"context"
	"net/netip"
	"terraform-provider-infomaniak/internal/apis/kaas"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// kaasToApi builds the API payload used to create or update a KaaS project.
func kaasToApi(model KaasModel, packId int64) kaas.Kaas {
	return kaas.Kaas{
		Project: kaas.KaasProject{
			PublicCloudId: model.PublicCloudId.ValueInt64(),
			ProjectId:     model.PublicCloudProjectId.ValueInt64(),
		},
		Name:              model.Name.ValueString(),
		Region:            model.Region.ValueString(),
		KubernetesVersion: model.KubernetesVersion.ValueString(),
		PackId:            packId,
	}
}

// apiserverToApi builds the API payload for the apiserver settings. Null and
// unknown free-form params are dropped.
func apiserverToApi(apiserver *ApiserverModel) *kaas.Apiserver {
	params := make(map[string]string)
	if !apiserver.Params.IsNull() && !apiserver.Params.IsUnknown() {
		for key, val := range apiserver.Params.Elements() {
			if strVal, ok := val.(types.String); ok && !strVal.IsNull() && !strVal.IsUnknown() {
				params[key] = strVal.ValueString()
			}
		}
	}

	input := &kaas.Apiserver{NonSpecificApiServerParams: params}
	if apiserver.Audit != nil {
		input.AuditLogPolicy = apiserver.Audit.Policy.ValueStringPointer()
		input.AuditLogWebhook = apiserver.Audit.WebhookConfig.ValueStringPointer()
	}
	if apiserver.Oidc != nil {
		input.OidcCa = apiserver.Oidc.Ca.ValueStringPointer()
		input.Params = &kaas.ApiServerParams{
			IssuerUrl:      apiserver.Oidc.IssuerUrl.ValueStringPointer(),
			ClientId:       apiserver.Oidc.ClientId.ValueStringPointer(),
			UsernameClaim:  apiserver.Oidc.UsernameClaim.ValueStringPointer(),
			UsernamePrefix: apiserver.Oidc.UsernamePrefix.ValueStringPointer(),
			SigningAlgs:    apiserver.Oidc.SigningAlgs.ValueStringPointer(),
			GroupsClaim:    apiserver.Oidc.GroupsClaim.ValueStringPointer(),
			GroupsPrefix:   apiserver.Oidc.GroupsPrefix.ValueStringPointer(),
			RequiredClaim:  apiserver.Oidc.RequiredClaim.ValueStringPointer(),
		}
	}
	return input
}

// kaasFromApi maps an API KaaS object onto the current Terraform model. The
// fields the API does not own (public cloud ids, kubeconfig, apiserver) are
// carried over from current: the kubeconfig is fetched by a dedicated API
// call and assigned by the caller.
func kaasFromApi(object *kaas.Kaas, current KaasModel) KaasModel {
	out := current
	out.Id = types.Int64Value(object.Id)
	out.Region = types.StringValue(object.Region)
	out.KubernetesVersion = types.StringValue(object.KubernetesVersion)
	out.Name = types.StringValue(object.Name)
	out.PackName = types.StringValue(object.Pack.Name)
	return out
}

// apiserverFromApi rebuilds the apiserver part of the model from the params
// returned by the API. current decides whether the apiserver is managed at
// all and carries what the API does not return (the free-form params). An
// empty ipFilters keeps the filters of current. The apiserver is dropped
// when neither the API nor the configuration carries anything left.
func apiserverFromApi(ctx context.Context, params *kaas.Apiserver, ipFilters []netip.Prefix, current *ApiserverModel) (*ApiserverModel, diag.Diagnostics) {
	if current == nil {
		return nil, diag.Diagnostics{}
	}

	var diags diag.Diagnostics
	out := *current
	if len(ipFilters) > 0 {
		cidrs := make([]string, len(ipFilters))
		for i, cidr := range ipFilters {
			cidrs[i] = cidr.String()
		}
		list, listDiags := types.ListValueFrom(ctx, types.StringType, cidrs)
		diags.Append(listDiags...)
		out.IpFilters = list
	}

	if !apiserverManaged(current) || params == nil {
		return &out, diags
	}

	if params.AuditLogPolicy == nil && params.AuditLogWebhook == nil {
		out.Audit = nil
	} else {
		out.Audit = &Audit{
			Policy:        types.StringPointerValue(params.AuditLogPolicy),
			WebhookConfig: types.StringPointerValue(params.AuditLogWebhook),
		}
	}

	if params.Params != nil {
		out.Oidc = &OidcModel{
			IssuerUrl:      types.StringPointerValue(params.Params.IssuerUrl),
			ClientId:       types.StringPointerValue(params.Params.ClientId),
			UsernameClaim:  types.StringPointerValue(params.Params.UsernameClaim),
			UsernamePrefix: types.StringPointerValue(params.Params.UsernamePrefix),
			SigningAlgs:    types.StringPointerValue(params.Params.SigningAlgs),
			GroupsClaim:    types.StringPointerValue(params.Params.GroupsClaim),
			GroupsPrefix:   types.StringPointerValue(params.Params.GroupsPrefix),
			RequiredClaim:  types.StringPointerValue(params.Params.RequiredClaim),
			Ca:             types.StringPointerValue(params.OidcCa),
		}
	} else {
		out.Oidc = nil
		out.Params = types.MapNull(types.StringType)
	}

	if out.Audit == nil && out.Oidc == nil && out.Params.IsNull() {
		return nil, diags
	}

	return &out, diags
}

// apiserverManaged reports whether the model carries an apiserver the user
// actually configures, as opposed to an empty object.
func apiserverManaged(apiserver *ApiserverModel) bool {
	return apiserver != nil && (apiserver.Audit != nil || apiserver.Oidc != nil || !apiserver.Params.IsNull())
}
