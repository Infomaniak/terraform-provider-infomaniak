package implementation

import (
	"context"
	"fmt"
	"terraform-provider-infomaniak/internal/apis/helpers"
	"terraform-provider-infomaniak/internal/apis/publiccloud"
	"time"

	"resty.dev/v3"
)

// asyncTimeout is the upper bound for resolving delayed Public Cloud
// operations (project/user create-delete). Projects normally finish under a
// minute; we leave generous headroom for slow zones.
const asyncTimeout = 10 * time.Minute

var _ publiccloud.Api = (*Client)(nil)

type Client struct {
	resty *resty.Client
}

func New(baseUri, token, version string) *Client {
	return &Client{
		resty: resty.New().
			SetBaseURL(baseUri).
			SetAuthToken(token).
			SetHeader("User-Agent", helpers.GetUserAgent(version)),
	}
}

// apiFailure turns a failed response into an error. The API error is returned
// as-is when the body carried one; otherwise (gateway HTML page, error envelope
// without details) the HTTP status is reported, so callers never receive a
// typed-nil *ApiError.
func apiFailure(resp *resty.Response, apiErr *helpers.ApiError) error {
	if apiErr != nil {
		return apiErr
	}
	return fmt.Errorf("unexpected API response: HTTP %d", resp.StatusCode())
}

func (c *Client) ListPublicClouds(accountId int64) ([]*publiccloud.PublicCloud, error) {
	var result helpers.NormalizedApiResponse[[]*publiccloud.PublicCloud]
	resp, err := c.resty.R().
		SetQueryParam("account_id", fmt.Sprint(accountId)).
		SetResult(&result).
		SetResultError(&result).
		Get(EndpointPublicClouds)
	if err != nil {
		return nil, err
	}
	if resp.IsStatusFailure() || result.IsFailure() {
		return nil, apiFailure(resp, result.Error)
	}
	return result.Data, nil
}

func (c *Client) GetPublicCloud(publicCloudId int64) (*publiccloud.PublicCloud, error) {
	var result helpers.NormalizedApiResponse[*publiccloud.PublicCloud]
	resp, err := c.resty.R().
		SetPathParam("public_cloud_id", fmt.Sprint(publicCloudId)).
		SetResult(&result).
		SetResultError(&result).
		Get(EndpointPublicCloud)
	if err != nil {
		return nil, err
	}
	if resp.IsStatusFailure() || result.IsFailure() {
		return nil, apiFailure(resp, result.Error)
	}
	return result.Data, nil
}

// UpdatePublicCloud PATCHes the writable fields (customer_name, description,
// bill_reference) of an existing Public Cloud product. Unlike the project and
// user mutations, this endpoint is synchronous and answers `data: true`.
func (c *Client) UpdatePublicCloud(input *publiccloud.PublicCloud) error {
	body := map[string]string{}
	if input.CustomerName != "" {
		body["customer_name"] = input.CustomerName
	}
	if input.Description != "" {
		body["description"] = input.Description
	}
	if input.BillReference != "" {
		body["bill_reference"] = input.BillReference
	}

	var result helpers.NormalizedApiResponse[bool]
	resp, err := c.resty.R().
		SetPathParam("public_cloud_id", fmt.Sprint(input.Id)).
		SetBody(body).
		SetResult(&result).
		SetResultError(&result).
		Patch(EndpointPublicCloud)
	if err != nil {
		return err
	}
	if resp.IsStatusFailure() || result.IsFailure() {
		return apiFailure(resp, result.Error)
	}
	return nil
}

func (c *Client) GetConfig(accountId int64) (*publiccloud.Config, error) {
	var result helpers.NormalizedApiResponse[*publiccloud.Config]
	resp, err := c.resty.R().
		SetQueryParam("account_id", fmt.Sprint(accountId)).
		SetResult(&result).
		SetResultError(&result).
		Get(EndpointConfig)
	if err != nil {
		return nil, err
	}
	if resp.IsStatusFailure() || result.IsFailure() {
		return nil, apiFailure(resp, result.Error)
	}
	return result.Data, nil
}

func (c *Client) GetAccesses(accountId int64) (*publiccloud.Accesses, error) {
	var result helpers.NormalizedApiResponse[*publiccloud.Accesses]
	resp, err := c.resty.R().
		SetQueryParam("account_id", fmt.Sprint(accountId)).
		SetResult(&result).
		SetResultError(&result).
		Get(EndpointAccesses)
	if err != nil {
		return nil, err
	}
	if resp.IsStatusFailure() || result.IsFailure() {
		return nil, apiFailure(resp, result.Error)
	}
	return result.Data, nil
}

// CreateProject calls POST /projects or POST /projects/invite depending on
// input.Invite. Returns the new project id.
func (c *Client) CreateProject(ctx context.Context, publicCloudId int64, input *publiccloud.ProjectCreate) (int64, error) {
	endpoint := EndpointProjects
	if input.Invite {
		endpoint = EndpointProjectsInvite
	}
	return c.postAsyncInt64(ctx, endpoint, map[string]string{
		"public_cloud_id": fmt.Sprint(publicCloudId),
	}, input)
}

func (c *Client) UpdateProject(ctx context.Context, input *publiccloud.Project) error {
	body := map[string]string{}
	if input.Name != "" {
		body["name"] = input.Name
	}
	return c.patchAsync(ctx, EndpointProject, map[string]string{
		"public_cloud_id":         fmt.Sprint(input.PublicCloudId),
		"public_cloud_project_id": fmt.Sprint(input.Id),
	}, body)
}

func (c *Client) DeleteProject(ctx context.Context, publicCloudId, projectId int64) error {
	return c.deleteAsync(ctx, EndpointProject, map[string]string{
		"public_cloud_id":         fmt.Sprint(publicCloudId),
		"public_cloud_project_id": fmt.Sprint(projectId),
	})
}

