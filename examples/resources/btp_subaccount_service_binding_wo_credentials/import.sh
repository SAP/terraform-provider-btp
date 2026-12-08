# terraform import btp_subaccount_service_binding_wo_credentials.<resource_name> <subaccount_id>,<service_binding_id>

terraform import btp_subaccount_service_binding_wo_credentials.my_binding 6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f,910e9a7d-0fb4-4428-a813-56550e683579

# terraform import using id attribute in import block

import {
  to = btp_subaccount_service_binding_wo_credentials.<resource_name>
  id = "<subaccount_id>,<service_binding_id>"
}

import {
  to = btp_subaccount_service_binding_wo_credentials.<resource_name>
  identity = {
    subaccount_id = "<subaccount_id>"
    id            = "<service_binding_id>"
  }
}

