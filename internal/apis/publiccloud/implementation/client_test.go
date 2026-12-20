package implementation

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"terraform-provider-infomaniak/internal/apis/helpers"
	"terraform-provider-infomaniak/internal/apis/publiccloud"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	BaseURI = "https://example.com"
	Token   = "ThisIsNotARealToken"

	TestTaskUUID = "0b7c5a52-6d0e-4f43-9a54-1f3b2c9d8e7a"

	TestEndpointPublicClouds   = `=~^/1/public_clouds\z`
	TestEndpointPublicCloud    = `=~^/1/public_clouds/\d+\z`
	TestEndpointConfig         = `=~^/1/public_clouds/config\z`
	TestEndpointAccesses       = `=~^/1/public_clouds/accesses\z`
	TestEndpointProjects       = `=~^/1/public_clouds/\d+/projects\z`
	TestEndpointProjectsInvite = `=~^/1/public_clouds/\d+/projects/invite\z`
	TestEndpointProject        = `=~^/1/public_clouds/\d+/projects/\d+\z`
	TestEndpointUsers          = `=~^/1/public_clouds/\d+/projects/\d+/users\z`
	TestEndpointUser           = `=~^/1/public_clouds/\d+/projects/\d+/users/\d+\z`
	TestEndpointUserOpenrc     = `=~^/1/public_clouds/\d+/projects/\d+/users/\d+/openrc\z`
	TestEndpointAsyncTask      = `=~^/1/async/tasks/[0-9a-f-]+\z`
)

func NewSuccessResponse[K any](data K) helpers.NormalizedApiResponse[K] {
	return helpers.NormalizedApiResponse[K]{
		Result: "success",
		Data:   data,
	}
}

func NewAsyncResponse() helpers.AsyncResponse {
	return helpers.AsyncResponse{
		Result: "asynchronous",
		Data:   TestTaskUUID,
	}
}

func NewExecutedTaskResponse[K any](data K) helpers.NormalizedApiResponse[*helpers.AsyncTask[K]] {
	return NewSuccessResponse(&helpers.AsyncTask[K]{
		UUID:     TestTaskUUID,
		Status:   "executed",
		Response: NewSuccessResponse(data),
	})
}

func newTestClient(t *testing.T) *Client {
	t.Helper()

	client := New(BaseURI, Token, "test")
	httpmock.ActivateNonDefault(client.resty.Client())
	t.Cleanup(httpmock.DeactivateAndReset)

	return client
}

func TestAuthenticatesProperly(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("GET", TestEndpointPublicCloud, func(req *http.Request) (*http.Response, error) {
		bearer, ok := req.Header["Authorization"]
		if !ok || len(bearer) == 0 || !strings.Contains(bearer[0], Token) {
			return httpmock.NewBytesResponse(401, []byte("not authorized")), nil
		}

		return httpmock.NewJsonResponse(200, NewSuccessResponse(&publiccloud.PublicCloud{Id: 12}))
	})

	_, err := client.GetPublicCloud(12)
	require.NoError(t, err)
}

func TestListPublicClouds(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("GET", TestEndpointPublicClouds, func(req *http.Request) (*http.Response, error) {
		assert.Equal(t, "7", req.URL.Query().Get("account_id"))

		return httpmock.NewJsonResponse(200, NewSuccessResponse([]*publiccloud.PublicCloud{{Id: 1}, {Id: 2}}))
	})

	clouds, err := client.ListPublicClouds(7)
	require.NoError(t, err)

	assert.Len(t, clouds, 2)
}

func TestGetPublicCloud(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("GET", TestEndpointPublicCloud, httpmock.NewJsonResponderOrPanic(200,
		NewSuccessResponse(&publiccloud.PublicCloud{Id: 12, CustomerName: "my-cloud"})))

	cloud, err := client.GetPublicCloud(12)
	require.NoError(t, err)

	assert.Equal(t, int64(12), cloud.Id)
	assert.Equal(t, "my-cloud", cloud.CustomerName)
}

