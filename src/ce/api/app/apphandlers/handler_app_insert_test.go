package apphandlers_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/stormkit-io/stormkit-io/src/ce/api/admin"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/apphandlers"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/buildconf"
	"github.com/stormkit-io/stormkit-io/src/ce/api/oauth/github"
	"github.com/stormkit-io/stormkit-io/src/ce/api/user/usertest"
	"github.com/stormkit-io/stormkit-io/src/ee/api/audit"
	"github.com/stormkit-io/stormkit-io/src/lib/database/databasetest"
	"github.com/stormkit-io/stormkit-io/src/lib/factory"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp/shttptest"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
	"github.com/stormkit-io/stormkit-io/src/mocks"
)

type HandleAppInsertSuite struct {
	suite.Suite
	*factory.Factory

	conn     databasetest.TestDB
	ghClient *mocks.GithubClient
}

func (s *HandleAppInsertSuite) BeforeTest(suiteName, _ string) {
	s.conn = databasetest.InitTx(suiteName)
	s.Factory = factory.New(s.conn)
	s.ghClient = &mocks.GithubClient{}
	github.DefaultGithubClient = s.ghClient
	admin.SetMockLicense()
}

func (s *HandleAppInsertSuite) AfterTest(_, _ string) {
	s.conn.CloseTx()
	github.DefaultGithubClient = nil
	admin.ResetMockLicense()
}

func (s *HandleAppInsertSuite) checkAudits(usr *factory.MockUser, appl *app.App) {
	audits, err := audit.NewStore().SelectAudits(context.Background(), audit.AuditFilters{
		TeamID: appl.TeamID,
	})

	s.NoError(err)
	s.Len(audits, 1)
	s.Equal(audit.Audit{
		ID:          audits[0].ID,
		Timestamp:   audits[0].Timestamp,
		Action:      "CREATE:APP",
		TeamID:      appl.TeamID,
		UserID:      usr.ID,
		UserDisplay: usr.Display(),
		Diff: &audit.Diff{
			New: audit.DiffFields{
				AppName: appl.DisplayName,
				AppRepo: appl.Repo,
			},
		},
	}, audits[0])
}

func (s *HandleAppInsertSuite) Test_GithubRepo() {
	usr := s.MockUser()

	s.ghClient.On("GetRepo", mock.Anything, "stormkit-test-acc", "test-repo").Return(&github.Repository{
		Private:     utils.Ptr(true),
		Permissions: map[string]bool{"pull": true},
	}, nil, nil).Once()

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(apphandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app",
		map[string]string{
			"repo":     "stormkit-test-acc/test-repo",
			"provider": "github",
			"teamId":   usr.DefaultTeamID.String(),
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	s.Equal(http.StatusOK, response.Code)

	body := response.String()

	s.Contains(body, `"repo":"github/stormkit-test-acc/test-repo"`)

	apps, err := app.NewStore().Apps(context.Background(), app.AppsArgs{
		TeamID: usr.DefaultTeamID,
		From:   0,
		Limit:  10,
	})

	s.NoError(err)
	s.Len(apps, 1)

	env, err := buildconf.NewStore().EnvironmentByID(context.Background(), apps[0].ID)
	s.NoError(err)
	s.True(env.AutoDeploy)

	s.checkAudits(usr, apps[0])
}

// Test_GithubRepo_NoAccess verifies that a GitHub repository the user's own
// GitHub account cannot read is refused, even if the instance's GitHub App could clone it.
func (s *HandleAppInsertSuite) Test_GithubRepo_NoAccess() {
	usr := s.MockUser()

	s.ghClient.On("GetRepo", mock.Anything, "victim-org", "secret-app").
		Return(nil, &github.Response{Response: &http.Response{StatusCode: http.StatusNotFound}}, errors.New("404 Not Found")).
		Once()

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(apphandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app",
		map[string]string{
			"repo":     "victim-org/secret-app",
			"provider": "github",
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	s.Equal(http.StatusBadRequest, response.Code)
	s.Equal(github.ErrRepoNoAccess.Error(), response.Map()["errors"].(map[string]any)["repo"])

	apps, err := app.NewStore().Apps(context.Background(), app.AppsArgs{
		TeamID: usr.DefaultTeamID,
		From:   0,
		Limit:  10,
	})

	s.NoError(err)
	s.Len(apps, 0)
}

func (s *HandleAppInsertSuite) Test_BitbucketRepo() {
	usr := s.MockUser()

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(apphandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app",
		map[string]string{
			"repo":     "stormkit-test/test-repo",
			"provider": "bitbucket",
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	s.Equal(http.StatusOK, response.Code)

	body := response.String()
	s.Contains(body, `"repo":"bitbucket/stormkit-test/test-repo"`)

	apps, err := app.NewStore().Apps(context.Background(), app.AppsArgs{
		TeamID: usr.DefaultTeamID,
		From:   0,
		Limit:  10,
	})

	s.NoError(err)
	s.Len(apps, 1)

	env, err := buildconf.NewStore().EnvironmentByID(context.Background(), apps[0].ID)
	s.NoError(err)
	s.True(env.AutoDeploy)

	s.checkAudits(usr, apps[0])
}

// A Bare App is a an app that is created without a repo.
func (s *HandleAppInsertSuite) Test_BareApp() {
	usr := s.MockUser()

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(apphandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app",
		map[string]string{
			"teamId": usr.DefaultTeamID.String(),
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	s.Equal(http.StatusOK, response.Code)
	s.Contains(response.String(), `"repo":""`)

	apps, err := app.NewStore().Apps(context.Background(), app.AppsArgs{
		TeamID: usr.DefaultTeamID,
		From:   0,
		Limit:  10,
	})

	s.NoError(err)
	s.Len(apps, 1)
	s.Equal("", apps[0].Repo)
	s.Equal(usr.DefaultTeamID, apps[0].TeamID)
}

func (s *HandleAppInsertSuite) Test_InvalidRepoProvider() {
	usr := s.MockUser()

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(apphandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app",
		map[string]string{
			"repo":     "stormkit-test/test-repo",
			"provider": "invalid-provider",
			"teamId":   usr.DefaultTeamID.String(),
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	expected := `{"errors":{"provider":"The provider can only be github, gitlab or bitbucket."}}`
	s.Equal(http.StatusBadRequest, response.Code)
	s.Equal(expected, response.String())

	apps, err := app.NewStore().Apps(context.Background(), app.AppsArgs{
		TeamID: usr.DefaultTeamID,
		From:   0,
		Limit:  10,
	})

	s.NoError(err)
	s.Len(apps, 0)
}

func TestHandleAppInsert(t *testing.T) {
	suite.Run(t, &HandleAppInsertSuite{})
}
