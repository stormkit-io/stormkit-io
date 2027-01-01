package hosting_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/smtp"
	"net/url"
	"strings"
	"testing"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stormkit-io/stormkit-io/src/ce/api/admin"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/appconf"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/buildconf"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/skauth"
	"github.com/stormkit-io/stormkit-io/src/ce/api/user"
	"github.com/stormkit-io/stormkit-io/src/ce/hosting"
	"github.com/stormkit-io/stormkit-io/src/lib/config"
	"github.com/stormkit-io/stormkit-io/src/lib/database"
	"github.com/stormkit-io/stormkit-io/src/lib/database/databasetest"
	"github.com/stormkit-io/stormkit-io/src/lib/factory"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/lib/types"
	"github.com/stretchr/testify/suite"
)

type WithSKAuthMagicLinkSuite struct {
	suite.Suite
	*factory.Factory
	conn databasetest.TestDB
	app  *factory.MockApp
}

func (s *WithSKAuthMagicLinkSuite) BeforeTest(suiteName, _ string) {
	truncateMagicLinkAuthTables()
	s.conn = databasetest.InitTx(suiteName)
	s.Factory = factory.New(s.conn)
	s.app = s.MockApp(s.MockUser(nil), nil)
	buildconf.SendMailFunc = func(string, smtp.Auth, string, []string, []byte) error {
		return nil
	}
}

func (s *WithSKAuthMagicLinkSuite) AfterTest(_, _ string) {
	s.conn.CloseTx()
	buildconf.SendMailFunc = buildconf.SendMailWithDeadline
}

func (s *WithSKAuthMagicLinkSuite) setupEnv() (*factory.MockEnv, error) {
	return s.setupEnvWith(setupEnvParams{})
}

func (s *WithSKAuthMagicLinkSuite) setupEnvWithOrigins(allowed []string) (*factory.MockEnv, error) {
	return s.setupEnvWith(setupEnvParams{AllowedOrigins: allowed})
}

type setupEnvParams struct {
	AllowedOrigins []string
	NoMailer       bool
}

// setupEnvWith returns an environment with Stormkit Auth, a magic link
// provider and, unless NoMailer is set, a mailer whose sends BeforeTest stubs
// out.
func (s *WithSKAuthMagicLinkSuite) setupEnvWith(p setupEnvParams) (*factory.MockEnv, error) {
	fields := map[string]any{
		"AuthConf": &buildconf.SKAuthConf{
			Secret:         "test-secret-padded-to-32-chars!!",
			Status:         true,
			AllowedOrigins: p.AllowedOrigins,
		},
		"SchemaConf": &buildconf.SchemaConf{
			SchemaName:        s.conn.Cfg.Schema,
			DBName:            s.conn.Cfg.DBName,
			Port:              s.conn.Cfg.Port,
			Host:              s.conn.Cfg.Host,
			MigrationUserName: s.conn.Cfg.User,
			MigrationPassword: s.conn.Cfg.Password,
			AppUserName:       s.conn.Cfg.User,
			AppPassword:       s.conn.Cfg.Password,
			DriverName:        s.conn.Cfg.DriverName,
		},
	}

	if !p.NoMailer {
		fields["MailerConf"] = &buildconf.MailerConf{
			Host:     "smtp.example.com",
			Port:     "587",
			Username: "test@example.com",
			Password: "secret",
		}
	}

	env := s.MockEnv(s.app, fields)

	store, err := env.SchemaConf.Store(buildconf.SchemaAccessTypeMigrations)

	if err != nil {
		return nil, err
	}

	if err := store.CreateAuthTable(context.Background()); err != nil {
		return nil, err
	}

	err = skauth.NewStore().SaveProvider(context.Background(), skauth.SaveProviderArgs{
		EnvID: env.ID,
		AppID: s.app.ID,
		Provider: &skauth.Provider{
			Name:   skauth.ProviderMagicLink,
			Status: true,
		},
	})

	return env, err
}

func (s *WithSKAuthMagicLinkSuite) hostFor(envID types.ID) *hosting.Host {
	return &hosting.Host{
		Name: "my.example.com",
		Config: &appconf.Config{
			EnvID: envID,
			SKAuth: &buildconf.SKAuthConf{
				Secret:     "test-secret-padded-to-32-chars!!",
				SuccessURL: "/dashboard",
			},
		},
	}
}

