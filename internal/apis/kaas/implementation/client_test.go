package implementation

import (
	"net/http"
	"strings"
	"terraform-provider-infomaniak/internal/apis/helpers"
	"terraform-provider-infomaniak/internal/apis/kaas"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	BaseURI = "https://example.com"
	Token   = "ThisIsNotARealToken"

	TestEndpointKaases         = `=~^/1/public_clouds/\d+/projects/\d+/kaas\z`
	TestEndpointKaas           = `=~^/1/public_clouds/\d+/projects/\d+/kaas/\d+\z`
	TestEndpointKaasKubeconfig = `=~^/1/public_clouds/\d+/projects/\d+/kaas/\d+/kube_config\z`
	TestEndpointInstancePools  = `=~^/1/public_clouds/\d+/projects/\d+/kaas/\d+/instance_pools\z`
	TestEndpointInstancePool   = `=~^/1/public_clouds/\d+/projects/\d+/kaas/\d+/instance_pools/\d+\z`
)

func NewSuccessResponse[K any](data K) helpers.NormalizedApiResponse[K] {
	return helpers.NormalizedApiResponse[K]{
		Result: "success",
		Data:   data,
	}
}

func TestAuthenticatesProperly(t *testing.T) {
	client := New(BaseURI, Token, "test")

	httpmock.ActivateNonDefault(client.resty.Client())
	defer httpmock.DeactivateAndReset()

	expectedResult := &kaas.Kaas{
		Id: 12,
	}

	httpmock.RegisterResponder("GET", TestEndpointKaas, func(req *http.Request) (resp *http.Response, err error) {
		bearer, ok := req.Header["Authorization"]
		if !ok || len(bearer) == 0 {
			return httpmock.NewBytesResponse(401, []byte("not authorized")), nil
		}

		if !strings.Contains(bearer[0], Token) {
			return httpmock.NewBytesResponse(401, []byte("not authorized")), nil
		}

		return httpmock.NewJsonResponse(200, NewSuccessResponse(expectedResult))
	})

	_, err := client.GetKaas(1, 1, 1)
	require.NoError(t, err)
}

func TestGetKaas(t *testing.T) {
	client := New(BaseURI, Token, "test")

	httpmock.ActivateNonDefault(client.resty.Client())
	defer httpmock.DeactivateAndReset()

	expectedResult := &kaas.Kaas{
		Id: 12,
	}

	httpmock.RegisterResponder("GET", TestEndpointKaas, httpmock.NewJsonResponderOrPanic(200, NewSuccessResponse(expectedResult)))

	kaas, err := client.GetKaas(1, 1, 12)
	require.NoError(t, err)

	assert.Equal(t, expectedResult.Id, kaas.Id)
}

func TestGetKaasErrorResult(t *testing.T) {
	client := New(BaseURI, Token, "test")

	httpmock.ActivateNonDefault(client.resty.Client())
	defer httpmock.DeactivateAndReset()

	httpmock.RegisterResponder("GET", TestEndpointKaas, httpmock.NewJsonResponderOrPanic(200, helpers.NormalizedApiResponse[*kaas.Kaas]{
		Result: "error",
		Error: &helpers.ApiError{
			Description: "kaas not found",
		},
	}))

	kaas, err := client.GetKaas(1, 1, 12)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "kaas not found")
	assert.Nil(t, kaas)
}

func TestCreateKaas(t *testing.T) {
	client := New(BaseURI, Token, "test")

	httpmock.ActivateNonDefault(client.resty.Client())
	defer httpmock.DeactivateAndReset()

	expectedResult := int64(12)

	httpmock.RegisterResponder("POST", TestEndpointKaases, httpmock.NewJsonResponderOrPanic(200, NewSuccessResponse(expectedResult)))

	kaasId, err := client.CreateKaas(&kaas.Kaas{
		Project: kaas.KaasProject{
			PublicCloudId: 8,
			ProjectId:     546,
		},
	})
	require.NoError(t, err)

	assert.Equal(t, expectedResult, kaasId)
}

func TestCreateKaasWrongBodyType(t *testing.T) {
	client := New(BaseURI, Token, "test")

	httpmock.ActivateNonDefault(client.resty.Client())
	defer httpmock.DeactivateAndReset()

	expectedResult := &kaas.Kaas{
		Id: 12,
	}

	httpmock.RegisterResponder("POST", TestEndpointKaases, httpmock.NewJsonResponderOrPanic(200, NewSuccessResponse(expectedResult)))

	_, err := client.CreateKaas(&kaas.Kaas{
		Project: kaas.KaasProject{
			PublicCloudId: 8,
			ProjectId:     546,
		},
	})
	assert.Error(t, err)
}

func TestGetInstancePool(t *testing.T) {
	client := New(BaseURI, Token, "test")

	httpmock.ActivateNonDefault(client.resty.Client())
	defer httpmock.DeactivateAndReset()

	expectedResult := &kaas.InstancePool{
		Id: 12,
	}

	httpmock.RegisterResponder("GET", TestEndpointInstancePool, httpmock.NewJsonResponderOrPanic(200, NewSuccessResponse(expectedResult)))

	instancePool, err := client.GetInstancePool(1, 1, 12, 12)
	require.NoError(t, err)

	assert.Equal(t, expectedResult.Id, instancePool.Id)
}
