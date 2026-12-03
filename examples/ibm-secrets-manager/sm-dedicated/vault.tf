# Create the vault provider with the address from the SM instance
provider "vault" {
  address   = data.ibm_sm_instance.sm_instance_data.endpoints[0].public[0].vault_api
  namespace = "admin"
  token     = ibm_sm_admin_token.sm_admin_token.token
}

# Mount a database secrets engine at a path named for the DB flavor
resource "vault_mount" "db" {
  path = "postgres-engine"
  type = "database"
}

# Create the connection
resource "vault_database_secret_backend_connection" "db_connection" {
  backend           = vault_mount.db.path
  name              = "${var.basename}-postgres-connection"
  allowed_roles     = [local.vault_role_name]
  verify_connection = true
  plugin_name       = "postgresql-database-plugin"

  postgresql {
    connection_url = local.connection_url
    username       = local.username
    password       = local.password
  }
}

# Create the role
resource "vault_database_secret_backend_role" "role" {
  backend               = vault_mount.db.path
  name                  = local.vault_role_name
  db_name               = vault_database_secret_backend_connection.db_connection.name
  creation_statements   = local.creation_statements
  revocation_statements = local.revocation_statements
}

# Generate credentials
ephemeral "vault_database_secret" "db_user_credentials" {
  mount    = vault_mount.db.path
  name     = vault_database_secret_backend_role.role.name
  mount_id = vault_mount.db.id
}

# DEBUGGING ONLY: uncomment together with the db_username/db_password outputs in outputs.tf.
# Unlike the ephemeral resource above, this stores the generated username and password in
# plaintext in terraform.tfstate, and creates a new Vault lease/database user on every refresh.
# data "vault_generic_secret" "db_creds" {
#   path = "${vault_mount.db.path}/creds/${vault_database_secret_backend_role.role.name}"
# }

