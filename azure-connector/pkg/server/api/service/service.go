package service

import (
	"context"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"

	"strconv"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/deviceprovisioningservices/armdeviceprovisioningservices"
	"github.com/go-kit/kit/log"
	"github.com/go-kit/kit/log/level"
	azuregosdk "github.com/lamassuiot/azure-connector/pkg/azure-go-sdk"
	"github.com/lamassuiot/azure-connector/pkg/server/store"
	lamassucaclient "github.com/lamassuiot/lamassu-ca/pkg/client"
)

type AzureService interface {
	Health(ctx context.Context) bool

	//Requests sent to Azure via Storage Queue
	CreateCa(ctx context.Context, caName string, SerialNumber string, Certificate string) error
	RevokeCa(ctx context.Context, caName string) error
	RevokeCertificate(ctx context.Context, deviceId string) error
	UpdateCaCertificate(ctx context.Context) error
	GetDeviceConfiguration(ctx context.Context, deviceId string) azuregosdk.DeviceInfo
}

type azureServiceContext struct {
	id              string
	logger          log.Logger
	lamassuCaClient lamassucaclient.LamassuCaClient
	subscriptionId  string
	clientId        string
	tenantId        string
	clientSecret    string
	resourceGroup   string
	dpsName         string
	sasTokenKey     string
	hubTokenKey     string
	db              store.DB
}

func NewAzureConnectorService(logger log.Logger, connectorId string, lamassuCAClient lamassucaclient.LamassuCaClient, subscriptionId string, clientId string, tenantId string, clientSecret string, sasTokenKey string, hubTokenKey string, resourceGroup string, dpsName string, db store.DB) (s AzureService) {
	//	azureClient := azuregosdk.NewAzureSdkClient("", "", "", logger)
	return &azureServiceContext{
		logger:          logger,
		lamassuCaClient: lamassuCAClient,
		subscriptionId:  subscriptionId,
		clientId:        clientId,
		tenantId:        tenantId,
		clientSecret:    clientSecret,
		resourceGroup:   resourceGroup,
		dpsName:         dpsName,
		sasTokenKey:     sasTokenKey,
		hubTokenKey:     hubTokenKey,
		//		azureClient:      azureClient,
		id: connectorId,
		db: db,
	}
}

func (s *azureServiceContext) Health(ctx context.Context) bool {
	return true
}

func (s *azureServiceContext) CreateCa(ctx context.Context, caName string, SerialNumber string, Certificate string) error {

	level.Info(s.logger).Log("msg", "This message should trigger a storage queue message that creates a function")

	cred, err := azidentity.NewDefaultAzureCredential(nil)

	if err != nil {
		level.Info(s.logger).Log("msg", "Could not create Azure default credentials", "err", err)
	}

	dpsCertClient, err := armdeviceprovisioningservices.NewDpsCertificateClient(s.subscriptionId, cred, nil)
	if err != nil {
		level.Info(s.logger).Log("msg", "Could not create DPS client", "err", err)
	}

	verified, err := strconv.ParseBool("True")
	if err != nil {
		level.Error(s.logger).Log("err", err)
	}

	decodedCert, err := base64.StdEncoding.DecodeString(Certificate)
	if err != nil {
		level.Error(s.logger).Log("msg", "Failed to decode base64 certificate.", "err", err)
	}

	block, _ := pem.Decode(decodedCert)

	crt, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		level.Info(s.logger).Log("msg", "Could not parse certificate.", "err", err)
		return err
	}
	certResp := armdeviceprovisioningservices.CertificateResponse{
		Properties: &armdeviceprovisioningservices.CertificateProperties{
			Certificate: crt.Raw,
			IsVerified:  &verified,
		},
	}

	_, err = dpsCertClient.CreateOrUpdate(ctx, s.resourceGroup, s.dpsName, caName, certResp, &armdeviceprovisioningservices.DpsCertificateClientCreateOrUpdateOptions{})
	if err != nil {
		level.Error(s.logger).Log("err", err)
	}

	sdk, err := azuregosdk.NewAzureSdkClient(s.clientId, s.clientSecret, s.tenantId, s.sasTokenKey, "", s.logger)
	if err != nil {
		level.Error(s.logger).Log("msg", "Unable to create SDK instance.", "err", err)
	}

	enrollmentGroup := azuregosdk.CreateOrUpdateEnrollmentGroup{
		Attestation: azuregosdk.Attestation{
			AttType: "x509",
			X509: azuregosdk.X509{
				CaReferences: azuregosdk.CaReferences{
					Primary: caName,
				},
			},
		},
		EnrollmentGroupId:  caName,
		ProvisioningStatus: "enabled",
	}
	sdk.CreateOrUpdateEnrollmentGroup(ctx, enrollmentGroup, s.dpsName, caName)

	return nil
}

