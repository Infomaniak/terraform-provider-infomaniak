package publiccloud

import "context"

// Api is the contract exposed by all Public Cloud client implementations
// (real HTTP client + mock). Methods are added per phase as the surface grows.
type Api interface {
	// PublicCloud product. Account-scoped reads (list, config, accesses)
	// require the caller's account id because the API filters by it.
	ListPublicClouds(accountId int64) ([]*PublicCloud, error)
	GetPublicCloud(publicCloudId int64) (*PublicCloud, error)
	UpdatePublicCloud(input *PublicCloud) error
	GetConfig(accountId int64) (*Config, error)
	GetAccesses(accountId int64) (*Accesses, error)

	// Projects. Mutations are asynchronous on the API side: they block until
	// the task is resolved and honour ctx cancellation.
	GetProject(publicCloudId, projectId int64) (*Project, error)
	CreateProject(ctx context.Context, publicCloudId int64, input *ProjectCreate) (int64, error)
	UpdateProject(ctx context.Context, input *Project) error
	DeleteProject(ctx context.Context, publicCloudId, projectId int64) error

	// Users
	GetUser(publicCloudId, projectId, userId int64) (*User, error)
	CreateUser(ctx context.Context, publicCloudId, projectId int64, input *UserCreate) (int64, error)
	UpdateUser(ctx context.Context, publicCloudId, projectId, userId int64, input *UserUpdate) error
	DeleteUser(ctx context.Context, publicCloudId, projectId, userId int64) error

	GetOpenrc(publicCloudId, projectId, userId int64, region string) (string, error)
}
