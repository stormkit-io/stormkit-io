package hosting_test

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/appconf"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/buildconf"
	"github.com/stormkit-io/stormkit-io/src/ce/api/user"
	hosting "github.com/stormkit-io/stormkit-io/src/ce/hosting"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
)

// hostWith builds a host with the given OAuth server configuration on top of the
// shared test secret, so MCP-specific tests can opt into a resource path or
// loopback support without touching the base host() helper.
func (s *OAuthSuite) hostWith(conf buildconf.OAuthServerConf) *hosting.Host {
	conf.Enabled = true

	return &hosting.Host{
		Name: "app.example.com",
		Config: &appconf.Config{
			EnvID: 1,
			SKAuth: &buildconf.SKAuthConf{
				Secret:      oauthSecret,
				Status:      true,
				TTL:         10,
				OAuthServer: &conf,
			},
		},
	}
}

// jsonMaybe returns the response data as a map, or nil when it is not one (e.g.
// a fall-through response from HandlerForward).
func (s *OAuthSuite) jsonMaybe(res *shttp.Response) map[string]any {
	m, _ := res.Data.(map[string]any)

	return m
}

// --- P0: path-qualified resource + RFC 9728 path-aware well-known ---

func (s *OAuthSuite) Test_MetadataResource_IncludesConfiguredPath() {
	host := s.hostWith(buildconf.OAuthServerConf{ResourcePath: "/mcp"})

	res := hosting.HandleOAuthMetadataResource(s.req(host, http.MethodGet, "/.well-known/oauth-protected-resource", "", nil, nil))

	s.Equal(http.StatusOK, res.Status)
	d := s.json(res)
	s.Equal("https://app.example.com/mcp", d["resource"])
	s.Equal([]string{"https://app.example.com"}, d["authorization_servers"])
}

func (s *OAuthSuite) Test_MetadataResource_PathVariant_Match() {
	host := s.hostWith(buildconf.OAuthServerConf{ResourcePath: "/mcp"})

	res := hosting.HandleOAuthMetadataResource(s.req(host, http.MethodGet, "/.well-known/oauth-protected-resource/mcp", "", nil, nil))

	s.Equal(http.StatusOK, res.Status)
	s.Equal("https://app.example.com/mcp", s.json(res)["resource"])
}

// A probe for a path this environment does not serve must not answer with the
// metadata document; it falls through to normal app serving.
func (s *OAuthSuite) Test_MetadataResource_PathVariant_Mismatch_FallsThrough() {
	host := s.hostWith(buildconf.OAuthServerConf{ResourcePath: "/mcp"})

	res := hosting.HandleOAuthMetadataResource(s.req(host, http.MethodGet, "/.well-known/oauth-protected-resource/other", "", nil, nil))

	s.Nil(s.jsonMaybe(res)["resource"], "mismatched path must not return the resource metadata")
}

// --- CORS on discovery documents ---

func (s *OAuthSuite) Test_MetadataResource_HasCORS() {
	res := hosting.HandleOAuthMetadataResource(s.req(s.host(true), http.MethodGet, "/.well-known/oauth-protected-resource", "", nil, nil))

	s.Equal("*", res.Headers.Get("Access-Control-Allow-Origin"))
}

func (s *OAuthSuite) Test_MetadataAS_AdvertisesRefreshAndOfflineAccess() {
	res := hosting.HandleOAuthMetadataAS(s.req(s.host(true), http.MethodGet, "/.well-known/oauth-authorization-server", "", nil, nil))

	d := s.json(res)
	s.Contains(d["grant_types_supported"], "refresh_token")
	s.Contains(d["scopes_supported"], "offline_access")
}

// --- P1: loopback redirects (RFC 8252) ---

func (s *OAuthSuite) loopbackQuery(redirect string) string {
	q := url.Values{}
	q.Set("response_type", "code")
	q.Set("client_id", "claude-code")
	q.Set("redirect_uri", redirect)
	q.Set("code_challenge", pkce("verifier"))
	q.Set("code_challenge_method", "S256")

	return q.Encode()
}

