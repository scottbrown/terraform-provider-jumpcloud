# SAML application
resource "jumpcloud_application" "finance" {
  name          = "finance-portal"
  display_label = "Finance Portal"
  sso_url       = "https://finance.example.com/sso"

  logo = {
    url = "https://finance.example.com/logo.png"
  }

  sso = {
    type         = "saml"
    sp_entity_id = "https://finance.example.com/saml/metadata"
    acs_url      = "https://finance.example.com/saml/acs"
  }
}

# OIDC application with SCIM provisioning
resource "jumpcloud_application" "wiki" {
  name          = "wiki"
  display_label = "Company Wiki"

  sso = {
    type          = "oidc"
    redirect_uris = ["https://wiki.example.com/oauth/callback"]
  }

  provision = {
    enabled  = true
    type     = "scim"
    base_url = "https://wiki.example.com/scim/v2"
    token    = var.wiki_scim_token
  }
}

# Catalog SAML connector configured through config
resource "jumpcloud_application" "custom" {
  name          = "custom-saml"
  display_label = "Custom SAML App"
  description   = "Internal SAML application"
  learn_more    = "https://docs.example.com/sso"

  config = jsonencode({
    acsUrl     = { value = "https://custom.example.com/saml/acs" }
    spEntityId = { value = "https://custom.example.com/saml/metadata" }
  })
}
