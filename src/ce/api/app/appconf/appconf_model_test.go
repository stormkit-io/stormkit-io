package appconf_test

import (
	"context"
	"fmt"
	"github.com/stormkit-io/stormkit-io/src/lib/config"
	"net/http"
	"testing"

	"github.com/stormkit-io/stormkit-io/src/ce/api/app/appconf"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/authwall"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/buildconf"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/deploy"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/redirects"
	"github.com/stormkit-io/stormkit-io/src/lib/database/databasetest"
	"github.com/stormkit-io/stormkit-io/src/lib/factory"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/lib/types"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
	"github.com/stretchr/testify/suite"
)

type appconfSuite struct {
	suite.Suite
	*factory.Factory

	manifest *deploy.BuildManifest
	depls    []*factory.MockDeployment
	depl     *factory.MockDeployment
	user     *factory.MockUser
	app      *factory.MockApp
	env      *factory.MockEnv
	ctx      context.Context
	domains  []*buildconf.DomainModel
	conn     databasetest.TestDB
}

func (s *appconfSuite) SetupSuite() {
	s.conn = databasetest.InitTx("appconf_model_suite")
	s.Factory = factory.New(s.conn)

	s.ctx = context.Background()
	s.user = s.MockUser()
	s.app = s.MockApp(s.user)
	s.env = s.MockEnv(s.app, map[string]any{
		"Data": &buildconf.BuildConf{
			BuildCmd:   "npm run build",
			ServerCmd:  "node index.js",
			ErrorFile:  "/index.html",
			DistFolder: "build",
			Vars: map[string]string{
				"NODE_ENV": "production",
			},
			Redirects: []redirects.Redirect{
				{From: "/path-1", To: "/path-2"},
				{From: "/path-3", To: "/path-4"},
			},
		},
	})

	s.domains = []*buildconf.DomainModel{
		{
			AppID:      s.app.ID,
			EnvID:      s.env.ID,
			Name:       "example.org",
			Verified:   true,
			VerifiedAt: utils.NewUnix(),
		},
		{
			AppID:      s.app.ID,
			EnvID:      s.env.ID,
			Name:       "www.example.org",
			Verified:   true,
			VerifiedAt: utils.NewUnix(),
		},
	}

	s.NoError(buildconf.DomainStore().Insert(context.Background(), s.domains[0]))
	s.NoError(buildconf.DomainStore().Insert(context.Background(), s.domains[1]))

	s.manifest = &deploy.BuildManifest{
		Redirects: []deploy.Redirect{
			{From: "/my-path", To: "/my-new-path", Status: http.StatusPermanentRedirect},
		},
		StaticFiles: deploy.StaticFiles{
			"/Index.html":           {"Content-Type": "text/html"},
			"/_stormkit/OAuth.html": {"Content-Type": "text/html"},
		},
	}

	s.depl = s.MockDeployment(s.env, map[string]any{
		"UploadResult": &deploy.UploadResult{
			ClientLocation: "aws:s3-bucket-name/s3-key-prefix",
			ServerLocation: "aws:arn:aws:lambda:eu-central-1:account-id:function:lambda-name",
		},
		"BuildManifest": s.manifest,
	})

	// Create 3 additional deployments to increase test reliability
	s.depls = s.MockDeployments(3, s.env)

	snippets := []*buildconf.Snippet{
		{Title: "Snippet 1", Content: "S1", Enabled: true, Prepend: false, Location: "body", AppID: s.app.ID, EnvID: s.env.ID},
		{Title: "Snippet 2", Content: "S2", Enabled: true, Prepend: true, Location: "body", AppID: s.app.ID, EnvID: s.env.ID},
		{Title: "Snippet 3", Content: "S3", Enabled: false, Prepend: false, Location: "head", AppID: s.app.ID, EnvID: s.env.ID},
		{Title: "Snippet 4", Content: "S4", Enabled: true, Prepend: true, Location: "head", AppID: s.app.ID, EnvID: s.env.ID},
		{Title: "Snippet 5", Content: "S5", Enabled: true, Prepend: true, Location: "head", AppID: s.app.ID, EnvID: s.env.ID, Rules: &buildconf.SnippetRule{Hosts: []string{"example.org"}}},
	}

	s.NoError(buildconf.SnippetsStore().Insert(s.ctx, snippets))

	// An environment serves exactly one deployment.
	settings := []*deploy.PublishSettings{
		{
			EnvID:        s.env.ID,
			DeploymentID: s.depl.ID,
			NoCacheReset: true,
		},
	}

	s.NoError(deploy.NewStore().Publish(context.Background(), settings...))
}

