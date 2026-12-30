package config

import (
	"net/netip"
	"os"
	"path"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/stormkit-io/stormkit-io/src/lib/database"
	"github.com/stormkit-io/stormkit-io/src/lib/slog"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
	"github.com/stripe/stripe-go"
)

var LocalhostPort = utils.GetString(os.Getenv("STORMKIT_HTTP_PORT"), "8888")
var IsWindows = runtime.GOOS == "windows"

const (
	// List of supported runtimes for serverless functions
	NodeRuntime12      = "nodejs12.x"
	NodeRuntime14      = "nodejs14.x"
	NodeRuntime16      = "nodejs16.x"
	NodeRuntime18      = "nodejs18.x"
	NodeRuntime20      = "nodejs20.x"
	NodeRuntime22      = "nodejs22.x"
	BunRuntime1        = "bun1.x"
	DefaultNodeRuntime = NodeRuntime22

	// List of providers
	ProviderAWS     = "aws"
	ProviderAlibaba = "alibaba"
	ProviderFilesys = "filesys"
	ProviderHCloud  = "hcloud"

	// Deployer services
	DeployerServiceLocal = "local"

	// MaxRepoSizeEnvVar overrides the largest repository a deployment accepts,
	// in megabytes.
	MaxRepoSizeEnvVar = "STORMKIT_MAX_REPO_SIZE_MB"

	// MaxArtifactSizeEnvVar overrides the largest deployment zip a build can
	// upload through signed links, in megabytes.
	MaxArtifactSizeEnvVar = "STORMKIT_MAX_ARTIFACT_SIZE_MB"
)

// Allowed environments
const (
	EnvProd  = "prod"
	EnvLocal = "local"
)

// These are set by the build
var (
	appSecret     string
	cleanDatabase string // (true|false) Whether to wipe the db (only local environments)
	projectRoot   string
	edition       string // cloud | self-hosted | development
	hash          string // git hash
	version       string // tag like v1.7.30
)

// Export available package names
var (
	PackageFree     = "free"
	PackagePremium  = "premium"
	PackageUltimate = "ultimate"
)

// AppDefaultEnvironmentName is the name of the default environment
// that comes with every app in Stormkit.
const AppDefaultEnvironmentName = "production"

// AwsConfig has the configs for aws.
type AwsConfig struct {
	Region         string
	AccountID      string
	StorageBucket  string
	LambdaRoleName string

	// RunnerRoleARN is the role assumed for the short-lived credentials that
	// let a build publish its functions to Lambda when deployments are stored
	// on HCloud.
	RunnerRoleARN string
}

type AlibabaConfig struct {
	AccountID     string
	AccessKey     string
	SecretKey     string
	StorageBucket string
	Region        string
	Endpoint      string
}

// OSSEndpoint returns the URL of the OSS endpoint. A configured endpoint
// without a scheme is served over HTTPS.
func (a *AlibabaConfig) OSSEndpoint() string {
	endpoint := strings.TrimSuffix(strings.TrimSpace(a.Endpoint), "/")

	if endpoint == "" {
		return "https://oss-" + a.Region + ".aliyuncs.com"
	}

	if !strings.Contains(endpoint, "://") {
		return "https://" + endpoint
	}

	return endpoint
}

// HCloudConfig configures Hetzner Object Storage as the store for deployment
// artifacts. Functions still run on the hosting servers; the bucket lets every
// server of a multi-server instance serve every deployment.
type HCloudConfig struct {
	AccessKey     string
	SecretKey     string
	StorageBucket string
	Region        string // Location of the bucket, such as fsn1, nbg1 or hel1
	Endpoint      string // Overrides the endpoint derived from Region
}

// StorageEndpoint returns the S3 endpoint of the bucket.
func (c *HCloudConfig) StorageEndpoint() string {
	if c.Endpoint != "" {
		return c.Endpoint
	}

	return "https://" + c.Region + ".your-objectstorage.com"
}

type RunnerConfig struct {
	AccessKey     string `json:"accessKey,omitempty"`
	SecretKey     string `json:"secretKey,omitempty"`
	Provider      string `json:"provider,omitempty"` // One of AWS | Alibaba | HCloud | Filesys
	BucketName    string `json:"bucketName,omitempty"`
	Region        string `json:"region,omitempty"`
	LambdaRole    string `json:"lambdaRole,omitempty"`
	AccountID     string `json:"accountId,omitempty"`
	Endpoint      string `json:"endpoint,omitempty"`
	ErrorsChannel string `json:"errorsChannel,omitempty"`
	Concurrency   int    `json:"-"`
	MaxGoRoutines int    `json:"maxGoRoutines,omitempty"`
}

