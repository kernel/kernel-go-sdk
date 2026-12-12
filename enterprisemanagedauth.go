// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package kernel

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/kernel/kernel-go-sdk/internal/apijson"
	"github.com/kernel/kernel-go-sdk/internal/requestconfig"
	"github.com/kernel/kernel-go-sdk/option"
	"github.com/kernel/kernel-go-sdk/packages/param"
	"github.com/kernel/kernel-go-sdk/packages/respjson"
)

// EnterpriseManagedAuthService contains methods and other services that help with
// interacting with the kernel API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewEnterpriseManagedAuthService] method instead.
type EnterpriseManagedAuthService struct {
	Options     []option.RequestOption
	Issuers     EnterpriseManagedAuthIssuerService
	Connections EnterpriseManagedAuthConnectionService
	Permissions EnterpriseManagedAuthPermissionService
}

// NewEnterpriseManagedAuthService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewEnterpriseManagedAuthService(opts ...option.RequestOption) (r EnterpriseManagedAuthService) {
	r = EnterpriseManagedAuthService{}
	r.Options = opts
	r.Issuers = NewEnterpriseManagedAuthIssuerService(opts...)
	r.Connections = NewEnterpriseManagedAuthConnectionService(opts...)
	r.Permissions = NewEnterpriseManagedAuthPermissionService(opts...)
	return
}

// Returns whether the organization accepts identity assertions and the tenant ID
// to give an issuer. Signed-in organization administrators only. API keys, OAuth
// and Enterprise Managed Auth access tokens, and service accounts are refused.
func (r *EnterpriseManagedAuthService) Get(ctx context.Context, opts ...option.RequestOption) (res *EnterpriseManagedAuthSettings, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "org/enterprise_managed_auth"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Turning it off ends every access token issued through it. Signed-in organization
// administrators only. API keys, OAuth and Enterprise Managed Auth access tokens,
// and service accounts are refused.
func (r *EnterpriseManagedAuthService) Update(ctx context.Context, body EnterpriseManagedAuthUpdateParams, opts ...option.RequestOption) (res *EnterpriseManagedAuthSettings, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "org/enterprise_managed_auth"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

type EnterpriseManagedAuthSettings struct {
	// Whether this deployment exchanges identity assertions. When false, settings can
	// be prepared but no assertion is accepted yet.
	Available bool `json:"available" api:"required"`
	// Whether the organization accepts identity assertions from its trusted issuers.
	Enabled bool `json:"enabled" api:"required"`
	// The organization's ID. Enter it where an issuer asks for Kernel's tenant ID; an
	// assertion that carries aud_tenant is accepted only when it equals this value.
	OrgID string `json:"org_id" api:"required"`
	// When the settings last changed, or null when they were never changed.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Available   respjson.Field
		Enabled     respjson.Field
		OrgID       respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EnterpriseManagedAuthSettings) RawJSON() string { return r.JSON.raw }
func (r *EnterpriseManagedAuthSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EnterpriseManagedAuthUpdateParams struct {
	// Turning Enterprise Managed Auth off ends every access token issued through it.
	Enabled bool `json:"enabled" api:"required"`
	paramObj
}

func (r EnterpriseManagedAuthUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow EnterpriseManagedAuthUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EnterpriseManagedAuthUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
