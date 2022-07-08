package endpoint

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/lamassuiot/azure-connector/pkg/server/api/service"
	stdopentracing "github.com/opentracing/opentracing-go"
)

type Endpoints struct {
	HealthEndpoint            endpoint.Endpoint
	CreateCaEndpoint          endpoint.Endpoint
	RevokeCaEndpoint          endpoint.Endpoint
	RevokeCertificateEndpoint endpoint.Endpoint
	GetDeviceEndpoint         endpoint.Endpoint
}

func MakeServerEndpoints(s service.AzureService, otTracer stdopentracing.Tracer) Endpoints {

	var healthEndpoint endpoint.Endpoint
	{
		healthEndpoint = MakeHealthEndpoint(s)
	}

	var createCaEndpoint endpoint.Endpoint
	{
		createCaEndpoint = MakeCreateCaEndpoint(s)
	}

	var revokeCaEndpoint endpoint.Endpoint
	{
		revokeCaEndpoint = MakeRevokeCaEndpoint(s)
	}

	var getDeviceEndpoint endpoint.Endpoint
	{
		getDeviceEndpoint = MakeGetDeviceEndpoint(s)
	}

	var revokeCertificateEndpoint endpoint.Endpoint
	{
		revokeCertificateEndpoint = MakeRevokeCertificateEndpoint(s)
	}

	return Endpoints{
		HealthEndpoint:            healthEndpoint,
		CreateCaEndpoint:          createCaEndpoint,
		RevokeCaEndpoint:          revokeCaEndpoint,
		RevokeCertificateEndpoint: revokeCertificateEndpoint,
		GetDeviceEndpoint:         getDeviceEndpoint,
	}
}

func MakeHealthEndpoint(s service.AzureService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		healthy := s.Health(ctx)
		return HealthResponse{Healthy: healthy}, nil
	}
}

func MakeCreateCaEndpoint(s service.AzureService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(CreateCaRequest)
		err := s.CreateCa(ctx, req.CaName, req.SerialNumber, req.Certificate)
		return CreateCAResponse{}, err
	}
}

func MakeRevokeCaEndpoint(s service.AzureService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(RevokeCaRequest)
		err := s.RevokeCa(ctx, req.CaName)
		return RevokeCAResponse{}, err
	}
}

func MakeRevokeCertificateEndpoint(s service.AzureService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(RevokeCertificateRequest)
		err := s.RevokeCertificate(ctx, req.DeviceId)
		return RevokeCertificateResponse{}, err
	}
}

func MakeGetDeviceEndpoint(s service.AzureService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(GetDeviceRequest)
		config := s.GetDeviceConfiguration(ctx, req.DeviceId)
		return GetDeviceResponse{DeviceInfo: config}, nil
	}
}
