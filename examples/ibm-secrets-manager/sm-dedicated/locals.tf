locals {
  pg = jsondecode(ibm_resource_key.db_credentials.credentials_json).connection.postgres

  username = local.pg.authentication.username
  password = local.pg.authentication.password

  vault_role_name = "${var.basename}-postgres-role"

  creation_statements   = ["CREATE USER \"{{name}}\" WITH LOGIN PASSWORD '{{password}}' VALID UNTIL '{{expiration}}'; GRANT SELECT ON ALL TABLES IN SCHEMA public TO \"{{name}}\";"]
  revocation_statements = ["REVOKE ALL PRIVILEGES ON ALL TABLES IN SCHEMA public FROM \"{{name}}\"; DROP USER IF EXISTS \"{{name}}\";"]

  # Vault fills in {{username}} and {{password}} when it connects.
  connection_url = "${local.pg.scheme}://{{username}}:{{password}}@${local.pg.hosts[0].hostname}:${local.pg.hosts[0].port}/${local.pg.database}?sslmode=${local.pg.query_options.sslmode}"
}