func (c *Client) GetProject(publicCloudId, projectId int64) (*publiccloud.Project, error) {
	var result helpers.NormalizedApiResponse[*publiccloud.Project]
	resp, err := c.resty.R().
		SetPathParam("public_cloud_id", fmt.Sprint(publicCloudId)).
		SetPathParam("public_cloud_project_id", fmt.Sprint(projectId)).
		SetResult(&result).
		SetResultError(&result).
		Get(EndpointProject)
	if err != nil {
		return nil, err
	}
	if resp.IsStatusFailure() || result.IsFailure() {
		return nil, apiFailure(resp, result.Error)
	}
	return result.Data, nil
}

func (c *Client) GetUser(publicCloudId, projectId, userId int64) (*publiccloud.User, error) {
	var result helpers.NormalizedApiResponse[*publiccloud.User]
	resp, err := c.resty.R().
		SetPathParam("public_cloud_id", fmt.Sprint(publicCloudId)).
		SetPathParam("public_cloud_project_id", fmt.Sprint(projectId)).
		SetPathParam("public_cloud_user_id", fmt.Sprint(userId)).
		SetResult(&result).
		SetResultError(&result).
		Get(EndpointUser)
	if err != nil {
		return nil, err
	}
	if resp.IsStatusFailure() || result.IsFailure() {
		return nil, apiFailure(resp, result.Error)
	}
	return result.Data, nil
}

func (c *Client) CreateUser(ctx context.Context, publicCloudId, projectId int64, input *publiccloud.UserCreate) (int64, error) {
	endpoint := EndpointUsers
	if input.Invite {
		endpoint = EndpointUsersInvite
	}
	return c.postAsyncInt64(ctx, endpoint, map[string]string{
		"public_cloud_id":         fmt.Sprint(publicCloudId),
		"public_cloud_project_id": fmt.Sprint(projectId),
	}, input)
}

func (c *Client) UpdateUser(ctx context.Context, publicCloudId, projectId, userId int64, input *publiccloud.UserUpdate) error {
	return c.patchAsync(ctx, EndpointUser, map[string]string{
		"public_cloud_id":         fmt.Sprint(publicCloudId),
		"public_cloud_project_id": fmt.Sprint(projectId),
		"public_cloud_user_id":    fmt.Sprint(userId),
	}, input)
}

func (c *Client) DeleteUser(ctx context.Context, publicCloudId, projectId, userId int64) error {
	return c.deleteAsync(ctx, EndpointUser, map[string]string{
		"public_cloud_id":         fmt.Sprint(publicCloudId),
		"public_cloud_project_id": fmt.Sprint(projectId),
		"public_cloud_user_id":    fmt.Sprint(userId),
	})
}

// postAsyncInt64 issues a POST on an endpoint known to be asynchronous and
// returns the final integer id resolved from the async task.
func (c *Client) postAsyncInt64(ctx context.Context, endpoint string, pathParams map[string]string, body any) (int64, error) {
	var raw helpers.AsyncResponse
	req := c.resty.R().SetContext(ctx).SetBody(body).SetResult(&raw).SetResultError(&raw)
	for k, v := range pathParams {
		req = req.SetPathParam(k, v)
	}
	resp, err := req.Post(endpoint)
	if err != nil {
		return 0, err
	}
	return helpers.ResolveAsync[int64](ctx, c.resty, resp, raw, asyncTimeout)
}

// patchAsync issues a PATCH on an endpoint known to be asynchronous and waits
// for the resulting async task to complete. The task payload is discarded.
func (c *Client) patchAsync(ctx context.Context, endpoint string, pathParams map[string]string, body any) error {
	var raw helpers.AsyncResponse
	req := c.resty.R().SetContext(ctx).SetBody(body).SetResult(&raw).SetResultError(&raw)
	for k, v := range pathParams {
		req = req.SetPathParam(k, v)
	}
	resp, err := req.Patch(endpoint)
	if err != nil {
		return err
	}
	_, err = helpers.ResolveAsync[any](ctx, c.resty, resp, raw, asyncTimeout)
	return err
}

// deleteAsync issues a DELETE on an endpoint known to be asynchronous and
// waits for the resulting async task to complete. The task payload is discarded.
func (c *Client) deleteAsync(ctx context.Context, endpoint string, pathParams map[string]string) error {
	var raw helpers.AsyncResponse
	req := c.resty.R().SetContext(ctx).SetResult(&raw).SetResultError(&raw)
	for k, v := range pathParams {
		req = req.SetPathParam(k, v)
	}
	resp, err := req.Delete(endpoint)
	if err != nil {
		return err
	}
	_, err = helpers.ResolveAsync[any](ctx, c.resty, resp, raw, asyncTimeout)
	return err
}

// GetOpenrc fetches the openrc.sh file content for a user in the given region.
// The endpoint returns the file as the raw response body (202 + text content).
func (c *Client) GetOpenrc(publicCloudId, projectId, userId int64, region string) (string, error) {
	req := c.resty.R().
		SetPathParam("public_cloud_id", fmt.Sprint(publicCloudId)).
		SetPathParam("public_cloud_project_id", fmt.Sprint(projectId)).
		SetPathParam("public_cloud_user_id", fmt.Sprint(userId))
	if region != "" {
		req = req.SetQueryParam("region", region)
	}
	resp, err := req.Get(EndpointUserOpenrc)
	if err != nil {
		return "", err
	}
	if resp.IsStatusFailure() {
		return "", fmt.Errorf("openrc: HTTP %d: %s", resp.StatusCode(), resp.String())
	}
	return resp.String(), nil
}
