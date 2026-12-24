package passwordcrypto

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func generateTestPrivatePEM(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	der, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

func TestDevPublicPEMAndUsingDevKey(t *testing.T) {
	pub := DevPublicPEM()
	require.Contains(t, pub, "BEGIN PUBLIC KEY")

	t.Setenv(EnvPrivateKey, "")
	ReloadFromEnv()
	require.True(t, UsingDevPrivateKey())
}

func TestReloadFromEnv_CustomAndEscapedPEM(t *testing.T) {
	t.Cleanup(func() {
		t.Setenv(EnvPrivateKey, "")
		ReloadFromEnv()
	})

	customPEM := generateTestPrivatePEM(t)
	escaped := strings.ReplaceAll(strings.TrimSpace(customPEM), "\n", `\n`)

	t.Setenv(EnvPrivateKey, escaped)
	ReloadFromEnv()
	require.False(t, UsingDevPrivateKey())

	env, err := EncryptPasswordEnvelope("CustomKey@2026")
	require.NoError(t, err)
	got, err := DecryptTransferPassword(env)
	require.NoError(t, err)
	require.Equal(t, "CustomKey@2026", got)

	// Invalid PEM must not overwrite the previously loaded valid key.
	t.Setenv(EnvPrivateKey, "not-a-valid-pem")
	ReloadFromEnv()
	got2, err := DecryptTransferPassword(env)
	require.NoError(t, err)
	require.Equal(t, "CustomKey@2026", got2)
}

func TestDecryptLegacyLengthMismatch(t *testing.T) {
	short := base64.StdEncoding.EncodeToString([]byte("short"))
	_, err := DecryptTransferPassword(short)
	require.ErrorContains(t, err, "legacy length mismatch")
}

func TestUnpadPKCS7EdgeCases(t *testing.T) {
	// Empty input
	require.Empty(t, unpadPKCS7(nil, 16))
	// Non-multiple of block size
	unaligned := []byte("abc")
	require.Equal(t, unaligned, unpadPKCS7(unaligned, 16))
	// Pad value 0
	padZero := make([]byte, 16)
	require.Equal(t, padZero, unpadPKCS7(padZero, 16))
	// Pad value larger than blockSize
	padTooBig := make([]byte, 16)
	padTooBig[15] = 17
	require.Equal(t, padTooBig, unpadPKCS7(padTooBig, 16))
	// Inconsistent padding bytes
	badPad := make([]byte, 16)
	badPad[14] = 1
	badPad[15] = 2
	require.Equal(t, badPad, unpadPKCS7(badPad, 16))
	// Valid padding
	valid := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 4, 4, 4, 4}
	require.Equal(t, valid[:12], unpadPKCS7(valid, 16))
}
