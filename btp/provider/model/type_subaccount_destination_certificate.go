package model

import (
	"context"
	"fmt"
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/destinations"
)

// CertificateNodeObjType is the Terraform object type for a destination certificate node.
var CertificateNodeObjType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"type":        types.StringType,
		"format":      types.StringType,
		"algorithm":   types.StringType,
		"alias":       types.StringType,
		"subject":     types.StringType,
		"issuer":      types.StringType,
		"common_name": types.StringType,
		"not_before":  types.StringType,
		"not_after":   types.StringType,
		"certificate": types.StringType,
	},
}

// CreationDataObjType is the Terraform object type for certificate creation data.
var CreationDataObjType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"generation_method":   types.StringType,
		"common_name":         types.StringType,
		"has_password":        types.BoolType,
		"auto_renew":          types.BoolType,
		"validity_duration":   types.Int64Type,
		"validity_time_units": types.StringType,
	},
}

// SubaccountDestinationCertificateObjType is the Terraform object type for a destination certificate.
var SubaccountDestinationCertificateObjType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"certificate_name": types.StringType,
		"certificate_nodes": types.ListType{
			ElemType: CertificateNodeObjType,
		},
		"certification_creation_details": CreationDataObjType,
	},
}

type SubaccountDestinationCertificatesType struct {
	SubaccountId                types.String `tfsdk:"subaccount_id"`
	ServiceInstanceId           types.String `tfsdk:"service_instance_id"`
	ExtensionLandscape          types.String `tfsdk:"extension_landscape"`
	SubaccountCertificates      types.List   `tfsdk:"subaccount_level_certificates"`
	ServiceInstanceCertificates types.List   `tfsdk:"service_instance_level_certificates"`
}

// Used for the certificate(s) data source
type SubaccountDestinationCertificatesDataSourceType struct {
	CertificateName types.String `tfsdk:"certificate_name"`
	Nodes           types.List   `tfsdk:"certificate_nodes"`
	Creation        types.Object `tfsdk:"certification_creation_details"`
}

// Used for the certificate data source
type SubaccountDestinationCertificateDataSourceType struct {
	SubaccountId       types.String `tfsdk:"subaccount_id"`
	ServiceInstanceId  types.String `tfsdk:"service_instance_id"`
	ExtensionLandscape types.String `tfsdk:"extension_landscape"`
	CertificateName    types.String `tfsdk:"certificate_name"`
	Nodes              types.List   `tfsdk:"certificate_nodes"`
	Creation           types.Object `tfsdk:"certification_creation_details"`
}

// Used for the certificate resource
type SubaccountDestinationCertificateResourceType struct {
	SubaccountId       types.String `tfsdk:"subaccount_id"`
	ServiceInstanceId  types.String `tfsdk:"service_instance_id"`
	ExtensionLandscape types.String `tfsdk:"extension_landscape"`
	CertificateContent types.String `tfsdk:"certificate_content"`
	CertificateName    types.String `tfsdk:"certificate_name"`
	Nodes              types.List   `tfsdk:"certificate_nodes"`
	Creation           types.Object `tfsdk:"certification_creation_details"`
}

type DestinationCertificateNodeType struct {
	Type        types.String `tfsdk:"type"`
	Format      types.String `tfsdk:"format"`
	Algorithm   types.String `tfsdk:"algorithm"`
	Alias       types.String `tfsdk:"alias"`
	Subject     types.String `tfsdk:"subject"`
	Issuer      types.String `tfsdk:"issuer"`
	CommonName  types.String `tfsdk:"common_name"`
	NotBefore   types.String `tfsdk:"not_before"`
	NotAfter    types.String `tfsdk:"not_after"`
	Certificate types.String `tfsdk:"certificate"`
}

// v0 resource type: no extension_landscape field
type SubaccountDestinationCertificateResourceTypeV0 struct {
	SubaccountId       types.String `tfsdk:"subaccount_id"`
	ServiceInstanceId  types.String `tfsdk:"service_instance_id"`
	CertificateContent types.String `tfsdk:"certificate_content"`
	CertificateName    types.String `tfsdk:"certificate_name"`
	Nodes              types.List   `tfsdk:"certificate_nodes"`
	Creation           types.Object `tfsdk:"certification_creation_details"`
}

type DestinationCertificateCreationTypeV0 struct {
	GenerationMethod  types.String `tfsdk:"generation_method"`
	CommonName        types.String `tfsdk:"common_name"`
	HasPassword       types.Bool   `tfsdk:"has_password"`
	AutoRenew         types.Bool   `tfsdk:"auto_renew"`
	ValidityDuration  types.String `tfsdk:"validity_duration"`
	ValidityTimeUnits types.String `tfsdk:"validity_time_units"`
}

type DestinationCertificateCreationTypeV1 struct {
	GenerationMethod  types.String `tfsdk:"generation_method"`
	CommonName        types.String `tfsdk:"common_name"`
	HasPassword       types.Bool   `tfsdk:"has_password"`
	AutoRenew         types.Bool   `tfsdk:"auto_renew"`
	ValidityDuration  types.Int64  `tfsdk:"validity_duration"`
	ValidityTimeUnits types.String `tfsdk:"validity_time_units"`
}

