// Package security wires Catalog to the shared erp-go-kit user-token
// verification and keeps Catalog's own machine-token (stock reference) code.
package security

import (
	"fmt"

	kitsecurity "github.com/Group-project-bridgeon/erp-go-kit/security"
)

// Verifier is the shared erp-go-kit user access-token verifier.
type Verifier = kitsecurity.Verifier

// ErrInvalidToken is the shared invalid-token sentinel, also used by the
// machine verifier so errors.Is works across both.
var ErrInvalidToken = kitsecurity.ErrInvalidToken

// Load builds the user-token verifier from Catalog configuration
// (JWT_PUBLIC_KEY_PATH, JWT_ISSUER, JWT_AUDIENCE).
func Load(path, issuer, audience string) (*Verifier, error) {
	key, err := kitsecurity.LoadRSAPublicKey(path)
	if err != nil {
		return nil, fmt.Errorf("load JWT public key: %w", err)
	}
	v, err := kitsecurity.NewVerifier(kitsecurity.VerifierConfig{PublicKey: key, Issuer: issuer, Audience: audience})
	if err != nil {
		return nil, fmt.Errorf("configure JWT verifier (JWT_ISSUER, JWT_AUDIENCE): %w", err)
	}
	return v, nil
}
