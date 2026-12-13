resource "jumpcloud_user" "example" {
  username   = "jdoe"
  email      = "jdoe@example.com"
  firstname  = "Jane"
  lastname   = "Doe"
  job_title  = "Security Analyst"
  department = "Security"

  # A staged user gets no activation email until you set state to ACTIVATED.
  state = "STAGED"

  attributes = [
    { name = "team", value = "secops" },
  ]

  phone_numbers = [
    { type = "work", number = "+1 403 555 0100" },
  ]
}

# A user with an initial password. password_wo is write-only: Terraform
# sends it to JumpCloud and never stores it. Change password_wo_version to
# send a new one. Requires Terraform 1.11 or later.
variable "initial_password" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "jumpcloud_user" "with_password" {
  username            = "asmith"
  email               = "asmith@example.com"
  password_wo         = var.initial_password
  password_wo_version = 1
}
