package kaas

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-infomaniak/internal/utils"
)

func getKaasDataSourceSchema() schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"public_cloud_id": utils.WithDescription(schema.Int64Attribute{
				Required: true,
			}, "The id of the public cloud where KaaS is installed."),
			"public_cloud_project_id": utils.WithDescription(schema.Int64Attribute{
				Required: true,
			}, "The id of the public cloud project where KaaS is installed."),
			"id": utils.WithDescription(schema.Int64Attribute{
				Required: true,
			}, "The id of the KaaS project."),
			"name": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The name of the KaaS project."),
			"pack_name": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The name of the pack associated to the KaaS project."),
			"region": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The region where the KaaS project resides."),
			"kubeconfig": utils.WithDescription(schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
			}, "The kubeconfig generated to access the KaaS project."),
			"kubernetes_version": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The version of Kubernetes associated with the KaaS project."),
			"apiserver": utils.WithDescription(schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"ip_filters": utils.WithDescription(schema.ListAttribute{
						Computed:    true,
						ElementType: types.StringType,
					}, "The whitelisted CIDRs allowed to access the Kubernetes API Server."),
					"params": utils.WithDescription(schema.MapAttribute{
						ElementType: types.StringType,
						Optional:    true,
					}, "Map of Kubernetes Apiserver params in case the Terraform provider does not already abstract them."),
					"audit": utils.WithDescription(schema.SingleNestedAttribute{
						Computed: true,
						Attributes: map[string]schema.Attribute{
							"webhook_config": utils.WithDescription(schema.StringAttribute{
								Computed: true,
							}, "The YAML file specifying the Webhook Config for audit logs. This file defines the endpoint where audit logs will be sent, and can be used to integrate with external logging and monitoring systems."),
							"policy": utils.WithDescription(schema.StringAttribute{
								Computed: true,
							}, "The YAML file defining the [Audit Policy](https://kubernetes.io/docs/tasks/debug/debug-cluster/audit/#audit-policy). This file specifies the types of events that will be audited, and the level of logging that will be performed."),
						},
					}, "The object to configure Kubernetes audit logs using [Kubernetes YAML resources](https://kubernetes.io/docs/tasks/debug/debug-cluster/audit/). Audit logs provide a record of all requests made to the Apiserver, and can be used for security and compliance purposes."),
					"oidc": utils.WithDescription(schema.SingleNestedAttribute{
						Computed: true,
						Attributes: map[string]schema.Attribute{
							"ca": utils.WithDescription(schema.StringAttribute{
								Computed: true,
							}, "The OIDC CA Certificate file. This file contains the CA certificate used to verify the authenticity of OIDC tokens, and is used to establish trust with the OIDC issuer."),
							"groups_claim": utils.WithDescription(schema.StringAttribute{
								Computed: true,
							}, "OIDC groups claim."),
							"groups_prefix": utils.WithDescription(schema.StringAttribute{
								Computed: true,
							}, "OIDC groups prefix."),
							"issuer_url": utils.WithDescription(schema.StringAttribute{
								Computed: true,
							}, "The OIDC issuer URL. This is the URL of the OIDC issuer, and is used to verify the authenticity of OIDC tokens."),
							"client_id": utils.WithDescription(schema.StringAttribute{
								Computed: true,
							}, "The OIDC client ID. This is the ID of the OIDC application, and is used to identify the application to the OIDC issuer."),
							"username_claim": utils.WithDescription(schema.StringAttribute{
								Optional: true,
							}, "The claim in the OIDC token that contains the username. This claim is used to extract the username from the OIDC token, and can be used to authenticate users."),
							"username_prefix": utils.WithDescription(schema.StringAttribute{
								Computed: true,
							}, "The prefix to be added to the username. This prefix can be used to distinguish between different types of users, or to integrate with existing user management systems."),
							"required_claim": utils.WithDescription(schema.StringAttribute{
								Computed: true,
							}, "A key=value pair that describes a required claim in the ID Token. If set, the claim is verified to be present in the ID Token with a matching value. Repeat this flag to specify multiple claims."),
							"signing_algs": utils.WithDescription(schema.StringAttribute{
								Computed: true,
							}, "The signing algorithms supported by the OIDC issuer. This specifies the algorithms that can be used to sign OIDC tokens, and can be used to ensure that tokens are properly verified."),
						},
					}, "The object to configure OpenID Connect (OIDC) for authentication in the Kubernetes Cluster using [Apiserver flags](https://kubernetes.io/docs/reference/access-authn-authz/authentication/#configuring-the-api-server). OIDC provides a standardized way to authenticate users and services, and can be used to integrate with external identity providers."),
				},
				Optional: true,
			}, "The object to configure Kubernetes Apiserver settings. This configuration allows you to customize the behavior of the Apiserver, including audit logging and authentication settings."),
		},
		MarkdownDescription: "The KaaS data source allows the user to read information about a KaaS project.",
	}
}
