// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package kernel

import (
	"context"
	"net/http"
	"slices"

	"github.com/kernel/kernel-go-sdk/internal/apijson"
	"github.com/kernel/kernel-go-sdk/internal/requestconfig"
	"github.com/kernel/kernel-go-sdk/option"
	"github.com/kernel/kernel-go-sdk/packages/respjson"
)

// EnterpriseManagedAuthConnectionService contains methods and other services that
// help with interacting with the kernel API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewEnterpriseManagedAuthConnectionService] method instead.
type EnterpriseManagedAuthConnectionService struct {
	Options []option.RequestOption
}

// NewEnterpriseManagedAuthConnectionService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewEnterpriseManagedAuthConnectionService(opts ...option.RequestOption) (r EnterpriseManagedAuthConnectionService) {
	r = EnterpriseManagedAuthConnectionService{}
	r.Options = opts
	return
}

// Lists the organization's active enterprise single sign-on connections an idp
// issuer can be bound to. Signed-in organization administrators only. API keys,
// OAuth and Enterprise Managed Auth access tokens, and service accounts are
// refused.
func (r *EnterpriseManagedAuthConnectionService) List(ctx context.Context, opts ...option.RequestOption) (res *[]EnterpriseManagedAuthConnection, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "org/enterprise_managed_auth/connections"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// An active enterprise single sign-on connection of the organization.
type EnterpriseManagedAuthConnection struct {
	Name string `json:"name" api:"required"`
	// The value to set as sso_connection_id on an idp issuer.
	SSOConnectionID string `json:"sso_connection_id" api:"required"`
	// Any of "oidc", "saml".
	SSOProtocol EnterpriseManagedAuthConnectionSSOProtocol `json:"sso_protocol" api:"required"`
	OidcIssuer  string                                     `json:"oidc_issuer"`
	SAMLIssuer  string                                     `json:"saml_issuer"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name            respjson.Field
		SSOConnectionID respjson.Field
		SSOProtocol     respjson.Field
		OidcIssuer      respjson.Field
		SAMLIssuer      respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EnterpriseManagedAuthConnection) RawJSON() string { return r.JSON.raw }
func (r *EnterpriseManagedAuthConnection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EnterpriseManagedAuthConnectionSSOProtocol string

const (
	EnterpriseManagedAuthConnectionSSOProtocolOidc EnterpriseManagedAuthConnectionSSOProtocol = "oidc"
	EnterpriseManagedAuthConnectionSSOProtocolSAML EnterpriseManagedAuthConnectionSSOProtocol = "saml"
)