type HttpTimeoutsConfig struct {
	ReadTimeout       time.Duration
	IdleTimeout       time.Duration
	ProxyTimeout      time.Duration
	ClientBodyTimeout time.Duration
}

type DbConfigTimeouts struct {
	MaxLifetime  int // maximum amount of time that a connection can be reused before it is closed and replaced with a new connection
	MaxIdleConns int // maximum number of idle connections that can be kept in the connection pool
	MaxOpenConns int // maximum number of open connections that can be used at the same time
}

// DatabaseConfig has the configs for the database.
type DatabaseConfig struct {
	WipeOnStart bool
}

// DeployerConfig contains config for the deployer app.
type DeployerConfig struct {
	Service    string // Can be `local` | `github`
	StorageDir string // Directory to store deployments
	Executable string // Directory to our deploy.js
}

type TrackingConfig struct {
	Prometheus     bool
	PrometheusPort string

	// PrometheusPortExplicit reports whether PROMETHEUS_PORT was set by the
	// operator. A defaulted port is allowed to move when it is already taken;
	// an explicitly configured one is not.
	PrometheusPortExplicit bool

	SlowRequestThresholdMs int
}

func (dc DeployerConfig) IsLocal() bool {
	return dc.Service == "local"
}

// SMTPConfig holds credentials for system-level transactional email sending.
type SMTPConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

// IsConfigured returns true when the minimum required fields are present.
func (c *SMTPConfig) IsConfigured() bool {
	return c != nil && c.Host != "" && c.Username != "" && c.Password != ""
}

// StripeConfig represents the stripe configuration.
type StripeConfig struct {
	ClientID                string
	ClientSecret            string
	WebhooksSecret          string
	CustomerPortalLink      string
	PaymentLinkPremiumCloud string
	PaymentLinkPremiumSH    string
	PaymentLinkUltimateSH   string
}

type ReportingConfig struct {
	DiscordErrorChannel              string
	DiscordDeploymentsSuccessChannel string
	DiscordDeploymentsFailedChannel  string
	DiscordSignupsChannel            string
	DiscordProductionChannel         string
}

type VersionConfig struct {
	Hash string
	Tag  string
}

type limits struct {
	BuildMinutes        int64
	BandwidthInBytes    int64
	StorageInBytes      int64
	FunctionInvocations int64
}

const OneGB = 1e+9
const OneTB = 1e+12

// These prices are multipled for each seat
var Limits = map[string]limits{
	PackageFree: {
		BuildMinutes:        300,
		BandwidthInBytes:    100 * OneGB,
		StorageInBytes:      100 * OneGB,
		FunctionInvocations: 500 * 1000, // 500 thousand
	},
	PackagePremium: {
		BuildMinutes:        1000,
		BandwidthInBytes:    OneTB,
		StorageInBytes:      OneTB,
		FunctionInvocations: 1500 * 1000, // 1.5 million
	},
	PackageUltimate: {
		BuildMinutes:        5000,
		BandwidthInBytes:    5 * OneTB,
		StorageInBytes:      5 * OneTB,
		FunctionInvocations: 5000 * 1000, // 5 million
	},
}

