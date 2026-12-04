package deployhandlers_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stormkit-io/stormkit-io/src/ce/api/app/appcache"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/buildconf"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/deploy"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/deploy/deployhandlers"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/deploy/deployhooks"
	"github.com/stormkit-io/stormkit-io/src/ce/api/user"
	"github.com/stormkit-io/stormkit-io/src/ce/api/user/usertest"
	"github.com/stormkit-io/stormkit-io/src/lib/config"
	"github.com/stormkit-io/stormkit-io/src/lib/database/databasetest"
	"github.com/stormkit-io/stormkit-io/src/lib/factory"
	"github.com/stormkit-io/stormkit-io/src/lib/integrations"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp/shttptest"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
	"github.com/stormkit-io/stormkit-io/src/lib/utils/file"
	"github.com/stormkit-io/stormkit-io/src/lib/utils/mise"
	"github.com/stormkit-io/stormkit-io/src/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"gopkg.in/guregu/null.v3"
)

type HandlerDeployCallbackSuite struct {
	suite.Suite
	*factory.Factory

	conn             databasetest.TestDB
	mockCacheService *mocks.CacheInterface
	mockClient       *mocks.ClientInterface
}

func (s *HandlerDeployCallbackSuite) BeforeTest(suiteName, testName string) {
	s.conn = databasetest.InitTx(suiteName + testName)
	s.Factory = factory.New(s.conn)
	deployhooks.StatusChecksEnabled = false
	s.mockCacheService = &mocks.CacheInterface{}
	s.mockClient = &mocks.ClientInterface{}
	appcache.DefaultCacheService = s.mockCacheService
	integrations.CachedClient = s.mockClient

	config.SetIsStormkitCloud(true)
}

func (s *HandlerDeployCallbackSuite) AfterTest(_, _ string) {
	deployhooks.StatusChecksEnabled = true
	s.mockCacheService = nil
	appcache.DefaultCacheService = nil
	integrations.CachedClient = nil
	s.conn.CloseTx()
}

func (s *HandlerDeployCallbackSuite) Test_CommitInfo_Success() {
	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)
	depl := s.MockDeployment(env, map[string]any{
		"Commit": deploy.CommitInfo{},
	})

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy/callback",
		map[string]any{
			"deployId": utils.EncryptID(depl.ID),
			"commit": map[string]string{
				"sha":     "6acde42",
				"author":  "David Lorenzo",
				"message": "fix: user navigation",
			},
		},
		map[string]string{
			"Authorization": usertest.Authorization(1),
		},
	)

	d, err := deploy.NewStore().DeploymentByID(context.Background(), depl.ID)
	s.NoError(err)
	s.Equal(http.StatusOK, response.Code)
	s.Equal("6acde42", d.Commit.ID.ValueOrZero())
	s.Equal("David Lorenzo", d.Commit.Author.ValueOrZero())
	s.Equal("fix: user navigation", d.Commit.Message.ValueOrZero())
}

func (s *HandlerDeployCallbackSuite) Test_GithubRunID_Success() {
	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)
	depl := s.MockDeployment(env)
	runID := "581785151"

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy/callback",
		map[string]any{
			"deployId": utils.EncryptID(depl.ID),
			"runId":    runID,
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	d, err := deploy.NewStore().DeploymentByID(context.Background(), depl.ID)
	s.NoError(err)
	s.Equal(http.StatusOK, response.Code)
	s.Equal(runID, utils.Int64ToString(d.GithubRunID.ValueOrZero()))
}

func (s *HandlerDeployCallbackSuite) Test_Logs_Success() {
	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)
	depl := s.MockDeployment(env)

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy/callback",
		map[string]any{
			"deployId": utils.EncryptID(depl.ID),
			"logs":     "Hello world",
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	d, err := deploy.
		NewStore().
		MyDeployment(context.Background(), &deploy.DeploymentsQueryFilters{
			DeploymentID: depl.ID,
			IncludeLogs:  utils.Ptr(true),
		})

	s.NoError(err)
	s.Equal(http.StatusOK, response.Code)
	s.Equal("Hello world", d.Logs.ValueOrZero())
}

