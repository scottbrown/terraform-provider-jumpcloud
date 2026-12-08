# Static user group
resource "jumpcloud_user_group" "example" {
  name              = "Engineering"
  description       = "Engineering team members"
  email             = "engineering@example.com"
  membership_method = "STATIC"
}

# Dynamic user group with sudo, POSIX, LDAP and RADIUS attributes
resource "jumpcloud_user_group" "sre" {
  name              = "SRE"
  membership_method = "DYNAMIC_AUTOMATED"

  member_query = jsonencode({
    queryType = "Filter"
    filters   = ["department:$eq:SRE"]
  })

  member_query_exemptions = [
    { id = "5f0c1b2a3d4e5f6a7b8c9d0e", type = "user" },
  ]
  member_suggestions_notify = true

  attributes = {
    sudo = {
      enabled          = true
      without_password = false
    }
    posix_groups = [
      { id = 5001, name = "sre" },
    ]
    ldap_groups = ["sre"]
    radius_reply = [
      { name = "Filter-Id", value = "sre" },
    ]
    samba_enabled = true
  }
}

# User group with a custom attribute, for example to feed a SAML attribute statement
resource "jumpcloud_user_group" "aws_admins" {
  name = "AWS Admins"

  attributes = {
    custom_attributes = {
      ExampleRole = "arn:aws:iam::123456789012:role/example"
    }
  }
}
