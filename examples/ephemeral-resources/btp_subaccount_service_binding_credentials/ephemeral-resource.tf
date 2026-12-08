# Note: Ephemeral resources require Terraform >= 1.10 and SAP BTP provider >= 1.29.

# Retrieve the credentials of a service binding at runtime without storing them in state.
# The credentials are only available in memory during the Terraform run.
ephemeral "btp_subaccount_service_binding_credentials" "my_binding_creds" {
  subaccount_id      = "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f"
  service_binding_id = "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
}
