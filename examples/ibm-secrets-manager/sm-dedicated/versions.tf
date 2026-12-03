terraform {
  required_version = ">= 1.10"
  required_providers {
    ibm = {
      source  = "IBM-Cloud/ibm"
      version = ">= 2.10.1"
    }
    vault = {
      source  = "hashicorp/vault"
      version = "~> 5.0.0"
    }

  }
}
