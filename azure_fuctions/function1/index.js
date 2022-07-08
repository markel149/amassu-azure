'use strict';
var fs = require('fs');
require('dotenv');
const fetch = require('node-fetch');

const { IotDpsClient } = require("@azure/arm-deviceprovisioningservices");
const { DefaultAzureCredential } = require("@azure/identity");
var provisioningServiceClient = require('azure-iot-provisioning-service').ProvisioningServiceClient;
var serviceClient = provisioningServiceClient.fromConnectionString(process.env.CUSTOMCONNSTR_eps)

module.exports = async function (context, event) {
   
  // Rest API call with Azure DPS API to upload certificate
  context.log("Certificate name: ", event.data.ca_name)

  let sId = "eb15290f-a86e-499e-97a2-faac9a2a5a73"
  let resourceGroupName = "lamassu-rg"
  let provisioningServiceName = "lamassu-dps"
  let certificateName = event.data.ca_name
  context.log("Subscription Id: ", sId)
  context.log("Resource group name: ", resourceGroupName)
  context.log("Provisioning service name: ", provisioningServiceName)
  
  let request_body = {
     certificate: event.data.certificate
   }
  // let url = "https://management.azure.com/subscriptions/" + sId + "/resourceGroups/" + resourceGroupName + "/providers/Microsoft.Devices/provisioningServices/" + provisioningServiceName + "/certificates/" + certificateName + "?api-version=2018-01-22"
  // context.log(url)
  // const response = await fetch(url,{
  //   method: 'PUT',
  //   body: JSON.stringify(request_body)
  // })

  // if (!response.ok) {
  //   context.log(response.statusText)
  //   context.log(response.body)
  //   context.log()
  // }
  const credential = new DefaultAzureCredential();
  context.log(credential)
  const client = new IotDpsClient(credential, sId);
  var createCaPromise = new Promise(
    function(resolve, reject) {
      client.dpsCertificate.createOrUpdate(
        resourceGroupName,
        provisioningServiceName,
        certificateName,
        certificateDescription
      );
      client.getEnrollmentGroup('test', function(err, data) {
        if (err) {
          context.log(err); // an error occurred
          reject(err)
        }
        else {
          context.log(data.attestation.x509.caReferences);
          context.log(data.attestation.x509.caReferences.primary); // successful response
          resolve(data)
        }
      });
    }
  )
  const certResult = await client.dpsCertificate.createOrUpdate(
    resourceGroupName,
    provisioningServiceName,
    event.data.ca_name,
    request_body
  );
  console.log(certResult);
  

  context.log(event.data.ca_cert);
  var enrollment = {
    enrollmentGroupId: event.data.ca_name,
    attestation: {
      type: 'x509',
      x509: {
        caReferences: {
          primary: event.data.ca_name
        }
      }
    },
    provisioningStatus: 'enabled'
  };
  
  var getEnrollmentGroupPromise = new Promise(
    function(resolve, reject) {
      serviceClient.getEnrollmentGroup('test', function(err, data) {
        if (err) {
          context.log(err); // an error occurred
          reject(err)
        }
        else {
          context.log(data.attestation.x509.caReferences);
          context.log(data.attestation.x509.caReferences.primary); // successful response
          resolve(data)
        }
      });
    }
  )
  var result = await getEnrollmentGroupPromise

  var createEnrollmentGroupPromise = new Promise(
    function(resolve, reject) {
      serviceClient.createOrUpdateEnrollmentGroup(enrollment, function(err, data) {
        if (err) {
          context.log(err); // an error occurred
          reject(err)
        }
        else {
          context.log("enrollment record returned: " + JSON.stringify(enrollmentResponse, null, 2));
        }
      });
    }
  )
  var result = await createEnrollmentGroupPromise

}