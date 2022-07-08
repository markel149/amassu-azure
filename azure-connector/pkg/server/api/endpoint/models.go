package endpoint

// General purpose models
type EmptyRequest struct{}

// Health models
type HealthResponse struct {
	Healthy bool  `json:"healthy,omitempty"`
	Err     error `json:"-"`
}

// Create Ca models
type CreateCAResponse struct {
}

type CreateCaRequest struct {
	Certificate  string `json:"certificate"`
	CaName       string `json:"ca_name"`
	SerialNumber string `json:"serial_number"`
}

type RevokeCaRequest struct {
	// Certificate  string `json:"certificate"`
	CaName string `json:"ca_name"`
	// SerialNumber string `json:"serial_number"`
}
type RevokeCAResponse struct {
}

type RevokeCertificateRequest struct {
	DeviceId string `json:"device_id"`
}

type RevokeCertificateResponse struct {
}

type GetDeviceResponse struct {
	DeviceInfo interface{}
}

type GetDeviceRequest struct {
	DeviceId string `json:"device_id"`
}

type GetThingConfigurationResponse struct {
	ThingConfig interface{}
}