func (s *HandlerDeployCallbackSuite) Test_StatusChecksLogs_Success() {
	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)
	depl := s.MockDeployment(env, map[string]any{
		"ExitCode": null.IntFrom(0),
	})

	res := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy/callback",
		map[string]any{
			"deployId": utils.EncryptID(depl.ID),
			"logs":     "my-logs",
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	ds, err := deploy.NewStore().MyDeployments(context.Background(), &deploy.DeploymentsQueryFilters{
		DeploymentID: depl.ID,
		IncludeLogs:  utils.Ptr(true),
	})

	s.Len(ds, 1)

	s.NoError(err)
	s.Equal(http.StatusOK, res.Code)
	s.Equal("my-logs", ds[0].StatusChecks.ValueOrZero())
}

func (s *HandlerDeployCallbackSuite) Test_ExitCode_Success() {
	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)
	depl := s.MockDeployment(env, map[string]any{
		"ShouldPublish": true,
	})

	manifest := &deploy.BuildManifest{
		CDNFiles: []deploy.CDNFile{
			{Name: "index.html", Headers: map[string]string{"etag": "12345"}},
		},
	}

	uploadResult := integrations.UploadResult{
		Client: integrations.UploadOverview{
			FilesUploaded: 15,
			BytesUploaded: 5000,
			Location:      "local:/path/to/deployment/client",
		},
	}

	// Should publish the deployment
	s.mockCacheService.On("Reset", env.ID).Return(nil).Once()

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy/callback",
		map[string]any{
			"deployId":        utils.EncryptID(depl.ID),
			"manifest":        manifest,
			"result":          uploadResult,
			"outcome":         "success",
			"hasStatusChecks": false,
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	s.Equal(http.StatusOK, response.Code)

	d, err := deploy.NewStore().DeploymentByID(context.Background(), depl.ID)

	s.NoError(err)
	s.Equal(int64(0), d.ExitCode.ValueOrZero())
	s.Equal(manifest, d.BuildManifest)
	s.Equal(uploadResult.Client.Location, d.UploadResult.ClientLocation)
	s.Equal(uploadResult.Client.BytesUploaded, d.UploadResult.ClientBytes)
	s.Empty(d.UploadResult.ServerBytes)
	s.Empty(d.UploadResult.ServerLocation)
	s.Empty(d.UploadResult.ServerlessBytes)
	s.Empty(d.UploadResult.ServerlessLocation)
	s.Empty(d.UploadResult.MigrationsBytes)
	s.Empty(d.UploadResult.MigrationsLocation)

	depls, err := deploy.NewStore().MyDeployments(context.Background(), &deploy.DeploymentsQueryFilters{
		DeploymentID: d.ID,
		Published:    utils.Ptr(true),
	})

	s.NoError(err)
	s.Len(depls, 1)
}

// useHCloud makes HCloud the storage of the test and returns its cleanup.
// Signing and verifying uploads never reach the storage.
func (s *HandlerDeployCallbackSuite) useHCloud() func() {
	config.Get().HCloud = &config.HCloudConfig{
		AccessKey:     "access-key",
		SecretKey:     "secret-key",
		StorageBucket: "artifacts",
		Region:        "fsn1",
		Endpoint:      "http://127.0.0.1:1",
	}

	client, err := integrations.HCloud(integrations.ClientArgs{})
	s.Require().NoError(err)

	integrations.CachedClient = client

	return func() {
		config.Get().HCloud = nil
		integrations.CachedHCloudClient = nil
	}
}