func (s *OAuthSuite) Test_Authorize_Loopback_AllowedWhenEnabled() {
	host := s.hostWith(buildconf.OAuthServerConf{AllowLoopback: true})

	res := hosting.HandleOAuthAuthorize(s.req(host, http.MethodGet, "/_stormkit/oauth/authorize", s.loopbackQuery("http://127.0.0.1:54321/callback"), s.session("user-1"), nil))

	s.Equal(http.StatusOK, res.Status)
	s.Contains(string(res.Data.([]byte)), "Authorize access")
}

func (s *OAuthSuite) Test_Authorize_Loopback_RejectedWhenDisabled() {
	res := hosting.HandleOAuthAuthorize(s.req(s.host(true), http.MethodGet, "/_stormkit/oauth/authorize", s.loopbackQuery("http://127.0.0.1:54321/callback"), nil, nil))

	s.Equal(http.StatusBadRequest, res.Status)
}

// A registered native client declares a bare loopback redirect but returns on an
// ephemeral port; the port must be ignored (RFC 8252 §7.3).
func (s *OAuthSuite) Test_Authorize_Loopback_RegisteredClient_IgnoresPort() {
	host := s.hostWith(buildconf.OAuthServerConf{AllowLoopback: true})

	body := `{"client_name":"Claude Code","redirect_uris":["http://127.0.0.1/callback"]}`
	reg := hosting.HandleOAuthRegister(s.registerReq(host, body))
	s.Require().Equal(http.StatusCreated, reg.Status)

	clientID := s.json(reg)["client_id"].(string)

	q := url.Values{}
	q.Set("response_type", "code")
	q.Set("client_id", clientID)
	q.Set("redirect_uri", "http://127.0.0.1:61023/callback")
	q.Set("code_challenge", pkce("verifier"))
	q.Set("code_challenge_method", "S256")

	res := hosting.HandleOAuthAuthorize(s.req(host, http.MethodGet, "/_stormkit/oauth/authorize", q.Encode(), s.session("user-1"), nil))

	s.Equal(http.StatusOK, res.Status)
	s.Contains(string(res.Data.([]byte)), "Authorize access")
}

// --- P0: refresh tokens ---

// grantWithScope runs a full authorize grant carrying scope and returns the code.
func (s *OAuthSuite) grantWithScope(host *hosting.Host, uid, challenge, scope, resource string) string {
	h := make(http.Header)
	h.Set("Authorization", s.bearer(uid))

	q := url.Values{}
	q.Set("response_type", "code")
	q.Set("client_id", "chatgpt")
	q.Set("redirect_uri", oauthRedirect)
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	q.Set("state", "xyz")
	q.Set("scope", scope)

	if resource != "" {
		q.Set("resource", resource)
	}

	res := hosting.HandleOAuthGrant(s.req(host, http.MethodPost, "/_stormkit/oauth/authorize", q.Encode(), h, nil))
	s.Require().Equal(http.StatusOK, res.Status)

	u, err := url.Parse(s.json(res)["redirect"].(string))
	s.Require().NoError(err)

	return u.Query().Get("code")
}

func (s *OAuthSuite) exchange(host *hosting.Host, code, verifier string) *shttp.Response {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("client_id", "chatgpt")
	form.Set("redirect_uri", oauthRedirect)
	form.Set("code_verifier", verifier)

	h := make(http.Header)
	h.Set("Content-Type", "application/x-www-form-urlencoded")

	return hosting.HandleOAuthToken(s.req(host, http.MethodPost, "/_stormkit/oauth/token", "", h, strings.NewReader(form.Encode())))
}

func (s *OAuthSuite) Test_Token_IssuesRefreshToken_WithOfflineAccess() {
	verifier := "offline-verifier-value-1234567890a"
	code := s.grantWithScope(s.host(true), "user-1", pkce(verifier), "openid offline_access", "")

	res := s.exchange(s.host(true), code, verifier)

	s.Equal(http.StatusOK, res.Status)
	s.NotEmpty(s.json(res)["refresh_token"], "offline_access must yield a refresh token")
}

