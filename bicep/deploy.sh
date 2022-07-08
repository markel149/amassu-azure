# Create azure resource group
az group create --name lamassu-rg --location westeurope

# Deploy azure bicep template
az deployment group create \
  --name lamassu-deployment \
  --resource-group lamassu-rg \
  --template-file main.bicep \
  --mode Complete