func (s *WithSKAuthMagicLinkSuite) magicRequest(host *hosting.Host, path string) *hosting.RequestContext {
	return s.magicRequestWith(host, path, http.MethodGet, "")
}

func (s *WithSKAuthMagicLinkSuite) magicRequestWith(host *hosting.Host, path, method, origin string) *hosting.RequestContext {
	pieces := strings.SplitN(path, "?", 2)
	rawPath := pieces[0]
	query := ""

	if len(pieces) > 1 {
		query = pieces[1]
	}

	header := make(http.Header)

	if origin != "" {
		header.Set("Origin", origin)
	}

	rq := &hosting.RequestContext{
		Host: host,
		RequestContext: shttp.NewRequestContext(&http.Request{
			Method: method,
			Header: header,
			URL: &url.URL{
				Scheme:   "https",
				Host:     host.Name,
				Path:     rawPath,
				RawQuery: query,
				RawPath:  rawPath,
			},
		}),
	}

	rq.OriginalPath = rawPath

	return rq
}

// exchangeNativeCode posts a deep-link code and verifier to the redemption
// endpoint, the way a native app does once the OS hands it the deep link.
func (s *WithSKAuthMagicLinkSuite) exchangeNativeCode(envID types.ID, code, verifier string) *shttp.Response {
	form := url.Values{"code": {code}, "code_verifier": {verifier}}

	req := &http.Request{
		Method: http.MethodPost,
		Header: http.Header{"Content-Type": {"application/x-www-form-urlencoded"}},
		Body:   io.NopCloser(strings.NewReader(form.Encode())),
		URL:    &url.URL{Scheme: "https", Host: s.hostFor(envID).Name, Path: "/_stormkit/auth/token"},
	}

	rq := &hosting.RequestContext{Host: s.hostFor(envID), RequestContext: shttp.NewRequestContext(req)}
	rq.OriginalPath = req.URL.Path

	res, err := hosting.ServeAuth(rq)
	s.Require().NoError(err)

	return res
}

func (s *WithSKAuthMagicLinkSuite) captureToken(envID types.ID) string {
	emails, err := buildconf.MailerStore().Emails(context.Background(), envID)
	s.Require().NoError(err)
	s.Require().NotEmpty(emails, "expected at least one stored email")

	body := emails[len(emails)-1].Body
	needle := "token="
	idx := strings.Index(body, needle)
	s.Require().GreaterOrEqual(idx, 0, "token not found in email body")

	start := idx + len(needle)
	end := start

	for end < len(body) && body[end] != '"' && body[end] != '<' && body[end] != '>' && body[end] != ' ' {
		end++
	}

	return body[start:end]
}

func (s *WithSKAuthMagicLinkSuite) Test_Request_InvalidEmail() {
	env, err := s.setupEnv()
	s.Require().NoError(err)

	res, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), "/_stormkit/auth/magic?email=not-an-email"))

	s.NoError(err)
	s.Equal(http.StatusBadRequest, res.Status)
}

func (s *WithSKAuthMagicLinkSuite) Test_Request_ProviderNotEnabled() {
	env := s.MockEnv(s.app, nil)

	res, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), "/_stormkit/auth/magic?email=user@example.com"))

	s.NoError(err)
	s.Equal(http.StatusNotFound, res.Status)
}

func (s *WithSKAuthMagicLinkSuite) Test_Request_Success() {
	env, err := s.setupEnv()
	s.Require().NoError(err)

	res, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), "/_stormkit/auth/magic?email=user@example.com"))

	s.NoError(err)
	s.Equal(http.StatusCreated, res.Status)

	emails, err := buildconf.MailerStore().Emails(context.Background(), env.ID)
	s.Require().NoError(err)
	s.Require().Len(emails, 1)
	s.Equal("user@example.com", emails[0].To)
	s.Contains(emails[0].Body, "_stormkit/auth/magic?token=")
	s.Equal("Your magic link", emails[0].Subject)
}

