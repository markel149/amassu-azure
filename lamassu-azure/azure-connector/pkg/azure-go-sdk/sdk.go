package azuregosdk

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/go-kit/kit/log"
	"github.com/go-kit/log/level"
	"github.com/lamassuiot/azure-connector/pkg/server/utils"
)

type AzureSdkClient interface {
	// DPS
	UpdateOrCreateCertificate(ctx context.Context, caName string, caSerialNumber string, caCertificate string) error
	CreateOrUpdateEnrollmentGroup(ctx context.Context, caName string, caSerialNumber string, caCertificate string, dpsendpoint string) error
	DeleteEnrollmentGroup(ctx context.Context, caName string, dpsName string)

	// Iot Hub
	DeleteIotHubDevice(ctx context.Context, deviceId string) error
	GetIotHubDeviceConfiguration(ctx context.Context, deviceId string, hubName string) DeviceInfo
}

type AzureSdkClientConfig struct {
	logger      log.Logger
	credentials AzureCredentials
}

func NewAzureSdkClient(clientId string, secret string, tenantId string, sasTokenKey string, hubTokenKey string, logger log.Logger) (AzureSdkClientConfig, error) {

	credentials := AzureCredentials{
		AzureSecret:         secret,
		AzureTenantId:       tenantId,
		AzureClientId:       clientId,
		AzureSasTokenKey:    sasTokenKey,
		AzureHubSasTokenKey: hubTokenKey,
	}

	return AzureSdkClientConfig{
		logger:      logger,
		credentials: credentials,
	}, nil
}

func (s *AzureSdkClientConfig) CreateOrUpdateEnrollmentGroup(ctx context.Context, enrollmentGroup CreateOrUpdateEnrollmentGroup, dpsName string, caName string) error {

	url := "https://" + dpsName + ".azure-devices-provisioning.net/enrollmentGroups/" + enrollmentGroup.EnrollmentGroupId + "?api-version=2021-06-01"
	resourceUri := dpsName + ".azure-devices-provisioning.net"

	token := utils.GenerateSasToken(resourceUri, s.credentials.AzureSasTokenKey, "1", "provisioningserviceowner")
	fmt.Println(token)

	jsonData, err := json.Marshal(enrollmentGroup)
	if err != nil {
		level.Error(s.logger).Log("msg", "Cannot convert request body into JSON.", "err", err)
		fmt.Println("Cannot convert request body into JSON.")
	}

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(jsonData))
	req.Header.Add("Authorization", token)
	req.Header.Add("Content-Type", "application/json")
	if err != nil {
		level.Error(s.logger).Log("msg", "Cannot convert request body into JSON.", "err", err)
		// fmt.Println("Cannot convert request body into JSON.")
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		level.Error(s.logger).Log("msg", "Cannot convert request body into JSON.", "err", err)
		//fmt.Println("Cannot convert request body into JSON.")
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		level.Error(s.logger).Log("req", err)
	}
	level.Info(s.logger).Log("req", string(bodyBytes))

	return nil
}

func (s *AzureSdkClientConfig) DeleteEnrollmentGroup(ctx context.Context, enrollmentGroupId string, dpsName string) error {

	url := "https://" + dpsName + ".azure-devices-provisioning.net/enrollmentGroups/" + enrollmentGroupId + "?api-version=2021-06-01"
	resourceUri := dpsName + ".azure-devices-provisioning.net"

	token := utils.GenerateSasToken(resourceUri, s.credentials.AzureSasTokenKey, "1", "provisioningserviceowner")

	req, err := http.NewRequest(http.MethodDelete, url, nil)
	req.Header.Add("Authorization", token)
	req.Header.Add("Content-Type", "application/json")
	if err != nil {
		level.Error(s.logger).Log("msg", "Cannot convert request body into JSON.", "err", err)
		// fmt.Println("Cannot convert request body into JSON.")
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		level.Error(s.logger).Log("msg", "Cannot convert request body into JSON.", "err", err)
		//fmt.Println("Cannot convert request body into JSON.")
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		level.Error(s.logger).Log("req", err)
	}
	level.Info(s.logger).Log("req", string(bodyBytes))

	return nil
}

