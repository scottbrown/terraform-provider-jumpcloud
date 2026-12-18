# Give one user access to a single device, with sudo that asks for a password.
resource "jumpcloud_user_association" "build_server" {
  user_id     = jumpcloud_user.alice.id
  target_type = "system"
  target_id   = "64a1b2c3d4e5f6a7b8c9d0e1"

  sudo = {
    enabled          = true
    without_password = false
  }
}

# Give one user access to an application without a user group.
resource "jumpcloud_user_association" "payroll" {
  user_id     = jumpcloud_user.alice.id
  target_type = "application"
  target_id   = jumpcloud_application.payroll.id
}