// Config is the root object for the configuration.
type Config struct {
	AWS               *AwsConfig
	Alibaba           *AlibabaConfig
	HCloud            *HCloudConfig
	Database          *DatabaseConfig
	Deployer          *DeployerConfig
	Stripe            *StripeConfig
	SMTP              *SMTPConfig
	Reporting         *ReportingConfig
	Runner            *RunnerConfig
	Tracking          *TrackingConfig
	InstanceID        string // The ID of the instance that is randomly assigned during start time
	AppSecret         string
	APIKey            string // The API key used to access several endpoints (for dedicated instances)
	Env               string
	Version           VersionConfig
	Hash              string
	RedisAddr         string
	Secrets           map[string]string
	TrustProxyHeaders bool
	ProxyProtocol     bool

	// TrustedProxies are the ranges of public proxies in front of Stormkit
	// (STORMKIT_TRUSTED_PROXIES, comma-separated CIDRs or IPs). Their entries
	// in X-Forwarded-For are skipped when looking for the client IP.
	TrustedProxies []netip.Prefix

	// ProxyLocalDial lets proxy rules that target one of this instance's dev
	// domains connect over loopback instead of through DNS. On by default;
	// STORMKIT_PROXY_LOCAL_DIAL=false turns it off.
	ProxyLocalDial bool

	// HTMLInspectMaxBytes caps how large an HTML response may be, once
	// decompressed, for hosting to inject snippets into it or look for the
	// analytics script. Larger responses are served unchanged. Set in
	// megabytes with STORMKIT_HTML_INSPECT_MAX_MB; defaults to 10. Only
	// compressed responses are capped.
	HTMLInspectMaxBytes int64

	// MaxUploadBytes caps the size of a zip uploaded for a deployment, across
	// all its chunks. Set in megabytes with STORMKIT_MAX_UPLOAD_MB; defaults
	// to 250.
	MaxUploadBytes int64

	HTTPTimeouts     *HttpTimeoutsConfig
	DbConfigTimeouts *DbConfigTimeouts
}

var (
	cPtr     atomic.Pointer[Config]
	cInitMux sync.Mutex
)

func init() {
	if root := os.Getenv("STORMKIT_PROJECT_ROOT"); root != "" {
		projectRoot = root
	}

	slog.SetConfig(&slog.Config{
		Disabled: IsTest(),
		Colorful: IsDevelopment(),
	})

	if edition == "" {
		edition = "development"
	}
}

