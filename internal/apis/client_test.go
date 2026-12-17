package apis_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"terraform-provider-infomaniak/internal/apis"
)

func TestNewMockClient(t *testing.T) {
	client := apis.NewMockClient()

	require.NotNil(t, client.Kaas)
	require.NotNil(t, client.DBaas)
	require.NotNil(t, client.Domain)

	zone, err := client.Domain.CreateZone("example.com")
	require.NoError(t, err)
	require.NotNil(t, zone)

	got, err := client.Domain.GetZone("example.com")
	require.NoError(t, err)
	assert.Equal(t, "example.com", got.FQDN)
}
