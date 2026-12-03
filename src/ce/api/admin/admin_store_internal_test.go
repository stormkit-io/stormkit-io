package admin

import (
	"context"
	"testing"

	"github.com/stormkit-io/stormkit-io/src/lib/database"
	"github.com/stretchr/testify/suite"
)

type AdminStoreConfigSuite struct {
	suite.Suite
}

func (s *AdminStoreConfigSuite) SetupTest() {
	cachedConfig.Store(nil)
}

func (s *AdminStoreConfigSuite) TearDownTest() {
	cachedConfig.Store(nil)
}

// noConnection returns a store whose database could not be reached.
func (s *AdminStoreConfigSuite) noConnection() *store {
	return &store{Store: &database.Store{}}
}

// Test_NoConnection verifies that an instance whose database is unreachable
// gets an error, and does not cache defaults that would hide its settings
// once the database is back.
func (s *AdminStoreConfigSuite) Test_NoConnection() {
	_, err := s.noConnection().Config(context.Background())

	s.Error(err)
	s.Nil(cachedConfig.Load())
}

// Test_Compute verifies that a compute runner, which has no platform
// database, reads its domains from the environment.
func (s *AdminStoreConfigSuite) Test_Compute() {
	s.T().Setenv("STORMKIT_COMPUTE", "true")
	s.T().Setenv("STORMKIT_DEV_URL", "https://stormkit.dev")

	cnf, err := s.noConnection().Config(context.Background())

	s.NoError(err)
	s.Require().NotNil(cnf.DomainConfig)
	s.Equal("https://stormkit.dev", cnf.DomainConfig.Dev)
}

func TestAdminStoreConfigSuite(t *testing.T) {
	suite.Run(t, new(AdminStoreConfigSuite))
}