// New returns a new Config instance.
func New() *Config {
	secrets := Secrets()
	env := Env()

	// Prepare configuration for Deployer Service
	deployer := deployerService()
	storageDir := ""
	executable := ""

	if deployer == "local" {
		defaultStorageDir := "/shared/deployments"
		defaultExecutable := "/bin/runner"

		if IsDevelopment() {
			defaultStorageDir = path.Join(projectRoot, "build")
			defaultExecutable = path.Join(projectRoot, "bin", "runner")
		}

		storageDir = get(os.Getenv("STORMKIT_DEPLOYER_DIR"), defaultStorageDir)
		executable = get(os.Getenv("STORMKIT_DEPLOYER_EXECUTABLE"), defaultExecutable)
	}

	config := &Config{
		Database: &DatabaseConfig{
			WipeOnStart: env == "local" && cleanDatabase == "true",
		},

		Stripe: &StripeConfig{
			ClientID:                os.Getenv("STRIPE_CLIENT_ID"),
			ClientSecret:            secrets["STRIPE_SECRET"],
			WebhooksSecret:          secrets["STRIPE_WH_SECRET"],
			CustomerPortalLink:      os.Getenv("STRIPE_CUSTOMER_PORTAL_LINK"),
			PaymentLinkPremiumCloud: os.Getenv("STRIPE_PAYMENT_LINK_PREMIUM_CLOUD"),
			PaymentLinkPremiumSH:    os.Getenv("STRIPE_PAYMENT_LINK_PREMIUM_SH"),
			PaymentLinkUltimateSH:   os.Getenv("STRIPE_PAYMENT_LINK_ULTIMATE_SH"),
		},

		SMTP: &SMTPConfig{
			Host:     os.Getenv("STORMKIT_SMTP_HOST"),
			Port:     os.Getenv("STORMKIT_SMTP_PORT"),
			Username: os.Getenv("STORMKIT_SMTP_USERNAME"),
			Password: os.Getenv("STORMKIT_SMTP_PASSWORD"),
			From:     os.Getenv("STORMKIT_SMTP_FROM"),
		},

		Deployer: &DeployerConfig{
			Service:    deployer,
			StorageDir: storageDir,
			Executable: executable,
		},

		Reporting: &ReportingConfig{
			DiscordErrorChannel:              os.Getenv("DISCORD_ERRORS_CHANNEL"),
			DiscordSignupsChannel:            os.Getenv("DISCORD_SIGNUPS_CHANNEL"),
			DiscordDeploymentsFailedChannel:  os.Getenv("DISCORD_DEPLOYMENTS_FAILED_CHANNEL"),
			DiscordDeploymentsSuccessChannel: os.Getenv("DISCORD_DEPLOYMENTS_SUCCESS_CHANNEL"),
			DiscordProductionChannel:         os.Getenv("DISCORD_PRODUCTION_CHANNEL"),
		},

		TrustProxyHeaders: isTrueString(os.Getenv("STORMKIT_TRUST_PROXY_HEADERS")),
		ProxyProtocol:     isTrueString(os.Getenv("STORMKIT_PROXY_PROTOCOL")),
		TrustedProxies:    ParseTrustedProxies(os.Getenv("STORMKIT_TRUSTED_PROXIES")),
		ProxyLocalDial:    !isFalseString(os.Getenv("STORMKIT_PROXY_LOCAL_DIAL")),

		HTMLInspectMaxBytes: megabytes("STORMKIT_HTML_INSPECT_MAX_MB", 10, 1024),
		MaxUploadBytes:      megabytes("STORMKIT_MAX_UPLOAD_MB", 250, 100*1024),

		HTTPTimeouts: &HttpTimeoutsConfig{
			ReadTimeout:       getDuration(os.Getenv("STORMKIT_HTTP_READ_TIMEOUT"), 30*time.Second),
			IdleTimeout:       getDuration(os.Getenv("STORMKIT_HTTP_IDLE_TIMEOUT"), 60*time.Second),
			ProxyTimeout:      getDuration(os.Getenv("STORMKIT_HTTP_PROXY_TIMEOUT"), 30*time.Second),
			ClientBodyTimeout: getDuration(os.Getenv("STORMKIT_HTTP_CLIENT_BODY_TIMEOUT"), 60*time.Second),
		},

		DbConfigTimeouts: &DbConfigTimeouts{
			MaxLifetime:  0, // unlimited
			MaxIdleConns: 2,
			MaxOpenConns: 50,
		},

		Runner: &RunnerConfig{
			AccessKey:     os.Getenv("STORMKIT_RUNNER_ACCESS_KEY"),
			SecretKey:     os.Getenv("STORMKIT_RUNNER_SECRET_KEY"),
			Concurrency:   getInt(os.Getenv("STORMKIT_RUNNER_CONCURRENCY"), 10),
			MaxGoRoutines: getInt(os.Getenv("STORMKIT_RUNNER_PARALLEL_UPLOADS"), 25),
		},

		Tracking: &TrackingConfig{
			Prometheus:             isTrueString(os.Getenv("PROMETHEUS_METRICS")),
			PrometheusPort:         get(os.Getenv("PROMETHEUS_PORT"), "2112"),
			PrometheusPortExplicit: os.Getenv("PROMETHEUS_PORT") != "",
			SlowRequestThresholdMs: getInt(os.Getenv("STORMKIT_SLOW_REQUEST_THRESHOLD_MS"), 0),
		},

		Env:       Env(),
		RedisAddr: os.Getenv("REDIS_ADDR"),
		AppSecret: AppSecret(),
		Secrets:   secrets,
		Version: VersionConfig{
			Hash: hash,
			Tag:  version,
		},
	}

	dbconf := database.DBConf{
		DBName:   secrets["POSTGRES_DB"],
		Host:     secrets["POSTGRES_HOST"],
		User:     secrets["POSTGRES_USER"],
		Password: secrets["POSTGRES_PASSWORD"],
		SSLMode:  secrets["POSTGRES_SSL"],
		Port:     secrets["POSTGRES_PORT"],
		Schema:   "skitapi",

		MaxLifetime:  time.Duration(config.DbConfigTimeouts.MaxLifetime),
		MaxOpenConns: config.DbConfigTimeouts.MaxOpenConns,
		MaxIdleConns: config.DbConfigTimeouts.MaxIdleConns,
	}

	// use test db for test env
	if IsTest() {
		config.RedisAddr = "localhost:6379"
		dbconf.DBName = "sktest"
	}

	database.Configure(dbconf)

	if os.Getenv("AWS_ACCOUNT_ID") != "" {
		config.AWS = &AwsConfig{
			Region:         os.Getenv("AWS_REGION"),
			AccountID:      os.Getenv("AWS_ACCOUNT_ID"),
			LambdaRoleName: os.Getenv("AWS_LAMBDA_ROLE_NAME"),
			StorageBucket:  os.Getenv("AWS_S3_BUCKET_NAME"),
			RunnerRoleARN:  os.Getenv("AWS_RUNNER_ROLE_ARN"),
		}
	}

	if bucketName := os.Getenv("ALIBABA_OSS_BUCKET_NAME"); bucketName != "" {
		config.Alibaba = &AlibabaConfig{
			StorageBucket: bucketName,
			Region:        os.Getenv("ALIBABA_REGION"),
			AccountID:     os.Getenv("ALIBABA_ACCOUNT_ID"), // Log on to Function Compute and see the account id
			AccessKey:     os.Getenv("ALIBABA_ACCESS_KEY_ID"),
			SecretKey:     os.Getenv("ALIBABA_ACCESS_KEY_SECRET"),
			Endpoint:      os.Getenv("ALIBABA_OSS_ENDPOINT"),
		}
	}

	if bucketName := os.Getenv("HCLOUD_OSS_BUCKET_NAME"); bucketName != "" {
		config.HCloud = &HCloudConfig{
			StorageBucket: bucketName,
			Region:        os.Getenv("HCLOUD_OSS_REGION"),
			Endpoint:      os.Getenv("HCLOUD_OSS_ENDPOINT"),
			AccessKey:     os.Getenv("HCLOUD_OSS_ACCESS_KEY_ID"),
			SecretKey:     os.Getenv("HCLOUD_OSS_SECRET_ACCESS_KEY"),
		}
	}

	if config.Reporting.DiscordErrorChannel != "" {
		config.Runner.ErrorsChannel = config.Reporting.DiscordErrorChannel
	}

	// HCloud wins over another provider: new deployments go to it, while the
	// ones stored before stay where they are.
	if config.HCloud != nil {
		config.Runner.Provider = ProviderHCloud
		config.Runner.BucketName = config.HCloud.StorageBucket
		config.Runner.Region = config.HCloud.Region
		config.Runner.Endpoint = config.HCloud.Endpoint
		config.Runner.AccessKey = config.HCloud.AccessKey
		config.Runner.SecretKey = config.HCloud.SecretKey
	} else if config.AWS != nil {
		config.Runner.Provider = ProviderAWS
		config.Runner.BucketName = config.AWS.StorageBucket
		config.Runner.Region = config.AWS.Region
		config.Runner.AccountID = config.AWS.AccountID
		config.Runner.LambdaRole = config.AWS.LambdaRoleName
	} else if config.Alibaba != nil {
		config.Runner.Provider = ProviderAlibaba
		config.Runner.BucketName = config.Alibaba.StorageBucket
		config.Runner.Region = config.Alibaba.Region
		config.Runner.AccountID = config.Alibaba.AccountID

		// Note: I'm not sure about this solution. Currently, the same
		// secret/access key is used for the runner. This is not good in cases
		// where we want to use the access keys and machine-level permissions. But
		// as of writing, there is still no use case to use them combined so I'm doing
		// this dirty hack to pass the keys to the runner.
		config.Runner.AccessKey = config.Alibaba.AccessKey
		config.Runner.SecretKey = config.Alibaba.SecretKey
	} else {
		config.Runner.Provider = ProviderFilesys
	}

	if IsSelfHosted() {
		config.Stripe = nil
	}

	if config.Stripe != nil {
		stripe.Key = config.Stripe.ClientSecret
	}

	return config
}