func (s *OAuthSuite) Test_Token_NoRefreshToken_WithoutOfflineAccess() {
	verifier := "no-offline-verifier-value-12345678"
	code := s.grantWithScope(s.host(true), "user-1", pkce(verifier), "openid", "")

	res := s.exchange(s.host(true), code, verifier)

	s.Equal(http.StatusOK, res.Status)
	_, has := s.json(res)["refresh_token"]
	s.False(has, "no refresh token without offline_access")
}

// refreshReq builds a refresh_token grant request.
func (s *OAuthSuite) refreshReq(host *hosting.Host, refresh, clientID string) *shttp.Response {
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refresh)

	if clientID != "" {
		form.Set("client_id", clientID)
	}

	h := make(http.Header)
	h.Set("Content-Type", "application/x-www-form-urlencoded")

	return hosting.HandleOAuthToken(s.req(host, http.MethodPost, "/_stormkit/oauth/token", "", h, strings.NewReader(form.Encode())))
}

func (s *OAuthSuite) Test_Refresh_RotatesToken() {
	verifier := "rotate-verifier-value-1234567890ab"
	code := s.grantWithScope(s.host(true), "user-42", pkce(verifier), "offline_access", "")

	first := s.exchange(s.host(true), code, verifier)
	refresh := s.json(first)["refresh_token"].(string)

	// A refresh grant mints a fresh access token and rotates the refresh token.
	res := s.refreshReq(s.host(true), refresh, "chatgpt")
	s.Equal(http.StatusOK, res.Status)

	d := s.json(res)
	s.NotEmpty(d["access_token"])

	rotated, ok := d["refresh_token"].(string)
	s.Require().True(ok)
	s.NotEqual(refresh, rotated, "refresh token must rotate")

	claims := user.ParseJWT(&user.ParseJWTArgs{Bearer: d["access_token"].(string), Secret: oauthSecret, MaxMins: 10, Purposes: []user.Purpose{user.PurposeSkAuthAccessToken}})
	s.Require().NotNil(claims)
	s.Equal("user-42", claims["uid"])

	// The consumed token must not be replayable.
	replay := s.refreshReq(s.host(true), refresh, "chatgpt")
	s.Equal(http.StatusBadRequest, replay.Status)
	s.Equal("invalid_grant", s.json(replay)["error"])
}

func (s *OAuthSuite) Test_Refresh_InvalidToken() {
	res := s.refreshReq(s.host(true), "not-a-real-refresh-token", "chatgpt")

	s.Equal(http.StatusBadRequest, res.Status)
	s.Equal("invalid_grant", s.json(res)["error"])
}

func (s *OAuthSuite) Test_Refresh_ClientMismatch() {
	verifier := "mismatch-verifier-value-1234567890"
	code := s.grantWithScope(s.host(true), "user-9", pkce(verifier), "offline_access", "")

	first := s.exchange(s.host(true), code, verifier)
	refresh := s.json(first)["refresh_token"].(string)

	res := s.refreshReq(s.host(true), refresh, "someone-else")
	s.Equal(http.StatusBadRequest, res.Status)
	s.Equal("invalid_grant", s.json(res)["error"])
}

// Test_Refresh_RejectsTokenFromOtherEnv verifies that a refresh token issued by
// one app cannot be rotated at another app's token endpoint.
func (s *OAuthSuite) Test_Refresh_RejectsTokenFromOtherEnv() {
	verifier := "cross-env-refresh-verifier-1234567"
	code := s.grantWithScope(s.host(true), "user-9", pkce(verifier), "offline_access", "")
	refresh := s.json(s.exchange(s.host(true), code, verifier))["refresh_token"].(string)

	res := s.refreshReq(s.otherHost(), refresh, "chatgpt")

	s.Equal(http.StatusBadRequest, res.Status)
	s.Equal("invalid_grant", s.json(res)["error"])
}

// Test_Refresh_LegacyToken verifies that a refresh token issued before the
// environment was recorded still rotates at the app its audience names, and
// nowhere else.
func (s *OAuthSuite) Test_Refresh_LegacyToken() {
	refresh, err := hosting.IssueLegacyOAuthRefreshToken("user-9", "chatgpt", "https://app.example.com")
	s.Require().NoError(err)

	res := s.refreshReq(s.otherHost(), refresh, "chatgpt")
	s.Equal(http.StatusBadRequest, res.Status)

	refresh, err = hosting.IssueLegacyOAuthRefreshToken("user-9", "chatgpt", "https://app.example.com")
	s.Require().NoError(err)

	res = s.refreshReq(s.host(true), refresh, "chatgpt")
	s.Equal(http.StatusOK, res.Status)
}

