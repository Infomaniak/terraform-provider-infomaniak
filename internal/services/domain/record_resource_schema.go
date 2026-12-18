package domain

import (
	"fmt"
	"strings"

	"terraform-provider-infomaniak/internal/apis/domain"
	"terraform-provider-infomaniak/internal/utils"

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
			"zone_fqdn": utils.WithDescription(schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			}, "The FQDN of the zone where the record should be put in."),
			"source": utils.WithDescription(schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			}, "The source of the Record."),
			"type": utils.WithDescription(schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.OneOf(domain.RecordTypes...),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			}, fmt.Sprintf("The type of the Record. One of: %s.", strings.Join(domain.RecordTypes, ", "))),
			"description": utils.WithDescription(schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			}, "The description of the Record."),
			"ttl": utils.WithDescription(schema.Int64Attribute{
				Optional: true,
				Computed: true,
				Default:  int64default.StaticInt64(3600),
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			}, "The TTL of the Record."),
			"computed_target": utils.WithDescription(schema.StringAttribute{
				Computed: true,
			}, "The computed target of the Record."),
			"target": utils.WithDescription(schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("data")),
				},
			}, "The target of the Record."),
			"data": utils.WithDescription(schema.SingleNestedAttribute{
				Optional: true,
				Validators: []validator.Object{
					objectvalidator.All(
						objectvalidator.ConflictsWith(path.MatchRoot("target")),
					),
				},
				Attributes: map[string]schema.Attribute{
					"ip": utils.WithDescription(schema.StringAttribute{
						Optional: true,
					}, "IP address of the record. Relevant for record types: A, AAAA."),
					// For MX, SRV, TLSA, SMIMEA, SSHFP
					"priority": utils.WithDescription(schema.Int64Attribute{
						Optional: true,
					}, "Priority, usage, or weight depending on the record type. Relevant for: MX, SRV, TLSA, SMIMEA."),
					// For SRV
					"weight": utils.WithDescription(schema.Int64Attribute{
						Optional: true,
					}, "Weight of the service for load balancing. Relevant for: SRV."),
					"port": utils.WithDescription(schema.Int64Attribute{
						Optional: true,
					}, "Port number used for the service. Relevant for: SRV."),

					// For CAA
					"flags": utils.WithDescription(schema.Int64Attribute{
						Optional: true,
					}, "Flags used in the record. Relevant for: CAA."),
					"tag": utils.WithDescription(schema.StringAttribute{
						Optional: true,
					}, "Tag name such as `issue`, `issuewild`, or `iodef`. Relevant for: CAA."),

					// For DNSKEY
					"algorithm": utils.WithDescription(schema.Int64Attribute{
						Optional: true,
					}, "Cryptographic algorithm identifier. Relevant for: DS, SSHFP."),

					// For DS
					"key_tag": utils.WithDescription(schema.Int64Attribute{
						Optional: true,
					}, "Key Tag of the DNSKEY. Relevant for: DS."),
					"digest_type": utils.WithDescription(schema.Int64Attribute{
						Optional: true,
					}, "Digest algorithm type used to hash the DNSKEY. Relevant for: DS."),
					"digest": utils.WithDescription(schema.StringAttribute{
						Optional: true,
					}, "Digest value (usually a hex string). Relevant for: DS."),

					// For TLSA / SMIMEA
					"selector": utils.WithDescription(schema.Int64Attribute{
						Optional: true,
					}, "Specifies which part of the certificate is matched. Relevant for: TLSA, SMIMEA."),
					"matching_type": utils.WithDescription(schema.Int64Attribute{
						Optional: true,
					}, "Specifies how the certificate data is matched (e.g., SHA256). Relevant for: TLSA, SMIMEA."),
					"cert_assoc_data": utils.WithDescription(schema.StringAttribute{
						Optional: true,
					}, "Certificate association data (usually a hash). Relevant for: TLSA, SMIMEA."),

					// For SSHFP
					"fingerprint_algorithm": utils.WithDescription(schema.Int64Attribute{
						Optional: true,
					}, "Algorithm used to create the SSH key fingerprint. Relevant for: SSHFP."),
					"fingerprint_type": utils.WithDescription(schema.Int64Attribute{
						Optional: true,
					}, "Type of hash used for the fingerprint (e.g., SHA1, SHA256). Relevant for: SSHFP."),
					"fingerprint": utils.WithDescription(schema.StringAttribute{
						Optional: true,
					}, "Hex-encoded fingerprint of the SSH public key. Relevant for: SSHFP."),

					"target": utils.WithDescription(schema.StringAttribute{
						Optional: true,
					}, "Target FQDN of the record. Relevant for: MX, CNAME, DNAME, NS, PTR, etc."),
					// For generic text value (e.g. TXT, CAA value, etc)
					"value": utils.WithDescription(schema.StringAttribute{
						Optional: true,
					}, "Generic string value for the record. Relevant for: TXT, CAA, and other textual records."),
				},
			}, "Components of a DNS record. This field conflicts with the `target` field (i.e., cannot be set at the same time)."),
			"id": utils.WithDescription(schema.Int64Attribute{
				Computed: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			}, "The id of the Record."),
		},
		MarkdownDescription: "The record resource allows the user to manage a record inside a zone of a domain.",
	}
}