// Test_Request_InstanceMailer verifies that an environment on the instance
// mailer sends magic links through it, from the instance's From address when
// the provider sets no sender.
func (s *WithSKAuthMagicLinkSuite) Test_Request_InstanceMailer() {
	config.SetIsSelfHosted(true)
	defer config.SetIsSelfHosted(false)
	defer admin.ResetCache(context.Background())
	defer func() { buildconf.SendMailFunc = buildconf.SendMailWithDeadline }()

	cnf := admin.MustConfig().Clone()
	cnf.MailerConfig = &admin.MailerConfig{
		Host:     "smtp.instance.test",
		Username: "instance-user",
		Password: "instance-secret",
		From:     "Stormkit <noreply@instance.test>",
	}

	s.Require().NoError(admin.Store().UpsertConfig(context.Background(), cnf))

	env, err := s.setupEnv()
	s.Require().NoError(err)
	s.Require().NoError(buildconf.MailerStore().UpsertConfig(context.Background(), &buildconf.MailerConf{EnvID: env.ID, UseDefault: true}))

	var sentAddr, sentFrom string
	var sentTo []string

	buildconf.SendMailFunc = func(addr string, _ smtp.Auth, from string, to []string, _ []byte) error {
		sentAddr, sentFrom, sentTo = addr, from, to
		return nil
	}

	res, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), "/_stormkit/auth/magic?email=user@example.com"))

	s.NoError(err)
	s.Equal(http.StatusCreated, res.Status)
	s.Equal("smtp.instance.test:587", sentAddr)
	s.Equal("noreply@instance.test", sentFrom)
	s.Equal([]string{"user@example.com"}, sentTo)
}

// Test_Request_CustomSubjectAndBody verifies the stored subject and body
// template are what the recipient receives.
func (s *WithSKAuthMagicLinkSuite) Test_Request_CustomSubjectAndBody() {
	env, err := s.setupEnv()
	s.Require().NoError(err)

	err = skauth.NewStore().SaveProvider(context.Background(), skauth.SaveProviderArgs{
		EnvID: env.ID,
		AppID: s.app.ID,
		Provider: &skauth.Provider{
			Name:   skauth.ProviderMagicLink,
			Status: true,
			Data: skauth.ProviderData{
				Subject: "Sign in to Acme",
				Body:    `<a href="{{link}}">Continue</a>`,
			},
		},
	})
	s.Require().NoError(err)

	res, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), "/_stormkit/auth/magic?email=user@example.com"))

	s.NoError(err)
	s.Equal(http.StatusCreated, res.Status)

	emails, err := buildconf.MailerStore().Emails(context.Background(), env.ID)
	s.Require().NoError(err)
	s.Require().Len(emails, 1)
	s.Equal("Sign in to Acme", emails[0].Subject)
	s.Regexp(`^<a href="https://my\.example\.com/_stormkit/auth/magic\?token=[^"]+">Continue</a>$`, emails[0].Body)
}

func (s *WithSKAuthMagicLinkSuite) Test_Request_CreatesNewUser() {
	env, err := s.setupEnv()
	s.Require().NoError(err)

	_, err = hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), "/_stormkit/auth/magic?email=newuser@example.com"))
	s.Require().NoError(err)

	store, err := env.SchemaConf.Store(buildconf.SchemaAccessTypeAppUser)
	s.Require().NoError(err)

	authUser, err := store.AuthUserByEmail(context.Background(), buildconf.AuthUserByEmailParams{
		Email:    "newuser@example.com",
		Provider: skauth.ProviderMagicLink,
	})
	s.Require().NoError(err)
	s.Require().NotNil(authUser)
	s.Equal("newuser@example.com", authUser.Email)
}

// Test_Verify_InvalidToken checks that an unparseable token bounces the user back
// to the app's redirect page with a login_error message. The origin is unknown
// (the token can't be parsed), so we fall back to this host's own origin.
func (s *WithSKAuthMagicLinkSuite) Test_Verify_InvalidToken() {
	env, err := s.setupEnv()
	s.Require().NoError(err)

	res, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), "/_stormkit/auth/magic?token=bad-token"))

	s.NoError(err)
	s.Require().NotNil(res)
	s.Equal(http.StatusFound, res.Status)
	s.Require().NotNil(res.Redirect)
	s.Contains(*res.Redirect, "https://my.example.com/dashboard?login_error=")
}

func (s *WithSKAuthMagicLinkSuite) Test_Verify_Success() {
	env, err := s.setupEnv()
	s.Require().NoError(err)

	_, err = hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), "/_stormkit/auth/magic?email=verify@example.com"))
	s.Require().NoError(err)

	token := s.captureToken(env.ID)
	s.Require().NotEmpty(token)

	res, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), fmt.Sprintf("/_stormkit/auth/magic?token=%s", token)))

	s.NoError(err)
	s.Equal(http.StatusFound, res.Status)
	s.Require().Len(res.Cookies, 1)
	s.Equal(buildconf.SessionCookieName, res.Cookies[0].Name)
}

