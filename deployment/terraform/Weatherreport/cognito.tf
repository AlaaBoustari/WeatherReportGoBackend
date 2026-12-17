terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }
}

provider "aws" {
  region = "eu-west-1"
}

variable "cognito_domain_prefix" {
  description = "Le prefix for the login domain."
  type        = string
}

resource "aws_cognito_user_pool" "app" {
  name                     = "weatherreport-dev"
  username_attributes      = ["email"]
  auto_verified_attributes = ["email"]
}

resource "aws_cognito_user_pool_domain" "app" {
  domain                = var.cognito_domain_prefix
  user_pool_id          = aws_cognito_user_pool.app.id
  managed_login_version = 2
}

resource "aws_cognito_user_pool_client" "browser" {
  name         = "weatherreport-browser-dev"
  user_pool_id = aws_cognito_user_pool.app.id

  allowed_oauth_flows_user_pool_client = true
  allowed_oauth_flows                  = ["code"]
  allowed_oauth_scopes                 = ["openid", "email"]
  supported_identity_providers         = ["COGNITO"]

  callback_urls = ["http://localhost:4200/auth/callback"]
  logout_urls   = ["http://localhost:4200/"]
}

resource "aws_cognito_managed_login_branding" "browser" {
  user_pool_id                = aws_cognito_user_pool.app.id
  client_id                   = aws_cognito_user_pool_client.browser.id
  use_cognito_provided_values = true
}

output "cognito_issuer" {
  value = "https://${aws_cognito_user_pool.app.endpoint}"
}

output "cognito_client_id" {
  value = aws_cognito_user_pool_client.browser.id
}

output "cognito_login_url" {
  value = "https://${aws_cognito_user_pool_domain.app.domain}.auth.${aws_cognito_user_pool_domain.app.region}.amazoncognito.com"
}