// exitWithResult reports a successful build of depl with the given result.
func (s *HandlerDeployCallbackSuite) exitWithResult(usr *factory.MockUser, depl *factory.MockDeployment, result integrations.UploadResult, extra ...map[string]any) shttptest.Response {
	payload := map[string]any{
		"deployId":        utils.EncryptID(depl.ID),
		"manifest":        &deploy.BuildManifest{},
		"result":          result,
		"outcome":         "success",
		"hasStatusChecks": false,
	}

	for _, e := range extra {
		for k, v := range e {
			payload[k] = v
		}
	}

	return shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy/callback",
		payload,
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)
}

// Test_ExitCode_HCloud_Stored verifies that a build's own uploads are stored
// as the deployment's locations.
func (s *HandlerDeployCallbackSuite) Test_ExitCode_HCloud_Stored() {
	defer s.useHCloud()()

	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)
	depl := s.MockDeployment(env)
	key := fmt.Sprintf("hcloud:artifacts/%d/%d/", app.ID, depl.ID)

	response := s.exitWithResult(usr, depl, integrations.UploadResult{
		Client: integrations.UploadOverview{Location: key + "sk-client.zip"},
		Server: integrations.UploadOverview{Location: key + "sk-server.zip/server.mjs:handler"},
	})

	s.Equal(http.StatusOK, response.Code)

	d, err := deploy.NewStore().DeploymentByID(context.Background(), depl.ID)
	s.Require().NoError(err)

	s.Equal(int64(0), d.ExitCode.ValueOrZero())
	s.Equal(key+"sk-client.zip", d.UploadResult.ClientLocation)
	s.Equal(key+"sk-server.zip/server.mjs:handler", d.UploadResult.ServerLocation)
}

// Test_ExitCode_HCloud_ForeignLocations verifies that locations other than the
// deployment's own uploads are not stored.
func (s *HandlerDeployCallbackSuite) Test_ExitCode_HCloud_ForeignLocations() {
	defer s.useHCloud()()

	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)

	locations := []func(depl *factory.MockDeployment) string{
		func(depl *factory.MockDeployment) string {
			return fmt.Sprintf("hcloud:artifacts/%d/%d0/sk-client.zip", app.ID, depl.ID)
		},
		func(depl *factory.MockDeployment) string {
			return fmt.Sprintf("hcloud:artifacts/%d/%d/sk-client.zip", app.ID+1, depl.ID)
		},
		func(depl *factory.MockDeployment) string {
			return fmt.Sprintf("hcloud:other-bucket/%d/%d/sk-client.zip", app.ID, depl.ID)
		},
		func(depl *factory.MockDeployment) string {
			return fmt.Sprintf("hcloud:artifacts/%d/%d/other.zip", app.ID, depl.ID)
		},
		func(*factory.MockDeployment) string {
			return "local:/shared/deployments/deployment-1/client"
		},
	}

	for _, location := range locations {
		depl := s.MockDeployment(env)
		reported := location(depl)

		response := s.exitWithResult(usr, depl, integrations.UploadResult{
			Client:     integrations.UploadOverview{Location: reported},
			Migrations: integrations.UploadOverview{Location: reported},
		})

		s.Equal(http.StatusOK, response.Code, reported)

		d, err := deploy.NewStore().DeploymentByID(context.Background(), depl.ID)
		s.Require().NoError(err)

		s.Equal(int64(1), d.ExitCode.ValueOrZero(), reported)
		s.Contains(d.Error.ValueOrZero(), "does not belong to this deployment", reported)
		s.Empty(d.UploadResult.ClientLocation, reported)
		s.Empty(d.UploadResult.MigrationsLocation, reported)
	}
}

// signUploads asks for the upload forms of depl.
func (s *HandlerDeployCallbackSuite) signUploads(usr *factory.MockUser, depl *factory.MockDeployment) shttptest.Response {
	return shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy/callback",
		map[string]any{
			"deployId":    utils.EncryptID(depl.ID),
			"signUploads": true,
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)
}