func TestGetPublicCloudErrorResult(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("GET", TestEndpointPublicCloud, httpmock.NewJsonResponderOrPanic(200,
		helpers.NormalizedApiResponse[*publiccloud.PublicCloud]{
			Result: "error",
			Error:  &helpers.ApiError{Description: "public cloud not found"},
		}))

	_, err := client.GetPublicCloud(12)
	require.Error(t, err)

	assert.Contains(t, err.Error(), "public cloud not found")
}

// A failed response without a decodable error object must still surface as a
// usable error: err.Error() on a typed-nil *ApiError would panic.
func TestReadsFailWithoutDecodableError(t *testing.T) {
	bodies := map[string]httpmock.Responder{
		"gateway html page":       httpmock.NewStringResponder(502, "<html>Bad Gateway</html>"),
		"error envelope no error": httpmock.NewJsonResponderOrPanic(500, map[string]string{"result": "error"}),
	}

	calls := map[string]struct {
		endpoint string
		call     func(client *Client) error
	}{
		"ListPublicClouds": {TestEndpointPublicClouds, func(c *Client) error { _, err := c.ListPublicClouds(1); return err }},
		"GetPublicCloud":   {TestEndpointPublicCloud, func(c *Client) error { _, err := c.GetPublicCloud(1); return err }},
		"GetConfig":        {TestEndpointConfig, func(c *Client) error { _, err := c.GetConfig(1); return err }},
		"GetAccesses":      {TestEndpointAccesses, func(c *Client) error { _, err := c.GetAccesses(1); return err }},
		"GetProject":       {TestEndpointProject, func(c *Client) error { _, err := c.GetProject(1, 2); return err }},
		"GetUser":          {TestEndpointUser, func(c *Client) error { _, err := c.GetUser(1, 2, 3); return err }},
	}

	for bodyName, responder := range bodies {
		for callName, tc := range calls {
			t.Run(callName+"/"+bodyName, func(t *testing.T) {
				client := newTestClient(t)
				httpmock.RegisterResponder("GET", tc.endpoint, responder)

				err := tc.call(client)
				require.Error(t, err)

				assert.Contains(t, err.Error(), "HTTP 50")
			})
		}
	}
}

func TestUpdatePublicCloudIsSynchronous(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("PATCH", TestEndpointPublicCloud, func(req *http.Request) (*http.Response, error) {
		raw, err := io.ReadAll(req.Body)
		require.NoError(t, err)

		var body map[string]string
		require.NoError(t, json.Unmarshal(raw, &body))
		assert.Equal(t, map[string]string{"customer_name": "renamed"}, body)

		return httpmock.NewJsonResponse(200, NewSuccessResponse(true))
	})

	err := client.UpdatePublicCloud(&publiccloud.PublicCloud{Id: 12, CustomerName: "renamed"})
	require.NoError(t, err)

	assert.Zero(t, httpmock.GetCallCountInfo()["GET "+TestEndpointAsyncTask])
}

func TestUpdatePublicCloudErrorResult(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("PATCH", TestEndpointPublicCloud, httpmock.NewJsonResponderOrPanic(422,
		helpers.NormalizedApiResponse[bool]{
			Result: "error",
			Error:  &helpers.ApiError{Description: "customer_name is too long"},
		}))

	err := client.UpdatePublicCloud(&publiccloud.PublicCloud{Id: 12, CustomerName: "renamed"})
	require.Error(t, err)

	assert.Contains(t, err.Error(), "customer_name is too long")
}

func TestCreateProject(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("POST", TestEndpointProjects, httpmock.NewJsonResponderOrPanic(200, NewAsyncResponse()))
	httpmock.RegisterResponder("GET", TestEndpointAsyncTask, httpmock.NewJsonResponderOrPanic(200, NewExecutedTaskResponse(int64(54))))

	id, err := client.CreateProject(context.Background(), 42, &publiccloud.ProjectCreate{
		Name:         "dev-project",
		UserPassword: "NotARealPassword",
	})
	require.NoError(t, err)

	assert.Equal(t, int64(54), id)
}

func TestCreateProjectInviteUsesInviteEndpoint(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("POST", TestEndpointProjectsInvite, httpmock.NewJsonResponderOrPanic(200, NewAsyncResponse()))
	httpmock.RegisterResponder("GET", TestEndpointAsyncTask, httpmock.NewJsonResponderOrPanic(200, NewExecutedTaskResponse(int64(55))))

	id, err := client.CreateProject(context.Background(), 42, &publiccloud.ProjectCreate{
		Name:      "team-project",
		UserEmail: "lead@example.test",
		Invite:    true,
	})
	require.NoError(t, err)

	assert.Equal(t, int64(55), id)
}

