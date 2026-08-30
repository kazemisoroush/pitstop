resource "aws_vpc" "cluster" {
  cidr_block           = var.vpc_cidr_block
  enable_dns_hostnames = true
  enable_dns_support   = true

  tags = { Name = "pitstop-${var.environment}" }
}

resource "aws_subnet" "public" {
  count = length(var.availability_zones)

  vpc_id            = aws_vpc.cluster.id
  availability_zone = var.availability_zones[count.index]
  cidr_block        = cidrsubnet(var.vpc_cidr_block, 8, count.index)

  tags = {
    Name = "pitstop-${var.environment}-public-${var.availability_zones[count.index]}"
    Tier = "public"
  }
}

resource "aws_subnet" "storage" {
  count = length(var.availability_zones)

  vpc_id            = aws_vpc.cluster.id
  availability_zone = var.availability_zones[count.index]
  cidr_block        = cidrsubnet(var.vpc_cidr_block, 8, count.index + length(var.availability_zones))

  tags = {
    Name = "pitstop-${var.environment}-storage-${var.availability_zones[count.index]}"
    Tier = "storage"
  }
}

resource "aws_internet_gateway" "cluster" {
  vpc_id = aws_vpc.cluster.id

  tags = { Name = "pitstop-${var.environment}" }
}

resource "aws_route_table" "public" {
  vpc_id = aws_vpc.cluster.id

  route {
    cidr_block = "0.0.0.0/0"
    gateway_id = aws_internet_gateway.cluster.id
  }

  tags = { Name = "pitstop-${var.environment}-public" }
}

resource "aws_route_table_association" "public" {
  count = length(aws_subnet.public)

  subnet_id      = aws_subnet.public[count.index].id
  route_table_id = aws_route_table.public.id
}

resource "aws_security_group" "storage" {
  name        = "pitstop-${var.environment}-storage"
  description = "Ceph storage nodes. Cluster traffic stays inside the VPC."
  vpc_id      = aws_vpc.cluster.id

  tags = { Name = "pitstop-${var.environment}-storage" }
}

resource "aws_vpc_security_group_ingress_rule" "storage_cluster_traffic" {
  security_group_id            = aws_security_group.storage.id
  referenced_security_group_id = aws_security_group.storage.id
  ip_protocol                  = "-1"
  description                  = "Replication, heartbeats and recovery between OSDs."
}

resource "aws_vpc_security_group_ingress_rule" "storage_administration" {
  for_each = toset(var.allowed_administration_cidr_blocks)

  security_group_id = aws_security_group.storage.id
  cidr_ipv4         = each.value
  from_port         = 22
  to_port           = 22
  ip_protocol       = "tcp"
  description       = "Administrative access from a known range only."
}

resource "aws_vpc_security_group_egress_rule" "storage_outbound" {
  security_group_id = aws_security_group.storage.id
  cidr_ipv4         = "0.0.0.0/0"
  ip_protocol       = "-1"
  description       = "Package and image pulls."
}