func (s *appconfSuite) AfterTest(_, _ string) {
	authwall.Store().SetAuthWallConfig(context.Background(), s.env.ID, nil)
}

func (s *appconfSuite) TearDownSuite() {
	s.conn.CloseTx()
	shttp.DefaultRequest = nil
}

func (s *appconfSuite) Test_ByDeploymentID() {
	s.NoError(authwall.Store().SetAuthWallConfig(context.Background(), s.env.ID, &authwall.Config{
		Status: "all",
	}))

	configs, err := appconf.NewStore().Configs(s.ctx, appconf.ConfigFilters{
		DeploymentID: s.depl.ID,
		DisplayName:  s.app.DisplayName,
	})

	s.NoError(err)
	s.Len(configs, 1)
	s.Equal(s.depl.ID, configs[0].DeploymentID)
	s.Equal(s.depl.AppID, configs[0].AppID)
	s.Equal(types.ID(0), configs[0].DomainID)
	s.Equal("all", configs[0].AuthWall)
	s.Equal("node index.js", configs[0].ServerCmd)
	s.Equal("aws:arn:aws:lambda:eu-central-1:account-id:function:lambda-name", configs[0].FunctionLocation)
	s.Equal("aws:s3-bucket-name/s3-key-prefix", configs[0].StorageLocation)
	s.Equal(&appconf.SnippetInjection{
		HeadPrepend: "S4",
		BodyAppend:  "S1",
		BodyPrepend: "S2",
	}, appconf.SnippetsHTML(configs[0].Snippets))
}

// Test_ByDeploymentID_Compute verifies that an app placed on a machine gets
// the machine's address and the decrypted secret.
func (s *appconfSuite) Test_ByDeploymentID_Compute() {
	config.SetIsStormkitCloud(true)
	defer config.SetIsStormkitCloud(false)

	machine := s.MockComputeMachine(s.user, s.app)

	configs, err := appconf.NewStore().Configs(s.ctx, appconf.ConfigFilters{DeploymentID: s.depl.ID, DisplayName: s.app.DisplayName})

	s.Require().NoError(err)
	s.Require().Len(configs, 1)
	s.Equal("10.0.0.5:8080", configs[0].ComputeAddress)
	s.Equal("my-secret", configs[0].ComputeSecret)

	// Other editions have no compute tables, so the query must not read them.
	config.SetIsStormkitCloud(false)

	configs, err = appconf.NewStore().Configs(s.ctx, appconf.ConfigFilters{DeploymentID: s.depl.ID, DisplayName: s.app.DisplayName})

	s.Require().NoError(err)
	s.Require().Len(configs, 1)
	s.Empty(configs[0].ComputeAddress)

	_, err = s.conn.Exec("DELETE FROM compute_machines WHERE machine_id = $1", machine.ID)
	s.Require().NoError(err)
}

// Test_ByDeploymentID_Compute_OtherOwner verifies that a machine of someone
// other than the team's owner is ignored, so an app never runs on a machine
// its owner does not pay for.
func (s *appconfSuite) Test_ByDeploymentID_Compute_OtherOwner() {
	config.SetIsStormkitCloud(true)
	defer config.SetIsStormkitCloud(false)

	machine := s.MockComputeMachine(s.MockUser(), s.app)

	configs, err := appconf.NewStore().Configs(s.ctx, appconf.ConfigFilters{DeploymentID: s.depl.ID, DisplayName: s.app.DisplayName})

	s.Require().NoError(err)
	s.Require().Len(configs, 1)
	s.Empty(configs[0].ComputeAddress)

	_, err = s.conn.Exec("DELETE FROM compute_machines WHERE machine_id = $1", machine.ID)
	s.Require().NoError(err)
}

