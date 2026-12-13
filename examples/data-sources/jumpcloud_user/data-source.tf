# Look up a user by username, email or id. Exactly one is required.
data "jumpcloud_user" "by_username" {
  username = "jdoe"
}

data "jumpcloud_user" "by_email" {
  email = "jdoe@example.com"
}
