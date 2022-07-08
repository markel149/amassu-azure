# Azure connector messaging

## Azurite testing environment

Azurite is an open source emulator for Azure Storage account.

[Azurite on docker](https://docs.microsoft.com/es-es/azure/storage/common/storage-use-azurite?tabs=docker-hub)

To run azurite queue service on port 10003:

```bash
docker run -p 10003:10003 --name azurite -d mcr.microsoft.com/azure-storage/azurite azurite --queueHost 0.0.0.0 --queuePort 10003
```

## Azure queue storage

All messages must be part of a storage account.
