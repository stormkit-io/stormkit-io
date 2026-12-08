package hosting

import (
	"fmt"
	"strings"

	"github.com/caddyserver/certmagic"
)

// ACMEKeyTypes lists the private key types accepted by STORMKIT_ACME_KEY_TYPE.
// Ed25519 is left out because Let's Encrypt does not issue certificates for it.
var ACMEKeyTypes = []certmagic.KeyType{
	certmagic.P256,
	certmagic.P384,
	certmagic.RSA2048,
	certmagic.RSA4096,
}

// ACMEKeyType parses the value of STORMKIT_ACME_KEY_TYPE. An empty value
// returns P256, the certmagic default.
func ACMEKeyType(value string) (certmagic.KeyType, error) {
	value = strings.ToLower(strings.TrimSpace(value))

	if value == "" {
		return certmagic.P256, nil
	}

	for _, kt := range ACMEKeyTypes {
		if string(kt) == value {
			return kt, nil
		}
	}

	return "", fmt.Errorf("unsupported key type %q, expected one of: p256, p384, rsa2048, rsa4096", value)
}
