data "aws_ami" "ubuntu" {
  most_recent = true
  owners      = ["099720109477"]

  filter {
    name   = "name"
    values = ["ubuntu/images/hvm-ssd-gp3/ubuntu-noble-24.04-amd64-server-*"]
  }
}

resource "aws_key_pair" "cluster" {
  key_name   = "pitstop-${var.environment}"
  public_key = var.ssh_public_key
}

resource "aws_placement_group" "storage" {
  name     = "pitstop-${var.environment}-storage"
  strategy = "spread"
}

resource "aws_instance" "storage" {
  count = var.storage_node_count

  ami                    = data.aws_ami.ubuntu.id
  instance_type          = var.storage_instance_type
  subnet_id              = aws_subnet.storage[count.index % length(aws_subnet.storage)].id
  vpc_security_group_ids = [aws_security_group.storage.id]
  key_name               = aws_key_pair.cluster.key_name
  monitoring             = true

  metadata_options {
    http_tokens                 = "required"
    http_endpoint               = "enabled"
    http_put_response_hop_limit = 1
  }

  root_block_device {
    volume_type = "gp3"
    volume_size = 200
    encrypted   = true
  }

  tags = {
    Name          = format("storage-%02d", count.index + 1)
    Role          = "ceph-osd"
    FailureDomain = aws_subnet.storage[count.index % length(aws_subnet.storage)].availability_zone
  }

  lifecycle {
    ignore_changes = [ami]
  }
}