// --- RFC 7009: token revocation ---

// revokeReq builds a POST /_stormkit/oauth/revoke with the given token.
func (s *OAuthSuite) revokeReq(host *hosting.Host, token string) *shttp.Response {
	form := url.Values{}
	form.Set("token", token)

	h := make(http.Header)
	h.Set("Content-Type", "application/x-www-form-urlencoded")

	return hosting.HandleOAuthRevoke(s.req(host, http.MethodPost, "/_stormkit/oauth/revoke", "", h, strings.NewReader(form.Encode())))
}

func (s *OAuthSuite) Test_Revoke_RefreshToken_KillsRenewal() {
	verifier := "revoke-verifier-value-1234567890ab"
	code := s.grantWithScope(s.host(true), "user-42", pkce(verifier), "offline_access", "")

	refresh := s.json(s.exchange(s.host(true), code, verifier))["refresh_token"].(string)

	// Revoking returns 200 with no body per RFC 7009.
	res := s.revokeReq(s.host(true), refresh)
	s.Equal(http.StatusOK, res.Status)

	// The revoked token can no longer renew the session.
	replay := s.refreshReq(s.host(true), refresh, "chatgpt")
	s.Equal(http.StatusBadRequest, replay.Status)
	s.Equal("invalid_grant", s.json(replay)["error"])
}

// Test_Revoke_UnknownToken_Returns200 guards RFC 7009 §2.2: an unknown token
// must still return 200 so the endpoint can't be used to probe validity.
func (s *OAuthSuite) Test_Revoke_UnknownToken_Returns200() {
	s.Equal(http.StatusOK, s.revokeReq(s.host(true), "not-a-real-refresh-token").Status)
	s.Equal(http.StatusOK, s.revokeReq(s.host(true), "").Status)
}

// Test_MetadataAS_AdvertisesRevocation verifies the revocation endpoint is
// discoverable in the RFC 8414 metadata.
func (s *OAuthSuite) Test_MetadataAS_AdvertisesRevocation() {
	res := hosting.HandleOAuthMetadataAS(s.req(s.host(true), http.MethodGet, "/.well-known/oauth-authorization-server", "", nil, nil))

	d := s.json(res)
	s.Equal("https://app.example.com/_stormkit/oauth/revoke", d["revocation_endpoint"])
	s.Contains(d["revocation_endpoint_auth_methods_supported"], "none")
}

// --- P1: audience binding (RFC 8707) ---

func (s *OAuthSuite) Test_Token_AudienceFromResourceIndicator() {
	host := s.hostWith(buildconf.OAuthServerConf{ResourcePath: "/mcp"})
	resource := "https://app.example.com/mcp"

	verifier := "audience-verifier-value-1234567890"
	code := s.grantWithScope(host, "user-1", pkce(verifier), "openid", resource)

	res := s.exchange(host, code, verifier)
	s.Equal(http.StatusOK, res.Status)

	claims := user.ParseJWT(&user.ParseJWTArgs{Bearer: s.json(res)["access_token"].(string), Secret: oauthSecret, MaxMins: 10, Purposes: []user.Purpose{user.PurposeSkAuthAccessToken}})
	s.Require().NotNil(claims)
	s.Equal(resource, claims["aud"], "aud must echo the requested resource")
}

func (s *OAuthSuite) Test_Grant_RejectsUnknownResource() {
	h := make(http.Header)
	h.Set("Authorization", s.bearer("user-1"))

	q := url.Values{}
	q.Set("response_type", "code")
	q.Set("client_id", "chatgpt")
	q.Set("redirect_uri", oauthRedirect)
	q.Set("code_challenge", pkce("verifier"))
	q.Set("code_challenge_method", "S256")
	q.Set("resource", "https://someone-else.example.com/mcp")

	res := hosting.HandleOAuthGrant(s.req(s.host(true), http.MethodPost, "/_stormkit/oauth/authorize", q.Encode(), h, nil))

	s.Equal(http.StatusBadRequest, res.Status)
	s.Equal("invalid_target", s.json(res)["error"])
}