// Test_Request_ForgedHostHeader_LinkPointsToSite verifies that a request behind
// a trusted proxy whose site comes from X-Forwarded-Host and whose Host header names another domain
// gets a magic link to the site, not to the domain in the Host header.
func (s *WithSKAuthMagicLinkSuite) Test_Request_ForgedHostHeader_LinkPointsToSite() {
	config.Get().TrustProxyHeaders = true
	defer func() { config.Get().TrustProxyHeaders = false }()

	env, err := s.setupEnv()
	s.Require().NoError(err)

	req := s.magicRequest(s.hostFor(env.ID), "/_stormkit/auth/magic?email=victim@example.com")
	req.Request.URL.Host = ""
	req.Request.Host = "attacker.example"
	req.Request.Header.Set("X-Forwarded-Host", "my.example.com")

	res, err := hosting.ServeAuth(req)
	s.Require().NoError(err)
	s.Require().Equal(http.StatusCreated, res.Status)

	emails, err := buildconf.MailerStore().Emails(context.Background(), env.ID)
	s.Require().NoError(err)
	s.Require().Len(emails, 1)
	s.Contains(emails[0].Body, "https://my.example.com/_stormkit/auth/magic?token=")
	s.NotContains(emails[0].Body, "attacker.example")
}

// Test_Request_InvalidForwardedHost_LinkPointsToSite verifies that a forwarded
// host carrying a user part and another host does not end up in the link.
func (s *WithSKAuthMagicLinkSuite) Test_Request_InvalidForwardedHost_LinkPointsToSite() {
	config.Get().TrustProxyHeaders = true
	defer func() { config.Get().TrustProxyHeaders = false }()

	env, err := s.setupEnv()
	s.Require().NoError(err)

	req := s.magicRequest(s.hostFor(env.ID), "/_stormkit/auth/magic?email=victim@example.com")
	req.Request.URL.Host = ""
	req.Request.Host = "my.example.com"
	req.Request.Header.Set("X-Forwarded-Host", "my--production--@evil.example.net/.example.com")

	res, err := hosting.ServeAuth(req)
	s.Require().NoError(err)
	s.Require().Equal(http.StatusCreated, res.Status)

	emails, err := buildconf.MailerStore().Emails(context.Background(), env.ID)
	s.Require().NoError(err)
	s.Require().Len(emails, 1)
	s.Contains(emails[0].Body, "https://my.example.com/_stormkit/auth/magic?token=")
	s.NotContains(emails[0].Body, "evil.example.net")
}

// Test_Verify_UIDClaimIsUUID confirms the session JWT carries the user's
// UUID (not the internal numeric id) in the uid claim, which is what gets
// forwarded to backend apps as the X-User-Id header.
func (s *WithSKAuthMagicLinkSuite) Test_Verify_UIDClaimIsUUID() {
	env, err := s.setupEnv()
	s.Require().NoError(err)

	_, err = hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), "/_stormkit/auth/magic?email=uuidcheck@example.com"))
	s.Require().NoError(err)

	token := s.captureToken(env.ID)
	s.Require().NotEmpty(token)

	res, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), fmt.Sprintf("/_stormkit/auth/magic?token=%s", token)))
	s.Require().NoError(err)
	s.Require().Equal(http.StatusFound, res.Status)
	s.Require().Len(res.Cookies, 1)

	sessionToken := res.Cookies[0].Value
	claims := user.ParseJWT(&user.ParseJWTArgs{
		Bearer:   sessionToken,
		Secret:   env.AuthConf.Secret,
		MaxMins:  0,
		Purposes: []user.Purpose{user.PurposeSkAuthSession},
	})

	s.Require().NotNil(claims, "session token should be parseable")

	uid, ok := claims["uid"].(string)
	s.Require().True(ok, "uid claim should be a string")
	_, err = uuid.Parse(uid)
	s.NoError(err, "uid claim should be a valid UUID, got %q", uid)
}

func (s *WithSKAuthMagicLinkSuite) Test_Verify_TokenConsumedOnce() {
	env, err := s.setupEnv()
	s.Require().NoError(err)

	_, err = hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), "/_stormkit/auth/magic?email=once@example.com"))
	s.Require().NoError(err)

	token := s.captureToken(env.ID)
	s.Require().NotEmpty(token)

	path := fmt.Sprintf("/_stormkit/auth/magic?token=%s", token)

	first, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), path))
	s.NoError(err)
	s.Equal(http.StatusFound, first.Status)

	// Reusing a consumed token bounces back to the app with a login_error.
	second, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), path))
	s.NoError(err)
	s.Equal(http.StatusFound, second.Status)
	s.Require().NotNil(second.Redirect)
	s.Contains(*second.Redirect, "/dashboard?login_error=")
}