// Test_SignUploads_Running verifies that a running deployment gets upload
// forms for its own keys.
func (s *HandlerDeployCallbackSuite) Test_SignUploads_Running() {
	defer s.useHCloud()()

	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)
	depl := s.MockDeployment(env)

	response := s.signUploads(usr, depl)
	s.Require().Equal(http.StatusOK, response.Code)

	uploads := integrations.SignedUploads{}
	s.Require().NoError(json.Unmarshal([]byte(response.String()), &uploads))

	s.Len(uploads.Artifacts, 4)
	s.Equal(fmt.Sprintf("%d/%d/sk-client.zip", app.ID, depl.ID), uploads.Artifacts["sk-client.zip"].Fields["key"])
}

// Test_SignUploads_Compute verifies that on Stormkit Cloud, an app running on
// a compute machine gets forms for all of its zips and no credentials to
// publish functions.
func (s *HandlerDeployCallbackSuite) Test_SignUploads_Compute() {
	defer s.useHCloud()()

	config.SetIsStormkitCloud(true)
	defer config.SetIsStormkitCloud(false)

	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)
	depl := s.MockDeployment(env)

	s.MockComputeMachine(usr, app)

	response := s.signUploads(usr, depl)
	s.Require().Equal(http.StatusOK, response.Code)

	uploads := integrations.SignedUploads{}
	s.Require().NoError(json.Unmarshal([]byte(response.String()), &uploads))

	s.Len(uploads.Artifacts, 4)
	s.Nil(uploads.Functions)
}

// Test_SignUploads_AfterExit verifies that once an attempt reported its exit,
// no more links are signed for it, even while its status checks run.
func (s *HandlerDeployCallbackSuite) Test_SignUploads_AfterExit() {
	defer s.useHCloud()()

	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)

	for _, depl := range []*factory.MockDeployment{
		s.MockDeployment(env, map[string]any{"ExitCode": null.IntFrom(0)}),
		s.MockDeployment(env, map[string]any{"ExitCode": null.IntFrom(1)}),
		s.MockDeployment(env, map[string]any{
			"ExitCode":    null.IntFrom(0),
			"BuildConfig": &buildconf.BuildConf{StatusChecks: []buildconf.StatusCheck{{Name: "e2e", Cmd: "npm run e2e"}}},
		}),
	} {
		s.Equal(http.StatusConflict, s.signUploads(usr, depl).Code)
	}
}

// Test_SignUploads_NotSigningStorage verifies that storage holding its own keys
// signs nothing.
func (s *HandlerDeployCallbackSuite) Test_SignUploads_NotSigningStorage() {
	integrations.CachedClient = integrations.Filesys()
	defer func() { integrations.CachedClient = nil }()

	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)
	depl := s.MockDeployment(env)

	response := s.signUploads(usr, depl)

	s.Equal(http.StatusBadRequest, response.Code)
}

// Test_ExitCode_HCloud_KeepsUploadError verifies that the error the runner
// reported stays visible when its result is rejected.
func (s *HandlerDeployCallbackSuite) Test_ExitCode_HCloud_KeepsUploadError() {
	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)
	depl := s.MockDeployment(env)

	defer s.useHCloud()()

	response := s.exitWithResult(usr, depl, integrations.UploadResult{
		Client: integrations.UploadOverview{
			Location: fmt.Sprintf("hcloud:artifacts/%d/%d/other.zip", app.ID, depl.ID),
		},
	}, map[string]any{"outcome": "failure", "error": "cannot upload sk-server.zip: connection reset"})

	s.Equal(http.StatusOK, response.Code)

	d, err := deploy.NewStore().DeploymentByID(context.Background(), depl.ID)
	s.Require().NoError(err)

	s.Contains(d.Error.ValueOrZero(), "cannot upload sk-server.zip: connection reset")
	s.Contains(d.Error.ValueOrZero(), "does not belong to this deployment")
}

