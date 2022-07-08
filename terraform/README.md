# Lamassu Azure Connector IaC


[[_TOC_]]

## Overview

This repository contains all the necessary resources to deploy the Azure resources needed for Lamassu IoT.

## Getting Started

### Prerequsites

This are the prerequisites for this porject to work:

1. Install Azure CLI: [Azure CLI installation guide](https://docs.microsoft.com/en-us/cli/azure/install-azure-cli)

### Usage

Deploy resources:

```bash
# Validate code configuration
terraform validate

# Generate plan for apply
terraform plan -out lamassu-plan

# Apply to create resources on Azure Cloud
terraform apply "lamassu-plan"
```

Destroy resources:

```bash
terraform destroy
```

## Documentation

* [Directory layout]()
* [Terraform modules]()  

## References

* [Azurerm provider](https://registry.terraform.io/providers/hashicorp/azurerm/latest/docs)

## Authors

- Haritz Saiz @hsaiz – [hsaiz@ikerlan.es](mailto:hsaiz@ikerlan.es)
- Markel Orallo @morallo – [morallo@ikerlan.es](mailto:morallo@ikerlan.es)

## License
