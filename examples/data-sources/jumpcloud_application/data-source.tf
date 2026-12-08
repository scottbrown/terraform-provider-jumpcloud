data "jumpcloud_application" "finance" {
  id = "5f0c1234abcdef567890abcd"
}

# The connector settings are a JSON object.
output "finance_acs_url" {
  value = jsondecode(data.jumpcloud_application.finance.config).acsUrl
}
