package kaas

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func getKaasDataSourceSchema() schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"public_cloud_id": schema.Int64Attribute{
				Required:            true,
				Description:         "The id of the public cloud where KaaS is installed.",
				MarkdownDescription: "The id of the public cloud where KaaS is installed.",
			},
			"public_cloud_project_id": schema.Int64Attribute{
				Required:            true,
				Description:         "The id of the public cloud project where KaaS is installed.",
				MarkdownDescription: "The id of the public cloud project where KaaS is installed.",
			},
			"id": schema.Int64Attribute{
				Required:            true,
				Description:         "The id of the KaaS project.",
				MarkdownDescription: "The id of the KaaS project.",
			},
			"name": schema.StringAttribute{
				Computed:            true,
				Description:         "The name of the KaaS project.",
				MarkdownDescription: "The name of the KaaS project.",
			},
			"pack_name": schema.StringAttribute{
				Computed:            true,
				Description:         "The name of the pack associated to the KaaS project.",
				MarkdownDescription: "The name of the pack associated to the KaaS project.",
			},
			"region": schema.StringAttribute{
				Computed:            true,
				Description:         "The region where the KaaS project resides.",
				MarkdownDescription: "The region where the KaaS project resides.",
			},
			"kubeconfig": schema.StringAttribute{
				Computed:            true,
				Sensitive:           true,
				Description:         "The kubeconfig generated to access the KaaS project.",
				MarkdownDescription: "The kubeconfig generated to access the KaaS project.",
			},
			"kubernetes_version": schema.StringAttribute{
				Computed:            true,
				Description:         "The version of Kubernetes associated with the KaaS project.",
				MarkdownDescription: "The version of Kubernetes associated with the KaaS project.",
			},
			"apiserver": schema.SingleNestedAttribute{
				Description:         "The object to configure Kubernetes Apiserver settings.",
				MarkdownDescription: "The object to configure Kubernetes Apiserver settings. This configuration allows you to customize the behavior of the Apiserver, including audit logging and authentication settings.",
				Attributes: map[string]schema.Attribute{
					"ip_filters": schema.ListAttribute{
						Computed:            true,
						ElementType:         types.StringType,
						MarkdownDescription: "The whitelisted CIDRs allowed to access the Kubernetes API Server.",
					},
					"params": schema.MapAttribute{
						ElementType:         types.StringType,
						Optional:            true,
						Description:         "Map of Kubernetes Apiserver params in case the Terraform provider does not already abstract them.",
						MarkdownDescription: "Map of Kubernetes Apiserver params in case the Terraform provider does not already abstract them.",
					},
					"audit": schema.SingleNestedAttribute{
						MarkdownDescription: "The object to configure Kubernetes audit logs using [Kubernetes YAML resources](https://kubernetes.io/docs/tasks/debug/debug-cluster/audit/). Audit logs provide a record of all requests made to the Apiserver, and can be used for security and compliance purposes.",
						Computed:            true,
						Attributes: map[string]schema.Attribute{
							"webhook_config": schema.StringAttribute{
								MarkdownDescription: "The YAML file specifying the Webhook Config for audit logs. This file defines the endpoint where audit logs will be sent, and can be used to integrate with external logging and monitoring systems.",
								Computed:            true,
							},
							"policy": schema.StringAttribute{
								MarkdownDescription: "The YAML file defining the [Audit Policy](https://kubernetes.io/docs/tasks/debug/debug-cluster/audit/#audit-policy). This file specifies the types of events that will be audited, and the level of logging that will be performed.",
								Computed:            true,
							},
						},
					},
					"oidc": schema.SingleNestedAttribute{
						Description:         "The object to configure OpenID Connect (OIDC) for authentication in the Kubernetes Cluster using Apiserver flags.",
						MarkdownDescription: "The object to configure OpenID Connect (OIDC) for authentication in the Kubernetes Cluster using [Apiserver flags](https://kubernetes.io/docs/reference/access-authn-authz/authentication/#configuring-the-api-server). OIDC provides a standardized way to authenticate users and services, and can be used to integrate with external identity providers.",
						Computed:            true,
						Attributes: map[string]schema.Attribute{
							"ca": schema.StringAttribute{
								Computed:            true,
								Description:         "The OIDC CA Certificate file.",
								MarkdownDescription: "The OIDC CA Certificate file. This file contains the CA certificate used to verify the authenticity of OIDC tokens, and is used to establish trust with the OIDC issuer.",
							},
							"groups_claim": schema.StringAttribute{
								Computed:            true,
								MarkdownDescription: "OIDC groups claim.",
							},
							"groups_prefix": schema.StringAttribute{
								Computed:            true,
								MarkdownDescription: "OIDC groups prefix.",
							},
							"issuer_url": schema.StringAttribute{
								Computed:            true,
								Description:         "The OIDC issuer URL.",
								MarkdownDescription: "The OIDC issuer URL. This is the URL of the OIDC issuer, and is used to verify the authenticity of OIDC tokens.",
							},
							"client_id": schema.StringAttribute{
								Computed:            true,
								Description:         "The OIDC client ID.",
								MarkdownDescription: "The OIDC client ID. This is the ID of the OIDC application, and is used to identify the application to the OIDC issuer.",
							},
							"username_claim": schema.StringAttribute{
								Optional:            true,
								Description:         "The claim in the OIDC token that contains the username.",
								MarkdownDescription: "The claim in the OIDC token that contains the username. This claim is used to extract the username from the OIDC token, and can be used to authenticate users.",
							},
							"username_prefix": schema.StringAttribute{
								Computed:            true,
								Description:         "The prefix to be added to the username.",
								MarkdownDescription: "The prefix to be added to the username. This prefix can be used to distinguish between different types of users, or to integrate with existing user management systems.",
							},
							"required_claim": schema.StringAttribute{
								Computed:            true,
								MarkdownDescription: "A key=value pair that describes a required claim in the ID Token. If set, the claim is verified to be present in the ID Token with a matching value. Repeat this flag to specify multiple claims.",
							},
							"signing_algs": schema.StringAttribute{
								Computed:            true,
								Description:         "The signing algorithms supported by the OIDC issuer.",
								MarkdownDescription: "The signing algorithms supported by the OIDC issuer. This specifies the algorithms that can be used to sign OIDC tokens, and can be used to ensure that tokens are properly verified.",
							},
						},
					},
				},
				Optional: true,
			},
		},
		MarkdownDescription: "The KaaS data source allows the user to read information about a KaaS project.",
	}
}
