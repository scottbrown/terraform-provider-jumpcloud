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
