variable "region" {
  description = "Region the cluster is built in."
  type        = string
  default     = "ap-southeast-2"
}

variable "environment" {
  description = "Environment name, used in every resource name and tag."
  type        = string

  validation {
    condition     = contains(["development", "staging", "production"], var.environment)
    error_message = "Environment must be development, staging or production."
  }
}

variable "vpc_cidr_block" {
  description = "Address range for the cluster network."
  type        = string
  default     = "10.42.0.0/16"
}

variable "availability_zones" {
  description = "Zones the storage nodes are spread across, which becomes the CRUSH failure domain."
  type        = list(string)
  default     = ["ap-southeast-2a", "ap-southeast-2b", "ap-southeast-2c"]
}

variable "storage_node_count" {
  description = "Number of Ceph storage nodes. Must leave headroom over the widest erasure code stripe."
  type        = number
  default     = 8

  validation {
    condition     = var.storage_node_count >= 8
    error_message = "A k=4 m=2 pool needs six hosts to place and eight to survive maintenance."
  }
}

variable "storage_instance_type" {
  description = "Instance type for storage nodes. Must have local NVMe."
  type        = string
  default     = "i4i.4xlarge"
}

variable "control_plane_node_count" {
  description = "Number of Kubernetes control plane nodes."
  type        = number
  default     = 3
}

variable "control_plane_instance_type" {
  description = "Instance type for the Kubernetes control plane."
  type        = string
  default     = "m6i.xlarge"
}

variable "allowed_administration_cidr_blocks" {
  description = "Address ranges allowed to reach the nodes over SSH. Never leave this open to the world."
  type        = list(string)

  validation {
    condition     = !contains(var.allowed_administration_cidr_blocks, "0.0.0.0/0")
    error_message = "Administration access must never be open to the whole internet."
  }
}

variable "ssh_public_key" {
  description = "Public key installed on every node."
  type        = string
}
