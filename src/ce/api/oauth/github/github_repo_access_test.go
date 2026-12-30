package github_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	gogithub "github.com/google/go-github/v71/github"
	"github.com/stormkit-io/stormkit-io/src/ce/api/oauth/github"
	"github.com/stormkit-io/stormkit-io/src/lib/types"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
	"github.com/stormkit-io/stormkit-io/src/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type CanReadRepoSuite struct {
	suite.Suite
	ghClient *mocks.GithubClient
}

func (s *CanReadRepoSuite) SetupTest() {
	s.ghClient = &mocks.GithubClient{}
	github.DefaultGithubClient = s.ghClient
}

func (s *CanReadRepoSuite) TearDownTest() {
	github.DefaultGithubClient = nil
}

func (s *CanReadRepoSuite) canRead(repo string) (bool, error) {
	return github.CanReadRepo(context.Background(), types.ID(1), repo)
}

func (s *CanReadRepoSuite) response(status int) *github.Response {
	return &github.Response{Response: &http.Response{StatusCode: status}}
}

func (s *CanReadRepoSuite) Test_PrivateRepo_WithPullPermission() {
	s.ghClient.On("GetRepo", mock.Anything, "acme", "secret-app").Return(&github.Repository{
		Private:     utils.Ptr(true),
		Permissions: map[string]bool{"pull": true},
	}, s.response(http.StatusOK), nil).Once()

	canRead, err := s.canRead("github/acme/secret-app")

	s.NoError(err)
	s.True(canRead)
}

func (s *CanReadRepoSuite) Test_PrivateRepo_WithoutPullPermission() {
	s.ghClient.On("GetRepo", mock.Anything, "acme", "secret-app").Return(&github.Repository{
		Private:     utils.Ptr(true),
		Permissions: map[string]bool{"pull": false},
	}, s.response(http.StatusOK), nil).Once()

	canRead, err := s.canRead("github/acme/secret-app")

	s.NoError(err)
	s.False(canRead)
}

func (s *CanReadRepoSuite) Test_PublicRepo() {
	s.ghClient.On("GetRepo", mock.Anything, "acme", "website").Return(&github.Repository{
		Private: utils.Ptr(false),
	}, s.response(http.StatusOK), nil).Once()

	canRead, err := s.canRead("github/acme/website")

	s.NoError(err)
	s.True(canRead)
}

// Test_NotFound verifies that a private repository the user cannot see, which
// GitHub reports as missing, is refused without an error.
func (s *CanReadRepoSuite) Test_NotFound() {
	s.ghClient.On("GetRepo", mock.Anything, "victim-org", "secret-app").
		Return(nil, s.response(http.StatusNotFound), errors.New("404 Not Found")).
		Once()

	canRead, err := s.canRead("github/victim-org/secret-app")

	s.NoError(err)
	s.False(canRead)
}

// Test_InvalidName verifies that names that are not a plain owner/name pair
// are refused before GitHub is asked.
func (s *CanReadRepoSuite) Test_InvalidName() {
	for _, repo := range []string{
		"github/acme/secret-app/../../other",
		"github/acme/..",
		"github/acme/",
		"github//secret-app",
		"github/acme/secret app",
	} {
		canRead, err := s.canRead(repo)

		s.NoError(err, repo)
		s.False(canRead, repo)
	}

	s.ghClient.AssertNotCalled(s.T(), "GetRepo", mock.Anything, mock.Anything, mock.Anything)
}

func (s *CanReadRepoSuite) Test_RateLimited() {
	s.ghClient.On("GetRepo", mock.Anything, "acme", "secret-app").
		Return(nil, s.response(http.StatusForbidden), &gogithub.RateLimitError{Message: "rate limited"}).
		Once()

	canRead, err := s.canRead("github/acme/secret-app")

	s.Error(err)
	s.False(canRead)
}

func (s *CanReadRepoSuite) Test_UnexpectedError() {
	s.ghClient.On("GetRepo", mock.Anything, "acme", "secret-app").
		Return(nil, nil, errors.New("connection reset")).
		Once()

	canRead, err := s.canRead("github/acme/secret-app")

	s.Error(err)
	s.False(canRead)
}

func TestCanReadRepoSuite(t *testing.T) {
	suite.Run(t, new(CanReadRepoSuite))
}
