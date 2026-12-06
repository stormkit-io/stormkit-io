package buildconf_test

import (
	"context"
	"encoding/json"
	"github.com/stormkit-io/stormkit-io/src/lib/types"
	"testing"

	"github.com/stormkit-io/stormkit-io/src/ce/api/app/buildconf"
	"github.com/stormkit-io/stormkit-io/src/lib/config"
	"github.com/stormkit-io/stormkit-io/src/lib/database/databasetest"
	"github.com/stormkit-io/stormkit-io/src/lib/factory"
	"github.com/stretchr/testify/suite"
	"gopkg.in/guregu/null.v3"
)

type EnvModelSuite struct {
	suite.Suite
	*factory.Factory

	conn databasetest.TestDB
}

func (s *EnvModelSuite) BeforeTest(suiteName, _ string) {
	s.conn = databasetest.InitTx(suiteName)
	s.Factory = factory.New(s.conn)
}

func (s *EnvModelSuite) AfterTest(_, _ string) {
	s.conn.CloseTx()
}

func (s *EnvModelSuite) Test_Config_Validation() {
	config := &buildconf.Env{}

	s.Equal([]string{
		"Branch is a required field",
		"Name is a required field",
	}, buildconf.Validate(config))

	config.Name = "Some invalid env"
	config.Branch = "Valid-Env-1015+=/z"

	s.Equal([]string{
		"Environment name can only contain alphanumeric characters and hyphens",
	}, buildconf.Validate(config))

	config.Name = "Some-Valid-Env-Name"
	config.Branch = "I'm invalid"

	s.Equal([]string{
		"Branch name can only contain following characters: alphanumeric, -, +, /, ., and =",
	}, buildconf.Validate(config))

	config.Branch = "valid-branch"
	config.AutoDeployBranches = null.StringFrom("(invalid-regex")

	s.Equal([]string{
		"Auto deploy branches regex is invalid: error parsing regexp: missing closing ) in `(invalid-regex`",
	}, buildconf.Validate(config))
}

// Test_Config_Validation_FilePaths verifies that the redirects and headers
// files cannot point outside the repository, nor the error file outside the
// output folder.
func (s *EnvModelSuite) Test_Config_Validation_FilePaths() {
	config := &buildconf.Env{
		Name:   "production",
		Branch: "main",
		Data: &buildconf.BuildConf{
			RedirectsFile: "/../../../../etc/hosts",
			HeadersFile:   "config/../../_headers",
			ErrorFile:     "/../../proc/self/environ",
		},
	}

	s.Equal([]string{
		"Redirects file must point inside the repository",
		"Headers file must point inside the repository",
		"Error file must point inside the output folder",
	}, buildconf.Validate(config))

	config.Data.RedirectsFile = "/config/redirects.json"
	config.Data.HeadersFile = "/_headers"
	config.Data.ErrorFile = "/errors/404.html"

	s.Nil(buildconf.Validate(config))
}

// Test_Config_Validation_FilePaths_Monorepo verifies that the redirects and
// headers files may climb from the working directory up to the repository
// root, but not above it.
func (s *EnvModelSuite) Test_Config_Validation_FilePaths_Monorepo() {
	config := &buildconf.Env{
		Name:   "production",
		Branch: "main",
		Data: &buildconf.BuildConf{
			WorkDir:       "apps/web",
			RedirectsFile: "/../../redirects.json",
			HeadersFile:   "../../config/_headers",
		},
	}

	s.Nil(buildconf.Validate(config))

	config.Data.RedirectsFile = "/../../../redirects.json"

	s.Equal([]string{"Redirects file must point inside the repository"}, buildconf.Validate(config))

	config.Data.WorkDir = "/"
	config.Data.RedirectsFile = "../redirects.json"
	config.Data.HeadersFile = "_headers"

	s.Equal([]string{"Redirects file must point inside the repository"}, buildconf.Validate(config))

	config.Data.WorkDir = "../other-repo"
	config.Data.RedirectsFile = "redirects.json"

	s.Equal([]string{
		"Working directory must point inside the repository",
		"Redirects file must point inside the repository",
		"Headers file must point inside the repository",
	}, buildconf.Validate(config))

	config.Data.WorkDir = ""
	config.Data.RedirectsFile = "/../../../redirects.json"
	config.Data.Vars = map[string]string{"SK_CWD": "packages/site/web"}

	s.Nil(buildconf.Validate(config))
}

