resource "ibm_resource_instance" "sm_instance" {
  name              = "${var.basename}-secrets-manager"
  service           = "secrets-manager"
  plan              = "dedicated"
  location          = var.sm_region
  resource_group_id = data.ibm_resource_group.group.id
  parameters = {
    service-endpoints = "public-and-private"
  }
}

# Service-to-service authorization: Secrets Manager → ICD instance
# Grants Secrets Manager the Viewer and Authorization Delegator roles on the
# ICD instance so it can manage database credentials.
resource "ibm_iam_authorization_policy" "sm_to_icd" {
  source_service_name         = "secrets-manager"
  source_resource_instance_id = ibm_resource_instance.sm_instance.guid
  target_service_name         = ibm_database.postgres_gen2.service
  target_resource_instance_id = ibm_database.postgres_gen2.guid
  roles                       = ["Viewer", "Authorization Delegator"]
}

# Used by the Vault provider to find the SM Vault API address.
data "ibm_sm_instance" "sm_instance_data" {
  instance_id = ibm_resource_instance.sm_instance.guid
}

# Used by the Vault provider to authenticate.
resource "ibm_sm_admin_token" "sm_admin_token" {
  instance_id = ibm_resource_instance.sm_instance.guid
}

resource "ibm_sm_destination" "sm_destination_instance" {
  crn         = ibm_database.postgres_gen2.id
  description = "Production PostgreSQL database"
  instance_id = ibm_resource_instance.sm_instance.guid
  name        = "pg-destination"
  type        = "ibm_cloud_database"

  depends_on = [ibm_iam_authorization_policy.sm_to_icd]
}