// Audience defaults to the resource id when no indicator is supplied and a path
// is configured.
func (s *OAuthSuite) Test_Token_AudienceDefaultsToResourceID() {
	host := s.hostWith(buildconf.OAuthServerConf{ResourcePath: "/mcp"})

	verifier := "default-aud-verifier-value-1234567"
	code := s.grantWithScope(host, "user-1", pkce(verifier), "openid", "")

	res := s.exchange(host, code, verifier)
	s.Equal(http.StatusOK, res.Status)

	claims := user.ParseJWT(&user.ParseJWTArgs{Bearer: s.json(res)["access_token"].(string), Secret: oauthSecret, MaxMins: 10, Purposes: []user.Purpose{user.PurposeSkAuthAccessToken}})
	s.Require().NotNil(claims)
	s.Equal("https://app.example.com/mcp", claims["aud"])
}

// --- DCR refresh grant + dedicated access-token TTL ---

func (s *OAuthSuite) Test_Register_GrantsRefreshTokenWhenRequested() {
	body := `{"client_name":"Claude","redirect_uris":["` + oauthRedirect + `"],"grant_types":["authorization_code","refresh_token"]}`
	res := hosting.HandleOAuthRegister(s.registerReq(s.host(true), body))

	s.Equal(http.StatusCreated, res.Status)
	s.Equal([]string{"authorization_code", "refresh_token"}, s.json(res)["grant_types"])
}

// Test_Register_DropsUnsupportedGrantTypes verifies that grant types the server
// does not implement are left out instead of failing the registration.
func (s *OAuthSuite) Test_Register_DropsUnsupportedGrantTypes() {
	body := `{"client_name":"Other","redirect_uris":["` + oauthRedirect + `"],"grant_types":["client_credentials","implicit"]}`
	res := hosting.HandleOAuthRegister(s.registerReq(s.host(true), body))

	s.Equal(http.StatusCreated, res.Status)
	s.Equal([]string{"authorization_code"}, s.json(res)["grant_types"])
}

func (s *OAuthSuite) Test_Register_DefaultsToAuthorizationCode() {
	body := `{"client_name":"Other","redirect_uris":["` + oauthRedirect + `"]}`
	res := hosting.HandleOAuthRegister(s.registerReq(s.host(true), body))

	s.Equal(http.StatusCreated, res.Status)
	s.Equal([]string{"authorization_code"}, s.json(res)["grant_types"])
}

// Test_DCRClient_RefreshFlow runs the whole connector lifecycle with a client
// registered through DCR: register, authorize with offline_access, exchange the
// code, then renew with the refresh token.
func (s *OAuthSuite) Test_DCRClient_RefreshFlow() {
	host := s.host(true)
	body := `{"client_name":"Claude","redirect_uris":["` + oauthRedirect + `"],"grant_types":["authorization_code","refresh_token"]}`
	reg := hosting.HandleOAuthRegister(s.registerReq(host, body))
	s.Require().Equal(http.StatusCreated, reg.Status)

	clientID := s.json(reg)["client_id"].(string)
	verifier := "dcr-refresh-verifier-value-1234567"

	authz := url.Values{}
	authz.Set("response_type", "code")
	authz.Set("client_id", clientID)
	authz.Set("redirect_uri", oauthRedirect)
	authz.Set("code_challenge", pkce(verifier))
	authz.Set("code_challenge_method", "S256")
	authz.Set("scope", "openid offline_access")

	h := make(http.Header)
	h.Set("Authorization", s.bearer("user-dcr"))

	grant := hosting.HandleOAuthGrant(s.req(host, http.MethodPost, "/_stormkit/oauth/authorize", authz.Encode(), h, nil))
	s.Require().Equal(http.StatusOK, grant.Status)

	redirect, err := url.Parse(s.json(grant)["redirect"].(string))
	s.Require().NoError(err)

	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", redirect.Query().Get("code"))
	form.Set("client_id", clientID)
	form.Set("redirect_uri", oauthRedirect)
	form.Set("code_verifier", verifier)

	th := make(http.Header)
	th.Set("Content-Type", "application/x-www-form-urlencoded")

	tokens := hosting.HandleOAuthToken(s.req(host, http.MethodPost, "/_stormkit/oauth/token", "", th, strings.NewReader(form.Encode())))
	s.Require().Equal(http.StatusOK, tokens.Status)

	refresh, ok := s.json(tokens)["refresh_token"].(string)
	s.Require().True(ok, "a DCR client with offline_access must get a refresh token")

	renewed := s.refreshReq(host, refresh, clientID)
	s.Equal(http.StatusOK, renewed.Status)
	s.NotEmpty(s.json(renewed)["access_token"])
	s.NotEmpty(s.json(renewed)["refresh_token"])
}

