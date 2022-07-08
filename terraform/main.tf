terraform {
  required_providers {
      azurerm = {
        source  = "hashicorp/azurerm"
        version = "=3.0.0"
      }
  }
}

provider "azurerm" {
  features {}
}

// Create resource group for lamassu azure connector
resource "azurerm_resource_group" "lamassu-rg" {
    name     = "lamassu-rg"
    location = "West Europe"
    
    tags     = {
      "project" = var.project_name
    }
}

// Create iot hub for lamassu
module "iothub" {
    source = "./modules/iothub"
}