// Get returns the config object. Reads are lock-free via atomic.Pointer;
// only the one-time lazy initialization takes a mutex.
func Get() *Config {
	if cfg := cPtr.Load(); cfg != nil {
		return cfg
	}

	cInitMux.Lock()
	defer cInitMux.Unlock()

	if cfg := cPtr.Load(); cfg != nil {
		return cfg
	}

	cfg := validate(New())
	utils.SetAppKey([]byte(AppSecret()))
	cPtr.Store(cfg)

	slog.Infof("stormkit environment: %s", cfg.Env)
	slog.Infof("stormkit version: %s", cfg.Version)
	slog.Infof("stormkit edition: %v", edition)

	return cfg
}

// Set enables manipulating the Config package.
func Set(config *Config) *Config {
	cfg := validate(config)
	utils.SetAppKey([]byte(AppSecret()))
	cPtr.Store(cfg)

	return cfg
}

// Reset resets the config.
func Reset() {
	cPtr.Store(nil)
}

// SetSMTP overrides the SMTP config. Intended for tests only.
func SetSMTP(smtp *SMTPConfig) {
	if !IsTest() {
		panic("SetSMTP can only be used in test environments")
	}

	cur := Get()
	next := *cur
	next.SMTP = smtp
	cPtr.Store(&next)
}