func (s *OAuthSuite) Test_Token_ExpiresIn_UsesAccessTokenTTL() {
	host := s.hostWith(buildconf.OAuthServerConf{AccessTokenTTL: 120})
	verifier := "access-ttl-verifier-value-12345678"
	code := s.grantWithScope(host, "user-1", pkce(verifier), "openid", "")

	res := s.exchange(host, code, verifier)

	s.Equal(http.StatusOK, res.Status)
	s.Equal(120*60, s.json(res)["expires_in"])
}

// edgeUserID signs a token of the given purpose issued `age` ago, sends it
// through the edge middleware and returns the injected X-User-Id ("" when the
// token was rejected).
func (s *OAuthSuite) edgeUserID(host *hosting.Host, purpose user.Purpose, age time.Duration) string {
	tok, err := user.JWT(user.JWTParams{
		Purpose: purpose,
		Claims:  jwt.MapClaims{"uid": "user-edge", "issued": time.Now().Add(-age).Unix()},
		Secret:  oauthSecret,
	})
	s.Require().NoError(err)

	h := make(http.Header)
	h.Set("Authorization", "Bearer "+tok)

	req := s.req(host, http.MethodGet, "/mcp", "", h, nil)
	_, err = hosting.WithSKAuth(req)
	s.Require().NoError(err)

	return req.Header.Get("X-User-Id")
}

// Test_Edge_AccessTokenTTL_IndependentOfSession verifies that access tokens and
// browser sessions each expire on their own lifetime (session: 10m, access: 60m).
func (s *OAuthSuite) Test_Edge_AccessTokenTTL_IndependentOfSession() {
	host := s.hostWith(buildconf.OAuthServerConf{AccessTokenTTL: 60})

	s.Equal("user-edge", s.edgeUserID(host, user.PurposeSkAuthAccessToken, 30*time.Minute))
	s.Empty(s.edgeUserID(host, user.PurposeSkAuthAccessToken, 90*time.Minute))
	s.Equal("user-edge", s.edgeUserID(host, user.PurposeSkAuthSession, 5*time.Minute))
	s.Empty(s.edgeUserID(host, user.PurposeSkAuthSession, 30*time.Minute))
}

// Test_Edge_AccessTokenTTL_FallsBackToSession keeps the previous behaviour when
// no dedicated access-token lifetime is configured.
func (s *OAuthSuite) Test_Edge_AccessTokenTTL_FallsBackToSession() {
	host := s.hostWith(buildconf.OAuthServerConf{})

	s.Equal("user-edge", s.edgeUserID(host, user.PurposeSkAuthAccessToken, 5*time.Minute))
	s.Empty(s.edgeUserID(host, user.PurposeSkAuthAccessToken, 30*time.Minute))
}

// Test_Edge_AccessToken_RejectedWhenServerDisabled verifies that switching the
// OAuth server off stops already-issued access tokens from authenticating,
// while browser sessions keep working.
func (s *OAuthSuite) Test_Edge_AccessToken_RejectedWhenServerDisabled() {
	host := s.hostWith(buildconf.OAuthServerConf{AccessTokenTTL: 60})
	host.Config.SKAuth.OAuthServer.Enabled = false

	s.Empty(s.edgeUserID(host, user.PurposeSkAuthAccessToken, time.Minute))
	s.Equal("user-edge", s.edgeUserID(host, user.PurposeSkAuthSession, time.Minute))
}
