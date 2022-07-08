
param defaultLocation string = resourceGroup().location

// Creaing IoT Hub resource
resource lamassu_hub 'Microsoft.Devices/IotHubs@2021-07-02' = {
  name: 'lamassu-hub'
  location: defaultLocation
  sku:{
    name: 'F1'
    capacity: 1
  }
  tags: {
    project: 'lamassu-demo'
    environment: 'dev'
  }
}

// Create DPS resource
resource lamassu_dps 'Microsoft.Devices/provisioningServices@2021-10-15' = {
  name: 'lamassu-dps'
  location: defaultLocation
  sku: {
    capacity: 1
    name: 'S1'
  }
  properties: {
    iotHubs: [
      {
        connectionString: 'HostName=${lamassu_hub.name}.azure-devices.net;SharedAccessKeyName=${listKeys(lamassu_hub.id, '2020-04-01').value[0].keyName};SharedAccessKey=${listKeys(lamassu_hub.id, '2020-04-01').value[0].primaryKey}'
        location: defaultLocation
      }
    ]
  }

  tags: {
    project: 'lamassu-demo'
    environment: 'dev'
  }
}

// Create hsoting plan for function app
resource hosting_plan 'Microsoft.Web/serverfarms@2020-06-01' = {
  name: 'lamassu-sfarm'
  location: defaultLocation
  sku: {
    name: 'F1'
    tier: 'F1'
  }
}

// Create function app
resource function_app 'Microsoft.Web/sites@2020-06-01' = {
  name: 'lamassu-app'
  location: defaultLocation
  kind: 'functionapp'

  properties: {
    siteConfig: {
      scmIpSecurityRestrictions: [
        {
          ipAddress: '0.0.0.0/0'
          action: 'Deny'
          priority: 1
          name: 'Block web based access'
          description: 'Disable web based access to function app'
        }
      ]
      ipSecurityRestrictions: [
        {
          ipAddress: '0.0.0.0/0'
          action: 'Deny'
          priority: 1
          name: 'Block web based access'
          description: 'Disable web based access to function app'
        }
      ]
    }
    scmSiteAlsoStopped: true
    httpsOnly: true
    serverFarmId: hosting_plan.id  
  }
}

// // Create function
// resource lamassu_test_function 'Microsoft.Web/sites/functions@2021-03-01' = {
//   name: 'test-function'
//   parent: function_app

// }

// Create Storage account for queue storages
resource lamassu_storage_account 'Microsoft.Storage/storageAccounts@2021-08-01' = {
  name: 'lamassustoreacc'
  kind: 'StorageV2'
  location: defaultLocation
  sku: {
    name: 'Standard_GRS'
  }
  properties: {
    allowBlobPublicAccess: false
    allowCrossTenantReplication: false
    isSftpEnabled: false
  }
}

// Create queue service for queue storage
resource lamassu_queue_service 'Microsoft.Storage/storageAccounts/queueServices@2021-08-01' = {
  name: 'default'
  parent: lamassu_storage_account
}

// Create lamassu command queue
resource lamassu_command_queue 'Microsoft.Storage/storageAccounts/queueServices/queues@2021-08-01' = {
  name: 'lamassu-command'
  parent: lamassu_queue_service
}

// Create lamassu response queue
resource lamassu_response_queue 'Microsoft.Storage/storageAccounts/queueServices/queues@2021-08-01' = {
  name: 'lamassu-response'
  parent: lamassu_queue_service
}

