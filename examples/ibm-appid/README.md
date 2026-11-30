# IBM App ID example

This example provisions an IBM Cloud App ID service instance using `ibm_resource_instance`.

Set `IC_API_KEY` in your environment to an IBM Cloud API key with permission to
create service instances in the target resource group.

The defaults use the Lite plan in `us-south`. Check the
[App ID catalog](https://cloud.ibm.com/catalog/services/app-id) for availability
in your account. Set `name`, `plan`, or `location` when you run `terraform plan`
to override the defaults.

## Plan and provision

```shell
terraform init
terraform validate
terraform plan -out=appid.tfplan
```

Review the plan, then apply it to create the instance.

```shell
terraform apply appid.tfplan
```

## Destroy the instance

Use the same variable values if you overrode the defaults.

```shell
terraform destroy
```
