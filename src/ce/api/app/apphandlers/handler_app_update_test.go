package apphandlers_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/stormkit-io/stormkit-io/src/ce/api/admin"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/appcache"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/apphandlers"
	"github.com/stormkit-io/stormkit-io/src/ce/api/oauth/github"
	"github.com/stormkit-io/stormkit-io/src/ce/api/user/usertest"
	"github.com/stormkit-io/stormkit-io/src/ee/api/audit"
	"github.com/stormkit-io/stormkit-io/src/lib/config"
	"github.com/stormkit-io/stormkit-io/src/lib/database/databasetest"
	"github.com/stormkit-io/stormkit-io/src/lib/factory"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp/shttptest"
	"github.com/stormkit-io/stormkit-io/src/lib/types"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
	"github.com/stormkit-io/stormkit-io/src/mocks"
)

type AppUpdateSuite struct {
	suite.Suite
	*factory.Factory

	conn             databasetest.TestDB
	mockCacheService *mocks.CacheInterface
	ghClient         *mocks.GithubClient
}

func (s *AppUpdateSuite) BeforeTest(suiteName, _ string) {
	s.conn = databasetest.InitTx(suiteName)
	s.Factory = factory.New(s.conn)
	s.mockCacheService = &mocks.CacheInterface{}
	appcache.DefaultCacheService = s.mockCacheService
	s.ghClient = &mocks.GithubClient{}
	github.DefaultGithubClient = s.ghClient
	admin.SetMockLicense()
}

func (s *AppUpdateSuite) AfterTest(_, _ string) {
	s.conn.CloseTx()
	appcache.DefaultCacheService = nil
	github.DefaultGithubClient = nil
	admin.ResetMockLicense()
}

// allowRepo makes GitHub report that the user can read owner/name.
func (s *AppUpdateSuite) allowRepo(owner, name string) {
	s.ghClient.On("GetRepo", mock.Anything, owner, name).Return(&github.Repository{
		Private:     utils.Ptr(true),
		Permissions: map[string]bool{"pull": true},
	}, nil, nil).Once()
}

