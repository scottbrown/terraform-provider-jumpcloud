resource "jumpcloud_approval_flow" "example" {
  name          = "Request Production Access"
  description   = "Request temporary access to production systems"
  approval_type = "manual"
  resource_id   = jumpcloud_user_group.prod_access.id
  resource_type = "user_group"
  status        = "active"

  # Grant access for one hour. Durations are ISO 8601, such as PT1H or P1D.
  time_based_access = true
  ttl_config        = "TTL_CONFIG_FIXED_DURATION"
  fixed_duration    = "PT1H"

  non_admin_approval = false
  slack_enabled      = true

  visible_to = [jumpcloud_user_group.engineering.id]

  approvers = [
    {
      resource_type = "user_group"
      resource_id   = jumpcloud_user_group.prod_approvers.id
      order         = 1
      require_all   = false
    },
  ]
}