// Test_ByDeploymentID_ReservedFiles verifies that files under /_stormkit/ are
// kept out of the served static files.
func (s *appconfSuite) Test_ByDeploymentID_ReservedFiles() {
	configs, err := appconf.NewStore().Configs(s.ctx, appconf.ConfigFilters{
		DeploymentID: s.depl.ID,
		DisplayName:  s.app.DisplayName,
	})

	s.Require().NoError(err)
	s.Require().Len(configs, 1)

	s.Equal(appconf.StaticFileConfig{
		"/index.html": {FileName: "/Index.html", Headers: map[string]string{"Content-Type": "text/html"}},
	}, configs[0].StaticFiles)

	s.Equal(appconf.StaticFileConfig{
		"/_stormkit/oauth.html": {FileName: "/_stormkit/OAuth.html", Headers: map[string]string{"Content-Type": "text/html"}},
	}, configs[0].ReservedFiles)
}

func (s *appconfSuite) Test_ByDeploymentID_Snippets_ProdDomain() {
	s.NoError(authwall.Store().SetAuthWallConfig(context.Background(), s.env.ID, &authwall.Config{
		Status: "dev",
	}))

	configs, err := appconf.NewStore().Configs(s.ctx, appconf.ConfigFilters{
		HostName: "example.org",
	})

	s.NoError(err)
	s.Len(configs, 1)
	s.Equal("", configs[0].CertKey)
	s.Equal("", configs[0].CertValue)
	s.Equal(s.depl.ID, configs[0].DeploymentID)
	s.Equal(s.depl.AppID, configs[0].AppID)
	s.Equal("dev", configs[0].AuthWall)
	s.Equal("aws:arn:aws:lambda:eu-central-1:account-id:function:lambda-name", configs[0].FunctionLocation)
	s.Equal("aws:s3-bucket-name/s3-key-prefix", configs[0].StorageLocation)
	s.Equal(&appconf.SnippetInjection{
		HeadPrepend: "S4S5",
		BodyAppend:  "S1",
		BodyPrepend: "S2",
	}, appconf.SnippetsHTML(configs[0].Snippets))
}

func (s *appconfSuite) Test_ByDeploymentID_Snippets_DevDomain() {
	snippet := &buildconf.Snippet{
		Title:    "Snippet only for dev domains",
		Content:  "SX",
		Enabled:  true,
		Prepend:  false,
		Location: "body",
		AppID:    s.app.ID,
		EnvID:    s.env.ID,
		Rules: &buildconf.SnippetRule{
			Hosts: []string{"*.dev"},
		},
	}

	s.NoError(buildconf.SnippetsStore().Insert(s.ctx, []*buildconf.Snippet{snippet}))

	defer func() {
		s.NoError(buildconf.SnippetsStore().Delete(s.ctx, []types.ID{snippet.ID}, s.env.ID))
	}()

	configs, err := appconf.NewStore().Configs(s.ctx, appconf.ConfigFilters{
		HostName:     fmt.Sprintf("%s.stormkit:8888", s.app.DisplayName),
		DeploymentID: s.depl.ID,
		DisplayName:  s.app.DisplayName,
	})

	s.NoError(err)
	s.Len(configs, 1)
	s.Equal(s.depl.ID, configs[0].DeploymentID)
	s.Equal(s.depl.AppID, configs[0].AppID)
	s.Equal(types.ID(0), configs[0].DomainID)
	s.Equal("", configs[0].AuthWall)
	s.Equal("/index.html", configs[0].ErrorFile)
	s.Equal("aws:arn:aws:lambda:eu-central-1:account-id:function:lambda-name", configs[0].FunctionLocation)
	s.Equal("aws:s3-bucket-name/s3-key-prefix", configs[0].StorageLocation)
	s.Equal(&appconf.SnippetInjection{
		HeadPrepend: "S4",
		BodyAppend:  "S1SX",
		BodyPrepend: "S2",
	}, appconf.SnippetsHTML(configs[0].Snippets))
}

