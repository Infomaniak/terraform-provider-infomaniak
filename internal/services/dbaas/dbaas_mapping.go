package dbaas

import (
	"terraform-provider-infomaniak/internal/apis/dbaas"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dbaasToApi builds the API payload used to create or update a DBaaS.
func dbaasToApi(model DBaasModel, packId int64) *dbaas.DBaaS {
	return &dbaas.DBaaS{
		Project: dbaas.DBaaSProject{
			PublicCloudId: model.PublicCloudId.ValueInt64(),
			ProjectId:     model.PublicCloudProjectId.ValueInt64(),
		},
		Name:    model.Name.ValueString(),
		Region:  model.Region.ValueString(),
		Type:    model.Type.ValueString(),
		Version: model.Version.ValueString(),
		PackId:  packId,
	}
}

// dbaasFromApi maps an API DBaaS object onto the current Terraform model. The
// fields the API does not own (allowed CIDRs, the dynamic configurations) are
// carried over from current, and the password is only taken from the API
// while the model does not hold one yet.
func dbaasFromApi(object *dbaas.DBaaS, current DBaasModel) DBaasModel {
	out := current
	out.Id = types.Int64Value(object.Id)
	out.KubernetesIdentifier = types.StringValue(object.KubernetesIdentifier)
	out.Region = types.StringValue(object.Region)
	out.Type = types.StringValue(object.Type)
	out.Version = types.StringValue(object.Version)
	out.Name = types.StringValue(object.Name)
	out.PackName = types.StringValue(object.Pack.Name)

	if object.Connection != nil {
		out.Host = types.StringValue(object.Connection.Host)
		out.Port = types.StringValue(object.Connection.Port)
		out.User = types.StringValue(object.Connection.User)
		out.Ca = types.StringValue(object.Connection.Ca)

		if out.Password == types.StringNull() || out.Password == types.StringUnknown() {
			out.Password = types.StringValue(object.Connection.Password)
		}
	}

	return out
}

// dbaasDataFromApi maps an API DBaaS object onto the current data source
// model. The fields the API does not own (allowed CIDRs, the effective
// configuration) are carried over from current.
func dbaasDataFromApi(object *dbaas.DBaaS, current DBaasDataModel) DBaasDataModel {
	out := current
	out.Region = types.StringValue(object.Region)
	out.Name = types.StringValue(object.Name)
	out.PackName = types.StringValue(object.Pack.Name)
	out.Type = types.StringValue(object.Type)
	out.Version = types.StringValue(object.Version)
	out.KubernetesIdentifier = types.StringValue(object.KubernetesIdentifier)

	if object.Connection != nil {
		out.Host = types.StringValue(object.Connection.Host)
		out.Port = types.StringValue(object.Connection.Port)
		out.User = types.StringValue(object.Connection.User)
		out.Ca = types.StringValue(object.Connection.Ca)
	}

	return out
}