// Test_Verify_Error_CrossOrigin_RedirectsToInitiator checks that a failed verify
// for a cross-origin flow lands the login_error on the initiating origin (carried
// in the token) rather than this host.
func (s *WithSKAuthMagicLinkSuite) Test_Verify_Error_CrossOrigin_RedirectsToInitiator() {
	env, err := s.setupEnvWithOrigins([]string{"https://app.example.com"})
	s.Require().NoError(err)

	post := s.magicRequestWith(s.hostFor(env.ID), "/_stormkit/auth/magic?email=err@example.com", http.MethodPost, "https://app.example.com")
	_, err = hosting.ServeAuth(post)
	s.Require().NoError(err)

	token := s.captureToken(env.ID)
	s.Require().NotEmpty(token)

	path := fmt.Sprintf("/_stormkit/auth/magic?token=%s", token)

	first, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), path))
	s.Require().NoError(err)
	s.Require().Equal(http.StatusFound, first.Status)

	// Replaying the consumed token: the error redirect must target the initiating
	// origin, not the verify host.
	second, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), path))
	s.NoError(err)
	s.Equal(http.StatusFound, second.Status)
	s.Require().NotNil(second.Redirect)
	s.Contains(*second.Redirect, "https://app.example.com/dashboard?login_error=")
}

func (s *WithSKAuthMagicLinkSuite) Test_Request_NoOriginCheck_WhenAllowListEmpty() {
	env, err := s.setupEnv()
	s.Require().NoError(err)

	rq := s.magicRequestWith(s.hostFor(env.ID), "/_stormkit/auth/magic?email=user@example.com", http.MethodPost, "https://other.example.com")
	res, err := hosting.ServeAuth(rq)

	s.NoError(err)
	s.Equal(http.StatusCreated, res.Status)
}

func (s *WithSKAuthMagicLinkSuite) Test_Request_AllowedOrigin_Accepted() {
	env, err := s.setupEnvWithOrigins([]string{"https://app.example.com"})
	s.Require().NoError(err)

	rq := s.magicRequestWith(s.hostFor(env.ID), "/_stormkit/auth/magic?email=user@example.com", http.MethodPost, "https://app.example.com")
	res, err := hosting.ServeAuth(rq)

	s.NoError(err)
	s.Equal(http.StatusCreated, res.Status)

	emails, err := buildconf.MailerStore().Emails(context.Background(), env.ID)
	s.Require().NoError(err)
	s.Require().Len(emails, 1)
	s.Contains(emails[0].Body, "Sign in to app.example.com")
}

// Test_Request_NoMailer verifies that without a mailer the request fails with
// a message saying so, and the email is still stored for the Mailer page.
func (s *WithSKAuthMagicLinkSuite) Test_Request_NoMailer() {
	env, err := s.setupEnvWith(setupEnvParams{NoMailer: true})
	s.Require().NoError(err)

	res, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), "/_stormkit/auth/magic?email=user@example.com"))

	s.NoError(err)
	s.Equal(http.StatusServiceUnavailable, res.Status)
	s.Equal(map[string][]string{
		"errors": {"The sign-in email could not be sent. Please try again later."},
	}, res.Data)

	emails, err := buildconf.MailerStore().Emails(context.Background(), env.ID)
	s.Require().NoError(err)
	s.Require().Len(emails, 1)
	s.Equal("user@example.com", emails[0].To)
}

func (s *WithSKAuthMagicLinkSuite) Test_Request_DisallowedOrigin_Returns403() {
	env, err := s.setupEnvWithOrigins([]string{"https://app.example.com"})
	s.Require().NoError(err)

	rq := s.magicRequestWith(s.hostFor(env.ID), "/_stormkit/auth/magic?email=user@example.com", http.MethodPost, "https://evil.example.com")
	res, err := hosting.ServeAuth(rq)

	s.NoError(err)
	s.Equal(http.StatusForbidden, res.Status)
}

