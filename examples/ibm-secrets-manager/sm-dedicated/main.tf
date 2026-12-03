provider "ibm" {
  region           = var.sm_region
  ibmcloud_api_key = var.ibmcloud_api_key
  ibmcloud_timeout = var.ibmcloud_timeout
}

data "ibm_resource_group" "group" {
  name = var.resource_group_name
}
