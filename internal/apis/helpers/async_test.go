package helpers

import (
	"context"
	"testing"
	"time"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"resty.dev/v3"
)

const (
	testBaseURI           = "https://example.com"
	testTaskUUID          = "0b7c5a52-6d0e-4f43-9a54-1f3b2c9d8e7a"
	testEndpointAsyncTask = `=~^/1/async/tasks/[0-9a-f-]+\z`
)

func newTestClient(t *testing.T) *resty.Client {
	t.Helper()

	client := resty.New().SetBaseURL(testBaseURI)
	httpmock.ActivateNonDefault(client.Client())
	t.Cleanup(httpmock.DeactivateAndReset)

	return client
}

func taskEnvelope(status string, inner NormalizedApiResponse[int64]) NormalizedApiResponse[*AsyncTask[int64]] {
	return NormalizedApiResponse[*AsyncTask[int64]]{
		Result: "success",
		Data: &AsyncTask[int64]{
			UUID:     testTaskUUID,
			Status:   status,
			Response: inner,
		},
	}
}

func TestPollAsyncTaskReturnsTypedData(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("GET", testEndpointAsyncTask, httpmock.NewJsonResponderOrPanic(200,
		taskEnvelope("executed", NormalizedApiResponse[int64]{Result: "success", Data: 42})))

	id, err := PollAsyncTask[int64](context.Background(), client, testTaskUUID, time.Minute)
	require.NoError(t, err)

	assert.Equal(t, int64(42), id)
}

func TestPollAsyncTaskErrorEnvelopeOnHTTP200(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("GET", testEndpointAsyncTask, httpmock.NewJsonResponderOrPanic(200,
		NormalizedApiResponse[*AsyncTask[int64]]{
			Result: "error",
			Error:  &ApiError{Description: "object_not_found"},
		}))

	_, err := PollAsyncTask[int64](context.Background(), client, testTaskUUID, time.Minute)
	require.Error(t, err)

	assert.Contains(t, err.Error(), "object_not_found")
}

func TestPollAsyncTaskErrorEnvelopeWithoutDetails(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("GET", testEndpointAsyncTask, httpmock.NewJsonResponderOrPanic(200,
		NormalizedApiResponse[*AsyncTask[int64]]{Result: "error"}))

	_, err := PollAsyncTask[int64](context.Background(), client, testTaskUUID, time.Minute)
	require.Error(t, err)

	assert.Contains(t, err.Error(), "envelope error without details")
}

func TestPollAsyncTaskHTTPFailureWithoutBody(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("GET", testEndpointAsyncTask, httpmock.NewStringResponder(502, "<html>Bad Gateway</html>"))

	_, err := PollAsyncTask[int64](context.Background(), client, testTaskUUID, time.Minute)
	require.Error(t, err)

	assert.Contains(t, err.Error(), "HTTP 502")
}

func TestPollAsyncTaskExecutedWithEmptyInnerEnvelope(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("GET", testEndpointAsyncTask, httpmock.NewJsonResponderOrPanic(200,
		taskEnvelope("executed", NormalizedApiResponse[int64]{})))

	id, err := PollAsyncTask[int64](context.Background(), client, testTaskUUID, time.Minute)
	require.Error(t, err)

	assert.Zero(t, id)
	assert.Contains(t, err.Error(), "unexpected result")
}

func TestPollAsyncTaskExecutedWithInnerError(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("GET", testEndpointAsyncTask, httpmock.NewJsonResponderOrPanic(200,
		taskEnvelope("executed", NormalizedApiResponse[int64]{
			Result: "error",
			Error:  &ApiError{Description: "quota exceeded"},
		})))

	_, err := PollAsyncTask[int64](context.Background(), client, testTaskUUID, time.Minute)
	require.Error(t, err)

	assert.Contains(t, err.Error(), "quota exceeded")
}

func TestPollAsyncTaskFailedStatus(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("GET", testEndpointAsyncTask, httpmock.NewJsonResponderOrPanic(200,
		taskEnvelope("failed", NormalizedApiResponse[int64]{})))

	_, err := PollAsyncTask[int64](context.Background(), client, testTaskUUID, time.Minute)
	require.Error(t, err)

	assert.Contains(t, err.Error(), "failed")
}

func TestPollAsyncTaskStopsOnContextCancellation(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("GET", testEndpointAsyncTask, httpmock.NewJsonResponderOrPanic(200,
		taskEnvelope("pending", NormalizedApiResponse[int64]{})))

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := PollAsyncTask[int64](ctx, client, testTaskUUID, time.Minute)
	require.ErrorIs(t, err, context.DeadlineExceeded)

	assert.Less(t, time.Since(start), pollInitialInterval)
}

func TestResolveAsyncRejectsSynchronousPayload(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("POST", "/1/anything", httpmock.NewJsonResponderOrPanic(200,
		map[string]any{"result": "success", "data": "not-a-task"}))

	var raw AsyncResponse
	resp, err := client.R().SetResult(&raw).SetResultError(&raw).Post("/1/anything")
	require.NoError(t, err)

	_, err = ResolveAsync[int64](context.Background(), client, resp, raw, time.Minute)
	require.Error(t, err)

	assert.Contains(t, err.Error(), "expected task uuid")
}

func TestResolveAsyncHTTPFailure(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("POST", "/1/anything", httpmock.NewJsonResponderOrPanic(422,
		NormalizedApiResponse[string]{
			Result: "error",
			Error:  &ApiError{Description: "validation failed"},
		}))

	var raw AsyncResponse
	resp, err := client.R().SetResult(&raw).SetResultError(&raw).Post("/1/anything")
	require.NoError(t, err)

	_, err = ResolveAsync[int64](context.Background(), client, resp, raw, time.Minute)
	require.Error(t, err)

	assert.Contains(t, err.Error(), "validation failed")
}

func TestResolveAsyncPollsDelayedTask(t *testing.T) {
	client := newTestClient(t)

	httpmock.RegisterResponder("POST", "/1/anything", httpmock.NewJsonResponderOrPanic(200,
		NormalizedApiResponse[string]{Result: "asynchronous", Data: testTaskUUID}))
	httpmock.RegisterResponder("GET", testEndpointAsyncTask, httpmock.NewJsonResponderOrPanic(200,
		taskEnvelope("executed", NormalizedApiResponse[int64]{Result: "success", Data: 7})))

	var raw AsyncResponse
	resp, err := client.R().SetResult(&raw).SetResultError(&raw).Post("/1/anything")
	require.NoError(t, err)

	id, err := ResolveAsync[int64](context.Background(), client, resp, raw, time.Minute)
	require.NoError(t, err)

	assert.Equal(t, int64(7), id)
}
