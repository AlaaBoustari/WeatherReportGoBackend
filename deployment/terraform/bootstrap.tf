terraform {
  required_version = ">= 1.10"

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

resource "aws_s3_bucket" "tf_state_bucket" {
  bucket = "weatherreport-tfstate-14122026-eu-west-1"

  lifecycle {
    prevent_destroy = true

  }
}

resource "aws_s3_bucket_versioning" "tf_state_bucket" {

  bucket = aws_s3_bucket.tf_state_bucket.id

  versioning_configuration {
    status = "Enabled"
  }
}