// SetRedisAddr overrides the Redis address. Intended for tests only, so a test
// can point the cache at a stub server: the test environment otherwise pins the
// address to the local instance.
func SetRedisAddr(addr string) {
	if !IsTest() {
		panic("SetRedisAddr can only be used in test environments")
	}

	cur := Get()
	next := *cur
	next.RedisAddr = addr
	cPtr.Store(&next)
}

var _cachedSecrets map[string]string

// Secrets decrypts environment variables that start with Salted_ key.
func Secrets() map[string]string {
	if _cachedSecrets != nil {
		return _cachedSecrets
	}

	secret := []byte(AppSecret())
	secretMap := map[string]string{
		"POSTGRES_SSL":  "disable",
		"POSTGRES_PORT": "5432",
	}

	for _, keyValue := range os.Environ() {
		envVar := strings.SplitN(keyValue, "=", 2)

		if len(envVar) != 2 {
			continue
		}

		envName, envValue := envVar[0], envVar[1]

		if !IsStormkitCloud() {
			secretMap[envName] = envValue
			continue
		}

		// Deprecated: do not use this method anymore. It's overengineering.
		if !strings.HasPrefix(envValue, "Salted_") {
			secretMap[envName] = envValue
			continue
		}

		// Remove the Salted_ part
		decoded, err := utils.DecodeString(envValue[7:])

		if err != nil {
			slog.Errorf("error while decoding env variable=%s, err=%v", envName, err)
			continue
		}

		decrypted, err := utils.Decrypt(decoded, secret)

		if err == nil && decrypted != nil {
			secretMap[envName] = string(decrypted)
		} else if err != nil {
			slog.Errorf("error while decrypting env variable=%s,  err=%v", envName, err)
		}
	}

	_cachedSecrets = secretMap

	return secretMap
}

func AppSecret() string {
	if appSecret == "" {
		appSecret = os.Getenv("STORMKIT_APP_SECRET")
	}

	if appSecret == "" && !IsTest() {
		panic("Missing STORMKIT_APP_SECRET. Make sure to generate a 32 characters long (alphanumeric) secret.")
	}

	return appSecret
}

// Env returns the environment.
func Env() string {
	if IsStormkitCloud() || IsSelfHosted() {
		return EnvProd
	} else {
		return EnvLocal
	}
}

// IsStormkitCloud returns true for our Cloud Managed environments (stormkit.io).
func IsStormkitCloud() bool {
	return edition == "cloud"
}

func IsProduction() bool {
	return IsStormkitCloud() || IsSelfHosted()
}

// MaxRepoSizeMB returns the configured repository size cap in megabytes, or 0
// when the instance is left on the default.
func MaxRepoSizeMB() int64 {
	mb, err := strconv.ParseInt(os.Getenv(MaxRepoSizeEnvVar), 10, 64)

	if err != nil || mb <= 0 {
		return 0
	}

	return mb
}

// MaxArtifactSizeMB returns the configured deployment zip size cap in
// megabytes, or 0 when the instance is left on the default.
func MaxArtifactSizeMB() int64 {
	mb, err := strconv.ParseInt(os.Getenv(MaxArtifactSizeEnvVar), 10, 64)

	if err != nil || mb <= 0 {
		return 0
	}

	return mb
}

// IsTest returns true when the caller file has a `test` in its name.
func IsTest() bool {
	return strings.Contains(os.Args[0], "_test") || strings.Contains(os.Args[0], ".test")
}

// IsDevelopment returns true when it is local environment and not self-hosted.
func IsDevelopment() bool {
	return edition == "development"
}

// IsCompute reports whether this process runs as a compute runner, which
// STORMKIT_COMPUTE=true asks for: hosting on a team's own machine, serving
// the requests Stormkit Cloud forwards to it, with no platform database.
func IsCompute() bool {
	switch strings.ToLower(os.Getenv("STORMKIT_COMPUTE")) {
	case "true", "1", "on":
		return true
	default:
		return false
	}
}

// IsSelfHosted returns tru if the build-time 'selfHosted'
// variable is set to 'true'.
func IsSelfHosted() bool {
	return edition == "self-hosted"
}