func (s *appconfSuite) Test_ByDomainName() {
	s.NoError(buildconf.DomainStore().UpdateDomainCert(context.Background(), &buildconf.DomainModel{
		ID: s.domains[0].ID,
		CustomCert: &buildconf.CustomCert{
			Value: "cert-value",
			Key:   "cert-key",
		},
	}))

	defer func() {
		s.NoError(buildconf.DomainStore().UpdateDomainCert(context.Background(), &buildconf.DomainModel{
			ID: s.domains[0].ID,
		}))
	}()

	configs, err := appconf.NewStore().Configs(s.ctx, appconf.ConfigFilters{
		HostName: "example.org",
	})

	s.NoError(err)
	s.Len(configs, 1)

	// Deployment 1
	s.Equal(s.depl.ID, configs[0].DeploymentID)
	s.Equal(s.depl.AppID, configs[0].AppID)
	s.Equal("cert-value", configs[0].CertValue)
	s.Equal("cert-key", configs[0].CertKey)
	s.Equal(s.domains[0].ID, configs[0].DomainID)
	s.Greater(configs[0].DomainID, types.ID(0))
	s.Equal("aws:arn:aws:lambda:eu-central-1:account-id:function:lambda-name", configs[0].FunctionLocation)
	s.Equal("aws:s3-bucket-name/s3-key-prefix", configs[0].StorageLocation)
	s.Equal(&appconf.SnippetInjection{
		HeadPrepend: "S4S5",
		BodyAppend:  "S1",
		BodyPrepend: "S2",
	}, appconf.SnippetsHTML(configs[0].Snippets))

	s.Equal([]redirects.Redirect{
		// This one is the redirects defined from the UI (takes precedence)
		{From: "/path-1", To: "/path-2"},
		{From: "/path-3", To: "/path-4"},
		// This one is coming from deployment redirects.json
		{From: "/my-path", To: "/my-new-path", Status: 308},
	}, configs[0].Redirects)

	s.Equal(&appconf.SnippetInjection{
		HeadPrepend: "S4S5",
		BodyAppend:  "S1",
		BodyPrepend: "S2",
	}, appconf.SnippetsHTML(configs[0].Snippets))
}

func (s *appconfSuite) Test_ByDisplayName() {
	configs, err := appconf.NewStore().Configs(s.ctx, appconf.ConfigFilters{
		HostName:    fmt.Sprintf("%s--%s.stormkit:8888", s.app.DisplayName, s.env.Name),
		DisplayName: s.app.DisplayName,
		EnvName:     s.env.Name,
	})

	s.NoError(err)
	s.Len(configs, 1)

	// Deployment 1
	s.Equal(s.depl.ID, configs[0].DeploymentID)
	s.Equal(s.depl.AppID, configs[0].AppID)
	s.Equal("aws:arn:aws:lambda:eu-central-1:account-id:function:lambda-name", configs[0].FunctionLocation)
	s.Equal("aws:s3-bucket-name/s3-key-prefix", configs[0].StorageLocation)
	s.Equal(&appconf.SnippetInjection{
		HeadPrepend: "S4",
		BodyAppend:  "S1",
		BodyPrepend: "S2",
	}, appconf.SnippetsHTML(configs[0].Snippets))

	s.Equal(&appconf.SnippetInjection{
		HeadPrepend: "S4",
		BodyAppend:  "S1",
		BodyPrepend: "S2",
	}, appconf.SnippetsHTML(configs[0].Snippets))
}