func (s *WithSKAuthMagicLinkSuite) Test_Verify_CrossOrigin_RedirectsToInitiator() {
	env, err := s.setupEnvWithOrigins([]string{"https://app.example.com"})
	s.Require().NoError(err)

	post := s.magicRequestWith(s.hostFor(env.ID), "/_stormkit/auth/magic?email=cross@example.com", http.MethodPost, "https://app.example.com")
	_, err = hosting.ServeAuth(post)
	s.Require().NoError(err)

	token := s.captureToken(env.ID)
	s.Require().NotEmpty(token)

	res, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), fmt.Sprintf("/_stormkit/auth/magic?token=%s", token)))

	s.NoError(err)
	// Cross-origin: the session cookie is set first-party on this auth host and
	// the browser is 302'd straight to the initiating origin's success URL.
	s.Equal(http.StatusFound, res.Status)
	s.Require().NotNil(res.Redirect)
	s.Equal("https://app.example.com/dashboard", *res.Redirect)
	s.Require().Len(res.Cookies, 1)
	s.Equal(buildconf.SessionCookieName, res.Cookies[0].Name)
}

func (s *WithSKAuthMagicLinkSuite) Test_Verify_StaleRedirect_FallsBackToLocal() {
	env, err := s.setupEnvWithOrigins([]string{"https://app.example.com"})
	s.Require().NoError(err)

	post := s.magicRequestWith(s.hostFor(env.ID), "/_stormkit/auth/magic?email=stale@example.com", http.MethodPost, "https://app.example.com")
	_, err = hosting.ServeAuth(post)
	s.Require().NoError(err)

	token := s.captureToken(env.ID)
	s.Require().NotEmpty(token)

	// Allow-list changes between POST and verify — drop the previously
	// whitelisted origin. The stale rdr claim must not be trusted.
	envStore := buildconf.NewStore()
	stored, err := envStore.EnvironmentByID(context.Background(), env.ID)
	s.Require().NoError(err)
	stored.AuthConf.AllowedOrigins = nil
	s.Require().NoError(envStore.SaveAuthConf(context.Background(), env.ID, stored.AuthConf))

	res, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), fmt.Sprintf("/_stormkit/auth/magic?token=%s", token)))

	s.NoError(err)
	// Stale redirect is dropped, so the session is delivered same-origin: cookie
	// set here and 302 to the local success URL, never the untrusted origin.
	s.Equal(http.StatusFound, res.Status)
	s.Require().NotNil(res.Redirect)
	s.Equal("/dashboard?verified=true", *res.Redirect)
	s.Require().Len(res.Cookies, 1)
	s.Equal(buildconf.SessionCookieName, res.Cookies[0].Name)
}

// nativeVerifier and nativeChallenge are a fixed PKCE S256 pair: the challenge
// is base64url(sha256(verifier)) unpadded, exactly as a native client computes
// it before starting sign-in.
const nativeVerifier = "stormkit-native-test-code-verifier-0123456789"

var nativeChallenge = func() string {
	sum := sha256.Sum256([]byte(nativeVerifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}()

// nativeMagicPath builds the magic-link request a native client sends: a
// custom-scheme redirect plus the PKCE challenge that binds the eventual code.
func nativeMagicPath(email string) string {
	return fmt.Sprintf(
		"/_stormkit/auth/magic?email=%s&redirect=triplan://auth&code_challenge=%s&code_challenge_method=S256",
		email, nativeChallenge,
	)
}

// Test_Verify_NativeScheme_CodeInRedirect covers the native/mobile path: a
// custom-scheme redirect target has no usable cookie jar (the OS auth session
// discards Set-Cookie) and, because a private-use scheme is not exclusively
// claimable, must be assumed interceptable. So the redirect carries only a
// single-use PKCE-bound code, never the session token, and sets no cookie.
func (s *WithSKAuthMagicLinkSuite) Test_Verify_NativeScheme_CodeInRedirect() {
	env, err := s.setupEnvWithOrigins([]string{"triplan://auth"})
	s.Require().NoError(err)

	post := s.magicRequestWith(
		s.hostFor(env.ID),
		nativeMagicPath("native@example.com"),
		http.MethodPost,
		"",
	)
	_, err = hosting.ServeAuth(post)
	s.Require().NoError(err)

	token := s.captureToken(env.ID)
	s.Require().NotEmpty(token)

	res, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), fmt.Sprintf("/_stormkit/auth/magic?token=%s", token)))

	s.NoError(err)
	s.Equal(http.StatusFound, res.Status)
	s.Require().NotNil(res.Redirect)
	s.Empty(res.Cookies, "a native custom-scheme delivery must not set a cookie")

	target, err := url.Parse(*res.Redirect)
	s.Require().NoError(err)
	s.Equal("triplan", target.Scheme)
	s.Equal("auth", target.Host)
	s.Empty(target.Path, "the success URL must not be appended to a deep link")

	code := target.Query().Get("code")
	s.Require().NotEmpty(code, "the deep link must carry an exchange code")
	s.Empty(target.Query().Get("token"), "the session token must never ride the deep link")

	// The code buys the session JWT only when accompanied by the verifier.
	exchanged := s.exchangeNativeCode(env.ID, code, nativeVerifier)

	s.Require().Equal(http.StatusOK, exchanged.Status)

	data, ok := exchanged.Data.(map[string]any)
	s.Require().True(ok)

	claims := user.ParseJWT(&user.ParseJWTArgs{
		Bearer:   data["token"].(string),
		Secret:   env.AuthConf.Secret,
		Purposes: []user.Purpose{user.PurposeSkAuthSession},
	})

	s.Require().NotNil(claims, "the exchanged token must be a valid session JWT")

	uid, ok := claims["uid"].(string)
	s.Require().True(ok)
	_, err = uuid.Parse(uid)
	s.NoError(err, "uid claim should be a valid UUID, got %q", uid)

	// Single use: the same code must not buy a second session.
	s.Equal(http.StatusBadRequest, s.exchangeNativeCode(env.ID, code, nativeVerifier).Status)
}

