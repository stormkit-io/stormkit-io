package integrations

import (
	"context"
	"fmt"
	"strings"

	"github.com/stormkit-io/stormkit-io/src/lib/config"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
)

// router sends each deployment to the client it was stored with, read from
// the prefix of its location, so a client only handles its own locations.
// That matters after switching providers: deployments made before the switch
// keep their local: or aws: locations. New deployments go to the configured
// provider.
type router struct {
	provider ClientInterface
}

// NewRouter returns a client that uploads with provider and reads, runs and
// deletes each deployment with the client it was stored with.
func NewRouter(provider ClientInterface) ClientInterface {
	return &router{provider: provider}
}

// Provider returns the client of the configured storage provider, the one new
// deployments are uploaded to.
func Provider() ClientInterface {
	client := Client()

	if r, ok := client.(*router); ok {
		return r.provider
	}

	return client
}

func (r *router) Name() string {
	return r.provider.Name()
}

func (r *router) Upload(args UploadArgs) (*UploadResult, error) {
	return r.provider.Upload(args)
}

func (r *router) GetFile(args GetFileArgs) (*GetFileResult, error) {
	client, err := r.client(args.Location)

	if err != nil {
		return nil, err
	}

	return client.GetFile(args)
}

func (r *router) Invoke(args InvokeArgs) (*InvokeResult, error) {
	client, err := r.client(args.ARN)

	if err != nil {
		return nil, err
	}

	return client.Invoke(args)
}

// DeleteArtifacts deletes the deployment with the client that stored its
// files. Functions on Lambda do not decide it: on Stormkit Cloud the HCloud
// client publishes functions to Lambda, and deletes them with the rest of
// its deployment.
func (r *router) DeleteArtifacts(ctx context.Context, args DeleteArtifactsArgs) error {
	location := utils.GetString(args.StorageLocation, notOnLambda(args.FunctionLocation), notOnLambda(args.APILocation))
	client, err := r.client(location)

	if err != nil {
		return err
	}

	return client.DeleteArtifacts(ctx, args)
}

func (r *router) client(location string) (ClientInterface, error) {
	switch {
	case strings.HasPrefix(location, "local:"):
		return Filesys(), nil

	case strings.HasPrefix(location, "aws:"):
		if _, ok := r.provider.(*AWSClient); ok {
			return r.provider, nil
		}

		if config.Get().AWS == nil {
			return nil, fmt.Errorf("%s is stored on aws, which is not configured", location)
		}

		return AWS(ClientArgs{}, nil)
	}

	return r.provider, nil
}

func notOnLambda(location string) string {
	if strings.HasPrefix(location, "aws:") {
		return ""
	}

	return location
}
