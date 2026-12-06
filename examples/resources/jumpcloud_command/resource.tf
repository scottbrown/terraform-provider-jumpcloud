resource "jumpcloud_command" "example" {
  name         = "Security Posture Check"
  command      = <<-EOT
    #!/bin/bash
    echo "Checking security posture..."
  EOT
  command_type = "linux"
  user         = "root"
  sudo         = true
  shell        = "bash"
  trigger      = "periodic"
  schedule     = "0 9 * * 1"
}

# Command with files, queue timeout and command runners
resource "jumpcloud_command" "deploy" {
  name                 = "Deploy agent"
  description          = "Installs the monitoring agent"
  command              = "bash ./install.sh\n"
  command_type         = "linux"
  time_to_live_seconds = 3600
  files                = ["5f0c1b2a3d4e5f6a7b8c9d0f"]
  command_runners      = ["5f0c1b2a3d4e5f6a7b8c9d10"]
}
