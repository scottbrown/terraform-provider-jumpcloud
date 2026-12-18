# Give every member of a user group access to the devices in a system group.
resource "jumpcloud_user_group_association" "engineering_laptops" {
  user_group_id = jumpcloud_user_group.engineering.id
  target_type   = "system_group"
  target_id     = jumpcloud_system_group.engineering_laptops.id
}

# Let the members of a user group authenticate through a RADIUS server.
resource "jumpcloud_user_group_association" "vpn" {
  user_group_id = jumpcloud_user_group.engineering.id
  target_type   = "radius_server"
  target_id     = "64a1b2c3d4e5f6a7b8c9d0e1"
}