// SetIsStormkitCloud is specifically designed for tests to manipulate
// this value. If the environment is not a test environment, the function call
// has no effect.
func SetIsStormkitCloud(value bool) {
	if !IsTest() {
		return
	}

	if value {
		edition = "cloud"
	} else {
		edition = "development"
	}
}

// SetIsSelfHosted is specifically designed for tests to manipulate
// this value. If the environment is not a test environment, the function call
// has no effect.
func SetIsSelfHosted(value bool) {
	if !IsTest() {
		return
	}

	if value {
		edition = "self-hosted"
	} else {
		edition = "development"
	}
}

func deployerService() string {
	env := os.Getenv("STORMKIT_DEPLOYER_SERVICE")

	if env != "" {
		return env
	}

	if IsStormkitCloud() {
		return "github"
	}

	return DeployerServiceLocal
}

func validate(c *Config) *Config {
	if len(c.AppSecret) != 32 {
		slog.Debug(slog.LogOpts{
			Msg:   "Warning: App secret is not 32 chars long.",
			Level: slog.DL1,
		})
	}

	return c
}

// getDuration parses a Go duration string (e.g. "30s", "1m") and returns it.
// Returns def when val is empty, unparseable, or non-positive.
// Note: bare integers without a unit (e.g. "30") are parsed as nanoseconds by
// time.ParseDuration — always include a unit suffix such as "s" or "m".
func getDuration(val string, def time.Duration) time.Duration {
	if val == "" {
		return def
	}

	d, err := time.ParseDuration(val)
	if err != nil || d <= 0 {
		slog.Infof("config: invalid duration %q, using default %s", val, def)
		return def
	}

	return d
}

// get returns the first non-empty string from vals.
func get(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}

	return ""
}

func getInt(val string, def int) int {
	if val == "" {
		return def
	}

	valInt := utils.StringToInt(val)

	if valInt == 0 {
		return def
	}

	return valInt
}

// megabytes reads the environment variable name as a number of megabytes and
// returns it in bytes. Empty, zero, negative and oversized values fall back to
// defaultMB, so a typo cannot turn a limit off.
func megabytes(name string, defaultMB, maxMB int) int64 {
	mb := getInt(os.Getenv(name), defaultMB)

	if mb < 1 || mb > maxMB {
		slog.Errorf("%s must be between 1 and %d, using %d", name, maxMB, defaultMB)
		mb = defaultMB
	}

	return int64(mb) << 20
}

// ParseTrustedProxies parses a comma-separated list of CIDRs and bare IPs.
// Invalid entries are logged and ignored.
func ParseTrustedProxies(value string) []netip.Prefix {
	prefixes := []netip.Prefix{}

	for _, entry := range strings.Split(value, ",") {
		entry = strings.TrimSpace(entry)

		if entry == "" {
			continue
		}

		if prefix, err := netip.ParsePrefix(entry); err == nil {
			prefixes = append(prefixes, prefix.Masked())
			continue
		}

		if addr, err := netip.ParseAddr(entry); err == nil {
			addr = addr.Unmap().WithZone("")
			prefixes = append(prefixes, netip.PrefixFrom(addr, addr.BitLen()))
			continue
		}

		slog.Errorf("STORMKIT_TRUSTED_PROXIES: ignoring invalid entry %q", entry)
	}

	return prefixes
}

func isTrueString(s string) bool {
	return strings.EqualFold(s, "true") || strings.EqualFold(s, "1") || strings.EqualFold(s, "yes")
}

func isFalseString(s string) bool {
	return strings.EqualFold(s, "false") || strings.EqualFold(s, "0") || strings.EqualFold(s, "no") || strings.EqualFold(s, "off")
}

type Runtime struct {
	Name    string
	Version string
}

// ParseRuntime parses the given runtime string (in nodejs12.x) format
// and returns a Runtime object with Name and Version properties.
// The names are in lowercase.
func ParseRuntime(runtime string) Runtime {
	rt := Runtime{}
	runtimeAndVersion := strings.Replace(runtime, ".x", "", 1)

	if strings.HasPrefix(runtime, "bun") {
		rt.Name = "bun"
		rt.Version = strings.Replace(runtimeAndVersion, "bun", "", 1)
	} else {
		rt.Name = "node"
		rt.Version = strings.Replace(runtimeAndVersion, "nodejs", "", 1)
	}

	return rt
}

// IsEnterprise returns true if the current package is enterprise.
func IsEnterprise() bool {
	return true
}