func SubaccountDestinationCertificateValueFrom(ctx context.Context, value destinations.DestinationCertificateResponseObject) (SubaccountDestinationCertificateResourceType, diag.Diagnostics) {

	var diagnostics diag.Diagnostics

	destinationCertificate := SubaccountDestinationCertificateResourceType{
		CertificateName: types.StringValue(value.Name),
	}

	if len(value.Nodes) > 0 {

		// map response body to terraform list value
		nodes, diags := types.ListValueFrom(ctx, CertificateNodeObjType, value.Nodes)
		diagnostics.Append(diags...)

		if diagnostics.HasError() {
			return destinationCertificate, diagnostics
		}

		// convert terraform list value to an iterable list
		nodesVal := []DestinationCertificateNodeType{}
		diags = nodes.ElementsAs(ctx, &nodesVal, true)
		diagnostics.Append(diags...)

		if diagnostics.HasError() {
			return destinationCertificate, diagnostics
		}

		// iterate and replace all empty strings in each node with null
		for i, node := range nodesVal {
			nodeObj, diags := ConvertEmptyStringToNull[DestinationCertificateNodeType](reflect.ValueOf(&node).Elem())
			diagnostics.Append(diags...)

			if !diagnostics.HasError() {
				nodesVal[i] = nodeObj
			}
		}

		// convert back to terraform list value
		nodes, diags = types.ListValueFrom(ctx, CertificateNodeObjType, nodesVal)
		diagnostics.Append(diags...)

		if diagnostics.HasError() {
			return destinationCertificate, diagnostics
		}

		destinationCertificate.Nodes = nodes
	}

	// map response body to terraform object value
	creationData, diags := types.ObjectValueFrom(ctx, CreationDataObjType.AttrTypes, value.Creation)
	diagnostics.Append(diags...)

	if diagnostics.HasError() {
		return destinationCertificate, diagnostics
	}

	// convert terraform object into a golang object
	creationVal := DestinationCertificateCreationTypeV1{}
	diags = creationData.As(ctx, &creationVal, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	diagnostics.Append(diags...)

	if diagnostics.HasError() {
		return destinationCertificate, diagnostics
	}

	// replaces all empty strings with null
	creationObj, diags := ConvertEmptyStringToNull[DestinationCertificateCreationTypeV1](reflect.ValueOf(&creationVal).Elem())
	diagnostics.Append(diags...)

	// convert back to terraform object value
	creationData, diags = types.ObjectValueFrom(ctx, CreationDataObjType.AttrTypes, creationObj)
	diagnostics.Append(diags...)

	if diagnostics.HasError() {
		return destinationCertificate, diagnostics
	}

	destinationCertificate.Creation = creationData
	return destinationCertificate, diagnostics
}

func SubaccountDestinationCertificatesValueFrom(ctx context.Context, values map[string][]destinations.DestinationCertificateResponseObject) (SubaccountDestinationCertificatesType, diag.Diagnostics) {

	var diagnostics diag.Diagnostics

	allDestinationCertificates := SubaccountDestinationCertificatesType{}

	for k, v := range values {

		destinationCertificates := []SubaccountDestinationCertificatesDataSourceType{}
		certificates := v

		for _, cert := range certificates {
			certValue, diags := SubaccountDestinationCertificateValueFrom(ctx, cert)
			diagnostics.Append(diags...)

			if diagnostics.HasError() {
				return SubaccountDestinationCertificatesType{}, diagnostics
			}

			destinationCertificates = append(destinationCertificates, SubaccountDestinationCertificatesDataSourceType{
				CertificateName: certValue.CertificateName,
				Nodes:           certValue.Nodes,
				Creation:        certValue.Creation,
			})
		}

		destinationCertificatesList, diags := types.ListValueFrom(ctx, SubaccountDestinationCertificateObjType, destinationCertificates)
		diagnostics.Append(diags...)

		if diagnostics.HasError() {
			return SubaccountDestinationCertificatesType{}, diagnostics
		}

		switch k {
		case "subaccount":
			if len(destinationCertificates) > 0 {
				allDestinationCertificates.SubaccountCertificates = destinationCertificatesList
			} else {
				allDestinationCertificates.SubaccountCertificates = types.ListNull(SubaccountDestinationCertificateObjType)
			}
		case "serviceInstance":
			if len(destinationCertificates) > 0 {
				allDestinationCertificates.ServiceInstanceCertificates = destinationCertificatesList
			} else {
				allDestinationCertificates.ServiceInstanceCertificates = types.ListNull(SubaccountDestinationCertificateObjType)
			}
		}
	}

	return allDestinationCertificates, diagnostics
}

func ConvertEmptyStringToNull[I any](v reflect.Value) (I, diag.Diagnostics) {

	var diags diag.Diagnostics

	for _, field := range v.Fields() {
		if field.Type() == reflect.TypeFor[types.String]() {
			strVal := field.Interface().(types.String)
			if strVal.ValueString() == "" {
				field.Set(reflect.ValueOf(types.StringNull()))
			}
		}
	}

	if obj, ok := v.Interface().(I); !ok {
		var emptyObj I
		diags.AddError(fmt.Sprintf("error while mapping mapping back to type %T", emptyObj), "state file might contain empty strings")
		return emptyObj, diags
	} else {
		return obj, diags
	}

}