// This test case is useful especially for self-hosted clients where they'd like to
// test additional domains by adding a custom domain.
func (s *appconfSuite) Test_ByStormkitDevSubdomain() {
	domain := &buildconf.DomainModel{
		AppID:      s.app.ID,
		EnvID:      s.env.ID,
		Name:       "my-test.stormkit:8888",
		Verified:   true,
		VerifiedAt: utils.NewUnix(),
	}

	s.NoError(buildconf.DomainStore().Insert(context.Background(), domain))

	defer func() {
		s.NoError(buildconf.DomainStore().DeleteDomain(context.Background(), buildconf.DeleteDomainArgs{
			DomainID: domain.ID,
		}))
	}()

	configs, err := appconf.NewStore().Configs(s.ctx, appconf.ConfigFilters{
		HostName:    "my-test.stormkit:8888",
		DisplayName: "my-test",
		EnvName:     "production",
	})

	s.NoError(err)
	s.Len(configs, 1)

	// Deployment 1
	s.Equal(s.depl.ID, configs[0].DeploymentID)
	s.Equal(s.depl.AppID, configs[0].AppID)
	// The host matched a verified custom domain, so the domain row is resolved
	// even though the host name looks like a managed subdomain.
	s.Equal(domain.ID, configs[0].DomainID)
	s.Equal("aws:arn:aws:lambda:eu-central-1:account-id:function:lambda-name", configs[0].FunctionLocation)
	s.Equal("aws:s3-bucket-name/s3-key-prefix", configs[0].StorageLocation)
	s.Equal(&appconf.SnippetInjection{
		HeadPrepend: "S4",
		BodyAppend:  "S1",
		BodyPrepend: "S2",
	}, appconf.SnippetsHTML(configs[0].Snippets))

	s.Equal(&appconf.SnippetInjection{
		HeadPrepend: "S4",
		BodyAppend:  "S1",
		BodyPrepend: "S2",
	}, appconf.SnippetsHTML(configs[0].Snippets))
}

// A custom domain can live under the dev domain — www.example.org while the dev
// domain is example.org. ParseHost reads such a host as the subdomain "www", so
// the lookup goes through the display-name query. It has to come back with the
// domain row all the same, otherwise the request is treated as a dev endpoint
// and loses its analytics, its certificate and its indexability.
func (s *appconfSuite) Test_ByDisplayName_CustomDomainUnderDevDomain() {
	s.NoError(buildconf.DomainStore().UpdateDomainCert(context.Background(), &buildconf.DomainModel{
		ID: s.domains[1].ID,
		CustomCert: &buildconf.CustomCert{
			Value: "www-cert-value",
			Key:   "www-cert-key",
		},
	}))

	defer func() {
		s.NoError(buildconf.DomainStore().UpdateDomainCert(context.Background(), &buildconf.DomainModel{
			ID: s.domains[1].ID,
		}))
	}()

	configs, err := appconf.NewStore().Configs(s.ctx, appconf.ConfigFilters{
		HostName:    "www.example.org",
		DisplayName: "www",
		EnvName:     "production",
	})

	s.NoError(err)
	s.Len(configs, 1)
	s.Equal(s.depl.ID, configs[0].DeploymentID)
	s.Equal(s.domains[1].ID, configs[0].DomainID)
	s.Greater(configs[0].DomainID, types.ID(0))
	s.Equal("www-cert-value", configs[0].CertValue)
	s.Equal("www-cert-key", configs[0].CertKey)
}

// An app whose display name matches the subdomain must not outrank the verified
// custom domain for the same host.
func (s *appconfSuite) Test_ByDisplayName_DomainWinsOverDisplayNameCollision() {
	other := s.MockApp(s.user, map[string]any{"DisplayName": "www"})
	otherEnv := s.MockEnv(other)
	otherDepl := s.MockDeployment(otherEnv)

	s.NoError(deploy.NewStore().Publish(context.Background(), &deploy.PublishSettings{
		EnvID:        otherEnv.ID,
		DeploymentID: otherDepl.ID,
		NoCacheReset: true,
	}))

	configs, err := appconf.NewStore().Configs(s.ctx, appconf.ConfigFilters{
		HostName:    "www.example.org",
		DisplayName: "www",
		EnvName:     "production",
	})

	s.NoError(err)
	s.Require().NotEmpty(configs)
	s.Equal(s.domains[1].ID, configs[0].DomainID)
	s.Equal(s.depl.ID, configs[0].DeploymentID)
}

func TestAppConf(t *testing.T) {
	suite.Run(t, &appconfSuite{})
}
