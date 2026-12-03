# Configure Vault Database Secrets Engine for IBM Cloud Databases (ICD)

This Terraform project provisions an IBM Cloud Databases (ICD) for PostgreSQL Gen2 instance and an IBM Cloud Secrets Manager (SM) instance, then configures a Vault database secrets engine (connection and role) on the SM Vault-compatible API. Short-lived, read-only database credentials can then be generated dynamically from Vault.

---

## Architecture Overview

The Terraform configuration creates and configures the following resources:

- **ICD PostgreSQL Gen2 instance**: `<basename>-postgres-gen2`, plan `standard-gen2`, PostgreSQL 18 in `icd_region` (default `ca-mon`), with private service endpoints, 2 members, 10 GB disk and host flavor `bx3d.4x20` (`ibm_database.postgres_gen2` in [`icd.tf`](icd.tf)).
- **ICD Credentials**: A resource key with the `Manager` role and private service endpoints on the ICD instance (`ibm_resource_key.db_credentials`), used by Vault to manage database users.
- **Secrets Manager instance**: A `dedicated` plan Secrets Manager instance in `sm_region` (default `us-south`) (`ibm_resource_instance.sm_instance`), plus an admin token used to authenticate the Vault provider (`ibm_sm_admin_token`).
- **Service-to-Service Authorization**: An IAM authorization policy that gives Secrets Manager the `Viewer` and `Authorization Delegator` roles on the ICD instance (`ibm_iam_authorization_policy.sm_to_icd`).
- **SM Destination**: A destination of type `ibm_cloud_database` named `pg-destination` that points at the ICD instance (`ibm_sm_destination`). It depends on the authorization policy above.
- **Vault Database Secrets Engine**: A `database` mount (`postgres-engine`), a connection to the ICD instance that is verified when created and uses the `postgresql-database-plugin` plugin, and a role that creates users with `SELECT` access on all tables in the `public` schema (`vault_mount`, `vault_database_secret_backend_connection`, `vault_database_secret_backend_role`).
- **Ephemeral credentials**: An ephemeral `vault_database_secret` that reads credentials from the role without storing them in state.

The Vault provider address and token are taken from the Secrets Manager instance created by this configuration (`data.ibm_sm_instance` public `vault_api` endpoint and `ibm_sm_admin_token`), so no Vault address or token needs to be supplied. The Vault provider uses the `admin` namespace.

The username and password are read from the resource key's `connection.postgres.authentication` block. The Vault connection URL is composed in [`locals.tf`](locals.tf) from the `scheme`, `hosts[0]`, `database` and `query_options.sslmode` fields of `connection.postgres`, with the literal `{{username}}` and `{{password}}` placeholders that Vault fills in.

### Project Structure

| File | Contents |
| :--- | :--- |
| [`main.tf`](main.tf) | Default IBM provider (region `sm_region`) and the resource group data source. |
| [`secrets_manager.tf`](secrets_manager.tf) | SM-to-ICD authorization policy, Secrets Manager instance, admin token, and SM destination. |
| [`icd.tf`](icd.tf) | ICD PostgreSQL Gen2 instance and the ICD resource key. |
| [`vault.tf`](vault.tf) | Vault provider, database secrets engine mount, connection, role, and ephemeral credentials. |
| [`locals.tf`](locals.tf) | Resource key credentials (`pg`), username/password, Vault role name, role creation and revocation statements, and connection URL construction. |
| [`variables.tf`](variables.tf) | Input variables. |
| [`outputs.tf`](outputs.tf) | Outputs, including debugging outputs. |
| [`versions.tf`](versions.tf) | Terraform and provider version constraints. |

---

## Prerequisites

Before deploying this configuration, ensure you have:

