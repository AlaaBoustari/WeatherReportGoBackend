terraform {
  required_version = ">= 1.10"

  backend "s3" {
    bucket       = "weatherreport-tfstate-14122026-eu-west-1"
    key          = "weatherreport/dev/terraform.tfstate"
    region       = "eu-west-1"
    use_lockfile = true
  }
}
