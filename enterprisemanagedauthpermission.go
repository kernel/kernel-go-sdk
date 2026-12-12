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

// EnterpriseManagedAuthPermissionService contains methods and other services that
// help with interacting with the kernel API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewEnterpriseManagedAuthPermissionService] method instead.
type EnterpriseManagedAuthPermissionService struct {
	Options []option.RequestOption
}

// NewEnterpriseManagedAuthPermissionService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewEnterpriseManagedAuthPermissionService(opts ...option.RequestOption) (r EnterpriseManagedAuthPermissionService) {
	r = EnterpriseManagedAuthPermissionService{}
	r.Options = opts
	return
}

// Returns the permission options for member_policy_options and
// admin_policy_options. Signed-in organization administrators only. API keys,
// OAuth and Enterprise Managed Auth access tokens, and service accounts are
// refused.
func (r *EnterpriseManagedAuthPermissionService) Get(ctx context.Context, opts ...option.RequestOption) (res *EnterpriseManagedAuthPermissionCatalog, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "org/enterprise_managed_auth/permissions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type EnterpriseManagedAuthPermissionCatalog struct {
	Groups []EnterpriseManagedAuthPermissionGroup `json:"groups" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Groups      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EnterpriseManagedAuthPermissionCatalog) RawJSON() string { return r.JSON.raw }
func (r *EnterpriseManagedAuthPermissionCatalog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EnterpriseManagedAuthPermissionGroup struct {
	Hint    string                                  `json:"hint" api:"required"`
	Key     string                                  `json:"key" api:"required"`
	Options []EnterpriseManagedAuthPermissionOption `json:"options" api:"required"`
	// Whether the group applies to the whole organization. Such groups can be selected
	// only for all_projects.
	Organization bool   `json:"organization" api:"required"`
	Title        string `json:"title" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Hint         respjson.Field
		Key          respjson.Field
		Options      respjson.Field
		Organization respjson.Field
		Title        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EnterpriseManagedAuthPermissionGroup) RawJSON() string { return r.JSON.raw }
func (r *EnterpriseManagedAuthPermissionGroup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EnterpriseManagedAuthPermissionOption struct {
	// Whether a new issuer starts with the option selected.
	Default bool   `json:"default" api:"required"`
	Key     string `json:"key" api:"required"`
	Label   string `json:"label" api:"required"`
	// Key of the option that must also be selected, for an option that adds to
	// another.
	Requires string `json:"requires"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Default     respjson.Field
		Key         respjson.Field
		Label       respjson.Field
		Requires    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EnterpriseManagedAuthPermissionOption) RawJSON() string { return r.JSON.raw }
func (r *EnterpriseManagedAuthPermissionOption) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