// Test_Exchange_WrongVerifier_Rejected is the whole point of the PKCE binding:
// an app that intercepted the deep link holds the code but not the verifier, so
// the exchange must refuse it.
func (s *WithSKAuthMagicLinkSuite) Test_Exchange_WrongVerifier_Rejected() {
	env, err := s.setupEnvWithOrigins([]string{"triplan://auth"})
	s.Require().NoError(err)

	post := s.magicRequestWith(
		s.hostFor(env.ID),
		nativeMagicPath("interceptee@example.com"),
		http.MethodPost,
		"",
	)
	_, err = hosting.ServeAuth(post)
	s.Require().NoError(err)

	res, err := hosting.ServeAuth(s.magicRequest(
		s.hostFor(env.ID),
		fmt.Sprintf("/_stormkit/auth/magic?token=%s", s.captureToken(env.ID)),
	))
	s.Require().NoError(err)
	s.Require().NotNil(res.Redirect)

	target, err := url.Parse(*res.Redirect)
	s.Require().NoError(err)

	code := target.Query().Get("code")
	s.Require().NotEmpty(code)

	s.Equal(http.StatusBadRequest, s.exchangeNativeCode(env.ID, code, "not-the-verifier").Status)

	// The failed attempt still consumed the code, so the interceptor cannot retry
	// and the legitimate app's exchange is dead too — a signal, not a silent loss.
	s.Equal(http.StatusBadRequest, s.exchangeNativeCode(env.ID, code, nativeVerifier).Status)
}

// Test_Request_NativeScheme_WithoutChallenge_Returns400 pins the fail-closed
// rule: custom-scheme sign-in is refused outright without PKCE rather than
// degrading to putting the session token in an interceptable URL.
func (s *WithSKAuthMagicLinkSuite) Test_Request_NativeScheme_WithoutChallenge_Returns400() {
	env, err := s.setupEnvWithOrigins([]string{"triplan://auth"})
	s.Require().NoError(err)

	res, err := hosting.ServeAuth(s.magicRequestWith(
		s.hostFor(env.ID),
		"/_stormkit/auth/magic?email=nopkce@example.com&redirect=triplan://auth",
		http.MethodPost,
		"",
	))

	s.NoError(err)
	s.Equal(http.StatusBadRequest, res.Status)
}

// Test_Verify_NativeScheme_ErrorRedirect verifies a failed sign-in bounces back
// to the deep link itself — there is no success page to land on in a native app.
func (s *WithSKAuthMagicLinkSuite) Test_Verify_NativeScheme_ErrorRedirect() {
	env, err := s.setupEnvWithOrigins([]string{"triplan://auth"})
	s.Require().NoError(err)

	post := s.magicRequestWith(
		s.hostFor(env.ID),
		nativeMagicPath("nativeerr@example.com"),
		http.MethodPost,
		"",
	)
	_, err = hosting.ServeAuth(post)
	s.Require().NoError(err)

	token := s.captureToken(env.ID)
	path := fmt.Sprintf("/_stormkit/auth/magic?token=%s", token)

	first, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), path))
	s.Require().NoError(err)
	s.Require().Equal(http.StatusFound, first.Status)

	// Replaying the consumed token must land the error on the deep link.
	second, err := hosting.ServeAuth(s.magicRequest(s.hostFor(env.ID), path))

	s.NoError(err)
	s.Equal(http.StatusFound, second.Status)
	s.Require().NotNil(second.Redirect)
	s.Contains(*second.Redirect, "triplan://auth?login_error=")
	s.NotContains(*second.Redirect, "/dashboard")
}

