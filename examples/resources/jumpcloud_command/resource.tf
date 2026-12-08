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

# A script that takes a secret at run time. JumpCloud replaces the
# {{package_download_key}} placeholder when the command runs, so the
# configuration holds no credential. Placeholders need
# templating_required = true.
resource "jumpcloud_command" "templated" {
  name                = "Install example package"
  command             = <<-EOT
    #!/bin/bash
    curl -H "Authorization: Bearer {{package_download_key}}" -o /tmp/example.pkg https://packages.example.com/example.pkg
    installer -pkg /tmp/example.pkg -target /
  EOT
  command_type        = "mac"
  user                = "root"
  templating_required = true
}

# A command with a description, a queue timeout, files and command runners.
resource "jumpcloud_command" "deploy" {
  name                 = "Deploy agent"
  description          = "Installs the monitoring agent."
  command              = <<-EOT
    #!/bin/bash
    bash ./install.sh
  EOT
  command_type         = "linux"
  time_to_live_seconds = 3600
  files                = ["5f0c1b2a3d4e5f6a7b8c9d0f"]
  command_runners      = ["5f0c1b2a3d4e5f6a7b8c9d10"]
}
