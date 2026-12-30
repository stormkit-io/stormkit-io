package config_test

import (
	"os"
	"testing"
	"time"

	"github.com/stormkit-io/stormkit-io/src/lib/config"
	"github.com/stretchr/testify/suite"
)

type PackageSuite struct {
	suite.Suite

	appSecret string
}

func (s *PackageSuite) BeforeTest(_, _ string) {
	s.appSecret = "gS9u8RZ*3^7^3*jRfDdnTVv9@rrqqr#5"

	os.Setenv("AWS_REGION", "eu-central-1")
	os.Setenv("STORMKIT_APP_SECRET", s.appSecret)
}

func (s *PackageSuite) AfterTest(_, _ string) {
	os.Unsetenv("AWS_REGION")
	os.Unsetenv("STORMKIT_APP_SECRET")
	os.Unsetenv("STORMKIT_HTTP_READ_TIMEOUT")
	os.Unsetenv("STORMKIT_HTTP_IDLE_TIMEOUT")
	os.Unsetenv("STORMKIT_HTTP_PROXY_TIMEOUT")
	os.Unsetenv("STORMKIT_HTTP_CLIENT_BODY_TIMEOUT")
	os.Unsetenv("STORMKIT_PROXY_LOCAL_DIAL")
	os.Unsetenv("STORMKIT_TRUSTED_PROXIES")
	os.Unsetenv("STORMKIT_HTML_INSPECT_MAX_MB")
	os.Unsetenv("STORMKIT_MAX_UPLOAD_MB")
}

func (s *PackageSuite) Test_HTTPTimeouts_Defaults() {
	c := config.New()
	s.Equal(30*time.Second, c.HTTPTimeouts.ReadTimeout)
	s.Equal(60*time.Second, c.HTTPTimeouts.IdleTimeout)
	s.Equal(30*time.Second, c.HTTPTimeouts.ProxyTimeout)
	s.Equal(60*time.Second, c.HTTPTimeouts.ClientBodyTimeout)
}

func (s *PackageSuite) Test_HTTPTimeouts_ValidValues() {
	os.Setenv("STORMKIT_HTTP_READ_TIMEOUT", "5s")
	os.Setenv("STORMKIT_HTTP_IDLE_TIMEOUT", "2m")
	os.Setenv("STORMKIT_HTTP_PROXY_TIMEOUT", "5m")
	os.Setenv("STORMKIT_HTTP_CLIENT_BODY_TIMEOUT", "2m")

	c := config.New()
	s.Equal(5*time.Second, c.HTTPTimeouts.ReadTimeout)
	s.Equal(2*time.Minute, c.HTTPTimeouts.IdleTimeout)
	s.Equal(5*time.Minute, c.HTTPTimeouts.ProxyTimeout)
	s.Equal(2*time.Minute, c.HTTPTimeouts.ClientBodyTimeout)
}

func (s *PackageSuite) Test_HTTPTimeouts_InvalidValue_FallsBackToDefault() {
	// Unparseable duration should fall back to default.
	os.Setenv("STORMKIT_HTTP_READ_TIMEOUT", "notaduration")
	// Non-positive durations should also fall back to defaults.
	os.Setenv("STORMKIT_HTTP_IDLE_TIMEOUT", "-1s")
	os.Setenv("STORMKIT_HTTP_CLIENT_BODY_TIMEOUT", "notaduration")

	c := config.New()
	s.Equal(30*time.Second, c.HTTPTimeouts.ReadTimeout)
	s.Equal(60*time.Second, c.HTTPTimeouts.IdleTimeout)
	s.Equal(60*time.Second, c.HTTPTimeouts.ClientBodyTimeout)
}

func (s *PackageSuite) Test_ProxyLocalDial_OnByDefault() {
	s.True(config.New().ProxyLocalDial)

	for _, v := range []string{"true", "1", "on"} {
		os.Setenv("STORMKIT_PROXY_LOCAL_DIAL", v)
		s.True(config.New().ProxyLocalDial, v)
	}
}

