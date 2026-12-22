package kernel_test

import (
	"encoding/json"
	"testing"

	"github.com/kernel/kernel-go-sdk"
)

// Web Crypto rejects RSA keys with an empty alg when a backend forwards the JWK.
func TestVaultEncryptionKeyJWKForwarding(t *testing.T) {
	for _, tc := range []struct {
		alg string
		jwk string
	}{
		{"RSA-OAEP-256", `{"kty":"RSA","n":"AQID","e":"AQAB"}`},
		{"ECDH-ES", `{"kty":"EC","crv":"P-256","x":"AQID","y":"BAUG"}`},
		{"HPKE-ML-KEM-768", `{"kty":"AKP","alg":"ML-KEM-768","pub":"AQID"}`},
	} {
		t.Run(tc.alg, func(t *testing.T) {
			var key kernel.VaultEncryptionKeyUnion
			data := `{"alg":"` + tc.alg + `","kid":"test","enc":"A256GCM","jwk":` + tc.jwk + `}`
			if err := json.Unmarshal([]byte(data), &key); err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(key.Jwk)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]string
			if err := json.Unmarshal(encoded, &fields); err != nil {
				t.Fatal(err)
			}
			if tc.alg == "HPKE-ML-KEM-768" {
				if fields["alg"] != "ML-KEM-768" || fields["pub"] != "AQID" {
					t.Fatalf("missing HPKE fields: %s", encoded)
				}
				return
			}
			for _, name := range []string{"alg", "pub"} {
				if _, ok := fields[name]; ok {
					t.Errorf("unexpected %s in %s", name, encoded)
				}
			}
		})
	}
}