// Test_Config_Validation_ServerCmdOnCloud verifies that a server command is
// rejected on Stormkit Cloud and accepted on self-hosted instances.
func (s *EnvModelSuite) Test_Config_Validation_ServerCmdOnCloud() {
	env := &buildconf.Env{
		Name:   "production",
		Branch: "main",
		Data:   &buildconf.BuildConf{ServerCmd: "node server.js"},
	}

	s.Nil(buildconf.Validate(env))

	config.SetIsStormkitCloud(true)
	defer config.SetIsStormkitCloud(false)

	s.Equal([]string{
		"Server commands are only supported on self-hosted Stormkit",
	}, buildconf.Validate(env))
}

// Test_Config_Validation_ServerCmdOnComputeMachine verifies that on Stormkit
// Cloud, a server command is accepted for an app placed on a machine of its
// team's owner.
func (s *EnvModelSuite) Test_Config_Validation_ServerCmdOnComputeMachine() {
	usr := s.MockUser()
	app := s.MockApp(usr)

	s.MockComputeMachine(usr, app)

	config.SetIsStormkitCloud(true)
	defer config.SetIsStormkitCloud(false)

	s.Nil(buildconf.Validate(&buildconf.Env{
		AppID:  app.ID,
		Name:   "production",
		Branch: "main",
		Data:   &buildconf.BuildConf{ServerCmd: "node server.js"},
	}))
}

// Test_HasComputeMachine verifies that only an app placed on a machine of its
// team's owner is reported, and only on Stormkit Cloud, the one edition with
// compute tables.
func (s *EnvModelSuite) Test_HasComputeMachine() {
	usr := s.MockUser()
	onMachine := s.MockApp(usr)
	otherOwner := s.MockApp(usr)
	notPlaced := s.MockApp(usr)

	s.MockComputeMachine(usr, onMachine)
	s.MockComputeMachine(s.MockUser(), otherOwner)

	store := buildconf.NewStore()
	ctx := context.Background()

	has, err := store.HasComputeMachine(ctx, onMachine.ID)
	s.NoError(err)
	s.False(has)

	config.SetIsStormkitCloud(true)
	defer config.SetIsStormkitCloud(false)

	for appID, expected := range map[types.ID]bool{onMachine.ID: true, otherOwner.ID: false, notPlaced.ID: false} {
		has, err := store.HasComputeMachine(ctx, appID)
		s.NoError(err)
		s.Equal(expected, has, appID)
	}
}

func (s *EnvModelSuite) Test_JSON_MasksEnvVars() {
	env := buildconf.Env{
		Name:   "production",
		Branch: "main",
		Data: &buildconf.BuildConf{
			Vars: map[string]string{
				"SECRET":    "shh",
				"SK_SECRET": "also-shh",
			},
		},
	}

	build := env.JSON()["build"].(*buildconf.BuildConf)

	// Every value is masked (keys kept), including names that start with SK_.
	s.Equal("", build.Vars["SECRET"])
	s.Equal("", build.Vars["SK_SECRET"])

	// The original Env keeps the real values for internal use.
	s.Equal("shh", env.Data.Vars["SECRET"])
}

// Test_JSON_MasksMailerPassword guards the wide surface: every environment
// serialization (dashboard env GET, public API env list, the list_environments
// MCP tool) goes through Env.JSON, so the SMTP credential must not be in it.
func (s *EnvModelSuite) Test_JSON_MasksMailerPassword() {
	env := buildconf.Env{
		Name: "production",
		MailerConf: &buildconf.MailerConf{
			Host:     "smtp.gmail.com",
			Port:     "587",
			Username: "test",
			Password: "super-secret",
		},
	}

	mailer := env.JSON()["mailer"].(map[string]any)

	s.Equal(buildconf.PasswordPlaceholder, mailer["password"])
	s.Equal("smtp.gmail.com", mailer["host"])

	serialized, err := json.Marshal(env)
	s.NoError(err)
	s.NotContains(string(serialized), "super-secret")

	// The original Env keeps the real value for internal use.
	s.Equal("super-secret", env.MailerConf.Password)
}

func (s *EnvModelSuite) Test_JSON_MasksAuthSecret() {
	env := buildconf.Env{
		Name: "production",
		AuthConf: &buildconf.SKAuthConf{
			Secret: "auth-signing-secret",
			Status: true,
		},
	}

	serialized, err := json.Marshal(env)
	s.NoError(err)
	s.NotContains(string(serialized), "auth-signing-secret")
	s.Contains(string(serialized), `"Status":true`)

	// The original Env keeps the real value for internal use.
	s.Equal("auth-signing-secret", env.AuthConf.Secret)
}

func TestEnvModelSuite(t *testing.T) {
	suite.Run(t, &EnvModelSuite{})
}
