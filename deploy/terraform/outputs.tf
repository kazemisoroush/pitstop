output "storage_node_private_addresses" {
  description = "Private addresses of every storage node, for the Ansible inventory."
  value       = aws_instance.storage[*].private_ip
}

output "storage_node_names" {
  description = "Node names, which must match the names in the CephCluster manifest."
  value       = aws_instance.storage[*].tags.Name
}

output "failure_domain_count" {
  description = "How many zones the storage nodes are spread over, which caps the widest usable erasure code stripe."
  value       = length(distinct(aws_instance.storage[*].availability_zone))
}

output "vpc_id" {
  description = "Identifier of the cluster network."
  value       = aws_vpc.cluster.id
}
