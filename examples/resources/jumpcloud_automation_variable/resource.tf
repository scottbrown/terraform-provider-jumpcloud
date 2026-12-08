# A variable that is not a secret. Its value is stored in state.
resource "jumpcloud_automation_variable" "package_name" {
  name        = "PACKAGE_NAME"
  description = "Package the install command downloads."
  value       = "example.pkg"
}

# A secret. The value comes from an ephemeral input variable and is sent
# through the write-only value_wo, so it is never stored in the plan or state.
variable "package_download_key" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "jumpcloud_automation_variable" "package_download_key" {
  name        = "PACKAGE_DOWNLOAD_KEY"
  description = "Token for the package server."
  secret      = true
  value_wo    = var.package_download_key

  # Increase this number to send a new value_wo to JumpCloud.
  value_wo_version = 1
}

# The command refers to the variables as {{name}}.
resource "jumpcloud_command" "install" {
  name                = "Install example package"
  command             = <<-EOT
    #!/bin/bash
    curl -H "Authorization: Bearer {{PACKAGE_DOWNLOAD_KEY}}" -o /tmp/pkg https://packages.example.com/{{PACKAGE_NAME}}
  EOT
  command_type        = "mac"
  templating_required = true
}
