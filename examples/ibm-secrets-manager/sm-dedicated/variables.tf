variable "ibmcloud_api_key" {
  description = "IBM Cloud API key used to authenticate with the IBM provider."
  type        = string
  sensitive   = true
}

variable "resource_group_name" {
  description = "Name of the IBM Cloud resource group to deploy resources into."
  type        = string
  default     = "Default"
}

variable "ibmcloud_timeout" {
  description = "Timeout for IBM Cloud API operations in seconds."
  type        = number
  default     = 900
}

variable "basename" {
  description = "Prefix used for naming created resources."
  type        = string
  default     = "tf-icd"
}

variable "icd_region" {
  description = "IBM Cloud region for the ICD instance."
  type        = string
  default     = "ca-mon"
}

variable "sm_region" {
  description = "IBM Cloud region for the Secrets Manager instance (also the default IBM provider region)."
  type        = string
  default     = "us-south"
}
