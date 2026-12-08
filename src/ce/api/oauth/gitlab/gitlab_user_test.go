package gitlab

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stormkit-io/stormkit-io/src/ce/api/oauth"
	"github.com/stretchr/testify/suite"
	"github.com/xanzy/go-gitlab"
)

type GitlabUserSuite struct {
	suite.Suite
}

// profile returns the user profile built from the given GitLab /user response.
func (s *GitlabUserSuite) profile(body string) *oauth.User {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))

	defer server.Close()

	client, err := gitlab.NewOAuthClient("token", gitlab.WithBaseURL(server.URL))

	s.Require().NoError(err)

	usr, err := (&Gitlab{Client: client, user: &oauth.User{}}).UserProfile()

	s.Require().NoError(err)

	return usr
}

func (s *GitlabUserSuite) Test_UserProfile_ConfirmedEmail() {
	usr := s.profile(`{"username":"jdoe","email":"jdoe@example.org","confirmed_at":"2026-01-02T03:04:05Z"}`)

	s.Equal([]oauth.Email{{Address: "jdoe@example.org", IsPrimary: true, IsVerified: true}}, usr.Emails)
}

// Test_UserProfile_UnconfirmedEmail verifies that an address GitLab has not
// confirmed is not reported as verified.
func (s *GitlabUserSuite) Test_UserProfile_UnconfirmedEmail() {
	usr := s.profile(`{"username":"jdoe","email":"jdoe@example.org","confirmed_at":null}`)

	s.Equal([]oauth.Email{{Address: "jdoe@example.org", IsPrimary: true, IsVerified: false}}, usr.Emails)
}

func TestGitlabUserSuite(t *testing.T) {
	suite.Run(t, new(GitlabUserSuite))
}
