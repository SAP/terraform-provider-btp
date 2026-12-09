package resources

import (
	"context"
	"testing"
	"time"

	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/stretchr/testify/assert"

	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/servicemanager"
)

// ─────────────────────── DIRECT UNIT TESTS (no HTTP) ────────────────────────

func TestSubaccountServiceBrokerMetadata(t *testing.T) {
	rs := NewSubaccountServiceBrokerResource().(*subaccountServiceBrokerResource)

	req := fwresource.MetadataRequest{ProviderTypeName: "btp"}
	resp := &fwresource.MetadataResponse{}
	rs.Metadata(context.Background(), req, resp)

	assert.Equal(t, "btp_subaccount_service_broker", resp.TypeName)
}

func TestSubaccountServiceBrokerSchema(t *testing.T) {
	rs := NewSubaccountServiceBrokerResource().(*subaccountServiceBrokerResource)

	req := fwresource.SchemaRequest{}
	resp := &fwresource.SchemaResponse{}
	rs.Schema(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, int64(1), resp.Schema.Version)

	attrs := resp.Schema.Attributes

	for _, name := range []string{
		"subaccount_id", "id", "name", "description", "url",
		"username", "password", "cert", "key",
		"created_date", "last_modified", "ready",
	} {
		assert.Contains(t, attrs, name, "missing attribute: %s", name)
	}

	assert.True(t, attrs["subaccount_id"].IsRequired(), "subaccount_id should be required")
	assert.True(t, attrs["name"].IsRequired(), "name should be required")
	assert.True(t, attrs["url"].IsRequired(), "url should be required")

	assert.True(t, attrs["id"].IsComputed(), "id should be computed")
	assert.True(t, attrs["created_date"].IsComputed(), "created_date should be computed")
	assert.True(t, attrs["last_modified"].IsComputed(), "last_modified should be computed")
	assert.True(t, attrs["ready"].IsComputed(), "ready should be computed")

	assert.True(t, attrs["description"].IsOptional(), "description should be optional")
	assert.True(t, attrs["username"].IsOptional(), "username should be optional")
	assert.True(t, attrs["password"].IsOptional(), "password should be optional")
	assert.True(t, attrs["cert"].IsOptional(), "cert should be optional")
	assert.True(t, attrs["key"].IsOptional(), "key should be optional")

	_, hasMtls := attrs["mtls"]
	assert.False(t, hasMtls, "v1 schema must not contain the mtls attribute")
}

func TestSubaccountServiceBrokerIdentitySchema(t *testing.T) {
	rs := NewSubaccountServiceBrokerResource().(*subaccountServiceBrokerResource)

	req := fwresource.IdentitySchemaRequest{}
	resp := &fwresource.IdentitySchemaResponse{}
	rs.IdentitySchema(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, resp.IdentitySchema.Attributes, 2)
	assert.Contains(t, resp.IdentitySchema.Attributes, "subaccount_id")
	assert.Contains(t, resp.IdentitySchema.Attributes, "id")
}

func TestSubaccountServiceBrokerConfigure(t *testing.T) {
	t.Run("nil ProviderData leaves cli unset", func(t *testing.T) {
		rs := &subaccountServiceBrokerResource{}
		req := fwresource.ConfigureRequest{ProviderData: nil}
		resp := &fwresource.ConfigureResponse{}

		rs.Configure(context.Background(), req, resp)

		assert.Nil(t, rs.cli)
		assert.False(t, resp.Diagnostics.HasError())
	})
}

func TestSubaccountServiceBrokerValueFrom(t *testing.T) {
	createdAt := time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 3, 16, 12, 0, 0, 0, time.UTC)

	broker := servicemanager.ServiceBrokerResponseObject{
		Id:          "broker-id-123",
		Name:        "my-broker",
		Description: "My test broker",
		BrokerUrl:   "https://broker.example.com",
		Ready:       true,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}

	result := subaccountServiceBrokerValueFrom(context.Background(), broker)

	assert.Equal(t, "broker-id-123", result.Id.ValueString())
	assert.Equal(t, "my-broker", result.Name.ValueString())
	assert.Equal(t, "My test broker", result.Description.ValueString())
	assert.Equal(t, "https://broker.example.com", result.Url.ValueString())
	assert.True(t, result.Ready.ValueBool())
	assert.False(t, result.CreatedDate.IsNull(), "CreatedDate should not be null")
	assert.False(t, result.LastModified.IsNull(), "LastModified should not be null")
	assert.True(t, result.SubaccountId.IsNull())
	assert.True(t, result.Username.IsNull())
	assert.True(t, result.Password.IsNull())
	assert.True(t, result.Cert.IsNull())
	assert.True(t, result.Key.IsNull())
}

func TestSubaccountServiceBrokerImportState_WrongFormat(t *testing.T) {
	rs := &subaccountServiceBrokerResource{}

	cases := []struct {
		name string
		id   string
	}{
		{"single part", "just-an-id"},
		{"three parts", "a,b,c"},
		{"empty subaccount_id", ",broker-id"},
		{"empty broker id", "subaccount-id,"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := fwresource.ImportStateRequest{ID: tc.id}
			resp := &fwresource.ImportStateResponse{}

			rs.ImportState(context.Background(), req, resp)

			assert.True(t, resp.Diagnostics.HasError(), "expected error for import ID %q", tc.id)
		})
	}
}

func TestSubaccountServiceBrokerUpgradeState(t *testing.T) {
	rs := &subaccountServiceBrokerResource{}

	upgraders := rs.UpgradeState(context.Background())

	assert.Len(t, upgraders, 1, "expected exactly one state upgrader")

	upgrader, ok := upgraders[0]
	assert.True(t, ok, "state upgrader for version 0 must exist")
	assert.NotNil(t, upgrader.PriorSchema, "PriorSchema must not be nil")
	assert.NotNil(t, upgrader.StateUpgrader, "StateUpgrader func must not be nil")

	_, hasMtls := upgrader.PriorSchema.Attributes["mtls"]
	assert.True(t, hasMtls, "v0 PriorSchema must contain the mtls attribute")

	for _, name := range []string{"subaccount_id", "id", "name", "description", "url",
		"username", "password", "cert", "key", "created_date", "last_modified", "ready"} {
		assert.Contains(t, upgrader.PriorSchema.Attributes, name, "v0 schema missing attribute: %s", name)
	}
}