func (s *AzureSdkClientConfig) CreateOrUpdateIndividualEnrollment(ctx context.Context, individualEnrollment CreateOrUpdateIndividualEnrollment, dpsName string) error {

	url := "https://" + dpsName + ".azure-devices-provisioning.net/enrollments/" + individualEnrollment.RegistrationId + "?api-version=2021-06-01"
	resourceUri := dpsName + ".azure-devices-provisioning.net"

	token := utils.GenerateSasToken(resourceUri, s.credentials.AzureSasTokenKey, "1", "provisioningserviceowner")
	fmt.Println(token)

	jsonData, err := json.Marshal(individualEnrollment)
	if err != nil {
		level.Error(s.logger).Log("msg", "Cannot convert request body into JSON.", "err", err)
		fmt.Println("Cannot convert request body into JSON.")
	}

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(jsonData))
	req.Header.Add("Authorization", token)
	req.Header.Add("Content-Type", "application/json")
	if err != nil {
		level.Error(s.logger).Log("msg", "Cannot convert request body into JSON.", "err", err)
		// fmt.Println("Cannot convert request body into JSON.")
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		level.Error(s.logger).Log("msg", "Cannot convert request body into JSON.", "err", err)
		//fmt.Println("Cannot convert request body into JSON.")
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		level.Error(s.logger).Log("req", err)
	}
	level.Info(s.logger).Log("req", string(bodyBytes))

	return nil
}

func (s *AzureSdkClientConfig) DeleteIotHubDevice(ctx context.Context, deviceId string, hubName string) error {

	url := "https://" + hubName + ".azure-devices.net/devices/" + deviceId + "?api-version=2020-05-31-preview"
	resourceUri := "lamassu-hub.azure-devices.net"

	token := utils.GenerateSasToken(resourceUri, s.credentials.AzureHubSasTokenKey, "1", "registryReadWrite")

	req, err := http.NewRequest(http.MethodDelete, url, nil)
	req.Header.Add("Authorization", token)
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("If-Match", "*")
	if err != nil {
		level.Error(s.logger).Log("msg", "Error creating HTTP request.", "err", err)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		level.Error(s.logger).Log("msg", "Error on HTTP request.", "err", err)
		//fmt.Println("Cannot convert request body into JSON.")
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		level.Error(s.logger).Log("req", err)
	}
	level.Info(s.logger).Log("req", string(bodyBytes))

	return nil

}

func (s *AzureSdkClientConfig) GetIotHubDeviceConfiguration(ctx context.Context, deviceId string, hubName string) DeviceInfo {
	url := "https://" + hubName + ".azure-devices.net/devices/" + deviceId + "?api-version=2020-05-31-preview"
	resourceUri := "lamassu-hub.azure-devices.net"
	token := utils.GenerateSasToken(resourceUri, s.credentials.AzureHubSasTokenKey, "1", "registryReadWrite")

	req, err := http.NewRequest(http.MethodGet, url, nil)
	req.Header.Add("Authorization", token)
	req.Header.Add("Content-Type", "application/json")
	// req.Header.Add("If-Match", "*")
	if err != nil {
		level.Error(s.logger).Log("msg", "Error creating HTTP request.", "err", err)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		level.Error(s.logger).Log("msg", "Error on HTTP request.", "err", err)
		//fmt.Println("Cannot convert request body into JSON.")
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		level.Error(s.logger).Log("req", err)
	}
	level.Info(s.logger).Log("req", string(bodyBytes))

	var deviceInfo DeviceInfo

	err = json.Unmarshal(bodyBytes, &deviceInfo)
	if err != nil {
		level.Error(s.logger).Log("msg", "Could not parse response", "err", err)
	}

	return deviceInfo

}
