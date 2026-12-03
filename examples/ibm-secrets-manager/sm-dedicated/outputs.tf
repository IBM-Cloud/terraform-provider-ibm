output "sm_details" {
  value = ibm_resource_instance.sm_instance.service_endpoints
}

output "icd_connection" {
  value     = ibm_resource_key.db_credentials.credentials
  sensitive = true
}

# DEBUGGING ONLY: requires the vault_generic_secret.db_creds data source in vault.tf.
# Exposes the Vault-generated credentials in state. Remove when done.
# output "db_username" {
#   value     = data.vault_generic_secret.db_creds.data["username"]
#   sensitive = true
# }
# output "db_password" {
#   value     = data.vault_generic_secret.db_creds.data["password"]
#   sensitive = true
# }

output "connection_url" {
  value     = local.connection_url
  sensitive = true
}
