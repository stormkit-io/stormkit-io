package adminhandlers_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/stormkit-io/stormkit-io/src/ce/api/admin/adminhandlers"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/appcache"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/buildconf"
	"github.com/stormkit-io/stormkit-io/src/ce/api/user/usertest"
	"github.com/stormkit-io/stormkit-io/src/lib/config"
	"github.com/stormkit-io/stormkit-io/src/lib/database/databasetest"
	"github.com/stormkit-io/stormkit-io/src/lib/factory"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp/shttptest"
	"github.com/stormkit-io/stormkit-io/src/lib/types"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
	"github.com/stormkit-io/stormkit-io/src/mocks"
)

const computeTestSecret = "0123456789abcdef0123456789abcdef"

type HandlerAdminComputeMachineCreateSuite struct {
	suite.Suite
	*factory.Factory

	conn      databasetest.TestDB
	admin     *factory.MockUser
	owner     *factory.MockUser
	app       *factory.MockApp
	env       *factory.MockEnv
	mockCache *mocks.CacheInterface
}

func (s *HandlerAdminComputeMachineCreateSuite) BeforeTest(suiteName, _ string) {
	s.conn = databasetest.InitTx(suiteName)
	s.Factory = factory.New(s.conn)
	s.mockCache = &mocks.CacheInterface{}
	appcache.DefaultCacheService = s.mockCache
	config.SetIsStormkitCloud(true)

	s.admin = s.MockUser(map[string]any{"IsAdmin": true})
	s.owner = s.MockUser()
	s.app = s.MockApp(s.owner)
	s.env = s.MockEnv(s.app)
}

func (s *HandlerAdminComputeMachineCreateSuite) AfterTest(_, _ string) {
	s.conn.CloseTx()
	appcache.DefaultCacheService = nil
	config.SetIsStormkitCloud(false)
}

// post sends a POST to /admin/cloud/compute/machines as the given user.
func (s *HandlerAdminComputeMachineCreateSuite) post(usr *factory.MockUser, body map[string]any) shttptest.Response {
	return shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(adminhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/admin/cloud/compute/machines",
		body,
		map[string]string{"Authorization": usertest.Authorization(usr.ID)},
	)
}

func (s *HandlerAdminComputeMachineCreateSuite) body() map[string]any {
	return map[string]any{
		"userId":  s.owner.ID.String(),
		"address": "10.0.0.6:80",
		"secret":  computeTestSecret,
		"appIds":  []string{s.app.ID.String()},
	}
}

// machine reads a machine row back, with its secret decrypted.
func (s *HandlerAdminComputeMachineCreateSuite) machine(id types.ID) (userID types.ID, address, secret string) {
	var encrypted string

	err := s.conn.QueryRow(`
		SELECT user_id, machine_address, machine_secret
		FROM skitapi.compute_machines WHERE machine_id = $1
	`, id).Scan(&userID, &address, &encrypted)

	s.Require().NoError(err)

	return userID, address, utils.DecryptToString(encrypted)
}

func (s *HandlerAdminComputeMachineCreateSuite) machineCount() int {
	var count int

	s.Require().NoError(s.conn.QueryRow(`SELECT COUNT(*) FROM skitapi.compute_machines`).Scan(&count))

	return count
}

func (s *HandlerAdminComputeMachineCreateSuite) Test_Success() {
	s.mockCache.On("Reset", s.env.ID).Return(nil).Once()

	response := s.post(s.admin, s.body())

	s.Equal(http.StatusCreated, response.Code)

	machineID := utils.StringToID(response.Map()["machineId"].(string))
	userID, address, secret := s.machine(machineID)

	s.Equal(s.owner.ID, userID)
	s.Equal("10.0.0.6:80", address)
	s.Equal(computeTestSecret, secret)

	placed, err := buildconf.NewStore().HasComputeMachine(context.Background(), s.app.ID)
	s.NoError(err)
	s.True(placed)
	s.mockCache.AssertExpectations(s.T())
}

// Test_Success_MovesApp verifies that an app already on a machine moves to the new one.
func (s *HandlerAdminComputeMachineCreateSuite) Test_Success_MovesApp() {
	old := s.MockComputeMachine(s.owner, s.app)
	s.mockCache.On("Reset", s.env.ID).Return(nil).Once()

	response := s.post(s.admin, s.body())

	s.Equal(http.StatusCreated, response.Code)

	var machineID types.ID

	err := s.conn.QueryRow(`SELECT machine_id FROM skitapi.app_compute WHERE app_id = $1`, s.app.ID).Scan(&machineID)
	s.NoError(err)
	s.NotEqual(old.ID, machineID)
	s.Equal(response.Map()["machineId"], machineID.String())
}

func (s *HandlerAdminComputeMachineCreateSuite) Test_Success_NoApps() {
	body := s.body()
	body["appIds"] = []string{}

	response := s.post(s.admin, body)

	s.Equal(http.StatusCreated, response.Code)
	s.Equal(1, s.machineCount())
}

// Test_BadRequest_AppOfAnotherUser verifies that a machine cannot run an app
// whose team its owner does not own, and that nothing is inserted.
func (s *HandlerAdminComputeMachineCreateSuite) Test_BadRequest_AppOfAnotherUser() {
	other := s.MockApp(s.MockUser())
	body := s.body()
	body["appIds"] = []string{s.app.ID.String(), other.ID.String()}

	response := s.post(s.admin, body)

	s.Equal(http.StatusBadRequest, response.Code)
	s.Equal(0, s.machineCount())
}

func (s *HandlerAdminComputeMachineCreateSuite) Test_BadRequest_Validation() {
	response := s.post(s.admin, map[string]any{
		"userId":  "0",
		"address": "10.0.0.6",
		"secret":  "short",
		"appIds":  []string{s.app.ID.String(), s.app.ID.String()},
	})

	s.Equal(http.StatusBadRequest, response.Code)
	s.Equal(map[string]any{
		"errors": []any{
			"userId is required",
			"address must be host:port",
			"secret must be at least 32 characters",
			"appIds must be unique, non-zero IDs",
		},
	}, response.Map())
	s.Equal(0, s.machineCount())
}

func (s *HandlerAdminComputeMachineCreateSuite) Test_BadRequest_UnknownUser() {
	body := s.body()
	body["userId"] = "987654"

	response := s.post(s.admin, body)

	s.Equal(http.StatusBadRequest, response.Code)
	s.Equal(0, s.machineCount())
}

func (s *HandlerAdminComputeMachineCreateSuite) Test_Unauthorized_NonAdmin() {
	response := s.post(s.owner, s.body())

	s.Equal(http.StatusUnauthorized, response.Code)
	s.Equal(0, s.machineCount())
}

func TestHandlerAdminComputeMachineCreateSuite(t *testing.T) {
	suite.Run(t, &HandlerAdminComputeMachineCreateSuite{})
}
