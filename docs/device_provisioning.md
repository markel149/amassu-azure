# Azure IoT Hub device provisioning

[< :house:](.)

[[_TOC_]]  

## Overview

This documents gathers all the information to provision an IoT device with Azure IoT Hub[(IoT Hub)](docs/hub.md) and Azure DPS[(Device Provisioning Service)](docs/dps.md).

## Prerequisites

If the setup is made via CLI:
* Install Azure CLI[(Azure CLI installation guide)](https://docs.microsoft.com/en-us/cli/azure/install-azure-cli):

```bash
# For Ubuntu or Debian
curl -sL https://aka.ms/InstallAzureCLIDeb | sudo bash
# log in Azure account
az login --use-device-code
```
* Install jq
```bash
sudo apt install jq
```

## Flow

These are the steps to follow:

1. Create an IoT Hub instance. [Creating an IoT Hub](https://docs.microsoft.com/en-us/azure/iot-dps/quick-setup-auto-provision)
2. Create an IoT DPS instance and link it with Azure IoT Hub. [(Creating a DPS)](https://docs.microsoft.com/en-us/azure/iot-dps/quick-setup-auto-provision#create-a-new-iot-hub-device-provisioning-service)
3. Create some test certificates.
4. Create a device enrollement.
5. Create the provisining code 
6. Connect to Azure with a simulated device and test certificates
7. Check that device has registered successfully.

## Usage

### Step 1: Create an IoT Hub
First, we need to create a resource group in Azure. Resource group is a logical aggrupation of resources, all resources in this demo will be part of the same resource group.
```bash
# Azure CLI
export resource_group=lamassu-demo
az group create --name $resource_group --location westeurope
```
Output:
```json
{
  "id": "/subscriptions/wa15290f-a95e-499e-57a2-f1ac9b2a5a73/resourceGroups/lamassu-demo",
  "location": "westeurope",
  "managedBy": null,
  "name": "lamassu-demo",
  "properties": {
    "provisioningState": "Succeeded"
  },
  "tags": null,
  "type": "Microsoft.Resources/resourceGroups"
}
```

Then, we need to create an IoT Hub instance. For more info on IoT Hub [click here](docs/hub.md).
```bash
# Azure CLI
export hub=lamassu-demo-hub
az iot hub create --name $hub --resource-group $resource_group --partition-count 2 --sku F1
```
Output:
```json
{
...
    "state": "Active",
    "storageEndpoints": {
      "$default": {
        "authenticationType": null,
        "connectionString": "",
        "containerName": "",
        "identity": null,
        "sasTtlAsIso8601": "1:00:00"
      }
    }
  },
  "resourcegroup": "lamassu-demo",
  "sku": {
    "capacity": 1,
    "name": "F1",
    "tier": "Free"
  },
...
}
```

### Step 2: Create an IoT DPS instance and link it with Azure IoT Hub

Once IoT Hub is created, we need to create an IoT Device Provisioning Service instance. For more info on IoT DPS [click here](docs/dps.md).

```bash
# Azure CLI
export dps=lamassu-demo-dps
az iot dps create --resource-group $resource_group --name $dps --sku S1
```

Ouput:
```json
{
  "etag": "123=",
  "id": "/subscriptions/eb15290f-123-234-97a2-sdfgsdfgsdf/resourceGroups/lamassu-demo/providers/Microsoft.Devices/provisioningServices/lamassu-demo-dps",
  "location": "westeurope",
  "name": "lamassu-demo-dps",
  "properties": {
    "allocationPolicy": "Hashed",
    "authorizationPolicies": null,
    "deviceProvisioningHostName": "global.azure-devices-provisioning.net",
    "enableDataResidency": null,
    "idScope": "0ne0056B790",
    "iotHubs": [],
    "ipFilterRules": null,
    "privateEndpointConnections": null,
    "provisioningState": "Succeeded",
    "publicNetworkAccess": null,
    "serviceOperationsHostName": "lamassu-demo-dps.azure-devices-provisioning.net",
    "state": "Active"
  },
  "resourcegroup": "lamassu-demo",
  "sku": {
    "capacity": 1,
    "name": "S1",
    "tier": "Standard"
  },
  "subscriptionid": "eb15290f-a86e-499e-97a2-faac9a2a5a73",
  "systemData": null,
  "tags": {},
  "type": "Microsoft.Devices/provisioningServices"
}
```

Link DPS to: IoT Hub
```bash
# Get connection string for IoT Hub
export connection_string=$(az iot hub connection-string show --hub-name $hub | jq -r .connectionString)
# Link DPS with IoT Hub
az iot dps linked-hub create --dps-name $dps --resource-group $resource_group --connection-string $connection_string --location westeurope
```
Output:
```json
[
  {
    "allocationWeight": null,
    "applyAllocationPolicy": null,
    "connectionString": "HostName=lamassu-demo-hub.azure-devices.net;SharedAccessKeyName=iothubowner;SharedAccessKey=****",
    "location": "westeurope",
    "name": "lamassu-demo-hub.azure-devices.net"
  }
]
```
Check that IoT Hub is correctly linked to DPS:

```bash
az iot dps show --name $dps
```
Output:
```json
{
...
    "iotHubs": [
      {
        "allocationWeight": null,
        "applyAllocationPolicy": null,
        "connectionString": "HostName=lamassu-demo-hub.azure-devices.net;SharedAccessKeyName=iothubowner;SharedAccessKey=****",
        "location": "westeurope",
        "name": "lamassu-demo-hub.azure-devices.net"
      }
    ],
...
}
```
### Step 3: Create some test certificates
```bash
mkdir -p prov_test/openssl
tee prov_test/openssl/deviceRootCA_openssl.conf <<EOF
[ req ]
distinguished_name       = req_distinguished_name
extensions               = v3_ca
req_extensions           = v3_ca

[ v3_ca ]
basicConstraints         = CA:TRUE

[ req_distinguished_name ]
countryName              = Country Name (2 letter code)
countryName_default      = IN
countryName_min          = 2
countryName_max          = 2
organizationName         = Organization Name (eg, company)
organizationName_default = AMZ
EOF
mkdir -p prov_test/test_certs
openssl genrsa -out prov_test/test_certs/deviceRootCA.key 2048
openssl req -new -sha256 -key prov_test/test_certs/deviceRootCA.key -nodes -out prov_test/test_certs/deviceRootCA.csr -config prov_test/openssl/deviceRootCA_openssl.conf -subj "/C=ES/O=testCAName" 
openssl x509 -req -days 3650 -extfile prov_test/openssl/deviceRootCA_openssl.conf -extensions v3_ca -in prov_test/test_certs/deviceRootCA.csr -signkey prov_test/test_certs/deviceRootCA.key -out prov_test/test_certs/deviceRootCA.pem 
openssl genrsa -out prov_test/test_certs/deviceCert.key 2048 
openssl req -new -key prov_test/test_certs/deviceCert.key -out prov_test/test_certs/deviceCert.csr -subj "/C=ES/ST=Gipuzkoa/L=Arrasate/O=testCAName/OU=Lamassu/CN=testdeviceLamassu"
openssl x509 -req -in prov_test/test_certs/deviceCert.csr -CA prov_test/test_certs/deviceRootCA.pem -CAkey prov_test/test_certs/deviceRootCA.key -CAcreateserial -out prov_test/test_certs/deviceCert.crt -days 365 -sha256 
# cat prov_test/test_certs/deviceCert.crt prov_test/test_certs/deviceRootCA.pem > prov_test/test_certs/deviceCertAndCACert.crt
```
### Step 4: Create a device enrollment

Create Ca certificate:
```bash
az iot dps certificate create --certificate-name lamassuDemoRoot --dps-name $dps --path prov_test/test_certs/deviceRootCA.pem --resource-group $resource_group --verified true
```

Create a enrollment group:
```bash
# Azure CLI
#az iot dps enrollment-group create --eid 1 --dps-name $dps --provisioning-status enabled --resource-group $resource_group --certificate-path $(pwd)/prov_test/test_certs/deviceRootCA.pem
az iot dps enrollment-group create --eid 1 --dps-name $dps --provisioning-status enabled --resource-group $resource_group --ca-name "RootCA$resource_group"
```

### Step 5: Create the provisining code

In this case we will not create provisioning code, we will use the [Azure DPS device API](https://docs.microsoft.com/en-us/rest/api/iot-dps/device/runtime-registration/register-device).
### Step 6: Connect to Azure with a simulated device and test certificates
Following the device API we need to define the payload of the request and the Scope ID of our Azure IoT DPS.
```bash
export scope_id=$(az iot dps show --name $dps | jq -r .properties.idScope)
export device_id=lamassuTestDevice
tee prov_test/payload.json <<EOF
{
  "registrationId": "$device_id"
}
EOF
```
Now, register the device:
```bash
curl --cert prov_test/test_certs/deviceCert.crt --key prov_test/test_certs/deviceCert.key --cacert prov_test/test_certs/deviceRootCA.pem -X PUT -H 'Content-type: application/json' --data @prov_test/payload.json https://global.azure-devices-provisioning.net/$scope_id/registrations/$device_id/register?api-version=2021-06-01
```
### Step 7: Check that device has registered successfully

Check device is registered:
```bash
az iot hub device-identity list --hub-name $hub | grep $device_id
```
## Delete created resources

```bash
az iot dps delete --name $dps --resource-group $resource_group
az iot hub delete --name $hub --resource-group $resource_group
az group delete --name $resource_group
```
 
## References

* Device provisioning demo with Microsoft Azure: [Azure Demo](https://docs.microsoft.com/en-us/azure/iot-dps/quick-setup-auto-provision)
* Azure IoT Hub provisioning process: [Azure provisioning](https://docs.microsoft.com/en-us/azure/iot-dps/about-iot-dps#behind-the-scenes)

## Authors

- Haritz Saiz @hsaiz – [hsaiz@ikerlan.es](mailto:hsaiz@ikerlan.es)
- Markel Orallo @morallo – [morallo@ikerlan.es](mailto:morallo@ikerlan.es)

## License


[< :house:](.)
