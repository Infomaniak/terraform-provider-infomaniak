package domain

import (
	"fmt"
	"strings"

	"terraform-provider-infomaniak/internal/apis/domain"

	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

func getRecordResourceSchema() schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"zone_fqdn": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The FQDN of the zone where the record should be put in.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"source": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The source of the Record.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: fmt.Sprintf("The type of the Record. One of: %s.", strings.Join(domain.RecordTypes, ", ")),
				Validators: []validator.String{
					stringvalidator.OneOf(domain.RecordTypes...),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The description of the Record.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"ttl": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The TTL of the Record.",
				Default:             int64default.StaticInt64(3600),
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"computed_target": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The computed target of the Record.",
			},
			"target": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The target of the Record.",
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("data")),
				},
			},
			"data": schema.SingleNestedAttribute{
				Description:         "Components of a DNS record. This field conflicts with the target field (i.e., cannot be set at the same time).",
				MarkdownDescription: "Components of a DNS record. This field conflicts with the `target` field (i.e., cannot be set at the same time).",
				Optional:            true,
				Validators: []validator.Object{
					objectvalidator.All(
						objectvalidator.ConflictsWith(path.MatchRoot("target")),
					),
				},
				Attributes: map[string]schema.Attribute{
					"ip": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "IP address of the record. Relevant for record types: A, AAAA.",
					},
					// For MX, SRV, TLSA, SMIMEA, SSHFP
					"priority": schema.Int64Attribute{
						Optional:            true,
						MarkdownDescription: "Priority, usage, or weight depending on the record type. Relevant for: MX, SRV, TLSA, SMIMEA.",
					},
					// For SRV
					"weight": schema.Int64Attribute{
						Optional:            true,
						MarkdownDescription: "Weight of the service for load balancing. Relevant for: SRV.",
					},
					"port": schema.Int64Attribute{
						Optional:            true,
						MarkdownDescription: "Port number used for the service. Relevant for: SRV.",
					},

					// For CAA
					"flags": schema.Int64Attribute{
						Optional:            true,
						MarkdownDescription: "Flags used in the record. Relevant for: CAA.",
					},
					"tag": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Tag name such as `issue`, `issuewild`, or `iodef`. Relevant for: CAA.",
					},

					// For DNSKEY
					"algorithm": schema.Int64Attribute{
						Optional:            true,
						MarkdownDescription: "Cryptographic algorithm identifier. Relevant for: DS, SSHFP.",
					},

					// For DS
					"key_tag": schema.Int64Attribute{
						Optional:            true,
						MarkdownDescription: "Key Tag of the DNSKEY. Relevant for: DS.",
					},
					"digest_type": schema.Int64Attribute{
						Optional:            true,
						MarkdownDescription: "Digest algorithm type used to hash the DNSKEY. Relevant for: DS.",
					},
					"digest": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Digest value (usually a hex string). Relevant for: DS.",
					},

					// For TLSA / SMIMEA
					"selector": schema.Int64Attribute{
						Optional:            true,
						MarkdownDescription: "Specifies which part of the certificate is matched. Relevant for: TLSA, SMIMEA.",
					},
					"matching_type": schema.Int64Attribute{
						Optional:            true,
						MarkdownDescription: "Specifies how the certificate data is matched (e.g., SHA256). Relevant for: TLSA, SMIMEA.",
					},
					"cert_assoc_data": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Certificate association data (usually a hash). Relevant for: TLSA, SMIMEA.",
					},

					// For SSHFP
					"fingerprint_algorithm": schema.Int64Attribute{
						Optional:            true,
						MarkdownDescription: "Algorithm used to create the SSH key fingerprint. Relevant for: SSHFP.",
					},
					"fingerprint_type": schema.Int64Attribute{
						Optional:            true,
						MarkdownDescription: "Type of hash used for the fingerprint (e.g., SHA1, SHA256). Relevant for: SSHFP.",
					},
					"fingerprint": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Hex-encoded fingerprint of the SSH public key. Relevant for: SSHFP.",
					},

					"target": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Target FQDN of the record. Relevant for: MX, CNAME, DNAME, NS, PTR, etc.",
					},
					// For generic text value (e.g. TXT, CAA value, etc)
					"value": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Generic string value for the record. Relevant for: TXT, CAA, and other textual records.",
					},
				},
			},
			"id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "The id of the Record.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
		},
		MarkdownDescription: "The record resource allows the user to manage a record inside a zone of a domain.",
	}
}