func (s *HandlerDeployCallbackSuite) Test_ExitCode_Success_With_StatusChecks() {
	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)
	depl := s.MockDeployment(env, map[string]any{
		"ShouldPublish": true,
	})

	manifest := &deploy.BuildManifest{
		CDNFiles: []deploy.CDNFile{
			{Name: "index.html", Headers: map[string]string{"etag": "12345"}},
		},
	}

	uploadResult := integrations.UploadResult{
		Client: integrations.UploadOverview{
			FilesUploaded: 15,
			BytesUploaded: 5000,
			Location:      "local:/path/to/deployment/client",
		},
	}

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy/callback",
		map[string]any{
			"deployId":        utils.EncryptID(depl.ID),
			"manifest":        manifest,
			"result":          uploadResult,
			"outcome":         "success",
			"hasStatusChecks": true,
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	// This tests simply that we do not publish
	s.Equal(http.StatusOK, response.Code)
}

func (s *HandlerDeployCallbackSuite) Test_ExitCode_EmptyManifest() {
	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)
	depl := s.MockDeployments(2, env, map[string]any{
		"CreatedAt": utils.UnixFrom(time.Now().Add(-8 * time.Minute)),
	})

	manifest := &deploy.BuildManifest{
		FunctionHandler: "server.js:handler",
	}

	uploadResult := integrations.UploadResult{
		Client: integrations.UploadOverview{
			FilesUploaded: 15,
			BytesUploaded: 5000,
			Location:      "local:/path/to/deployment/client",
		},
		Server: integrations.UploadOverview{
			BytesUploaded: 500,
			Location:      "local:/path/to/deployment/server",
		},
		API: integrations.UploadOverview{
			BytesUploaded: 2500,
			Location:      "local:/path/to/deployment/api",
		},
	}

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy/callback",
		map[string]any{
			"deployId": utils.EncryptID(depl[0].ID),
			"manifest": manifest,
			"outcome":  "success",
			"result":   uploadResult,
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	s.Equal(http.StatusOK, response.Code)

	d, err := deploy.NewStore().DeploymentByID(context.Background(), depl[0].ID)

	s.NoError(err)
	s.Equal(int64(0), d.ExitCode.ValueOrZero())
	s.Equal(manifest, d.BuildManifest)
	s.Equal(uploadResult.Client.Location, d.UploadResult.ClientLocation)
	s.Equal(uploadResult.Client.BytesUploaded, d.UploadResult.ClientBytes)
	s.Equal(uploadResult.Server.Location, d.UploadResult.ServerLocation)
	s.Equal(uploadResult.Server.BytesUploaded, d.UploadResult.ServerBytes)
	s.Equal(uploadResult.API.Location, d.UploadResult.ServerlessLocation)
	s.Equal(uploadResult.API.BytesUploaded, d.UploadResult.ServerlessBytes)
	s.True(d.ExitCode.Valid)

	metrics, err := user.NewStore().UserMetrics(context.Background(), user.UserMetricsArgs{UserID: usr.ID})
	s.NoError(err)
	s.NotNil(metrics)
	s.Equal(int64(0), metrics.FunctionInvocations)
	s.Equal(int64(8000), metrics.StorageUsedInBytes) // 5000 + 500 + 2500
	s.Equal(int64(0), metrics.BandwidthUsedInBytes)
	s.Equal(int64(8), metrics.BuildMinutes)
}

func (s *HandlerDeployCallbackSuite) Test_ExitCode_InstallRuntimes() {
	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)
	depl := s.MockDeployments(2, env)

	mockMise := &mocks.MiseInterface{}
	mise.DefaultMise = mockMise
	config.SetIsSelfHosted(true)

	defer func() {
		mise.DefaultMise = nil
		config.SetIsSelfHosted(false)
	}()

	mockMise.On("InstallMise", mock.Anything).Return(nil).Once()
	mockMise.On("InstallGlobal", mock.Anything, "go@1.24").Return("", nil).Once()
	mockMise.On("InstallGlobal", mock.Anything, "node@22").Return("", nil).Once()
	mockMise.On("Prune", mock.Anything, mock.Anything).Return(nil).Once()

	manifest := &deploy.BuildManifest{
		Runtimes: []string{"go@1.24", "node@22"},
	}

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy/callback",
		map[string]any{
			"deployId": utils.EncryptID(depl[0].ID),
			"manifest": manifest,
			"outcome":  "success",
			"result":   integrations.UploadResult{},
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	s.Equal(http.StatusOK, response.Code)
}

