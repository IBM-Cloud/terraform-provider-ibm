resource "ibm_database" "postgres_gen2" {
  name              = "${var.basename}-postgres-gen2"
  plan              = "standard-gen2"
  location          = var.icd_region
  service           = "databases-for-postgresql"
  resource_group_id = data.ibm_resource_group.group.id

  version = "18"

  service_endpoints = "private"

  group {
    group_id = "member"
    members {
      allocation_count = 2
    }
    disk {
      allocation_mb = 10240 # 10 GB
    }
    host_flavor {
      id = "bx3d.4x20"
    }
  }
}

# Credentials for Gen2 instance via resource key
resource "ibm_resource_key" "db_credentials" {
  name                 = "${var.basename}-credentials"
  resource_instance_id = ibm_database.postgres_gen2.id
  parameters           = { "role_crn" = "crn:v1:bluemix:public:iam::::serviceRole:Manager", "service-endpoints" = "private" }
}
