package auth

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Literals from an independent PBKDF2: a changed derivation signs out every issued token and cookie.
func TestSession_MakeJWTSigningKey_DerivesAStableKeyPerSaltApartFromTheCookieKeys(t *testing.T) {
	for range 2 {
		assert.Equal(t, "ec33cd90e8f0b16bd696e150c6e67b15c18d44d675c9fbc9fa3f52d3a4577b31",
			hex.EncodeToString(MakeJWTSigningKey("kat_salt")), "derived first, then served from the cache")
	}

	other := MakeJWTSigningKey("another_salt")
	assert.Len(t, other, 32)
	assert.NotEqual(t, MakeJWTSigningKey("kat_salt"), other)

	cookieKeys := MakeCookieStoreKey("kat_salt")
	assert.NotEqual(t, MakeJWTSigningKey("kat_salt"), cookieKeys[0])
	assert.NotEqual(t, MakeJWTSigningKey("kat_salt"), cookieKeys[1])
}

func TestSession_MakeCookieStoreKey_DerivesAStableAuthAndEncryptionKey(t *testing.T) {
	for range 2 {
		keys := MakeCookieStoreKey("kat_salt")
		require.Len(t, keys, 2)
		require.Len(t, keys[0], 64)
		require.Len(t, keys[1], 32)
		assert.Equal(t, "f847ddfcc0430119e1bd492edfc56652", hex.EncodeToString(keys[0][:16]))
		assert.Equal(t, "d27ea4969ed1165ec0bad7c3ce6622b1", hex.EncodeToString(keys[1][:16]))
	}
}