func (s *azureServiceContext) RevokeCa(ctx context.Context, caName string) error {
	//level.Info(s.logger).Log("msg", "This message should trigger a storage queue message that creates a function")

	// Disable enrollment
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		level.Info(s.logger).Log("msg", "Could not create Azure default credentials", "err", err)
	}

	dpsCertClient, err := armdeviceprovisioningservices.NewDpsCertificateClient(s.subscriptionId, cred, nil)
	if err != nil {
		level.Info(s.logger).Log("msg", "Could not create DPS client", "err", err)
	}

	fmt.Println(s.resourceGroup, s.dpsName)

	azureCert, err := dpsCertClient.Get(ctx, caName, s.resourceGroup, s.dpsName, nil)
	if err != nil {
		level.Error(s.logger).Log("err", err)
	}

	_, err = dpsCertClient.Delete(ctx, s.resourceGroup, *azureCert.Etag, s.dpsName, caName, nil)
	// _, err = dpsCertClient.CreateOrUpdate(ctx, s.resourceGroup, s.dpsName, caName, certResp, &armdeviceprovisioningservices.DpsCertificateClientCreateOrUpdateOptions{})
	if err != nil {
		level.Error(s.logger).Log("err", err)
	}

	sdk, err := azuregosdk.NewAzureSdkClient(s.clientId, s.clientSecret, s.tenantId, s.sasTokenKey, "", s.logger)
	if err != nil {
		level.Error(s.logger).Log("err", err)
	}

	sdk.DeleteEnrollmentGroup(ctx, caName, s.dpsName)

	return nil
}

// Disable or enable
func (s *azureServiceContext) UpdateCaCertificate(ctx context.Context) error {

	//cambiar el estado de enable/disable del enrollment group relacionado con esa CA
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		level.Info(s.logger).Log("msg", "Could not create Azure default credentials", "err", err)
	}

	dpsCertClient, err := armdeviceprovisioningservices.NewDpsCertificateClient(s.subscriptionId, cred, nil)
	if err != nil {
		level.Info(s.logger).Log("msg", "Could not create DPS client", "err", err)
	}

	fmt.Println(dpsCertClient)

	return nil
}

func (s *azureServiceContext) RevokeCertificate(ctx context.Context, deviceId string) error {

	individualEnrollment := azuregosdk.CreateOrUpdateIndividualEnrollment{
		Attestation: azuregosdk.IndividualAttestation{
			AttType: "symmetricKey",
		},
		RegistrationId:     deviceId,
		DeviceId:           deviceId,
		ProvisioningStatus: "disabled",
	}

	fmt.Println(individualEnrollment)

	sdk, err := azuregosdk.NewAzureSdkClient(s.clientId, s.clientSecret, s.tenantId, s.sasTokenKey, s.hubTokenKey, s.logger)
	if err != nil {
		level.Error(s.logger).Log("err", err)
	}

	sdk.CreateOrUpdateIndividualEnrollment(ctx, individualEnrollment, s.dpsName)

	sdk.DeleteIotHubDevice(ctx, deviceId, "lamassu-hub")

	return nil
}

func (s *azureServiceContext) UpdateCertificate(ctx context.Context) error {
	// disable / enable individual enrollment

	// force device to re enroll
	return nil
}

func (s *azureServiceContext) GetDeviceConfiguration(ctx context.Context, deviceId string) azuregosdk.DeviceInfo {

	// Get thing configuration from IoT Hub
	sdk, err := azuregosdk.NewAzureSdkClient(s.clientId, s.clientSecret, s.tenantId, s.sasTokenKey, s.hubTokenKey, s.logger)
	if err != nil {
		level.Error(s.logger).Log("err", err)
	}

	deviceInfo := sdk.GetIotHubDeviceConfiguration(ctx, deviceId, "lamassu-hub")

	return deviceInfo
}