func (s *HandlerDeployCallbackSuite) Test_LockDeployment_StatusChecksPassed() {
	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)
	depl := s.MockDeployment(env, map[string]any{
		"ExitCode": null.IntFrom(0),
	})

	// Should publish the deployment
	s.mockCacheService.On("Reset", env.ID).Return(nil).Once()

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy/callback",
		map[string]any{
			"deployId":        utils.EncryptID(depl.ID),
			"outcome":         "success",
			"hasStatusChecks": true,
			"lock":            true,
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	s.Equal(http.StatusOK, response.Code)

	ds, err := deploy.NewStore().MyDeployments(context.Background(), &deploy.DeploymentsQueryFilters{
		DeploymentID: depl.ID,
	})

	s.NoError(err)
	s.Len(ds, 1)
	s.Equal(int64(0), ds[0].ExitCode.ValueOrZero())
	s.True(ds[0].ExitCode.Valid)
	s.True(ds[0].IsLocked())
	s.True(ds[0].StatusChecksPassed.ValueOrZero())
}

func (s *HandlerDeployCallbackSuite) Test_LockDeployment_StatusChecksNotPassed() {
	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)
	depl := s.MockDeployment(env, map[string]any{
		"ExitCode": null.IntFrom(0),
	})

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy/callback",
		map[string]any{
			"deployId":        utils.EncryptID(depl.ID),
			"outcome":         "failed",
			"hasStatusChecks": true,
			"lock":            true,
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	s.Equal(http.StatusOK, response.Code)

	ds, err := deploy.NewStore().MyDeployments(context.Background(), &deploy.DeploymentsQueryFilters{
		DeploymentID: depl.ID,
	})

	s.NoError(err)
	s.Len(ds, 1)
	s.Equal(int64(0), ds[0].ExitCode.ValueOrZero())
	s.True(ds[0].ExitCode.Valid)
	s.True(ds[0].IsLocked())
	s.False(ds[0].StatusChecksPassed.ValueOrZero())
}

func (s *HandlerDeployCallbackSuite) Test_ShouldNotOverwrite() {
	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)
	depl := s.MockDeployment(env, map[string]any{
		"IsImmutable": null.BoolFrom(true),
		"ExitCode":    null.IntFrom(1),
	})

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy/callback",
		map[string]any{
			"deployId": utils.EncryptID(depl.ID),
			"outcome":  "success",
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	s.Equal(http.StatusConflict, response.Code)

	d, err := deploy.NewStore().DeploymentByID(context.Background(), depl.ID)
	s.NoError(err)
	s.Equal(int64(1), d.ExitCode.ValueOrZero())
	s.Equal(true, d.ExitCode.Valid)
}

