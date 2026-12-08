package hosting_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"testing"

	"github.com/caddyserver/certmagic"
	"github.com/stormkit-io/stormkit-io/src/ce/hosting"
	"github.com/stretchr/testify/suite"
)

type ACMEKeyTypeSuite struct {
	suite.Suite
}

func (s *ACMEKeyTypeSuite) Test_DefaultsToP256() {
	kt, err := hosting.ACMEKeyType("")

	s.NoError(err)
	s.Equal(certmagic.P256, kt)
}

func (s *ACMEKeyTypeSuite) Test_AcceptsSupportedTypes() {
	cases := map[string]certmagic.KeyType{
		"p256":      certmagic.P256,
		"P384":      certmagic.P384,
		" rsa2048 ": certmagic.RSA2048,
		"RSA4096":   certmagic.RSA4096,
	}

	for value, expected := range cases {
		kt, err := hosting.ACMEKeyType(value)

		s.NoError(err, value)
		s.Equal(expected, kt, value)
	}
}

func (s *ACMEKeyTypeSuite) Test_RejectsUnsupportedTypes() {
	for _, value := range []string{"ed25519", "rsa3072", "p521", "ecdsa"} {
		_, err := hosting.ACMEKeyType(value)

		s.Error(err, value)
	}
}

// Test_GeneratesKeysOfTheConfiguredType verifies that the parsed key type
// produces keys strong enough for policies that reject P-256.
func (s *ACMEKeyTypeSuite) Test_GeneratesKeysOfTheConfiguredType() {
	kt, err := hosting.ACMEKeyType("p384")

	s.Require().NoError(err)

	key, err := certmagic.StandardKeyGenerator{KeyType: kt}.GenerateKey()

	s.Require().NoError(err)

	ecKey, ok := key.(*ecdsa.PrivateKey)

	s.Require().True(ok)
	s.Equal(elliptic.P384(), ecKey.Curve)

	kt, err = hosting.ACMEKeyType("rsa4096")

	s.Require().NoError(err)

	key, err = certmagic.StandardKeyGenerator{KeyType: kt}.GenerateKey()

	s.Require().NoError(err)

	rsaKey, ok := key.(*rsa.PrivateKey)

	s.Require().True(ok)
	s.Equal(4096, rsaKey.N.BitLen())
}

func TestACMEKeyTypeSuite(t *testing.T) {
	suite.Run(t, new(ACMEKeyTypeSuite))
}
