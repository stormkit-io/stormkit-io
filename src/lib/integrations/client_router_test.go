package integrations_test

import (
	"context"
	"os"
	"path"
	"testing"

	"github.com/stormkit-io/stormkit-io/src/lib/integrations"
	"github.com/stormkit-io/stormkit-io/src/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type RouterSuite struct {
	suite.Suite
	provider *mocks.ClientInterface
	router   integrations.ClientInterface
}

func (s *RouterSuite) SetupTest() {
	s.provider = &mocks.ClientInterface{}
	s.router = integrations.NewRouter(s.provider)
}

func (s *RouterSuite) TearDownTest() {
	s.provider.AssertExpectations(s.T())
}

func (s *RouterSuite) Test_Upload_UsesProvider() {
	result := &integrations.UploadResult{}
	s.provider.On("Upload", mock.Anything).Return(result, nil).Once()

	got, err := s.router.Upload(integrations.UploadArgs{DeploymentID: 7})
	s.NoError(err)
	s.Same(result, got)
}

func (s *RouterSuite) Test_GetFile_ProviderLocation() {
	args := integrations.GetFileArgs{Location: "hcloud:bucket/3/7/sk-client.zip", FileName: "index.html"}
	s.provider.On("GetFile", args).Return(&integrations.GetFileResult{}, nil).Once()

	_, err := s.router.GetFile(args)
	s.NoError(err)
}

// Test_GetFile_Local verifies that a deployment stored on disk is read from
// disk, without the provider.
func (s *RouterSuite) Test_GetFile_Local() {
	dir := s.T().TempDir()
	s.Require().NoError(os.WriteFile(path.Join(dir, "index.html"), []byte("on disk"), 0664))

	file, err := s.router.GetFile(integrations.GetFileArgs{Location: "local:" + dir, FileName: "index.html"})
	s.NoError(err)
	s.Require().NotNil(file)
	s.Equal("on disk", string(file.Content))
}

// Test_DeleteArtifacts_LambdaFunctions verifies that functions published to
// Lambda next to the provider's files stay with the provider, with or without
// stored files.
func (s *RouterSuite) Test_DeleteArtifacts_LambdaFunctions() {
	withFiles := integrations.DeleteArtifactsArgs{
		StorageLocation:  "hcloud:bucket/3/7/sk-client.zip",
		FunctionLocation: "aws:3-7:1",
	}

	functionsOnly := integrations.DeleteArtifactsArgs{FunctionLocation: "aws:3-7:1", APILocation: "aws:3-7-api:1"}

	s.provider.On("DeleteArtifacts", mock.Anything, withFiles).Return(nil).Once()
	s.provider.On("DeleteArtifacts", mock.Anything, functionsOnly).Return(nil).Once()

	s.NoError(s.router.DeleteArtifacts(context.Background(), withFiles))
	s.NoError(s.router.DeleteArtifacts(context.Background(), functionsOnly))
}

func (s *RouterSuite) Test_DeleteArtifacts_Local() {
	dir := path.Join(s.T().TempDir(), "deployment-7")
	s.Require().NoError(os.MkdirAll(path.Join(dir, "client"), 0774))

	s.NoError(s.router.DeleteArtifacts(context.Background(), integrations.DeleteArtifactsArgs{
		StorageLocation: "local:" + path.Join(dir, "client"),
	}))

	s.NoDirExists(dir)
}

func (s *RouterSuite) Test_Provider() {
	integrations.SetDefaultClient(s.router)
	defer integrations.SetDefaultClient(nil)

	s.Same(s.provider, integrations.Provider())
}

func TestRouterSuite(t *testing.T) {
	suite.Run(t, &RouterSuite{})
}