func (s *HandlerDeployCallbackSuite) Test_InvalidDeployID() {
	usr := s.MockUser()

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy/callback",
		map[string]any{
			"deployId": "1",
			"commit": map[string]string{
				"sha":     "6acde42",
				"author":  "David Lorenzo",
				"message": "fix: user navigation",
			},
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	s.Equal(http.StatusUnauthorized, response.Code)
}

func (s *HandlerDeployCallbackSuite) Test_RunMigrations() {
	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app, map[string]any{
		"SchemaConf": &buildconf.SchemaConf{
			Host:              s.conn.Cfg.Host,
			Port:              s.conn.Cfg.Port,
			DBName:            s.conn.Cfg.DBName,
			SchemaName:        s.conn.Cfg.Schema,
			MigrationPassword: s.conn.Cfg.Password,
			MigrationUserName: s.conn.Cfg.User,
			MigrationsEnabled: true,
			DriverName:        "postgres", // Have to use a real driver here for advisory locks to work
		},
	})

	migrationsFile := "local:/path/to/migrations.zip"

	files := map[string][]byte{
		"001_init.sql":         []byte("CREATE TABLE IF NOT EXISTS test_users (id INT);"),
		"002_drop_users.sql":   []byte("DROP TABLE test_users;"),
		"003_add_index.sql":    []byte("CREATE INDEX idx_test_users ON test_users(id);"), // should fail
		"004_create_table.sql": []byte("CREATE TABLE should_not_be_executed (id INT);"),  // should not be executed
	}

	zipContent, err := file.ZipInMemory(files)
	s.NoError(err)

	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location: migrationsFile,
	}).Return(&integrations.GetFileResult{
		Content: zipContent,
	}, nil).Once()

	messages, results, err := deployhandlers.RunMigrations(context.Background(), deployhandlers.RunMigrationsArgs{
		DeploymentID:   6,
		EnvID:          env.ID,
		Branch:         env.Branch,
		MigrationsFile: migrationsFile,
	})

	s.Error(err, "pq: relation \"test_users\" does not exist")
	s.NotEmpty(results)
	s.Empty(messages)

	store, err := env.SchemaConf.Store(buildconf.SchemaAccessTypeMigrations)
	s.NoError(err)

	defer store.Close()

	migrations, err := store.Migrations(context.Background())
	s.NoError(err)

	s.Len(migrations, 3)

	counter := 0

	fileNames := []string{
		"001_init.sql",
		"002_drop_users.sql",
		"003_add_index.sql",
	}

	for _, fileName := range fileNames {
		s.Equal(fileName, migrations[counter].Name)
		s.Equal(fileName, results[counter].FileName)
		counter++
	}

	s.Empty(results[0].Error)
	s.Empty(results[1].Error)
	s.Equal(`pq: relation "test_users" does not exist`, results[2].Error)
}

func (s *HandlerDeployCallbackSuite) Test_RunMigrations_Failed_FileDoesNotExist() {
	config.SetIsSelfHosted(true)

	file := "local:/path/to/migrations.zip"
	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app, map[string]any{
		"SchemaConf": &buildconf.SchemaConf{
			MigrationsEnabled: true,
		},
	})

	depl := s.MockDeployment(env)

	// Let's simulate missing migrations file
	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location: file,
	}).Return(nil, nil).Once()

	data := deployhandlers.NewDeployCallbackRequest(depl.Deployment)
	data.Outcome = deployhandlers.OutcomeSuccess
	data.Result = integrations.UploadResult{
		Migrations: integrations.UploadOverview{
			Location: file,
		},
	}

	res := deployhandlers.UpdateExit(shttp.NewRequestContext(&http.Request{}), data)

	s.Equal(http.StatusOK, res.Status)

	d, err := deploy.NewStore().DeploymentByID(context.Background(), depl.ID)
	s.NoError(err)
	s.Equal("migrations file not found at location: local:/path/to/migrations.zip", d.Error.ValueOrZero())
}

func (s *HandlerDeployCallbackSuite) Test_RunMigrations_NonDefaultBranch() {
	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app, map[string]any{
		"SchemaConf": &buildconf.SchemaConf{
			MigrationsEnabled: true,
		},
	})

	messages, results, err := deployhandlers.RunMigrations(context.Background(), deployhandlers.RunMigrationsArgs{
		DeploymentID:   6,
		EnvID:          env.ID,
		Branch:         "feature/some-branch",
		MigrationsFile: "local:/path/to/migrations.zip",
	})

	s.NoError(err)
	s.Empty(results)
	s.Len(messages, 1)
	s.Contains(messages[0], "feature/some-branch")
	s.Contains(messages[0], env.Branch)
}

func TestCallbackHandler(t *testing.T) {
	suite.Run(t, &HandlerDeployCallbackSuite{})
}