func TestCreateProjectErrorResult(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("POST", TestEndpointProjects, httpmock.NewJsonResponderOrPanic(422,
		helpers.AsyncResponse{
			Result: "error",
			Error:  &helpers.ApiError{Description: "project_name is required"},
		}))

	_, err := client.CreateProject(context.Background(), 42, &publiccloud.ProjectCreate{})
	require.Error(t, err)

	assert.Contains(t, err.Error(), "project_name is required")
}

func TestCreateProjectHonoursContext(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("POST", TestEndpointProjects, httpmock.NewJsonResponderOrPanic(200, NewAsyncResponse()))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.CreateProject(ctx, 42, &publiccloud.ProjectCreate{Name: "dev-project"})
	require.ErrorIs(t, err, context.Canceled)
}

func TestUpdateProject(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("PATCH", TestEndpointProject, httpmock.NewJsonResponderOrPanic(200, NewAsyncResponse()))
	httpmock.RegisterResponder("GET", TestEndpointAsyncTask, httpmock.NewJsonResponderOrPanic(200, NewExecutedTaskResponse(true)))

	err := client.UpdateProject(context.Background(), &publiccloud.Project{Id: 54, PublicCloudId: 42, Name: "renamed"})
	require.NoError(t, err)
}

func TestDeleteProject(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("DELETE", TestEndpointProject, httpmock.NewJsonResponderOrPanic(200, NewAsyncResponse()))
	httpmock.RegisterResponder("GET", TestEndpointAsyncTask, httpmock.NewJsonResponderOrPanic(200, NewExecutedTaskResponse(true)))

	err := client.DeleteProject(context.Background(), 42, 54)
	require.NoError(t, err)
}

func TestCreateUser(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("POST", TestEndpointUsers, httpmock.NewJsonResponderOrPanic(200, NewAsyncResponse()))
	httpmock.RegisterResponder("GET", TestEndpointAsyncTask, httpmock.NewJsonResponderOrPanic(200, NewExecutedTaskResponse(int64(7))))

	id, err := client.CreateUser(context.Background(), 42, 54, &publiccloud.UserCreate{Password: "NotARealPassword"})
	require.NoError(t, err)

	assert.Equal(t, int64(7), id)
}

func TestUpdateUser(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("PATCH", TestEndpointUser, httpmock.NewJsonResponderOrPanic(200, NewAsyncResponse()))
	httpmock.RegisterResponder("GET", TestEndpointAsyncTask, httpmock.NewJsonResponderOrPanic(200, NewExecutedTaskResponse(true)))

	err := client.UpdateUser(context.Background(), 42, 54, 7, &publiccloud.UserUpdate{Description: "ops"})
	require.NoError(t, err)
}

func TestDeleteUser(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("DELETE", TestEndpointUser, httpmock.NewJsonResponderOrPanic(200, NewAsyncResponse()))
	httpmock.RegisterResponder("GET", TestEndpointAsyncTask, httpmock.NewJsonResponderOrPanic(200, NewExecutedTaskResponse(true)))

	err := client.DeleteUser(context.Background(), 42, 54, 7)
	require.NoError(t, err)
}

func TestGetOpenrc(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("GET", TestEndpointUserOpenrc, func(req *http.Request) (*http.Response, error) {
		assert.Equal(t, "pub2", req.URL.Query().Get("region"))

		return httpmock.NewStringResponse(202, "export OS_USERNAME=PCU-TEST"), nil
	})

	content, err := client.GetOpenrc(42, 54, 7, "pub2")
	require.NoError(t, err)

	assert.Equal(t, "export OS_USERNAME=PCU-TEST", content)
}

func TestGetOpenrcHTTPFailure(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("GET", TestEndpointUserOpenrc, httpmock.NewStringResponder(404, "not found"))

	_, err := client.GetOpenrc(42, 54, 7, "")
	require.Error(t, err)

	assert.Contains(t, err.Error(), "HTTP 404")
}
