resource "jumpcloud_password_policy" "example" {
  name                               = "Strong Password Policy"
  enable_min_length                  = true
  min_length                         = 12
  needs_uppercase                    = true
  needs_lowercase                    = true
  needs_numeric                      = true
  needs_symbolic                     = true
  enable_password_expiration_in_days = true
  password_expiration_in_days        = 90
  enable_max_login_attempts          = true
  max_login_attempts                 = 5
  enable_lockout_time_in_seconds     = true
  lockout_time_in_seconds            = 300
  precedence                         = 1

  group_ids = ["5f0c1b2a3d4e5f6a7b8c9d11"]
}
