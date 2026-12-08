# Create a service binding without storing credentials in Terraform state.
# Use btp_subaccount_service_binding_credentials (ephemeral) to fetch credentials at runtime.
resource "btp_subaccount_service_binding_wo_credentials" "my_binding" {
  subaccount_id       = "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f"
  service_instance_id = "8911491d-0e1d-425d-a233-785512602d6f"
  name                = "my binding"
}

# Create a parameterized service binding without storing credentials in Terraform state.
resource "btp_subaccount_service_binding_wo_credentials" "my_parameterized_binding" {
  subaccount_id       = "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f"
  service_instance_id = "8911491d-0e1d-425d-a233-785512602d6f"
  name                = "my parameterized binding"
  parameters = jsonencode({
    param_a = ""
    param_b = ""
  })
}
