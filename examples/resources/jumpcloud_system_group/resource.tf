# Static system group
resource "jumpcloud_system_group" "production" {
  name        = "Production Servers"
  description = "All production systems"
}

# Dynamic system group (auto-populated based on OS)
resource "jumpcloud_system_group" "mac_devices" {
  name              = "Mac Devices"
  description       = "Automatically includes all macOS systems"
  membership_method = "DYNAMIC_AUTOMATED"

  member_query = jsonencode({
    queryType = "FilterQuery"
    filters   = ["os:$eq:Mac OS X"]
  })

  member_query_exemptions = [
    { id = "5f0c1b2a3d4e5f6a7b8c9d0e", type = "system" },
  ]
  member_suggestions_notify = true
  email                     = "it@example.com"
}
