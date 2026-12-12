// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package kernel

import (
	"context"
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

// EnterpriseManagedAuthIssuerService contains methods and other services that help
// with interacting with the kernel API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewEnterpriseManagedAuthIssuerService] method instead.
type EnterpriseManagedAuthIssuerService struct {
	Options []option.RequestOption
}

// NewEnterpriseManagedAuthIssuerService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewEnterpriseManagedAuthIssuerService(opts ...option.RequestOption) (r EnterpriseManagedAuthIssuerService) {
	r = EnterpriseManagedAuthIssuerService{}
	r.Options = opts
	return
}

// Trusts an issuer of identity assertions. An issuer URL can be trusted by one
// organization only; a URL another organization trusts is refused with 409.
// Signed-in organization administrators only. API keys, OAuth and Enterprise
// Managed Auth access tokens, and service accounts are refused.
func (r *EnterpriseManagedAuthIssuerService) New(ctx context.Context, body EnterpriseManagedAuthIssuerNewParams, opts ...option.RequestOption) (res *EnterpriseManagedAuthIssuer, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "org/enterprise_managed_auth/issuers"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Signed-in organization administrators only. API keys, OAuth and Enterprise
// Managed Auth access tokens, and service accounts are refused.
func (r *EnterpriseManagedAuthIssuerService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *EnterpriseManagedAuthIssuer, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("org/enterprise_managed_auth/issuers/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Partially updates the issuer's editable configuration. Omitted fields stay
// unchanged; pass null to clear nullable fields. Disabling an issuer with only
// enabled=false skips project and enterprise connection revalidation and skips
// subject-link indexing. Any change other than the name ends the access tokens
// issued through the issuer. Signed-in organization administrators only. API keys,
// OAuth and Enterprise Managed Auth access tokens, and service accounts are
// refused.
func (r *EnterpriseManagedAuthIssuerService) Update(ctx context.Context, id string, body EnterpriseManagedAuthIssuerUpdateParams, opts ...option.RequestOption) (res *EnterpriseManagedAuthIssuer, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("org/enterprise_managed_auth/issuers/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Signed-in organization administrators only. API keys, OAuth and Enterprise
// Managed Auth access tokens, and service accounts are refused.
func (r *EnterpriseManagedAuthIssuerService) List(ctx context.Context, query EnterpriseManagedAuthIssuerListParams, opts ...option.RequestOption) (res *pagination.OffsetPagination[EnterpriseManagedAuthIssuer], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "org/enterprise_managed_auth/issuers"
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

// Signed-in organization administrators only. API keys, OAuth and Enterprise
// Managed Auth access tokens, and service accounts are refused.
func (r *EnterpriseManagedAuthIssuerService) ListAutoPaging(ctx context.Context, query EnterpriseManagedAuthIssuerListParams, opts ...option.RequestOption) *pagination.OffsetPaginationAutoPager[EnterpriseManagedAuthIssuer] {
	return pagination.NewOffsetPaginationAutoPager(r.List(ctx, query, opts...))
}

// Stops trusting the issuer, ends the access tokens issued through it, and frees
// its URL for other organizations. Signed-in organization administrators only. API
// keys, OAuth and Enterprise Managed Auth access tokens, and service accounts are
// refused.
func (r *EnterpriseManagedAuthIssuerService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("org/enterprise_managed_auth/issuers/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

type EnterpriseManagedAuthIssuer struct {
	ID string `json:"id" api:"required"`
	// Permission option keys granted to organization administrators, or null when
	// administrators receive the member policy.
	AdminPolicyOptions []string `json:"admin_policy_options" api:"required"`
	// Client IDs that may present this issuer's assertions. Empty is valid only for a
	// claude issuer and allows Claude's public client alone.
	AllowedClientIDs []string  `json:"allowed_client_ids" api:"required"`
	CreatedAt        time.Time `json:"created_at" api:"required" format:"date-time"`
	CreatedByUserID  string    `json:"created_by_user_id" api:"required"`
	Enabled          bool      `json:"enabled" api:"required"`
	// Who signs the issuer's assertions. claude: a Claude organization, at
	// https://identity.anthropic.com/issuers/<issuer-id>, a host reserved for this
	// kind; members are matched by verified email. idp: any other identity provider.
	// With sso set, members are matched by the single sign-on subject of the bound
	// enterprise connection and never by email. Without sso, members are matched by
	// verified email and only confidential clients listed in allowed_client_ids may
	// present its assertions.
	//
	// Any of "claude", "idp".
	IssuerKind EnterpriseManagedAuthIssuerKind `json:"issuer_kind" api:"required"`
	// The exact iss of the issuer's assertions. An issuer URL is trusted by at most
	// one organization.
	IssuerURL string `json:"issuer_url" api:"required"`
	// Whether a member's personal project is created on first use. Applies to
	// per_user_project.
	JitProjectAutoCreate bool `json:"jit_project_auto_create" api:"required"`
	// Permission option keys granted to members.
	MemberPolicyOptions []string `json:"member_policy_options" api:"required"`
	Name                string   `json:"name" api:"required"`
	OrgID               string   `json:"org_id" api:"required"`
	// Why a trusted issuer cannot currently exchange assertions. connection_inactive:
	// the bound enterprise single sign-on connection is no longer active.
	// project_inactive: the selected project is no longer active.
	//
	// Any of "connection_inactive", "project_inactive".
	Problem EnterpriseManagedAuthIssuerProblem `json:"problem" api:"required"`
	// Which project an issuer's access tokens are bound to. selected_project: one
	// chosen project. all_projects: every project of the organization, including
	// future ones. per_user_project: each member's own personal project.
	//
	// Any of "selected_project", "all_projects", "per_user_project".
	ProjectScopeMode EnterpriseManagedAuthProjectScopeMode `json:"project_scope_mode" api:"required"`
	// Authority revision. It changes on every edit that changes what the issuer's
	// assertions may do.
	SecurityVersion   int64     `json:"security_version" api:"required"`
	SelectedProjectID string    `json:"selected_project_id" api:"required"`
	UpdatedAt         time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The enterprise connection an idp issuer's members sign in through and the
	// subject namespace of that connection.
	SSO EnterpriseManagedAuthSSO `json:"sso"`
	// Present on creating an SSO-bound idp issuer, or on a non-disable update when sso
	// is supplied or the resolved enterprise connection changed. False means the
	// issuer was saved but indexing its single sign-on users could not be started;
	// save the issuer with sso again to retry.
	SSOIndexStarted bool `json:"sso_index_started"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                   respjson.Field
		AdminPolicyOptions   respjson.Field
		AllowedClientIDs     respjson.Field
		CreatedAt            respjson.Field
		CreatedByUserID      respjson.Field
		Enabled              respjson.Field
		IssuerKind           respjson.Field
		IssuerURL            respjson.Field
		JitProjectAutoCreate respjson.Field
		MemberPolicyOptions  respjson.Field
		Name                 respjson.Field
		OrgID                respjson.Field
		Problem              respjson.Field
		ProjectScopeMode     respjson.Field
		SecurityVersion      respjson.Field
		SelectedProjectID    respjson.Field
		UpdatedAt            respjson.Field
		SSO                  respjson.Field
		SSOIndexStarted      respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EnterpriseManagedAuthIssuer) RawJSON() string { return r.JSON.raw }
func (r *EnterpriseManagedAuthIssuer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who signs the issuer's assertions. claude: a Claude organization, at
// https://identity.anthropic.com/issuers/<issuer-id>, a host reserved for this
// kind; members are matched by verified email. idp: any other identity provider.
// With sso set, members are matched by the single sign-on subject of the bound
// enterprise connection and never by email. Without sso, members are matched by
// verified email and only confidential clients listed in allowed_client_ids may
// present its assertions.
type EnterpriseManagedAuthIssuerKind string

const (
	EnterpriseManagedAuthIssuerKindClaude EnterpriseManagedAuthIssuerKind = "claude"
	EnterpriseManagedAuthIssuerKindIdp    EnterpriseManagedAuthIssuerKind = "idp"
)

// Why a trusted issuer cannot currently exchange assertions. connection_inactive:
// the bound enterprise single sign-on connection is no longer active.
// project_inactive: the selected project is no longer active.
type EnterpriseManagedAuthIssuerProblem string

const (
	EnterpriseManagedAuthIssuerProblemConnectionInactive EnterpriseManagedAuthIssuerProblem = "connection_inactive"
	EnterpriseManagedAuthIssuerProblemProjectInactive    EnterpriseManagedAuthIssuerProblem = "project_inactive"
)

// Which project an issuer's access tokens are bound to. selected_project: one
// chosen project. all_projects: every project of the organization, including
// future ones. per_user_project: each member's own personal project.
type EnterpriseManagedAuthProjectScopeMode string

const (
	EnterpriseManagedAuthProjectScopeModeSelectedProject EnterpriseManagedAuthProjectScopeMode = "selected_project"
	EnterpriseManagedAuthProjectScopeModeAllProjects     EnterpriseManagedAuthProjectScopeMode = "all_projects"
	EnterpriseManagedAuthProjectScopeModePerUserProject  EnterpriseManagedAuthProjectScopeMode = "per_user_project"
)

// The enterprise connection an idp issuer's members sign in through and the
// subject namespace of that connection.
type EnterpriseManagedAuthSSO struct {
	// ID of the organization's enterprise single sign-on connection.
	SSOConnectionID string `json:"sso_connection_id" api:"required"`
	// Any of "oidc", "saml".
	SSOProtocol EnterpriseManagedAuthSSOSSOProtocol `json:"sso_protocol" api:"required"`
	// OpenID Connect issuer of the connection. Present for oidc.
	OidcIssuer string `json:"oidc_issuer"`
	// Entity ID of the SAML identity provider. Present for saml.
	SAMLIssuer string `json:"saml_issuer"`
	// NameQualifier the provider sends, when it sends one.
	SAMLNameQualifier string `json:"saml_name_qualifier"`
	// NameID format the provider sends. Present for saml.
	SAMLNameidFormat string `json:"saml_nameid_format"`
	// SPNameQualifier the provider sends, when it sends one.
	SAMLSpNameQualifier string `json:"saml_sp_name_qualifier"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SSOConnectionID     respjson.Field
		SSOProtocol         respjson.Field
		OidcIssuer          respjson.Field
		SAMLIssuer          respjson.Field
		SAMLNameQualifier   respjson.Field
		SAMLNameidFormat    respjson.Field
		SAMLSpNameQualifier respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EnterpriseManagedAuthSSO) RawJSON() string { return r.JSON.raw }
func (r *EnterpriseManagedAuthSSO) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EnterpriseManagedAuthSSOSSOProtocol string

const (
	EnterpriseManagedAuthSSOSSOProtocolOidc EnterpriseManagedAuthSSOSSOProtocol = "oidc"
	EnterpriseManagedAuthSSOSSOProtocolSAML EnterpriseManagedAuthSSOSSOProtocol = "saml"
)

// Binds an idp issuer to one of the organization's active enterprise connections.
// The protocol and issuer are read from the connection.
//
// The property SSOConnectionID is required.
type EnterpriseManagedAuthSSOConfigParam struct {
	// ID of one of the organization's active enterprise single sign-on connections, as
	// listed by the connections endpoint.
	SSOConnectionID   string            `json:"sso_connection_id" api:"required"`
	SAMLNameQualifier param.Opt[string] `json:"saml_name_qualifier,omitzero"`
	// Required for a SAML connection. Transient NameID formats are not accepted.
	SAMLNameidFormat    param.Opt[string] `json:"saml_nameid_format,omitzero"`
	SAMLSpNameQualifier param.Opt[string] `json:"saml_sp_name_qualifier,omitzero"`
	paramObj
}

func (r EnterpriseManagedAuthSSOConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow EnterpriseManagedAuthSSOConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EnterpriseManagedAuthSSOConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EnterpriseManagedAuthIssuerNewParams struct {
	// Who signs the issuer's assertions. claude: a Claude organization, at
	// https://identity.anthropic.com/issuers/<issuer-id>, a host reserved for this
	// kind; members are matched by verified email. idp: any other identity provider.
	// With sso set, members are matched by the single sign-on subject of the bound
	// enterprise connection and never by email. Without sso, members are matched by
	// verified email and only confidential clients listed in allowed_client_ids may
	// present its assertions.
	//
	// Any of "claude", "idp".
	IssuerKind EnterpriseManagedAuthIssuerKind `json:"issuer_kind,omitzero" api:"required"`
	IssuerURL  string                          `json:"issuer_url" api:"required"`
	Name       string                          `json:"name" api:"required"`
	// Which project an issuer's access tokens are bound to. selected_project: one
	// chosen project. all_projects: every project of the organization, including
	// future ones. per_user_project: each member's own personal project.
	//
	// Any of "selected_project", "all_projects", "per_user_project".
	ProjectScopeMode     EnterpriseManagedAuthProjectScopeMode `json:"project_scope_mode,omitzero" api:"required"`
	Enabled              param.Opt[bool]                       `json:"enabled,omitzero"`
	JitProjectAutoCreate param.Opt[bool]                       `json:"jit_project_auto_create,omitzero"`
	// Required for selected_project.
	SelectedProjectID  param.Opt[string] `json:"selected_project_id,omitzero"`
	AdminPolicyOptions []string          `json:"admin_policy_options,omitzero"`
	// Required for idp issuers, which must list every client. An idp issuer with sso
	// lists Claude's client ID when it serves Claude; one without sso may list
	// confidential clients only.
	AllowedClientIDs []string `json:"allowed_client_ids,omitzero"`
	// Defaults to the permissions that view and use project resources.
	MemberPolicyOptions []string `json:"member_policy_options,omitzero"`
	// Binds an idp issuer to one of the organization's active enterprise connections.
	// The protocol and issuer are read from the connection.
	SSO EnterpriseManagedAuthSSOConfigParam `json:"sso,omitzero"`
	paramObj
}

func (r EnterpriseManagedAuthIssuerNewParams) MarshalJSON() (data []byte, err error) {
	type shadow EnterpriseManagedAuthIssuerNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EnterpriseManagedAuthIssuerNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EnterpriseManagedAuthIssuerUpdateParams struct {
	// The security_version the caller read. The update is refused if the issuer
	// changed since.
	ExpectedVersion int64 `json:"expected_version" api:"required"`
	// Omit to leave unchanged; pass null when switching away from selected_project.
	SelectedProjectID param.Opt[string] `json:"selected_project_id,omitzero"`
	Enabled           param.Opt[bool]   `json:"enabled,omitzero"`
	// Omit to leave unchanged; set to false when switching project_scope_mode away
	// from per_user_project.
	JitProjectAutoCreate param.Opt[bool]   `json:"jit_project_auto_create,omitzero"`
	Name                 param.Opt[string] `json:"name,omitzero"`
	// Omit to leave unchanged; pass null to clear the administrator override.
	AdminPolicyOptions  []string `json:"admin_policy_options,omitzero"`
	AllowedClientIDs    []string `json:"allowed_client_ids,omitzero"`
	MemberPolicyOptions []string `json:"member_policy_options,omitzero"`
	// Which project an issuer's access tokens are bound to. selected_project: one
	// chosen project. all_projects: every project of the organization, including
	// future ones. per_user_project: each member's own personal project.
	//
	// Any of "selected_project", "all_projects", "per_user_project".
	ProjectScopeMode EnterpriseManagedAuthProjectScopeMode `json:"project_scope_mode,omitzero"`
	// Binds an idp issuer to one of the organization's active enterprise connections.
	// The protocol and issuer are read from the connection.
	SSO EnterpriseManagedAuthSSOConfigParam `json:"sso,omitzero"`
	paramObj
}

func (r EnterpriseManagedAuthIssuerUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow EnterpriseManagedAuthIssuerUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EnterpriseManagedAuthIssuerUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EnterpriseManagedAuthIssuerListParams struct {
	Limit  param.Opt[int64] `query:"limit,omitzero" json:"-"`
	Offset param.Opt[int64] `query:"offset,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [EnterpriseManagedAuthIssuerListParams]'s query parameters
// as `url.Values`.
func (r EnterpriseManagedAuthIssuerListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
