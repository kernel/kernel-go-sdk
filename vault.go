// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package kernel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/kernel/kernel-go-sdk/internal/apijson"
	"github.com/kernel/kernel-go-sdk/internal/apiquery"
	"github.com/kernel/kernel-go-sdk/internal/requestconfig"
	"github.com/kernel/kernel-go-sdk/option"
	"github.com/kernel/kernel-go-sdk/packages/pagination"
	"github.com/kernel/kernel-go-sdk/packages/param"
	"github.com/kernel/kernel-go-sdk/packages/respjson"
)

// VaultService contains methods and other services that help with interacting with
// the kernel API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewVaultService] method instead.
type VaultService struct {
	Options []option.RequestOption
	Items   VaultItemService
}

// NewVaultService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewVaultService(opts ...option.RequestOption) (r VaultService) {
	r = VaultService{}
	r.Options = opts
	r.Items = NewVaultItemService(opts...)
	return
}

// Get a vault
func (r *VaultService) Get(ctx context.Context, idOrName string, opts ...option.RequestOption) (res *Vault, err error) {
	opts = slices.Concat(r.Options, opts)
	if idOrName == "" {
		err = errors.New("missing required id_or_name parameter")
		return nil, err
	}
	path := fmt.Sprintf("vaults/%s", idOrName)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List vaults in the current project
func (r *VaultService) List(ctx context.Context, query VaultListParams, opts ...option.RequestOption) (res *pagination.OffsetPagination[Vault], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "vaults"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// List vaults in the current project
func (r *VaultService) ListAutoPaging(ctx context.Context, query VaultListParams, opts ...option.RequestOption) *pagination.OffsetPaginationAutoPager[Vault] {
	return pagination.NewOffsetPaginationAutoPager(r.List(ctx, query, opts...))
}

// Unresolved payment operations block deletion. Deleting a connected Kernel wallet
// first blocks new payments on it, then removes its enrolled card. If that fails,
// the wallet is kept and keeps refusing payments; retry the deletion. Reconcile
// the original attempt with the provider or support first; deleting or recreating
// an item is not proof that a payment did not occur. Each 1Password
// credential_account in the vault is ended the same way as deleting it; the vault
// is kept and this returns 409 provider_revocation_pending while 1Password has not
// confirmed a revoke.
func (r *VaultService) Delete(ctx context.Context, idOrName string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if idOrName == "" {
		err = errors.New("missing required id_or_name parameter")
		return err
	}
	path := fmt.Sprintf("vaults/%s", idOrName)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Returns the public key that custom credential collection web apps use to encrypt
// values in the browser. Use this only if you run your own credential collection
// web app and want values encrypted in the browser, sent to your backend still
// encrypted, and forwarded to Kernel's API still encrypted. In every other case,
// including server-side code that already holds the plaintext, use value. The page
// encrypts each value to this key, your backend forwards the ciphertext unchanged
// as encrypted_value when creating or updating a credential item in this vault,
// and Kernel decrypts it.
func (r *VaultService) GetEncryptionKey(ctx context.Context, idOrName string, query VaultGetEncryptionKeyParams, opts ...option.RequestOption) (res *VaultEncryptionKeyUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if idOrName == "" {
		err = errors.New("missing required id_or_name parameter")
		return nil, err
	}
	path := fmt.Sprintf("vaults/%s/encryption_key", idOrName)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Free organizations can store up to 3 non-deleted vaults across all projects.
// Paid plans and active trials have no vault cap. Retrieving an existing vault by
// name succeeds even at the limit.
func (r *VaultService) Upsert(ctx context.Context, body VaultUpsertParams, opts ...option.RequestOption) (res *Vault, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "vaults"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type Vault struct {
	ID        string    `json:"id" api:"required"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Immutable name assigned when the vault is created.
	Name      string    `json:"name" api:"required"`
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Name        respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Vault) RawJSON() string { return r.JSON.raw }
func (r *Vault) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultEcEncryptionKey struct {
	// JWE key management algorithm.
	//
	// Any of "ECDH-ES".
	Alg VaultEcEncryptionKeyAlg `json:"alg" api:"required"`
	// JWE content encryption algorithm.
	//
	// Any of "A256GCM".
	Enc VaultEcEncryptionKeyEnc `json:"enc" api:"required"`
	// P-256 public key in JWK form.
	Jwk VaultEcEncryptionKeyJwk `json:"jwk" api:"required"`
	// Key ID. Set it as the kid protected header of every encrypted_value.
	Kid string `json:"kid" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Alg         respjson.Field
		Enc         respjson.Field
		Jwk         respjson.Field
		Kid         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultEcEncryptionKey) RawJSON() string { return r.JSON.raw }
func (r *VaultEcEncryptionKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// JWE key management algorithm.
type VaultEcEncryptionKeyAlg string

const (
	VaultEcEncryptionKeyAlgEcdhEs VaultEcEncryptionKeyAlg = "ECDH-ES"
)

// JWE content encryption algorithm.
type VaultEcEncryptionKeyEnc string

const (
	VaultEcEncryptionKeyEncA256Gcm VaultEcEncryptionKeyEnc = "A256GCM"
)

// P-256 public key in JWK form.
type VaultEcEncryptionKeyJwk struct {
	// Any of "P-256".
	Crv string `json:"crv" api:"required"`
	// Any of "EC".
	Kty string `json:"kty" api:"required"`
	// Base64url-encoded x coordinate.
	X string `json:"x" api:"required"`
	// Base64url-encoded y coordinate.
	Y string `json:"y" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Crv         respjson.Field
		Kty         respjson.Field
		X           respjson.Field
		Y           respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultEcEncryptionKeyJwk) RawJSON() string { return r.JSON.raw }
func (r *VaultEcEncryptionKeyJwk) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultEncryptionKeyUnion contains all possible properties and values from
// [VaultEcEncryptionKey], [VaultRsaEncryptionKey], [VaultHpkeEncryptionKey].
//
// Use the [VaultEncryptionKeyUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type VaultEncryptionKeyUnion struct {
	// Any of "ECDH-ES", "RSA-OAEP-256", "HPKE-ML-KEM-768".
	Alg string `json:"alg"`
	Enc string `json:"enc"`
	// This field is a union of [VaultEcEncryptionKeyJwk], [VaultRsaEncryptionKeyJwk],
	// [VaultHpkeEncryptionKeyJwk]
	Jwk  VaultEncryptionKeyUnionJwk `json:"jwk"`
	Kid  string                     `json:"kid"`
	JSON struct {
		Alg respjson.Field
		Enc respjson.Field
		Jwk respjson.Field
		Kid respjson.Field
		raw string
	} `json:"-"`
}

// anyVaultEncryptionKey is implemented by each variant of
// [VaultEncryptionKeyUnion] to add type safety for the return type of
// [VaultEncryptionKeyUnion.AsAny]
type anyVaultEncryptionKey interface {
	implVaultEncryptionKeyUnion()
}

func (VaultEcEncryptionKey) implVaultEncryptionKeyUnion()   {}
func (VaultRsaEncryptionKey) implVaultEncryptionKeyUnion()  {}
func (VaultHpkeEncryptionKey) implVaultEncryptionKeyUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := VaultEncryptionKeyUnion.AsAny().(type) {
//	case kernel.VaultEcEncryptionKey:
//	case kernel.VaultRsaEncryptionKey:
//	case kernel.VaultHpkeEncryptionKey:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u VaultEncryptionKeyUnion) AsAny() anyVaultEncryptionKey {
	switch u.Alg {
	case "ECDH-ES":
		return u.AsEcdhEs()
	case "RSA-OAEP-256":
		return u.AsRsaOaep256()
	case "HPKE-ML-KEM-768":
		return u.AsHpkeMlKem768()
	}
	return nil
}

func (u VaultEncryptionKeyUnion) AsEcdhEs() (v VaultEcEncryptionKey) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultEncryptionKeyUnion) AsRsaOaep256() (v VaultRsaEncryptionKey) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultEncryptionKeyUnion) AsHpkeMlKem768() (v VaultHpkeEncryptionKey) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u VaultEncryptionKeyUnion) RawJSON() string { return u.JSON.raw }

func (r *VaultEncryptionKeyUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultEncryptionKeyUnionJwk is an implicit subunion of [VaultEncryptionKeyUnion].
// VaultEncryptionKeyUnionJwk provides convenient access to the sub-properties of
// the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultEncryptionKeyUnion].
type VaultEncryptionKeyUnionJwk struct {
	// This field is from variant [VaultEcEncryptionKeyJwk].
	Crv string `json:"crv"`
	Kty string `json:"kty"`
	// This field is from variant [VaultEcEncryptionKeyJwk].
	X string `json:"x"`
	// This field is from variant [VaultEcEncryptionKeyJwk].
	Y string `json:"y"`
	// This field is from variant [VaultRsaEncryptionKeyJwk].
	E string `json:"e"`
	// This field is from variant [VaultRsaEncryptionKeyJwk].
	N string `json:"n"`
	// This field is from variant [VaultHpkeEncryptionKeyJwk].
	Alg string `json:"alg,omitempty"`
	// This field is from variant [VaultHpkeEncryptionKeyJwk].
	Pub  string `json:"pub,omitempty"`
	JSON struct {
		Crv respjson.Field
		Kty respjson.Field
		X   respjson.Field
		Y   respjson.Field
		E   respjson.Field
		N   respjson.Field
		Alg respjson.Field
		Pub respjson.Field
		raw string
	} `json:"-"`
}

func (r *VaultEncryptionKeyUnionJwk) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside JOSE, use HPKE base mode with ML-KEM-768, HKDF-SHA256 and AES-256-GCM.
// Use a fresh sender per field, empty AAD and UTF-8 info
// "kernel.vault.credential.hpke-v1." followed by kid. Send hpke-v1.<kid>.<payload>
// as encrypted_value, where payload is unpadded base64url of the 1088-byte
// encapsulation followed by the ciphertext including its tag.
type VaultHpkeEncryptionKey struct {
	// Any of "HPKE-ML-KEM-768".
	Alg VaultHpkeEncryptionKeyAlg `json:"alg" api:"required"`
	// Any of "A256GCM".
	Enc VaultHpkeEncryptionKeyEnc `json:"enc" api:"required"`
	// ML-KEM-768 encapsulation key in the AKP format supported by hpke-js.
	Jwk VaultHpkeEncryptionKeyJwk `json:"jwk" api:"required"`
	// Vault key ID used in the HPKE envelope and info.
	Kid string `json:"kid" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Alg         respjson.Field
		Enc         respjson.Field
		Jwk         respjson.Field
		Kid         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultHpkeEncryptionKey) RawJSON() string { return r.JSON.raw }
func (r *VaultHpkeEncryptionKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultHpkeEncryptionKeyAlg string

const (
	VaultHpkeEncryptionKeyAlgHpkeMlKem768 VaultHpkeEncryptionKeyAlg = "HPKE-ML-KEM-768"
)

type VaultHpkeEncryptionKeyEnc string

const (
	VaultHpkeEncryptionKeyEncA256Gcm VaultHpkeEncryptionKeyEnc = "A256GCM"
)

// ML-KEM-768 encapsulation key in the AKP format supported by hpke-js.
type VaultHpkeEncryptionKeyJwk struct {
	// Any of "ML-KEM-768".
	Alg string `json:"alg" api:"required"`
	// Any of "AKP".
	Kty string `json:"kty" api:"required"`
	// Unpadded base64url of the 1184-byte public key.
	Pub string `json:"pub" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Alg         respjson.Field
		Kty         respjson.Field
		Pub         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultHpkeEncryptionKeyJwk) RawJSON() string { return r.JSON.raw }
func (r *VaultHpkeEncryptionKeyJwk) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultRsaEncryptionKey struct {
	// JWE key management algorithm.
	//
	// Any of "RSA-OAEP-256".
	Alg VaultRsaEncryptionKeyAlg `json:"alg" api:"required"`
	// JWE content encryption algorithm.
	//
	// Any of "A256GCM".
	Enc VaultRsaEncryptionKeyEnc `json:"enc" api:"required"`
	// RSA public key in JWK form.
	Jwk VaultRsaEncryptionKeyJwk `json:"jwk" api:"required"`
	// Key ID. Set it as the kid protected header of every encrypted_value.
	Kid string `json:"kid" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Alg         respjson.Field
		Enc         respjson.Field
		Jwk         respjson.Field
		Kid         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultRsaEncryptionKey) RawJSON() string { return r.JSON.raw }
func (r *VaultRsaEncryptionKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// JWE key management algorithm.
type VaultRsaEncryptionKeyAlg string

const (
	VaultRsaEncryptionKeyAlgRsaOaep256 VaultRsaEncryptionKeyAlg = "RSA-OAEP-256"
)

// JWE content encryption algorithm.
type VaultRsaEncryptionKeyEnc string

const (
	VaultRsaEncryptionKeyEncA256Gcm VaultRsaEncryptionKeyEnc = "A256GCM"
)

// RSA public key in JWK form.
type VaultRsaEncryptionKeyJwk struct {
	// Base64url-encoded public exponent.
	E string `json:"e" api:"required"`
	// Any of "RSA".
	Kty string `json:"kty" api:"required"`
	// Base64url-encoded modulus.
	N string `json:"n" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		E           respjson.Field
		Kty         respjson.Field
		N           respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultRsaEncryptionKeyJwk) RawJSON() string { return r.JSON.raw }
func (r *VaultRsaEncryptionKeyJwk) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultListParams struct {
	Limit  param.Opt[int64] `query:"limit,omitzero" json:"-"`
	Offset param.Opt[int64] `query:"offset,omitzero" json:"-"`
	// Case-insensitive substring match against vault name. IDs match by exact value.
	Query param.Opt[string] `query:"query,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [VaultListParams]'s query parameters as `url.Values`.
func (r VaultListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type VaultGetEncryptionKeyParams struct {
	// Request RSA-OAEP-256 for compact JWE or HPKE-ML-KEM-768 for the hpke-v1
	// envelope.
	//
	// Any of "ECDH-ES", "RSA-OAEP-256", "HPKE-ML-KEM-768".
	Alg VaultGetEncryptionKeyParamsAlg `query:"alg,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [VaultGetEncryptionKeyParams]'s query parameters as
// `url.Values`.
func (r VaultGetEncryptionKeyParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Request RSA-OAEP-256 for compact JWE or HPKE-ML-KEM-768 for the hpke-v1
// envelope.
type VaultGetEncryptionKeyParamsAlg string

const (
	VaultGetEncryptionKeyParamsAlgEcdhEs       VaultGetEncryptionKeyParamsAlg = "ECDH-ES"
	VaultGetEncryptionKeyParamsAlgRsaOaep256   VaultGetEncryptionKeyParamsAlg = "RSA-OAEP-256"
	VaultGetEncryptionKeyParamsAlgHpkeMlKem768 VaultGetEncryptionKeyParamsAlg = "HPKE-ML-KEM-768"
)

type VaultUpsertParams struct {
	// Immutable name used to create or retrieve the vault.
	Name string `json:"name" api:"required"`
	paramObj
}

func (r VaultUpsertParams) MarshalJSON() (data []byte, err error) {
	type shadow VaultUpsertParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultUpsertParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