func (s *PackageSuite) Test_ProxyLocalDial_TurnedOff() {
	for _, v := range []string{"false", "False", "0", "no", "off", "OFF"} {
		os.Setenv("STORMKIT_PROXY_LOCAL_DIAL", v)
		s.False(config.New().ProxyLocalDial, v)
	}
}

// Test_HTMLInspectMaxBytes verifies the value is read in megabytes and that
// empty, zero, negative, oversized and unparsable values use the default.
func (s *PackageSuite) Test_HTMLInspectMaxBytes() {
	s.Equal(int64(10<<20), config.New().HTMLInspectMaxBytes)

	os.Setenv("STORMKIT_HTML_INSPECT_MAX_MB", "25")
	s.Equal(int64(25<<20), config.New().HTMLInspectMaxBytes)

	for _, v := range []string{"0", "-1", "1025", "99999999999999", "ten"} {
		os.Setenv("STORMKIT_HTML_INSPECT_MAX_MB", v)
		s.Equal(int64(10<<20), config.New().HTMLInspectMaxBytes, v)
	}
}

// Test_MaxUploadBytes verifies the value is read in megabytes and that empty,
// zero, negative, oversized and unparsable values use the default of 250 MB.
func (s *PackageSuite) Test_MaxUploadBytes() {
	s.Equal(int64(250<<20), config.New().MaxUploadBytes)

	os.Setenv("STORMKIT_MAX_UPLOAD_MB", "1024")
	s.Equal(int64(1024<<20), config.New().MaxUploadBytes)

	for _, v := range []string{"0", "-1", "102401", "ten"} {
		os.Setenv("STORMKIT_MAX_UPLOAD_MB", v)
		s.Equal(int64(250<<20), config.New().MaxUploadBytes, v)
	}
}

// Test_TrustedProxies verifies CIDRs and bare IPs are parsed and invalid
// entries are ignored.
func (s *PackageSuite) Test_TrustedProxies() {
	s.Empty(config.New().TrustedProxies)

	os.Setenv("STORMKIT_TRUSTED_PROXIES", "104.16.0.1/13, 192.0.2.10,not-a-cidr, 2400:cb00::/32,")

	got := []string{}

	for _, prefix := range config.New().TrustedProxies {
		got = append(got, prefix.String())
	}

	s.Equal([]string{"104.16.0.0/13", "192.0.2.10/32", "2400:cb00::/32"}, got)
}

func (s *PackageSuite) Test_AlibabaOSSEndpoint_DefaultsToPublicRegionEndpoint() {
	conf := &config.AlibabaConfig{Region: "me-central-1"}

	s.Equal("https://oss-me-central-1.aliyuncs.com", conf.OSSEndpoint())
}

// Test_AlibabaOSSEndpoint_Override verifies a configured endpoint wins and a
// bare host name is served over HTTPS.
func (s *PackageSuite) Test_AlibabaOSSEndpoint_Override() {
	cases := map[string]string{
		"oss-me-central-1-internal.aliyuncs.com":         "https://oss-me-central-1-internal.aliyuncs.com",
		" oss-me-central-1-internal.aliyuncs.com/ ":      "https://oss-me-central-1-internal.aliyuncs.com",
		"https://oss-me-central-1-internal.aliyuncs.com": "https://oss-me-central-1-internal.aliyuncs.com",
		"http://oss-me-central-1-internal.aliyuncs.com":  "http://oss-me-central-1-internal.aliyuncs.com",
	}

	for endpoint, expected := range cases {
		conf := &config.AlibabaConfig{Region: "me-central-1", Endpoint: endpoint}

		s.Equal(expected, conf.OSSEndpoint(), endpoint)
	}
}

func (s *PackageSuite) Test_AlibabaOSSEndpoint_FromEnv() {
	s.T().Setenv("ALIBABA_OSS_BUCKET_NAME", "bucket")
	s.T().Setenv("ALIBABA_REGION", "me-central-1")
	s.T().Setenv("ALIBABA_OSS_ENDPOINT", "oss-me-central-1-internal.aliyuncs.com")

	s.Equal("https://oss-me-central-1-internal.aliyuncs.com", config.New().Alibaba.OSSEndpoint())
}

func TestPackages(t *testing.T) {
	suite.Run(t, &PackageSuite{})
}
