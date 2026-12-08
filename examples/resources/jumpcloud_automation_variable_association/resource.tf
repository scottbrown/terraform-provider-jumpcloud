resource "jumpcloud_automation_variable_association" "example" {
  variable_id = jumpcloud_automation_variable.package_download_key.id
  command_id  = jumpcloud_command.install.id
}