1. **Terraform**: Version `>= 1.10` installed ([Download Terraform](https://www.terraform.io/downloads)). Terraform 1.10 is required for the ephemeral resource in [`vault.tf`](vault.tf).
2. **IBM Cloud API Key**: An API key with permissions to create ICD and Secrets Manager instances, resource keys, SM destinations, and IAM authorization policies (`ibmcloud iam api-key-create`).
3. **Resource group**: The resource group named by `resource_group_name` must exist (default: `Default`).

### Providers

Defined in [`versions.tf`](versions.tf):

| Provider | Source | Version |
| :--- | :--- | :--- |
| IBM Cloud | `IBM-Cloud/ibm` | `>= 2.10.1` |
| Vault | `hashicorp/vault` | `~> 5.0.0` |

---

## Input Variables

| Variable | Description | Type | Default | Required |
| :--- | :--- | :--- | :--- | :--- |
| `ibmcloud_api_key` | IBM Cloud API key for authentication. | `string` (sensitive) | — | Yes |
| `resource_group_name` | Name of the target IBM Cloud resource group. | `string` | `"Default"` | No |
| `basename` | Prefix used for naming created resources. | `string` | `"tf-icd"` | No |
| `icd_region` | IBM Cloud region for the ICD instance. | `string` | `"ca-mon"` | No |
| `sm_region` | IBM Cloud region for the Secrets Manager instance (also the default IBM provider region). | `string` | `"us-south"` | No |
| `ibmcloud_timeout` | Timeout for IBM Cloud API operations (seconds). | `number` | `900` | No |

---

## Outputs

| Output | Description |
| :--- | :--- |
| `sm_details` | Service endpoints of the Secrets Manager instance. |
| `connection_url` | (Sensitive) Connection URL passed to the Vault connection. See [Debugging](#debugging). |
| `icd_connection` | (Sensitive) All credentials of the ICD resource key. Debugging output. |

See [Debugging](#debugging) for how to read the sensitive outputs.

---

## Getting Started

### 1. Configure Variables

Create or edit your `terraform.tfvars` file:

```hcl
ibmcloud_api_key    = "<YOUR_IBM_CLOUD_API_KEY>"
resource_group_name = "Default"
basename            = "tf-icd"
icd_region          = "ca-mon"
sm_region           = "us-south"

```

> **Security Tip**: Avoid committing sensitive values (API key) to source control. Alternatively, you can export them via environment variables:
> ```bash
> export TF_VAR_ibmcloud_api_key="<YOUR_IBM_CLOUD_API_KEY>"
> ```

### 2. Initialize Terraform

Initialize the working directory to download the IBM Cloud and Vault provider plugins:

```bash
terraform init
```

### 3. Review Execution Plan

Generate and inspect the execution plan:

```bash
terraform plan
```

### 4. Deploy Infrastructure

Apply the configuration to create the ICD instance, Secrets Manager instance, authorization policy, and Vault database configuration:

```bash
terraform apply
```

> **Note**: The Vault provider is configured from the Secrets Manager instance and admin token created in the same configuration. If the first apply fails because the Vault provider cannot be configured yet, create the Secrets Manager resources first and then apply the rest:
> ```bash
> terraform apply -target=ibm_sm_admin_token.sm_admin_token -target=ibm_database.postgres_gen2
> terraform apply
> ```

### 5. Generate Dynamic Credentials

Request credentials from the Vault role created by this configuration (`<basename>-postgres-role`, mounted at `postgres-engine`). Use the Vault address from the Secrets Manager instance (`terraform output sm_details`) and the `admin` namespace:

```bash
export VAULT_ADDR="<SM_VAULT_API_ADDRESS>"
export VAULT_TOKEN="<VAULT_TOKEN>"
export VAULT_NAMESPACE="admin"
vault read postgres-engine/creds/<basename>-postgres-role
```

The role grants `SELECT` on all tables in the `public` schema.

---

## Debugging

If the Vault connection or role fails (for example, Vault cannot connect to the database or credential generation errors), inspect the values Terraform passes to Vault. Sensitive outputs are redacted in the normal output listing, so read them explicitly:

```bash
terraform output -raw connection_url
terraform output -json icd_connection
```

What to check:

- **`connection_url`**: it should contain the literal `{{username}}` and `{{password}}` placeholders that Vault fills in. It is built in [`locals.tf`](locals.tf) from the `scheme`, `hosts[0]`, `database` and `query_options.sslmode` fields of `connection.postgres`; if any of them is missing from the credentials, Terraform fails with an error.
- **`icd_connection`**: confirm the `connection.postgres` object exists and its `authentication` block holds the username and password used by Vault.

> **Warning**: These outputs expose database credentials in your terminal. Because the resource key credentials are stored in `terraform.tfstate` regardless, protect the state file, do not share output values, and remove any debugging outputs you no longer need from [`outputs.tf`](outputs.tf).

### Viewing the Vault-generated credentials

The ephemeral `vault_database_secret.db_user_credentials` in [`vault.tf`](vault.tf) cannot be exposed through an output: ephemeral values are never stored in state, and Terraform rejects them in a root module `output`. To see the username and password Vault generates, use one of these:

1. **Vault CLI (recommended)**: see [Generate Dynamic Credentials](#5-generate-dynamic-credentials). Credentials stay out of Terraform state.
2. **Debug data source and outputs (temporary)**: uncomment the `data "vault_generic_secret" "db_creds"` block in [`vault.tf`](vault.tf) and the `db_username` and `db_password` outputs in [`outputs.tf`](outputs.tf), then run:

   ```bash
   terraform apply
   terraform output -raw db_username
   terraform output -raw db_password
   ```

   > **Warning**: Unlike the ephemeral resource, the data source stores the generated username and password in plaintext in `terraform.tfstate`, and it creates a new Vault lease and database user on every plan or apply. Use it only for debugging, then re-comment the block and outputs and run `terraform apply` again so the values are removed from state.

---

## Security Considerations

- **Secrets Management**: Never commit `terraform.tfstate` or `terraform.tfvars` files containing plain API keys to public repositories. The ICD `Manager` credentials and the Secrets Manager admin token are stored in Terraform state.
- **Vault endpoint**: The Vault provider uses the public `vault_api` endpoint of the Secrets Manager instance. Restrict access to the Terraform runner and the admin token accordingly.

---

## Cleanup

To destroy all provisioned resources and avoid recurring charges:

```bash
terraform destroy
```