func (s *AppUpdateSuite) Test_SuccessGithub() {
	// Set self-hosted to avoid license checks
	config.SetIsSelfHosted(true)

	usr := s.GetUser()
	mockApp := s.MockApp(usr)

	s.allowRepo("stormkit-io", "test-repo-update")

	s.mockCacheService.On("Reset",
		types.ID(0),
		fmt.Sprintf("^%s(?:--\\d+)?", mockApp.DisplayName),
		"^stormkit-io(?:--\\d+)?").
		Return(nil).
		Once()

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(apphandlers.Services).Router().Handler(),
		shttp.MethodPut,
		"/app",
		map[string]any{
			"appId":       mockApp.ID.String(),
			"repo":        "github/stormkit-io/test-repo-update",
			"displayName": "stormkit-io",
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	a := assert.New(s.T())
	a.Equal(http.StatusOK, response.Code)

	appl, err := app.NewStore().AppByID(context.Background(), mockApp.ID)
	a.NoError(err)
	a.Equal("github/stormkit-io/test-repo-update", appl.Repo)

	audits, err := audit.NewStore().SelectAudits(context.Background(), audit.AuditFilters{
		AppID: mockApp.ID,
	})

	s.NoError(err)
	s.Len(audits, 1)
	s.Equal(audit.Audit{
		ID:          audits[0].ID,
		Timestamp:   audits[0].Timestamp,
		Action:      "UPDATE:APP",
		AppID:       mockApp.ID,
		TeamID:      mockApp.TeamID,
		UserID:      usr.ID,
		UserDisplay: usr.Display(),
		Diff: &audit.Diff{
			Old: audit.DiffFields{
				AppName: mockApp.DisplayName,
				AppRepo: mockApp.Repo,
			},
			New: audit.DiffFields{
				AppName: "stormkit-io",
				AppRepo: "github/stormkit-io/test-repo-update",
			},
		},
	}, audits[0])
}

func (s *AppUpdateSuite) Test_GitlabSuccess() {
	usr := s.GetUser()
	mockApp := s.MockApp(usr)

	s.mockCacheService.On("Reset",
		types.ID(0),
		fmt.Sprintf("^%s(?:--\\d+)?", mockApp.DisplayName),
		"^stormkit-io(?:--\\d+)?").
		Return(nil).
		Once()

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(apphandlers.Services).Router().Handler(),
		shttp.MethodPut,
		"/app",
		map[string]interface{}{
			"appId":       mockApp.ID.String(),
			"repo":        "gitlab/stormkit-io/test-repo-update",
			"displayName": "stormkit-io",
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	s.Equal(http.StatusOK, response.Code)

	appl, err := app.NewStore().AppByID(context.Background(), mockApp.ID)
	s.NoError(err)
	s.Equal("gitlab/stormkit-io/test-repo-update", appl.Repo)
}

func (s *AppUpdateSuite) Test_DuplicateDisplayName() {
	usr := s.GetUser()
	app1 := s.MockApp(usr, map[string]interface{}{"DisplayName": "my-app"})
	app2 := s.MockApp(usr)

	s.allowRepo("stormkit-io", "test-repo-update")

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(apphandlers.Services).Router().Handler(),
		shttp.MethodPut,
		"/app",
		map[string]interface{}{
			"appId":       app2.ID.String(),
			"repo":        "github/stormkit-io/test-repo-update",
			"displayName": app1.DisplayName,
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	expected := fmt.Sprintf(`{"errors":{"displayName":"%s"},"ok":false}`, app.ErrDuplicateDisplayName.Error())
	s.Equal(http.StatusBadRequest, response.Code)
	s.Equal(expected, response.String())
}

// Test_GithubRepo_NoAccess verifies that an app cannot be pointed at a GitHub
// repository the user's own GitHub account cannot read.
func (s *AppUpdateSuite) Test_GithubRepo_NoAccess() {
	usr := s.GetUser()
	appl := s.MockApp(usr)

	s.ghClient.On("GetRepo", mock.Anything, "victim-org", "secret-app").
		Return(nil, &github.Response{Response: &http.Response{StatusCode: http.StatusNotFound}}, nil).
		Once()

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(apphandlers.Services).Router().Handler(),
		shttp.MethodPut,
		"/app",
		map[string]any{
			"appId":       appl.ID.String(),
			"repo":        "github/victim-org/secret-app",
			"displayName": appl.DisplayName,
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	s.Equal(http.StatusBadRequest, response.Code)
	s.Equal(github.ErrRepoNoAccess.Error(), response.Map()["errors"].(map[string]any)["repo"])

	stored, err := app.NewStore().AppByID(context.Background(), appl.ID)
	s.NoError(err)
	s.Equal(appl.Repo, stored.Repo)
}

// Test_SameRepo_NoGithubCheck verifies that renaming an app without changing its
// repository does not ask GitHub, so teammates without GitHub access can still rename it.
func (s *AppUpdateSuite) Test_SameRepo_NoGithubCheck() {
	usr := s.GetUser()
	appl := s.MockApp(usr)

	s.mockCacheService.On("Reset", types.ID(0), mock.Anything, mock.Anything).Return(nil).Once()

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(apphandlers.Services).Router().Handler(),
		shttp.MethodPut,
		"/app",
		map[string]any{
			"appId":       appl.ID.String(),
			"repo":        appl.Repo,
			"displayName": "renamed-app",
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	s.Equal(http.StatusOK, response.Code)
	s.ghClient.AssertNotCalled(s.T(), "GetRepo", mock.Anything, mock.Anything, mock.Anything)
}

func (s *AppUpdateSuite) Test_SwitchinToBareApp() {
	usr := s.MockUser()
	app := s.MockApp(usr)

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(apphandlers.Services).Router().Handler(),
		shttp.MethodPut,
		"/app",
		map[string]any{
			"appId": app.ID.String(),
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	expected := `{
		"error": "It's not possible to convert an existing app to a bare app. Please create a new app instead." 
	}`

	s.Equal(http.StatusBadRequest, response.Code)
	s.JSONEq(expected, response.String())
}

func (s *AppUpdateSuite) Test_InvalidDisplayName() {
	usr := s.GetUser()
	appl := s.MockApp(usr)

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(apphandlers.Services).Router().Handler(),
		shttp.MethodPut,
		"/app",
		map[string]interface{}{
			"appId":       appl.ID.String(),
			"repo":        "github/stormkit-io/test-repo-update",
			"displayName": "invalid display-name",
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	expected := fmt.Sprintf(`{
		"errors": { "displayName": "%s" },
		"ok": false
	}`, app.ErrInvalidDisplayName.Error())

	s.Equal(http.StatusBadRequest, response.Code)
	s.JSONEq(expected, response.String())
}

func (s *AppUpdateSuite) Test_InvalidRepoProvider() {
	usr := s.GetUser()
	appl := s.MockApp(usr)

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(apphandlers.Services).Router().Handler(),
		shttp.MethodPut,
		"/app",
		map[string]any{
			"appId":       appl.ID.String(),
			"repo":        "unknown.org/stormkit-io/app-www.git",
			"displayName": "my-display",
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	expected := fmt.Sprintf(`{"errors":{"repo":"%s"},"ok":false}`, app.ErrRepoInvalidProvider.Error())
	s.Equal(http.StatusBadRequest, response.Code)
	s.Equal(expected, response.String())
}

func TestHandlerAppUpdate(t *testing.T) {
	suite.Run(t, &AppUpdateSuite{})
}