// Test_Verify_NativeScheme_ExpiredToken_ErrorOnDeepLink covers the most common
// magic-link failure. The signature check rejects an expired token, so the
// redirect target has to be recovered from the unvalidated claims — otherwise a
// native user lands on this host and the system sign-in sheet never closes.
func (s *WithSKAuthMagicLinkSuite) Test_Verify_NativeScheme_ExpiredToken_ErrorOnDeepLink() {
	env, err := s.setupEnvWithOrigins([]string{"triplan://auth"})
	s.Require().NoError(err)

	expired, err := user.JWT(user.JWTParams{Purpose: user.PurposeSkAuthMagicLink, Claims: jwt.MapClaims{
		"exp": time.Now().Add(-time.Hour).Unix(),
		"prv": skauth.ProviderMagicLink,
		"rdr": "triplan://auth",
	}, Secret: env.AuthConf.Secret})
	s.Require().NoError(err)

	res, err := hosting.ServeAuth(s.magicRequest(
		s.hostFor(env.ID),
		fmt.Sprintf("/_stormkit/auth/magic?token=%s", expired),
	))

	s.NoError(err)
	s.Equal(http.StatusFound, res.Status)
	s.Require().NotNil(res.Redirect)
	s.Contains(*res.Redirect, "triplan://auth?login_error=")
}

// A recovered redirect is still only honoured when it is allow-listed, so a
// forged claim cannot aim the error redirect at an origin the operator never
// registered.
func (s *WithSKAuthMagicLinkSuite) Test_Verify_ExpiredToken_ForgedRedirect_StaysLocal() {
	env, err := s.setupEnvWithOrigins([]string{"triplan://auth"})
	s.Require().NoError(err)

	forged, err := user.JWT(user.JWTParams{Purpose: user.PurposeSkAuthMagicLink, Claims: jwt.MapClaims{
		"exp": time.Now().Add(-time.Hour).Unix(),
		"prv": skauth.ProviderMagicLink,
		"rdr": "evil://auth",
	}, Secret: env.AuthConf.Secret})
	s.Require().NoError(err)

	res, err := hosting.ServeAuth(s.magicRequest(
		s.hostFor(env.ID),
		fmt.Sprintf("/_stormkit/auth/magic?token=%s", forged),
	))

	s.NoError(err)
	s.Require().NotNil(res.Redirect)
	s.NotContains(*res.Redirect, "evil://auth")
}

// Test_Request_NativeScheme_NotAllowListed_Returns403 guards the token-leak
// vector: an unregistered custom scheme must never become a delivery target.
func (s *WithSKAuthMagicLinkSuite) Test_Request_NativeScheme_NotAllowListed_Returns403() {
	env, err := s.setupEnvWithOrigins([]string{"https://app.example.com"})
	s.Require().NoError(err)

	rq := s.magicRequestWith(
		s.hostFor(env.ID),
		"/_stormkit/auth/magic?email=evil@example.com&redirect=evil://auth",
		http.MethodPost,
		"",
	)
	res, err := hosting.ServeAuth(rq)

	s.NoError(err)
	s.Equal(http.StatusForbidden, res.Status)
}

func truncateMagicLinkAuthTables() {
	db, err := sql.Open("postgres", database.ConnectionString(database.Config))

	if err != nil {
		return
	}

	defer db.Close()

	if _, err := db.Exec(`
		DO $$
		BEGIN
			IF EXISTS (SELECT FROM pg_tables WHERE schemaname = current_schema() AND tablename = 'stormkit_auth_users') THEN
				TRUNCATE stormkit_auth_users, stormkit_auth_providers RESTART IDENTITY CASCADE;
			END IF;
		END $$;
	`); err != nil {
		panic("truncateMagicLinkAuthTables: " + err.Error())
	}
}

func TestWithSKAuthMagicLink(t *testing.T) {
	suite.Run(t, new(WithSKAuthMagicLinkSuite))
}
