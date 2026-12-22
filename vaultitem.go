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
	"github.com/kernel/kernel-go-sdk/internal/paramutil"
	"github.com/kernel/kernel-go-sdk/internal/requestconfig"
	"github.com/kernel/kernel-go-sdk/option"
	"github.com/kernel/kernel-go-sdk/packages/param"
	"github.com/kernel/kernel-go-sdk/packages/respjson"
	"github.com/kernel/kernel-go-sdk/shared/constant"
)

// VaultItemService contains methods and other services that help with interacting
// with the kernel API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewVaultItemService] method instead.
type VaultItemService struct {
	Options []option.RequestOption
}

// NewVaultItemService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewVaultItemService(opts ...option.RequestOption) (r VaultItemService) {
	r = VaultItemService{}
	r.Options = opts
	return
}

// The response advertises operations that are valid in the item's current state
// and live data that can be requested through `expand`. Read each operation's
// description before using it. Expanded data is fetched from the provider and is
// not persisted in the vault item. Requesting an unavailable expansion returns 409
// instead of a partial item. Pending credential items return a collection action.
// Kernel-hosted active collection links are renewed atomically on expiry for ready
// or pending items without changing the item version. Invoke collect to open a
// form for a ready item without clearing values. Sensitive credential values are
// never returned.
func (r *VaultItemService) Get(ctx context.Context, key string, params VaultItemGetParams, opts ...option.RequestOption) (res *VaultItemUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.IDOrName == "" {
		err = errors.New("missing required id_or_name parameter")
		return nil, err
	}
	if key == "" {
		err = errors.New("missing required key parameter")
		return nil, err
	}
	path := fmt.Sprintf("vaults/%s/items/%s", params.IDOrName, key)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Credential updates require type credential and the current version, and change
// only values or description; omitted values are preserved, nonempty strings
// replace, and null or empty strings clear supported fields. Clearing required
// text/email/password values returns pending_collection; browser forms still
// require nonempty required inputs. Card updates may omit type for compatibility
// with legacy requests. Requested cards accept a replacement specification.
// Pending issuance requests may update provider-supported fields on their existing
// request, subject to atomic provider approval checks; omitted optional fields
// remain unchanged and explicit empty lists clear them. Wallet/provider binding
// and unsupported fields cannot change after authorization starts. An uncertain
// update enters recovery_required; delete the card and create a new one rather
// than retrying the update. Checkout cards may be edited between authorizations. A
// Link card authorized with browser_id and page_url cannot be changed; delete it
// and create a new card with the updated details.
func (r *VaultItemService) Update(ctx context.Context, key string, params VaultItemUpdateParams, opts ...option.RequestOption) (res *VaultItemUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.IDOrName == "" {
		err = errors.New("missing required id_or_name parameter")
		return nil, err
	}
	if key == "" {
		err = errors.New("missing required key parameter")
		return nil, err
	}
	path := fmt.Sprintf("vaults/%s/items/%s", params.IDOrName, key)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Credential entries include safe field metadata and non-sensitive values. Listing
// never creates or renews collection sessions; only an existing unexpired active
// session is included. Use single-item GET or collect to obtain a fresh link.
func (r *VaultItemService) List(ctx context.Context, idOrName string, opts ...option.RequestOption) (res *[]VaultItemUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if idOrName == "" {
		err = errors.New("missing required id_or_name parameter")
		return nil, err
	}
	path := fmt.Sprintf("vaults/%s/items", idOrName)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Unresolved payment operations normally block deletion, including operations on
// child cards of a wallet. Deleting a connected Kernel wallet first blocks new
// payments on it, then removes its enrolled card. If that fails, the wallet is
// kept and keeps refusing payments; retry the deletion. A Link, Kernel or Shop Pay
// card in recovery_required for issuance, or an AgentCard card in
// recovery_required whose checkout create response returned no authorization ID,
// may be explicitly abandoned by deleting that card directly; deleting its wallet
// or vault remains blocked until the card is deleted. Deleting or recreating an
// item is not proof that a payment did not occur. Deleting a managed auth
// credential item leaves the connection and its saved credential unchanged.
// Deleting a 1Password credential_account stops its fills at once and, when no
// other vault uses the person's connection, revokes it at 1Password; until
// 1Password confirms, this returns 409 provider_revocation_pending and Kernel
// keeps retrying.
func (r *VaultItemService) Delete(ctx context.Context, key string, body VaultItemDeleteParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if body.IDOrName == "" {
		err = errors.New("missing required id_or_name parameter")
		return err
	}
	if key == "" {
		err = errors.New("missing required key parameter")
		return err
	}
	path := fmt.Sprintf("vaults/%s/items/%s", body.IDOrName, key)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// List immutable audit events for a vault item
func (r *VaultItemService) Events(ctx context.Context, key string, params VaultItemEventsParams, opts ...option.RequestOption) (res *[]VaultItemEvent, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.IDOrName == "" {
		err = errors.New("missing required id_or_name parameter")
		return nil, err
	}
	if key == "" {
		err = errors.New("missing required key parameter")
		return nil, err
	}
	path := fmt.Sprintf("vaults/%s/items/%s/events", params.IDOrName, key)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Retrieve the item first and invoke only an operation listed in
// `available_operations`, following its natural-language description. Availability
// is rechecked at execution time; unavailable operations return 409. Authorization
// and preparation may call an external provider and return updated state. Link
// cards advertise authorize; pass browser_id and page_url from the final checkout
// page so Kernel can inspect the checkout. Eligible unused AgentCard cards
// advertise prepare_checkout, which requires checkout context and obtains device
// approval before native Square Pay. Keep the returned approval page open, poll
// until ready_to_submit, then submit before preparation.expires_at. Unused
// preparations expire automatically and cannot be reused. If spend-request
// creation is rejected with a non-retryable provider error, the card item is
// deleted and the provider's error code and message are returned. Rate limits
// return HTTP 429 and retain the card item; stop, back off, and retry the same
// authorize operation.
//
// Ready Kernel cards advertise fill. Fill delivers card details for a few minutes;
// submit checkout promptly after filling. A repeated fill is safe.
//
// Fill returns a value-free execution result. Validation failures before writing
// return 400 (invalid request or targets), 403 (access or destination denied), 404
// (resource not found), or 409 (item or browser not ready). Once writing starts,
// known partial failures and indeterminate field outcomes return 200 with status
// `failed` or `unknown`. Fill never submits the page, so it is safe to retry after
// a failure, an `unknown` outcome, or a transport error.
//
// Connected Kernel wallets may advertise add_payment_method, which returns a
// single-use hosted card_enrollment link for a card, or with enrollment server a
// single-use card_ingest URL for the card's issuer, and remove_payment_method,
// which removes one card without affecting the others. Both operations require
// vaults:write in addition to vaults:use on the vault for scoped API keys, and
// return 403 without both permissions.
func (r *VaultItemService) PerformOperation(ctx context.Context, key string, params VaultItemPerformOperationParams, opts ...option.RequestOption) (res *VaultItemOperationResponseUnion, err error) {
	opts = slices.Concat(r.Options, []option.RequestOption{option.WithMaxRetries(0)}, opts)
	if params.IDOrName == "" {
		err = errors.New("missing required id_or_name parameter")
		return nil, err
	}
	if key == "" {
		err = errors.New("missing required key parameter")
		return nil, err
	}
	path := fmt.Sprintf("vaults/%s/items/%s/operations", params.IDOrName, key)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Create an item under a key unique within its vault, or retrieve the existing
// item when its specification matches. An identical card PUT returns the existing
// card in any lifecycle state without polling the provider, reauthorizing,
// replacing aliases, or resetting recovery. Conflicting specifications return 409.
// Provider-specific authorization requirements and retry behavior are described in
// the item's request schema. Do not use credential items to store, collect, or
// fill credit card data, including card numbers (PANs), security codes (CVV/CVC),
// or expiration dates. Use wallet, payment_request and card item types for credit
// cards and payment checkout instead. Where enabled, Link and Kernel purchases can
// be payment_request items parented by their wallet; card items remain supported
// for them and for AgentCard reusable cards.
func (r *VaultItemService) Upsert(ctx context.Context, key string, params VaultItemUpsertParams, opts ...option.RequestOption) (res *VaultItemUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.IDOrName == "" {
		err = errors.New("missing required id_or_name parameter")
		return nil, err
	}
	if key == "" {
		err = errors.New("missing required key parameter")
		return nil, err
	}
	path := fmt.Sprintf("vaults/%s/items/%s", params.IDOrName, key)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Start enrollment of a card in a connected Kernel wallet, including its first
// card, only when the wallet advertises add_payment_method. Returns a new payment
// method in pending_enrollment with a single-use action. Card details go directly
// to the card vault and are never accepted by this API. With enrollment hosted
// (the default) the action is a card_enrollment URL for the cardholder, which
// expires after 30 minutes. With enrollment server the action is a card_ingest URL
// that the card's issuer posts the card to from its backend, which expires after 5
// minutes; server enrollment returns 409 when it is not configured for the
// organization's card backend. A failed or expired enrollment does not affect the
// wallet's other payment methods. Scoped API keys require vaults:write in addition
// to vaults:use on this vault; otherwise the operation returns 403.
//
// The property Type is required.
type AddPaymentMethodVaultItemOperationRequestParam struct {
	// Any of "add_payment_method".
	Type AddPaymentMethodVaultItemOperationRequestType `json:"type,omitzero" api:"required"`
	// hosted returns a card_enrollment link for the cardholder. server returns a
	// card_ingest URL for the card's issuer to post the card to server to server.
	//
	// Any of "hosted", "server".
	Enrollment AddPaymentMethodVaultItemOperationRequestEnrollment `json:"enrollment,omitzero"`
	paramObj
}

func (r AddPaymentMethodVaultItemOperationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow AddPaymentMethodVaultItemOperationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AddPaymentMethodVaultItemOperationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AddPaymentMethodVaultItemOperationRequestType string

const (
	AddPaymentMethodVaultItemOperationRequestTypeAddPaymentMethod AddPaymentMethodVaultItemOperationRequestType = "add_payment_method"
)

// hosted returns a card_enrollment link for the cardholder. server returns a
// card_ingest URL for the card's issuer to post the card to server to server.
type AddPaymentMethodVaultItemOperationRequestEnrollment string

const (
	AddPaymentMethodVaultItemOperationRequestEnrollmentHosted AddPaymentMethodVaultItemOperationRequestEnrollment = "hosted"
	AddPaymentMethodVaultItemOperationRequestEnrollmentServer AddPaymentMethodVaultItemOperationRequestEnrollment = "server"
)

// The payment method created in pending_enrollment. Deliver a card_enrollment
// action.url to the cardholder; it is a single-use capability and must not be
// logged. A card_ingest action.url is posted to by the card's issuer. Observe
// completion through the wallet's payment_methods expansion.
type AddPaymentMethodVaultItemOperationResult struct {
	PaymentMethod VaultPaymentMethod `json:"payment_method" api:"required"`
	// Any of "add_payment_method".
	Type AddPaymentMethodVaultItemOperationResultType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PaymentMethod respjson.Field
		Type          respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AddPaymentMethodVaultItemOperationResult) RawJSON() string { return r.JSON.raw }
func (r *AddPaymentMethodVaultItemOperationResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AddPaymentMethodVaultItemOperationResultType string

const (
	AddPaymentMethodVaultItemOperationResultTypeAddPaymentMethod AddPaymentMethodVaultItemOperationResultType = "add_payment_method"
)

// The in-flight or most recent checkout authorization. Present while a checkout is
// pending approval and after it settles.
type AgentcardCheckoutAuthorization struct {
	ID          string    `json:"id" api:"required"`
	AmountCents int64     `json:"amount_cents" api:"required"`
	CreatedAt   time.Time `json:"created_at" api:"required" format:"date-time"`
	Currency    string    `json:"currency" api:"required"`
	Merchant    string    `json:"merchant" api:"required"`
	Psp         string    `json:"psp" api:"required"`
	// Any of "awaiting_approval", "approved", "declined", "expired".
	Status      AgentcardCheckoutAuthorizationStatus `json:"status" api:"required"`
	ActualCents int64                                `json:"actual_cents"`
	// Display amount shown on the approval screen.
	Amount string `json:"amount"`
	// Source of the approved amount. `processor` is read from the processor request or
	// payment; `agent` is the item's declared amount; `page` is the checkout page
	// total; `none` means no amount was named. `display_only` appears only on
	// authorizations recovered without a provider read. `agent` and `display_only`
	// don't prove what the processor charged.
	//
	// Any of "processor", "agent", "page", "none", "display_only".
	AmountAuthority AgentcardCheckoutAuthorizationAmountAuthority `json:"amount_authority"`
	// Whether the processor charged the approved amount. Absent when there was no
	// charge to compare, including tokenization checkouts.
	AmountVerified bool   `json:"amount_verified"`
	ApprovalURL    string `json:"approval_url" format:"uri"`
	// Browser session that submitted the checkout.
	BrowserID string `json:"browser_id"`
	// Amount the processor reported collecting. Absent when the provider didn't
	// observe a charge.
	ChargedAmountCents int64 `json:"charged_amount_cents"`
	// Currency of `charged_amount_cents`. Absent when the provider didn't observe a
	// charge.
	ChargedCurrency string `json:"charged_currency"`
	// What the processor collected. `none` means the checkout produced a token or
	// payment method that the merchant charges later. Absent when the provider
	// reported nothing, which is common for tokenization checkouts; use item events
	// and the merchant's order record instead.
	//
	// Any of "captured", "authorized", "none".
	ChargedKind     AgentcardCheckoutAuthorizationChargedKind `json:"charged_kind"`
	ExpectedCents   int64                                     `json:"expected_cents"`
	ExpiresAt       time.Time                                 `json:"expires_at" format:"date-time"`
	PspErrorCode    string                                    `json:"psp_error_code"`
	Reason          string                                    `json:"reason"`
	ReplayAttempted bool                                      `json:"replay_attempted"`
	// Whether the processor response was delivered to the browser.
	ReplayDelivered bool `json:"replay_delivered"`
	// HTTP status of the replayed processor response.
	ReplayStatus int64 `json:"replay_status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		AmountCents        respjson.Field
		CreatedAt          respjson.Field
		Currency           respjson.Field
		Merchant           respjson.Field
		Psp                respjson.Field
		Status             respjson.Field
		ActualCents        respjson.Field
		Amount             respjson.Field
		AmountAuthority    respjson.Field
		AmountVerified     respjson.Field
		ApprovalURL        respjson.Field
		BrowserID          respjson.Field
		ChargedAmountCents respjson.Field
		ChargedCurrency    respjson.Field
		ChargedKind        respjson.Field
		ExpectedCents      respjson.Field
		ExpiresAt          respjson.Field
		PspErrorCode       respjson.Field
		Reason             respjson.Field
		ReplayAttempted    respjson.Field
		ReplayDelivered    respjson.Field
		ReplayStatus       respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentcardCheckoutAuthorization) RawJSON() string { return r.JSON.raw }
func (r *AgentcardCheckoutAuthorization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentcardCheckoutAuthorizationStatus string

const (
	AgentcardCheckoutAuthorizationStatusAwaitingApproval AgentcardCheckoutAuthorizationStatus = "awaiting_approval"
	AgentcardCheckoutAuthorizationStatusApproved         AgentcardCheckoutAuthorizationStatus = "approved"
	AgentcardCheckoutAuthorizationStatusDeclined         AgentcardCheckoutAuthorizationStatus = "declined"
	AgentcardCheckoutAuthorizationStatusExpired          AgentcardCheckoutAuthorizationStatus = "expired"
)

// Source of the approved amount. `processor` is read from the processor request or
// payment; `agent` is the item's declared amount; `page` is the checkout page
// total; `none` means no amount was named. `display_only` appears only on
// authorizations recovered without a provider read. `agent` and `display_only`
// don't prove what the processor charged.
type AgentcardCheckoutAuthorizationAmountAuthority string

const (
	AgentcardCheckoutAuthorizationAmountAuthorityProcessor   AgentcardCheckoutAuthorizationAmountAuthority = "processor"
	AgentcardCheckoutAuthorizationAmountAuthorityAgent       AgentcardCheckoutAuthorizationAmountAuthority = "agent"
	AgentcardCheckoutAuthorizationAmountAuthorityPage        AgentcardCheckoutAuthorizationAmountAuthority = "page"
	AgentcardCheckoutAuthorizationAmountAuthorityNone        AgentcardCheckoutAuthorizationAmountAuthority = "none"
	AgentcardCheckoutAuthorizationAmountAuthorityDisplayOnly AgentcardCheckoutAuthorizationAmountAuthority = "display_only"
)

// What the processor collected. `none` means the checkout produced a token or
// payment method that the merchant charges later. Absent when the provider
// reported nothing, which is common for tokenization checkouts; use item events
// and the merchant's order record instead.
type AgentcardCheckoutAuthorizationChargedKind string

const (
	AgentcardCheckoutAuthorizationChargedKindCaptured   AgentcardCheckoutAuthorizationChargedKind = "captured"
	AgentcardCheckoutAuthorizationChargedKindAuthorized AgentcardCheckoutAuthorizationChargedKind = "authorized"
	AgentcardCheckoutAuthorizationChargedKindNone       AgentcardCheckoutAuthorizationChargedKind = "none"
)

// One-use processor-bound checkout preparation. Keep the approval page open
// through device handoff, including Adyen encryption. The amount is declared by
// the caller and does not constrain the merchant's eventual charge. Adyen device
// approval and browser Authorised responses are not capture or fulfillment
// evidence.
type AgentcardCheckoutPreparation struct {
	BrowserID string    `json:"browser_id" api:"required"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Any of "production", "sandbox", "shared".
	Environment    AgentcardCheckoutPreparationEnvironment `json:"environment" api:"required"`
	MerchantOrigin string                                  `json:"merchant_origin" api:"required"`
	// Any of "square", "braintree", "worldpay", "bambora", "mercado_pago", "adyen".
	Psp AgentcardPreparedProcessor `json:"psp" api:"required"`
	// Preparation consumed means egress claimed the preparation and it cannot be
	// reused. It does not mean the attempt settled. Use the enclosing item's status as
	// the lifecycle indicator; item consumed means the attempt settled, not that an
	// order or charge succeeded.
	//
	// Any of "creating", "awaiting_approval", "ready", "consumed", "cancelled",
	// "expired", "unknown".
	Status      AgentcardCheckoutPreparationStatus `json:"status" api:"required"`
	ID          string                             `json:"id"`
	ApprovalURL string                             `json:"approval_url" format:"uri"`
	// When ready, the absolute deadline to submit the first native request; no later
	// than provider readiness expiry or 30 seconds after Kernel first observes
	// readiness. Polling never extends this deadline.
	ExpiresAt time.Time `json:"expires_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BrowserID      respjson.Field
		CreatedAt      respjson.Field
		Environment    respjson.Field
		MerchantOrigin respjson.Field
		Psp            respjson.Field
		Status         respjson.Field
		ID             respjson.Field
		ApprovalURL    respjson.Field
		ExpiresAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentcardCheckoutPreparation) RawJSON() string { return r.JSON.raw }
func (r *AgentcardCheckoutPreparation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentcardCheckoutPreparationEnvironment string

const (
	AgentcardCheckoutPreparationEnvironmentProduction AgentcardCheckoutPreparationEnvironment = "production"
	AgentcardCheckoutPreparationEnvironmentSandbox    AgentcardCheckoutPreparationEnvironment = "sandbox"
	AgentcardCheckoutPreparationEnvironmentShared     AgentcardCheckoutPreparationEnvironment = "shared"
)

// Preparation consumed means egress claimed the preparation and it cannot be
// reused. It does not mean the attempt settled. Use the enclosing item's status as
// the lifecycle indicator; item consumed means the attempt settled, not that an
// order or charge succeeded.
type AgentcardCheckoutPreparationStatus string

const (
	AgentcardCheckoutPreparationStatusCreating         AgentcardCheckoutPreparationStatus = "creating"
	AgentcardCheckoutPreparationStatusAwaitingApproval AgentcardCheckoutPreparationStatus = "awaiting_approval"
	AgentcardCheckoutPreparationStatusReady            AgentcardCheckoutPreparationStatus = "ready"
	AgentcardCheckoutPreparationStatusConsumed         AgentcardCheckoutPreparationStatus = "consumed"
	AgentcardCheckoutPreparationStatusCancelled        AgentcardCheckoutPreparationStatus = "cancelled"
	AgentcardCheckoutPreparationStatusExpired          AgentcardCheckoutPreparationStatus = "expired"
	AgentcardCheckoutPreparationStatusUnknown          AgentcardCheckoutPreparationStatus = "unknown"
)

type AgentcardPreparedProcessor string

const (
	AgentcardPreparedProcessorSquare      AgentcardPreparedProcessor = "square"
	AgentcardPreparedProcessorBraintree   AgentcardPreparedProcessor = "braintree"
	AgentcardPreparedProcessorWorldpay    AgentcardPreparedProcessor = "worldpay"
	AgentcardPreparedProcessorBambora     AgentcardPreparedProcessor = "bambora"
	AgentcardPreparedProcessorMercadoPago AgentcardPreparedProcessor = "mercado_pago"
	AgentcardPreparedProcessorAdyen       AgentcardPreparedProcessor = "adyen"
)

// Let a browser attached to the item's vault sign in with a stored passkey. Only
// invoke when the item advertises `arm_passkey`. Returns immediately; there is no
// time limit. While armed, when a page in that browser whose origin matches the
// passkey's relying party asks for a passkey (`navigator.credentials.get`,
// including autofill requests made at page load), Kernel answers with this
// passkey. The private key never enters the browser: Kernel signs on its servers,
// using the origin Chrome reports for the requesting frame. Arming a passkey for a
// relying party replaces any passkey armed earlier in the browser for the same
// relying party. The arm lasts until `disarm_passkey`, the browser ends, the vault
// is detached, or the item or field is deleted. Drive the sign-in with your own
// browser tools and inspect the page to confirm it. A page opened in a new tab or
// window can run its first scripts before Kernel's handler attaches; if such a
// page asks for a passkey as soon as it loads, reload it. While armed, any script
// running on the relying party's pages can obtain a sign-in without user
// interaction, as with a password manager that fills automatically; disarm when
// the task is done. Passkeys report a signature counter of 0 and backup flags, as
// synced passkeys do.
//
// The properties BrowserID, Type are required.
type ArmPasskeyVaultItemOperationRequestParam struct {
	// Browser session ID, not a reusable browser name.
	BrowserID string `json:"browser_id" api:"required"`
	// Any of "arm_passkey".
	Type ArmPasskeyVaultItemOperationRequestType `json:"type,omitzero" api:"required"`
	// Passkey field to arm. Required when more than one passkey field holds a passkey.
	Field param.Opt[string] `json:"field,omitzero"`
	paramObj
}

func (r ArmPasskeyVaultItemOperationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow ArmPasskeyVaultItemOperationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ArmPasskeyVaultItemOperationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ArmPasskeyVaultItemOperationRequestType string

const (
	ArmPasskeyVaultItemOperationRequestTypeArmPasskey ArmPasskeyVaultItemOperationRequestType = "arm_passkey"
)

// Authorize a Link, Kernel, VGS or Shop Pay card using its existing purchase
// specification. Use only after explicit user approval and when the item
// advertises authorize; follow the advertised operation's description. For a Link
// or Shop Pay card, pass browser_id and page_url together while the browser is on
// the final checkout page: Kernel confirms that checkout is open, sends it to the
// provider as the merchant, and limits fill to that checkout's origin in any
// browser with this vault attached. For Link it also chooses how the credential is
// delivered. Omitting both issues a virtual card that fills any page on the
// merchant origin. Once approval has been requested, browser_id and page_url are
// ignored and authorize only re-checks the request. Browser and checkout
// inspection errors occur before any provider request and can be retried once the
// browser is on the checkout page. Kernel and VGS cards require browser_id on
// initial authorization and do not accept page_url: browser_id names the browser
// that will pay, which must have this vault attached. Authorize does not need
// card-form fields or selectors. For Kernel cards whose cardholder enters a fresh
// CVC on an encrypting card form, and for VGS cards whose browser egress chains
// through its proxy, Kernel tries to route that browser through the card vault's
// proxy as soon as the card is ready, so when possible authorize and retrieve the
// card until fill is advertised before opening the payment step, or
// reload/re-enter the payment step once fill is advertised if it was already open.
// Other cards, non-chaining VGS browsers, and any card whose early routing fails
// are routed at their first fill.
//
// The property Type is required.
type AuthorizeVaultItemOperationRequestParam struct {
	// Any of "authorize".
	Type AuthorizeVaultItemOperationRequestType `json:"type,omitzero" api:"required"`
	// Browser session ID, not a reusable browser name. The browser must have this
	// vault attached.
	BrowserID param.Opt[string] `json:"browser_id,omitzero"`
	// Exact current top-level URL of the final checkout page open in browser_id.
	PageURL param.Opt[string] `json:"page_url,omitzero" format:"uri"`
	paramObj
}

func (r AuthorizeVaultItemOperationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow AuthorizeVaultItemOperationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AuthorizeVaultItemOperationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AuthorizeVaultItemOperationRequestType string

const (
	AuthorizeVaultItemOperationRequestTypeAuthorize AuthorizeVaultItemOperationRequestType = "authorize"
)

// CardVaultItemSpecUnion contains all possible properties and values from
// [CardVaultItemSpecLink], [CardVaultItemSpecAgentcard],
// [KernelCardVaultItemSpec], [ShopPayCardVaultItemSpec], [VgsCardVaultItemSpec].
//
// Use the [CardVaultItemSpecUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type CardVaultItemSpecUnion struct {
	Amount          int64  `json:"amount"`
	Context         string `json:"context"`
	Currency        string `json:"currency"`
	MerchantName    string `json:"merchant_name"`
	MerchantURL     string `json:"merchant_url"`
	PaymentMethodID string `json:"payment_method_id"`
	// Any of "link", "agentcard", "kernel", "shop_pay", "vgs".
	Provider string `json:"provider"`
	Wallet   string `json:"wallet"`
	// This field is a union of [[]CardVaultItemSpecLinkLineItem],
	// [[]CardVaultItemSpecAgentcardLineItem], [[]ShopPayCardVaultItemSpecLineItem]
	LineItems CardVaultItemSpecUnionLineItems `json:"line_items"`
	// This field is from variant [CardVaultItemSpecLink].
	Metadata map[string]string `json:"metadata"`
	// This field is from variant [CardVaultItemSpecLink].
	Recurring CardVaultItemSpecLinkRecurring `json:"recurring"`
	// This field is a union of [[]CardVaultItemSpecLinkTotal],
	// [[]ShopPayCardVaultItemSpecTotal]
	Totals CardVaultItemSpecUnionTotals `json:"totals"`
	// This field is from variant [CardVaultItemSpecAgentcard].
	Merchant string `json:"merchant"`
	// This field is from variant [CardVaultItemSpecAgentcard].
	CardID string `json:"card_id"`
	// This field is from variant [CardVaultItemSpecAgentcard].
	CheckoutOrigin string `json:"checkout_origin"`
	// This field is from variant [CardVaultItemSpecAgentcard].
	Discount int64 `json:"discount"`
	// This field is from variant [CardVaultItemSpecAgentcard].
	Shipping int64 `json:"shipping"`
	// This field is from variant [CardVaultItemSpecAgentcard].
	Subtotal int64 `json:"subtotal"`
	// This field is from variant [CardVaultItemSpecAgentcard].
	Tax int64 `json:"tax"`
	// This field is from variant [KernelCardVaultItemSpec].
	ExpiresAt time.Time `json:"expires_at"`
	// This field is from variant [KernelCardVaultItemSpec].
	MerchantCategory string `json:"merchant_category"`
	// This field is from variant [KernelCardVaultItemSpec].
	MerchantCategoryCode string `json:"merchant_category_code"`
	MerchantCountry      string `json:"merchant_country"`
	// This field is from variant [KernelCardVaultItemSpec].
	SingleUseCard KernelSingleUseCard `json:"single_use_card"`
	// This field is from variant [VgsCardVaultItemSpec].
	Card VgsCardInput `json:"card"`
	// This field is from variant [VgsCardVaultItemSpec].
	CardMode VgsCardVaultItemSpecCardMode `json:"card_mode"`
	JSON     struct {
		Amount               respjson.Field
		Context              respjson.Field
		Currency             respjson.Field
		MerchantName         respjson.Field
		MerchantURL          respjson.Field
		PaymentMethodID      respjson.Field
		Provider             respjson.Field
		Wallet               respjson.Field
		LineItems            respjson.Field
		Metadata             respjson.Field
		Recurring            respjson.Field
		Totals               respjson.Field
		Merchant             respjson.Field
		CardID               respjson.Field
		CheckoutOrigin       respjson.Field
		Discount             respjson.Field
		Shipping             respjson.Field
		Subtotal             respjson.Field
		Tax                  respjson.Field
		ExpiresAt            respjson.Field
		MerchantCategory     respjson.Field
		MerchantCategoryCode respjson.Field
		MerchantCountry      respjson.Field
		SingleUseCard        respjson.Field
		Card                 respjson.Field
		CardMode             respjson.Field
		raw                  string
	} `json:"-"`
}

// anyCardVaultItemSpec is implemented by each variant of [CardVaultItemSpecUnion]
// to add type safety for the return type of [CardVaultItemSpecUnion.AsAny]
type anyCardVaultItemSpec interface {
	implCardVaultItemSpecUnion()
}

func (CardVaultItemSpecLink) implCardVaultItemSpecUnion()      {}
func (CardVaultItemSpecAgentcard) implCardVaultItemSpecUnion() {}
func (KernelCardVaultItemSpec) implCardVaultItemSpecUnion()    {}
func (ShopPayCardVaultItemSpec) implCardVaultItemSpecUnion()   {}
func (VgsCardVaultItemSpec) implCardVaultItemSpecUnion()       {}

// Use the following switch statement to find the correct variant
//
//	switch variant := CardVaultItemSpecUnion.AsAny().(type) {
//	case kernel.CardVaultItemSpecLink:
//	case kernel.CardVaultItemSpecAgentcard:
//	case kernel.KernelCardVaultItemSpec:
//	case kernel.ShopPayCardVaultItemSpec:
//	case kernel.VgsCardVaultItemSpec:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u CardVaultItemSpecUnion) AsAny() anyCardVaultItemSpec {
	switch u.Provider {
	case "link":
		return u.AsLink()
	case "agentcard":
		return u.AsAgentcard()
	case "kernel":
		return u.AsKernel()
	case "shop_pay":
		return u.AsShopPay()
	case "vgs":
		return u.AsVgs()
	}
	return nil
}

func (u CardVaultItemSpecUnion) AsLink() (v CardVaultItemSpecLink) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CardVaultItemSpecUnion) AsAgentcard() (v CardVaultItemSpecAgentcard) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CardVaultItemSpecUnion) AsKernel() (v KernelCardVaultItemSpec) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CardVaultItemSpecUnion) AsShopPay() (v ShopPayCardVaultItemSpec) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CardVaultItemSpecUnion) AsVgs() (v VgsCardVaultItemSpec) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u CardVaultItemSpecUnion) RawJSON() string { return u.JSON.raw }

func (r *CardVaultItemSpecUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CardVaultItemSpecUnionLineItems is an implicit subunion of
// [CardVaultItemSpecUnion]. CardVaultItemSpecUnionLineItems provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [CardVaultItemSpecUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfCardVaultItemSpecLinkLineItems
// OfCardVaultItemSpecAgentcardLineItems OfShopPayCardVaultItemSpecLineItems]
type CardVaultItemSpecUnionLineItems struct {
	// This field will be present if the value is a [[]CardVaultItemSpecLinkLineItem]
	// instead of an object.
	OfCardVaultItemSpecLinkLineItems []CardVaultItemSpecLinkLineItem `json:",inline"`
	// This field will be present if the value is a
	// [[]CardVaultItemSpecAgentcardLineItem] instead of an object.
	OfCardVaultItemSpecAgentcardLineItems []CardVaultItemSpecAgentcardLineItem `json:",inline"`
	// This field will be present if the value is a
	// [[]ShopPayCardVaultItemSpecLineItem] instead of an object.
	OfShopPayCardVaultItemSpecLineItems []ShopPayCardVaultItemSpecLineItem `json:",inline"`
	JSON                                struct {
		OfCardVaultItemSpecLinkLineItems      respjson.Field
		OfCardVaultItemSpecAgentcardLineItems respjson.Field
		OfShopPayCardVaultItemSpecLineItems   respjson.Field
		raw                                   string
	} `json:"-"`
}

func (r *CardVaultItemSpecUnionLineItems) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CardVaultItemSpecUnionTotals is an implicit subunion of
// [CardVaultItemSpecUnion]. CardVaultItemSpecUnionTotals provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [CardVaultItemSpecUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfCardVaultItemSpecLinkTotals OfShopPayCardVaultItemSpecTotals]
type CardVaultItemSpecUnionTotals struct {
	// This field will be present if the value is a [[]CardVaultItemSpecLinkTotal]
	// instead of an object.
	OfCardVaultItemSpecLinkTotals []CardVaultItemSpecLinkTotal `json:",inline"`
	// This field will be present if the value is a [[]ShopPayCardVaultItemSpecTotal]
	// instead of an object.
	OfShopPayCardVaultItemSpecTotals []ShopPayCardVaultItemSpecTotal `json:",inline"`
	JSON                             struct {
		OfCardVaultItemSpecLinkTotals    respjson.Field
		OfShopPayCardVaultItemSpecTotals respjson.Field
		raw                              string
	} `json:"-"`
}

func (r *CardVaultItemSpecUnionTotals) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this CardVaultItemSpecUnion to a CardVaultItemSpecUnionParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// CardVaultItemSpecUnionParam.Overrides()
func (r CardVaultItemSpecUnion) ToParam() CardVaultItemSpecUnionParam {
	return param.Override[CardVaultItemSpecUnionParam](json.RawMessage(r.RawJSON()))
}

// Live Link card request. Test-mode card creation is not supported. The spec can
// be changed with PATCH until the card is authorized at a checkout. Authorize it
// with the browser at final checkout: Kernel inspects the checkout through WebMCP
// and internally chooses a merchant-bound Link Pay Token when supported or a
// virtual card otherwise. Callers do not choose how the credential is delivered;
// after authorize, state.credential_type reports it.
type CardVaultItemSpecLink struct {
	// Integer amount in minor currency units, at most 50000. With recurring, the
	// spending limit per period, not a lifetime total.
	Amount       int64  `json:"amount" api:"required"`
	Context      string `json:"context" api:"required"`
	Currency     string `json:"currency" api:"required"`
	MerchantName string `json:"merchant_name" api:"required"`
	MerchantURL  string `json:"merchant_url" api:"required" format:"uri"`
	// Payment-method ID returned by the referenced wallet's payment-method listing.
	// The provider decides whether the selected funding method can satisfy the card
	// request.
	PaymentMethodID string        `json:"payment_method_id" api:"required"`
	Provider        constant.Link `json:"provider" default:"link"`
	// Connected Link wallet item key.
	Wallet    string                          `json:"wallet" api:"required"`
	LineItems []CardVaultItemSpecLinkLineItem `json:"line_items"`
	Metadata  map[string]string               `json:"metadata"`
	// Recurring terms for a subscription or other repeated purchase. The amount
	// becomes the spending limit for each period of interval_count intervals, for
	// example every 2 weeks. The merchant schedules charges. The card stays ready
	// after each charge until it expires or is deleted; do not create a new card each
	// period. Deleting the card, its wallet or its vault first cancels the credential
	// with Link, so later charges decline; if Link cannot be reached, deletion returns
	// 409 provider_revocation_pending and should be retried. Deletion does not cancel
	// the subscription with the merchant. Recurring terms cannot be changed once the
	// card is authorized.
	Recurring CardVaultItemSpecLinkRecurring `json:"recurring"`
	Totals    []CardVaultItemSpecLinkTotal   `json:"totals"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount          respjson.Field
		Context         respjson.Field
		Currency        respjson.Field
		MerchantName    respjson.Field
		MerchantURL     respjson.Field
		PaymentMethodID respjson.Field
		Provider        respjson.Field
		Wallet          respjson.Field
		LineItems       respjson.Field
		Metadata        respjson.Field
		Recurring       respjson.Field
		Totals          respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CardVaultItemSpecLink) RawJSON() string { return r.JSON.raw }
func (r *CardVaultItemSpecLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CardVaultItemSpecLinkLineItem struct {
	Name        string                               `json:"name" api:"required"`
	Description string                               `json:"description"`
	ImageURL    string                               `json:"image_url"`
	ProductURL  string                               `json:"product_url"`
	Quantity    int64                                `json:"quantity"`
	SKU         string                               `json:"sku"`
	Totals      []CardVaultItemSpecLinkLineItemTotal `json:"totals"`
	// Unit amount in minor currency units.
	UnitAmount int64  `json:"unit_amount"`
	URL        string `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Description respjson.Field
		ImageURL    respjson.Field
		ProductURL  respjson.Field
		Quantity    respjson.Field
		SKU         respjson.Field
		Totals      respjson.Field
		UnitAmount  respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CardVaultItemSpecLinkLineItem) RawJSON() string { return r.JSON.raw }
func (r *CardVaultItemSpecLinkLineItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CardVaultItemSpecLinkLineItemTotal struct {
	// Total amount in minor currency units.
	Amount      int64  `json:"amount" api:"required"`
	DisplayText string `json:"display_text" api:"required"`
	Type        string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		DisplayText respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CardVaultItemSpecLinkLineItemTotal) RawJSON() string { return r.JSON.raw }
func (r *CardVaultItemSpecLinkLineItemTotal) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Recurring terms for a subscription or other repeated purchase. The amount
// becomes the spending limit for each period of interval_count intervals, for
// example every 2 weeks. The merchant schedules charges. The card stays ready
// after each charge until it expires or is deleted; do not create a new card each
// period. Deleting the card, its wallet or its vault first cancels the credential
// with Link, so later charges decline; if Link cannot be reached, deletion returns
// 409 provider_revocation_pending and should be retried. Deletion does not cancel
// the subscription with the merchant. Recurring terms cannot be changed once the
// card is authorized.
type CardVaultItemSpecLinkRecurring struct {
	// Any of "day", "week", "month", "year".
	Interval string `json:"interval" api:"required"`
	// Number of intervals per period. Link defaults it to 1.
	IntervalCount int64 `json:"interval_count"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Interval      respjson.Field
		IntervalCount respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CardVaultItemSpecLinkRecurring) RawJSON() string { return r.JSON.raw }
func (r *CardVaultItemSpecLinkRecurring) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CardVaultItemSpecLinkTotal struct {
	// Total amount in minor currency units.
	Amount      int64  `json:"amount" api:"required"`
	DisplayText string `json:"display_text" api:"required"`
	Type        string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		DisplayText respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CardVaultItemSpecLinkTotal) RawJSON() string { return r.JSON.raw }
func (r *CardVaultItemSpecLinkTotal) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AgentCard reusable live payment card. Test-mode card creation is not supported.
// Each checkout creates an authorization for spec.merchant / spec.amount that the
// cardholder approves, unless AgentCard runs it under one of the cardholder's
// autopilot rules. The card stays ready after each authorization.
type CardVaultItemSpecAgentcard struct {
	// Integer amount in minor currency units.
	Amount   int64  `json:"amount" api:"required"`
	Currency string `json:"currency" api:"required"`
	// Merchant name shown on the cardholder's approval screen.
	Merchant string             `json:"merchant" api:"required"`
	Provider constant.Agentcard `json:"provider" default:"agentcard"`
	// Wallet item key used to authorize checkouts.
	Wallet string `json:"wallet" api:"required"`
	// Opaque card ID returned by AgentCard for a card in the connected wallet. Pass it
	// through unchanged without assuming a prefix or format. Omitted, the cardholder
	// picks on the approval screen.
	CardID string `json:"card_id"`
	// Origin of the top-level checkout page, such as https://shop.example.com: https,
	// a lowercase host, a port only when it is not 443, and no path. http is accepted
	// only for localhost test pages. Checkouts without a preparation send it to
	// AgentCard, which uses it to match the cardholder's autopilot rules; prepared
	// checkouts send the preparation's merchant_origin instead. Kernel sends the
	// declared value and does not compare it with the page the browser has open.
	// Omitted, those checkouts ask the cardholder to approve. Card updates replace the
	// whole spec, so an update that omits it removes it.
	CheckoutOrigin string `json:"checkout_origin"`
	// Discount as a positive number of minor currency units; 500 takes 5.00 off.
	// Requires line_items.
	Discount int64 `json:"discount"`
	// What the next checkout buys, listed on the cardholder's approval screen above
	// the total. Display only: the cardholder approves amount, or the amount the
	// processor charges, and a line total that disagrees with it changes nothing they
	// pay. Amounts are in minor units of currency. Sent only for checkouts without a
	// preparation; omitted, the approval screen shows the merchant and amount alone.
	// Card updates replace the whole spec, so set the cart again for each checkout.
	LineItems []CardVaultItemSpecAgentcardLineItem `json:"line_items"`
	// Shipping charge in minor currency units. Requires line_items.
	Shipping int64 `json:"shipping"`
	// Cart subtotal in minor currency units. Requires line_items.
	Subtotal int64 `json:"subtotal"`
	// Tax in minor currency units. Requires line_items.
	Tax int64 `json:"tax"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount         respjson.Field
		Currency       respjson.Field
		Merchant       respjson.Field
		Provider       respjson.Field
		Wallet         respjson.Field
		CardID         respjson.Field
		CheckoutOrigin respjson.Field
		Discount       respjson.Field
		LineItems      respjson.Field
		Shipping       respjson.Field
		Subtotal       respjson.Field
		Tax            respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CardVaultItemSpecAgentcard) RawJSON() string { return r.JSON.raw }
func (r *CardVaultItemSpecAgentcard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One product on the AgentCard approval screen.
type CardVaultItemSpecAgentcardLineItem struct {
	Quantity int64 `json:"quantity" api:"required"`
	// The product's name as the store shows it.
	Title string `json:"title" api:"required"`
	// The line's total in minor currency units. Shown instead of unit_amount times
	// quantity when both are set; a line with neither shows without a price.
	Amount int64 `json:"amount"`
	// Shown beside the title.
	Brand string `json:"brand"`
	// https URL of the product's picture. AgentCard shows pictures only from the image
	// hosts it allows and shows the line without one otherwise.
	ImageURL string `json:"image_url" format:"uri"`
	// The options the shopper chose, such as "Size S · Pink".
	Options string `json:"options"`
	// Price of one, in minor currency units. The line shows unit_amount times
	// quantity.
	UnitAmount int64 `json:"unit_amount"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Quantity    respjson.Field
		Title       respjson.Field
		Amount      respjson.Field
		Brand       respjson.Field
		ImageURL    respjson.Field
		Options     respjson.Field
		UnitAmount  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CardVaultItemSpecAgentcardLineItem) RawJSON() string { return r.JSON.raw }
func (r *CardVaultItemSpecAgentcardLineItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type CardVaultItemSpecUnionParam struct {
	OfLink      *CardVaultItemSpecLinkParam      `json:",omitzero,inline"`
	OfAgentcard *CardVaultItemSpecAgentcardParam `json:",omitzero,inline"`
	OfKernel    *KernelCardVaultItemSpecParam    `json:",omitzero,inline"`
	OfShopPay   *ShopPayCardVaultItemSpecParam   `json:",omitzero,inline"`
	OfVgs       *VgsCardVaultItemSpecParam       `json:",omitzero,inline"`
	paramUnion
}

func (u CardVaultItemSpecUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfLink,
		u.OfAgentcard,
		u.OfKernel,
		u.OfShopPay,
		u.OfVgs)
}
func (u *CardVaultItemSpecUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *CardVaultItemSpecUnionParam) asAny() any {
	if !param.IsOmitted(u.OfLink) {
		return u.OfLink
	} else if !param.IsOmitted(u.OfAgentcard) {
		return u.OfAgentcard
	} else if !param.IsOmitted(u.OfKernel) {
		return u.OfKernel
	} else if !param.IsOmitted(u.OfShopPay) {
		return u.OfShopPay
	} else if !param.IsOmitted(u.OfVgs) {
		return u.OfVgs
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetMetadata() map[string]string {
	if vt := u.OfLink; vt != nil {
		return vt.Metadata
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetRecurring() *CardVaultItemSpecLinkRecurringParam {
	if vt := u.OfLink; vt != nil {
		return &vt.Recurring
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetMerchant() *string {
	if vt := u.OfAgentcard; vt != nil {
		return &vt.Merchant
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetCardID() *string {
	if vt := u.OfAgentcard; vt != nil && vt.CardID.Valid() {
		return &vt.CardID.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetCheckoutOrigin() *string {
	if vt := u.OfAgentcard; vt != nil && vt.CheckoutOrigin.Valid() {
		return &vt.CheckoutOrigin.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetDiscount() *int64 {
	if vt := u.OfAgentcard; vt != nil && vt.Discount.Valid() {
		return &vt.Discount.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetShipping() *int64 {
	if vt := u.OfAgentcard; vt != nil && vt.Shipping.Valid() {
		return &vt.Shipping.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetSubtotal() *int64 {
	if vt := u.OfAgentcard; vt != nil && vt.Subtotal.Valid() {
		return &vt.Subtotal.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetTax() *int64 {
	if vt := u.OfAgentcard; vt != nil && vt.Tax.Valid() {
		return &vt.Tax.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetExpiresAt() *time.Time {
	if vt := u.OfKernel; vt != nil && vt.ExpiresAt.Valid() {
		return &vt.ExpiresAt.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetMerchantCategory() *string {
	if vt := u.OfKernel; vt != nil && vt.MerchantCategory.Valid() {
		return &vt.MerchantCategory.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetMerchantCategoryCode() *string {
	if vt := u.OfKernel; vt != nil && vt.MerchantCategoryCode.Valid() {
		return &vt.MerchantCategoryCode.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetSingleUseCard() *KernelSingleUseCardParam {
	if vt := u.OfKernel; vt != nil {
		return &vt.SingleUseCard
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetCard() *VgsCardInputParam {
	if vt := u.OfVgs; vt != nil {
		return &vt.Card
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetCardMode() *string {
	if vt := u.OfVgs; vt != nil {
		return (*string)(&vt.CardMode)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetAmount() *int64 {
	if vt := u.OfLink; vt != nil {
		return (*int64)(&vt.Amount)
	} else if vt := u.OfAgentcard; vt != nil {
		return (*int64)(&vt.Amount)
	} else if vt := u.OfKernel; vt != nil {
		return (*int64)(&vt.Amount)
	} else if vt := u.OfShopPay; vt != nil {
		return (*int64)(&vt.Amount)
	} else if vt := u.OfVgs; vt != nil {
		return (*int64)(&vt.Amount)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetContext() *string {
	if vt := u.OfLink; vt != nil {
		return (*string)(&vt.Context)
	} else if vt := u.OfShopPay; vt != nil {
		return (*string)(&vt.Context)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetCurrency() *string {
	if vt := u.OfLink; vt != nil {
		return (*string)(&vt.Currency)
	} else if vt := u.OfAgentcard; vt != nil {
		return (*string)(&vt.Currency)
	} else if vt := u.OfKernel; vt != nil {
		return (*string)(&vt.Currency)
	} else if vt := u.OfShopPay; vt != nil {
		return (*string)(&vt.Currency)
	} else if vt := u.OfVgs; vt != nil {
		return (*string)(&vt.Currency)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetMerchantName() *string {
	if vt := u.OfLink; vt != nil {
		return (*string)(&vt.MerchantName)
	} else if vt := u.OfKernel; vt != nil {
		return (*string)(&vt.MerchantName)
	} else if vt := u.OfShopPay; vt != nil {
		return (*string)(&vt.MerchantName)
	} else if vt := u.OfVgs; vt != nil {
		return (*string)(&vt.MerchantName)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetMerchantURL() *string {
	if vt := u.OfLink; vt != nil {
		return (*string)(&vt.MerchantURL)
	} else if vt := u.OfKernel; vt != nil {
		return (*string)(&vt.MerchantURL)
	} else if vt := u.OfShopPay; vt != nil {
		return (*string)(&vt.MerchantURL)
	} else if vt := u.OfVgs; vt != nil {
		return (*string)(&vt.MerchantURL)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetPaymentMethodID() *string {
	if vt := u.OfLink; vt != nil {
		return (*string)(&vt.PaymentMethodID)
	} else if vt := u.OfKernel; vt != nil && vt.PaymentMethodID.Valid() {
		return &vt.PaymentMethodID.Value
	} else if vt := u.OfShopPay; vt != nil && vt.PaymentMethodID.Valid() {
		return &vt.PaymentMethodID.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetProvider() *string {
	if vt := u.OfLink; vt != nil {
		return (*string)(&vt.Provider)
	} else if vt := u.OfAgentcard; vt != nil {
		return (*string)(&vt.Provider)
	} else if vt := u.OfKernel; vt != nil {
		return (*string)(&vt.Provider)
	} else if vt := u.OfShopPay; vt != nil {
		return (*string)(&vt.Provider)
	} else if vt := u.OfVgs; vt != nil {
		return (*string)(&vt.Provider)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetWallet() *string {
	if vt := u.OfLink; vt != nil {
		return (*string)(&vt.Wallet)
	} else if vt := u.OfAgentcard; vt != nil {
		return (*string)(&vt.Wallet)
	} else if vt := u.OfKernel; vt != nil {
		return (*string)(&vt.Wallet)
	} else if vt := u.OfShopPay; vt != nil {
		return (*string)(&vt.Wallet)
	} else if vt := u.OfVgs; vt != nil {
		return (*string)(&vt.Wallet)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CardVaultItemSpecUnionParam) GetMerchantCountry() *string {
	if vt := u.OfKernel; vt != nil && vt.MerchantCountry.Valid() {
		return &vt.MerchantCountry.Value
	} else if vt := u.OfShopPay; vt != nil && vt.MerchantCountry.Valid() {
		return &vt.MerchantCountry.Value
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u CardVaultItemSpecUnionParam) GetLineItems() (res cardVaultItemSpecUnionParamLineItems) {
	if vt := u.OfLink; vt != nil {
		res.any = &vt.LineItems
	} else if vt := u.OfAgentcard; vt != nil {
		res.any = &vt.LineItems
	} else if vt := u.OfShopPay; vt != nil {
		res.any = &vt.LineItems
	}
	return
}

// Can have the runtime types [_[]CardVaultItemSpecLinkLineItemParam],
// [_[]CardVaultItemSpecAgentcardLineItemParam],
// [\*[]ShopPayCardVaultItemSpecLineItemParam]
type cardVaultItemSpecUnionParamLineItems struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *[]kernel.CardVaultItemSpecLinkLineItemParam:
//	case *[]kernel.CardVaultItemSpecAgentcardLineItemParam:
//	case *[]kernel.ShopPayCardVaultItemSpecLineItemParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u cardVaultItemSpecUnionParamLineItems) AsAny() any { return u.any }

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u CardVaultItemSpecUnionParam) GetTotals() (res cardVaultItemSpecUnionParamTotals) {
	if vt := u.OfLink; vt != nil {
		res.any = &vt.Totals
	} else if vt := u.OfShopPay; vt != nil {
		res.any = &vt.Totals
	}
	return
}

// Can have the runtime types [_[]CardVaultItemSpecLinkTotalParam],
// [_[]ShopPayCardVaultItemSpecTotalParam]
type cardVaultItemSpecUnionParamTotals struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *[]kernel.CardVaultItemSpecLinkTotalParam:
//	case *[]kernel.ShopPayCardVaultItemSpecTotalParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u cardVaultItemSpecUnionParamTotals) AsAny() any { return u.any }

func init() {
	apijson.RegisterUnion[CardVaultItemSpecUnionParam](
		"provider",
		apijson.Discriminator[CardVaultItemSpecLinkParam]("link"),
		apijson.Discriminator[CardVaultItemSpecAgentcardParam]("agentcard"),
		apijson.Discriminator[KernelCardVaultItemSpecParam]("kernel"),
		apijson.Discriminator[ShopPayCardVaultItemSpecParam]("shop_pay"),
		apijson.Discriminator[VgsCardVaultItemSpecParam]("vgs"),
	)
}

// Live Link card request. Test-mode card creation is not supported. The spec can
// be changed with PATCH until the card is authorized at a checkout. Authorize it
// with the browser at final checkout: Kernel inspects the checkout through WebMCP
// and internally chooses a merchant-bound Link Pay Token when supported or a
// virtual card otherwise. Callers do not choose how the credential is delivered;
// after authorize, state.credential_type reports it.
//
// The properties Amount, Context, Currency, MerchantName, MerchantURL,
// PaymentMethodID, Provider, Wallet are required.
type CardVaultItemSpecLinkParam struct {
	// Integer amount in minor currency units, at most 50000. With recurring, the
	// spending limit per period, not a lifetime total.
	Amount       int64  `json:"amount" api:"required"`
	Context      string `json:"context" api:"required"`
	Currency     string `json:"currency" api:"required"`
	MerchantName string `json:"merchant_name" api:"required"`
	MerchantURL  string `json:"merchant_url" api:"required" format:"uri"`
	// Payment-method ID returned by the referenced wallet's payment-method listing.
	// The provider decides whether the selected funding method can satisfy the card
	// request.
	PaymentMethodID string `json:"payment_method_id" api:"required"`
	// Connected Link wallet item key.
	Wallet    string                               `json:"wallet" api:"required"`
	LineItems []CardVaultItemSpecLinkLineItemParam `json:"line_items,omitzero"`
	Metadata  map[string]string                    `json:"metadata,omitzero"`
	// Recurring terms for a subscription or other repeated purchase. The amount
	// becomes the spending limit for each period of interval_count intervals, for
	// example every 2 weeks. The merchant schedules charges. The card stays ready
	// after each charge until it expires or is deleted; do not create a new card each
	// period. Deleting the card, its wallet or its vault first cancels the credential
	// with Link, so later charges decline; if Link cannot be reached, deletion returns
	// 409 provider_revocation_pending and should be retried. Deletion does not cancel
	// the subscription with the merchant. Recurring terms cannot be changed once the
	// card is authorized.
	Recurring CardVaultItemSpecLinkRecurringParam `json:"recurring,omitzero"`
	Totals    []CardVaultItemSpecLinkTotalParam   `json:"totals,omitzero"`
	// This field can be elided, and will marshal its zero value as "link".
	Provider constant.Link `json:"provider" default:"link"`
	paramObj
}

func (r CardVaultItemSpecLinkParam) MarshalJSON() (data []byte, err error) {
	type shadow CardVaultItemSpecLinkParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CardVaultItemSpecLinkParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Name is required.
type CardVaultItemSpecLinkLineItemParam struct {
	Name        string            `json:"name" api:"required"`
	Description param.Opt[string] `json:"description,omitzero"`
	ImageURL    param.Opt[string] `json:"image_url,omitzero"`
	ProductURL  param.Opt[string] `json:"product_url,omitzero"`
	Quantity    param.Opt[int64]  `json:"quantity,omitzero"`
	SKU         param.Opt[string] `json:"sku,omitzero"`
	// Unit amount in minor currency units.
	UnitAmount param.Opt[int64]                          `json:"unit_amount,omitzero"`
	URL        param.Opt[string]                         `json:"url,omitzero"`
	Totals     []CardVaultItemSpecLinkLineItemTotalParam `json:"totals,omitzero"`
	paramObj
}

func (r CardVaultItemSpecLinkLineItemParam) MarshalJSON() (data []byte, err error) {
	type shadow CardVaultItemSpecLinkLineItemParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CardVaultItemSpecLinkLineItemParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Amount, DisplayText, Type are required.
type CardVaultItemSpecLinkLineItemTotalParam struct {
	// Total amount in minor currency units.
	Amount      int64  `json:"amount" api:"required"`
	DisplayText string `json:"display_text" api:"required"`
	Type        string `json:"type" api:"required"`
	paramObj
}

func (r CardVaultItemSpecLinkLineItemTotalParam) MarshalJSON() (data []byte, err error) {
	type shadow CardVaultItemSpecLinkLineItemTotalParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CardVaultItemSpecLinkLineItemTotalParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Recurring terms for a subscription or other repeated purchase. The amount
// becomes the spending limit for each period of interval_count intervals, for
// example every 2 weeks. The merchant schedules charges. The card stays ready
// after each charge until it expires or is deleted; do not create a new card each
// period. Deleting the card, its wallet or its vault first cancels the credential
// with Link, so later charges decline; if Link cannot be reached, deletion returns
// 409 provider_revocation_pending and should be retried. Deletion does not cancel
// the subscription with the merchant. Recurring terms cannot be changed once the
// card is authorized.
//
// The property Interval is required.
type CardVaultItemSpecLinkRecurringParam struct {
	// Any of "day", "week", "month", "year".
	Interval string `json:"interval,omitzero" api:"required"`
	// Number of intervals per period. Link defaults it to 1.
	IntervalCount param.Opt[int64] `json:"interval_count,omitzero"`
	paramObj
}

func (r CardVaultItemSpecLinkRecurringParam) MarshalJSON() (data []byte, err error) {
	type shadow CardVaultItemSpecLinkRecurringParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CardVaultItemSpecLinkRecurringParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[CardVaultItemSpecLinkRecurringParam](
		"interval", "day", "week", "month", "year",
	)
}

// The properties Amount, DisplayText, Type are required.
type CardVaultItemSpecLinkTotalParam struct {
	// Total amount in minor currency units.
	Amount      int64  `json:"amount" api:"required"`
	DisplayText string `json:"display_text" api:"required"`
	Type        string `json:"type" api:"required"`
	paramObj
}

func (r CardVaultItemSpecLinkTotalParam) MarshalJSON() (data []byte, err error) {
	type shadow CardVaultItemSpecLinkTotalParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CardVaultItemSpecLinkTotalParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AgentCard reusable live payment card. Test-mode card creation is not supported.
// Each checkout creates an authorization for spec.merchant / spec.amount that the
// cardholder approves, unless AgentCard runs it under one of the cardholder's
// autopilot rules. The card stays ready after each authorization.
//
// The properties Amount, Currency, Merchant, Provider, Wallet are required.
type CardVaultItemSpecAgentcardParam struct {
	// Integer amount in minor currency units.
	Amount   int64  `json:"amount" api:"required"`
	Currency string `json:"currency" api:"required"`
	// Merchant name shown on the cardholder's approval screen.
	Merchant string `json:"merchant" api:"required"`
	// Wallet item key used to authorize checkouts.
	Wallet string `json:"wallet" api:"required"`
	// Opaque card ID returned by AgentCard for a card in the connected wallet. Pass it
	// through unchanged without assuming a prefix or format. Omitted, the cardholder
	// picks on the approval screen.
	CardID param.Opt[string] `json:"card_id,omitzero"`
	// Origin of the top-level checkout page, such as https://shop.example.com: https,
	// a lowercase host, a port only when it is not 443, and no path. http is accepted
	// only for localhost test pages. Checkouts without a preparation send it to
	// AgentCard, which uses it to match the cardholder's autopilot rules; prepared
	// checkouts send the preparation's merchant_origin instead. Kernel sends the
	// declared value and does not compare it with the page the browser has open.
	// Omitted, those checkouts ask the cardholder to approve. Card updates replace the
	// whole spec, so an update that omits it removes it.
	CheckoutOrigin param.Opt[string] `json:"checkout_origin,omitzero"`
	// Discount as a positive number of minor currency units; 500 takes 5.00 off.
	// Requires line_items.
	Discount param.Opt[int64] `json:"discount,omitzero"`
	// Shipping charge in minor currency units. Requires line_items.
	Shipping param.Opt[int64] `json:"shipping,omitzero"`
	// Cart subtotal in minor currency units. Requires line_items.
	Subtotal param.Opt[int64] `json:"subtotal,omitzero"`
	// Tax in minor currency units. Requires line_items.
	Tax param.Opt[int64] `json:"tax,omitzero"`
	// What the next checkout buys, listed on the cardholder's approval screen above
	// the total. Display only: the cardholder approves amount, or the amount the
	// processor charges, and a line total that disagrees with it changes nothing they
	// pay. Amounts are in minor units of currency. Sent only for checkouts without a
	// preparation; omitted, the approval screen shows the merchant and amount alone.
	// Card updates replace the whole spec, so set the cart again for each checkout.
	LineItems []CardVaultItemSpecAgentcardLineItemParam `json:"line_items,omitzero"`
	// This field can be elided, and will marshal its zero value as "agentcard".
	Provider constant.Agentcard `json:"provider" default:"agentcard"`
	paramObj
}

func (r CardVaultItemSpecAgentcardParam) MarshalJSON() (data []byte, err error) {
	type shadow CardVaultItemSpecAgentcardParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CardVaultItemSpecAgentcardParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One product on the AgentCard approval screen.
//
// The properties Quantity, Title are required.
type CardVaultItemSpecAgentcardLineItemParam struct {
	Quantity int64 `json:"quantity" api:"required"`
	// The product's name as the store shows it.
	Title string `json:"title" api:"required"`
	// The line's total in minor currency units. Shown instead of unit_amount times
	// quantity when both are set; a line with neither shows without a price.
	Amount param.Opt[int64] `json:"amount,omitzero"`
	// Shown beside the title.
	Brand param.Opt[string] `json:"brand,omitzero"`
	// https URL of the product's picture. AgentCard shows pictures only from the image
	// hosts it allows and shows the line without one otherwise.
	ImageURL param.Opt[string] `json:"image_url,omitzero" format:"uri"`
	// The options the shopper chose, such as "Size S · Pink".
	Options param.Opt[string] `json:"options,omitzero"`
	// Price of one, in minor currency units. The line shows unit_amount times
	// quantity.
	UnitAmount param.Opt[int64] `json:"unit_amount,omitzero"`
	paramObj
}

func (r CardVaultItemSpecAgentcardLineItemParam) MarshalJSON() (data []byte, err error) {
	type shadow CardVaultItemSpecAgentcardLineItemParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CardVaultItemSpecAgentcardLineItemParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CardVaultItemStateUnion contains all possible properties and values from
// [CardVaultItemStateLink], [CardVaultItemStateAgentcard], [KernelCardState],
// [ShopPayCardState], [VgsCardState].
//
// Use the [CardVaultItemStateUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type CardVaultItemStateUnion struct {
	// Any of "link", "agentcard", "kernel", "shop_pay", "vgs".
	Provider string `json:"provider"`
	Status   string `json:"status"`
	// This field is from variant [CardVaultItemStateLink].
	CredentialType string   `json:"credential_type"`
	Domains        []string `json:"domains"`
	// This field is a union of [CardVaultItemStateLinkMasks],
	// [CardVaultItemStateAgentcardMasks], [KernelCardStateMasks],
	// [ShopPayCardStateMasks], [VgsCardStateMasks]
	Masks        CardVaultItemStateUnionMasks `json:"masks"`
	StatusReason string                       `json:"status_reason"`
	// This field is from variant [CardVaultItemStateAgentcard].
	Aliases VaultCardAliases `json:"aliases"`
	// This field is from variant [CardVaultItemStateAgentcard].
	Authorization AgentcardCheckoutAuthorization `json:"authorization"`
	// This field is from variant [CardVaultItemStateAgentcard].
	Preparation AgentcardCheckoutPreparation `json:"preparation"`
	// This field is from variant [KernelCardState].
	Source KernelCardStateSource `json:"source"`
	// This field is from variant [KernelCardState].
	FundingStatus KernelCardStateFundingStatus `json:"funding_status"`
	// This field is from variant [KernelCardState].
	PaymentMethodID string `json:"payment_method_id"`
	JSON            struct {
		Provider        respjson.Field
		Status          respjson.Field
		CredentialType  respjson.Field
		Domains         respjson.Field
		Masks           respjson.Field
		StatusReason    respjson.Field
		Aliases         respjson.Field
		Authorization   respjson.Field
		Preparation     respjson.Field
		Source          respjson.Field
		FundingStatus   respjson.Field
		PaymentMethodID respjson.Field
		raw             string
	} `json:"-"`
}

// anyCardVaultItemState is implemented by each variant of
// [CardVaultItemStateUnion] to add type safety for the return type of
// [CardVaultItemStateUnion.AsAny]
type anyCardVaultItemState interface {
	implCardVaultItemStateUnion()
}

func (CardVaultItemStateLink) implCardVaultItemStateUnion()      {}
func (CardVaultItemStateAgentcard) implCardVaultItemStateUnion() {}
func (KernelCardState) implCardVaultItemStateUnion()             {}
func (ShopPayCardState) implCardVaultItemStateUnion()            {}
func (VgsCardState) implCardVaultItemStateUnion()                {}

// Use the following switch statement to find the correct variant
//
//	switch variant := CardVaultItemStateUnion.AsAny().(type) {
//	case kernel.CardVaultItemStateLink:
//	case kernel.CardVaultItemStateAgentcard:
//	case kernel.KernelCardState:
//	case kernel.ShopPayCardState:
//	case kernel.VgsCardState:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u CardVaultItemStateUnion) AsAny() anyCardVaultItemState {
	switch u.Provider {
	case "link":
		return u.AsLink()
	case "agentcard":
		return u.AsAgentcard()
	case "kernel":
		return u.AsKernel()
	case "shop_pay":
		return u.AsShopPay()
	case "vgs":
		return u.AsVgs()
	}
	return nil
}

func (u CardVaultItemStateUnion) AsLink() (v CardVaultItemStateLink) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CardVaultItemStateUnion) AsAgentcard() (v CardVaultItemStateAgentcard) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CardVaultItemStateUnion) AsKernel() (v KernelCardState) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CardVaultItemStateUnion) AsShopPay() (v ShopPayCardState) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CardVaultItemStateUnion) AsVgs() (v VgsCardState) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u CardVaultItemStateUnion) RawJSON() string { return u.JSON.raw }

func (r *CardVaultItemStateUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CardVaultItemStateUnionMasks is an implicit subunion of
// [CardVaultItemStateUnion]. CardVaultItemStateUnionMasks provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [CardVaultItemStateUnion].
type CardVaultItemStateUnionMasks struct {
	Brand      string `json:"brand"`
	Last4      string `json:"last4"`
	TokenLast4 string `json:"token_last4"`
	JSON       struct {
		Brand      respjson.Field
		Last4      respjson.Field
		TokenLast4 respjson.Field
		raw        string
	} `json:"-"`
}

func (r *CardVaultItemStateUnionMasks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Issued Link cards retain encrypted card material for the fill operation. Link
// cards do not expose aliases or support egress substitution.
type CardVaultItemStateLink struct {
	Provider constant.Link `json:"provider" default:"link"`
	// recovery_required means an original provider operation has an unresolved outcome
	// and the card cannot be used. Reads keep observing a known provider request and
	// may clear the recovery. To continue, delete this card and create a new one;
	// deleting cancels the original request when its ID is known and keeps the
	// recovery evidence. The user may see an approval request for the original card
	// and should approve only the new one.
	//
	// Any of "requested", "pending_authorization", "ready", "consumed", "expired",
	// "declined", "recovery_required".
	Status string `json:"status" api:"required"`
	// The Link spend request's credential_type, set when authorize sends the request
	// to Link. Absent before authorize and after Link rejects the request; a ready
	// card without it fills like card. card is a Link virtual card; fill it with field
	// bindings. link_pay_token is a Link Pay Token that Kernel supplies through the
	// checkout's Link WebMCP tool; fill it without fields.
	//
	// Any of "card", "link_pay_token".
	CredentialType string                      `json:"credential_type"`
	Domains        []string                    `json:"domains"`
	Masks          CardVaultItemStateLinkMasks `json:"masks"`
	StatusReason   string                      `json:"status_reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider       respjson.Field
		Status         respjson.Field
		CredentialType respjson.Field
		Domains        respjson.Field
		Masks          respjson.Field
		StatusReason   respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CardVaultItemStateLink) RawJSON() string { return r.JSON.raw }
func (r *CardVaultItemStateLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CardVaultItemStateLinkMasks struct {
	Brand string `json:"brand"`
	Last4 string `json:"last4"`
	// Last four digits of the network token presented to the merchant.
	TokenLast4  string            `json:"token_last4"`
	ExtraFields map[string]string `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Brand       respjson.Field
		Last4       respjson.Field
		TokenLast4  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CardVaultItemStateLinkMasks) RawJSON() string { return r.JSON.raw }
func (r *CardVaultItemStateLinkMasks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CardVaultItemStateAgentcard struct {
	Provider constant.Agentcard `json:"provider" default:"agentcard"`
	// ready_to_submit is device readiness for at most 30 seconds. consumed means the
	// prepared attempt has settled, not that an order succeeded. stopped cannot be
	// reused. outcome_unknown requires merchant reconciliation and blocks new
	// requests. recovery_required means the original checkout outcome is unresolved.
	// Automatic reuse is blocked. Known authorization IDs must be reconciled through
	// provider observations or support. When no authorization ID was returned, an
	// explicitly confirmed item deletion may abandon the unresolved attempt so the
	// caller can create a replacement; deletion does not prove that the original
	// attempt failed. It does not mean declined or expired.
	//
	// Any of "requested", "ready", "preparing", "ready_to_submit", "pending_approval",
	// "consumed", "stopped", "outcome_unknown", "degraded", "recovery_required".
	Status  string           `json:"status" api:"required"`
	Aliases VaultCardAliases `json:"aliases"`
	// The in-flight or most recent checkout authorization. Present while a checkout is
	// pending approval and after it settles.
	Authorization AgentcardCheckoutAuthorization   `json:"authorization"`
	Masks         CardVaultItemStateAgentcardMasks `json:"masks"`
	// One-use processor-bound checkout preparation. Keep the approval page open
	// through device handoff, including Adyen encryption. The amount is declared by
	// the caller and does not constrain the merchant's eventual charge. Adyen device
	// approval and browser Authorised responses are not capture or fulfillment
	// evidence.
	Preparation  AgentcardCheckoutPreparation `json:"preparation"`
	StatusReason string                       `json:"status_reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider      respjson.Field
		Status        respjson.Field
		Aliases       respjson.Field
		Authorization respjson.Field
		Masks         respjson.Field
		Preparation   respjson.Field
		StatusReason  respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CardVaultItemStateAgentcard) RawJSON() string { return r.JSON.raw }
func (r *CardVaultItemStateAgentcard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CardVaultItemStateAgentcardMasks struct {
	Brand string `json:"brand"`
	Last4 string `json:"last4"`
	// Last four digits of the network token presented to the merchant.
	TokenLast4  string            `json:"token_last4"`
	ExtraFields map[string]string `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Brand       respjson.Field
		Last4       respjson.Field
		TokenLast4  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CardVaultItemStateAgentcardMasks) RawJSON() string { return r.JSON.raw }
func (r *CardVaultItemStateAgentcardMasks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Return the credential item with its collection action. Supported for ready and
// pending_collection credential items. Always render the same form from every
// form-supported field; passkey fields have no form input and are omitted. No
// caller-selected field subsets or form overrides are accepted. Reuse an active
// Kernel-hosted session or renew an expired session atomically. Customer-hosted
// forms use their own backend and ordinary item GET/PATCH. Opening the form does
// not clear values or change readiness or item version. To observe edits on a
// ready item, record its version and poll GET without wait until the version
// changes, then reconcile the returned state. Version changes may also come from
// PATCH; they do not identify a particular form submission. Customer-hosted apps
// use their own submission callback, including for unchanged forms. The wait
// parameter waits for readiness, not edits.
//
// The property Type is required.
type CollectVaultItemOperationRequestParam struct {
	// Any of "collect".
	Type CollectVaultItemOperationRequestType `json:"type,omitzero" api:"required"`
	paramObj
}

func (r CollectVaultItemOperationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow CollectVaultItemOperationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CollectVaultItemOperationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CollectVaultItemOperationRequestType string

const (
	CollectVaultItemOperationRequestTypeCollect CollectVaultItemOperationRequestType = "collect"
)

// Report a real merchant transaction outcome for an issued Kernel card or Shop Pay
// credential. Kernel alias cards record the outcome without contacting the issuer.
// Shop Pay accepts PURCHASE, AUTHORIZATION and CAPTURE. Never infer success from
// filling checkout or receiving a credential. Supply the observed status,
// transaction type, actual amount, currency and timestamp. Unknown outcomes
// require manual reconciliation, not retry. Each purchase accepts one report.
//
// The properties Amount, Currency, OccurredAt, Status, TransactionType, Type are
// required.
type ConfirmTransactionVaultItemOperationRequestParam struct {
	// Actual transaction amount in minor units, no greater than the approved limit.
	Amount int64 `json:"amount" api:"required"`
	// Must match the approved purchase currency (case-insensitive ISO 4217 code,
	// normalized to uppercase).
	Currency string `json:"currency" api:"required"`
	// Time the merchant outcome was observed.
	OccurredAt time.Time `json:"occurred_at" api:"required" format:"date-time"`
	// Any of "APPROVED", "DECLINED", "PENDING", "ERROR", "CANCELLED".
	Status ConfirmTransactionVaultItemOperationRequestStatus `json:"status,omitzero" api:"required"`
	// Any of "PURCHASE", "AUTHORIZATION", "CAPTURE", "REFUND", "REVERSAL",
	// "VERIFICATION", "CHARGEBACK", "FRAUD".
	TransactionType ConfirmTransactionVaultItemOperationRequestTransactionType `json:"transaction_type,omitzero" api:"required"`
	// Any of "confirm_transaction".
	Type ConfirmTransactionVaultItemOperationRequestType `json:"type,omitzero" api:"required"`
	// Why the purchase did not succeed, for any other outcome, such as 3ds_challenge,
	// captcha, login_required, timeout or site_error. payment_declined goes only with
	// DECLINED, which takes no other code. Shop Pay reports it to Shop Pay; Kernel
	// cards store it with the purchase without reporting it.
	FailureCode param.Opt[string] `json:"failure_code,omitzero"`
	// The merchant's order number, for an APPROVED outcome. Shop Pay reports it to
	// Shop Pay; Kernel cards store it with the purchase without reporting it.
	OrderID param.Opt[string] `json:"order_id,omitzero"`
	// The merchant's https order page, for an APPROVED outcome. Shop Pay reports it to
	// Shop Pay; Kernel cards store it with the purchase without reporting it.
	OrderURL param.Opt[string] `json:"order_url,omitzero" format:"uri"`
	paramObj
}

func (r ConfirmTransactionVaultItemOperationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow ConfirmTransactionVaultItemOperationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ConfirmTransactionVaultItemOperationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConfirmTransactionVaultItemOperationRequestStatus string

const (
	ConfirmTransactionVaultItemOperationRequestStatusApproved  ConfirmTransactionVaultItemOperationRequestStatus = "APPROVED"
	ConfirmTransactionVaultItemOperationRequestStatusDeclined  ConfirmTransactionVaultItemOperationRequestStatus = "DECLINED"
	ConfirmTransactionVaultItemOperationRequestStatusPending   ConfirmTransactionVaultItemOperationRequestStatus = "PENDING"
	ConfirmTransactionVaultItemOperationRequestStatusError     ConfirmTransactionVaultItemOperationRequestStatus = "ERROR"
	ConfirmTransactionVaultItemOperationRequestStatusCancelled ConfirmTransactionVaultItemOperationRequestStatus = "CANCELLED"
)

type ConfirmTransactionVaultItemOperationRequestTransactionType string

const (
	ConfirmTransactionVaultItemOperationRequestTransactionTypePurchase      ConfirmTransactionVaultItemOperationRequestTransactionType = "PURCHASE"
	ConfirmTransactionVaultItemOperationRequestTransactionTypeAuthorization ConfirmTransactionVaultItemOperationRequestTransactionType = "AUTHORIZATION"
	ConfirmTransactionVaultItemOperationRequestTransactionTypeCapture       ConfirmTransactionVaultItemOperationRequestTransactionType = "CAPTURE"
	ConfirmTransactionVaultItemOperationRequestTransactionTypeRefund        ConfirmTransactionVaultItemOperationRequestTransactionType = "REFUND"
	ConfirmTransactionVaultItemOperationRequestTransactionTypeReversal      ConfirmTransactionVaultItemOperationRequestTransactionType = "REVERSAL"
	ConfirmTransactionVaultItemOperationRequestTransactionTypeVerification  ConfirmTransactionVaultItemOperationRequestTransactionType = "VERIFICATION"
	ConfirmTransactionVaultItemOperationRequestTransactionTypeChargeback    ConfirmTransactionVaultItemOperationRequestTransactionType = "CHARGEBACK"
	ConfirmTransactionVaultItemOperationRequestTransactionTypeFraud         ConfirmTransactionVaultItemOperationRequestTransactionType = "FRAUD"
)

type ConfirmTransactionVaultItemOperationRequestType string

const (
	ConfirmTransactionVaultItemOperationRequestTypeConfirmTransaction ConfirmTransactionVaultItemOperationRequestType = "confirm_transaction"
)

type CredentialAccountVaultItem struct {
	ID                  string                                         `json:"id" api:"required"`
	AvailableExpansions []CredentialAccountVaultItemAvailableExpansion `json:"available_expansions" api:"required"`
	// Advertises 1pw_recover when Kernel can recover a failed account link. Recovery
	// is unavailable while authorization is pending or after the connection has
	// already been reset.
	AvailableOperations []CredentialAccountVaultItemAvailableOperation `json:"available_operations" api:"required"`
	CreatedAt           time.Time                                      `json:"created_at" api:"required" format:"date-time"`
	// Immutable item key assigned when the item is created.
	Key   string                            `json:"key" api:"required"`
	Spec  OnePasswordCredentialAccountSpec  `json:"spec" api:"required"`
	State OnePasswordCredentialAccountState `json:"state" api:"required"`
	// Any of "credential_account".
	Type      CredentialAccountVaultItemType `json:"type" api:"required"`
	UpdatedAt time.Time                      `json:"updated_at" api:"required" format:"date-time"`
	Action    OnePasswordOAuthAction         `json:"action"`
	ExpiresAt time.Time                      `json:"expires_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		AvailableExpansions respjson.Field
		AvailableOperations respjson.Field
		CreatedAt           respjson.Field
		Key                 respjson.Field
		Spec                respjson.Field
		State               respjson.Field
		Type                respjson.Field
		UpdatedAt           respjson.Field
		Action              respjson.Field
		ExpiresAt           respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialAccountVaultItem) RawJSON() string { return r.JSON.raw }
func (r *CredentialAccountVaultItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Live data that can currently be requested by passing its type to the item GET
// expand parameter.
type CredentialAccountVaultItemAvailableExpansion struct {
	Description string `json:"description" api:"required"`
	// Any of "payment_methods", "link_user_info", "link_shipping_addresses".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialAccountVaultItemAvailableExpansion) RawJSON() string { return r.JSON.raw }
func (r *CredentialAccountVaultItemAvailableExpansion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An operation that is currently valid for this item. Read the description before
// invoking it through the item operations endpoint.
type CredentialAccountVaultItemAvailableOperation struct {
	Description string `json:"description" api:"required"`
	// Any of "authorize", "restart_verification", "confirm_transaction", "collect",
	// "prepare_checkout", "fill", "arm_passkey", "register_passkey", "disarm_passkey",
	// "1pw_create_access_request", "1pw_access_request_status", "1pw_fill",
	// "1pw_recover", "1pw_disconnect", "1pw_update_access_token",
	// "update_access_token", "webmcp_invoke", "add_payment_method",
	// "remove_payment_method", "link_balance_setup".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialAccountVaultItemAvailableOperation) RawJSON() string { return r.JSON.raw }
func (r *CredentialAccountVaultItemAvailableOperation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialAccountVaultItemType string

const (
	CredentialAccountVaultItemTypeCredentialAccount CredentialAccountVaultItemType = "credential_account"
)

// The properties Spec, Type are required.
type CredentialAccountVaultItemRequestParam struct {
	Spec OnePasswordCredentialAccountSpecParam `json:"spec,omitzero" api:"required"`
	// Any of "credential_account".
	Type CredentialAccountVaultItemRequestType `json:"type,omitzero" api:"required"`
	paramObj
}

func (r CredentialAccountVaultItemRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow CredentialAccountVaultItemRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CredentialAccountVaultItemRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialAccountVaultItemRequestType string

const (
	CredentialAccountVaultItemRequestTypeCredentialAccount CredentialAccountVaultItemRequestType = "credential_account"
)

// One schema-derived form for the item, available in ready or pending_collection
// state. Render every form-supported field as editable; omit passkey fields and
// preserve their stored values. Prefill non-sensitive values, and allow existing
// sensitive values to be preserved or replaced without ever revealing them. No
// field subsets or per-request form configuration exist. Validate required fields
// against the resulting values, including preserved secrets. Submit changed values
// only, using the version used to render the form. A totp field shows whether a
// seed is stored and accepts a new authenticator secret; leaving it blank keeps
// the stored seed. Before a totp value is submitted, the form shows the current
// code and the user confirms the code their authenticator app shows; Kernel-hosted
// submission verifies that code server-side against the current or an adjacent
// 30-second window and stores nothing if it doesn't match. Scoped hosted
// submission rejects passkey edits; those writes require the ordinary
// authenticated item API. Customer forms likewise omit passkeys from their
// payloads. Save edits atomically. A successful hosted submission increments the
// version, marks ready, and consumes the session; an empty edit may complete
// collection while preserving values. A customer form uses PATCH for changed
// values and does not send an empty PATCH when nothing changed. Kernel-hosted
// bearer sessions require no Kernel account and are bound to the item version.
// Expired, superseded, consumed, or deleted-item sessions cannot submit.
// Authenticated item GET renews expired active sessions for ready or pending
// items; pending items always receive an action. A ready item with no active
// session omits the action until collect is invoked. Concurrent renewals return
// the same link. Renewal changes neither values nor item version. An expired link
// cannot renew itself. The hosted form handles its collection protocol; callers
// only open the returned URL and do not extract or submit its token through the
// public API. For customer-hosted forms, use @onkernel/vault-react and an
// authenticated customer backend calling the ordinary item GET/PATCH API. Kernel
// does not store customer collection URLs or authenticate the customer's end
// users. Treat URLs and submitted values as secrets and exclude them from logs,
// traces, and errors.
type CredentialCollectionAction struct {
	// Expiry of the Kernel-hosted collection link (30 minutes after issuance).
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// Any of "collect".
	Name CredentialCollectionActionName `json:"name" api:"required"`
	// Time-scoped hosted form URL (vault.kernel.sh in production). Open this URL as
	// returned; treat it as a secret.
	URL string `json:"url" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExpiresAt   respjson.Field
		Name        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialCollectionAction) RawJSON() string { return r.JSON.raw }
func (r *CredentialCollectionAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialCollectionActionName string

const (
	CredentialCollectionActionNameCollect CredentialCollectionActionName = "collect"
)

type CredentialVaultFieldDefinition struct {
	// Stable field name used to key values, updates, and browser fills.
	Name string `json:"name" api:"required"`
	// Whether a nonempty value is required for readiness and form submission.
	Required bool `json:"required" api:"required"`
	// Whether the value is omitted from every item response. Reserve true for secrets
	// such as passwords, API tokens, and TOTP seeds. Ordinary usernames and email
	// addresses should be false so the form can display and prefill them.
	Sensitive bool `json:"sensitive" api:"required"`
	// Text, email, password, and totp have form inputs; passkey does not and is
	// omitted from both Kernel-hosted and customer React forms. Password, totp, and
	// passkey must be sensitive. A totp value is an RFC 4648 Base32 generator seed
	// (case-insensitive, optional trailing padding), not a current code. Through the
	// item API it must be canonical Base32; reject invalid or empty decoded seeds. A
	// form takes the authenticator setup key a site shows (spaces and dashes allowed)
	// or its otpauth://totp link, accepts 16 to 103 Base32 characters, and requires a
	// current code from the user's authenticator app before saving it. Browser fill
	// generates an RFC 6238 code at execution time using HMAC-SHA1, 6 digits, and a
	// 30-second period. Preserve leading zeros; never fill the seed. Custom
	// algorithms, digits, and periods are unsupported, and forms reject otpauth links
	// that request them or HOTP. A passkey value is a JSON-encoded FIDO Credential
	// Exchange Format passkey object with unpadded base64url `credentialId`,
	// `userHandle` (at most 64 bytes), and `key` (a PKCS#8 ECDSA P-256 private key), a
	// lowercase `rpId` domain, and optional `username` and `userDisplayName`. Other
	// CXF members are ignored. Passkeys are never filled into pages; use arm_passkey
	// to sign in with one and register_passkey to create one.
	//
	// Any of "text", "email", "password", "totp", "passkey".
	Type CredentialVaultFieldType `json:"type" api:"required"`
	// Optional human-readable display label. It is returned as non-secret metadata and
	// never affects value keys, updates, or browser fills. Use single-line, trimmed
	// display text without control or formatting characters. The server enforces a
	// 128-byte UTF-8 limit.
	Label string `json:"label"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Required    respjson.Field
		Sensitive   respjson.Field
		Type        respjson.Field
		Label       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialVaultFieldDefinition) RawJSON() string { return r.JSON.raw }
func (r *CredentialVaultFieldDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A field definition without a value. Field updates add fields with this shape and
// set their values in `fields`.
//
// The properties Name, Type are required.
type CredentialVaultFieldDefinitionInputParam struct {
	// Unique stable field name used to key values, updates, and browser fills.
	Name string `json:"name" api:"required"`
	// Text, email, password, and totp have form inputs; passkey does not and is
	// omitted from both Kernel-hosted and customer React forms. Password, totp, and
	// passkey must be sensitive. A totp value is an RFC 4648 Base32 generator seed
	// (case-insensitive, optional trailing padding), not a current code. Through the
	// item API it must be canonical Base32; reject invalid or empty decoded seeds. A
	// form takes the authenticator setup key a site shows (spaces and dashes allowed)
	// or its otpauth://totp link, accepts 16 to 103 Base32 characters, and requires a
	// current code from the user's authenticator app before saving it. Browser fill
	// generates an RFC 6238 code at execution time using HMAC-SHA1, 6 digits, and a
	// 30-second period. Preserve leading zeros; never fill the seed. Custom
	// algorithms, digits, and periods are unsupported, and forms reject otpauth links
	// that request them or HOTP. A passkey value is a JSON-encoded FIDO Credential
	// Exchange Format passkey object with unpadded base64url `credentialId`,
	// `userHandle` (at most 64 bytes), and `key` (a PKCS#8 ECDSA P-256 private key), a
	// lowercase `rpId` domain, and optional `username` and `userDisplayName`. Other
	// CXF members are ignored. Passkeys are never filled into pages; use arm_passkey
	// to sign in with one and register_passkey to create one.
	//
	// Any of "text", "email", "password", "totp", "passkey".
	Type CredentialVaultFieldType `json:"type,omitzero" api:"required"`
	// Optional human-readable display label. It is returned as non-secret metadata and
	// never affects value keys, updates, or browser fills. Use single-line, trimmed
	// display text without control or formatting characters. The server enforces a
	// 128-byte UTF-8 limit.
	Label    param.Opt[string] `json:"label,omitzero"`
	Required param.Opt[bool]   `json:"required,omitzero"`
	// Set false explicitly for ordinary usernames, email addresses, and other
	// non-secret identifiers. Reserve true for secrets such as passwords, API tokens,
	// and TOTP seeds. Password, totp, and passkey fields must be true. Omission
	// defaults to true for safety; do not rely on that default for every field. False
	// permits API reads and form prefilling.
	Sensitive param.Opt[bool] `json:"sensitive,omitzero"`
	paramObj
}

func (r CredentialVaultFieldDefinitionInputParam) MarshalJSON() (data []byte, err error) {
	type shadow CredentialVaultFieldDefinitionInputParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CredentialVaultFieldDefinitionInputParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Name, Type are required.
type CredentialVaultFieldInputParam struct {
	// Unique stable field name used to key values, updates, and browser fills.
	Name string `json:"name" api:"required"`
	// Text, email, password, and totp have form inputs; passkey does not and is
	// omitted from both Kernel-hosted and customer React forms. Password, totp, and
	// passkey must be sensitive. A totp value is an RFC 4648 Base32 generator seed
	// (case-insensitive, optional trailing padding), not a current code. Through the
	// item API it must be canonical Base32; reject invalid or empty decoded seeds. A
	// form takes the authenticator setup key a site shows (spaces and dashes allowed)
	// or its otpauth://totp link, accepts 16 to 103 Base32 characters, and requires a
	// current code from the user's authenticator app before saving it. Browser fill
	// generates an RFC 6238 code at execution time using HMAC-SHA1, 6 digits, and a
	// 30-second period. Preserve leading zeros; never fill the seed. Custom
	// algorithms, digits, and periods are unsupported, and forms reject otpauth links
	// that request them or HOTP. A passkey value is a JSON-encoded FIDO Credential
	// Exchange Format passkey object with unpadded base64url `credentialId`,
	// `userHandle` (at most 64 bytes), and `key` (a PKCS#8 ECDSA P-256 private key), a
	// lowercase `rpId` domain, and optional `username` and `userDisplayName`. Other
	// CXF members are ignored. Passkeys are never filled into pages; use arm_passkey
	// to sign in with one and register_passkey to create one.
	//
	// Any of "text", "email", "password", "totp", "passkey".
	Type CredentialVaultFieldType `json:"type,omitzero" api:"required"`
	// Alternative to value for custom credential collection web apps. Use this only if
	// you run your own credential collection web app and want values encrypted in the
	// browser, sent to your backend still encrypted, and forwarded to Kernel's API
	// still encrypted. In every other case, including server-side code that already
	// holds the plaintext, use value. Request a key from GET
	// /vaults/{id_or_name}/encryption_key with alg=RSA-OAEP-256 for compact JWE (kid,
	// alg and enc in the protected header, no compression), or alg=HPKE-ML-KEM-768 for
	// the hpke-v1 envelope described on VaultHPKEEncryptionKey. The decrypted value
	// follows the same rules as value, including that an empty string clears the field
	// on update. A kid that is not this vault's key returns 400
	// encryption_key_mismatch; fetch the key again and re-encrypt. Other malformed or
	// undecryptable values return 400 invalid_request. The whole request body is
	// limited to 128 KiB.
	EncryptedValue param.Opt[string] `json:"encrypted_value,omitzero"`
	// Optional human-readable display label. It is returned as non-secret metadata and
	// never affects value keys, updates, or browser fills. Use single-line, trimmed
	// display text without control or formatting characters. The server enforces a
	// 128-byte UTF-8 limit.
	Label    param.Opt[string] `json:"label,omitzero"`
	Required param.Opt[bool]   `json:"required,omitzero"`
	// Set false explicitly for ordinary usernames, email addresses, and other
	// non-secret identifiers. Reserve true for secrets such as passwords, API tokens,
	// and TOTP seeds. Password, totp, and passkey fields must be true. Omission
	// defaults to true for safety; do not rely on that default for every field. False
	// permits API reads and form prefilling.
	Sensitive param.Opt[bool] `json:"sensitive,omitzero"`
	// Optional initial value satisfying the declared type, at most 16 KiB in UTF-8
	// bytes. Omit to leave unset; null and empty strings are rejected on creation.
	// Sensitive values are encrypted and never copied into the returned spec. Use this
	// unless your own credential collection web app encrypts values in the browser;
	// mutually exclusive with encrypted_value.
	Value param.Opt[string] `json:"value,omitzero"`
	paramObj
}

func (r CredentialVaultFieldInputParam) MarshalJSON() (data []byte, err error) {
	type shadow CredentialVaultFieldInputParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CredentialVaultFieldInputParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialVaultFieldState struct {
	HasValue bool `json:"has_value" api:"required"`
	// Present exactly when has_value is true and the field is not sensitive. Reflects
	// the latest developer or human edit. For totp, has_value indicates a stored seed;
	// neither the seed nor a generated code is returned.
	Value string `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		HasValue    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialVaultFieldState) RawJSON() string { return r.JSON.raw }
func (r *CredentialVaultFieldState) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Text, email, password, and totp have form inputs; passkey does not and is
// omitted from both Kernel-hosted and customer React forms. Password, totp, and
// passkey must be sensitive. A totp value is an RFC 4648 Base32 generator seed
// (case-insensitive, optional trailing padding), not a current code. Through the
// item API it must be canonical Base32; reject invalid or empty decoded seeds. A
// form takes the authenticator setup key a site shows (spaces and dashes allowed)
// or its otpauth://totp link, accepts 16 to 103 Base32 characters, and requires a
// current code from the user's authenticator app before saving it. Browser fill
// generates an RFC 6238 code at execution time using HMAC-SHA1, 6 digits, and a
// 30-second period. Preserve leading zeros; never fill the seed. Custom
// algorithms, digits, and periods are unsupported, and forms reject otpauth links
// that request them or HOTP. A passkey value is a JSON-encoded FIDO Credential
// Exchange Format passkey object with unpadded base64url `credentialId`,
// `userHandle` (at most 64 bytes), and `key` (a PKCS#8 ECDSA P-256 private key), a
// lowercase `rpId` domain, and optional `username` and `userDisplayName`. Other
// CXF members are ignored. Passkeys are never filled into pages; use arm_passkey
// to sign in with one and register_passkey to create one.
type CredentialVaultFieldType string

const (
	CredentialVaultFieldTypeText     CredentialVaultFieldType = "text"
	CredentialVaultFieldTypeEmail    CredentialVaultFieldType = "email"
	CredentialVaultFieldTypePassword CredentialVaultFieldType = "password"
	CredentialVaultFieldTypeTotp     CredentialVaultFieldType = "totp"
	CredentialVaultFieldTypePasskey  CredentialVaultFieldType = "passkey"
)

// Set exactly one of value or encrypted_value. Use value unless the update comes
// from your own credential collection web app that encrypts values in the browser;
// see encrypted_value.
type CredentialVaultFieldUpdateParam struct {
	// Replacement value (at most 16 KiB in UTF-8 bytes), or null or an empty string to
	// immediately clear the stored value. Clearing a required form-supported field
	// reopens collection; clearing an optional field does not prevent readiness.
	// Values must satisfy the declared field type. For totp, value is the generator
	// seed, never a current code. For passkey, value is the JSON-encoded CXF passkey
	// object. Clearing a required totp field reopens collection, like a password.
	// Clearing a required passkey field returns 400 because it cannot be collected in
	// a form.
	Value param.Opt[string] `json:"value,omitzero"`
	// Alternative to value for custom credential collection web apps. Use this only if
	// you run your own credential collection web app and want values encrypted in the
	// browser, sent to your backend still encrypted, and forwarded to Kernel's API
	// still encrypted. In every other case, including server-side code that already
	// holds the plaintext, use value. Request a key from GET
	// /vaults/{id_or_name}/encryption_key with alg=RSA-OAEP-256 for compact JWE (kid,
	// alg and enc in the protected header, no compression), or alg=HPKE-ML-KEM-768 for
	// the hpke-v1 envelope described on VaultHPKEEncryptionKey. The decrypted value
	// follows the same rules as value, including that an empty string clears the field
	// on update. A kid that is not this vault's key returns 400
	// encryption_key_mismatch; fetch the key again and re-encrypt. Other malformed or
	// undecryptable values return 400 invalid_request. The whole request body is
	// limited to 128 KiB.
	EncryptedValue param.Opt[string] `json:"encrypted_value,omitzero"`
	paramObj
}

func (r CredentialVaultFieldUpdateParam) MarshalJSON() (data []byte, err error) {
	type shadow CredentialVaultFieldUpdateParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CredentialVaultFieldUpdateParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialVaultItem struct {
	ID                  string                                  `json:"id" api:"required"`
	AvailableExpansions []CredentialVaultItemAvailableExpansion `json:"available_expansions" api:"required"`
	// Kernel credentials advertise collect and fill when eligible. 1Password
	// credentials advertise 1pw_create_access_request until a request is made,
	// 1pw_access_request_status while its approval is pending (and
	// 1pw_create_access_request again once the 3-minute status-check window has
	// passed), and 1pw_fill after access is granted. Managed auth credentials
	// advertise fill while ready and nothing otherwise.
	AvailableOperations []CredentialVaultItemAvailableOperation `json:"available_operations" api:"required"`
	CreatedAt           time.Time                               `json:"created_at" api:"required" format:"date-time"`
	// Immutable item key assigned when the item is created.
	Key string `json:"key" api:"required"`
	// Stored-token credentials omit account and never return access_token or
	// integration_key.
	Spec  CredentialVaultItemSpecUnion  `json:"spec" api:"required"`
	State CredentialVaultItemStateUnion `json:"state" api:"required"`
	// Any of "credential".
	Type      CredentialVaultItemType `json:"type" api:"required"`
	UpdatedAt time.Time               `json:"updated_at" api:"required" format:"date-time"`
	// Starts at 1 and increments on PATCH and successful hosted submission, but not
	// collection-link renewal. Managed auth credentials stay at 1; changes to the
	// underlying credential are read at fill time and do not change the version.
	Version int64 `json:"version" api:"required"`
	// One schema-derived form for the item, available in ready or pending_collection
	// state. Render every form-supported field as editable; omit passkey fields and
	// preserve their stored values. Prefill non-sensitive values, and allow existing
	// sensitive values to be preserved or replaced without ever revealing them. No
	// field subsets or per-request form configuration exist. Validate required fields
	// against the resulting values, including preserved secrets. Submit changed values
	// only, using the version used to render the form. A totp field shows whether a
	// seed is stored and accepts a new authenticator secret; leaving it blank keeps
	// the stored seed. Before a totp value is submitted, the form shows the current
	// code and the user confirms the code their authenticator app shows; Kernel-hosted
	// submission verifies that code server-side against the current or an adjacent
	// 30-second window and stores nothing if it doesn't match. Scoped hosted
	// submission rejects passkey edits; those writes require the ordinary
	// authenticated item API. Customer forms likewise omit passkeys from their
	// payloads. Save edits atomically. A successful hosted submission increments the
	// version, marks ready, and consumes the session; an empty edit may complete
	// collection while preserving values. A customer form uses PATCH for changed
	// values and does not send an empty PATCH when nothing changed. Kernel-hosted
	// bearer sessions require no Kernel account and are bound to the item version.
	// Expired, superseded, consumed, or deleted-item sessions cannot submit.
	// Authenticated item GET renews expired active sessions for ready or pending
	// items; pending items always receive an action. A ready item with no active
	// session omits the action until collect is invoked. Concurrent renewals return
	// the same link. Renewal changes neither values nor item version. An expired link
	// cannot renew itself. The hosted form handles its collection protocol; callers
	// only open the returned URL and do not extract or submit its token through the
	// public API. For customer-hosted forms, use @onkernel/vault-react and an
	// authenticated customer backend calling the ordinary item GET/PATCH API. Kernel
	// does not store customer collection URLs or authenticate the customer's end
	// users. Treat URLs and submitted values as secrets and exclude them from logs,
	// traces, and errors.
	Action CredentialVaultItemActionUnion `json:"action"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		AvailableExpansions respjson.Field
		AvailableOperations respjson.Field
		CreatedAt           respjson.Field
		Key                 respjson.Field
		Spec                respjson.Field
		State               respjson.Field
		Type                respjson.Field
		UpdatedAt           respjson.Field
		Version             respjson.Field
		Action              respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialVaultItem) RawJSON() string { return r.JSON.raw }
func (r *CredentialVaultItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Live data that can currently be requested by passing its type to the item GET
// expand parameter.
type CredentialVaultItemAvailableExpansion struct {
	Description string `json:"description" api:"required"`
	// Any of "payment_methods", "link_user_info", "link_shipping_addresses".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialVaultItemAvailableExpansion) RawJSON() string { return r.JSON.raw }
func (r *CredentialVaultItemAvailableExpansion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An operation that is currently valid for this item. Read the description before
// invoking it through the item operations endpoint.
type CredentialVaultItemAvailableOperation struct {
	Description string `json:"description" api:"required"`
	// Any of "authorize", "restart_verification", "confirm_transaction", "collect",
	// "prepare_checkout", "fill", "arm_passkey", "register_passkey", "disarm_passkey",
	// "1pw_create_access_request", "1pw_access_request_status", "1pw_fill",
	// "1pw_recover", "1pw_disconnect", "1pw_update_access_token",
	// "update_access_token", "webmcp_invoke", "add_payment_method",
	// "remove_payment_method", "link_balance_setup".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialVaultItemAvailableOperation) RawJSON() string { return r.JSON.raw }
func (r *CredentialVaultItemAvailableOperation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialVaultItemType string

const (
	CredentialVaultItemTypeCredential CredentialVaultItemType = "credential"
)

// CredentialVaultItemActionUnion contains all possible properties and values from
// [CredentialCollectionAction],
// [CredentialVaultItemAction1passwordAccessApproval].
//
// Use the [CredentialVaultItemActionUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type CredentialVaultItemActionUnion struct {
	// This field is from variant [CredentialCollectionAction].
	ExpiresAt time.Time `json:"expires_at"`
	// Any of "collect", "1password_access_approval".
	Name string `json:"name"`
	URL  string `json:"url"`
	// This field is from variant [CredentialVaultItemAction1passwordAccessApproval].
	AccessRequestReference string `json:"access_request_reference"`
	// This field is from variant [CredentialVaultItemAction1passwordAccessApproval].
	Instructions string `json:"instructions"`
	JSON         struct {
		ExpiresAt              respjson.Field
		Name                   respjson.Field
		URL                    respjson.Field
		AccessRequestReference respjson.Field
		Instructions           respjson.Field
		raw                    string
	} `json:"-"`
}

// anyCredentialVaultItemAction is implemented by each variant of
// [CredentialVaultItemActionUnion] to add type safety for the return type of
// [CredentialVaultItemActionUnion.AsAny]
type anyCredentialVaultItemAction interface {
	implCredentialVaultItemActionUnion()
}

func (CredentialCollectionAction) implCredentialVaultItemActionUnion()                       {}
func (CredentialVaultItemAction1passwordAccessApproval) implCredentialVaultItemActionUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := CredentialVaultItemActionUnion.AsAny().(type) {
//	case kernel.CredentialCollectionAction:
//	case kernel.CredentialVaultItemAction1passwordAccessApproval:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u CredentialVaultItemActionUnion) AsAny() anyCredentialVaultItemAction {
	switch u.Name {
	case "collect":
		return u.AsCollect()
	case "1password_access_approval":
		return u.As1passwordAccessApproval()
	}
	return nil
}

func (u CredentialVaultItemActionUnion) AsCollect() (v CredentialCollectionAction) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CredentialVaultItemActionUnion) As1passwordAccessApproval() (v CredentialVaultItemAction1passwordAccessApproval) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u CredentialVaultItemActionUnion) RawJSON() string { return u.JSON.raw }

func (r *CredentialVaultItemActionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialVaultItemAction1passwordAccessApproval struct {
	// The access_request_reference value from url, for approving inside your own iOS
	// or Android app with 1Password's action extension or authorization activity. Pass
	// it unchanged; the grant comes back to your app, and 1pw_access_request_status
	// records it in Kernel. Treat it like url, which carries the same request text,
	// and keep it out of logs.
	AccessRequestReference string `json:"access_request_reference" api:"required"`
	// Steps for the agent to hand approval to the human and poll the resulting
	// decision.
	Instructions string                                 `json:"instructions" api:"required"`
	Name         constant.String1passwordAccessApproval `json:"name" default:"1password_access_approval"`
	// Native 1Password approval link. Present it to the account owner unchanged,
	// except that you may append `&return_url=<URL-encoded URL>` so 1Password sends
	// them back to your app after they decide (1Password 8.12.46 or later on iOS,
	// Android and desktop). It does not grant access until they approve in their app.
	URL string `json:"url" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AccessRequestReference respjson.Field
		Instructions           respjson.Field
		Name                   respjson.Field
		URL                    respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialVaultItemAction1passwordAccessApproval) RawJSON() string { return r.JSON.raw }
func (r *CredentialVaultItemAction1passwordAccessApproval) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Ask the end-user whether to link their site credential through 1Password. If
// they choose 1Password, connect their account and request access to a login in
// their own non-shared vault; passkeys are not supported. If they decline or that
// path fails, collect a Kernel-hosted credential item instead. Never automatically
// retry an uncertain 1Password request. After an uncertain fill, inspect the page
// to see the result of the fill. Do not use credential items for credit card data.
// Use wallet, payment_request and card item types instead. Kernel credentials
// declare fields and may enter pending_collection. 1Password credentials either
// reference a connected credential_account or store a supplied access token and
// integration key encrypted on the item. They store no login values or selectors.
// Managed auth credentials reference a managed auth connection in the same project
// that already has a saved credential, and read it at fill time; they store no
// values. Repeating the original creation request returns the current item without
// overwriting later state. A different request at the same key returns 409.
//
// The properties Spec, Type are required.
type CredentialVaultItemRequestParam struct {
	// Credential fields are for login and other non-payment credentials. Do not store,
	// collect, or fill credit card data in credential items. Use wallet,
	// payment_request and card item types for credit cards and payment checkout
	// instead. Field order is preserved in the user-facing collection form, so list
	// fields in the same top-to-bottom order as the website.
	Spec CredentialVaultItemSpecInputUnionParam `json:"spec,omitzero" api:"required"`
	// Any of "credential".
	Type CredentialVaultItemRequestType `json:"type,omitzero" api:"required"`
	paramObj
}

func (r CredentialVaultItemRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow CredentialVaultItemRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CredentialVaultItemRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialVaultItemRequestType string

const (
	CredentialVaultItemRequestTypeCredential CredentialVaultItemRequestType = "credential"
)

// CredentialVaultItemSpecUnion contains all possible properties and values from
// [KernelCredentialVaultItemSpec], [OnePasswordCredentialVaultItemSpec],
// [ManagedAuthCredentialVaultItemSpec].
//
// Use the [CredentialVaultItemSpecUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type CredentialVaultItemSpecUnion struct {
	// This field is from variant [KernelCredentialVaultItemSpec].
	Fields []CredentialVaultFieldDefinition `json:"fields"`
	// Any of "kernel", "1password", "managed_auth".
	Provider    string `json:"provider"`
	Description string `json:"description"`
	// This field is from variant [KernelCredentialVaultItemSpec].
	Domain string `json:"domain"`
	// This field is from variant [OnePasswordCredentialVaultItemSpec].
	Requests OnePasswordCredentialVaultItemSpecRequests `json:"requests"`
	// This field is from variant [OnePasswordCredentialVaultItemSpec].
	AccessTokenExpiresAt time.Time `json:"access_token_expires_at"`
	// This field is from variant [OnePasswordCredentialVaultItemSpec].
	Account string `json:"account"`
	// This field is from variant [ManagedAuthCredentialVaultItemSpec].
	ConnectionID string `json:"connection_id"`
	JSON         struct {
		Fields               respjson.Field
		Provider             respjson.Field
		Description          respjson.Field
		Domain               respjson.Field
		Requests             respjson.Field
		AccessTokenExpiresAt respjson.Field
		Account              respjson.Field
		ConnectionID         respjson.Field
		raw                  string
	} `json:"-"`
}

// anyCredentialVaultItemSpec is implemented by each variant of
// [CredentialVaultItemSpecUnion] to add type safety for the return type of
// [CredentialVaultItemSpecUnion.AsAny]
type anyCredentialVaultItemSpec interface {
	implCredentialVaultItemSpecUnion()
}

func (KernelCredentialVaultItemSpec) implCredentialVaultItemSpecUnion()      {}
func (OnePasswordCredentialVaultItemSpec) implCredentialVaultItemSpecUnion() {}
func (ManagedAuthCredentialVaultItemSpec) implCredentialVaultItemSpecUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := CredentialVaultItemSpecUnion.AsAny().(type) {
//	case kernel.KernelCredentialVaultItemSpec:
//	case kernel.OnePasswordCredentialVaultItemSpec:
//	case kernel.ManagedAuthCredentialVaultItemSpec:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u CredentialVaultItemSpecUnion) AsAny() anyCredentialVaultItemSpec {
	switch u.Provider {
	case "kernel":
		return u.AsKernel()
	case "1password":
		return u.As1password()
	case "managed_auth":
		return u.AsManagedAuth()
	}
	return nil
}

func (u CredentialVaultItemSpecUnion) AsKernel() (v KernelCredentialVaultItemSpec) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CredentialVaultItemSpecUnion) As1password() (v OnePasswordCredentialVaultItemSpec) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CredentialVaultItemSpecUnion) AsManagedAuth() (v ManagedAuthCredentialVaultItemSpec) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u CredentialVaultItemSpecUnion) RawJSON() string { return u.JSON.raw }

func (r *CredentialVaultItemSpecUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func CredentialVaultItemSpecInputParamOfKernel(fields []CredentialVaultFieldInputParam) CredentialVaultItemSpecInputUnionParam {
	var kernel KernelCredentialVaultItemSpecInputParam
	kernel.Fields = fields
	return CredentialVaultItemSpecInputUnionParam{OfKernel: &kernel}
}

func CredentialVaultItemSpecInputParamOf1password(provider OnePasswordCredentialVaultItemSpecInputProvider) CredentialVaultItemSpecInputUnionParam {
	var number_1password OnePasswordCredentialVaultItemSpecInputParam
	number_1password.Provider = provider
	return CredentialVaultItemSpecInputUnionParam{Of1password: &number_1password}
}

func CredentialVaultItemSpecInputParamOfManagedAuth(connectionID string) CredentialVaultItemSpecInputUnionParam {
	var managedAuth ManagedAuthCredentialVaultItemSpecInputParam
	managedAuth.ConnectionID = connectionID
	return CredentialVaultItemSpecInputUnionParam{OfManagedAuth: &managedAuth}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type CredentialVaultItemSpecInputUnionParam struct {
	OfKernel      *KernelCredentialVaultItemSpecInputParam      `json:",omitzero,inline"`
	Of1password   *OnePasswordCredentialVaultItemSpecInputParam `json:",omitzero,inline"`
	OfManagedAuth *ManagedAuthCredentialVaultItemSpecInputParam `json:",omitzero,inline"`
	paramUnion
}

func (u CredentialVaultItemSpecInputUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfKernel, u.Of1password, u.OfManagedAuth)
}
func (u *CredentialVaultItemSpecInputUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *CredentialVaultItemSpecInputUnionParam) asAny() any {
	if !param.IsOmitted(u.OfKernel) {
		return u.OfKernel
	} else if !param.IsOmitted(u.Of1password) {
		return u.Of1password
	} else if !param.IsOmitted(u.OfManagedAuth) {
		return u.OfManagedAuth
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CredentialVaultItemSpecInputUnionParam) GetFields() []CredentialVaultFieldInputParam {
	if vt := u.OfKernel; vt != nil {
		return vt.Fields
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CredentialVaultItemSpecInputUnionParam) GetDomain() *string {
	if vt := u.OfKernel; vt != nil && vt.Domain.Valid() {
		return &vt.Domain.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CredentialVaultItemSpecInputUnionParam) GetAccessRequestID() *string {
	if vt := u.Of1password; vt != nil && vt.AccessRequestID.Valid() {
		return &vt.AccessRequestID.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CredentialVaultItemSpecInputUnionParam) GetAccessToken() *string {
	if vt := u.Of1password; vt != nil && vt.AccessToken.Valid() {
		return &vt.AccessToken.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CredentialVaultItemSpecInputUnionParam) GetAccessTokenExpiresAt() *time.Time {
	if vt := u.Of1password; vt != nil && vt.AccessTokenExpiresAt.Valid() {
		return &vt.AccessTokenExpiresAt.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CredentialVaultItemSpecInputUnionParam) GetAccount() *string {
	if vt := u.Of1password; vt != nil && vt.Account.Valid() {
		return &vt.Account.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CredentialVaultItemSpecInputUnionParam) GetIntegrationKey() *string {
	if vt := u.Of1password; vt != nil && vt.IntegrationKey.Valid() {
		return &vt.IntegrationKey.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CredentialVaultItemSpecInputUnionParam) GetRequests() *OnePasswordCredentialVaultItemSpecInputRequestsParam {
	if vt := u.Of1password; vt != nil {
		return &vt.Requests
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CredentialVaultItemSpecInputUnionParam) GetResolved() []OnePasswordCredentialVaultItemSpecInputResolvedParam {
	if vt := u.Of1password; vt != nil {
		return vt.Resolved
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CredentialVaultItemSpecInputUnionParam) GetWebsite() *string {
	if vt := u.Of1password; vt != nil && vt.Website.Valid() {
		return &vt.Website.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CredentialVaultItemSpecInputUnionParam) GetConnectionID() *string {
	if vt := u.OfManagedAuth; vt != nil {
		return &vt.ConnectionID
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CredentialVaultItemSpecInputUnionParam) GetProvider() *string {
	if vt := u.OfKernel; vt != nil {
		return (*string)(&vt.Provider)
	} else if vt := u.Of1password; vt != nil {
		return (*string)(&vt.Provider)
	} else if vt := u.OfManagedAuth; vt != nil {
		return (*string)(&vt.Provider)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CredentialVaultItemSpecInputUnionParam) GetDescription() *string {
	if vt := u.OfKernel; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	} else if vt := u.OfManagedAuth; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	}
	return nil
}

func init() {
	apijson.RegisterUnion[CredentialVaultItemSpecInputUnionParam](
		"provider",
		apijson.Discriminator[KernelCredentialVaultItemSpecInputParam]("kernel"),
		apijson.Discriminator[OnePasswordCredentialVaultItemSpecInputParam]("1password"),
		apijson.Discriminator[ManagedAuthCredentialVaultItemSpecInputParam]("managed_auth"),
	)
}

type CredentialVaultItemSpecUpdateParam struct {
	// Recognizable site or service name used as the form title, without suffixes such
	// as sign-in credentials. An empty string clears it. Display text only, not an
	// enforced destination policy. The server also enforces a 16 KiB UTF-8 byte limit.
	Description param.Opt[string] `json:"description,omitzero"`
	// Hostname of the site this login is for, such as rippling.com. Collection pages
	// and link previews show the site's icon and domain. Setting it also puts the
	// domain in the collection link's query string (/collect?d=<domain>#token=...),
	// where anyone with the link can read it without the token. An empty string clears
	// it. Display text only, not an enforced destination policy.
	Domain param.Opt[string] `json:"domain,omitzero"`
	// Field definitions to append, with the same defaults as creation. Set their
	// values in `fields` in the same update. Names must be unique after removals; at
	// most 32 fields may result. A required passkey field needs a value in `fields`. A
	// required totp field without a value leaves the item pending_collection until a
	// form or a later update sets it.
	AddFields []CredentialVaultFieldDefinitionInputParam `json:"add_fields,omitzero"`
	Fields    map[string]CredentialVaultFieldUpdateParam `json:"fields,omitzero"`
	// Names of fields to delete with their values. Unknown names return 400. At least
	// one field must remain.
	RemoveFields []string `json:"remove_fields,omitzero"`
	paramObj
}

func (r CredentialVaultItemSpecUpdateParam) MarshalJSON() (data []byte, err error) {
	type shadow CredentialVaultItemSpecUpdateParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CredentialVaultItemSpecUpdateParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CredentialVaultItemStateUnion contains all possible properties and values from
// [KernelCredentialVaultItemState], [OnePasswordCredentialVaultItemState],
// [ManagedAuthCredentialVaultItemState].
//
// Use the [CredentialVaultItemStateUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type CredentialVaultItemStateUnion struct {
	// This field is a union of [map[string]CredentialVaultFieldState],
	// [map[string]ManagedAuthCredentialVaultField]
	Fields CredentialVaultItemStateUnionFields `json:"fields"`
	// Any of "kernel", "1password", "managed_auth".
	Provider string `json:"provider"`
	Status   string `json:"status"`
	// This field is from variant [OnePasswordCredentialVaultItemState].
	AccessRequest OnePasswordCredentialVaultItemStateAccessRequest `json:"access_request"`
	// This field is from variant [OnePasswordCredentialVaultItemState].
	AccessRequestID string `json:"access_request_id"`
	StatusReason    string `json:"status_reason"`
	JSON            struct {
		Fields          respjson.Field
		Provider        respjson.Field
		Status          respjson.Field
		AccessRequest   respjson.Field
		AccessRequestID respjson.Field
		StatusReason    respjson.Field
		raw             string
	} `json:"-"`
}

// anyCredentialVaultItemState is implemented by each variant of
// [CredentialVaultItemStateUnion] to add type safety for the return type of
// [CredentialVaultItemStateUnion.AsAny]
type anyCredentialVaultItemState interface {
	implCredentialVaultItemStateUnion()
}

func (KernelCredentialVaultItemState) implCredentialVaultItemStateUnion()      {}
func (OnePasswordCredentialVaultItemState) implCredentialVaultItemStateUnion() {}
func (ManagedAuthCredentialVaultItemState) implCredentialVaultItemStateUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := CredentialVaultItemStateUnion.AsAny().(type) {
//	case kernel.KernelCredentialVaultItemState:
//	case kernel.OnePasswordCredentialVaultItemState:
//	case kernel.ManagedAuthCredentialVaultItemState:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u CredentialVaultItemStateUnion) AsAny() anyCredentialVaultItemState {
	switch u.Provider {
	case "kernel":
		return u.AsKernel()
	case "1password":
		return u.As1password()
	case "managed_auth":
		return u.AsManagedAuth()
	}
	return nil
}

func (u CredentialVaultItemStateUnion) AsKernel() (v KernelCredentialVaultItemState) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CredentialVaultItemStateUnion) As1password() (v OnePasswordCredentialVaultItemState) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CredentialVaultItemStateUnion) AsManagedAuth() (v ManagedAuthCredentialVaultItemState) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u CredentialVaultItemStateUnion) RawJSON() string { return u.JSON.raw }

func (r *CredentialVaultItemStateUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CredentialVaultItemStateUnionFields is an implicit subunion of
// [CredentialVaultItemStateUnion]. CredentialVaultItemStateUnionFields provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [CredentialVaultItemStateUnion].
type CredentialVaultItemStateUnionFields struct {
	// This field is from variant [map[string]CredentialVaultFieldState].
	HasValue bool `json:"has_value"`
	// This field is from variant [map[string]CredentialVaultFieldState].
	Value string `json:"value"`
	// This field is from variant [map[string]ManagedAuthCredentialVaultField].
	Type CredentialVaultFieldType `json:"type"`
	JSON struct {
		HasValue respjson.Field
		Value    respjson.Field
		Type     respjson.Field
		raw      string
	} `json:"-"`
}

func (r *CredentialVaultItemStateUnionFields) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Atomically update description, field definitions, and selected values. Omitted
// properties are preserved. `remove_fields` deletes definitions and their values,
// then `add_fields` appends definitions, then `fields` sets values, including for
// added fields. An existing field's definition cannot be edited in place; to
// change it, remove the field and add it again, in the same update or a later one.
// The old value is deleted with it. Unknown field names return 400; stale versions
// or mismatched item types return 409 without changing the item. A successful
// update increments version and invalidates outstanding Kernel-hosted collection
// sessions. If required values remain missing, return pending_collection and a
// fresh collection action. Otherwise return ready without an action; collect can
// open the form again without clearing values. Customer URLs have no
// Kernel-managed expiry. 1Password and managed auth credentials return 409.
//
// The properties Spec, Type, Version are required.
type CredentialVaultItemUpdateRequestParam struct {
	Spec CredentialVaultItemSpecUpdateParam `json:"spec,omitzero" api:"required"`
	// Any of "credential".
	Type CredentialVaultItemUpdateRequestType `json:"type,omitzero" api:"required"`
	// Expected current item version from the latest read.
	Version int64 `json:"version" api:"required"`
	// Optional immutable item ID precondition. Returns 409 if the key now identifies a
	// different item. Accepted writes target this immutable ID, preventing
	// replacement-key races. Supply this when submitting a form bound to a previously
	// read item.
	ExpectedItemID param.Opt[string] `json:"expected_item_id,omitzero"`
	paramObj
}

func (r CredentialVaultItemUpdateRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow CredentialVaultItemUpdateRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CredentialVaultItemUpdateRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialVaultItemUpdateRequestType string

const (
	CredentialVaultItemUpdateRequestTypeCredential CredentialVaultItemUpdateRequestType = "credential"
)

// Stop a browser from using this item's passkeys: removes its armed passkeys and
// its pending registration into this item. Pages that already loaded keep Kernel's
// WebAuthn handler but get the browser's own behavior.
//
// The properties BrowserID, Type are required.
type DisarmPasskeyVaultItemOperationRequestParam struct {
	// Browser session ID, not a reusable browser name.
	BrowserID string `json:"browser_id" api:"required"`
	// Any of "disarm_passkey".
	Type DisarmPasskeyVaultItemOperationRequestType `json:"type,omitzero" api:"required"`
	// Limit disarming to one passkey field. Omit to disarm every passkey field of the
	// item.
	Field param.Opt[string] `json:"field,omitzero"`
	paramObj
}

func (r DisarmPasskeyVaultItemOperationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow DisarmPasskeyVaultItemOperationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DisarmPasskeyVaultItemOperationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DisarmPasskeyVaultItemOperationRequestType string

const (
	DisarmPasskeyVaultItemOperationRequestTypeDisarmPasskey DisarmPasskeyVaultItemOperationRequestType = "disarm_passkey"
)

// Use a vault item in a browser session, for example to fill a login or payment
// form. Only invoke when the item advertises `fill`; the advertised operation
// describes the inputs that item needs. Requires `browser_id` and usually
// `page_url`; some items also require `fields`. Browser and vault must belong to
// the same project. Kernel checks access and allowed destinations before filling;
// providing a page URL does not authorize a destination.
//
// Fill never submits forms or clicks buttons, though input and change events may
// trigger site behavior. It is not atomic: completed steps are not rolled back.
// Fill does not consume the item, so a failed or indeterminate fill is safe to
// retry. A retry right after an indeterminate fill may wait up to 15 seconds for
// the earlier attempt's browser lock to expire, and can still get a 409 conflict
// for up to a minute while the browser's host finishes it.
//
// Secret values are never returned or included in operation logs, traces, audit
// events, or error details. This does not prevent an agent with unrestricted
// browser access from reading values from the page or other browser observation
// surfaces.
//
// The properties BrowserID, Type are required.
type FillVaultItemOperationRequestParam struct {
	// Browser session ID, not a reusable browser name.
	BrowserID string `json:"browser_id" api:"required"`
	// Any of "fill".
	Type FillVaultItemOperationRequestType `json:"type,omitzero" api:"required"`
	// Exact current top-level page URL, including path, query, and fragment. Must
	// match exactly one open page in the browser; zero or multiple matches fail. No
	// prefix or glob matching. When an item allows omitting it, the browser must have
	// exactly one open page.
	PageURL param.Opt[string] `json:"page_url,omitzero" format:"uri"`
	// Ignored. Fill sets no operation deadline; typing pace adapts to the length of
	// the values instead. Accepted for compatibility.
	//
	// Deprecated: deprecated
	TimeoutMs param.Opt[int64] `json:"timeout_ms,omitzero"`
	// Field bindings, when the item's advertised fill operation requires them. Each
	// selector is searched in the main frame and all descendant frames and must
	// resolve to exactly one editable input or select, matched directly or through a
	// containing element; zero or multiple candidates fail, and no two bindings may
	// resolve to the same element. Select elements match an option by value, not
	// label. All bindings are validated before any write, then filled in request
	// order, stopping at the first failure. If the page navigates or a target
	// disappears, fill stops rather than choosing another page or element.
	Fields []VaultFillFieldParam `json:"fields,omitzero"`
	paramObj
}

func (r FillVaultItemOperationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow FillVaultItemOperationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FillVaultItemOperationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FillVaultItemOperationRequestType string

const (
	FillVaultItemOperationRequestTypeFill FillVaultItemOperationRequestType = "fill"
)

type FillVaultItemOperationResult struct {
	// One result per request binding, in request order; empty when the fill used no
	// bindings. After the first failed or unknown field, all remaining fields are
	// not_attempted. If the whole result is lost, every field is unknown.
	Fields []VaultFillFieldResult `json:"fields" api:"required"`
	// Completed when the fill finished. Failed when execution stopped with known
	// outcomes. Unknown when an outcome cannot be determined. Completed means values
	// were supplied to the page, not that the site accepted or submitted them.
	//
	// Any of "completed", "failed", "unknown".
	Status FillVaultItemOperationResultStatus `json:"status" api:"required"`
	// Any of "fill".
	Type FillVaultItemOperationResultType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Fields      respjson.Field
		Status      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FillVaultItemOperationResult) RawJSON() string { return r.JSON.raw }
func (r *FillVaultItemOperationResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Completed when the fill finished. Failed when execution stopped with known
// outcomes. Unknown when an outcome cannot be determined. Completed means values
// were supplied to the page, not that the site accepted or submitted them.
type FillVaultItemOperationResultStatus string

const (
	FillVaultItemOperationResultStatusCompleted FillVaultItemOperationResultStatus = "completed"
	FillVaultItemOperationResultStatusFailed    FillVaultItemOperationResultStatus = "failed"
	FillVaultItemOperationResultStatusUnknown   FillVaultItemOperationResultStatus = "unknown"
)

type FillVaultItemOperationResultType string

const (
	FillVaultItemOperationResultTypeFill FillVaultItemOperationResultType = "fill"
)

// A ready Kernel card funded by a payment method supports authorize, fill, then
// submit checkout. A single-use card (source single_use_card) is ready on
// creation, supports only fill, and is expired from expires_at; Kernel deletes its
// stored details shortly after expires_at. It has no payment_method_id or
// funding_status. Card details are delivered for a few minutes after fill; submit
// promptly. Repeated fill is safe and never submits checkout. Visa purchases
// require a spend_approval action before details are issued; Mastercard purchases
// need no hosted approval. masks.last4 is the enrolled card's last four digits;
// masks.token_last4, when present, is the token's last four digits shown to the
// merchant. Kernel does not observe whether the merchant charged the card.
type KernelCardState struct {
	// Any of "kernel".
	Provider KernelCardStateProvider `json:"provider" api:"required"`
	// payment_method for a purchase funded by a wallet payment method; single_use_card
	// for a card whose details were supplied with single_use_card.
	//
	// Any of "payment_method", "single_use_card".
	Source KernelCardStateSource `json:"source" api:"required"`
	// pending_authorization waits for cardholder approval on Visa purchases or fresh
	// security-code collection on alias-mode purchases through the spend_approval
	// action; an unused link expires after 30 minutes. Alias-mode cards become ready
	// after collection and expire at the temporary security-code alias deadline, by
	// default five or fifteen minutes later, depending on the card's storage backend.
	// An expired alias purchase requires a new card. recovery_required means
	// verification, approving the purchase or issuing the one-time code has an
	// unresolved outcome. A server-classified initial attestation failure before
	// intent dispatch may advertise restart_verification to prepare a fresh local
	// verification link; this does not approve spending or replay any provider
	// request. Unclassified legacy recovery and uncertain intent creation cannot
	// restart. Kernel never approves again or issues another code for the item
	// automatically. To continue, delete this card and create a new purchase; the
	// cardholder approves the new purchase separately. Recovery while reporting a
	// merchant transaction cannot be deleted and must be reconciled with support. When
	// status_reason says the provider refused retrieval before acceptance, no code was
	// issued and a later read retries. declined means the card network refused to
	// issue a code.
	//
	// Any of "requested", "pending_authorization", "ready", "consumed", "expired",
	// "declined", "recovery_required".
	Status KernelCardStateStatus `json:"status" api:"required"`
	// Informational registrable domain. Fill is locked to merchant_url's exact origin,
	// except that a single-use card fills on any https page of this registrable
	// domain.
	Domains []string `json:"domains"`
	// Whether payment_method_id can still fund this purchase. unavailable means the
	// method is being removed or awaits recovery, so authorization, fill and
	// confirmation are refused until it recovers. removed means the method was removed
	// from its wallet, so this purchase can no longer be paid; create a new purchase
	// with another method. Neither changes status, which still reports what already
	// happened to this purchase.
	//
	// Any of "available", "unavailable", "removed".
	FundingStatus KernelCardStateFundingStatus `json:"funding_status"`
	Masks         KernelCardStateMasks         `json:"masks"`
	// Wallet-scoped ID of the payment method funding this purchase. It is bound when
	// the purchase is created and never changes; purchases created before payment
	// methods could be selected report the wallet's default card, card.
	PaymentMethodID string `json:"payment_method_id"`
	StatusReason    string `json:"status_reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider        respjson.Field
		Source          respjson.Field
		Status          respjson.Field
		Domains         respjson.Field
		FundingStatus   respjson.Field
		Masks           respjson.Field
		PaymentMethodID respjson.Field
		StatusReason    respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r KernelCardState) RawJSON() string { return r.JSON.raw }
func (r *KernelCardState) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type KernelCardStateProvider string

const (
	KernelCardStateProviderKernel KernelCardStateProvider = "kernel"
)

// payment_method for a purchase funded by a wallet payment method; single_use_card
// for a card whose details were supplied with single_use_card.
type KernelCardStateSource string

const (
	KernelCardStateSourcePaymentMethod KernelCardStateSource = "payment_method"
	KernelCardStateSourceSingleUseCard KernelCardStateSource = "single_use_card"
)

// pending_authorization waits for cardholder approval on Visa purchases or fresh
// security-code collection on alias-mode purchases through the spend_approval
// action; an unused link expires after 30 minutes. Alias-mode cards become ready
// after collection and expire at the temporary security-code alias deadline, by
// default five or fifteen minutes later, depending on the card's storage backend.
// An expired alias purchase requires a new card. recovery_required means
// verification, approving the purchase or issuing the one-time code has an
// unresolved outcome. A server-classified initial attestation failure before
// intent dispatch may advertise restart_verification to prepare a fresh local
// verification link; this does not approve spending or replay any provider
// request. Unclassified legacy recovery and uncertain intent creation cannot
// restart. Kernel never approves again or issues another code for the item
// automatically. To continue, delete this card and create a new purchase; the
// cardholder approves the new purchase separately. Recovery while reporting a
// merchant transaction cannot be deleted and must be reconciled with support. When
// status_reason says the provider refused retrieval before acceptance, no code was
// issued and a later read retries. declined means the card network refused to
// issue a code.
type KernelCardStateStatus string

const (
	KernelCardStateStatusRequested            KernelCardStateStatus = "requested"
	KernelCardStateStatusPendingAuthorization KernelCardStateStatus = "pending_authorization"
	KernelCardStateStatusReady                KernelCardStateStatus = "ready"
	KernelCardStateStatusConsumed             KernelCardStateStatus = "consumed"
	KernelCardStateStatusExpired              KernelCardStateStatus = "expired"
	KernelCardStateStatusDeclined             KernelCardStateStatus = "declined"
	KernelCardStateStatusRecoveryRequired     KernelCardStateStatus = "recovery_required"
)

// Whether payment_method_id can still fund this purchase. unavailable means the
// method is being removed or awaits recovery, so authorization, fill and
// confirmation are refused until it recovers. removed means the method was removed
// from its wallet, so this purchase can no longer be paid; create a new purchase
// with another method. Neither changes status, which still reports what already
// happened to this purchase.
type KernelCardStateFundingStatus string

const (
	KernelCardStateFundingStatusAvailable   KernelCardStateFundingStatus = "available"
	KernelCardStateFundingStatusUnavailable KernelCardStateFundingStatus = "unavailable"
	KernelCardStateFundingStatusRemoved     KernelCardStateFundingStatus = "removed"
)

type KernelCardStateMasks struct {
	Brand string `json:"brand"`
	Last4 string `json:"last4"`
	// Last four digits of the network token presented to the merchant.
	TokenLast4  string            `json:"token_last4"`
	ExtraFields map[string]string `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Brand       respjson.Field
		Last4       respjson.Field
		TokenLast4  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r KernelCardStateMasks) RawJSON() string { return r.JSON.raw }
func (r *KernelCardStateMasks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One live purchase with a Kernel-enrolled card. Authorization obtains an agentic
// network token number, expiry and one-time 3-digit code. They are stored
// encrypted for the fill operation, which types them only on merchant_url's
// origin; the merchant's own checkout submits the payment. The one-time code is
// valid until the item's expires_at; fill and submit checkout before then.
// Mastercard purchases need no cardholder approval. A Visa purchase returns a
// spend_approval action: the cardholder approves it with a Visa passkey, and
// Kernel registers a Visa intent for one transaction up to the amount before
// issuing the code. For supported cards whose network cannot be enrolled for
// agentic tokens, authorize returns pending_authorization with a spend_approval
// action to collect a fresh security code in a hosted field. Once collected, the
// card is ready and can be filled before its expires_at, by default five or
// fifteen minutes after collection, depending on the card's storage backend. An
// expired card requires a new purchase. Fill types those details on merchant_url's
// origin. The amount, merchant_url and merchant_country are recorded but do not
// restrict payment requests sent by the browser. Card updates are not supported;
// delete and create a new item instead. With single_use_card the item is instead a
// single-use card whose details the caller supplies, such as a virtual card from
// its issuer. It is not funded by a payment method, is ready on creation, and
// supports only fill: Kernel stores the details encrypted, never returns them, and
// fills them on any https page whose registrable domain (state.domains) is
// merchant_url's, including its subdomains. Fill does not consume it. From
// expires_at it is expired and can no longer be filled; Kernel deletes its stored
// details shortly after expires_at. Deleting the card, its wallet or its vault
// deletes them immediately. amount, currency and the merchant fields are recorded
// but not enforced. Repeating the identical request returns the existing card; any
// other request with the same key returns 409, as does repeating it once the
// expired card's details have been deleted.
type KernelCardVaultItemSpec struct {
	// Integer amount in minor currency units (at most 1000000), bound to the one-time
	// code.
	Amount int64 `json:"amount" api:"required"`
	// ISO 4217 code. Supported: aud, brl, cad, chf, czk, dkk, eur, gbp, hkd, inr, jpy,
	// krw, mxn, nok, nzd, pln, sek, sgd, usd, zar.
	Currency     string `json:"currency" api:"required"`
	MerchantName string `json:"merchant_name" api:"required"`
	// Merchant checkout URL. Fill is allowed only on this URL's origin.
	MerchantURL string `json:"merchant_url" api:"required" format:"uri"`
	// Any of "kernel".
	Provider KernelCardVaultItemSpecProvider `json:"provider" api:"required"`
	// Key of the Kernel wallet item whose enrolled card pays.
	Wallet string `json:"wallet" api:"required"`
	// Single-use cards only. From this time the card is expired and can no longer be
	// filled; Kernel deletes its stored details shortly after. Deleting the card, its
	// wallet or its vault deletes them immediately. Defaults to 2 hours after
	// creation, capped at the end of the card's expiry month; a requested time must be
	// in the future, at most 24 hours after creation, and not after the end of the
	// card's expiry month. Returned in UTC.
	ExpiresAt time.Time `json:"expires_at" format:"date-time"`
	// Actual merchant category when known. Omit rather than invent a category.
	MerchantCategory string `json:"merchant_category"`
	// Actual merchant MCC when known. Omit rather than invent a code. 0000 is not
	// accepted.
	MerchantCategoryCode string `json:"merchant_category_code"`
	// The merchant's ISO 3166-1 alpha-2 country code. Required for Visa cards, whose
	// one-time code is issued for the merchant's country.
	MerchantCountry string `json:"merchant_country"`
	// Wallet-scoped payment method ID from the wallet's payment_methods expansion.
	// Omission selects the wallet's default card, ID card, for compatibility with
	// existing requests; it never falls back to another method, and a wallet without a
	// default card requires the ID. The purchase is bound to the method's enrolled
	// card and network token, so later operations cannot switch funding. Not allowed
	// with single_use_card.
	PaymentMethodID string `json:"payment_method_id"`
	// Details of a card the caller supplies, such as a single-use virtual card from
	// its issuer. Mutually exclusive with payment_method_id. The card details are
	// stored encrypted for fill and never returned; reads return only reference.
	// Kernel deletes them shortly after the card's expires_at; deleting the card, its
	// wallet or its vault deletes them immediately. A card whose expiry month has
	// ended is rejected.
	SingleUseCard KernelSingleUseCard `json:"single_use_card"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount               respjson.Field
		Currency             respjson.Field
		MerchantName         respjson.Field
		MerchantURL          respjson.Field
		Provider             respjson.Field
		Wallet               respjson.Field
		ExpiresAt            respjson.Field
		MerchantCategory     respjson.Field
		MerchantCategoryCode respjson.Field
		MerchantCountry      respjson.Field
		PaymentMethodID      respjson.Field
		SingleUseCard        respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r KernelCardVaultItemSpec) RawJSON() string { return r.JSON.raw }
func (r *KernelCardVaultItemSpec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this KernelCardVaultItemSpec to a KernelCardVaultItemSpecParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// KernelCardVaultItemSpecParam.Overrides()
func (r KernelCardVaultItemSpec) ToParam() KernelCardVaultItemSpecParam {
	return param.Override[KernelCardVaultItemSpecParam](json.RawMessage(r.RawJSON()))
}

type KernelCardVaultItemSpecProvider string

const (
	KernelCardVaultItemSpecProviderKernel KernelCardVaultItemSpecProvider = "kernel"
)

// One live purchase with a Kernel-enrolled card. Authorization obtains an agentic
// network token number, expiry and one-time 3-digit code. They are stored
// encrypted for the fill operation, which types them only on merchant_url's
// origin; the merchant's own checkout submits the payment. The one-time code is
// valid until the item's expires_at; fill and submit checkout before then.
// Mastercard purchases need no cardholder approval. A Visa purchase returns a
// spend_approval action: the cardholder approves it with a Visa passkey, and
// Kernel registers a Visa intent for one transaction up to the amount before
// issuing the code. For supported cards whose network cannot be enrolled for
// agentic tokens, authorize returns pending_authorization with a spend_approval
// action to collect a fresh security code in a hosted field. Once collected, the
// card is ready and can be filled before its expires_at, by default five or
// fifteen minutes after collection, depending on the card's storage backend. An
// expired card requires a new purchase. Fill types those details on merchant_url's
// origin. The amount, merchant_url and merchant_country are recorded but do not
// restrict payment requests sent by the browser. Card updates are not supported;
// delete and create a new item instead. With single_use_card the item is instead a
// single-use card whose details the caller supplies, such as a virtual card from
// its issuer. It is not funded by a payment method, is ready on creation, and
// supports only fill: Kernel stores the details encrypted, never returns them, and
// fills them on any https page whose registrable domain (state.domains) is
// merchant_url's, including its subdomains. Fill does not consume it. From
// expires_at it is expired and can no longer be filled; Kernel deletes its stored
// details shortly after expires_at. Deleting the card, its wallet or its vault
// deletes them immediately. amount, currency and the merchant fields are recorded
// but not enforced. Repeating the identical request returns the existing card; any
// other request with the same key returns 409, as does repeating it once the
// expired card's details have been deleted.
//
// The properties Amount, Currency, MerchantName, MerchantURL, Provider, Wallet are
// required.
type KernelCardVaultItemSpecParam struct {
	// Integer amount in minor currency units (at most 1000000), bound to the one-time
	// code.
	Amount int64 `json:"amount" api:"required"`
	// ISO 4217 code. Supported: aud, brl, cad, chf, czk, dkk, eur, gbp, hkd, inr, jpy,
	// krw, mxn, nok, nzd, pln, sek, sgd, usd, zar.
	Currency     string `json:"currency" api:"required"`
	MerchantName string `json:"merchant_name" api:"required"`
	// Merchant checkout URL. Fill is allowed only on this URL's origin.
	MerchantURL string `json:"merchant_url" api:"required" format:"uri"`
	// Any of "kernel".
	Provider KernelCardVaultItemSpecProvider `json:"provider,omitzero" api:"required"`
	// Key of the Kernel wallet item whose enrolled card pays.
	Wallet string `json:"wallet" api:"required"`
	// Single-use cards only. From this time the card is expired and can no longer be
	// filled; Kernel deletes its stored details shortly after. Deleting the card, its
	// wallet or its vault deletes them immediately. Defaults to 2 hours after
	// creation, capped at the end of the card's expiry month; a requested time must be
	// in the future, at most 24 hours after creation, and not after the end of the
	// card's expiry month. Returned in UTC.
	ExpiresAt param.Opt[time.Time] `json:"expires_at,omitzero" format:"date-time"`
	// Actual merchant category when known. Omit rather than invent a category.
	MerchantCategory param.Opt[string] `json:"merchant_category,omitzero"`
	// Actual merchant MCC when known. Omit rather than invent a code. 0000 is not
	// accepted.
	MerchantCategoryCode param.Opt[string] `json:"merchant_category_code,omitzero"`
	// The merchant's ISO 3166-1 alpha-2 country code. Required for Visa cards, whose
	// one-time code is issued for the merchant's country.
	MerchantCountry param.Opt[string] `json:"merchant_country,omitzero"`
	// Wallet-scoped payment method ID from the wallet's payment_methods expansion.
	// Omission selects the wallet's default card, ID card, for compatibility with
	// existing requests; it never falls back to another method, and a wallet without a
	// default card requires the ID. The purchase is bound to the method's enrolled
	// card and network token, so later operations cannot switch funding. Not allowed
	// with single_use_card.
	PaymentMethodID param.Opt[string] `json:"payment_method_id,omitzero"`
	// Details of a card the caller supplies, such as a single-use virtual card from
	// its issuer. Mutually exclusive with payment_method_id. The card details are
	// stored encrypted for fill and never returned; reads return only reference.
	// Kernel deletes them shortly after the card's expires_at; deleting the card, its
	// wallet or its vault deletes them immediately. A card whose expiry month has
	// ended is rejected.
	SingleUseCard KernelSingleUseCardParam `json:"single_use_card,omitzero"`
	paramObj
}

func (r KernelCardVaultItemSpecParam) MarshalJSON() (data []byte, err error) {
	type shadow KernelCardVaultItemSpecParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *KernelCardVaultItemSpecParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type KernelCredentialVaultItemSpec struct {
	// Ordered field definitions rendered in this order by credential collection forms.
	Fields []CredentialVaultFieldDefinition `json:"fields" api:"required"`
	// Any of "kernel".
	Provider KernelCredentialVaultItemSpecProvider `json:"provider" api:"required"`
	// Recognizable site or service name displayed verbatim as the form title, without
	// suffixes such as sign-in credentials. Display text only, not an enforced
	// destination policy.
	Description string `json:"description"`
	// Hostname of the site this login is for, shown on collection pages and link
	// previews. Display text only, not an enforced destination policy.
	Domain string `json:"domain"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Fields      respjson.Field
		Provider    respjson.Field
		Description respjson.Field
		Domain      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r KernelCredentialVaultItemSpec) RawJSON() string { return r.JSON.raw }
func (r *KernelCredentialVaultItemSpec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type KernelCredentialVaultItemSpecProvider string

const (
	KernelCredentialVaultItemSpecProviderKernel KernelCredentialVaultItemSpecProvider = "kernel"
)

// Credential fields are for login and other non-payment credentials. Do not store,
// collect, or fill credit card data in credential items. Use wallet,
// payment_request and card item types for credit cards and payment checkout
// instead. Field order is preserved in the user-facing collection form, so list
// fields in the same top-to-bottom order as the website.
//
// The properties Fields, Provider are required.
type KernelCredentialVaultItemSpecInputParam struct {
	// Ordered field definitions. Use the website's top-to-bottom field order; the
	// collection form renders this order unchanged.
	Fields []CredentialVaultFieldInputParam `json:"fields,omitzero" api:"required"`
	// Any of "kernel".
	Provider KernelCredentialVaultItemSpecInputProvider `json:"provider,omitzero" api:"required"`
	// The site's recognizable display name, used verbatim as the user-facing form
	// title (for example, Hacker News). Use only the site or service name; do not
	// append sign-in, login, credentials, or task instructions. This is display text,
	// not an enforced destination policy. At most 16 KiB in UTF-8 bytes.
	Description param.Opt[string] `json:"description,omitzero"`
	// Hostname of the site this login is for, such as rippling.com, without a scheme
	// or path. Collection pages and link previews show the site's icon and domain.
	// Setting it also puts the domain in the collection link's query string
	// (/collect?d=<domain>#token=...), where anyone with the link can read it without
	// the token. Display text only, not an enforced destination policy.
	Domain param.Opt[string] `json:"domain,omitzero"`
	paramObj
}

func (r KernelCredentialVaultItemSpecInputParam) MarshalJSON() (data []byte, err error) {
	type shadow KernelCredentialVaultItemSpecInputParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *KernelCredentialVaultItemSpecInputParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type KernelCredentialVaultItemSpecInputProvider string

const (
	KernelCredentialVaultItemSpecInputProviderKernel KernelCredentialVaultItemSpecInputProvider = "kernel"
)

type KernelCredentialVaultItemState struct {
	// Exactly one entry for each declared field.
	Fields map[string]CredentialVaultFieldState `json:"fields" api:"required"`
	// Any of "kernel".
	Provider KernelCredentialVaultItemStateProvider `json:"provider" api:"required"`
	// Ready means all required fields have values, not that a login succeeded.
	// Optional fields may remain unset.
	//
	// Any of "pending_collection", "ready".
	Status KernelCredentialVaultItemStateStatus `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Fields      respjson.Field
		Provider    respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r KernelCredentialVaultItemState) RawJSON() string { return r.JSON.raw }
func (r *KernelCredentialVaultItemState) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type KernelCredentialVaultItemStateProvider string

const (
	KernelCredentialVaultItemStateProviderKernel KernelCredentialVaultItemStateProvider = "kernel"
)

// Ready means all required fields have values, not that a login succeeded.
// Optional fields may remain unset.
type KernelCredentialVaultItemStateStatus string

const (
	KernelCredentialVaultItemStateStatusPendingCollection KernelCredentialVaultItemStateStatus = "pending_collection"
	KernelCredentialVaultItemStateStatusReady             KernelCredentialVaultItemStateStatus = "ready"
)

// One live purchase funded by the Kernel wallet payment method named by
// payment_method_id. The method must be active and eligible when the request is
// created. The purchase is bound to that method; later operations cannot switch
// funding, and removing the method makes the purchase unusable rather than moving
// it to another card. Approval, issuance, fill and the alias fallback behave as
// described for KernelCardVaultItemSpec.
type KernelPaymentRequestVaultItemSpec struct {
	// Integer amount in minor currency units (at most 1000000), bound to the one-time
	// code.
	Amount int64 `json:"amount" api:"required"`
	// ISO 4217 code. Supported: aud, brl, cad, chf, czk, dkk, eur, gbp, hkd, inr, jpy,
	// krw, mxn, nok, nzd, pln, sek, sgd, usd, zar.
	Currency     string `json:"currency" api:"required"`
	MerchantName string `json:"merchant_name" api:"required"`
	// Merchant checkout URL. Fill is allowed only on this URL's origin.
	MerchantURL string `json:"merchant_url" api:"required" format:"uri"`
	// Payment method ID from the wallet's payment_methods expansion.
	PaymentMethodID string `json:"payment_method_id" api:"required"`
	// Any of "kernel".
	Provider KernelPaymentRequestVaultItemSpecProvider `json:"provider" api:"required"`
	// Key of the Kernel wallet item that owns the payment method.
	Wallet string `json:"wallet" api:"required"`
	// Actual merchant category when known. Omit rather than invent a category.
	MerchantCategory string `json:"merchant_category"`
	// Actual merchant MCC when known. Omit rather than invent a code. 0000 is not
	// accepted.
	MerchantCategoryCode string `json:"merchant_category_code"`
	// The merchant's ISO 3166-1 alpha-2 country code. Required for Visa cards, whose
	// one-time code is issued for the merchant's country.
	MerchantCountry string `json:"merchant_country"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount               respjson.Field
		Currency             respjson.Field
		MerchantName         respjson.Field
		MerchantURL          respjson.Field
		PaymentMethodID      respjson.Field
		Provider             respjson.Field
		Wallet               respjson.Field
		MerchantCategory     respjson.Field
		MerchantCategoryCode respjson.Field
		MerchantCountry      respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r KernelPaymentRequestVaultItemSpec) RawJSON() string { return r.JSON.raw }
func (r *KernelPaymentRequestVaultItemSpec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this KernelPaymentRequestVaultItemSpec to a
// KernelPaymentRequestVaultItemSpecParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// KernelPaymentRequestVaultItemSpecParam.Overrides()
func (r KernelPaymentRequestVaultItemSpec) ToParam() KernelPaymentRequestVaultItemSpecParam {
	return param.Override[KernelPaymentRequestVaultItemSpecParam](json.RawMessage(r.RawJSON()))
}

type KernelPaymentRequestVaultItemSpecProvider string

const (
	KernelPaymentRequestVaultItemSpecProviderKernel KernelPaymentRequestVaultItemSpecProvider = "kernel"
)

// One live purchase funded by the Kernel wallet payment method named by
// payment_method_id. The method must be active and eligible when the request is
// created. The purchase is bound to that method; later operations cannot switch
// funding, and removing the method makes the purchase unusable rather than moving
// it to another card. Approval, issuance, fill and the alias fallback behave as
// described for KernelCardVaultItemSpec.
//
// The properties Amount, Currency, MerchantName, MerchantURL, PaymentMethodID,
// Provider, Wallet are required.
type KernelPaymentRequestVaultItemSpecParam struct {
	// Integer amount in minor currency units (at most 1000000), bound to the one-time
	// code.
	Amount int64 `json:"amount" api:"required"`
	// ISO 4217 code. Supported: aud, brl, cad, chf, czk, dkk, eur, gbp, hkd, inr, jpy,
	// krw, mxn, nok, nzd, pln, sek, sgd, usd, zar.
	Currency     string `json:"currency" api:"required"`
	MerchantName string `json:"merchant_name" api:"required"`
	// Merchant checkout URL. Fill is allowed only on this URL's origin.
	MerchantURL string `json:"merchant_url" api:"required" format:"uri"`
	// Payment method ID from the wallet's payment_methods expansion.
	PaymentMethodID string `json:"payment_method_id" api:"required"`
	// Any of "kernel".
	Provider KernelPaymentRequestVaultItemSpecProvider `json:"provider,omitzero" api:"required"`
	// Key of the Kernel wallet item that owns the payment method.
	Wallet string `json:"wallet" api:"required"`
	// Actual merchant category when known. Omit rather than invent a category.
	MerchantCategory param.Opt[string] `json:"merchant_category,omitzero"`
	// Actual merchant MCC when known. Omit rather than invent a code. 0000 is not
	// accepted.
	MerchantCategoryCode param.Opt[string] `json:"merchant_category_code,omitzero"`
	// The merchant's ISO 3166-1 alpha-2 country code. Required for Visa cards, whose
	// one-time code is issued for the merchant's country.
	MerchantCountry param.Opt[string] `json:"merchant_country,omitzero"`
	paramObj
}

func (r KernelPaymentRequestVaultItemSpecParam) MarshalJSON() (data []byte, err error) {
	type shadow KernelPaymentRequestVaultItemSpecParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *KernelPaymentRequestVaultItemSpecParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Details of a card the caller supplies, such as a single-use virtual card from
// its issuer. Mutually exclusive with payment_method_id. The card details are
// stored encrypted for fill and never returned; reads return only reference.
// Kernel deletes them shortly after the card's expires_at; deleting the card, its
// wallet or its vault deletes them immediately. A card whose expiry month has
// ended is rejected.
type KernelSingleUseCard struct {
	Cvc      string `json:"cvc" api:"required"`
	ExpMonth string `json:"exp_month" api:"required"`
	ExpYear  string `json:"exp_year" api:"required"`
	// Card number; must pass the Luhn check.
	Number string `json:"number" api:"required"`
	// Billing address filled with the billing\_\* fill fields. Never returned.
	BillingAddress SingleUseCardBillingAddress `json:"billing_address"`
	// Cardholder name, filled as billing_name.
	Name string `json:"name"`
	// The caller's identifier for the card, such as the issuer's card ID. Returned
	// unchanged on reads.
	Reference string `json:"reference"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cvc            respjson.Field
		ExpMonth       respjson.Field
		ExpYear        respjson.Field
		Number         respjson.Field
		BillingAddress respjson.Field
		Name           respjson.Field
		Reference      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r KernelSingleUseCard) RawJSON() string { return r.JSON.raw }
func (r *KernelSingleUseCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this KernelSingleUseCard to a KernelSingleUseCardParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// KernelSingleUseCardParam.Overrides()
func (r KernelSingleUseCard) ToParam() KernelSingleUseCardParam {
	return param.Override[KernelSingleUseCardParam](json.RawMessage(r.RawJSON()))
}

// Details of a card the caller supplies, such as a single-use virtual card from
// its issuer. Mutually exclusive with payment_method_id. The card details are
// stored encrypted for fill and never returned; reads return only reference.
// Kernel deletes them shortly after the card's expires_at; deleting the card, its
// wallet or its vault deletes them immediately. A card whose expiry month has
// ended is rejected.
//
// The properties Cvc, ExpMonth, ExpYear, Number are required.
type KernelSingleUseCardParam struct {
	Cvc      string `json:"cvc" api:"required"`
	ExpMonth string `json:"exp_month" api:"required"`
	ExpYear  string `json:"exp_year" api:"required"`
	// Card number; must pass the Luhn check.
	Number string `json:"number" api:"required"`
	// Cardholder name, filled as billing_name.
	Name param.Opt[string] `json:"name,omitzero"`
	// The caller's identifier for the card, such as the issuer's card ID. Returned
	// unchanged on reads.
	Reference param.Opt[string] `json:"reference,omitzero"`
	// Billing address filled with the billing\_\* fill fields. Never returned.
	BillingAddress SingleUseCardBillingAddressParam `json:"billing_address,omitzero"`
	paramObj
}

func (r KernelSingleUseCardParam) MarshalJSON() (data []byte, err error) {
	type shadow KernelSingleUseCardParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *KernelSingleUseCardParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type KernelWalletState struct {
	// Any of "kernel".
	Provider KernelWalletStateProvider `json:"provider" api:"required"`
	// connected means the wallet is usable. New wallets are created connected and
	// empty. A wallet holds zero or more cards as payment methods, added with
	// add_payment_method, removed with remove_payment_method and listed by the
	// payment_methods expansion; each can pay once it reports
	// capabilities.single_use_card.eligible. A wallet with no cards, before its first
	// card or after its last is removed, is still connected. A wallet created before
	// cards were added with add_payment_method holds a default card, ID card; while
	// that card's enrollment is pending, its card_enrollment action is on the card in
	// the payment_methods expansion, not on the wallet. pending_authorization,
	// degraded and reconnect_required appear only on a wallet created before cards
	// were payment methods and not yet upgraded. Reads preserve its stored state until
	// the operator upgrade; payment and deletion requests are refused until then.
	//
	// Any of "pending_authorization", "connected", "reconnect_required", "degraded".
	Status       KernelWalletStateStatus `json:"status" api:"required"`
	StatusReason string                  `json:"status_reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider     respjson.Field
		Status       respjson.Field
		StatusReason respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r KernelWalletState) RawJSON() string { return r.JSON.raw }
func (r *KernelWalletState) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type KernelWalletStateProvider string

const (
	KernelWalletStateProviderKernel KernelWalletStateProvider = "kernel"
)

// connected means the wallet is usable. New wallets are created connected and
// empty. A wallet holds zero or more cards as payment methods, added with
// add_payment_method, removed with remove_payment_method and listed by the
// payment_methods expansion; each can pay once it reports
// capabilities.single_use_card.eligible. A wallet with no cards, before its first
// card or after its last is removed, is still connected. A wallet created before
// cards were added with add_payment_method holds a default card, ID card; while
// that card's enrollment is pending, its card_enrollment action is on the card in
// the payment_methods expansion, not on the wallet. pending_authorization,
// degraded and reconnect_required appear only on a wallet created before cards
// were payment methods and not yet upgraded. Reads preserve its stored state until
// the operator upgrade; payment and deletion requests are refused until then.
type KernelWalletStateStatus string

const (
	KernelWalletStateStatusPendingAuthorization KernelWalletStateStatus = "pending_authorization"
	KernelWalletStateStatusConnected            KernelWalletStateStatus = "connected"
	KernelWalletStateStatusReconnectRequired    KernelWalletStateStatus = "reconnect_required"
	KernelWalletStateStatusDegraded             KernelWalletStateStatus = "degraded"
)

// Cards stored with Kernel-managed credentials, each a payment method of the
// wallet. Creation returns a connected wallet with no cards and no action. Add
// each card with the add*payment_method operation, which returns a card_enrollment
// action: the cardholder enters the card and their email on a Kernel-hosted page.
// Kernel then enrolls each card for an agentic network token when the issuer
// supports it. The card number never reaches Kernel. The connected wallet's
// payment_methods expansion lists the cards; capabilities.single_use_card.eligible
// is false, with a network_token*\* reason, until the card has a network token,
// and authorize returns 400 for such a card unless Kernel supports checkout
// delivery without a network token for that card. In that case, fill types the
// checkout details. Visa purchases require the cardholder to complete a
// spend_approval action before Kernel issues a one-time code; Mastercard purchases
// need no hosted approval.
type KernelWalletVaultItemSpec struct {
	// Any of "kernel".
	Provider KernelWalletVaultItemSpecProvider `json:"provider" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r KernelWalletVaultItemSpec) RawJSON() string { return r.JSON.raw }
func (r *KernelWalletVaultItemSpec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this KernelWalletVaultItemSpec to a
// KernelWalletVaultItemSpecParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// KernelWalletVaultItemSpecParam.Overrides()
func (r KernelWalletVaultItemSpec) ToParam() KernelWalletVaultItemSpecParam {
	return param.Override[KernelWalletVaultItemSpecParam](json.RawMessage(r.RawJSON()))
}

type KernelWalletVaultItemSpecProvider string

const (
	KernelWalletVaultItemSpecProviderKernel KernelWalletVaultItemSpecProvider = "kernel"
)

// Cards stored with Kernel-managed credentials, each a payment method of the
// wallet. Creation returns a connected wallet with no cards and no action. Add
// each card with the add*payment_method operation, which returns a card_enrollment
// action: the cardholder enters the card and their email on a Kernel-hosted page.
// Kernel then enrolls each card for an agentic network token when the issuer
// supports it. The card number never reaches Kernel. The connected wallet's
// payment_methods expansion lists the cards; capabilities.single_use_card.eligible
// is false, with a network_token*\* reason, until the card has a network token,
// and authorize returns 400 for such a card unless Kernel supports checkout
// delivery without a network token for that card. In that case, fill types the
// checkout details. Visa purchases require the cardholder to complete a
// spend_approval action before Kernel issues a one-time code; Mastercard purchases
// need no hosted approval.
//
// The property Provider is required.
type KernelWalletVaultItemSpecParam struct {
	// Any of "kernel".
	Provider KernelWalletVaultItemSpecProvider `json:"provider,omitzero" api:"required"`
	paramObj
}

func (r KernelWalletVaultItemSpecParam) MarshalJSON() (data []byte, err error) {
	type shadow KernelWalletVaultItemSpecParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *KernelWalletVaultItemSpecParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Get the Link page where the user sets up Link balance, adds money to it, and
// chooses an approval threshold for this wallet's Link client. Kernel does not yet
// create spend requests under that approval policy, so cards from this wallet
// still require the user's approval even when they are paid from the balance.
// Available on connected Link wallets. Kernel first reads Link's user info and
// returns 409 unless Link reports eligible_for_balance as true, which depends on
// both the user and the wallet's Link client. Both amounts are suggestions the
// page prefills; the user makes the final choice. Send only what needs to change:
// desired_balance_amount to ask for money to be added, desired_transaction_limit
// to set or change the threshold, or both for first-time setup.
//
// The property Type is required.
type LinkBalanceSetupVaultItemOperationRequestParam struct {
	// Any of "link_balance_setup".
	Type LinkBalanceSetupVaultItemOperationRequestType `json:"type,omitzero" api:"required"`
	// Balance, in cents, the user should end up with. The page prefills the amount to
	// add to reach it and skips adding money when the balance already covers it. Whole
	// dollars only. Link refuses links that ask the user to add more than $150 at
	// once.
	DesiredBalanceAmount param.Opt[int64] `json:"desired_balance_amount,omitzero"`
	// Approval threshold, in cents, to prefill. Link skips approval only for spend
	// requests created under its approval policy, which Kernel cards do not use yet.
	// Whole dollars, at most $500 because a single spend request cannot exceed $500.
	// When set the page always shows the threshold step; when omitted it skips it.
	DesiredTransactionLimit param.Opt[int64] `json:"desired_transaction_limit,omitzero"`
	paramObj
}

func (r LinkBalanceSetupVaultItemOperationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow LinkBalanceSetupVaultItemOperationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *LinkBalanceSetupVaultItemOperationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LinkBalanceSetupVaultItemOperationRequestType string

const (
	LinkBalanceSetupVaultItemOperationRequestTypeLinkBalanceSetup LinkBalanceSetupVaultItemOperationRequestType = "link_balance_setup"
)

// Share url with the user; only the user can complete the page. It does not expire
// and is the same for first-time setup, adding money and changing the threshold.
// Observe the result through the payment_methods expansion (a method with type
// balance and its balance.available) rather than assuming the user finished.
type LinkBalanceSetupVaultItemOperationResult struct {
	// Any of "link_balance_setup".
	Type LinkBalanceSetupVaultItemOperationResultType `json:"type" api:"required"`
	URL  string                                       `json:"url" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LinkBalanceSetupVaultItemOperationResult) RawJSON() string { return r.JSON.raw }
func (r *LinkBalanceSetupVaultItemOperationResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LinkBalanceSetupVaultItemOperationResultType string

const (
	LinkBalanceSetupVaultItemOperationResultTypeLinkBalanceSetup LinkBalanceSetupVaultItemOperationResultType = "link_balance_setup"
)

// One entry of Link's `GET /shipping_addresses` response, passed through as Link
// reports it. Kernel never stores it.
type LinkShippingAddress struct {
	// Link shipping address ID.
	ID        string `json:"id" api:"required"`
	IsDefault bool   `json:"is_default" api:"required"`
	Nickname  string `json:"nickname" api:"required"`
	// Link's nullable postal address fields. Omitted from the shipping address when
	// Link reports null.
	Address LinkShippingAddressAddress `json:"address"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		IsDefault   respjson.Field
		Nickname    respjson.Field
		Address     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LinkShippingAddress) RawJSON() string { return r.JSON.raw }
func (r *LinkShippingAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Link's nullable postal address fields. Omitted from the shipping address when
// Link reports null.
type LinkShippingAddressAddress struct {
	// State, province or region.
	AdministrativeArea string `json:"administrative_area" api:"required"`
	CountryCode        string `json:"country_code" api:"required"`
	DependentLocality  string `json:"dependent_locality" api:"required"`
	Line1              string `json:"line_1" api:"required"`
	Line2              string `json:"line_2" api:"required"`
	// City or town.
	Locality    string `json:"locality" api:"required"`
	Name        string `json:"name" api:"required"`
	PostalCode  string `json:"postal_code" api:"required"`
	SortingCode string `json:"sorting_code" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AdministrativeArea respjson.Field
		CountryCode        respjson.Field
		DependentLocality  respjson.Field
		Line1              respjson.Field
		Line2              respjson.Field
		Locality           respjson.Field
		Name               respjson.Field
		PostalCode         respjson.Field
		SortingCode        respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LinkShippingAddressAddress) RawJSON() string { return r.JSON.raw }
func (r *LinkShippingAddressAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Link's `GET /userinfo` response for the connected wallet, passed through as Link
// reports it when the `link_user_info` expansion is requested. Kernel never stores
// it. Null fields are null at Link; omitted fields were not reported. Amounts are
// in the minor unit of `default_spend_request_currency`.
type LinkUserInfo struct {
	// Stable Link user ID.
	ID        string `json:"id" api:"required"`
	Email     string `json:"email" api:"required"`
	FirstName string `json:"first_name" api:"required"`
	LastName  string `json:"last_name" api:"required"`
	Name      string `json:"name" api:"required"`
	Phone     string `json:"phone" api:"required"`
	// The Link user's postal address. Omitted when Link reports none.
	Address LinkUserInfoAddress `json:"address"`
	// Link's agent wallet spend limits, per transaction and over rolling periods.
	AgentWalletSpendLimits LinkUserInfoAgentWalletSpendLimits `json:"agent_wallet_spend_limits"`
	// Verification Link requires from the user before the agent wallet can spend.
	AgentWalletStepUp LinkUserInfoAgentWalletStepUp `json:"agent_wallet_step_up"`
	// Lowercase ISO currency Link applies to a spend request created without one.
	DefaultSpendRequestCurrency string `json:"default_spend_request_currency"`
	// Whether the user can fund purchases from a Link balance.
	EligibleForBalance bool `json:"eligible_for_balance"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                          respjson.Field
		Email                       respjson.Field
		FirstName                   respjson.Field
		LastName                    respjson.Field
		Name                        respjson.Field
		Phone                       respjson.Field
		Address                     respjson.Field
		AgentWalletSpendLimits      respjson.Field
		AgentWalletStepUp           respjson.Field
		DefaultSpendRequestCurrency respjson.Field
		EligibleForBalance          respjson.Field
		ExtraFields                 map[string]respjson.Field
		raw                         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LinkUserInfo) RawJSON() string { return r.JSON.raw }
func (r *LinkUserInfo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Link user's postal address. Omitted when Link reports none.
type LinkUserInfoAddress struct {
	City       string `json:"city" api:"required"`
	Country    string `json:"country" api:"required"`
	Line1      string `json:"line1" api:"required"`
	Line2      string `json:"line2" api:"required"`
	PostalCode string `json:"postal_code" api:"required"`
	State      string `json:"state" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City        respjson.Field
		Country     respjson.Field
		Line1       respjson.Field
		Line2       respjson.Field
		PostalCode  respjson.Field
		State       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LinkUserInfoAddress) RawJSON() string { return r.JSON.raw }
func (r *LinkUserInfoAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Link's agent wallet spend limits, per transaction and over rolling periods.
type LinkUserInfoAgentWalletSpendLimits struct {
	Daily          LinkUserInfoAgentWalletSpendLimitsDaily          `json:"daily" api:"required"`
	PerTransaction LinkUserInfoAgentWalletSpendLimitsPerTransaction `json:"per_transaction" api:"required"`
	ThirtyDay      LinkUserInfoAgentWalletSpendLimitsThirtyDay      `json:"thirty_day" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Daily          respjson.Field
		PerTransaction respjson.Field
		ThirtyDay      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LinkUserInfoAgentWalletSpendLimits) RawJSON() string { return r.JSON.raw }
func (r *LinkUserInfoAgentWalletSpendLimits) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LinkUserInfoAgentWalletSpendLimitsDaily struct {
	// Null means unlimited.
	Limit int64 `json:"limit" api:"required"`
	// Amount still available in the rolling period; null means unlimited.
	Remaining int64 `json:"remaining" api:"required"`
	// Amount already spent in the rolling period.
	Used int64 `json:"used" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		Remaining   respjson.Field
		Used        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LinkUserInfoAgentWalletSpendLimitsDaily) RawJSON() string { return r.JSON.raw }
func (r *LinkUserInfoAgentWalletSpendLimitsDaily) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LinkUserInfoAgentWalletSpendLimitsPerTransaction struct {
	// Null means unlimited.
	Limit int64 `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LinkUserInfoAgentWalletSpendLimitsPerTransaction) RawJSON() string { return r.JSON.raw }
func (r *LinkUserInfoAgentWalletSpendLimitsPerTransaction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LinkUserInfoAgentWalletSpendLimitsThirtyDay struct {
	// Null means unlimited.
	Limit int64 `json:"limit" api:"required"`
	// Amount still available in the rolling period; null means unlimited.
	Remaining int64 `json:"remaining" api:"required"`
	// Amount already spent in the rolling period.
	Used int64 `json:"used" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		Remaining   respjson.Field
		Used        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LinkUserInfoAgentWalletSpendLimitsThirtyDay) RawJSON() string { return r.JSON.raw }
func (r *LinkUserInfoAgentWalletSpendLimitsThirtyDay) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Verification Link requires from the user before the agent wallet can spend.
type LinkUserInfoAgentWalletStepUp struct {
	// URL where the user completes verification; null when no action is available.
	ActionURL string `json:"action_url" api:"required"`
	// Link status such as not_required, ssn_verification, identity_verification,
	// contact_support or complete.
	Status string `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ActionURL   respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LinkUserInfoAgentWalletStepUp) RawJSON() string { return r.JSON.raw }
func (r *LinkUserInfoAgentWalletStepUp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ManagedAuthCredentialVaultField struct {
	// Text, email, password, and totp have form inputs; passkey does not and is
	// omitted from both Kernel-hosted and customer React forms. Password, totp, and
	// passkey must be sensitive. A totp value is an RFC 4648 Base32 generator seed
	// (case-insensitive, optional trailing padding), not a current code. Through the
	// item API it must be canonical Base32; reject invalid or empty decoded seeds. A
	// form takes the authenticator setup key a site shows (spaces and dashes allowed)
	// or its otpauth://totp link, accepts 16 to 103 Base32 characters, and requires a
	// current code from the user's authenticator app before saving it. Browser fill
	// generates an RFC 6238 code at execution time using HMAC-SHA1, 6 digits, and a
	// 30-second period. Preserve leading zeros; never fill the seed. Custom
	// algorithms, digits, and periods are unsupported, and forms reject otpauth links
	// that request them or HOTP. A passkey value is a JSON-encoded FIDO Credential
	// Exchange Format passkey object with unpadded base64url `credentialId`,
	// `userHandle` (at most 64 bytes), and `key` (a PKCS#8 ECDSA P-256 private key), a
	// lowercase `rpId` domain, and optional `username` and `userDisplayName`. Other
	// CXF members are ignored. Passkeys are never filled into pages; use arm_passkey
	// to sign in with one and register_passkey to create one.
	//
	// Any of "text", "email", "password", "totp", "passkey".
	Type CredentialVaultFieldType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ManagedAuthCredentialVaultField) RawJSON() string { return r.JSON.raw }
func (r *ManagedAuthCredentialVaultField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ManagedAuthCredentialVaultItemSpec struct {
	// ID of the managed auth connection whose saved credential this item reads. List
	// connections with `GET /auth/connections`.
	ConnectionID string `json:"connection_id" api:"required"`
	// Any of "managed_auth".
	Provider ManagedAuthCredentialVaultItemSpecProvider `json:"provider" api:"required"`
	// Display text supplied when the item was created. Omitted when none was given.
	Description string `json:"description"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConnectionID respjson.Field
		Provider     respjson.Field
		Description  respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ManagedAuthCredentialVaultItemSpec) RawJSON() string { return r.JSON.raw }
func (r *ManagedAuthCredentialVaultItemSpec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ManagedAuthCredentialVaultItemSpecProvider string

const (
	ManagedAuthCredentialVaultItemSpecProviderManagedAuth ManagedAuthCredentialVaultItemSpecProvider = "managed_auth"
)

// A credential backed by a managed auth connection. The item stores no values: it
// reads the connection's saved credential at fill time, so updates made through
// managed auth apply immediately. The connection must be in the vault's project
// and hold a saved Kernel credential. The check is the saved credential, not
// connection status: a connection that needs re-authentication qualifies, and an
// authenticated one without a saved credential does not. Returns 404 for an
// unknown connection, and 409 when the connection is in another project, has no
// saved credential yet, or uses an external credential provider such as 1Password.
// No collection form is offered; managed auth collects the login.
//
// The properties ConnectionID, Provider are required.
type ManagedAuthCredentialVaultItemSpecInputParam struct {
	// ID of the managed auth connection whose saved credential this item reads. List
	// connections with `GET /auth/connections`.
	ConnectionID string `json:"connection_id" api:"required"`
	// Any of "managed_auth".
	Provider ManagedAuthCredentialVaultItemSpecInputProvider `json:"provider,omitzero" api:"required"`
	// Optional display text for the item, such as the site or service name. Set at
	// creation and cannot be changed later; repeating the request with a different
	// description returns 409. At most 16 KiB in UTF-8 bytes.
	Description param.Opt[string] `json:"description,omitzero"`
	paramObj
}

func (r ManagedAuthCredentialVaultItemSpecInputParam) MarshalJSON() (data []byte, err error) {
	type shadow ManagedAuthCredentialVaultItemSpecInputParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ManagedAuthCredentialVaultItemSpecInputParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ManagedAuthCredentialVaultItemSpecInputProvider string

const (
	ManagedAuthCredentialVaultItemSpecInputProviderManagedAuth ManagedAuthCredentialVaultItemSpecInputProvider = "managed_auth"
)

type ManagedAuthCredentialVaultItemState struct {
	// Any of "managed_auth".
	Provider ManagedAuthCredentialVaultItemStateProvider `json:"provider" api:"required"`
	// Items are created ready, which means the connection has a saved Kernel
	// credential that stores values or a TOTP seed (what has_values or has_totp_secret
	// report on credentials), not that a login succeeded. Unavailable means it no
	// longer does; such items advertise no operations.
	//
	// Any of "ready", "unavailable".
	Status ManagedAuthCredentialVaultItemStateStatus `json:"status" api:"required"`
	// One entry per non-empty value on the connection's saved credential, keyed by the
	// field name to use in fill bindings. Included on single-item responses (create
	// and get) and omitted from list responses, like `value_keys` on credentials.
	// Empty when unavailable or when every stored value is empty. A stored value named
	// totp_secret is never listed or filled. Values are never returned. A totp entry
	// is present when the credential has a TOTP seed; fill writes a generated code for
	// it. Entries follow the connection's credential.
	Fields map[string]ManagedAuthCredentialVaultField `json:"fields"`
	// Present when status is unavailable. connection_not_found means the connection
	// was deleted. no_credential means the connection's credential was deleted or
	// emptied after the item was created. external_credential means the connection was
	// moved to an external credential provider.
	//
	// Any of "connection_not_found", "no_credential", "external_credential".
	StatusReason ManagedAuthCredentialVaultItemStateStatusReason `json:"status_reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider     respjson.Field
		Status       respjson.Field
		Fields       respjson.Field
		StatusReason respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ManagedAuthCredentialVaultItemState) RawJSON() string { return r.JSON.raw }
func (r *ManagedAuthCredentialVaultItemState) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ManagedAuthCredentialVaultItemStateProvider string

const (
	ManagedAuthCredentialVaultItemStateProviderManagedAuth ManagedAuthCredentialVaultItemStateProvider = "managed_auth"
)

// Items are created ready, which means the connection has a saved Kernel
// credential that stores values or a TOTP seed (what has_values or has_totp_secret
// report on credentials), not that a login succeeded. Unavailable means it no
// longer does; such items advertise no operations.
type ManagedAuthCredentialVaultItemStateStatus string

const (
	ManagedAuthCredentialVaultItemStateStatusReady       ManagedAuthCredentialVaultItemStateStatus = "ready"
	ManagedAuthCredentialVaultItemStateStatusUnavailable ManagedAuthCredentialVaultItemStateStatus = "unavailable"
)

// Present when status is unavailable. connection_not_found means the connection
// was deleted. no_credential means the connection's credential was deleted or
// emptied after the item was created. external_credential means the connection was
// moved to an external credential provider.
type ManagedAuthCredentialVaultItemStateStatusReason string

const (
	ManagedAuthCredentialVaultItemStateStatusReasonConnectionNotFound ManagedAuthCredentialVaultItemStateStatusReason = "connection_not_found"
	ManagedAuthCredentialVaultItemStateStatusReasonNoCredential       ManagedAuthCredentialVaultItemStateStatusReason = "no_credential"
	ManagedAuthCredentialVaultItemStateStatusReasonExternalCredential ManagedAuthCredentialVaultItemStateStatusReason = "external_credential"
)

type OnePasswordCredentialAccountSpec struct {
	Authorization OnePasswordCredentialAccountSpecAuthorization `json:"authorization" api:"required"`
	// Any of "1password".
	Provider OnePasswordCredentialAccountSpecProvider `json:"provider" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Authorization respjson.Field
		Provider      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordCredentialAccountSpec) RawJSON() string { return r.JSON.raw }
func (r *OnePasswordCredentialAccountSpec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this OnePasswordCredentialAccountSpec to a
// OnePasswordCredentialAccountSpecParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// OnePasswordCredentialAccountSpecParam.Overrides()
func (r OnePasswordCredentialAccountSpec) ToParam() OnePasswordCredentialAccountSpecParam {
	return param.Override[OnePasswordCredentialAccountSpecParam](json.RawMessage(r.RawJSON()))
}

type OnePasswordCredentialAccountSpecAuthorization struct {
	Client OnePasswordCredentialAccountSpecAuthorizationClient `json:"client" api:"required"`
	// Any of "oauth".
	Method string `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Client      respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordCredentialAccountSpecAuthorization) RawJSON() string { return r.JSON.raw }
func (r *OnePasswordCredentialAccountSpecAuthorization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordCredentialAccountSpecAuthorizationClient struct {
	// Any of "kernel_managed".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordCredentialAccountSpecAuthorizationClient) RawJSON() string { return r.JSON.raw }
func (r *OnePasswordCredentialAccountSpecAuthorizationClient) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordCredentialAccountSpecProvider string

const (
	OnePasswordCredentialAccountSpecProvider1password OnePasswordCredentialAccountSpecProvider = "1password"
)

// The properties Authorization, Provider are required.
type OnePasswordCredentialAccountSpecParam struct {
	Authorization OnePasswordCredentialAccountSpecAuthorizationParam `json:"authorization,omitzero" api:"required"`
	// Any of "1password".
	Provider OnePasswordCredentialAccountSpecProvider `json:"provider,omitzero" api:"required"`
	paramObj
}

func (r OnePasswordCredentialAccountSpecParam) MarshalJSON() (data []byte, err error) {
	type shadow OnePasswordCredentialAccountSpecParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OnePasswordCredentialAccountSpecParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Client, Method are required.
type OnePasswordCredentialAccountSpecAuthorizationParam struct {
	Client OnePasswordCredentialAccountSpecAuthorizationClientParam `json:"client,omitzero" api:"required"`
	// Any of "oauth".
	Method string `json:"method,omitzero" api:"required"`
	paramObj
}

func (r OnePasswordCredentialAccountSpecAuthorizationParam) MarshalJSON() (data []byte, err error) {
	type shadow OnePasswordCredentialAccountSpecAuthorizationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OnePasswordCredentialAccountSpecAuthorizationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[OnePasswordCredentialAccountSpecAuthorizationParam](
		"method", "oauth",
	)
}

// The property Type is required.
type OnePasswordCredentialAccountSpecAuthorizationClientParam struct {
	// Any of "kernel_managed".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r OnePasswordCredentialAccountSpecAuthorizationClientParam) MarshalJSON() (data []byte, err error) {
	type shadow OnePasswordCredentialAccountSpecAuthorizationClientParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OnePasswordCredentialAccountSpecAuthorizationClientParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[OnePasswordCredentialAccountSpecAuthorizationClientParam](
		"type", "kernel_managed",
	)
}

type OnePasswordCredentialAccountState struct {
	// Any of "1password".
	Provider OnePasswordCredentialAccountStateProvider `json:"provider" api:"required"`
	// revoking means the account was deleted or disconnected and Kernel is waiting for
	// 1Password to confirm the revoke; it cannot be used and Kernel keeps retrying.
	//
	// Any of "pending_authorization", "connected", "reconnect_required", "declined",
	// "revoking".
	Status       OnePasswordCredentialAccountStateStatus `json:"status" api:"required"`
	StatusReason string                                  `json:"status_reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider     respjson.Field
		Status       respjson.Field
		StatusReason respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordCredentialAccountState) RawJSON() string { return r.JSON.raw }
func (r *OnePasswordCredentialAccountState) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordCredentialAccountStateProvider string

const (
	OnePasswordCredentialAccountStateProvider1password OnePasswordCredentialAccountStateProvider = "1password"
)

// revoking means the account was deleted or disconnected and Kernel is waiting for
// 1Password to confirm the revoke; it cannot be used and Kernel keeps retrying.
type OnePasswordCredentialAccountStateStatus string

const (
	OnePasswordCredentialAccountStateStatusPendingAuthorization OnePasswordCredentialAccountStateStatus = "pending_authorization"
	OnePasswordCredentialAccountStateStatusConnected            OnePasswordCredentialAccountStateStatus = "connected"
	OnePasswordCredentialAccountStateStatusReconnectRequired    OnePasswordCredentialAccountStateStatus = "reconnect_required"
	OnePasswordCredentialAccountStateStatusDeclined             OnePasswordCredentialAccountStateStatus = "declined"
	OnePasswordCredentialAccountStateStatusRevoking             OnePasswordCredentialAccountStateStatus = "revoking"
)

// Stored-token credentials omit account and never return access_token or
// integration_key.
type OnePasswordCredentialVaultItemSpec struct {
	// Any of "1password".
	Provider OnePasswordCredentialVaultItemSpecProvider `json:"provider" api:"required"`
	// Credential Request v2 input sent to the extension. A credential item may request
	// up to five login entries.
	Requests OnePasswordCredentialVaultItemSpecRequests `json:"requests" api:"required"`
	// Customer-supplied expiry metadata, if provided.
	AccessTokenExpiresAt time.Time `json:"access_token_expires_at" format:"date-time"`
	Account              string    `json:"account"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider             respjson.Field
		Requests             respjson.Field
		AccessTokenExpiresAt respjson.Field
		Account              respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordCredentialVaultItemSpec) RawJSON() string { return r.JSON.raw }
func (r *OnePasswordCredentialVaultItemSpec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordCredentialVaultItemSpecProvider string

const (
	OnePasswordCredentialVaultItemSpecProvider1password OnePasswordCredentialVaultItemSpecProvider = "1password"
)

// Credential Request v2 input sent to the extension. A credential item may request
// up to five login entries.
type OnePasswordCredentialVaultItemSpecRequests struct {
	Entries []OnePasswordCredentialVaultItemSpecRequestsEntry `json:"entries" api:"required"`
	// Must be 2.
	Version int64  `json:"version" api:"required"`
	Goal    string `json:"goal"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entries     respjson.Field
		Version     respjson.Field
		Goal        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordCredentialVaultItemSpecRequests) RawJSON() string { return r.JSON.raw }
func (r *OnePasswordCredentialVaultItemSpecRequests) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordCredentialVaultItemSpecRequestsEntry struct {
	Parameters OnePasswordCredentialVaultItemSpecRequestsEntryParameters `json:"parameters" api:"required"`
	// Must be login.
	Type string `json:"type" api:"required"`
	// 1Password's ID for this entry in an access request you created. Supply it only
	// with resolved.
	ID       string   `json:"id"`
	Keywords []string `json:"keywords"`
	Reason   string   `json:"reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Parameters  respjson.Field
		Type        respjson.Field
		ID          respjson.Field
		Keywords    respjson.Field
		Reason      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordCredentialVaultItemSpecRequestsEntry) RawJSON() string { return r.JSON.raw }
func (r *OnePasswordCredentialVaultItemSpecRequestsEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordCredentialVaultItemSpecRequestsEntryParameters struct {
	Website string `json:"website" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Website     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordCredentialVaultItemSpecRequestsEntryParameters) RawJSON() string {
	return r.JSON.raw
}
func (r *OnePasswordCredentialVaultItemSpecRequestsEntryParameters) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A login request backed by a connected 1Password account or by a
// customer-supplied access token and matching integration key. Supply either
// account or both secrets, never both. Supplied secrets are write-only and never
// returned. Supply requests for new items; website remains supported for existing
// account-backed callers. To use an access request you already created and the
// user approved with the same access token and integration key, also supply
// access_request_id, resolved, and each requests entry's id; the item is created
// ready and Kernel doesn't create an access request.
//
// The property Provider is required.
type OnePasswordCredentialVaultItemSpecInputParam struct {
	// Any of "1password".
	Provider OnePasswordCredentialVaultItemSpecInputProvider `json:"provider,omitzero" api:"required"`
	// ID of an approved access request you created with this access_token and
	// integration_key. Requires resolved.
	AccessRequestID param.Opt[string] `json:"access_request_id,omitzero"`
	// Customer-supplied 1Password broker token. Requires integration_key; stored
	// encrypted on this item. Omit if providing a connected credential_account item
	// via the account field.
	AccessToken param.Opt[string] `json:"access_token,omitzero"`
	// Optional supplied token expiry metadata for stored-token credentials. Omit if
	// providing a connected credential_account item via the account field.
	AccessTokenExpiresAt param.Opt[time.Time] `json:"access_token_expires_at,omitzero" format:"date-time"`
	// Key of a connected credential_account item in the same vault. Omit for
	// stored-token credentials.
	Account param.Opt[string] `json:"account,omitzero"`
	// Matching customer-supplied integration key. Requires access_token; stored
	// encrypted on this item. Omit if providing a connected credential_account item
	// via the account field.
	IntegrationKey param.Opt[string] `json:"integration_key,omitzero"`
	// Legacy single-login shorthand. Supply requests instead.
	//
	// Deprecated: deprecated
	Website param.Opt[string] `json:"website,omitzero" format:"uri"`
	// Credential Request v2 input sent to the extension. A credential item may request
	// up to five login entries.
	Requests OnePasswordCredentialVaultItemSpecInputRequestsParam `json:"requests,omitzero"`
	// Granted logins from 1Password's status for access_request_id, as returned by the
	// 1Password SDK or extension. Requires access_request_id and an id on every
	// requests entry. entryId may be omitted only when requests has one entry. Kernel
	// doesn't verify the references; 1Password checks them when filling.
	Resolved []OnePasswordCredentialVaultItemSpecInputResolvedParam `json:"resolved,omitzero"`
	paramObj
}

func (r OnePasswordCredentialVaultItemSpecInputParam) MarshalJSON() (data []byte, err error) {
	type shadow OnePasswordCredentialVaultItemSpecInputParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OnePasswordCredentialVaultItemSpecInputParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordCredentialVaultItemSpecInputProvider string

const (
	OnePasswordCredentialVaultItemSpecInputProvider1password OnePasswordCredentialVaultItemSpecInputProvider = "1password"
)

// Credential Request v2 input sent to the extension. A credential item may request
// up to five login entries.
//
// The properties Entries, Version are required.
type OnePasswordCredentialVaultItemSpecInputRequestsParam struct {
	Entries []OnePasswordCredentialVaultItemSpecInputRequestsEntryParam `json:"entries,omitzero" api:"required"`
	// Must be 2.
	Version int64             `json:"version" api:"required"`
	Goal    param.Opt[string] `json:"goal,omitzero"`
	paramObj
}

func (r OnePasswordCredentialVaultItemSpecInputRequestsParam) MarshalJSON() (data []byte, err error) {
	type shadow OnePasswordCredentialVaultItemSpecInputRequestsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OnePasswordCredentialVaultItemSpecInputRequestsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Parameters, Type are required.
type OnePasswordCredentialVaultItemSpecInputRequestsEntryParam struct {
	Parameters OnePasswordCredentialVaultItemSpecInputRequestsEntryParametersParam `json:"parameters,omitzero" api:"required"`
	// Must be login.
	Type string `json:"type" api:"required"`
	// 1Password's ID for this entry in an access request you created. Supply it only
	// with resolved.
	ID       param.Opt[string] `json:"id,omitzero"`
	Reason   param.Opt[string] `json:"reason,omitzero"`
	Keywords []string          `json:"keywords,omitzero"`
	paramObj
}

func (r OnePasswordCredentialVaultItemSpecInputRequestsEntryParam) MarshalJSON() (data []byte, err error) {
	type shadow OnePasswordCredentialVaultItemSpecInputRequestsEntryParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OnePasswordCredentialVaultItemSpecInputRequestsEntryParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Website is required.
type OnePasswordCredentialVaultItemSpecInputRequestsEntryParametersParam struct {
	Website string `json:"website" api:"required" format:"uri"`
	paramObj
}

func (r OnePasswordCredentialVaultItemSpecInputRequestsEntryParametersParam) MarshalJSON() (data []byte, err error) {
	type shadow OnePasswordCredentialVaultItemSpecInputRequestsEntryParametersParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OnePasswordCredentialVaultItemSpecInputRequestsEntryParametersParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Reference is required.
type OnePasswordCredentialVaultItemSpecInputResolvedParam struct {
	// 1Password credential reference. Pass it unchanged as resourcePath to the
	// extension's fillCredential or to the 1Password SDK.
	Reference string `json:"reference" api:"required"`
	// The requested entry this login satisfies, when known.
	EntryID param.Opt[string] `json:"entryId,omitzero"`
	paramObj
}

func (r OnePasswordCredentialVaultItemSpecInputResolvedParam) MarshalJSON() (data []byte, err error) {
	type shadow OnePasswordCredentialVaultItemSpecInputResolvedParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OnePasswordCredentialVaultItemSpecInputResolvedParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordCredentialVaultItemState struct {
	// Any of "1password".
	Provider OnePasswordCredentialVaultItemStateProvider `json:"provider" api:"required"`
	// Any of "pending_authorization", "ready", "declined", "failed".
	Status OnePasswordCredentialVaultItemStateStatus `json:"status" api:"required"`
	// Non-secret broker state. Granted credential references are returned in resolved
	// only for credentials with a customer-supplied access token; otherwise they stay
	// encrypted server-side and can only be used by the fill operation.
	AccessRequest OnePasswordCredentialVaultItemStateAccessRequest `json:"access_request"`
	// Opaque request ID returned by the 1Password broker after a successful
	// createAccessRequest call.
	AccessRequestID string `json:"access_request_id"`
	StatusReason    string `json:"status_reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider        respjson.Field
		Status          respjson.Field
		AccessRequest   respjson.Field
		AccessRequestID respjson.Field
		StatusReason    respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordCredentialVaultItemState) RawJSON() string { return r.JSON.raw }
func (r *OnePasswordCredentialVaultItemState) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordCredentialVaultItemStateProvider string

const (
	OnePasswordCredentialVaultItemStateProvider1password OnePasswordCredentialVaultItemStateProvider = "1password"
)

type OnePasswordCredentialVaultItemStateStatus string

const (
	OnePasswordCredentialVaultItemStateStatusPendingAuthorization OnePasswordCredentialVaultItemStateStatus = "pending_authorization"
	OnePasswordCredentialVaultItemStateStatusReady                OnePasswordCredentialVaultItemStateStatus = "ready"
	OnePasswordCredentialVaultItemStateStatusDeclined             OnePasswordCredentialVaultItemStateStatus = "declined"
	OnePasswordCredentialVaultItemStateStatusFailed               OnePasswordCredentialVaultItemStateStatus = "failed"
)

// Non-secret broker state. Granted credential references are returned in resolved
// only for credentials with a customer-supplied access token; otherwise they stay
// encrypted server-side and can only be used by the fill operation.
type OnePasswordCredentialVaultItemStateAccessRequest struct {
	ID               string `json:"id" api:"required"`
	HasAutofillToken bool   `json:"has_autofill_token" api:"required"`
	// One of pending, resolved, denied, failed, expired, or unknown. expired returns
	// the item to pending_authorization so access can be requested again; unknown is a
	// state 1Password added later and is treated as failed.
	State string `json:"state" api:"required"`
	// Provider-created timestamp as returned by the broker.
	CreatedAt string `json:"createdAt"`
	// Login entries returned directly on accessRequest by the observed extension
	// build. Omitted when the provider does not supply them.
	Entries []OnePasswordCredentialVaultItemStateAccessRequestEntry `json:"entries"`
	// Goal echoed by the observed createAccessRequest response when present.
	Goal         string `json:"goal"`
	GrantedCount int64  `json:"granted_count"`
	// Opaque provider identity returned by the broker.
	Identity string `json:"identity"`
	// Provider path if supplied in the broker response.
	Path string `json:"path"`
	// The request object if returned by the extension. The observed create response
	// may omit entries; no entry IDs are invented.
	Request OnePasswordCredentialVaultItemStateAccessRequestRequest `json:"request"`
	// Granted logins in the shape 1Password's getAccessRequestStatus returns. Present
	// only for ready credentials with a customer-supplied access token, on single-item
	// responses to callers that can use the vault. Each reference works only with that
	// credential's access token and integration key.
	Resolved []OnePasswordCredentialVaultItemStateAccessRequestResolved `json:"resolved"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		HasAutofillToken respjson.Field
		State            respjson.Field
		CreatedAt        respjson.Field
		Entries          respjson.Field
		Goal             respjson.Field
		GrantedCount     respjson.Field
		Identity         respjson.Field
		Path             respjson.Field
		Request          respjson.Field
		Resolved         respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordCredentialVaultItemStateAccessRequest) RawJSON() string { return r.JSON.raw }
func (r *OnePasswordCredentialVaultItemStateAccessRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordCredentialVaultItemStateAccessRequestEntry struct {
	ID         string                                                          `json:"id"`
	Keywords   []string                                                        `json:"keywords"`
	Parameters OnePasswordCredentialVaultItemStateAccessRequestEntryParameters `json:"parameters"`
	Reason     string                                                          `json:"reason"`
	Type       string                                                          `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Keywords    respjson.Field
		Parameters  respjson.Field
		Reason      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordCredentialVaultItemStateAccessRequestEntry) RawJSON() string { return r.JSON.raw }
func (r *OnePasswordCredentialVaultItemStateAccessRequestEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordCredentialVaultItemStateAccessRequestEntryParameters struct {
	Website string `json:"website" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Website     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordCredentialVaultItemStateAccessRequestEntryParameters) RawJSON() string {
	return r.JSON.raw
}
func (r *OnePasswordCredentialVaultItemStateAccessRequestEntryParameters) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The request object if returned by the extension. The observed create response
// may omit entries; no entry IDs are invented.
type OnePasswordCredentialVaultItemStateAccessRequestRequest struct {
	Entries []OnePasswordCredentialVaultItemStateAccessRequestRequestEntry `json:"entries"`
	Goal    string                                                         `json:"goal"`
	Version int64                                                          `json:"version"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entries     respjson.Field
		Goal        respjson.Field
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordCredentialVaultItemStateAccessRequestRequest) RawJSON() string { return r.JSON.raw }
func (r *OnePasswordCredentialVaultItemStateAccessRequestRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordCredentialVaultItemStateAccessRequestRequestEntry struct {
	ID         string                                                                 `json:"id"`
	Keywords   []string                                                               `json:"keywords"`
	Parameters OnePasswordCredentialVaultItemStateAccessRequestRequestEntryParameters `json:"parameters"`
	Reason     string                                                                 `json:"reason"`
	Type       string                                                                 `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Keywords    respjson.Field
		Parameters  respjson.Field
		Reason      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordCredentialVaultItemStateAccessRequestRequestEntry) RawJSON() string {
	return r.JSON.raw
}
func (r *OnePasswordCredentialVaultItemStateAccessRequestRequestEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordCredentialVaultItemStateAccessRequestRequestEntryParameters struct {
	Website string `json:"website" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Website     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordCredentialVaultItemStateAccessRequestRequestEntryParameters) RawJSON() string {
	return r.JSON.raw
}
func (r *OnePasswordCredentialVaultItemStateAccessRequestRequestEntryParameters) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordCredentialVaultItemStateAccessRequestResolved struct {
	// 1Password credential reference. Pass it unchanged as resourcePath to the
	// extension's fillCredential or to the 1Password SDK.
	Reference string `json:"reference" api:"required"`
	// The requested entry this login satisfies, when known.
	EntryID string `json:"entryId"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Reference   respjson.Field
		EntryID     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordCredentialVaultItemStateAccessRequestResolved) RawJSON() string { return r.JSON.raw }
func (r *OnePasswordCredentialVaultItemStateAccessRequestResolved) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Fill and submit an approved 1Password login in the selected browser page. The
// 1Password extension decides whether the approved login matches the page and
// refuses pages that don't. Supply entry_id when several entries are approved and
// the page origin does not identify exactly one of them, and target_id when more
// than one open page has page_url. The extension selects fields; callers cannot
// supply selectors or secret values. Submission does not confirm website
// authentication. Returns 409 network_telemetry_enabled without filling while the
// browser captures network telemetry; turn it off with PATCH
// /browsers/{id_or_name}, then retry.
//
// The properties BrowserID, PageURL, Type are required.
type OnePasswordFillVaultItemOperationRequestParam struct {
	// Browser session ID, not a reusable browser name.
	BrowserID string `json:"browser_id" api:"required"`
	// Exact current top-level page URL. Must match exactly one open page in the
	// browser unless target_id is supplied.
	PageURL string `json:"page_url" api:"required" format:"uri"`
	// Any of "1pw_fill".
	Type OnePasswordFillVaultItemOperationRequestType `json:"type,omitzero" api:"required"`
	// ID of an approved request entry. Required when several entries are approved and
	// the page's origin does not match exactly one of them.
	EntryID param.Opt[string] `json:"entry_id,omitzero"`
	// CDP target ID of the page to fill, such as tab.target_id from
	// playwright.execute. Use it when several open pages have page_url. The page's
	// current URL must equal page_url. Kernel brings the page to the front of its
	// window before filling.
	TargetID  param.Opt[string] `json:"target_id,omitzero"`
	TimeoutMs param.Opt[int64]  `json:"timeout_ms,omitzero"`
	paramObj
}

func (r OnePasswordFillVaultItemOperationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow OnePasswordFillVaultItemOperationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OnePasswordFillVaultItemOperationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordFillVaultItemOperationRequestType string

const (
	OnePasswordFillVaultItemOperationRequestType1pwFill OnePasswordFillVaultItemOperationRequestType = "1pw_fill"
)

// The submission result reported by the 1Password extension when available. Kernel
// returns fill_unknown if the extension call has no conclusive result. Inspect the
// page to determine successful authentication on the website.
type OnePasswordFillVaultItemOperationResult struct {
	// Kernel's outcome of the extension call. fill_submitted means the extension
	// reported submission, not website authentication; check the page. fill_failed
	// means 1Password reported a failure, named by error_code; with fillFailed the
	// form may already have been filled or submitted, so check the page. fill_unknown
	// means the form may have been filled or submitted without a conclusive result;
	// inspect the page to see the result of the fill.
	//
	// Any of "fill_submitted", "fill_failed", "fill_unknown".
	Status OnePasswordFillVaultItemOperationResultStatus `json:"status" api:"required"`
	// Any of "1pw_fill".
	Type OnePasswordFillVaultItemOperationResultType `json:"type" api:"required"`
	// The 1Password extension's error code, passed through unchanged. Present for
	// fill_failed, and for fill_unknown when the extension reported one. Codes
	// 1Password adds later are returned with fill_unknown, because the form may have
	// been filled or submitted. Codes are short identifiers, never raw errors,
	// secrets, or page content.
	//
	// autosubmitFailed (fill_unknown): 1Password filled the form, saw no new page and
	// no removed fields for 10 seconds, and cleared what it filled. If the login has a
	// one-time password the site didn't ask for, the sign-in may still have worked.
	// The approval is still valid: do not request access again. Check the page:
	// continue if signed in or on a verification step; if the form is still showing,
	// 1Password cannot sign in to this site, so ask the user or use another sign-in
	// method rather than filling again.
	//
	// internal (fill_unknown): an unexpected 1Password error that may have happened
	// after the fill. Inspect the page.
	//
	// noActiveGrant, credentialNotFound: the approval expired or was revoked, or the
	// login was deleted or moved. Kernel returns the credential to
	// pending_authorization and drops its approval; create a new access request with
	// 1pw_create_access_request.
	//
	// fillFailed: 1Password couldn't complete the fill, and the form may already have
	// been filled or submitted. Check the page before filling again.
	//
	// websiteMismatch: the page isn't on the login's website. Navigate to the login
	// page and fill again.
	//
	// rateLimitExceeded: wait at least a minute before filling again.
	// serviceUnavailable and networkError: fill again with backoff.
	//
	// extensionUnavailable: the 1Password extension failed to start in this browser.
	// Create a new browser with the vault attached and fill there.
	//
	// invalidToken: 1Password rejected the access token. For a credential linked to a
	// 1Password account, Kernel has already refreshed the token and filled once more;
	// if that refresh failed, the account is now reconnect_required, so link it again
	// with PUT. For a credential with a stored token, replace the token with
	// 1pw_update_access_token, then fill again.
	//
	// integrationKeyInvalid: the 1Password connection was removed or is out of date.
	// Invoke 1pw_disconnect on the credential_account item, then link it again with
	// PUT.
	//
	// insufficientScope, permissionDenied, featureEntitlementMissing: the 1Password
	// account or plan doesn't allow this. Tell the user; filling again won't help.
	ErrorCode string `json:"error_code"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Type        respjson.Field
		ErrorCode   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordFillVaultItemOperationResult) RawJSON() string { return r.JSON.raw }
func (r *OnePasswordFillVaultItemOperationResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Kernel's outcome of the extension call. fill_submitted means the extension
// reported submission, not website authentication; check the page. fill_failed
// means 1Password reported a failure, named by error_code; with fillFailed the
// form may already have been filled or submitted, so check the page. fill_unknown
// means the form may have been filled or submitted without a conclusive result;
// inspect the page to see the result of the fill.
type OnePasswordFillVaultItemOperationResultStatus string

const (
	OnePasswordFillVaultItemOperationResultStatusFillSubmitted OnePasswordFillVaultItemOperationResultStatus = "fill_submitted"
	OnePasswordFillVaultItemOperationResultStatusFillFailed    OnePasswordFillVaultItemOperationResultStatus = "fill_failed"
	OnePasswordFillVaultItemOperationResultStatusFillUnknown   OnePasswordFillVaultItemOperationResultStatus = "fill_unknown"
)

type OnePasswordFillVaultItemOperationResultType string

const (
	OnePasswordFillVaultItemOperationResultType1pwFill OnePasswordFillVaultItemOperationResultType = "1pw_fill"
)

// Deprecated: use string. ErrorCode can contain new values.
type OnePasswordFillVaultItemOperationResultErrorCode = string

// Deprecated: use the error code strings directly.
const (
	OnePasswordFillVaultItemOperationResultErrorCodeFillFailed            OnePasswordFillVaultItemOperationResultErrorCode = "fillFailed"
	OnePasswordFillVaultItemOperationResultErrorCodeAutosubmitFailed      OnePasswordFillVaultItemOperationResultErrorCode = "autosubmitFailed"
	OnePasswordFillVaultItemOperationResultErrorCodeNoExistingCredentials OnePasswordFillVaultItemOperationResultErrorCode = "noExistingCredentials"
	OnePasswordFillVaultItemOperationResultErrorCodeAuthenticationFailed  OnePasswordFillVaultItemOperationResultErrorCode = "authenticationFailed"
)

type OnePasswordOAuthAction struct {
	// Any of "1password_oauth".
	Name OnePasswordOAuthActionName `json:"name" api:"required"`
	// 1Password-hosted OAuth authorization URL for the human to open.
	URL string `json:"url" api:"required" format:"uri"`
	// 1Password connect link for the same authorization, for the person to open on
	// their own device. In 1Password for iOS or Android it opens the app to approve
	// the connection. Anywhere else it opens 1Password in the browser, where someone
	// without 1Password can sign up; if the account is still pending afterwards, they
	// connect with url. Also offer url to people who already use 1Password on a
	// computer. Whichever link the person answers first settles the authorization and
	// the other stops working. Expires with the account's expires_at; repeat the
	// upsert for fresh links. Absent on a recovery link.
	ConnectURL string `json:"connect_url" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		URL         respjson.Field
		ConnectURL  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OnePasswordOAuthAction) RawJSON() string { return r.JSON.raw }
func (r *OnePasswordOAuthAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordOAuthActionName string

const (
	OnePasswordOAuthActionName1passwordOAuth OnePasswordOAuthActionName = "1password_oauth"
)

// Kernel encountered a recoverable error while linking this 1Password account. Use
// this action to get a new link to recover the connection. After recovery
// completes, start a new authorization on the same item.
//
// The property Type is required.
type OnePasswordRecoverVaultItemOperationRequestParam struct {
	// Any of "1pw_recover".
	Type OnePasswordRecoverVaultItemOperationRequestType `json:"type,omitzero" api:"required"`
	paramObj
}

func (r OnePasswordRecoverVaultItemOperationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow OnePasswordRecoverVaultItemOperationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OnePasswordRecoverVaultItemOperationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordRecoverVaultItemOperationRequestType string

const (
	OnePasswordRecoverVaultItemOperationRequestType1pwRecover OnePasswordRecoverVaultItemOperationRequestType = "1pw_recover"
)

// Request access to login entries in the end-user's own, non-shared 1Password
// vault. No browser is needed; the end-user approves access in the 1Password app.
// Shared-vault items and passkeys are not supported. Per-entry reason and keywords
// overrides are only supported for a single login entry.
//
// The property Type is required.
type OnePasswordRequestAccessVaultItemOperationRequestParam struct {
	// Any of "1pw_create_access_request".
	Type     OnePasswordRequestAccessVaultItemOperationRequestType `json:"type,omitzero" api:"required"`
	Goal     param.Opt[string]                                     `json:"goal,omitzero"`
	Reason   param.Opt[string]                                     `json:"reason,omitzero"`
	Keywords []string                                              `json:"keywords,omitzero"`
	paramObj
}

func (r OnePasswordRequestAccessVaultItemOperationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow OnePasswordRequestAccessVaultItemOperationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OnePasswordRequestAccessVaultItemOperationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OnePasswordRequestAccessVaultItemOperationRequestType string

const (
	OnePasswordRequestAccessVaultItemOperationRequestType1pwCreateAccessRequest OnePasswordRequestAccessVaultItemOperationRequestType = "1pw_create_access_request"
)

type PasskeyVaultItemOperationResult struct {
	// armed means the browser will answer matching passkey requests; it does not mean
	// a page has asked yet. disarmed means the browser no longer uses this item's
	// passkeys.
	//
	// Any of "armed", "disarmed".
	Status PasskeyVaultItemOperationResultStatus `json:"status" api:"required"`
	// Any of "arm_passkey", "register_passkey", "disarm_passkey".
	Type PasskeyVaultItemOperationResultType `json:"type" api:"required"`
	// Relying party the armed passkey answers for. Returned by arm_passkey.
	RpID string `json:"rp_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Type        respjson.Field
		RpID        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PasskeyVaultItemOperationResult) RawJSON() string { return r.JSON.raw }
func (r *PasskeyVaultItemOperationResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// armed means the browser will answer matching passkey requests; it does not mean
// a page has asked yet. disarmed means the browser no longer uses this item's
// passkeys.
type PasskeyVaultItemOperationResultStatus string

const (
	PasskeyVaultItemOperationResultStatusArmed    PasskeyVaultItemOperationResultStatus = "armed"
	PasskeyVaultItemOperationResultStatusDisarmed PasskeyVaultItemOperationResultStatus = "disarmed"
)

type PasskeyVaultItemOperationResultType string

const (
	PasskeyVaultItemOperationResultTypeArmPasskey      PasskeyVaultItemOperationResultType = "arm_passkey"
	PasskeyVaultItemOperationResultTypeRegisterPasskey PasskeyVaultItemOperationResultType = "register_passkey"
	PasskeyVaultItemOperationResultTypeDisarmPasskey   PasskeyVaultItemOperationResultType = "disarm_passkey"
)

// One purchase from a Link or Kernel wallet, parented by that wallet. It has the
// same lifecycle, operations and fill behavior as a Link or Kernel card item.
// AgentCard reusable cards remain card items.
type PaymentRequestVaultItem struct {
	ID                  string                                      `json:"id" api:"required"`
	AvailableExpansions []PaymentRequestVaultItemAvailableExpansion `json:"available_expansions" api:"required"`
	AvailableOperations []PaymentRequestVaultItemAvailableOperation `json:"available_operations" api:"required"`
	CreatedAt           time.Time                                   `json:"created_at" api:"required" format:"date-time"`
	// Immutable item key assigned when the item is created.
	Key string `json:"key" api:"required"`
	// Live Link card request. Test-mode card creation is not supported. The spec can
	// be changed with PATCH until the card is authorized at a checkout. Authorize it
	// with the browser at final checkout: Kernel inspects the checkout through WebMCP
	// and internally chooses a merchant-bound Link Pay Token when supported or a
	// virtual card otherwise. Callers do not choose how the credential is delivered;
	// after authorize, state.credential_type reports it.
	Spec PaymentRequestVaultItemSpecUnion `json:"spec" api:"required"`
	// Issued Link cards retain encrypted card material for the fill operation. Link
	// cards do not expose aliases or support egress substitution.
	State PaymentRequestVaultItemStateUnion `json:"state" api:"required"`
	// Any of "payment_request".
	Type      PaymentRequestVaultItemType `json:"type" api:"required"`
	UpdatedAt time.Time                   `json:"updated_at" api:"required" format:"date-time"`
	Action    VaultItemActionUnion        `json:"action"`
	ExpiresAt time.Time                   `json:"expires_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		AvailableExpansions respjson.Field
		AvailableOperations respjson.Field
		CreatedAt           respjson.Field
		Key                 respjson.Field
		Spec                respjson.Field
		State               respjson.Field
		Type                respjson.Field
		UpdatedAt           respjson.Field
		Action              respjson.Field
		ExpiresAt           respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaymentRequestVaultItem) RawJSON() string { return r.JSON.raw }
func (r *PaymentRequestVaultItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Live data that can currently be requested by passing its type to the item GET
// expand parameter.
type PaymentRequestVaultItemAvailableExpansion struct {
	Description string `json:"description" api:"required"`
	// Any of "payment_methods", "link_user_info", "link_shipping_addresses".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaymentRequestVaultItemAvailableExpansion) RawJSON() string { return r.JSON.raw }
func (r *PaymentRequestVaultItemAvailableExpansion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An operation that is currently valid for this item. Read the description before
// invoking it through the item operations endpoint.
type PaymentRequestVaultItemAvailableOperation struct {
	Description string `json:"description" api:"required"`
	// Any of "authorize", "restart_verification", "confirm_transaction", "collect",
	// "prepare_checkout", "fill", "arm_passkey", "register_passkey", "disarm_passkey",
	// "1pw_create_access_request", "1pw_access_request_status", "1pw_fill",
	// "1pw_recover", "1pw_disconnect", "1pw_update_access_token",
	// "update_access_token", "webmcp_invoke", "add_payment_method",
	// "remove_payment_method", "link_balance_setup".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaymentRequestVaultItemAvailableOperation) RawJSON() string { return r.JSON.raw }
func (r *PaymentRequestVaultItemAvailableOperation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PaymentRequestVaultItemType string

const (
	PaymentRequestVaultItemTypePaymentRequest PaymentRequestVaultItemType = "payment_request"
)

// PaymentRequestVaultItemSpecUnion contains all possible properties and values
// from [PaymentRequestVaultItemSpecLink], [KernelPaymentRequestVaultItemSpec].
//
// Use the [PaymentRequestVaultItemSpecUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type PaymentRequestVaultItemSpecUnion struct {
	Amount int64 `json:"amount"`
	// This field is from variant [PaymentRequestVaultItemSpecLink].
	Context         string `json:"context"`
	Currency        string `json:"currency"`
	MerchantName    string `json:"merchant_name"`
	MerchantURL     string `json:"merchant_url"`
	PaymentMethodID string `json:"payment_method_id"`
	// Any of "link", "kernel".
	Provider string `json:"provider"`
	Wallet   string `json:"wallet"`
	// This field is from variant [PaymentRequestVaultItemSpecLink].
	LineItems []PaymentRequestVaultItemSpecLinkLineItem `json:"line_items"`
	// This field is from variant [PaymentRequestVaultItemSpecLink].
	Metadata map[string]string `json:"metadata"`
	// This field is from variant [PaymentRequestVaultItemSpecLink].
	Recurring PaymentRequestVaultItemSpecLinkRecurring `json:"recurring"`
	// This field is from variant [PaymentRequestVaultItemSpecLink].
	Totals []PaymentRequestVaultItemSpecLinkTotal `json:"totals"`
	// This field is from variant [KernelPaymentRequestVaultItemSpec].
	MerchantCategory string `json:"merchant_category"`
	// This field is from variant [KernelPaymentRequestVaultItemSpec].
	MerchantCategoryCode string `json:"merchant_category_code"`
	// This field is from variant [KernelPaymentRequestVaultItemSpec].
	MerchantCountry string `json:"merchant_country"`
	JSON            struct {
		Amount               respjson.Field
		Context              respjson.Field
		Currency             respjson.Field
		MerchantName         respjson.Field
		MerchantURL          respjson.Field
		PaymentMethodID      respjson.Field
		Provider             respjson.Field
		Wallet               respjson.Field
		LineItems            respjson.Field
		Metadata             respjson.Field
		Recurring            respjson.Field
		Totals               respjson.Field
		MerchantCategory     respjson.Field
		MerchantCategoryCode respjson.Field
		MerchantCountry      respjson.Field
		raw                  string
	} `json:"-"`
}

// anyPaymentRequestVaultItemSpec is implemented by each variant of
// [PaymentRequestVaultItemSpecUnion] to add type safety for the return type of
// [PaymentRequestVaultItemSpecUnion.AsAny]
type anyPaymentRequestVaultItemSpec interface {
	implPaymentRequestVaultItemSpecUnion()
}

func (PaymentRequestVaultItemSpecLink) implPaymentRequestVaultItemSpecUnion()   {}
func (KernelPaymentRequestVaultItemSpec) implPaymentRequestVaultItemSpecUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := PaymentRequestVaultItemSpecUnion.AsAny().(type) {
//	case kernel.PaymentRequestVaultItemSpecLink:
//	case kernel.KernelPaymentRequestVaultItemSpec:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u PaymentRequestVaultItemSpecUnion) AsAny() anyPaymentRequestVaultItemSpec {
	switch u.Provider {
	case "link":
		return u.AsLink()
	case "kernel":
		return u.AsKernel()
	}
	return nil
}

func (u PaymentRequestVaultItemSpecUnion) AsLink() (v PaymentRequestVaultItemSpecLink) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u PaymentRequestVaultItemSpecUnion) AsKernel() (v KernelPaymentRequestVaultItemSpec) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u PaymentRequestVaultItemSpecUnion) RawJSON() string { return u.JSON.raw }

func (r *PaymentRequestVaultItemSpecUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this PaymentRequestVaultItemSpecUnion to a
// PaymentRequestVaultItemSpecUnionParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// PaymentRequestVaultItemSpecUnionParam.Overrides()
func (r PaymentRequestVaultItemSpecUnion) ToParam() PaymentRequestVaultItemSpecUnionParam {
	return param.Override[PaymentRequestVaultItemSpecUnionParam](json.RawMessage(r.RawJSON()))
}

// Live Link card request. Test-mode card creation is not supported. The spec can
// be changed with PATCH until the card is authorized at a checkout. Authorize it
// with the browser at final checkout: Kernel inspects the checkout through WebMCP
// and internally chooses a merchant-bound Link Pay Token when supported or a
// virtual card otherwise. Callers do not choose how the credential is delivered;
// after authorize, state.credential_type reports it.
type PaymentRequestVaultItemSpecLink struct {
	// Integer amount in minor currency units, at most 50000. With recurring, the
	// spending limit per period, not a lifetime total.
	Amount       int64  `json:"amount" api:"required"`
	Context      string `json:"context" api:"required"`
	Currency     string `json:"currency" api:"required"`
	MerchantName string `json:"merchant_name" api:"required"`
	MerchantURL  string `json:"merchant_url" api:"required" format:"uri"`
	// Payment-method ID returned by the referenced wallet's payment-method listing.
	// The provider decides whether the selected funding method can satisfy the card
	// request.
	PaymentMethodID string        `json:"payment_method_id" api:"required"`
	Provider        constant.Link `json:"provider" default:"link"`
	// Connected Link wallet item key.
	Wallet    string                                    `json:"wallet" api:"required"`
	LineItems []PaymentRequestVaultItemSpecLinkLineItem `json:"line_items"`
	Metadata  map[string]string                         `json:"metadata"`
	// Recurring terms for a subscription or other repeated purchase. The amount
	// becomes the spending limit for each period of interval_count intervals, for
	// example every 2 weeks. The merchant schedules charges. The card stays ready
	// after each charge until it expires or is deleted; do not create a new card each
	// period. Deleting the card, its wallet or its vault first cancels the credential
	// with Link, so later charges decline; if Link cannot be reached, deletion returns
	// 409 provider_revocation_pending and should be retried. Deletion does not cancel
	// the subscription with the merchant. Recurring terms cannot be changed once the
	// card is authorized.
	Recurring PaymentRequestVaultItemSpecLinkRecurring `json:"recurring"`
	Totals    []PaymentRequestVaultItemSpecLinkTotal   `json:"totals"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount          respjson.Field
		Context         respjson.Field
		Currency        respjson.Field
		MerchantName    respjson.Field
		MerchantURL     respjson.Field
		PaymentMethodID respjson.Field
		Provider        respjson.Field
		Wallet          respjson.Field
		LineItems       respjson.Field
		Metadata        respjson.Field
		Recurring       respjson.Field
		Totals          respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaymentRequestVaultItemSpecLink) RawJSON() string { return r.JSON.raw }
func (r *PaymentRequestVaultItemSpecLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PaymentRequestVaultItemSpecLinkLineItem struct {
	Name        string                                         `json:"name" api:"required"`
	Description string                                         `json:"description"`
	ImageURL    string                                         `json:"image_url"`
	ProductURL  string                                         `json:"product_url"`
	Quantity    int64                                          `json:"quantity"`
	SKU         string                                         `json:"sku"`
	Totals      []PaymentRequestVaultItemSpecLinkLineItemTotal `json:"totals"`
	// Unit amount in minor currency units.
	UnitAmount int64  `json:"unit_amount"`
	URL        string `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Description respjson.Field
		ImageURL    respjson.Field
		ProductURL  respjson.Field
		Quantity    respjson.Field
		SKU         respjson.Field
		Totals      respjson.Field
		UnitAmount  respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaymentRequestVaultItemSpecLinkLineItem) RawJSON() string { return r.JSON.raw }
func (r *PaymentRequestVaultItemSpecLinkLineItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PaymentRequestVaultItemSpecLinkLineItemTotal struct {
	// Total amount in minor currency units.
	Amount      int64  `json:"amount" api:"required"`
	DisplayText string `json:"display_text" api:"required"`
	Type        string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		DisplayText respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaymentRequestVaultItemSpecLinkLineItemTotal) RawJSON() string { return r.JSON.raw }
func (r *PaymentRequestVaultItemSpecLinkLineItemTotal) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Recurring terms for a subscription or other repeated purchase. The amount
// becomes the spending limit for each period of interval_count intervals, for
// example every 2 weeks. The merchant schedules charges. The card stays ready
// after each charge until it expires or is deleted; do not create a new card each
// period. Deleting the card, its wallet or its vault first cancels the credential
// with Link, so later charges decline; if Link cannot be reached, deletion returns
// 409 provider_revocation_pending and should be retried. Deletion does not cancel
// the subscription with the merchant. Recurring terms cannot be changed once the
// card is authorized.
type PaymentRequestVaultItemSpecLinkRecurring struct {
	// Any of "day", "week", "month", "year".
	Interval string `json:"interval" api:"required"`
	// Number of intervals per period. Link defaults it to 1.
	IntervalCount int64 `json:"interval_count"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Interval      respjson.Field
		IntervalCount respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaymentRequestVaultItemSpecLinkRecurring) RawJSON() string { return r.JSON.raw }
func (r *PaymentRequestVaultItemSpecLinkRecurring) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PaymentRequestVaultItemSpecLinkTotal struct {
	// Total amount in minor currency units.
	Amount      int64  `json:"amount" api:"required"`
	DisplayText string `json:"display_text" api:"required"`
	Type        string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		DisplayText respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaymentRequestVaultItemSpecLinkTotal) RawJSON() string { return r.JSON.raw }
func (r *PaymentRequestVaultItemSpecLinkTotal) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type PaymentRequestVaultItemSpecUnionParam struct {
	OfLink   *PaymentRequestVaultItemSpecLinkParam   `json:",omitzero,inline"`
	OfKernel *KernelPaymentRequestVaultItemSpecParam `json:",omitzero,inline"`
	paramUnion
}

func (u PaymentRequestVaultItemSpecUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfLink, u.OfKernel)
}
func (u *PaymentRequestVaultItemSpecUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *PaymentRequestVaultItemSpecUnionParam) asAny() any {
	if !param.IsOmitted(u.OfLink) {
		return u.OfLink
	} else if !param.IsOmitted(u.OfKernel) {
		return u.OfKernel
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u PaymentRequestVaultItemSpecUnionParam) GetContext() *string {
	if vt := u.OfLink; vt != nil {
		return &vt.Context
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u PaymentRequestVaultItemSpecUnionParam) GetLineItems() []PaymentRequestVaultItemSpecLinkLineItemParam {
	if vt := u.OfLink; vt != nil {
		return vt.LineItems
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u PaymentRequestVaultItemSpecUnionParam) GetMetadata() map[string]string {
	if vt := u.OfLink; vt != nil {
		return vt.Metadata
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u PaymentRequestVaultItemSpecUnionParam) GetRecurring() *PaymentRequestVaultItemSpecLinkRecurringParam {
	if vt := u.OfLink; vt != nil {
		return &vt.Recurring
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u PaymentRequestVaultItemSpecUnionParam) GetTotals() []PaymentRequestVaultItemSpecLinkTotalParam {
	if vt := u.OfLink; vt != nil {
		return vt.Totals
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u PaymentRequestVaultItemSpecUnionParam) GetMerchantCategory() *string {
	if vt := u.OfKernel; vt != nil && vt.MerchantCategory.Valid() {
		return &vt.MerchantCategory.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u PaymentRequestVaultItemSpecUnionParam) GetMerchantCategoryCode() *string {
	if vt := u.OfKernel; vt != nil && vt.MerchantCategoryCode.Valid() {
		return &vt.MerchantCategoryCode.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u PaymentRequestVaultItemSpecUnionParam) GetMerchantCountry() *string {
	if vt := u.OfKernel; vt != nil && vt.MerchantCountry.Valid() {
		return &vt.MerchantCountry.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u PaymentRequestVaultItemSpecUnionParam) GetAmount() *int64 {
	if vt := u.OfLink; vt != nil {
		return (*int64)(&vt.Amount)
	} else if vt := u.OfKernel; vt != nil {
		return (*int64)(&vt.Amount)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u PaymentRequestVaultItemSpecUnionParam) GetCurrency() *string {
	if vt := u.OfLink; vt != nil {
		return (*string)(&vt.Currency)
	} else if vt := u.OfKernel; vt != nil {
		return (*string)(&vt.Currency)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u PaymentRequestVaultItemSpecUnionParam) GetMerchantName() *string {
	if vt := u.OfLink; vt != nil {
		return (*string)(&vt.MerchantName)
	} else if vt := u.OfKernel; vt != nil {
		return (*string)(&vt.MerchantName)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u PaymentRequestVaultItemSpecUnionParam) GetMerchantURL() *string {
	if vt := u.OfLink; vt != nil {
		return (*string)(&vt.MerchantURL)
	} else if vt := u.OfKernel; vt != nil {
		return (*string)(&vt.MerchantURL)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u PaymentRequestVaultItemSpecUnionParam) GetPaymentMethodID() *string {
	if vt := u.OfLink; vt != nil {
		return (*string)(&vt.PaymentMethodID)
	} else if vt := u.OfKernel; vt != nil {
		return (*string)(&vt.PaymentMethodID)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u PaymentRequestVaultItemSpecUnionParam) GetProvider() *string {
	if vt := u.OfLink; vt != nil {
		return (*string)(&vt.Provider)
	} else if vt := u.OfKernel; vt != nil {
		return (*string)(&vt.Provider)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u PaymentRequestVaultItemSpecUnionParam) GetWallet() *string {
	if vt := u.OfLink; vt != nil {
		return (*string)(&vt.Wallet)
	} else if vt := u.OfKernel; vt != nil {
		return (*string)(&vt.Wallet)
	}
	return nil
}

func init() {
	apijson.RegisterUnion[PaymentRequestVaultItemSpecUnionParam](
		"provider",
		apijson.Discriminator[PaymentRequestVaultItemSpecLinkParam]("link"),
		apijson.Discriminator[KernelPaymentRequestVaultItemSpecParam]("kernel"),
	)
}

// Live Link card request. Test-mode card creation is not supported. The spec can
// be changed with PATCH until the card is authorized at a checkout. Authorize it
// with the browser at final checkout: Kernel inspects the checkout through WebMCP
// and internally chooses a merchant-bound Link Pay Token when supported or a
// virtual card otherwise. Callers do not choose how the credential is delivered;
// after authorize, state.credential_type reports it.
//
// The properties Amount, Context, Currency, MerchantName, MerchantURL,
// PaymentMethodID, Provider, Wallet are required.
type PaymentRequestVaultItemSpecLinkParam struct {
	// Integer amount in minor currency units, at most 50000. With recurring, the
	// spending limit per period, not a lifetime total.
	Amount       int64  `json:"amount" api:"required"`
	Context      string `json:"context" api:"required"`
	Currency     string `json:"currency" api:"required"`
	MerchantName string `json:"merchant_name" api:"required"`
	MerchantURL  string `json:"merchant_url" api:"required" format:"uri"`
	// Payment-method ID returned by the referenced wallet's payment-method listing.
	// The provider decides whether the selected funding method can satisfy the card
	// request.
	PaymentMethodID string `json:"payment_method_id" api:"required"`
	// Connected Link wallet item key.
	Wallet    string                                         `json:"wallet" api:"required"`
	LineItems []PaymentRequestVaultItemSpecLinkLineItemParam `json:"line_items,omitzero"`
	Metadata  map[string]string                              `json:"metadata,omitzero"`
	// Recurring terms for a subscription or other repeated purchase. The amount
	// becomes the spending limit for each period of interval_count intervals, for
	// example every 2 weeks. The merchant schedules charges. The card stays ready
	// after each charge until it expires or is deleted; do not create a new card each
	// period. Deleting the card, its wallet or its vault first cancels the credential
	// with Link, so later charges decline; if Link cannot be reached, deletion returns
	// 409 provider_revocation_pending and should be retried. Deletion does not cancel
	// the subscription with the merchant. Recurring terms cannot be changed once the
	// card is authorized.
	Recurring PaymentRequestVaultItemSpecLinkRecurringParam `json:"recurring,omitzero"`
	Totals    []PaymentRequestVaultItemSpecLinkTotalParam   `json:"totals,omitzero"`
	// This field can be elided, and will marshal its zero value as "link".
	Provider constant.Link `json:"provider" default:"link"`
	paramObj
}

func (r PaymentRequestVaultItemSpecLinkParam) MarshalJSON() (data []byte, err error) {
	type shadow PaymentRequestVaultItemSpecLinkParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PaymentRequestVaultItemSpecLinkParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Name is required.
type PaymentRequestVaultItemSpecLinkLineItemParam struct {
	Name        string            `json:"name" api:"required"`
	Description param.Opt[string] `json:"description,omitzero"`
	ImageURL    param.Opt[string] `json:"image_url,omitzero"`
	ProductURL  param.Opt[string] `json:"product_url,omitzero"`
	Quantity    param.Opt[int64]  `json:"quantity,omitzero"`
	SKU         param.Opt[string] `json:"sku,omitzero"`
	// Unit amount in minor currency units.
	UnitAmount param.Opt[int64]                                    `json:"unit_amount,omitzero"`
	URL        param.Opt[string]                                   `json:"url,omitzero"`
	Totals     []PaymentRequestVaultItemSpecLinkLineItemTotalParam `json:"totals,omitzero"`
	paramObj
}

func (r PaymentRequestVaultItemSpecLinkLineItemParam) MarshalJSON() (data []byte, err error) {
	type shadow PaymentRequestVaultItemSpecLinkLineItemParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PaymentRequestVaultItemSpecLinkLineItemParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Amount, DisplayText, Type are required.
type PaymentRequestVaultItemSpecLinkLineItemTotalParam struct {
	// Total amount in minor currency units.
	Amount      int64  `json:"amount" api:"required"`
	DisplayText string `json:"display_text" api:"required"`
	Type        string `json:"type" api:"required"`
	paramObj
}

func (r PaymentRequestVaultItemSpecLinkLineItemTotalParam) MarshalJSON() (data []byte, err error) {
	type shadow PaymentRequestVaultItemSpecLinkLineItemTotalParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PaymentRequestVaultItemSpecLinkLineItemTotalParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Recurring terms for a subscription or other repeated purchase. The amount
// becomes the spending limit for each period of interval_count intervals, for
// example every 2 weeks. The merchant schedules charges. The card stays ready
// after each charge until it expires or is deleted; do not create a new card each
// period. Deleting the card, its wallet or its vault first cancels the credential
// with Link, so later charges decline; if Link cannot be reached, deletion returns
// 409 provider_revocation_pending and should be retried. Deletion does not cancel
// the subscription with the merchant. Recurring terms cannot be changed once the
// card is authorized.
//
// The property Interval is required.
type PaymentRequestVaultItemSpecLinkRecurringParam struct {
	// Any of "day", "week", "month", "year".
	Interval string `json:"interval,omitzero" api:"required"`
	// Number of intervals per period. Link defaults it to 1.
	IntervalCount param.Opt[int64] `json:"interval_count,omitzero"`
	paramObj
}

func (r PaymentRequestVaultItemSpecLinkRecurringParam) MarshalJSON() (data []byte, err error) {
	type shadow PaymentRequestVaultItemSpecLinkRecurringParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PaymentRequestVaultItemSpecLinkRecurringParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[PaymentRequestVaultItemSpecLinkRecurringParam](
		"interval", "day", "week", "month", "year",
	)
}

// The properties Amount, DisplayText, Type are required.
type PaymentRequestVaultItemSpecLinkTotalParam struct {
	// Total amount in minor currency units.
	Amount      int64  `json:"amount" api:"required"`
	DisplayText string `json:"display_text" api:"required"`
	Type        string `json:"type" api:"required"`
	paramObj
}

func (r PaymentRequestVaultItemSpecLinkTotalParam) MarshalJSON() (data []byte, err error) {
	type shadow PaymentRequestVaultItemSpecLinkTotalParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PaymentRequestVaultItemSpecLinkTotalParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// PaymentRequestVaultItemStateUnion contains all possible properties and values
// from [PaymentRequestVaultItemStateLink], [KernelCardState].
//
// Use the [PaymentRequestVaultItemStateUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type PaymentRequestVaultItemStateUnion struct {
	// Any of "link", "kernel".
	Provider string `json:"provider"`
	Status   string `json:"status"`
	// This field is from variant [PaymentRequestVaultItemStateLink].
	CredentialType string   `json:"credential_type"`
	Domains        []string `json:"domains"`
	// This field is a union of [PaymentRequestVaultItemStateLinkMasks],
	// [KernelCardStateMasks]
	Masks        PaymentRequestVaultItemStateUnionMasks `json:"masks"`
	StatusReason string                                 `json:"status_reason"`
	// This field is from variant [KernelCardState].
	Source KernelCardStateSource `json:"source"`
	// This field is from variant [KernelCardState].
	FundingStatus KernelCardStateFundingStatus `json:"funding_status"`
	// This field is from variant [KernelCardState].
	PaymentMethodID string `json:"payment_method_id"`
	JSON            struct {
		Provider        respjson.Field
		Status          respjson.Field
		CredentialType  respjson.Field
		Domains         respjson.Field
		Masks           respjson.Field
		StatusReason    respjson.Field
		Source          respjson.Field
		FundingStatus   respjson.Field
		PaymentMethodID respjson.Field
		raw             string
	} `json:"-"`
}

// anyPaymentRequestVaultItemState is implemented by each variant of
// [PaymentRequestVaultItemStateUnion] to add type safety for the return type of
// [PaymentRequestVaultItemStateUnion.AsAny]
type anyPaymentRequestVaultItemState interface {
	implPaymentRequestVaultItemStateUnion()
}

func (PaymentRequestVaultItemStateLink) implPaymentRequestVaultItemStateUnion() {}
func (KernelCardState) implPaymentRequestVaultItemStateUnion()                  {}

// Use the following switch statement to find the correct variant
//
//	switch variant := PaymentRequestVaultItemStateUnion.AsAny().(type) {
//	case kernel.PaymentRequestVaultItemStateLink:
//	case kernel.KernelCardState:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u PaymentRequestVaultItemStateUnion) AsAny() anyPaymentRequestVaultItemState {
	switch u.Provider {
	case "link":
		return u.AsLink()
	case "kernel":
		return u.AsKernel()
	}
	return nil
}

func (u PaymentRequestVaultItemStateUnion) AsLink() (v PaymentRequestVaultItemStateLink) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u PaymentRequestVaultItemStateUnion) AsKernel() (v KernelCardState) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u PaymentRequestVaultItemStateUnion) RawJSON() string { return u.JSON.raw }

func (r *PaymentRequestVaultItemStateUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// PaymentRequestVaultItemStateUnionMasks is an implicit subunion of
// [PaymentRequestVaultItemStateUnion]. PaymentRequestVaultItemStateUnionMasks
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [PaymentRequestVaultItemStateUnion].
type PaymentRequestVaultItemStateUnionMasks struct {
	Brand      string `json:"brand"`
	Last4      string `json:"last4"`
	TokenLast4 string `json:"token_last4"`
	JSON       struct {
		Brand      respjson.Field
		Last4      respjson.Field
		TokenLast4 respjson.Field
		raw        string
	} `json:"-"`
}

func (r *PaymentRequestVaultItemStateUnionMasks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Issued Link cards retain encrypted card material for the fill operation. Link
// cards do not expose aliases or support egress substitution.
type PaymentRequestVaultItemStateLink struct {
	Provider constant.Link `json:"provider" default:"link"`
	// recovery_required means an original provider operation has an unresolved outcome
	// and the card cannot be used. Reads keep observing a known provider request and
	// may clear the recovery. To continue, delete this card and create a new one;
	// deleting cancels the original request when its ID is known and keeps the
	// recovery evidence. The user may see an approval request for the original card
	// and should approve only the new one.
	//
	// Any of "requested", "pending_authorization", "ready", "consumed", "expired",
	// "declined", "recovery_required".
	Status string `json:"status" api:"required"`
	// The Link spend request's credential_type, set when authorize sends the request
	// to Link. Absent before authorize and after Link rejects the request; a ready
	// card without it fills like card. card is a Link virtual card; fill it with field
	// bindings. link_pay_token is a Link Pay Token that Kernel supplies through the
	// checkout's Link WebMCP tool; fill it without fields.
	//
	// Any of "card", "link_pay_token".
	CredentialType string                                `json:"credential_type"`
	Domains        []string                              `json:"domains"`
	Masks          PaymentRequestVaultItemStateLinkMasks `json:"masks"`
	StatusReason   string                                `json:"status_reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider       respjson.Field
		Status         respjson.Field
		CredentialType respjson.Field
		Domains        respjson.Field
		Masks          respjson.Field
		StatusReason   respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaymentRequestVaultItemStateLink) RawJSON() string { return r.JSON.raw }
func (r *PaymentRequestVaultItemStateLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PaymentRequestVaultItemStateLinkMasks struct {
	Brand string `json:"brand"`
	Last4 string `json:"last4"`
	// Last four digits of the network token presented to the merchant.
	TokenLast4  string            `json:"token_last4"`
	ExtraFields map[string]string `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Brand       respjson.Field
		Last4       respjson.Field
		TokenLast4  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaymentRequestVaultItemStateLinkMasks) RawJSON() string { return r.JSON.raw }
func (r *PaymentRequestVaultItemStateLinkMasks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Prepare an unused AgentCard card for a supported checkout. Deliver the returned
// approval URL and keep the approval page open. Poll the item until
// ready_to_submit, then submit native Pay before preparation.expires_at. Readiness
// lasts at most 30 seconds. Unused preparations expire automatically. Preparations
// are single-use even after failure or expiry; do not automatically retry and
// reconcile uncertain outcomes with the merchant.
//
// The properties Checkout, Type are required.
type PrepareCheckoutVaultItemOperationRequestParam struct {
	// Required when preparing an unused AgentCard card for a supported checkout
	// processor. Consent is bound to this browser and declared merchant origin, not a
	// tab. Wait for the item's ready_to_submit status before native Pay and submit
	// within its readiness deadline. Unused preparations expire automatically; every
	// preparation is single-use, including after failure or expiry.
	Checkout VaultCheckoutContextParam `json:"checkout,omitzero" api:"required"`
	// Any of "prepare_checkout".
	Type PrepareCheckoutVaultItemOperationRequestType `json:"type,omitzero" api:"required"`
	paramObj
}

func (r PrepareCheckoutVaultItemOperationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow PrepareCheckoutVaultItemOperationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrepareCheckoutVaultItemOperationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PrepareCheckoutVaultItemOperationRequestType string

const (
	PrepareCheckoutVaultItemOperationRequestTypePrepareCheckout PrepareCheckoutVaultItemOperationRequestType = "prepare_checkout"
)

// Let a browser attached to the item's vault create a passkey on a website and
// store it in an empty passkey field. Only invoke when the item advertises
// `register_passkey`; declare the field first, for example by adding an optional
// passkey field with a credential update. Returns immediately; there is no time
// limit. The next passkey a page in that browser creates
// (`navigator.credentials.create`) is generated by Kernel, stored in the field,
// and only then returned to the page, so the website never receives a passkey
// Kernel failed to store. Each browser has one pending registration; a later
// `register_passkey` replaces it. Drive the website's "add a passkey" flow with
// your own browser tools, then confirm by reading the item (the field reports
// `has_value`) or its `credential_passkey_registered` event, and by signing in
// with `arm_passkey`. Only ES256 passkeys are created.
//
// The properties BrowserID, Type are required.
type RegisterPasskeyVaultItemOperationRequestParam struct {
	// Browser session ID, not a reusable browser name.
	BrowserID string `json:"browser_id" api:"required"`
	// Any of "register_passkey".
	Type RegisterPasskeyVaultItemOperationRequestType `json:"type,omitzero" api:"required"`
	// Empty passkey field to store the new passkey in. Required when more than one
	// passkey field is empty.
	Field param.Opt[string] `json:"field,omitzero"`
	paramObj
}

func (r RegisterPasskeyVaultItemOperationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow RegisterPasskeyVaultItemOperationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RegisterPasskeyVaultItemOperationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RegisterPasskeyVaultItemOperationRequestType string

const (
	RegisterPasskeyVaultItemOperationRequestTypeRegisterPasskey RegisterPasskeyVaultItemOperationRequestType = "register_passkey"
)

// Remove one payment method from a Kernel wallet, only when the wallet advertises
// remove_payment_method. Removal deletes the stored card and blocks new purchases,
// fills and confirmations funded by it without affecting the wallet's other
// payment methods; the wallet stays connected even with no payment methods left. A
// purchase funded by the method with an unresolved outcome blocks removal with 409
// purchase_unresolved. If the provider outcome is uncertain the method stays in
// removal_pending and keeps refusing payments; retry the removal later. Removal is
// not proof that a payment did not occur. Scoped API keys require vaults:write in
// addition to vaults:use on this vault; otherwise the operation returns 403.
//
// The properties PaymentMethodID, Type are required.
type RemovePaymentMethodVaultItemOperationRequestParam struct {
	// ID from the wallet's payment_methods expansion.
	PaymentMethodID string `json:"payment_method_id" api:"required"`
	// Any of "remove_payment_method".
	Type RemovePaymentMethodVaultItemOperationRequestType `json:"type,omitzero" api:"required"`
	paramObj
}

func (r RemovePaymentMethodVaultItemOperationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow RemovePaymentMethodVaultItemOperationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RemovePaymentMethodVaultItemOperationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RemovePaymentMethodVaultItemOperationRequestType string

const (
	RemovePaymentMethodVaultItemOperationRequestTypeRemovePaymentMethod RemovePaymentMethodVaultItemOperationRequestType = "remove_payment_method"
)

type RemovePaymentMethodVaultItemOperationResult struct {
	PaymentMethodID string `json:"payment_method_id" api:"required"`
	// Any of "removed".
	Status RemovePaymentMethodVaultItemOperationResultStatus `json:"status" api:"required"`
	// Any of "remove_payment_method".
	Type RemovePaymentMethodVaultItemOperationResultType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PaymentMethodID respjson.Field
		Status          respjson.Field
		Type            respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RemovePaymentMethodVaultItemOperationResult) RawJSON() string { return r.JSON.raw }
func (r *RemovePaymentMethodVaultItemOperationResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RemovePaymentMethodVaultItemOperationResultStatus string

const (
	RemovePaymentMethodVaultItemOperationResultStatusRemoved RemovePaymentMethodVaultItemOperationResultStatus = "removed"
)

type RemovePaymentMethodVaultItemOperationResultType string

const (
	RemovePaymentMethodVaultItemOperationResultTypeRemovePaymentMethod RemovePaymentMethodVaultItemOperationResultType = "remove_payment_method"
)

// Explicitly prepare a fresh local verification session for the same Kernel Visa
// purchase and connected wallet, only when restart_verification is advertised.
// Kernel must have durable proof of an initial attestation failure before intent
// dispatch. Replaces the spend_approval capability and discards session-bound
// verification data without calling the provider or granting spend consent. The
// cardholder must use the new link, verify again and explicitly approve the
// purchase. Unknown intent creation, legacy unclassified recovery, enrollment
// completion, issuance and confirmation cannot restart. Do not automatically retry
// this operation.
//
// The property Type is required.
type RestartVerificationVaultItemOperationRequestParam struct {
	// Any of "restart_verification".
	Type RestartVerificationVaultItemOperationRequestType `json:"type,omitzero" api:"required"`
	paramObj
}

func (r RestartVerificationVaultItemOperationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow RestartVerificationVaultItemOperationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RestartVerificationVaultItemOperationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RestartVerificationVaultItemOperationRequestType string

const (
	RestartVerificationVaultItemOperationRequestTypeRestartVerification RestartVerificationVaultItemOperationRequestType = "restart_verification"
)

// Issued Shop Pay cards retain encrypted card material for the fill operation.
type ShopPayCardState struct {
	// Any of "shop_pay".
	Provider ShopPayCardStateProvider `json:"provider" api:"required"`
	// declined covers a request the shopper declined or that was cancelled. consumed
	// means the transaction outcome was reported with confirm_transaction; the card is
	// no longer stored and cannot be filled again, whatever the outcome.
	// recovery_required means a provider operation has an unresolved outcome and the
	// card cannot be used. When status_reason says the provider refused retrieval
	// before acceptance, no card was issued and a later read retries. Otherwise follow
	// status_reason: recovery for issuance can be abandoned by deleting the card and
	// creating a new one, and the shopper approves the new purchase separately.
	// Recovery while reporting a merchant transaction cannot be deleted and must be
	// reconciled with support.
	//
	// Any of "requested", "pending_authorization", "ready", "consumed", "expired",
	// "declined", "recovery_required".
	Status       ShopPayCardStateStatus `json:"status" api:"required"`
	Domains      []string               `json:"domains"`
	Masks        ShopPayCardStateMasks  `json:"masks"`
	StatusReason string                 `json:"status_reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider     respjson.Field
		Status       respjson.Field
		Domains      respjson.Field
		Masks        respjson.Field
		StatusReason respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShopPayCardState) RawJSON() string { return r.JSON.raw }
func (r *ShopPayCardState) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShopPayCardStateProvider string

const (
	ShopPayCardStateProviderShopPay ShopPayCardStateProvider = "shop_pay"
)

// declined covers a request the shopper declined or that was cancelled. consumed
// means the transaction outcome was reported with confirm_transaction; the card is
// no longer stored and cannot be filled again, whatever the outcome.
// recovery_required means a provider operation has an unresolved outcome and the
// card cannot be used. When status_reason says the provider refused retrieval
// before acceptance, no card was issued and a later read retries. Otherwise follow
// status_reason: recovery for issuance can be abandoned by deleting the card and
// creating a new one, and the shopper approves the new purchase separately.
// Recovery while reporting a merchant transaction cannot be deleted and must be
// reconciled with support.
type ShopPayCardStateStatus string

const (
	ShopPayCardStateStatusRequested            ShopPayCardStateStatus = "requested"
	ShopPayCardStateStatusPendingAuthorization ShopPayCardStateStatus = "pending_authorization"
	ShopPayCardStateStatusReady                ShopPayCardStateStatus = "ready"
	ShopPayCardStateStatusConsumed             ShopPayCardStateStatus = "consumed"
	ShopPayCardStateStatusExpired              ShopPayCardStateStatus = "expired"
	ShopPayCardStateStatusDeclined             ShopPayCardStateStatus = "declined"
	ShopPayCardStateStatusRecoveryRequired     ShopPayCardStateStatus = "recovery_required"
)

type ShopPayCardStateMasks struct {
	Brand string `json:"brand"`
	Last4 string `json:"last4"`
	// Last four digits of the network token presented to the merchant.
	TokenLast4  string            `json:"token_last4"`
	ExtraFields map[string]string `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Brand       respjson.Field
		Last4       respjson.Field
		TokenLast4  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShopPayCardStateMasks) RawJSON() string { return r.JSON.raw }
func (r *ShopPayCardStateMasks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Shop Pay purchase. amount is the limit the shopper approves; totals must include
// exactly one positive total no higher than it. context is shown to the shopper
// when they approve. Authorize it with the browser at final checkout: Kernel sends
// that page to Shop as the merchant and the card fills only on its origin. Without
// browser_id and page_url it authorizes for merchant_url. authorize returns an
// approval action for the shopper, who approves the purchase in Shop; share its
// URL unchanged when present. Report the merchant outcome with
// confirm_transaction, which ends the card.
type ShopPayCardVaultItemSpec struct {
	// Approval limit in minor currency units, at most 1000000.
	Amount int64 `json:"amount" api:"required"`
	// What is being bought and why, written for the shopper.
	Context string `json:"context" api:"required"`
	// Shop accepts USD spend requests only.
	Currency     string `json:"currency" api:"required"`
	MerchantName string `json:"merchant_name" api:"required"`
	// The merchant's https URL.
	MerchantURL string `json:"merchant_url" api:"required" format:"uri"`
	// Any of "shop_pay".
	Provider ShopPayCardVaultItemSpecProvider `json:"provider" api:"required"`
	Totals   []ShopPayCardVaultItemSpecTotal  `json:"totals" api:"required"`
	// Connected Shop Pay wallet item key.
	Wallet    string                             `json:"wallet" api:"required"`
	LineItems []ShopPayCardVaultItemSpecLineItem `json:"line_items"`
	// ISO 3166-1 alpha-2 country of the merchant.
	MerchantCountry string `json:"merchant_country"`
	// Card ID from the wallet's payment_methods expansion. Omit it to use the
	// shopper's preferred card.
	PaymentMethodID string `json:"payment_method_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount          respjson.Field
		Context         respjson.Field
		Currency        respjson.Field
		MerchantName    respjson.Field
		MerchantURL     respjson.Field
		Provider        respjson.Field
		Totals          respjson.Field
		Wallet          respjson.Field
		LineItems       respjson.Field
		MerchantCountry respjson.Field
		PaymentMethodID respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShopPayCardVaultItemSpec) RawJSON() string { return r.JSON.raw }
func (r *ShopPayCardVaultItemSpec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this ShopPayCardVaultItemSpec to a
// ShopPayCardVaultItemSpecParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// ShopPayCardVaultItemSpecParam.Overrides()
func (r ShopPayCardVaultItemSpec) ToParam() ShopPayCardVaultItemSpecParam {
	return param.Override[ShopPayCardVaultItemSpecParam](json.RawMessage(r.RawJSON()))
}

type ShopPayCardVaultItemSpecProvider string

const (
	ShopPayCardVaultItemSpecProviderShopPay ShopPayCardVaultItemSpecProvider = "shop_pay"
)

type ShopPayCardVaultItemSpecTotal struct {
	// Amount in minor currency units; discounts are negative.
	Amount int64 `json:"amount" api:"required"`
	// For example subtotal, fulfillment, tax, discount or total.
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShopPayCardVaultItemSpecTotal) RawJSON() string { return r.JSON.raw }
func (r *ShopPayCardVaultItemSpecTotal) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShopPayCardVaultItemSpecLineItem struct {
	Name     string `json:"name" api:"required"`
	Quantity int64  `json:"quantity" api:"required"`
	// Unit price in minor currency units.
	UnitAmount int64 `json:"unit_amount" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Quantity    respjson.Field
		UnitAmount  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShopPayCardVaultItemSpecLineItem) RawJSON() string { return r.JSON.raw }
func (r *ShopPayCardVaultItemSpecLineItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Shop Pay purchase. amount is the limit the shopper approves; totals must include
// exactly one positive total no higher than it. context is shown to the shopper
// when they approve. Authorize it with the browser at final checkout: Kernel sends
// that page to Shop as the merchant and the card fills only on its origin. Without
// browser_id and page_url it authorizes for merchant_url. authorize returns an
// approval action for the shopper, who approves the purchase in Shop; share its
// URL unchanged when present. Report the merchant outcome with
// confirm_transaction, which ends the card.
//
// The properties Amount, Context, Currency, MerchantName, MerchantURL, Provider,
// Totals, Wallet are required.
type ShopPayCardVaultItemSpecParam struct {
	// Approval limit in minor currency units, at most 1000000.
	Amount int64 `json:"amount" api:"required"`
	// What is being bought and why, written for the shopper.
	Context string `json:"context" api:"required"`
	// Shop accepts USD spend requests only.
	Currency     string `json:"currency" api:"required"`
	MerchantName string `json:"merchant_name" api:"required"`
	// The merchant's https URL.
	MerchantURL string `json:"merchant_url" api:"required" format:"uri"`
	// Any of "shop_pay".
	Provider ShopPayCardVaultItemSpecProvider     `json:"provider,omitzero" api:"required"`
	Totals   []ShopPayCardVaultItemSpecTotalParam `json:"totals,omitzero" api:"required"`
	// Connected Shop Pay wallet item key.
	Wallet string `json:"wallet" api:"required"`
	// ISO 3166-1 alpha-2 country of the merchant.
	MerchantCountry param.Opt[string] `json:"merchant_country,omitzero"`
	// Card ID from the wallet's payment_methods expansion. Omit it to use the
	// shopper's preferred card.
	PaymentMethodID param.Opt[string]                       `json:"payment_method_id,omitzero"`
	LineItems       []ShopPayCardVaultItemSpecLineItemParam `json:"line_items,omitzero"`
	paramObj
}

func (r ShopPayCardVaultItemSpecParam) MarshalJSON() (data []byte, err error) {
	type shadow ShopPayCardVaultItemSpecParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShopPayCardVaultItemSpecParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Amount, Type are required.
type ShopPayCardVaultItemSpecTotalParam struct {
	// Amount in minor currency units; discounts are negative.
	Amount int64 `json:"amount" api:"required"`
	// For example subtotal, fulfillment, tax, discount or total.
	Type string `json:"type" api:"required"`
	paramObj
}

func (r ShopPayCardVaultItemSpecTotalParam) MarshalJSON() (data []byte, err error) {
	type shadow ShopPayCardVaultItemSpecTotalParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShopPayCardVaultItemSpecTotalParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Name, Quantity, UnitAmount are required.
type ShopPayCardVaultItemSpecLineItemParam struct {
	Name     string `json:"name" api:"required"`
	Quantity int64  `json:"quantity" api:"required"`
	// Unit price in minor currency units.
	UnitAmount int64 `json:"unit_amount" api:"required"`
	paramObj
}

func (r ShopPayCardVaultItemSpecLineItemParam) MarshalJSON() (data []byte, err error) {
	type shadow ShopPayCardVaultItemSpecLineItemParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShopPayCardVaultItemSpecLineItemParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShopPayWalletState struct {
	// Any of "shop_pay".
	Provider ShopPayWalletStateProvider `json:"provider" api:"required"`
	// Any of "pending_authorization", "connected", "declined", "reconnect_required",
	// "degraded".
	Status       ShopPayWalletStateStatus `json:"status" api:"required"`
	StatusReason string                   `json:"status_reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider     respjson.Field
		Status       respjson.Field
		StatusReason respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShopPayWalletState) RawJSON() string { return r.JSON.raw }
func (r *ShopPayWalletState) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShopPayWalletStateProvider string

const (
	ShopPayWalletStateProviderShopPay ShopPayWalletStateProvider = "shop_pay"
)

type ShopPayWalletStateStatus string

const (
	ShopPayWalletStateStatusPendingAuthorization ShopPayWalletStateStatus = "pending_authorization"
	ShopPayWalletStateStatusConnected            ShopPayWalletStateStatus = "connected"
	ShopPayWalletStateStatusDeclined             ShopPayWalletStateStatus = "declined"
	ShopPayWalletStateStatusReconnectRequired    ShopPayWalletStateStatus = "reconnect_required"
	ShopPayWalletStateStatusDegraded             ShopPayWalletStateStatus = "degraded"
)

// Shop Pay wallet connected through Kernel's Shop app. Creation returns a
// shop_pay_oauth action: the shopper signs in to Shop and approves the connection,
// and the wallet connects. The connected wallet's payment_methods expansion lists
// the shopper's saved Shop Pay cards.
type ShopPayWalletVaultItemSpec struct {
	Authorization ShopPayWalletVaultItemSpecAuthorization `json:"authorization" api:"required"`
	// Any of "shop_pay".
	Provider ShopPayWalletVaultItemSpecProvider `json:"provider" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Authorization respjson.Field
		Provider      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShopPayWalletVaultItemSpec) RawJSON() string { return r.JSON.raw }
func (r *ShopPayWalletVaultItemSpec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this ShopPayWalletVaultItemSpec to a
// ShopPayWalletVaultItemSpecParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// ShopPayWalletVaultItemSpecParam.Overrides()
func (r ShopPayWalletVaultItemSpec) ToParam() ShopPayWalletVaultItemSpecParam {
	return param.Override[ShopPayWalletVaultItemSpecParam](json.RawMessage(r.RawJSON()))
}

type ShopPayWalletVaultItemSpecAuthorization struct {
	Client ShopPayWalletVaultItemSpecAuthorizationClient `json:"client" api:"required"`
	// Any of "oauth".
	Method string `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Client      respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShopPayWalletVaultItemSpecAuthorization) RawJSON() string { return r.JSON.raw }
func (r *ShopPayWalletVaultItemSpecAuthorization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShopPayWalletVaultItemSpecAuthorizationClient struct {
	// Any of "kernel_managed".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShopPayWalletVaultItemSpecAuthorizationClient) RawJSON() string { return r.JSON.raw }
func (r *ShopPayWalletVaultItemSpecAuthorizationClient) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShopPayWalletVaultItemSpecProvider string

const (
	ShopPayWalletVaultItemSpecProviderShopPay ShopPayWalletVaultItemSpecProvider = "shop_pay"
)

// Shop Pay wallet connected through Kernel's Shop app. Creation returns a
// shop_pay_oauth action: the shopper signs in to Shop and approves the connection,
// and the wallet connects. The connected wallet's payment_methods expansion lists
// the shopper's saved Shop Pay cards.
//
// The properties Authorization, Provider are required.
type ShopPayWalletVaultItemSpecParam struct {
	Authorization ShopPayWalletVaultItemSpecAuthorizationParam `json:"authorization,omitzero" api:"required"`
	// Any of "shop_pay".
	Provider ShopPayWalletVaultItemSpecProvider `json:"provider,omitzero" api:"required"`
	paramObj
}

func (r ShopPayWalletVaultItemSpecParam) MarshalJSON() (data []byte, err error) {
	type shadow ShopPayWalletVaultItemSpecParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShopPayWalletVaultItemSpecParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Client, Method are required.
type ShopPayWalletVaultItemSpecAuthorizationParam struct {
	Client ShopPayWalletVaultItemSpecAuthorizationClientParam `json:"client,omitzero" api:"required"`
	// Any of "oauth".
	Method string `json:"method,omitzero" api:"required"`
	paramObj
}

func (r ShopPayWalletVaultItemSpecAuthorizationParam) MarshalJSON() (data []byte, err error) {
	type shadow ShopPayWalletVaultItemSpecAuthorizationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShopPayWalletVaultItemSpecAuthorizationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ShopPayWalletVaultItemSpecAuthorizationParam](
		"method", "oauth",
	)
}

// The property Type is required.
type ShopPayWalletVaultItemSpecAuthorizationClientParam struct {
	// Any of "kernel_managed".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r ShopPayWalletVaultItemSpecAuthorizationClientParam) MarshalJSON() (data []byte, err error) {
	type shadow ShopPayWalletVaultItemSpecAuthorizationClientParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShopPayWalletVaultItemSpecAuthorizationClientParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ShopPayWalletVaultItemSpecAuthorizationClientParam](
		"type", "kernel_managed",
	)
}

// Billing address filled with the billing\_\* fill fields. Never returned.
type SingleUseCardBillingAddress struct {
	City string `json:"city"`
	// ISO 3166-1 alpha-2 code.
	Country    string `json:"country"`
	Line1      string `json:"line1"`
	Line2      string `json:"line2"`
	PostalCode string `json:"postal_code"`
	State      string `json:"state"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City        respjson.Field
		Country     respjson.Field
		Line1       respjson.Field
		Line2       respjson.Field
		PostalCode  respjson.Field
		State       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SingleUseCardBillingAddress) RawJSON() string { return r.JSON.raw }
func (r *SingleUseCardBillingAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SingleUseCardBillingAddress to a
// SingleUseCardBillingAddressParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SingleUseCardBillingAddressParam.Overrides()
func (r SingleUseCardBillingAddress) ToParam() SingleUseCardBillingAddressParam {
	return param.Override[SingleUseCardBillingAddressParam](json.RawMessage(r.RawJSON()))
}

// Billing address filled with the billing\_\* fill fields. Never returned.
type SingleUseCardBillingAddressParam struct {
	City param.Opt[string] `json:"city,omitzero"`
	// ISO 3166-1 alpha-2 code.
	Country    param.Opt[string] `json:"country,omitzero"`
	Line1      param.Opt[string] `json:"line1,omitzero"`
	Line2      param.Opt[string] `json:"line2,omitzero"`
	PostalCode param.Opt[string] `json:"postal_code,omitzero"`
	State      param.Opt[string] `json:"state,omitzero"`
	paramObj
}

func (r SingleUseCardBillingAddressParam) MarshalJSON() (data []byte, err error) {
	type shadow SingleUseCardBillingAddressParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SingleUseCardBillingAddressParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultCardAliases struct {
	Cvc      string `json:"cvc" api:"required"`
	ExpMonth string `json:"exp_month" api:"required"`
	ExpYear  string `json:"exp_year" api:"required"`
	Number   string `json:"number" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cvc         respjson.Field
		ExpMonth    respjson.Field
		ExpYear     respjson.Field
		Number      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultCardAliases) RawJSON() string { return r.JSON.raw }
func (r *VaultCardAliases) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Required when preparing an unused AgentCard card for a supported checkout
// processor. Consent is bound to this browser and declared merchant origin, not a
// tab. Wait for the item's ready_to_submit status before native Pay and submit
// within its readiness deadline. Unused preparations expire automatically; every
// preparation is single-use, including after failure or expiry.
//
// The properties BrowserID, Environment, MerchantOrigin are required.
type VaultCheckoutContextParam struct {
	// Active browser session with this vault bound to it.
	BrowserID string `json:"browser_id" api:"required"`
	// Use production or sandbox for Square, Braintree, Worldpay and Adyen; shared for
	// Bambora and Mercado Pago. Shared endpoints do not establish test mode. Merchant
	// credentials/configuration determine processor test mode, independently of the
	// AgentCard credential mode.
	//
	// Any of "production", "sandbox", "shared".
	Environment VaultCheckoutContextEnvironment `json:"environment,omitzero" api:"required"`
	// Canonical HTTPS origin of the top-level merchant document, not a processor
	// iframe. HTTP localhost is accepted for tests.
	MerchantOrigin string `json:"merchant_origin" api:"required"`
	// Checkout processor. Omit for Square compatibility. Adyen supports fresh-card
	// Sessions requests on Adyen hosts only. Use public dummy card fields, not vault
	// aliases. The unique armed preparation is associated with the subsequent eligible
	// request from this browser and declared merchant origin; competing preparations
	// are rejected.
	//
	// Any of "square", "braintree", "worldpay", "bambora", "mercado_pago", "adyen".
	Psp AgentcardPreparedProcessor `json:"psp,omitzero"`
	paramObj
}

func (r VaultCheckoutContextParam) MarshalJSON() (data []byte, err error) {
	type shadow VaultCheckoutContextParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultCheckoutContextParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Use production or sandbox for Square, Braintree, Worldpay and Adyen; shared for
// Bambora and Mercado Pago. Shared endpoints do not establish test mode. Merchant
// credentials/configuration determine processor test mode, independently of the
// AgentCard credential mode.
type VaultCheckoutContextEnvironment string

const (
	VaultCheckoutContextEnvironmentProduction VaultCheckoutContextEnvironment = "production"
	VaultCheckoutContextEnvironmentSandbox    VaultCheckoutContextEnvironment = "sandbox"
	VaultCheckoutContextEnvironmentShared     VaultCheckoutContextEnvironment = "shared"
)

// The properties Field, Selector are required.
type VaultFillFieldParam struct {
	// A credential field name from the item's declared fields (Kernel) or state.fields
	// from a single-item read (managed auth), or a supported card field. Unset
	// credential fields cannot be filled.
	Field    string `json:"field" api:"required"`
	Selector string `json:"selector" api:"required"`
	// Required only for a card's combined expiration field. Forbidden for other card
	// fields and all credential fields.
	//
	// Any of "MM/YY", "MM/YYYY".
	Format VaultFillFieldFormat `json:"format,omitzero"`
	paramObj
}

func (r VaultFillFieldParam) MarshalJSON() (data []byte, err error) {
	type shadow VaultFillFieldParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultFillFieldParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Required only for a card's combined expiration field. Forbidden for other card
// fields and all credential fields.
type VaultFillFieldFormat string

const (
	VaultFillFieldFormatMmYy   VaultFillFieldFormat = "MM/YY"
	VaultFillFieldFormatMmYyyy VaultFillFieldFormat = "MM/YYYY"
)

type VaultFillFieldResult struct {
	// Zero-based index into the request fields array.
	Index int64 `json:"index" api:"required"`
	// Filled means the fill action completed, not that the website retained or
	// accepted the value.
	//
	// Any of "filled", "failed", "not_attempted", "unknown".
	Status VaultFillFieldResultStatus `json:"status" api:"required"`
	// Present only for failed or unknown fields. Never includes secret values, DOM
	// content, or raw browser errors.
	//
	// Any of "target_changed", "element_not_found", "ambiguous_selector",
	// "element_not_editable", "option_not_found", "timeout", "execution_failed".
	ErrorCode VaultFillFieldResultErrorCode `json:"error_code"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Index       respjson.Field
		Status      respjson.Field
		ErrorCode   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultFillFieldResult) RawJSON() string { return r.JSON.raw }
func (r *VaultFillFieldResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Filled means the fill action completed, not that the website retained or
// accepted the value.
type VaultFillFieldResultStatus string

const (
	VaultFillFieldResultStatusFilled       VaultFillFieldResultStatus = "filled"
	VaultFillFieldResultStatusFailed       VaultFillFieldResultStatus = "failed"
	VaultFillFieldResultStatusNotAttempted VaultFillFieldResultStatus = "not_attempted"
	VaultFillFieldResultStatusUnknown      VaultFillFieldResultStatus = "unknown"
)

// Present only for failed or unknown fields. Never includes secret values, DOM
// content, or raw browser errors.
type VaultFillFieldResultErrorCode string

const (
	VaultFillFieldResultErrorCodeTargetChanged      VaultFillFieldResultErrorCode = "target_changed"
	VaultFillFieldResultErrorCodeElementNotFound    VaultFillFieldResultErrorCode = "element_not_found"
	VaultFillFieldResultErrorCodeAmbiguousSelector  VaultFillFieldResultErrorCode = "ambiguous_selector"
	VaultFillFieldResultErrorCodeElementNotEditable VaultFillFieldResultErrorCode = "element_not_editable"
	VaultFillFieldResultErrorCodeOptionNotFound     VaultFillFieldResultErrorCode = "option_not_found"
	VaultFillFieldResultErrorCodeTimeout            VaultFillFieldResultErrorCode = "timeout"
	VaultFillFieldResultErrorCodeExecutionFailed    VaultFillFieldResultErrorCode = "execution_failed"
)

// VaultItemUnion contains all possible properties and values from
// [VaultItemWallet], [VaultItemCard], [PaymentRequestVaultItem],
// [CredentialAccountVaultItem], [CredentialVaultItem].
//
// Use the [VaultItemUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type VaultItemUnion struct {
	ID string `json:"id"`
	// This field is a union of [[]VaultItemWalletAvailableExpansion],
	// [[]VaultItemCardAvailableExpansion],
	// [[]PaymentRequestVaultItemAvailableExpansion],
	// [[]CredentialAccountVaultItemAvailableExpansion],
	// [[]CredentialVaultItemAvailableExpansion]
	AvailableExpansions VaultItemUnionAvailableExpansions `json:"available_expansions"`
	// This field is a union of [[]VaultItemWalletAvailableOperation],
	// [[]VaultItemCardAvailableOperation],
	// [[]PaymentRequestVaultItemAvailableOperation],
	// [[]CredentialAccountVaultItemAvailableOperation],
	// [[]CredentialVaultItemAvailableOperation]
	AvailableOperations VaultItemUnionAvailableOperations `json:"available_operations"`
	CreatedAt           time.Time                         `json:"created_at"`
	Key                 string                            `json:"key"`
	// This field is a union of [WalletVaultItemSpecUnion], [CardVaultItemSpecUnion],
	// [PaymentRequestVaultItemSpecUnion], [OnePasswordCredentialAccountSpec],
	// [CredentialVaultItemSpecUnion]
	Spec VaultItemUnionSpec `json:"spec"`
	// This field is a union of [WalletVaultItemStateUnion], [CardVaultItemStateUnion],
	// [PaymentRequestVaultItemStateUnion], [OnePasswordCredentialAccountState],
	// [CredentialVaultItemStateUnion]
	State VaultItemUnionState `json:"state"`
	// Any of "wallet", "card", "payment_request", "credential_account", "credential".
	Type      string    `json:"type"`
	UpdatedAt time.Time `json:"updated_at"`
	// This field is a union of [VaultItemActionUnion], [OnePasswordOAuthAction],
	// [CredentialVaultItemActionUnion]
	Action VaultItemUnionAction `json:"action"`
	// This field is from variant [VaultItemWallet].
	Description string `json:"description"`
	// This field is from variant [VaultItemWallet].
	Expanded  VaultItemWalletExpanded `json:"expanded"`
	ExpiresAt time.Time               `json:"expires_at"`
	// This field is from variant [CredentialVaultItem].
	Version int64 `json:"version"`
	JSON    struct {
		ID                  respjson.Field
		AvailableExpansions respjson.Field
		AvailableOperations respjson.Field
		CreatedAt           respjson.Field
		Key                 respjson.Field
		Spec                respjson.Field
		State               respjson.Field
		Type                respjson.Field
		UpdatedAt           respjson.Field
		Action              respjson.Field
		Description         respjson.Field
		Expanded            respjson.Field
		ExpiresAt           respjson.Field
		Version             respjson.Field
		raw                 string
	} `json:"-"`
}

// anyVaultItem is implemented by each variant of [VaultItemUnion] to add type
// safety for the return type of [VaultItemUnion.AsAny]
type anyVaultItem interface {
	implVaultItemUnion()
}

func (VaultItemWallet) implVaultItemUnion()            {}
func (VaultItemCard) implVaultItemUnion()              {}
func (PaymentRequestVaultItem) implVaultItemUnion()    {}
func (CredentialAccountVaultItem) implVaultItemUnion() {}
func (CredentialVaultItem) implVaultItemUnion()        {}

// Use the following switch statement to find the correct variant
//
//	switch variant := VaultItemUnion.AsAny().(type) {
//	case kernel.VaultItemWallet:
//	case kernel.VaultItemCard:
//	case kernel.PaymentRequestVaultItem:
//	case kernel.CredentialAccountVaultItem:
//	case kernel.CredentialVaultItem:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u VaultItemUnion) AsAny() anyVaultItem {
	switch u.Type {
	case "wallet":
		return u.AsWallet()
	case "card":
		return u.AsCard()
	case "payment_request":
		return u.AsPaymentRequest()
	case "credential_account":
		return u.AsCredentialAccount()
	case "credential":
		return u.AsCredential()
	}
	return nil
}

func (u VaultItemUnion) AsWallet() (v VaultItemWallet) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemUnion) AsCard() (v VaultItemCard) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemUnion) AsPaymentRequest() (v PaymentRequestVaultItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemUnion) AsCredentialAccount() (v CredentialAccountVaultItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemUnion) AsCredential() (v CredentialVaultItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u VaultItemUnion) RawJSON() string { return u.JSON.raw }

func (r *VaultItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemUnionAvailableExpansions is an implicit subunion of [VaultItemUnion].
// VaultItemUnionAvailableExpansions provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfVaultItemWalletAvailableExpansions
// OfVaultItemCardAvailableExpansions OfPaymentRequestVaultItemAvailableExpansions
// OfCredentialAccountVaultItemAvailableExpansions
// OfCredentialVaultItemAvailableExpansions]
type VaultItemUnionAvailableExpansions struct {
	// This field will be present if the value is a
	// [[]VaultItemWalletAvailableExpansion] instead of an object.
	OfVaultItemWalletAvailableExpansions []VaultItemWalletAvailableExpansion `json:",inline"`
	// This field will be present if the value is a [[]VaultItemCardAvailableExpansion]
	// instead of an object.
	OfVaultItemCardAvailableExpansions []VaultItemCardAvailableExpansion `json:",inline"`
	// This field will be present if the value is a
	// [[]PaymentRequestVaultItemAvailableExpansion] instead of an object.
	OfPaymentRequestVaultItemAvailableExpansions []PaymentRequestVaultItemAvailableExpansion `json:",inline"`
	// This field will be present if the value is a
	// [[]CredentialAccountVaultItemAvailableExpansion] instead of an object.
	OfCredentialAccountVaultItemAvailableExpansions []CredentialAccountVaultItemAvailableExpansion `json:",inline"`
	// This field will be present if the value is a
	// [[]CredentialVaultItemAvailableExpansion] instead of an object.
	OfCredentialVaultItemAvailableExpansions []CredentialVaultItemAvailableExpansion `json:",inline"`
	JSON                                     struct {
		OfVaultItemWalletAvailableExpansions            respjson.Field
		OfVaultItemCardAvailableExpansions              respjson.Field
		OfPaymentRequestVaultItemAvailableExpansions    respjson.Field
		OfCredentialAccountVaultItemAvailableExpansions respjson.Field
		OfCredentialVaultItemAvailableExpansions        respjson.Field
		raw                                             string
	} `json:"-"`
}

func (r *VaultItemUnionAvailableExpansions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemUnionAvailableOperations is an implicit subunion of [VaultItemUnion].
// VaultItemUnionAvailableOperations provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfVaultItemWalletAvailableOperations
// OfVaultItemCardAvailableOperations OfPaymentRequestVaultItemAvailableOperations
// OfCredentialAccountVaultItemAvailableOperations
// OfCredentialVaultItemAvailableOperations]
type VaultItemUnionAvailableOperations struct {
	// This field will be present if the value is a
	// [[]VaultItemWalletAvailableOperation] instead of an object.
	OfVaultItemWalletAvailableOperations []VaultItemWalletAvailableOperation `json:",inline"`
	// This field will be present if the value is a [[]VaultItemCardAvailableOperation]
	// instead of an object.
	OfVaultItemCardAvailableOperations []VaultItemCardAvailableOperation `json:",inline"`
	// This field will be present if the value is a
	// [[]PaymentRequestVaultItemAvailableOperation] instead of an object.
	OfPaymentRequestVaultItemAvailableOperations []PaymentRequestVaultItemAvailableOperation `json:",inline"`
	// This field will be present if the value is a
	// [[]CredentialAccountVaultItemAvailableOperation] instead of an object.
	OfCredentialAccountVaultItemAvailableOperations []CredentialAccountVaultItemAvailableOperation `json:",inline"`
	// This field will be present if the value is a
	// [[]CredentialVaultItemAvailableOperation] instead of an object.
	OfCredentialVaultItemAvailableOperations []CredentialVaultItemAvailableOperation `json:",inline"`
	JSON                                     struct {
		OfVaultItemWalletAvailableOperations            respjson.Field
		OfVaultItemCardAvailableOperations              respjson.Field
		OfPaymentRequestVaultItemAvailableOperations    respjson.Field
		OfCredentialAccountVaultItemAvailableOperations respjson.Field
		OfCredentialVaultItemAvailableOperations        respjson.Field
		raw                                             string
	} `json:"-"`
}

func (r *VaultItemUnionAvailableOperations) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemUnionSpec is an implicit subunion of [VaultItemUnion].
// VaultItemUnionSpec provides convenient access to the sub-properties of the
// union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemUnion].
type VaultItemUnionSpec struct {
	// This field is a union of [WalletVaultItemSpecLinkAuthorization],
	// [ShopPayWalletVaultItemSpecAuthorization],
	// [OnePasswordCredentialAccountSpecAuthorization]
	Authorization VaultItemUnionSpecAuthorization `json:"authorization"`
	Provider      string                          `json:"provider"`
	// This field is a union of [WalletVaultItemSpecAgentcardProviderConfig],
	// [VgsWalletVaultItemSpecProviderConfig]
	ProviderConfig VaultItemUnionSpecProviderConfig `json:"provider_config"`
	// This field is from variant [WalletVaultItemSpecUnion].
	UserID          string `json:"user_id"`
	Amount          int64  `json:"amount"`
	Context         string `json:"context"`
	Currency        string `json:"currency"`
	MerchantName    string `json:"merchant_name"`
	MerchantURL     string `json:"merchant_url"`
	PaymentMethodID string `json:"payment_method_id"`
	Wallet          string `json:"wallet"`
	// This field is a union of [[]CardVaultItemSpecLinkLineItem],
	// [[]CardVaultItemSpecAgentcardLineItem], [[]ShopPayCardVaultItemSpecLineItem],
	// [[]PaymentRequestVaultItemSpecLinkLineItem]
	LineItems VaultItemUnionSpecLineItems `json:"line_items"`
	Metadata  map[string]string           `json:"metadata"`
	// This field is a union of [CardVaultItemSpecLinkRecurring],
	// [PaymentRequestVaultItemSpecLinkRecurring]
	Recurring VaultItemUnionSpecRecurring `json:"recurring"`
	// This field is a union of [[]CardVaultItemSpecLinkTotal],
	// [[]ShopPayCardVaultItemSpecTotal], [[]PaymentRequestVaultItemSpecLinkTotal]
	Totals VaultItemUnionSpecTotals `json:"totals"`
	// This field is from variant [CardVaultItemSpecUnion].
	Merchant string `json:"merchant"`
	// This field is from variant [CardVaultItemSpecUnion].
	CardID string `json:"card_id"`
	// This field is from variant [CardVaultItemSpecUnion].
	CheckoutOrigin string `json:"checkout_origin"`
	// This field is from variant [CardVaultItemSpecUnion].
	Discount int64 `json:"discount"`
	// This field is from variant [CardVaultItemSpecUnion].
	Shipping int64 `json:"shipping"`
	// This field is from variant [CardVaultItemSpecUnion].
	Subtotal int64 `json:"subtotal"`
	// This field is from variant [CardVaultItemSpecUnion].
	Tax int64 `json:"tax"`
	// This field is from variant [CardVaultItemSpecUnion].
	ExpiresAt            time.Time `json:"expires_at"`
	MerchantCategory     string    `json:"merchant_category"`
	MerchantCategoryCode string    `json:"merchant_category_code"`
	MerchantCountry      string    `json:"merchant_country"`
	// This field is from variant [CardVaultItemSpecUnion].
	SingleUseCard KernelSingleUseCard `json:"single_use_card"`
	// This field is from variant [CardVaultItemSpecUnion].
	Card VgsCardInput `json:"card"`
	// This field is from variant [CardVaultItemSpecUnion].
	CardMode VgsCardVaultItemSpecCardMode `json:"card_mode"`
	// This field is from variant [CredentialVaultItemSpecUnion].
	Fields      []CredentialVaultFieldDefinition `json:"fields"`
	Description string                           `json:"description"`
	// This field is from variant [CredentialVaultItemSpecUnion].
	Domain string `json:"domain"`
	// This field is from variant [CredentialVaultItemSpecUnion].
	Requests OnePasswordCredentialVaultItemSpecRequests `json:"requests"`
	// This field is from variant [CredentialVaultItemSpecUnion].
	AccessTokenExpiresAt time.Time `json:"access_token_expires_at"`
	// This field is from variant [CredentialVaultItemSpecUnion].
	Account string `json:"account"`
	// This field is from variant [CredentialVaultItemSpecUnion].
	ConnectionID string `json:"connection_id"`
	JSON         struct {
		Authorization        respjson.Field
		Provider             respjson.Field
		ProviderConfig       respjson.Field
		UserID               respjson.Field
		Amount               respjson.Field
		Context              respjson.Field
		Currency             respjson.Field
		MerchantName         respjson.Field
		MerchantURL          respjson.Field
		PaymentMethodID      respjson.Field
		Wallet               respjson.Field
		LineItems            respjson.Field
		Metadata             respjson.Field
		Recurring            respjson.Field
		Totals               respjson.Field
		Merchant             respjson.Field
		CardID               respjson.Field
		CheckoutOrigin       respjson.Field
		Discount             respjson.Field
		Shipping             respjson.Field
		Subtotal             respjson.Field
		Tax                  respjson.Field
		ExpiresAt            respjson.Field
		MerchantCategory     respjson.Field
		MerchantCategoryCode respjson.Field
		MerchantCountry      respjson.Field
		SingleUseCard        respjson.Field
		Card                 respjson.Field
		CardMode             respjson.Field
		Fields               respjson.Field
		Description          respjson.Field
		Domain               respjson.Field
		Requests             respjson.Field
		AccessTokenExpiresAt respjson.Field
		Account              respjson.Field
		ConnectionID         respjson.Field
		raw                  string
	} `json:"-"`
}

func (r *VaultItemUnionSpec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemUnionSpecAuthorization is an implicit subunion of [VaultItemUnion].
// VaultItemUnionSpecAuthorization provides convenient access to the sub-properties
// of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemUnion].
type VaultItemUnionSpecAuthorization struct {
	// This field is a union of [WalletVaultItemSpecLinkAuthorizationClientUnion],
	// [ShopPayWalletVaultItemSpecAuthorizationClient],
	// [OnePasswordCredentialAccountSpecAuthorizationClient]
	Client VaultItemUnionSpecAuthorizationClient `json:"client"`
	Method string                                `json:"method"`
	// This field is from variant [WalletVaultItemSpecLinkAuthorization].
	TokenRefresh string `json:"token_refresh"`
	JSON         struct {
		Client       respjson.Field
		Method       respjson.Field
		TokenRefresh respjson.Field
		raw          string
	} `json:"-"`
}

func (r *VaultItemUnionSpecAuthorization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemUnionSpecAuthorizationClient is an implicit subunion of
// [VaultItemUnion]. VaultItemUnionSpecAuthorizationClient provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemUnion].
type VaultItemUnionSpecAuthorizationClient struct {
	Type string `json:"type"`
	// This field is from variant [WalletVaultItemSpecLinkAuthorizationClientUnion].
	ProviderConfig WalletVaultItemSpecLinkAuthorizationClientCustomerManagedProviderConfig `json:"provider_config"`
	JSON           struct {
		Type           respjson.Field
		ProviderConfig respjson.Field
		raw            string
	} `json:"-"`
}

func (r *VaultItemUnionSpecAuthorizationClient) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemUnionSpecProviderConfig is an implicit subunion of [VaultItemUnion].
// VaultItemUnionSpecProviderConfig provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemUnion].
type VaultItemUnionSpecProviderConfig struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	JSON struct {
		ID   respjson.Field
		Name respjson.Field
		raw  string
	} `json:"-"`
}

func (r *VaultItemUnionSpecProviderConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemUnionSpecLineItems is an implicit subunion of [VaultItemUnion].
// VaultItemUnionSpecLineItems provides convenient access to the sub-properties of
// the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfCardVaultItemSpecLinkLineItems
// OfCardVaultItemSpecAgentcardLineItems OfShopPayCardVaultItemSpecLineItems
// OfPaymentRequestVaultItemSpecLinkLineItems]
type VaultItemUnionSpecLineItems struct {
	// This field will be present if the value is a [[]CardVaultItemSpecLinkLineItem]
	// instead of an object.
	OfCardVaultItemSpecLinkLineItems []CardVaultItemSpecLinkLineItem `json:",inline"`
	// This field will be present if the value is a
	// [[]CardVaultItemSpecAgentcardLineItem] instead of an object.
	OfCardVaultItemSpecAgentcardLineItems []CardVaultItemSpecAgentcardLineItem `json:",inline"`
	// This field will be present if the value is a
	// [[]ShopPayCardVaultItemSpecLineItem] instead of an object.
	OfShopPayCardVaultItemSpecLineItems []ShopPayCardVaultItemSpecLineItem `json:",inline"`
	// This field will be present if the value is a
	// [[]PaymentRequestVaultItemSpecLinkLineItem] instead of an object.
	OfPaymentRequestVaultItemSpecLinkLineItems []PaymentRequestVaultItemSpecLinkLineItem `json:",inline"`
	JSON                                       struct {
		OfCardVaultItemSpecLinkLineItems           respjson.Field
		OfCardVaultItemSpecAgentcardLineItems      respjson.Field
		OfShopPayCardVaultItemSpecLineItems        respjson.Field
		OfPaymentRequestVaultItemSpecLinkLineItems respjson.Field
		raw                                        string
	} `json:"-"`
}

func (r *VaultItemUnionSpecLineItems) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemUnionSpecRecurring is an implicit subunion of [VaultItemUnion].
// VaultItemUnionSpecRecurring provides convenient access to the sub-properties of
// the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemUnion].
type VaultItemUnionSpecRecurring struct {
	Interval      string `json:"interval"`
	IntervalCount int64  `json:"interval_count"`
	JSON          struct {
		Interval      respjson.Field
		IntervalCount respjson.Field
		raw           string
	} `json:"-"`
}

func (r *VaultItemUnionSpecRecurring) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemUnionSpecTotals is an implicit subunion of [VaultItemUnion].
// VaultItemUnionSpecTotals provides convenient access to the sub-properties of the
// union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfCardVaultItemSpecLinkTotals OfShopPayCardVaultItemSpecTotals
// OfPaymentRequestVaultItemSpecLinkTotals]
type VaultItemUnionSpecTotals struct {
	// This field will be present if the value is a [[]CardVaultItemSpecLinkTotal]
	// instead of an object.
	OfCardVaultItemSpecLinkTotals []CardVaultItemSpecLinkTotal `json:",inline"`
	// This field will be present if the value is a [[]ShopPayCardVaultItemSpecTotal]
	// instead of an object.
	OfShopPayCardVaultItemSpecTotals []ShopPayCardVaultItemSpecTotal `json:",inline"`
	// This field will be present if the value is a
	// [[]PaymentRequestVaultItemSpecLinkTotal] instead of an object.
	OfPaymentRequestVaultItemSpecLinkTotals []PaymentRequestVaultItemSpecLinkTotal `json:",inline"`
	JSON                                    struct {
		OfCardVaultItemSpecLinkTotals           respjson.Field
		OfShopPayCardVaultItemSpecTotals        respjson.Field
		OfPaymentRequestVaultItemSpecLinkTotals respjson.Field
		raw                                     string
	} `json:"-"`
}

func (r *VaultItemUnionSpecTotals) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemUnionState is an implicit subunion of [VaultItemUnion].
// VaultItemUnionState provides convenient access to the sub-properties of the
// union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemUnion].
type VaultItemUnionState struct {
	Provider     string `json:"provider"`
	Status       string `json:"status"`
	StatusReason string `json:"status_reason"`
	// This field is from variant [WalletVaultItemStateUnion].
	UserID         string   `json:"user_id"`
	CredentialType string   `json:"credential_type"`
	Domains        []string `json:"domains"`
	// This field is a union of [CardVaultItemStateLinkMasks],
	// [CardVaultItemStateAgentcardMasks], [KernelCardStateMasks],
	// [ShopPayCardStateMasks], [VgsCardStateMasks],
	// [PaymentRequestVaultItemStateLinkMasks]
	Masks VaultItemUnionStateMasks `json:"masks"`
	// This field is from variant [CardVaultItemStateUnion].
	Aliases VaultCardAliases `json:"aliases"`
	// This field is from variant [CardVaultItemStateUnion].
	Authorization AgentcardCheckoutAuthorization `json:"authorization"`
	// This field is from variant [CardVaultItemStateUnion].
	Preparation AgentcardCheckoutPreparation `json:"preparation"`
	// This field is from variant [CardVaultItemStateUnion],
	// [PaymentRequestVaultItemStateUnion].
	Source KernelCardStateSource `json:"source"`
	// This field is from variant [CardVaultItemStateUnion],
	// [PaymentRequestVaultItemStateUnion].
	FundingStatus KernelCardStateFundingStatus `json:"funding_status"`
	// This field is from variant [CardVaultItemStateUnion],
	// [PaymentRequestVaultItemStateUnion].
	PaymentMethodID string `json:"payment_method_id"`
	// This field is a union of [map[string]CredentialVaultFieldState],
	// [map[string]ManagedAuthCredentialVaultField]
	Fields VaultItemUnionStateFields `json:"fields"`
	// This field is from variant [CredentialVaultItemStateUnion].
	AccessRequest OnePasswordCredentialVaultItemStateAccessRequest `json:"access_request"`
	// This field is from variant [CredentialVaultItemStateUnion].
	AccessRequestID string `json:"access_request_id"`
	JSON            struct {
		Provider        respjson.Field
		Status          respjson.Field
		StatusReason    respjson.Field
		UserID          respjson.Field
		CredentialType  respjson.Field
		Domains         respjson.Field
		Masks           respjson.Field
		Aliases         respjson.Field
		Authorization   respjson.Field
		Preparation     respjson.Field
		Source          respjson.Field
		FundingStatus   respjson.Field
		PaymentMethodID respjson.Field
		Fields          respjson.Field
		AccessRequest   respjson.Field
		AccessRequestID respjson.Field
		raw             string
	} `json:"-"`
}

func (r *VaultItemUnionState) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemUnionStateMasks is an implicit subunion of [VaultItemUnion].
// VaultItemUnionStateMasks provides convenient access to the sub-properties of the
// union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemUnion].
type VaultItemUnionStateMasks struct {
	Brand      string `json:"brand"`
	Last4      string `json:"last4"`
	TokenLast4 string `json:"token_last4"`
	JSON       struct {
		Brand      respjson.Field
		Last4      respjson.Field
		TokenLast4 respjson.Field
		raw        string
	} `json:"-"`
}

func (r *VaultItemUnionStateMasks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemUnionStateFields is an implicit subunion of [VaultItemUnion].
// VaultItemUnionStateFields provides convenient access to the sub-properties of
// the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemUnion].
type VaultItemUnionStateFields struct {
	// This field is from variant [map[string]CredentialVaultFieldState].
	HasValue bool `json:"has_value"`
	// This field is from variant [map[string]CredentialVaultFieldState].
	Value string `json:"value"`
	// This field is from variant [map[string]ManagedAuthCredentialVaultField].
	Type CredentialVaultFieldType `json:"type"`
	JSON struct {
		HasValue respjson.Field
		Value    respjson.Field
		Type     respjson.Field
		raw      string
	} `json:"-"`
}

func (r *VaultItemUnionStateFields) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemUnionAction is an implicit subunion of [VaultItemUnion].
// VaultItemUnionAction provides convenient access to the sub-properties of the
// union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemUnion].
type VaultItemUnionAction struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	// This field is from variant [VaultItemActionUnion], [OnePasswordOAuthAction].
	ConnectURL string `json:"connect_url"`
	// This field is from variant [VaultItemActionUnion].
	CaptureToken string `json:"capture_token"`
	// This field is from variant [CredentialVaultItemActionUnion].
	ExpiresAt time.Time `json:"expires_at"`
	// This field is from variant [CredentialVaultItemActionUnion].
	AccessRequestReference string `json:"access_request_reference"`
	// This field is from variant [CredentialVaultItemActionUnion].
	Instructions string `json:"instructions"`
	JSON         struct {
		Name                   respjson.Field
		URL                    respjson.Field
		ConnectURL             respjson.Field
		CaptureToken           respjson.Field
		ExpiresAt              respjson.Field
		AccessRequestReference respjson.Field
		Instructions           respjson.Field
		raw                    string
	} `json:"-"`
}

func (r *VaultItemUnionAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultItemWallet struct {
	ID                  string                              `json:"id" api:"required"`
	AvailableExpansions []VaultItemWalletAvailableExpansion `json:"available_expansions" api:"required"`
	AvailableOperations []VaultItemWalletAvailableOperation `json:"available_operations" api:"required"`
	CreatedAt           time.Time                           `json:"created_at" api:"required" format:"date-time"`
	// Immutable item key assigned when the item is created.
	Key string `json:"key" api:"required"`
	// AgentCard wallet. Omit provider_config to use Kernel-managed credentials, or
	// select a customer-owned configuration. Mode (sandbox vs live) is determined by
	// the selected credential; there is no per-item test flag. Without user_id,
	// creation returns a hosted enrollment action and Kernel polls until the user
	// connects. With a customer-owned provider_config, user_id imports an existing
	// connection after verifying access with the selected credentials in their sandbox
	// or live mode; no hosted enrollment is needed, even if the connected user has no
	// stored cards. With Kernel-managed credentials, user_id may only reference a user
	// already enrolled by a wallet in this organization under the same configuration.
	// The user and configuration bindings cannot be changed after creation. Import
	// validation is read-only and runs before creation: a failed validation leaves no
	// wallet or reserved key, so the user_id can be corrected and retried. Concurrent
	// imports of the same key may both validate, but create at most one wallet and
	// connected event.
	Spec      WalletVaultItemSpecUnion  `json:"spec" api:"required"`
	State     WalletVaultItemStateUnion `json:"state" api:"required"`
	Type      constant.Wallet           `json:"type" default:"wallet"`
	UpdatedAt time.Time                 `json:"updated_at" api:"required" format:"date-time"`
	Action    VaultItemActionUnion      `json:"action"`
	// Server-generated provider and lifecycle guidance for agents.
	Description string `json:"description"`
	// Live, non-persisted data requested through the item GET expand parameter.
	Expanded  VaultItemWalletExpanded `json:"expanded"`
	ExpiresAt time.Time               `json:"expires_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		AvailableExpansions respjson.Field
		AvailableOperations respjson.Field
		CreatedAt           respjson.Field
		Key                 respjson.Field
		Spec                respjson.Field
		State               respjson.Field
		Type                respjson.Field
		UpdatedAt           respjson.Field
		Action              respjson.Field
		Description         respjson.Field
		Expanded            respjson.Field
		ExpiresAt           respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemWallet) RawJSON() string { return r.JSON.raw }
func (r *VaultItemWallet) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Live data that can currently be requested by passing its type to the item GET
// expand parameter.
type VaultItemWalletAvailableExpansion struct {
	Description string `json:"description" api:"required"`
	// Any of "payment_methods", "link_user_info", "link_shipping_addresses".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemWalletAvailableExpansion) RawJSON() string { return r.JSON.raw }
func (r *VaultItemWalletAvailableExpansion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An operation that is currently valid for this item. Read the description before
// invoking it through the item operations endpoint.
type VaultItemWalletAvailableOperation struct {
	Description string `json:"description" api:"required"`
	// Any of "authorize", "restart_verification", "confirm_transaction", "collect",
	// "prepare_checkout", "fill", "arm_passkey", "register_passkey", "disarm_passkey",
	// "1pw_create_access_request", "1pw_access_request_status", "1pw_fill",
	// "1pw_recover", "1pw_disconnect", "1pw_update_access_token",
	// "update_access_token", "webmcp_invoke", "add_payment_method",
	// "remove_payment_method", "link_balance_setup".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemWalletAvailableOperation) RawJSON() string { return r.JSON.raw }
func (r *VaultItemWalletAvailableOperation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Live, non-persisted data requested through the item GET expand parameter.
type VaultItemWalletExpanded struct {
	// Link's saved shipping addresses, present when the `link_shipping_addresses`
	// expansion is requested.
	LinkShippingAddresses []LinkShippingAddress `json:"link_shipping_addresses"`
	// Link's `GET /userinfo` response for the connected wallet, passed through as Link
	// reports it when the `link_user_info` expansion is requested. Kernel never stores
	// it. Null fields are null at Link; omitted fields were not reported. Amounts are
	// in the minor unit of `default_spend_request_currency`.
	LinkUserInfo   LinkUserInfo         `json:"link_user_info"`
	PaymentMethods []VaultPaymentMethod `json:"payment_methods"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		LinkShippingAddresses respjson.Field
		LinkUserInfo          respjson.Field
		PaymentMethods        respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemWalletExpanded) RawJSON() string { return r.JSON.raw }
func (r *VaultItemWalletExpanded) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultItemCard struct {
	ID                  string                            `json:"id" api:"required"`
	AvailableExpansions []VaultItemCardAvailableExpansion `json:"available_expansions" api:"required"`
	AvailableOperations []VaultItemCardAvailableOperation `json:"available_operations" api:"required"`
	CreatedAt           time.Time                         `json:"created_at" api:"required" format:"date-time"`
	// Immutable item key assigned when the item is created.
	Key string `json:"key" api:"required"`
	// Live Link card request. Test-mode card creation is not supported. The spec can
	// be changed with PATCH until the card is authorized at a checkout. Authorize it
	// with the browser at final checkout: Kernel inspects the checkout through WebMCP
	// and internally chooses a merchant-bound Link Pay Token when supported or a
	// virtual card otherwise. Callers do not choose how the credential is delivered;
	// after authorize, state.credential_type reports it.
	Spec CardVaultItemSpecUnion `json:"spec" api:"required"`
	// Issued Link cards retain encrypted card material for the fill operation. Link
	// cards do not expose aliases or support egress substitution.
	State     CardVaultItemStateUnion `json:"state" api:"required"`
	Type      constant.Card           `json:"type" default:"card"`
	UpdatedAt time.Time               `json:"updated_at" api:"required" format:"date-time"`
	Action    VaultItemActionUnion    `json:"action"`
	ExpiresAt time.Time               `json:"expires_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		AvailableExpansions respjson.Field
		AvailableOperations respjson.Field
		CreatedAt           respjson.Field
		Key                 respjson.Field
		Spec                respjson.Field
		State               respjson.Field
		Type                respjson.Field
		UpdatedAt           respjson.Field
		Action              respjson.Field
		ExpiresAt           respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemCard) RawJSON() string { return r.JSON.raw }
func (r *VaultItemCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Live data that can currently be requested by passing its type to the item GET
// expand parameter.
type VaultItemCardAvailableExpansion struct {
	Description string `json:"description" api:"required"`
	// Any of "payment_methods", "link_user_info", "link_shipping_addresses".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemCardAvailableExpansion) RawJSON() string { return r.JSON.raw }
func (r *VaultItemCardAvailableExpansion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An operation that is currently valid for this item. Read the description before
// invoking it through the item operations endpoint.
type VaultItemCardAvailableOperation struct {
	Description string `json:"description" api:"required"`
	// Any of "authorize", "restart_verification", "confirm_transaction", "collect",
	// "prepare_checkout", "fill", "arm_passkey", "register_passkey", "disarm_passkey",
	// "1pw_create_access_request", "1pw_access_request_status", "1pw_fill",
	// "1pw_recover", "1pw_disconnect", "1pw_update_access_token",
	// "update_access_token", "webmcp_invoke", "add_payment_method",
	// "remove_payment_method", "link_balance_setup".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemCardAvailableOperation) RawJSON() string { return r.JSON.raw }
func (r *VaultItemCardAvailableOperation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemActionUnion contains all possible properties and values from
// [VaultItemActionLinkOAuth], [VaultItemActionShopPayOAuth],
// [OnePasswordOAuthAction], [VaultItemActionSpendApproval],
// [VaultItemActionPushApproval], [VaultItemActionCollect], [VaultItemActionMfa],
// [VaultItemActionEmbeddedCeremony], [VaultItemActionCardEnrollment].
//
// Use the [VaultItemActionUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type VaultItemActionUnion struct {
	// Any of "link_oauth", "shop_pay_oauth", "1password_oauth", "spend_approval",
	// "push_approval", "collect", "mfa", "embedded_ceremony", "card_enrollment".
	Name string `json:"name"`
	URL  string `json:"url"`
	// This field is from variant [OnePasswordOAuthAction].
	ConnectURL string `json:"connect_url"`
	// This field is from variant [VaultItemActionCardEnrollment].
	CaptureToken string `json:"capture_token"`
	JSON         struct {
		Name         respjson.Field
		URL          respjson.Field
		ConnectURL   respjson.Field
		CaptureToken respjson.Field
		raw          string
	} `json:"-"`
}

// anyVaultItemAction is implemented by each variant of [VaultItemActionUnion] to
// add type safety for the return type of [VaultItemActionUnion.AsAny]
type anyVaultItemAction interface {
	implVaultItemActionUnion()
}

func (VaultItemActionLinkOAuth) implVaultItemActionUnion()        {}
func (VaultItemActionShopPayOAuth) implVaultItemActionUnion()     {}
func (OnePasswordOAuthAction) implVaultItemActionUnion()          {}
func (VaultItemActionSpendApproval) implVaultItemActionUnion()    {}
func (VaultItemActionPushApproval) implVaultItemActionUnion()     {}
func (VaultItemActionCollect) implVaultItemActionUnion()          {}
func (VaultItemActionMfa) implVaultItemActionUnion()              {}
func (VaultItemActionEmbeddedCeremony) implVaultItemActionUnion() {}
func (VaultItemActionCardEnrollment) implVaultItemActionUnion()   {}

// Use the following switch statement to find the correct variant
//
//	switch variant := VaultItemActionUnion.AsAny().(type) {
//	case kernel.VaultItemActionLinkOAuth:
//	case kernel.VaultItemActionShopPayOAuth:
//	case kernel.OnePasswordOAuthAction:
//	case kernel.VaultItemActionSpendApproval:
//	case kernel.VaultItemActionPushApproval:
//	case kernel.VaultItemActionCollect:
//	case kernel.VaultItemActionMfa:
//	case kernel.VaultItemActionEmbeddedCeremony:
//	case kernel.VaultItemActionCardEnrollment:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u VaultItemActionUnion) AsAny() anyVaultItemAction {
	switch u.Name {
	case "link_oauth":
		return u.AsLinkOAuth()
	case "shop_pay_oauth":
		return u.AsShopPayOAuth()
	case "1password_oauth":
		return u.As1passwordOAuth()
	case "spend_approval":
		return u.AsSpendApproval()
	case "push_approval":
		return u.AsPushApproval()
	case "collect":
		return u.AsCollect()
	case "mfa":
		return u.AsMfa()
	case "embedded_ceremony":
		return u.AsEmbeddedCeremony()
	case "card_enrollment":
		return u.AsCardEnrollment()
	}
	return nil
}

func (u VaultItemActionUnion) AsLinkOAuth() (v VaultItemActionLinkOAuth) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemActionUnion) AsShopPayOAuth() (v VaultItemActionShopPayOAuth) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemActionUnion) As1passwordOAuth() (v OnePasswordOAuthAction) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemActionUnion) AsSpendApproval() (v VaultItemActionSpendApproval) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemActionUnion) AsPushApproval() (v VaultItemActionPushApproval) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemActionUnion) AsCollect() (v VaultItemActionCollect) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemActionUnion) AsMfa() (v VaultItemActionMfa) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemActionUnion) AsEmbeddedCeremony() (v VaultItemActionEmbeddedCeremony) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemActionUnion) AsCardEnrollment() (v VaultItemActionCardEnrollment) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u VaultItemActionUnion) RawJSON() string { return u.JSON.raw }

func (r *VaultItemActionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultItemActionLinkOAuth struct {
	Name constant.LinkOAuth `json:"name" default:"link_oauth"`
	URL  string             `json:"url" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemActionLinkOAuth) RawJSON() string { return r.JSON.raw }
func (r *VaultItemActionLinkOAuth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultItemActionShopPayOAuth struct {
	Name constant.ShopPayOAuth `json:"name" default:"shop_pay_oauth"`
	// Shop sign-in page where the shopper connects their Shop account to Kernel.
	URL string `json:"url" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemActionShopPayOAuth) RawJSON() string { return r.JSON.raw }
func (r *VaultItemActionShopPayOAuth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultItemActionSpendApproval struct {
	Name constant.SpendApproval `json:"name" default:"spend_approval"`
	URL  string                 `json:"url" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemActionSpendApproval) RawJSON() string { return r.JSON.raw }
func (r *VaultItemActionSpendApproval) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultItemActionPushApproval struct {
	Name constant.PushApproval `json:"name" default:"push_approval"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemActionPushApproval) RawJSON() string { return r.JSON.raw }
func (r *VaultItemActionPushApproval) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultItemActionCollect struct {
	Name constant.Collect `json:"name" default:"collect"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemActionCollect) RawJSON() string { return r.JSON.raw }
func (r *VaultItemActionCollect) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultItemActionMfa struct {
	Name constant.Mfa `json:"name" default:"mfa"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemActionMfa) RawJSON() string { return r.JSON.raw }
func (r *VaultItemActionMfa) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultItemActionEmbeddedCeremony struct {
	Name constant.EmbeddedCeremony `json:"name" default:"embedded_ceremony"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemActionEmbeddedCeremony) RawJSON() string { return r.JSON.raw }
func (r *VaultItemActionEmbeddedCeremony) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultItemActionCardEnrollment struct {
	Name constant.CardEnrollment `json:"name" default:"card_enrollment"`
	URL  string                  `json:"url" api:"required" format:"uri"`
	// Secret bearer capability for embedded card capture with @onkernel/vault-react.
	// Present only for Kernel wallets; never for AgentCard. Treat it like the
	// enrollment URL and do not log or persist it in browser storage.
	CaptureToken string `json:"capture_token"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name         respjson.Field
		URL          respjson.Field
		CaptureToken respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemActionCardEnrollment) RawJSON() string { return r.JSON.raw }
func (r *VaultItemActionCardEnrollment) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultItemEvent struct {
	ID        string    `json:"id" api:"required"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	Name      string    `json:"name" api:"required"`
	// Browser session associated with the event, when applicable.
	BrowserID string         `json:"browser_id"`
	Data      map[string]any `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Name        respjson.Field
		BrowserID   respjson.Field
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemEvent) RawJSON() string { return r.JSON.raw }
func (r *VaultItemEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemOperationResponseUnion contains all possible properties and values from
// [VaultItemOperationResponseWalletVaultItem],
// [VaultItemOperationResponseCardVaultItem], [PaymentRequestVaultItem],
// [CredentialAccountVaultItem], [CredentialVaultItem],
// [FillVaultItemOperationResult], [PasskeyVaultItemOperationResult],
// [OnePasswordFillVaultItemOperationResult],
// [WebmcpInvokeVaultItemOperationResult],
// [AddPaymentMethodVaultItemOperationResult],
// [RemovePaymentMethodVaultItemOperationResult],
// [LinkBalanceSetupVaultItemOperationResult].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type VaultItemOperationResponseUnion struct {
	ID string `json:"id"`
	// This field is a union of
	// [[]VaultItemOperationResponseWalletVaultItemAvailableExpansion],
	// [[]VaultItemOperationResponseCardVaultItemAvailableExpansion],
	// [[]PaymentRequestVaultItemAvailableExpansion],
	// [[]CredentialAccountVaultItemAvailableExpansion],
	// [[]CredentialVaultItemAvailableExpansion]
	AvailableExpansions VaultItemOperationResponseUnionAvailableExpansions `json:"available_expansions"`
	// This field is a union of
	// [[]VaultItemOperationResponseWalletVaultItemAvailableOperation],
	// [[]VaultItemOperationResponseCardVaultItemAvailableOperation],
	// [[]PaymentRequestVaultItemAvailableOperation],
	// [[]CredentialAccountVaultItemAvailableOperation],
	// [[]CredentialVaultItemAvailableOperation]
	AvailableOperations VaultItemOperationResponseUnionAvailableOperations `json:"available_operations"`
	CreatedAt           time.Time                                          `json:"created_at"`
	Key                 string                                             `json:"key"`
	// This field is a union of [WalletVaultItemSpecUnion], [CardVaultItemSpecUnion],
	// [PaymentRequestVaultItemSpecUnion], [OnePasswordCredentialAccountSpec],
	// [CredentialVaultItemSpecUnion]
	Spec VaultItemOperationResponseUnionSpec `json:"spec"`
	// This field is a union of [WalletVaultItemStateUnion], [CardVaultItemStateUnion],
	// [PaymentRequestVaultItemStateUnion], [OnePasswordCredentialAccountState],
	// [CredentialVaultItemStateUnion]
	State     VaultItemOperationResponseUnionState `json:"state"`
	Type      string                               `json:"type"`
	UpdatedAt time.Time                            `json:"updated_at"`
	// This field is a union of [VaultItemActionUnion], [OnePasswordOAuthAction],
	// [CredentialVaultItemActionUnion]
	Action VaultItemOperationResponseUnionAction `json:"action"`
	// This field is from variant [VaultItemOperationResponseWalletVaultItem].
	Description string `json:"description"`
	// This field is from variant [VaultItemOperationResponseWalletVaultItem].
	Expanded  VaultItemOperationResponseWalletVaultItemExpanded `json:"expanded"`
	ExpiresAt time.Time                                         `json:"expires_at"`
	// This field is from variant [CredentialVaultItem].
	Version int64 `json:"version"`
	// This field is from variant [FillVaultItemOperationResult].
	Fields []VaultFillFieldResult `json:"fields"`
	Status string                 `json:"status"`
	// This field is from variant [PasskeyVaultItemOperationResult].
	RpID string `json:"rp_id"`
	// This field is from variant [OnePasswordFillVaultItemOperationResult].
	ErrorCode string `json:"error_code"`
	// This field is from variant [WebmcpInvokeVaultItemOperationResult].
	ErrorText string `json:"error_text"`
	// This field is from variant [WebmcpInvokeVaultItemOperationResult].
	InvocationID string `json:"invocation_id"`
	// This field is from variant [WebmcpInvokeVaultItemOperationResult].
	Output any `json:"output"`
	// This field is from variant [AddPaymentMethodVaultItemOperationResult].
	PaymentMethod VaultPaymentMethod `json:"payment_method"`
	// This field is from variant [RemovePaymentMethodVaultItemOperationResult].
	PaymentMethodID string `json:"payment_method_id"`
	// This field is from variant [LinkBalanceSetupVaultItemOperationResult].
	URL  string `json:"url"`
	JSON struct {
		ID                  respjson.Field
		AvailableExpansions respjson.Field
		AvailableOperations respjson.Field
		CreatedAt           respjson.Field
		Key                 respjson.Field
		Spec                respjson.Field
		State               respjson.Field
		Type                respjson.Field
		UpdatedAt           respjson.Field
		Action              respjson.Field
		Description         respjson.Field
		Expanded            respjson.Field
		ExpiresAt           respjson.Field
		Version             respjson.Field
		Fields              respjson.Field
		Status              respjson.Field
		RpID                respjson.Field
		ErrorCode           respjson.Field
		ErrorText           respjson.Field
		InvocationID        respjson.Field
		Output              respjson.Field
		PaymentMethod       respjson.Field
		PaymentMethodID     respjson.Field
		URL                 respjson.Field
		raw                 string
	} `json:"-"`
}

func (u VaultItemOperationResponseUnion) AsVaultItemOperationResponseWalletVaultItem() (v VaultItemOperationResponseWalletVaultItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemOperationResponseUnion) AsVaultItemOperationResponseCardVaultItem() (v VaultItemOperationResponseCardVaultItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemOperationResponseUnion) AsPaymentRequestVaultItem() (v PaymentRequestVaultItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemOperationResponseUnion) AsCredentialAccountVaultItem() (v CredentialAccountVaultItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemOperationResponseUnion) AsCredentialVaultItem() (v CredentialVaultItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemOperationResponseUnion) AsFillVaultItemOperationResult() (v FillVaultItemOperationResult) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemOperationResponseUnion) AsPasskeyVaultItemOperationResult() (v PasskeyVaultItemOperationResult) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemOperationResponseUnion) AsOnePasswordFillVaultItemOperationResult() (v OnePasswordFillVaultItemOperationResult) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemOperationResponseUnion) AsWebmcpInvokeVaultItemOperationResult() (v WebmcpInvokeVaultItemOperationResult) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemOperationResponseUnion) AsAddPaymentMethodVaultItemOperationResult() (v AddPaymentMethodVaultItemOperationResult) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemOperationResponseUnion) AsRemovePaymentMethodVaultItemOperationResult() (v RemovePaymentMethodVaultItemOperationResult) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VaultItemOperationResponseUnion) AsLinkBalanceSetupVaultItemOperationResult() (v LinkBalanceSetupVaultItemOperationResult) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u VaultItemOperationResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *VaultItemOperationResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemOperationResponseUnionAvailableExpansions is an implicit subunion of
// [VaultItemOperationResponseUnion].
// VaultItemOperationResponseUnionAvailableExpansions provides convenient access to
// the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemOperationResponseUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfVaultItemOperationResponseWalletVaultItemAvailableExpansions
// OfVaultItemOperationResponseCardVaultItemAvailableExpansions
// OfPaymentRequestVaultItemAvailableExpansions
// OfCredentialAccountVaultItemAvailableExpansions
// OfCredentialVaultItemAvailableExpansions]
type VaultItemOperationResponseUnionAvailableExpansions struct {
	// This field will be present if the value is a
	// [[]VaultItemOperationResponseWalletVaultItemAvailableExpansion] instead of an
	// object.
	OfVaultItemOperationResponseWalletVaultItemAvailableExpansions []VaultItemOperationResponseWalletVaultItemAvailableExpansion `json:",inline"`
	// This field will be present if the value is a
	// [[]VaultItemOperationResponseCardVaultItemAvailableExpansion] instead of an
	// object.
	OfVaultItemOperationResponseCardVaultItemAvailableExpansions []VaultItemOperationResponseCardVaultItemAvailableExpansion `json:",inline"`
	// This field will be present if the value is a
	// [[]PaymentRequestVaultItemAvailableExpansion] instead of an object.
	OfPaymentRequestVaultItemAvailableExpansions []PaymentRequestVaultItemAvailableExpansion `json:",inline"`
	// This field will be present if the value is a
	// [[]CredentialAccountVaultItemAvailableExpansion] instead of an object.
	OfCredentialAccountVaultItemAvailableExpansions []CredentialAccountVaultItemAvailableExpansion `json:",inline"`
	// This field will be present if the value is a
	// [[]CredentialVaultItemAvailableExpansion] instead of an object.
	OfCredentialVaultItemAvailableExpansions []CredentialVaultItemAvailableExpansion `json:",inline"`
	JSON                                     struct {
		OfVaultItemOperationResponseWalletVaultItemAvailableExpansions respjson.Field
		OfVaultItemOperationResponseCardVaultItemAvailableExpansions   respjson.Field
		OfPaymentRequestVaultItemAvailableExpansions                   respjson.Field
		OfCredentialAccountVaultItemAvailableExpansions                respjson.Field
		OfCredentialVaultItemAvailableExpansions                       respjson.Field
		raw                                                            string
	} `json:"-"`
}

func (r *VaultItemOperationResponseUnionAvailableExpansions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemOperationResponseUnionAvailableOperations is an implicit subunion of
// [VaultItemOperationResponseUnion].
// VaultItemOperationResponseUnionAvailableOperations provides convenient access to
// the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemOperationResponseUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfVaultItemOperationResponseWalletVaultItemAvailableOperations
// OfVaultItemOperationResponseCardVaultItemAvailableOperations
// OfPaymentRequestVaultItemAvailableOperations
// OfCredentialAccountVaultItemAvailableOperations
// OfCredentialVaultItemAvailableOperations]
type VaultItemOperationResponseUnionAvailableOperations struct {
	// This field will be present if the value is a
	// [[]VaultItemOperationResponseWalletVaultItemAvailableOperation] instead of an
	// object.
	OfVaultItemOperationResponseWalletVaultItemAvailableOperations []VaultItemOperationResponseWalletVaultItemAvailableOperation `json:",inline"`
	// This field will be present if the value is a
	// [[]VaultItemOperationResponseCardVaultItemAvailableOperation] instead of an
	// object.
	OfVaultItemOperationResponseCardVaultItemAvailableOperations []VaultItemOperationResponseCardVaultItemAvailableOperation `json:",inline"`
	// This field will be present if the value is a
	// [[]PaymentRequestVaultItemAvailableOperation] instead of an object.
	OfPaymentRequestVaultItemAvailableOperations []PaymentRequestVaultItemAvailableOperation `json:",inline"`
	// This field will be present if the value is a
	// [[]CredentialAccountVaultItemAvailableOperation] instead of an object.
	OfCredentialAccountVaultItemAvailableOperations []CredentialAccountVaultItemAvailableOperation `json:",inline"`
	// This field will be present if the value is a
	// [[]CredentialVaultItemAvailableOperation] instead of an object.
	OfCredentialVaultItemAvailableOperations []CredentialVaultItemAvailableOperation `json:",inline"`
	JSON                                     struct {
		OfVaultItemOperationResponseWalletVaultItemAvailableOperations respjson.Field
		OfVaultItemOperationResponseCardVaultItemAvailableOperations   respjson.Field
		OfPaymentRequestVaultItemAvailableOperations                   respjson.Field
		OfCredentialAccountVaultItemAvailableOperations                respjson.Field
		OfCredentialVaultItemAvailableOperations                       respjson.Field
		raw                                                            string
	} `json:"-"`
}

func (r *VaultItemOperationResponseUnionAvailableOperations) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemOperationResponseUnionSpec is an implicit subunion of
// [VaultItemOperationResponseUnion]. VaultItemOperationResponseUnionSpec provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemOperationResponseUnion].
type VaultItemOperationResponseUnionSpec struct {
	// This field is a union of [WalletVaultItemSpecLinkAuthorization],
	// [ShopPayWalletVaultItemSpecAuthorization],
	// [OnePasswordCredentialAccountSpecAuthorization]
	Authorization VaultItemOperationResponseUnionSpecAuthorization `json:"authorization"`
	Provider      string                                           `json:"provider"`
	// This field is a union of [WalletVaultItemSpecAgentcardProviderConfig],
	// [VgsWalletVaultItemSpecProviderConfig]
	ProviderConfig VaultItemOperationResponseUnionSpecProviderConfig `json:"provider_config"`
	// This field is from variant [WalletVaultItemSpecUnion].
	UserID          string `json:"user_id"`
	Amount          int64  `json:"amount"`
	Context         string `json:"context"`
	Currency        string `json:"currency"`
	MerchantName    string `json:"merchant_name"`
	MerchantURL     string `json:"merchant_url"`
	PaymentMethodID string `json:"payment_method_id"`
	Wallet          string `json:"wallet"`
	// This field is a union of [[]CardVaultItemSpecLinkLineItem],
	// [[]CardVaultItemSpecAgentcardLineItem], [[]ShopPayCardVaultItemSpecLineItem],
	// [[]PaymentRequestVaultItemSpecLinkLineItem]
	LineItems VaultItemOperationResponseUnionSpecLineItems `json:"line_items"`
	Metadata  map[string]string                            `json:"metadata"`
	// This field is a union of [CardVaultItemSpecLinkRecurring],
	// [PaymentRequestVaultItemSpecLinkRecurring]
	Recurring VaultItemOperationResponseUnionSpecRecurring `json:"recurring"`
	// This field is a union of [[]CardVaultItemSpecLinkTotal],
	// [[]ShopPayCardVaultItemSpecTotal], [[]PaymentRequestVaultItemSpecLinkTotal]
	Totals VaultItemOperationResponseUnionSpecTotals `json:"totals"`
	// This field is from variant [CardVaultItemSpecUnion].
	Merchant string `json:"merchant"`
	// This field is from variant [CardVaultItemSpecUnion].
	CardID string `json:"card_id"`
	// This field is from variant [CardVaultItemSpecUnion].
	CheckoutOrigin string `json:"checkout_origin"`
	// This field is from variant [CardVaultItemSpecUnion].
	Discount int64 `json:"discount"`
	// This field is from variant [CardVaultItemSpecUnion].
	Shipping int64 `json:"shipping"`
	// This field is from variant [CardVaultItemSpecUnion].
	Subtotal int64 `json:"subtotal"`
	// This field is from variant [CardVaultItemSpecUnion].
	Tax int64 `json:"tax"`
	// This field is from variant [CardVaultItemSpecUnion].
	ExpiresAt            time.Time `json:"expires_at"`
	MerchantCategory     string    `json:"merchant_category"`
	MerchantCategoryCode string    `json:"merchant_category_code"`
	MerchantCountry      string    `json:"merchant_country"`
	// This field is from variant [CardVaultItemSpecUnion].
	SingleUseCard KernelSingleUseCard `json:"single_use_card"`
	// This field is from variant [CardVaultItemSpecUnion].
	Card VgsCardInput `json:"card"`
	// This field is from variant [CardVaultItemSpecUnion].
	CardMode VgsCardVaultItemSpecCardMode `json:"card_mode"`
	// This field is from variant [CredentialVaultItemSpecUnion].
	Fields      []CredentialVaultFieldDefinition `json:"fields"`
	Description string                           `json:"description"`
	// This field is from variant [CredentialVaultItemSpecUnion].
	Domain string `json:"domain"`
	// This field is from variant [CredentialVaultItemSpecUnion].
	Requests OnePasswordCredentialVaultItemSpecRequests `json:"requests"`
	// This field is from variant [CredentialVaultItemSpecUnion].
	AccessTokenExpiresAt time.Time `json:"access_token_expires_at"`
	// This field is from variant [CredentialVaultItemSpecUnion].
	Account string `json:"account"`
	// This field is from variant [CredentialVaultItemSpecUnion].
	ConnectionID string `json:"connection_id"`
	JSON         struct {
		Authorization        respjson.Field
		Provider             respjson.Field
		ProviderConfig       respjson.Field
		UserID               respjson.Field
		Amount               respjson.Field
		Context              respjson.Field
		Currency             respjson.Field
		MerchantName         respjson.Field
		MerchantURL          respjson.Field
		PaymentMethodID      respjson.Field
		Wallet               respjson.Field
		LineItems            respjson.Field
		Metadata             respjson.Field
		Recurring            respjson.Field
		Totals               respjson.Field
		Merchant             respjson.Field
		CardID               respjson.Field
		CheckoutOrigin       respjson.Field
		Discount             respjson.Field
		Shipping             respjson.Field
		Subtotal             respjson.Field
		Tax                  respjson.Field
		ExpiresAt            respjson.Field
		MerchantCategory     respjson.Field
		MerchantCategoryCode respjson.Field
		MerchantCountry      respjson.Field
		SingleUseCard        respjson.Field
		Card                 respjson.Field
		CardMode             respjson.Field
		Fields               respjson.Field
		Description          respjson.Field
		Domain               respjson.Field
		Requests             respjson.Field
		AccessTokenExpiresAt respjson.Field
		Account              respjson.Field
		ConnectionID         respjson.Field
		raw                  string
	} `json:"-"`
}

func (r *VaultItemOperationResponseUnionSpec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemOperationResponseUnionSpecAuthorization is an implicit subunion of
// [VaultItemOperationResponseUnion].
// VaultItemOperationResponseUnionSpecAuthorization provides convenient access to
// the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemOperationResponseUnion].
type VaultItemOperationResponseUnionSpecAuthorization struct {
	// This field is a union of [WalletVaultItemSpecLinkAuthorizationClientUnion],
	// [ShopPayWalletVaultItemSpecAuthorizationClient],
	// [OnePasswordCredentialAccountSpecAuthorizationClient]
	Client VaultItemOperationResponseUnionSpecAuthorizationClient `json:"client"`
	Method string                                                 `json:"method"`
	// This field is from variant [WalletVaultItemSpecLinkAuthorization].
	TokenRefresh string `json:"token_refresh"`
	JSON         struct {
		Client       respjson.Field
		Method       respjson.Field
		TokenRefresh respjson.Field
		raw          string
	} `json:"-"`
}

func (r *VaultItemOperationResponseUnionSpecAuthorization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemOperationResponseUnionSpecAuthorizationClient is an implicit subunion
// of [VaultItemOperationResponseUnion].
// VaultItemOperationResponseUnionSpecAuthorizationClient provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemOperationResponseUnion].
type VaultItemOperationResponseUnionSpecAuthorizationClient struct {
	Type string `json:"type"`
	// This field is from variant [WalletVaultItemSpecLinkAuthorizationClientUnion].
	ProviderConfig WalletVaultItemSpecLinkAuthorizationClientCustomerManagedProviderConfig `json:"provider_config"`
	JSON           struct {
		Type           respjson.Field
		ProviderConfig respjson.Field
		raw            string
	} `json:"-"`
}

func (r *VaultItemOperationResponseUnionSpecAuthorizationClient) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemOperationResponseUnionSpecProviderConfig is an implicit subunion of
// [VaultItemOperationResponseUnion].
// VaultItemOperationResponseUnionSpecProviderConfig provides convenient access to
// the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemOperationResponseUnion].
type VaultItemOperationResponseUnionSpecProviderConfig struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	JSON struct {
		ID   respjson.Field
		Name respjson.Field
		raw  string
	} `json:"-"`
}

func (r *VaultItemOperationResponseUnionSpecProviderConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemOperationResponseUnionSpecLineItems is an implicit subunion of
// [VaultItemOperationResponseUnion]. VaultItemOperationResponseUnionSpecLineItems
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemOperationResponseUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfCardVaultItemSpecLinkLineItems
// OfCardVaultItemSpecAgentcardLineItems OfShopPayCardVaultItemSpecLineItems
// OfPaymentRequestVaultItemSpecLinkLineItems]
type VaultItemOperationResponseUnionSpecLineItems struct {
	// This field will be present if the value is a [[]CardVaultItemSpecLinkLineItem]
	// instead of an object.
	OfCardVaultItemSpecLinkLineItems []CardVaultItemSpecLinkLineItem `json:",inline"`
	// This field will be present if the value is a
	// [[]CardVaultItemSpecAgentcardLineItem] instead of an object.
	OfCardVaultItemSpecAgentcardLineItems []CardVaultItemSpecAgentcardLineItem `json:",inline"`
	// This field will be present if the value is a
	// [[]ShopPayCardVaultItemSpecLineItem] instead of an object.
	OfShopPayCardVaultItemSpecLineItems []ShopPayCardVaultItemSpecLineItem `json:",inline"`
	// This field will be present if the value is a
	// [[]PaymentRequestVaultItemSpecLinkLineItem] instead of an object.
	OfPaymentRequestVaultItemSpecLinkLineItems []PaymentRequestVaultItemSpecLinkLineItem `json:",inline"`
	JSON                                       struct {
		OfCardVaultItemSpecLinkLineItems           respjson.Field
		OfCardVaultItemSpecAgentcardLineItems      respjson.Field
		OfShopPayCardVaultItemSpecLineItems        respjson.Field
		OfPaymentRequestVaultItemSpecLinkLineItems respjson.Field
		raw                                        string
	} `json:"-"`
}

func (r *VaultItemOperationResponseUnionSpecLineItems) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemOperationResponseUnionSpecRecurring is an implicit subunion of
// [VaultItemOperationResponseUnion]. VaultItemOperationResponseUnionSpecRecurring
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemOperationResponseUnion].
type VaultItemOperationResponseUnionSpecRecurring struct {
	Interval      string `json:"interval"`
	IntervalCount int64  `json:"interval_count"`
	JSON          struct {
		Interval      respjson.Field
		IntervalCount respjson.Field
		raw           string
	} `json:"-"`
}

func (r *VaultItemOperationResponseUnionSpecRecurring) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemOperationResponseUnionSpecTotals is an implicit subunion of
// [VaultItemOperationResponseUnion]. VaultItemOperationResponseUnionSpecTotals
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemOperationResponseUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfCardVaultItemSpecLinkTotals OfShopPayCardVaultItemSpecTotals
// OfPaymentRequestVaultItemSpecLinkTotals]
type VaultItemOperationResponseUnionSpecTotals struct {
	// This field will be present if the value is a [[]CardVaultItemSpecLinkTotal]
	// instead of an object.
	OfCardVaultItemSpecLinkTotals []CardVaultItemSpecLinkTotal `json:",inline"`
	// This field will be present if the value is a [[]ShopPayCardVaultItemSpecTotal]
	// instead of an object.
	OfShopPayCardVaultItemSpecTotals []ShopPayCardVaultItemSpecTotal `json:",inline"`
	// This field will be present if the value is a
	// [[]PaymentRequestVaultItemSpecLinkTotal] instead of an object.
	OfPaymentRequestVaultItemSpecLinkTotals []PaymentRequestVaultItemSpecLinkTotal `json:",inline"`
	JSON                                    struct {
		OfCardVaultItemSpecLinkTotals           respjson.Field
		OfShopPayCardVaultItemSpecTotals        respjson.Field
		OfPaymentRequestVaultItemSpecLinkTotals respjson.Field
		raw                                     string
	} `json:"-"`
}

func (r *VaultItemOperationResponseUnionSpecTotals) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemOperationResponseUnionState is an implicit subunion of
// [VaultItemOperationResponseUnion]. VaultItemOperationResponseUnionState provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemOperationResponseUnion].
type VaultItemOperationResponseUnionState struct {
	Provider     string `json:"provider"`
	Status       string `json:"status"`
	StatusReason string `json:"status_reason"`
	// This field is from variant [WalletVaultItemStateUnion].
	UserID         string   `json:"user_id"`
	CredentialType string   `json:"credential_type"`
	Domains        []string `json:"domains"`
	// This field is a union of [CardVaultItemStateLinkMasks],
	// [CardVaultItemStateAgentcardMasks], [KernelCardStateMasks],
	// [ShopPayCardStateMasks], [VgsCardStateMasks],
	// [PaymentRequestVaultItemStateLinkMasks]
	Masks VaultItemOperationResponseUnionStateMasks `json:"masks"`
	// This field is from variant [CardVaultItemStateUnion].
	Aliases VaultCardAliases `json:"aliases"`
	// This field is from variant [CardVaultItemStateUnion].
	Authorization AgentcardCheckoutAuthorization `json:"authorization"`
	// This field is from variant [CardVaultItemStateUnion].
	Preparation AgentcardCheckoutPreparation `json:"preparation"`
	// This field is from variant [CardVaultItemStateUnion],
	// [PaymentRequestVaultItemStateUnion].
	Source KernelCardStateSource `json:"source"`
	// This field is from variant [CardVaultItemStateUnion],
	// [PaymentRequestVaultItemStateUnion].
	FundingStatus KernelCardStateFundingStatus `json:"funding_status"`
	// This field is from variant [CardVaultItemStateUnion],
	// [PaymentRequestVaultItemStateUnion].
	PaymentMethodID string `json:"payment_method_id"`
	// This field is a union of [map[string]CredentialVaultFieldState],
	// [map[string]ManagedAuthCredentialVaultField]
	Fields VaultItemOperationResponseUnionStateFields `json:"fields"`
	// This field is from variant [CredentialVaultItemStateUnion].
	AccessRequest OnePasswordCredentialVaultItemStateAccessRequest `json:"access_request"`
	// This field is from variant [CredentialVaultItemStateUnion].
	AccessRequestID string `json:"access_request_id"`
	JSON            struct {
		Provider        respjson.Field
		Status          respjson.Field
		StatusReason    respjson.Field
		UserID          respjson.Field
		CredentialType  respjson.Field
		Domains         respjson.Field
		Masks           respjson.Field
		Aliases         respjson.Field
		Authorization   respjson.Field
		Preparation     respjson.Field
		Source          respjson.Field
		FundingStatus   respjson.Field
		PaymentMethodID respjson.Field
		Fields          respjson.Field
		AccessRequest   respjson.Field
		AccessRequestID respjson.Field
		raw             string
	} `json:"-"`
}

func (r *VaultItemOperationResponseUnionState) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemOperationResponseUnionStateMasks is an implicit subunion of
// [VaultItemOperationResponseUnion]. VaultItemOperationResponseUnionStateMasks
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemOperationResponseUnion].
type VaultItemOperationResponseUnionStateMasks struct {
	Brand      string `json:"brand"`
	Last4      string `json:"last4"`
	TokenLast4 string `json:"token_last4"`
	JSON       struct {
		Brand      respjson.Field
		Last4      respjson.Field
		TokenLast4 respjson.Field
		raw        string
	} `json:"-"`
}

func (r *VaultItemOperationResponseUnionStateMasks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemOperationResponseUnionStateFields is an implicit subunion of
// [VaultItemOperationResponseUnion]. VaultItemOperationResponseUnionStateFields
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemOperationResponseUnion].
type VaultItemOperationResponseUnionStateFields struct {
	// This field is from variant [map[string]CredentialVaultFieldState].
	HasValue bool `json:"has_value"`
	// This field is from variant [map[string]CredentialVaultFieldState].
	Value string `json:"value"`
	// This field is from variant [map[string]ManagedAuthCredentialVaultField].
	Type CredentialVaultFieldType `json:"type"`
	JSON struct {
		HasValue respjson.Field
		Value    respjson.Field
		Type     respjson.Field
		raw      string
	} `json:"-"`
}

func (r *VaultItemOperationResponseUnionStateFields) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VaultItemOperationResponseUnionAction is an implicit subunion of
// [VaultItemOperationResponseUnion]. VaultItemOperationResponseUnionAction
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [VaultItemOperationResponseUnion].
type VaultItemOperationResponseUnionAction struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	// This field is from variant [VaultItemActionUnion], [OnePasswordOAuthAction].
	ConnectURL string `json:"connect_url"`
	// This field is from variant [VaultItemActionUnion].
	CaptureToken string `json:"capture_token"`
	// This field is from variant [CredentialVaultItemActionUnion].
	ExpiresAt time.Time `json:"expires_at"`
	// This field is from variant [CredentialVaultItemActionUnion].
	AccessRequestReference string `json:"access_request_reference"`
	// This field is from variant [CredentialVaultItemActionUnion].
	Instructions string `json:"instructions"`
	JSON         struct {
		Name                   respjson.Field
		URL                    respjson.Field
		ConnectURL             respjson.Field
		CaptureToken           respjson.Field
		ExpiresAt              respjson.Field
		AccessRequestReference respjson.Field
		Instructions           respjson.Field
		raw                    string
	} `json:"-"`
}

func (r *VaultItemOperationResponseUnionAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultItemOperationResponseWalletVaultItem struct {
	ID                  string                                                        `json:"id" api:"required"`
	AvailableExpansions []VaultItemOperationResponseWalletVaultItemAvailableExpansion `json:"available_expansions" api:"required"`
	AvailableOperations []VaultItemOperationResponseWalletVaultItemAvailableOperation `json:"available_operations" api:"required"`
	CreatedAt           time.Time                                                     `json:"created_at" api:"required" format:"date-time"`
	// Immutable item key assigned when the item is created.
	Key string `json:"key" api:"required"`
	// AgentCard wallet. Omit provider_config to use Kernel-managed credentials, or
	// select a customer-owned configuration. Mode (sandbox vs live) is determined by
	// the selected credential; there is no per-item test flag. Without user_id,
	// creation returns a hosted enrollment action and Kernel polls until the user
	// connects. With a customer-owned provider_config, user_id imports an existing
	// connection after verifying access with the selected credentials in their sandbox
	// or live mode; no hosted enrollment is needed, even if the connected user has no
	// stored cards. With Kernel-managed credentials, user_id may only reference a user
	// already enrolled by a wallet in this organization under the same configuration.
	// The user and configuration bindings cannot be changed after creation. Import
	// validation is read-only and runs before creation: a failed validation leaves no
	// wallet or reserved key, so the user_id can be corrected and retried. Concurrent
	// imports of the same key may both validate, but create at most one wallet and
	// connected event.
	Spec  WalletVaultItemSpecUnion  `json:"spec" api:"required"`
	State WalletVaultItemStateUnion `json:"state" api:"required"`
	// Any of "wallet".
	Type      string               `json:"type" api:"required"`
	UpdatedAt time.Time            `json:"updated_at" api:"required" format:"date-time"`
	Action    VaultItemActionUnion `json:"action"`
	// Server-generated provider and lifecycle guidance for agents.
	Description string `json:"description"`
	// Live, non-persisted data requested through the item GET expand parameter.
	Expanded  VaultItemOperationResponseWalletVaultItemExpanded `json:"expanded"`
	ExpiresAt time.Time                                         `json:"expires_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		AvailableExpansions respjson.Field
		AvailableOperations respjson.Field
		CreatedAt           respjson.Field
		Key                 respjson.Field
		Spec                respjson.Field
		State               respjson.Field
		Type                respjson.Field
		UpdatedAt           respjson.Field
		Action              respjson.Field
		Description         respjson.Field
		Expanded            respjson.Field
		ExpiresAt           respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemOperationResponseWalletVaultItem) RawJSON() string { return r.JSON.raw }
func (r *VaultItemOperationResponseWalletVaultItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Live data that can currently be requested by passing its type to the item GET
// expand parameter.
type VaultItemOperationResponseWalletVaultItemAvailableExpansion struct {
	Description string `json:"description" api:"required"`
	// Any of "payment_methods", "link_user_info", "link_shipping_addresses".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemOperationResponseWalletVaultItemAvailableExpansion) RawJSON() string {
	return r.JSON.raw
}
func (r *VaultItemOperationResponseWalletVaultItemAvailableExpansion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An operation that is currently valid for this item. Read the description before
// invoking it through the item operations endpoint.
type VaultItemOperationResponseWalletVaultItemAvailableOperation struct {
	Description string `json:"description" api:"required"`
	// Any of "authorize", "restart_verification", "confirm_transaction", "collect",
	// "prepare_checkout", "fill", "arm_passkey", "register_passkey", "disarm_passkey",
	// "1pw_create_access_request", "1pw_access_request_status", "1pw_fill",
	// "1pw_recover", "1pw_disconnect", "1pw_update_access_token",
	// "update_access_token", "webmcp_invoke", "add_payment_method",
	// "remove_payment_method", "link_balance_setup".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemOperationResponseWalletVaultItemAvailableOperation) RawJSON() string {
	return r.JSON.raw
}
func (r *VaultItemOperationResponseWalletVaultItemAvailableOperation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Live, non-persisted data requested through the item GET expand parameter.
type VaultItemOperationResponseWalletVaultItemExpanded struct {
	// Link's saved shipping addresses, present when the `link_shipping_addresses`
	// expansion is requested.
	LinkShippingAddresses []LinkShippingAddress `json:"link_shipping_addresses"`
	// Link's `GET /userinfo` response for the connected wallet, passed through as Link
	// reports it when the `link_user_info` expansion is requested. Kernel never stores
	// it. Null fields are null at Link; omitted fields were not reported. Amounts are
	// in the minor unit of `default_spend_request_currency`.
	LinkUserInfo   LinkUserInfo         `json:"link_user_info"`
	PaymentMethods []VaultPaymentMethod `json:"payment_methods"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		LinkShippingAddresses respjson.Field
		LinkUserInfo          respjson.Field
		PaymentMethods        respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemOperationResponseWalletVaultItemExpanded) RawJSON() string { return r.JSON.raw }
func (r *VaultItemOperationResponseWalletVaultItemExpanded) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultItemOperationResponseCardVaultItem struct {
	ID                  string                                                      `json:"id" api:"required"`
	AvailableExpansions []VaultItemOperationResponseCardVaultItemAvailableExpansion `json:"available_expansions" api:"required"`
	AvailableOperations []VaultItemOperationResponseCardVaultItemAvailableOperation `json:"available_operations" api:"required"`
	CreatedAt           time.Time                                                   `json:"created_at" api:"required" format:"date-time"`
	// Immutable item key assigned when the item is created.
	Key string `json:"key" api:"required"`
	// Live Link card request. Test-mode card creation is not supported. The spec can
	// be changed with PATCH until the card is authorized at a checkout. Authorize it
	// with the browser at final checkout: Kernel inspects the checkout through WebMCP
	// and internally chooses a merchant-bound Link Pay Token when supported or a
	// virtual card otherwise. Callers do not choose how the credential is delivered;
	// after authorize, state.credential_type reports it.
	Spec CardVaultItemSpecUnion `json:"spec" api:"required"`
	// Issued Link cards retain encrypted card material for the fill operation. Link
	// cards do not expose aliases or support egress substitution.
	State CardVaultItemStateUnion `json:"state" api:"required"`
	// Any of "card".
	Type      string               `json:"type" api:"required"`
	UpdatedAt time.Time            `json:"updated_at" api:"required" format:"date-time"`
	Action    VaultItemActionUnion `json:"action"`
	ExpiresAt time.Time            `json:"expires_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		AvailableExpansions respjson.Field
		AvailableOperations respjson.Field
		CreatedAt           respjson.Field
		Key                 respjson.Field
		Spec                respjson.Field
		State               respjson.Field
		Type                respjson.Field
		UpdatedAt           respjson.Field
		Action              respjson.Field
		ExpiresAt           respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemOperationResponseCardVaultItem) RawJSON() string { return r.JSON.raw }
func (r *VaultItemOperationResponseCardVaultItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Live data that can currently be requested by passing its type to the item GET
// expand parameter.
type VaultItemOperationResponseCardVaultItemAvailableExpansion struct {
	Description string `json:"description" api:"required"`
	// Any of "payment_methods", "link_user_info", "link_shipping_addresses".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemOperationResponseCardVaultItemAvailableExpansion) RawJSON() string {
	return r.JSON.raw
}
func (r *VaultItemOperationResponseCardVaultItemAvailableExpansion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An operation that is currently valid for this item. Read the description before
// invoking it through the item operations endpoint.
type VaultItemOperationResponseCardVaultItemAvailableOperation struct {
	Description string `json:"description" api:"required"`
	// Any of "authorize", "restart_verification", "confirm_transaction", "collect",
	// "prepare_checkout", "fill", "arm_passkey", "register_passkey", "disarm_passkey",
	// "1pw_create_access_request", "1pw_access_request_status", "1pw_fill",
	// "1pw_recover", "1pw_disconnect", "1pw_update_access_token",
	// "update_access_token", "webmcp_invoke", "add_payment_method",
	// "remove_payment_method", "link_balance_setup".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultItemOperationResponseCardVaultItemAvailableOperation) RawJSON() string {
	return r.JSON.raw
}
func (r *VaultItemOperationResponseCardVaultItemAvailableOperation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultPaymentMethod struct {
	ID string `json:"id" api:"required"`
	// Provider-reported advisory capabilities. A missing capability is unknown, not
	// ineligible; only eligible=false is an explicit negative signal.
	Capabilities VaultPaymentMethodCapabilities `json:"capabilities" api:"required"`
	Display      VaultPaymentMethodDisplay      `json:"display" api:"required"`
	// For Kernel wallets, true for the default card, ID card, which a Kernel card item
	// that omits payment_method_id selects. Only wallets created before cards were
	// added with add_payment_method have a default card.
	IsDefault bool `json:"is_default" api:"required"`
	// Provider that issued this payment-method ID.
	Provider string `json:"provider" api:"required"`
	// Provider-neutral payment-method type normalized to lowercase.
	Type string `json:"type" api:"required"`
	// The open enrollment of a pending payment method. card_enrollment is a single-use
	// hosted link for the cardholder. card_ingest is a single-use URL on a Kernel
	// ingest hostname served by the card vault, which the card's issuer posts the card
	// to from its backend; Kernel never receives the card number or CVC.
	Action VaultPaymentMethodAction `json:"action"`
	// Present on stored-value payment methods, such as a Link balance (type
	// `balance`). `available` is the amount available to spend, absent when the
	// provider did not report it. Read live from the provider on every request and
	// never stored by Kernel.
	Balance VaultPaymentMethodBalance `json:"balance"`
	// Expiry of a pending enrollment link or ingest URL.
	ExpiresAt time.Time `json:"expires_at" format:"date-time"`
	// Kernel wallets only. The issuer's reference for a card it pushed with a
	// card_ingest URL.
	IssuerReference string `json:"issuer_reference"`
	// Kernel wallets only. pending_enrollment means a card_enrollment link or
	// card_ingest URL is open; active means the card is stored and can pay when
	// capabilities.single_use_card.eligible is true; removal_pending means removal
	// started but the provider outcome is unknown, so retry remove_payment_method;
	// recovery_required means either an enrollment outcome is unknown (remove the
	// method), or the stored card cannot be read (contact support; removal is refused
	// with 409). Consult status_reason to distinguish these cases. Absent for other
	// providers.
	//
	// Any of "pending_enrollment", "active", "removal_pending", "recovery_required".
	Status       VaultPaymentMethodStatus `json:"status"`
	StatusReason string                   `json:"status_reason"`
	// Kernel wallets only. When a card pushed with a card_ingest URL stops being
	// usable, as its issuer set.
	ValidUntil time.Time `json:"valid_until" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		Capabilities    respjson.Field
		Display         respjson.Field
		IsDefault       respjson.Field
		Provider        respjson.Field
		Type            respjson.Field
		Action          respjson.Field
		Balance         respjson.Field
		ExpiresAt       respjson.Field
		IssuerReference respjson.Field
		Status          respjson.Field
		StatusReason    respjson.Field
		ValidUntil      respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultPaymentMethod) RawJSON() string { return r.JSON.raw }
func (r *VaultPaymentMethod) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Provider-reported advisory capabilities. A missing capability is unknown, not
// ineligible; only eligible=false is an explicit negative signal.
type VaultPaymentMethodCapabilities struct {
	SingleUseCard VaultPaymentMethodCapabilitiesSingleUseCard `json:"single_use_card"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SingleUseCard respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultPaymentMethodCapabilities) RawJSON() string { return r.JSON.raw }
func (r *VaultPaymentMethodCapabilities) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultPaymentMethodCapabilitiesSingleUseCard struct {
	Eligible bool     `json:"eligible" api:"required"`
	Reasons  []string `json:"reasons" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Eligible    respjson.Field
		Reasons     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultPaymentMethodCapabilitiesSingleUseCard) RawJSON() string { return r.JSON.raw }
func (r *VaultPaymentMethodCapabilitiesSingleUseCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultPaymentMethodDisplay struct {
	Brand string `json:"brand"`
	Label string `json:"label"`
	Last4 string `json:"last4"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Brand       respjson.Field
		Label       respjson.Field
		Last4       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultPaymentMethodDisplay) RawJSON() string { return r.JSON.raw }
func (r *VaultPaymentMethodDisplay) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The open enrollment of a pending payment method. card_enrollment is a single-use
// hosted link for the cardholder. card_ingest is a single-use URL on a Kernel
// ingest hostname served by the card vault, which the card's issuer posts the card
// to from its backend; Kernel never receives the card number or CVC.
type VaultPaymentMethodAction struct {
	// Any of "card_enrollment", "card_ingest".
	Name string `json:"name" api:"required"`
	URL  string `json:"url" api:"required" format:"uri"`
	// Secret bearer capability for embedded card capture with @onkernel/vault-react.
	// Present only on card_enrollment for Kernel wallets; never for AgentCard. Treat
	// it like the enrollment URL and do not log or persist it in browser storage.
	CaptureToken string `json:"capture_token"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name         respjson.Field
		URL          respjson.Field
		CaptureToken respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultPaymentMethodAction) RawJSON() string { return r.JSON.raw }
func (r *VaultPaymentMethodAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Kernel wallets only. pending_enrollment means a card_enrollment link or
// card_ingest URL is open; active means the card is stored and can pay when
// capabilities.single_use_card.eligible is true; removal_pending means removal
// started but the provider outcome is unknown, so retry remove_payment_method;
// recovery_required means either an enrollment outcome is unknown (remove the
// method), or the stored card cannot be read (contact support; removal is refused
// with 409). Consult status_reason to distinguish these cases. Absent for other
// providers.
type VaultPaymentMethodStatus string

const (
	VaultPaymentMethodStatusPendingEnrollment VaultPaymentMethodStatus = "pending_enrollment"
	VaultPaymentMethodStatusActive            VaultPaymentMethodStatus = "active"
	VaultPaymentMethodStatusRemovalPending    VaultPaymentMethodStatus = "removal_pending"
	VaultPaymentMethodStatusRecoveryRequired  VaultPaymentMethodStatus = "recovery_required"
)

type VaultPaymentMethodAmount struct {
	// Amount in the currency's smallest unit, for example cents for USD.
	Amount int64 `json:"amount" api:"required"`
	// Lowercase ISO 4217 currency code.
	Currency string `json:"currency" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Currency    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultPaymentMethodAmount) RawJSON() string { return r.JSON.raw }
func (r *VaultPaymentMethodAmount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Present on stored-value payment methods, such as a Link balance (type
// `balance`). `available` is the amount available to spend, absent when the
// provider did not report it. Read live from the provider on every request and
// never stored by Kernel.
type VaultPaymentMethodBalance struct {
	Available VaultPaymentMethodAmount `json:"available"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Available   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VaultPaymentMethodBalance) RawJSON() string { return r.JSON.raw }
func (r *VaultPaymentMethodBalance) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Field, InputPath are required.
type VaultWebmcpBindingParam struct {
	// A declared, populated credential field or supported card field. A TOTP field
	// supplies a fresh code, never its seed. Passkey fields cannot be filled.
	Field string `json:"field" api:"required"`
	// RFC 6901 JSON Pointer to an existing null value in input. Object keys are exact;
	// array indices must be canonical and in range. No root or array-append paths.
	// Each path and each field may occur only once.
	InputPath string `json:"input_path" api:"required"`
	// Required for card expiration (MM/YY or MM/YYYY), forbidden for other fields.
	// Invalid formats are rejected before invocation.
	Format param.Opt[string] `json:"format,omitzero"`
	paramObj
}

func (r VaultWebmcpBindingParam) MarshalJSON() (data []byte, err error) {
	type shadow VaultWebmcpBindingParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultWebmcpBindingParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The card supplied to a purchase, as aliases in the customer's VGS vault. With
// card_mode full it is a whole card: a persistent alias of its number, a freshly
// collected volatile alias of its security code, its expiry and its last four
// digits. With card_mode cvc_only it is a CVC alias alone, because the merchant
// holds the rest on file. pan_alias, exp_month, exp_year and last4 are required
// with card_mode full and rejected with card_mode cvc_only. Write-only: stored
// encrypted and never returned in the item, its events or logs. A repeated PUT
// with the same key must send the same card.
type VgsCardInput struct {
	// A volatile alias of a freshly collected security code in the customer's vault.
	// It must still exist when authorize runs. Required in both modes.
	CvcAlias string `json:"cvc_alias" api:"required"`
	// Required with card_mode full, rejected with card_mode cvc_only.
	ExpMonth int64 `json:"exp_month"`
	// Required with card_mode full, rejected with card_mode cvc_only.
	ExpYear int64 `json:"exp_year"`
	// The card number's last four digits, checked against the revealed alias. Required
	// with card_mode full, rejected with card_mode cvc_only.
	Last4 string `json:"last4"`
	// A persistent alias of the card number in the customer's vault. Required with
	// card_mode full, rejected with card_mode cvc_only.
	PanAlias string `json:"pan_alias"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CvcAlias    respjson.Field
		ExpMonth    respjson.Field
		ExpYear     respjson.Field
		Last4       respjson.Field
		PanAlias    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VgsCardInput) RawJSON() string { return r.JSON.raw }
func (r *VgsCardInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this VgsCardInput to a VgsCardInputParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// VgsCardInputParam.Overrides()
func (r VgsCardInput) ToParam() VgsCardInputParam {
	return param.Override[VgsCardInputParam](json.RawMessage(r.RawJSON()))
}

// The card supplied to a purchase, as aliases in the customer's VGS vault. With
// card_mode full it is a whole card: a persistent alias of its number, a freshly
// collected volatile alias of its security code, its expiry and its last four
// digits. With card_mode cvc_only it is a CVC alias alone, because the merchant
// holds the rest on file. pan_alias, exp_month, exp_year and last4 are required
// with card_mode full and rejected with card_mode cvc_only. Write-only: stored
// encrypted and never returned in the item, its events or logs. A repeated PUT
// with the same key must send the same card.
//
// The property CvcAlias is required.
type VgsCardInputParam struct {
	// A volatile alias of a freshly collected security code in the customer's vault.
	// It must still exist when authorize runs. Required in both modes.
	CvcAlias string `json:"cvc_alias" api:"required"`
	// Required with card_mode full, rejected with card_mode cvc_only.
	ExpMonth param.Opt[int64] `json:"exp_month,omitzero"`
	// Required with card_mode full, rejected with card_mode cvc_only.
	ExpYear param.Opt[int64] `json:"exp_year,omitzero"`
	// The card number's last four digits, checked against the revealed alias. Required
	// with card_mode full, rejected with card_mode cvc_only.
	Last4 param.Opt[string] `json:"last4,omitzero"`
	// A persistent alias of the card number in the customer's vault. Required with
	// card_mode full, rejected with card_mode cvc_only.
	PanAlias param.Opt[string] `json:"pan_alias,omitzero"`
	paramObj
}

func (r VgsCardInputParam) MarshalJSON() (data []byte, err error) {
	type shadow VgsCardInputParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VgsCardInputParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A ready VGS card supports fill, then submit checkout, until expires_at. Kernel
// does not observe whether the merchant charged the card. masks.last4 is the
// card's last four digits.
type VgsCardState struct {
	// Any of "vgs".
	Provider VgsCardStateProvider `json:"provider" api:"required"`
	// requested until authorize reveals the aliases; if the reveal fails before
	// anything is stored, authorize returns 503 provider_unavailable and the card
	// stays requested. declined means authorize was refused: invalid_card for aliases
	// that do not match the card or a card that has expired (fix the input and create
	// a new card), alias_not_found when the customer's vault has no such alias,
	// usually an expired CVC alias (collect the CVC again and create a new card), or
	// provider_credentials_rejected when VGS refused the configuration's service
	// account (update the provider configuration and create a new card). ready lasts
	// until the CVC alias expires, then expired.
	//
	// Any of "requested", "pending_authorization", "ready", "expired", "declined",
	// "recovery_required".
	Status VgsCardStateStatus `json:"status" api:"required"`
	// Informational registrable domain. Fill is locked to merchant_url's exact origin.
	Domains      []string          `json:"domains"`
	Masks        VgsCardStateMasks `json:"masks"`
	StatusReason string            `json:"status_reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider     respjson.Field
		Status       respjson.Field
		Domains      respjson.Field
		Masks        respjson.Field
		StatusReason respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VgsCardState) RawJSON() string { return r.JSON.raw }
func (r *VgsCardState) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VgsCardStateProvider string

const (
	VgsCardStateProviderVgs VgsCardStateProvider = "vgs"
)

// requested until authorize reveals the aliases; if the reveal fails before
// anything is stored, authorize returns 503 provider_unavailable and the card
// stays requested. declined means authorize was refused: invalid_card for aliases
// that do not match the card or a card that has expired (fix the input and create
// a new card), alias_not_found when the customer's vault has no such alias,
// usually an expired CVC alias (collect the CVC again and create a new card), or
// provider_credentials_rejected when VGS refused the configuration's service
// account (update the provider configuration and create a new card). ready lasts
// until the CVC alias expires, then expired.
type VgsCardStateStatus string

const (
	VgsCardStateStatusRequested            VgsCardStateStatus = "requested"
	VgsCardStateStatusPendingAuthorization VgsCardStateStatus = "pending_authorization"
	VgsCardStateStatusReady                VgsCardStateStatus = "ready"
	VgsCardStateStatusExpired              VgsCardStateStatus = "expired"
	VgsCardStateStatusDeclined             VgsCardStateStatus = "declined"
	VgsCardStateStatusRecoveryRequired     VgsCardStateStatus = "recovery_required"
)

type VgsCardStateMasks struct {
	Brand string `json:"brand"`
	Last4 string `json:"last4"`
	// Last four digits of the network token presented to the merchant.
	TokenLast4  string            `json:"token_last4"`
	ExtraFields map[string]string `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Brand       respjson.Field
		Last4       respjson.Field
		TokenLast4  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VgsCardStateMasks) RawJSON() string { return r.JSON.raw }
func (r *VgsCardStateMasks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One live purchase with a card in the customer's VGS vault. With card_mode full,
// authorize reveals card.pan_alias and card.cvc_alias through Kernel's VGS
// outbound proxy; with card_mode cvc_only, for a card the merchant already holds
// on file whose checkout page asks only for the security code, it reveals
// card.cvc_alias alone. The proxy replaces each revealed value with an alias in
// Kernel's vault before it reaches Kernel; Kernel never receives the card number
// or security code. The card is then ready with no further approval, until
// expires_at, by default five minutes after authorize. fill types Kernel's aliases
// on merchant_url's origin, and Kernel's VGS proxy replaces them with the card's
// details when the browser submits checkout; a cvc_only card fills only the cvc
// field, and reports no masks because it has no last4 to verify. A cvc_only card's
// payment window routes all of the browser's egress through Kernel's VGS outbound
// proxy, exactly as widely as a full card's: while it is open the proxy reveals
// the card's aliases to any destination the browser sends them to, not only the
// security code. An expired card requires a new purchase with a freshly collected
// CVC alias. The amount and merchant are recorded but do not restrict payment
// requests sent by the browser. Card updates are not supported; delete and create
// a new item instead.
type VgsCardVaultItemSpec struct {
	// Integer amount in minor currency units (at most 1000000).
	Amount int64 `json:"amount" api:"required"`
	// ISO 4217 code. Supported: aud, brl, cad, chf, czk, dkk, eur, gbp, hkd, inr, jpy,
	// krw, mxn, nok, nzd, pln, sek, sgd, usd, zar.
	Currency     string `json:"currency" api:"required"`
	MerchantName string `json:"merchant_name" api:"required"`
	// Merchant checkout URL. Fill is allowed only on this URL's origin.
	MerchantURL string `json:"merchant_url" api:"required" format:"uri"`
	// Any of "vgs".
	Provider VgsCardVaultItemSpecProvider `json:"provider" api:"required"`
	// Key of the VGS wallet item whose configuration reads the aliases.
	Wallet string `json:"wallet" api:"required"`
	// Required when creating the card. Never returned.
	Card VgsCardInput `json:"card"`
	// Which card this purchase supplies, and the only part of it a read returns. full
	// is a whole card from the customer's vault. cvc_only is a card the merchant
	// already holds on file, whose checkout page asks for nothing but the security
	// code. It must match spec.card: a full card that is missing pan_alias is rejected
	// rather than treated as cvc_only. Omit it for full, which a read also omits.
	//
	// Any of "full", "cvc_only".
	CardMode VgsCardVaultItemSpecCardMode `json:"card_mode"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount       respjson.Field
		Currency     respjson.Field
		MerchantName respjson.Field
		MerchantURL  respjson.Field
		Provider     respjson.Field
		Wallet       respjson.Field
		Card         respjson.Field
		CardMode     respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VgsCardVaultItemSpec) RawJSON() string { return r.JSON.raw }
func (r *VgsCardVaultItemSpec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this VgsCardVaultItemSpec to a VgsCardVaultItemSpecParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// VgsCardVaultItemSpecParam.Overrides()
func (r VgsCardVaultItemSpec) ToParam() VgsCardVaultItemSpecParam {
	return param.Override[VgsCardVaultItemSpecParam](json.RawMessage(r.RawJSON()))
}

type VgsCardVaultItemSpecProvider string

const (
	VgsCardVaultItemSpecProviderVgs VgsCardVaultItemSpecProvider = "vgs"
)

// Which card this purchase supplies, and the only part of it a read returns. full
// is a whole card from the customer's vault. cvc_only is a card the merchant
// already holds on file, whose checkout page asks for nothing but the security
// code. It must match spec.card: a full card that is missing pan_alias is rejected
// rather than treated as cvc_only. Omit it for full, which a read also omits.
type VgsCardVaultItemSpecCardMode string

const (
	VgsCardVaultItemSpecCardModeFull    VgsCardVaultItemSpecCardMode = "full"
	VgsCardVaultItemSpecCardModeCvcOnly VgsCardVaultItemSpecCardMode = "cvc_only"
)

// One live purchase with a card in the customer's VGS vault. With card_mode full,
// authorize reveals card.pan_alias and card.cvc_alias through Kernel's VGS
// outbound proxy; with card_mode cvc_only, for a card the merchant already holds
// on file whose checkout page asks only for the security code, it reveals
// card.cvc_alias alone. The proxy replaces each revealed value with an alias in
// Kernel's vault before it reaches Kernel; Kernel never receives the card number
// or security code. The card is then ready with no further approval, until
// expires_at, by default five minutes after authorize. fill types Kernel's aliases
// on merchant_url's origin, and Kernel's VGS proxy replaces them with the card's
// details when the browser submits checkout; a cvc_only card fills only the cvc
// field, and reports no masks because it has no last4 to verify. A cvc_only card's
// payment window routes all of the browser's egress through Kernel's VGS outbound
// proxy, exactly as widely as a full card's: while it is open the proxy reveals
// the card's aliases to any destination the browser sends them to, not only the
// security code. An expired card requires a new purchase with a freshly collected
// CVC alias. The amount and merchant are recorded but do not restrict payment
// requests sent by the browser. Card updates are not supported; delete and create
// a new item instead.
//
// The properties Amount, Currency, MerchantName, MerchantURL, Provider, Wallet are
// required.
type VgsCardVaultItemSpecParam struct {
	// Integer amount in minor currency units (at most 1000000).
	Amount int64 `json:"amount" api:"required"`
	// ISO 4217 code. Supported: aud, brl, cad, chf, czk, dkk, eur, gbp, hkd, inr, jpy,
	// krw, mxn, nok, nzd, pln, sek, sgd, usd, zar.
	Currency     string `json:"currency" api:"required"`
	MerchantName string `json:"merchant_name" api:"required"`
	// Merchant checkout URL. Fill is allowed only on this URL's origin.
	MerchantURL string `json:"merchant_url" api:"required" format:"uri"`
	// Any of "vgs".
	Provider VgsCardVaultItemSpecProvider `json:"provider,omitzero" api:"required"`
	// Key of the VGS wallet item whose configuration reads the aliases.
	Wallet string `json:"wallet" api:"required"`
	// Required when creating the card. Never returned.
	Card VgsCardInputParam `json:"card,omitzero"`
	// Which card this purchase supplies, and the only part of it a read returns. full
	// is a whole card from the customer's vault. cvc_only is a card the merchant
	// already holds on file, whose checkout page asks for nothing but the security
	// code. It must match spec.card: a full card that is missing pan_alias is rejected
	// rather than treated as cvc_only. Omit it for full, which a read also omits.
	//
	// Any of "full", "cvc_only".
	CardMode VgsCardVaultItemSpecCardMode `json:"card_mode,omitzero"`
	paramObj
}

func (r VgsCardVaultItemSpecParam) MarshalJSON() (data []byte, err error) {
	type shadow VgsCardVaultItemSpecParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VgsCardVaultItemSpecParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VgsWalletState struct {
	// Any of "vgs".
	Provider VgsWalletStateProvider `json:"provider" api:"required"`
	// A VGS wallet is connected on creation. pending_authorization or degraded means
	// its creation did not finish; reading the wallet retries it, and a wallet that
	// stays degraded can be deleted and created again. Whether its configuration's
	// credentials still work is checked when a card is authorized.
	//
	// Any of "pending_authorization", "connected", "degraded".
	Status       VgsWalletStateStatus `json:"status" api:"required"`
	StatusReason string               `json:"status_reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider     respjson.Field
		Status       respjson.Field
		StatusReason respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VgsWalletState) RawJSON() string { return r.JSON.raw }
func (r *VgsWalletState) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VgsWalletStateProvider string

const (
	VgsWalletStateProviderVgs VgsWalletStateProvider = "vgs"
)

// A VGS wallet is connected on creation. pending_authorization or degraded means
// its creation did not finish; reading the wallet retries it, and a wallet that
// stays degraded can be deleted and created again. Whether its configuration's
// credentials still work is checked when a card is authorized.
type VgsWalletStateStatus string

const (
	VgsWalletStateStatusPendingAuthorization VgsWalletStateStatus = "pending_authorization"
	VgsWalletStateStatusConnected            VgsWalletStateStatus = "connected"
	VgsWalletStateStatusDegraded             VgsWalletStateStatus = "degraded"
)

// Cards kept in the customer's own VGS vault. The wallet binds a VGS provider
// configuration and is connected on creation; it holds no cards and has no payment
// methods. Each purchase is a card item that carries the card's aliases from the
// customer's vault. The configuration binding cannot be changed after creation.
type VgsWalletVaultItemSpec struct {
	// Any of "vgs".
	Provider VgsWalletVaultItemSpecProvider `json:"provider" api:"required"`
	// Select a VGS configuration. Required, because there are no Kernel-managed VGS
	// credentials for this provider.
	ProviderConfig VgsWalletVaultItemSpecProviderConfig `json:"provider_config" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider       respjson.Field
		ProviderConfig respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VgsWalletVaultItemSpec) RawJSON() string { return r.JSON.raw }
func (r *VgsWalletVaultItemSpec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this VgsWalletVaultItemSpec to a VgsWalletVaultItemSpecParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// VgsWalletVaultItemSpecParam.Overrides()
func (r VgsWalletVaultItemSpec) ToParam() VgsWalletVaultItemSpecParam {
	return param.Override[VgsWalletVaultItemSpecParam](json.RawMessage(r.RawJSON()))
}

type VgsWalletVaultItemSpecProvider string

const (
	VgsWalletVaultItemSpecProviderVgs VgsWalletVaultItemSpecProvider = "vgs"
)

// Select a VGS configuration. Required, because there are no Kernel-managed VGS
// credentials for this provider.
type VgsWalletVaultItemSpecProviderConfig struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VgsWalletVaultItemSpecProviderConfig) RawJSON() string { return r.JSON.raw }
func (r *VgsWalletVaultItemSpecProviderConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cards kept in the customer's own VGS vault. The wallet binds a VGS provider
// configuration and is connected on creation; it holds no cards and has no payment
// methods. Each purchase is a card item that carries the card's aliases from the
// customer's vault. The configuration binding cannot be changed after creation.
//
// The properties Provider, ProviderConfig are required.
type VgsWalletVaultItemSpecParam struct {
	// Any of "vgs".
	Provider VgsWalletVaultItemSpecProvider `json:"provider,omitzero" api:"required"`
	// Select a VGS configuration. Required, because there are no Kernel-managed VGS
	// credentials for this provider.
	ProviderConfig VgsWalletVaultItemSpecProviderConfigParam `json:"provider_config,omitzero" api:"required"`
	paramObj
}

func (r VgsWalletVaultItemSpecParam) MarshalJSON() (data []byte, err error) {
	type shadow VgsWalletVaultItemSpecParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VgsWalletVaultItemSpecParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Select a VGS configuration. Required, because there are no Kernel-managed VGS
// credentials for this provider.
type VgsWalletVaultItemSpecProviderConfigParam struct {
	ID   param.Opt[string] `json:"id,omitzero"`
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r VgsWalletVaultItemSpecProviderConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow VgsWalletVaultItemSpecProviderConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VgsWalletVaultItemSpecProviderConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WalletVaultItemSpecUnion contains all possible properties and values from
// [WalletVaultItemSpecLink], [WalletVaultItemSpecAgentcard],
// [KernelWalletVaultItemSpec], [ShopPayWalletVaultItemSpec],
// [VgsWalletVaultItemSpec].
//
// Use the [WalletVaultItemSpecUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type WalletVaultItemSpecUnion struct {
	// This field is a union of [WalletVaultItemSpecLinkAuthorization],
	// [ShopPayWalletVaultItemSpecAuthorization]
	Authorization WalletVaultItemSpecUnionAuthorization `json:"authorization"`
	// Any of "link", "agentcard", "kernel", "shop_pay", "vgs".
	Provider string `json:"provider"`
	// This field is a union of [WalletVaultItemSpecAgentcardProviderConfig],
	// [VgsWalletVaultItemSpecProviderConfig]
	ProviderConfig WalletVaultItemSpecUnionProviderConfig `json:"provider_config"`
	// This field is from variant [WalletVaultItemSpecAgentcard].
	UserID string `json:"user_id"`
	JSON   struct {
		Authorization  respjson.Field
		Provider       respjson.Field
		ProviderConfig respjson.Field
		UserID         respjson.Field
		raw            string
	} `json:"-"`
}

// anyWalletVaultItemSpec is implemented by each variant of
// [WalletVaultItemSpecUnion] to add type safety for the return type of
// [WalletVaultItemSpecUnion.AsAny]
type anyWalletVaultItemSpec interface {
	implWalletVaultItemSpecUnion()
}

func (WalletVaultItemSpecLink) implWalletVaultItemSpecUnion()      {}
func (WalletVaultItemSpecAgentcard) implWalletVaultItemSpecUnion() {}
func (KernelWalletVaultItemSpec) implWalletVaultItemSpecUnion()    {}
func (ShopPayWalletVaultItemSpec) implWalletVaultItemSpecUnion()   {}
func (VgsWalletVaultItemSpec) implWalletVaultItemSpecUnion()       {}

// Use the following switch statement to find the correct variant
//
//	switch variant := WalletVaultItemSpecUnion.AsAny().(type) {
//	case kernel.WalletVaultItemSpecLink:
//	case kernel.WalletVaultItemSpecAgentcard:
//	case kernel.KernelWalletVaultItemSpec:
//	case kernel.ShopPayWalletVaultItemSpec:
//	case kernel.VgsWalletVaultItemSpec:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u WalletVaultItemSpecUnion) AsAny() anyWalletVaultItemSpec {
	switch u.Provider {
	case "link":
		return u.AsLink()
	case "agentcard":
		return u.AsAgentcard()
	case "kernel":
		return u.AsKernel()
	case "shop_pay":
		return u.AsShopPay()
	case "vgs":
		return u.AsVgs()
	}
	return nil
}

func (u WalletVaultItemSpecUnion) AsLink() (v WalletVaultItemSpecLink) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletVaultItemSpecUnion) AsAgentcard() (v WalletVaultItemSpecAgentcard) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletVaultItemSpecUnion) AsKernel() (v KernelWalletVaultItemSpec) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletVaultItemSpecUnion) AsShopPay() (v ShopPayWalletVaultItemSpec) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletVaultItemSpecUnion) AsVgs() (v VgsWalletVaultItemSpec) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u WalletVaultItemSpecUnion) RawJSON() string { return u.JSON.raw }

func (r *WalletVaultItemSpecUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WalletVaultItemSpecUnionAuthorization is an implicit subunion of
// [WalletVaultItemSpecUnion]. WalletVaultItemSpecUnionAuthorization provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WalletVaultItemSpecUnion].
type WalletVaultItemSpecUnionAuthorization struct {
	// This field is a union of [WalletVaultItemSpecLinkAuthorizationClientUnion],
	// [ShopPayWalletVaultItemSpecAuthorizationClient]
	Client WalletVaultItemSpecUnionAuthorizationClient `json:"client"`
	Method string                                      `json:"method"`
	// This field is from variant [WalletVaultItemSpecLinkAuthorization].
	TokenRefresh string `json:"token_refresh"`
	JSON         struct {
		Client       respjson.Field
		Method       respjson.Field
		TokenRefresh respjson.Field
		raw          string
	} `json:"-"`
}

func (r *WalletVaultItemSpecUnionAuthorization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WalletVaultItemSpecUnionAuthorizationClient is an implicit subunion of
// [WalletVaultItemSpecUnion]. WalletVaultItemSpecUnionAuthorizationClient provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WalletVaultItemSpecUnion].
type WalletVaultItemSpecUnionAuthorizationClient struct {
	Type string `json:"type"`
	// This field is from variant [WalletVaultItemSpecLinkAuthorizationClientUnion].
	ProviderConfig WalletVaultItemSpecLinkAuthorizationClientCustomerManagedProviderConfig `json:"provider_config"`
	JSON           struct {
		Type           respjson.Field
		ProviderConfig respjson.Field
		raw            string
	} `json:"-"`
}

func (r *WalletVaultItemSpecUnionAuthorizationClient) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WalletVaultItemSpecUnionProviderConfig is an implicit subunion of
// [WalletVaultItemSpecUnion]. WalletVaultItemSpecUnionProviderConfig provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WalletVaultItemSpecUnion].
type WalletVaultItemSpecUnionProviderConfig struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	JSON struct {
		ID   respjson.Field
		Name respjson.Field
		raw  string
	} `json:"-"`
}

func (r *WalletVaultItemSpecUnionProviderConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletVaultItemSpecLink struct {
	Authorization WalletVaultItemSpecLinkAuthorization `json:"authorization" api:"required"`
	Provider      constant.Link                        `json:"provider" default:"link"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Authorization respjson.Field
		Provider      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletVaultItemSpecLink) RawJSON() string { return r.JSON.raw }
func (r *WalletVaultItemSpecLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletVaultItemSpecLinkAuthorization struct {
	Client WalletVaultItemSpecLinkAuthorizationClientUnion `json:"client" api:"required"`
	// Any of "oauth".
	Method string `json:"method" api:"required"`
	// Who refreshes an imported Link grant. kernel (default) means Kernel holds and
	// rotates the refresh token. customer means your backend keeps the refresh token
	// and replaces the access token with update_access_token; Kernel never refreshes
	// or revokes the grant. Fixed at wallet creation.
	//
	// Any of "kernel", "customer".
	TokenRefresh string `json:"token_refresh"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Client       respjson.Field
		Method       respjson.Field
		TokenRefresh respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletVaultItemSpecLinkAuthorization) RawJSON() string { return r.JSON.raw }
func (r *WalletVaultItemSpecLinkAuthorization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WalletVaultItemSpecLinkAuthorizationClientUnion contains all possible properties
// and values from [WalletVaultItemSpecLinkAuthorizationClientKernelManaged],
// [WalletVaultItemSpecLinkAuthorizationClientCustomerManaged].
//
// Use the [WalletVaultItemSpecLinkAuthorizationClientUnion.AsAny] method to switch
// on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type WalletVaultItemSpecLinkAuthorizationClientUnion struct {
	// Any of "kernel_managed", "customer_managed".
	Type string `json:"type"`
	// This field is from variant
	// [WalletVaultItemSpecLinkAuthorizationClientCustomerManaged].
	ProviderConfig WalletVaultItemSpecLinkAuthorizationClientCustomerManagedProviderConfig `json:"provider_config"`
	JSON           struct {
		Type           respjson.Field
		ProviderConfig respjson.Field
		raw            string
	} `json:"-"`
}

// anyWalletVaultItemSpecLinkAuthorizationClient is implemented by each variant of
// [WalletVaultItemSpecLinkAuthorizationClientUnion] to add type safety for the
// return type of [WalletVaultItemSpecLinkAuthorizationClientUnion.AsAny]
type anyWalletVaultItemSpecLinkAuthorizationClient interface {
	implWalletVaultItemSpecLinkAuthorizationClientUnion()
}

func (WalletVaultItemSpecLinkAuthorizationClientKernelManaged) implWalletVaultItemSpecLinkAuthorizationClientUnion() {
}
func (WalletVaultItemSpecLinkAuthorizationClientCustomerManaged) implWalletVaultItemSpecLinkAuthorizationClientUnion() {
}

// Use the following switch statement to find the correct variant
//
//	switch variant := WalletVaultItemSpecLinkAuthorizationClientUnion.AsAny().(type) {
//	case kernel.WalletVaultItemSpecLinkAuthorizationClientKernelManaged:
//	case kernel.WalletVaultItemSpecLinkAuthorizationClientCustomerManaged:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u WalletVaultItemSpecLinkAuthorizationClientUnion) AsAny() anyWalletVaultItemSpecLinkAuthorizationClient {
	switch u.Type {
	case "kernel_managed":
		return u.AsKernelManaged()
	case "customer_managed":
		return u.AsCustomerManaged()
	}
	return nil
}

func (u WalletVaultItemSpecLinkAuthorizationClientUnion) AsKernelManaged() (v WalletVaultItemSpecLinkAuthorizationClientKernelManaged) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletVaultItemSpecLinkAuthorizationClientUnion) AsCustomerManaged() (v WalletVaultItemSpecLinkAuthorizationClientCustomerManaged) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u WalletVaultItemSpecLinkAuthorizationClientUnion) RawJSON() string { return u.JSON.raw }

func (r *WalletVaultItemSpecLinkAuthorizationClientUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletVaultItemSpecLinkAuthorizationClientKernelManaged struct {
	Type constant.KernelManaged `json:"type" default:"kernel_managed"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletVaultItemSpecLinkAuthorizationClientKernelManaged) RawJSON() string { return r.JSON.raw }
func (r *WalletVaultItemSpecLinkAuthorizationClientKernelManaged) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletVaultItemSpecLinkAuthorizationClientCustomerManaged struct {
	// Select a provider config by ID or name. Responses return the ID. Renaming a
	// config does not change existing wallet bindings; an item cannot switch to a
	// different config after creation.
	ProviderConfig WalletVaultItemSpecLinkAuthorizationClientCustomerManagedProviderConfig `json:"provider_config" api:"required"`
	Type           constant.CustomerManaged                                                `json:"type" default:"customer_managed"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ProviderConfig respjson.Field
		Type           respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletVaultItemSpecLinkAuthorizationClientCustomerManaged) RawJSON() string {
	return r.JSON.raw
}
func (r *WalletVaultItemSpecLinkAuthorizationClientCustomerManaged) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Select a provider config by ID or name. Responses return the ID. Renaming a
// config does not change existing wallet bindings; an item cannot switch to a
// different config after creation.
type WalletVaultItemSpecLinkAuthorizationClientCustomerManagedProviderConfig struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletVaultItemSpecLinkAuthorizationClientCustomerManagedProviderConfig) RawJSON() string {
	return r.JSON.raw
}
func (r *WalletVaultItemSpecLinkAuthorizationClientCustomerManagedProviderConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AgentCard wallet. Omit provider_config to use Kernel-managed credentials, or
// select a customer-owned configuration. Mode (sandbox vs live) is determined by
// the selected credential; there is no per-item test flag. Without user_id,
// creation returns a hosted enrollment action and Kernel polls until the user
// connects. With a customer-owned provider_config, user_id imports an existing
// connection after verifying access with the selected credentials in their sandbox
// or live mode; no hosted enrollment is needed, even if the connected user has no
// stored cards. With Kernel-managed credentials, user_id may only reference a user
// already enrolled by a wallet in this organization under the same configuration.
// The user and configuration bindings cannot be changed after creation. Import
// validation is read-only and runs before creation: a failed validation leaves no
// wallet or reserved key, so the user_id can be corrected and retried. Concurrent
// imports of the same key may both validate, but create at most one wallet and
// connected event.
type WalletVaultItemSpecAgentcard struct {
	Provider constant.Agentcard `json:"provider" default:"agentcard"`
	// Select an AgentCard configuration. The wallet's configuration cannot be changed
	// after creation.
	ProviderConfig WalletVaultItemSpecAgentcardProviderConfig `json:"provider_config"`
	UserID         string                                     `json:"user_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider       respjson.Field
		ProviderConfig respjson.Field
		UserID         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletVaultItemSpecAgentcard) RawJSON() string { return r.JSON.raw }
func (r *WalletVaultItemSpecAgentcard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Select an AgentCard configuration. The wallet's configuration cannot be changed
// after creation.
type WalletVaultItemSpecAgentcardProviderConfig struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletVaultItemSpecAgentcardProviderConfig) RawJSON() string { return r.JSON.raw }
func (r *WalletVaultItemSpecAgentcardProviderConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WalletVaultItemStateUnion contains all possible properties and values from
// [WalletVaultItemStateLink], [WalletVaultItemStateAgentcard],
// [KernelWalletState], [ShopPayWalletState], [VgsWalletState].
//
// Use the [WalletVaultItemStateUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type WalletVaultItemStateUnion struct {
	// Any of "link", "agentcard", "kernel", "shop_pay", "vgs".
	Provider     string `json:"provider"`
	Status       string `json:"status"`
	StatusReason string `json:"status_reason"`
	// This field is from variant [WalletVaultItemStateAgentcard].
	UserID string `json:"user_id"`
	JSON   struct {
		Provider     respjson.Field
		Status       respjson.Field
		StatusReason respjson.Field
		UserID       respjson.Field
		raw          string
	} `json:"-"`
}

// anyWalletVaultItemState is implemented by each variant of
// [WalletVaultItemStateUnion] to add type safety for the return type of
// [WalletVaultItemStateUnion.AsAny]
type anyWalletVaultItemState interface {
	implWalletVaultItemStateUnion()
}

func (WalletVaultItemStateLink) implWalletVaultItemStateUnion()      {}
func (WalletVaultItemStateAgentcard) implWalletVaultItemStateUnion() {}
func (KernelWalletState) implWalletVaultItemStateUnion()             {}
func (ShopPayWalletState) implWalletVaultItemStateUnion()            {}
func (VgsWalletState) implWalletVaultItemStateUnion()                {}

// Use the following switch statement to find the correct variant
//
//	switch variant := WalletVaultItemStateUnion.AsAny().(type) {
//	case kernel.WalletVaultItemStateLink:
//	case kernel.WalletVaultItemStateAgentcard:
//	case kernel.KernelWalletState:
//	case kernel.ShopPayWalletState:
//	case kernel.VgsWalletState:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u WalletVaultItemStateUnion) AsAny() anyWalletVaultItemState {
	switch u.Provider {
	case "link":
		return u.AsLink()
	case "agentcard":
		return u.AsAgentcard()
	case "kernel":
		return u.AsKernel()
	case "shop_pay":
		return u.AsShopPay()
	case "vgs":
		return u.AsVgs()
	}
	return nil
}

func (u WalletVaultItemStateUnion) AsLink() (v WalletVaultItemStateLink) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletVaultItemStateUnion) AsAgentcard() (v WalletVaultItemStateAgentcard) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletVaultItemStateUnion) AsKernel() (v KernelWalletState) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletVaultItemStateUnion) AsShopPay() (v ShopPayWalletState) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletVaultItemStateUnion) AsVgs() (v VgsWalletState) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u WalletVaultItemStateUnion) RawJSON() string { return u.JSON.raw }

func (r *WalletVaultItemStateUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletVaultItemStateLink struct {
	Provider constant.Link `json:"provider" default:"link"`
	// Any of "pending_authorization", "connected", "declined", "reconnect_required",
	// "degraded".
	Status       string `json:"status" api:"required"`
	StatusReason string `json:"status_reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider     respjson.Field
		Status       respjson.Field
		StatusReason respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletVaultItemStateLink) RawJSON() string { return r.JSON.raw }
func (r *WalletVaultItemStateLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletVaultItemStateAgentcard struct {
	Provider constant.Agentcard `json:"provider" default:"agentcard"`
	// Any of "pending_authorization", "connected", "degraded".
	Status       string `json:"status" api:"required"`
	StatusReason string `json:"status_reason"`
	// AgentCard user id linked to this wallet. Present once connected.
	UserID string `json:"user_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider     respjson.Field
		Status       respjson.Field
		StatusReason respjson.Field
		UserID       respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletVaultItemStateAgentcard) RawJSON() string { return r.JSON.raw }
func (r *WalletVaultItemStateAgentcard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Invoke a WebMCP tool using values from a vaulted item. The browser must be
// attached to the item's vault. Discover the tool_ref, inputSchema, and source
// with GET /browsers/{id_or_name}/webmcp/tools or webmcp.listTools() in the
// Browser REPL (POST /browsers/{id_or_name}/repl) before invoking it. Input paths
// replace existing null slots in input. Tool output is returned without redaction
// and may include the supplied values. The tool may submit or perform other side
// effects. Any item destination restrictions apply to the tool's top-level page
// and registering frame (if any).
//
// The properties Bindings, BrowserID, Input, PageURL, ToolRef, Type are required.
type WebmcpInvokeVaultItemOperationRequestParam struct {
	Bindings []VaultWebmcpBindingParam `json:"bindings,omitzero" api:"required"`
	// Browser session ID, not a reusable browser name.
	BrowserID string `json:"browser_id" api:"required"`
	// Public tool arguments with an existing null slot at each binding path. At most
	// 64 KiB after JSON serialization, including substituted values. Never include
	// vault values here.
	Input map[string]any `json:"input,omitzero" api:"required"`
	// Exact top-level URL from the discovered tool source (fragment omitted). This
	// pins the target page; it does not authorize a destination.
	PageURL string `json:"page_url" api:"required" format:"uri"`
	// Opaque reference to the exact live WebMCP registration.
	ToolRef string `json:"tool_ref" api:"required"`
	// Any of "webmcp_invoke".
	Type WebmcpInvokeVaultItemOperationRequestType `json:"type,omitzero" api:"required"`
	// Tool invocation timeout in seconds; preflight and response handling have an
	// additional bounded allowance. An indeterminate outcome is not retried.
	TimeoutSec param.Opt[int64] `json:"timeout_sec,omitzero"`
	paramObj
}

func (r WebmcpInvokeVaultItemOperationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow WebmcpInvokeVaultItemOperationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WebmcpInvokeVaultItemOperationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebmcpInvokeVaultItemOperationRequestType string

const (
	WebmcpInvokeVaultItemOperationRequestTypeWebmcpInvoke WebmcpInvokeVaultItemOperationRequestType = "webmcp_invoke"
)

// Returns the same tool result fields as the browser WebMCP invoke API, plus the
// vault operation discriminator. Output and error text are untrusted page-provided
// data, returned without redaction; tools may include supplied vault values.
// Inspect the browser page to determine whether the intended site action
// succeeded.
type WebmcpInvokeVaultItemOperationResult struct {
	// Unknown means invocation may have run; do not retry automatically. No status
	// confirms that the website accepted the action.
	//
	// Any of "completed", "canceled", "error", "awaiting_submission", "unknown".
	Status WebmcpInvokeVaultItemOperationResultStatus `json:"status" api:"required"`
	// Any of "webmcp_invoke".
	Type WebmcpInvokeVaultItemOperationResultType `json:"type" api:"required"`
	// Untrusted page-provided error text, returned without redaction. May contain
	// supplied vault values.
	ErrorText string `json:"error_text"`
	// Present when the browser reported one.
	InvocationID string `json:"invocation_id"`
	// Untrusted page-provided output, returned without redaction. May contain supplied
	// vault values.
	Output any `json:"output"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status       respjson.Field
		Type         respjson.Field
		ErrorText    respjson.Field
		InvocationID respjson.Field
		Output       respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebmcpInvokeVaultItemOperationResult) RawJSON() string { return r.JSON.raw }
func (r *WebmcpInvokeVaultItemOperationResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Unknown means invocation may have run; do not retry automatically. No status
// confirms that the website accepted the action.
type WebmcpInvokeVaultItemOperationResultStatus string

const (
	WebmcpInvokeVaultItemOperationResultStatusCompleted          WebmcpInvokeVaultItemOperationResultStatus = "completed"
	WebmcpInvokeVaultItemOperationResultStatusCanceled           WebmcpInvokeVaultItemOperationResultStatus = "canceled"
	WebmcpInvokeVaultItemOperationResultStatusError              WebmcpInvokeVaultItemOperationResultStatus = "error"
	WebmcpInvokeVaultItemOperationResultStatusAwaitingSubmission WebmcpInvokeVaultItemOperationResultStatus = "awaiting_submission"
	WebmcpInvokeVaultItemOperationResultStatusUnknown            WebmcpInvokeVaultItemOperationResultStatus = "unknown"
)

type WebmcpInvokeVaultItemOperationResultType string

const (
	WebmcpInvokeVaultItemOperationResultTypeWebmcpInvoke WebmcpInvokeVaultItemOperationResultType = "webmcp_invoke"
)

type VaultItemGetParams struct {
	IDOrName string `path:"id_or_name" api:"required" json:"-"`
	// Hold for up to this many seconds while the item is pending authorization,
	// approval, or credential collection. Return the current item when ready or when
	// the wait elapses. This does not wait for edits to an already-ready credential;
	// poll GET without wait and compare version to observe changes after collect.
	// Managed auth credentials are created ready, so wait returns immediately.
	Wait param.Opt[int64] `query:"wait,omitzero" json:"-"`
	// Live fields advertised by `available_expansions` to include in `expanded`.
	//
	// Any of "payment_methods", "link_user_info", "link_shipping_addresses".
	Expand []string `query:"expand,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [VaultItemGetParams]'s query parameters as `url.Values`.
func (r VaultItemGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type VaultItemUpdateParams struct {
	IDOrName string `path:"id_or_name" api:"required" json:"-"`

	//
	// Request body variants
	//

	// This field is a request body variant, only one variant field can be set.
	OfCardVaultItemUpdateRequest *VaultItemUpdateParamsBodyCardVaultItemUpdateRequest `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	OfPaymentRequestVaultItemUpdateRequest *VaultItemUpdateParamsBodyPaymentRequestVaultItemUpdateRequest `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	// Atomically update description, field definitions, and selected values. Omitted
	// properties are preserved. `remove_fields` deletes definitions and their values,
	// then `add_fields` appends definitions, then `fields` sets values, including for
	// added fields. An existing field's definition cannot be edited in place; to
	// change it, remove the field and add it again, in the same update or a later one.
	// The old value is deleted with it. Unknown field names return 400; stale versions
	// or mismatched item types return 409 without changing the item. A successful
	// update increments version and invalidates outstanding Kernel-hosted collection
	// sessions. If required values remain missing, return pending_collection and a
	// fresh collection action. Otherwise return ready without an action; collect can
	// open the form again without clearing values. Customer URLs have no
	// Kernel-managed expiry. 1Password and managed auth credentials return 409.
	OfCredentialVaultItemUpdateRequest *CredentialVaultItemUpdateRequestParam `json:",inline"`

	paramObj
}

func (u VaultItemUpdateParams) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfCardVaultItemUpdateRequest, u.OfPaymentRequestVaultItemUpdateRequest, u.OfCredentialVaultItemUpdateRequest)
}
func (r *VaultItemUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Spec is required.
type VaultItemUpdateParamsBodyCardVaultItemUpdateRequest struct {
	// Live Link card request. Test-mode card creation is not supported. The spec can
	// be changed with PATCH until the card is authorized at a checkout. Authorize it
	// with the browser at final checkout: Kernel inspects the checkout through WebMCP
	// and internally chooses a merchant-bound Link Pay Token when supported or a
	// virtual card otherwise. Callers do not choose how the credential is delivered;
	// after authorize, state.credential_type reports it.
	Spec CardVaultItemSpecUnionParam `json:"spec,omitzero" api:"required"`
	// Any of "card".
	Type string `json:"type,omitzero"`
	paramObj
}

func (r VaultItemUpdateParamsBodyCardVaultItemUpdateRequest) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemUpdateParamsBodyCardVaultItemUpdateRequest
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemUpdateParamsBodyCardVaultItemUpdateRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[VaultItemUpdateParamsBodyCardVaultItemUpdateRequest](
		"type", "card",
	)
}

// The properties Spec, Type are required.
type VaultItemUpdateParamsBodyPaymentRequestVaultItemUpdateRequest struct {
	// Live Link card request. Test-mode card creation is not supported. The spec can
	// be changed with PATCH until the card is authorized at a checkout. Authorize it
	// with the browser at final checkout: Kernel inspects the checkout through WebMCP
	// and internally chooses a merchant-bound Link Pay Token when supported or a
	// virtual card otherwise. Callers do not choose how the credential is delivered;
	// after authorize, state.credential_type reports it.
	Spec PaymentRequestVaultItemSpecUnionParam `json:"spec,omitzero" api:"required"`
	// Any of "payment_request".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r VaultItemUpdateParamsBodyPaymentRequestVaultItemUpdateRequest) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemUpdateParamsBodyPaymentRequestVaultItemUpdateRequest
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemUpdateParamsBodyPaymentRequestVaultItemUpdateRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[VaultItemUpdateParamsBodyPaymentRequestVaultItemUpdateRequest](
		"type", "payment_request",
	)
}

type VaultItemDeleteParams struct {
	IDOrName string `path:"id_or_name" api:"required" json:"-"`
	paramObj
}

type VaultItemEventsParams struct {
	IDOrName string `path:"id_or_name" api:"required" json:"-"`
	// Return events after this event ID.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// When true, also finds deleted items, and deleted vaults by ID only. `key` then
	// also accepts an item ID, which takes precedence over a key with the same value;
	// the lookup order is the item ID, then the live item with that key, then the most
	// recently deleted one. `wait` is ignored for a deleted item or vault.
	IncludeDeleted param.Opt[bool] `query:"include_deleted,omitzero" json:"-"`
	// Long-poll for new events for up to this many seconds.
	Wait param.Opt[int64] `query:"wait,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [VaultItemEventsParams]'s query parameters as `url.Values`.
func (r VaultItemEventsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type VaultItemPerformOperationParams struct {
	IDOrName string `path:"id_or_name" api:"required" json:"-"`

	//
	// Request body variants
	//

	// This field is a request body variant, only one variant field can be set.
	// Authorize a Link, Kernel, VGS or Shop Pay card using its existing purchase
	// specification. Use only after explicit user approval and when the item
	// advertises authorize; follow the advertised operation's description. For a Link
	// or Shop Pay card, pass browser_id and page_url together while the browser is on
	// the final checkout page: Kernel confirms that checkout is open, sends it to the
	// provider as the merchant, and limits fill to that checkout's origin in any
	// browser with this vault attached. For Link it also chooses how the credential is
	// delivered. Omitting both issues a virtual card that fills any page on the
	// merchant origin. Once approval has been requested, browser_id and page_url are
	// ignored and authorize only re-checks the request. Browser and checkout
	// inspection errors occur before any provider request and can be retried once the
	// browser is on the checkout page. Kernel and VGS cards require browser_id on
	// initial authorization and do not accept page_url: browser_id names the browser
	// that will pay, which must have this vault attached. Authorize does not need
	// card-form fields or selectors. For Kernel cards whose cardholder enters a fresh
	// CVC on an encrypting card form, and for VGS cards whose browser egress chains
	// through its proxy, Kernel tries to route that browser through the card vault's
	// proxy as soon as the card is ready, so when possible authorize and retrieve the
	// card until fill is advertised before opening the payment step, or
	// reload/re-enter the payment step once fill is advertised if it was already open.
	// Other cards, non-chaining VGS browsers, and any card whose early routing fails
	// are routed at their first fill.
	OfAuthorize *AuthorizeVaultItemOperationRequestParam `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	// Explicitly prepare a fresh local verification session for the same Kernel Visa
	// purchase and connected wallet, only when restart_verification is advertised.
	// Kernel must have durable proof of an initial attestation failure before intent
	// dispatch. Replaces the spend_approval capability and discards session-bound
	// verification data without calling the provider or granting spend consent. The
	// cardholder must use the new link, verify again and explicitly approve the
	// purchase. Unknown intent creation, legacy unclassified recovery, enrollment
	// completion, issuance and confirmation cannot restart. Do not automatically retry
	// this operation.
	OfRestartVerification *RestartVerificationVaultItemOperationRequestParam `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Report
	// a real merchant transaction outcome for an issued Kernel card or Shop Pay
	// credential. Kernel alias cards record the outcome without contacting the issuer.
	// Shop Pay accepts PURCHASE, AUTHORIZATION and CAPTURE. Never infer success from
	// filling checkout or receiving a credential. Supply the observed status,
	// transaction type, actual amount, currency and timestamp. Unknown outcomes
	// require manual reconciliation, not retry. Each purchase accepts one report.
	OfConfirmTransaction *ConfirmTransactionVaultItemOperationRequestParam `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Return
	// the credential item with its collection action. Supported for ready and
	// pending_collection credential items. Always render the same form from every
	// form-supported field; passkey fields have no form input and are omitted. No
	// caller-selected field subsets or form overrides are accepted. Reuse an active
	// Kernel-hosted session or renew an expired session atomically. Customer-hosted
	// forms use their own backend and ordinary item GET/PATCH. Opening the form does
	// not clear values or change readiness or item version. To observe edits on a
	// ready item, record its version and poll GET without wait until the version
	// changes, then reconcile the returned state. Version changes may also come from
	// PATCH; they do not identify a particular form submission. Customer-hosted apps
	// use their own submission callback, including for unchanged forms. The wait
	// parameter waits for readiness, not edits.
	OfCollect *CollectVaultItemOperationRequestParam `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Prepare
	// an unused AgentCard card for a supported checkout. Deliver the returned approval
	// URL and keep the approval page open. Poll the item until ready_to_submit, then
	// submit native Pay before preparation.expires_at. Readiness lasts at most 30
	// seconds. Unused preparations expire automatically. Preparations are single-use
	// even after failure or expiry; do not automatically retry and reconcile uncertain
	// outcomes with the merchant.
	OfPrepareCheckout *PrepareCheckoutVaultItemOperationRequestParam `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Use a
	// vault item in a browser session, for example to fill a login or payment form.
	// Only invoke when the item advertises `fill`; the advertised operation describes
	// the inputs that item needs. Requires `browser_id` and usually `page_url`; some
	// items also require `fields`. Browser and vault must belong to the same project.
	// Kernel checks access and allowed destinations before filling; providing a page
	// URL does not authorize a destination.
	//
	// Fill never submits forms or clicks buttons, though input and change events may
	// trigger site behavior. It is not atomic: completed steps are not rolled back.
	// Fill does not consume the item, so a failed or indeterminate fill is safe to
	// retry. A retry right after an indeterminate fill may wait up to 15 seconds for
	// the earlier attempt's browser lock to expire, and can still get a 409 conflict
	// for up to a minute while the browser's host finishes it.
	//
	// Secret values are never returned or included in operation logs, traces, audit
	// events, or error details. This does not prevent an agent with unrestricted
	// browser access from reading values from the page or other browser observation
	// surfaces.
	OfFill *FillVaultItemOperationRequestParam `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Let a
	// browser attached to the item's vault sign in with a stored passkey. Only invoke
	// when the item advertises `arm_passkey`. Returns immediately; there is no time
	// limit. While armed, when a page in that browser whose origin matches the
	// passkey's relying party asks for a passkey (`navigator.credentials.get`,
	// including autofill requests made at page load), Kernel answers with this
	// passkey. The private key never enters the browser: Kernel signs on its servers,
	// using the origin Chrome reports for the requesting frame. Arming a passkey for a
	// relying party replaces any passkey armed earlier in the browser for the same
	// relying party. The arm lasts until `disarm_passkey`, the browser ends, the vault
	// is detached, or the item or field is deleted. Drive the sign-in with your own
	// browser tools and inspect the page to confirm it. A page opened in a new tab or
	// window can run its first scripts before Kernel's handler attaches; if such a
	// page asks for a passkey as soon as it loads, reload it. While armed, any script
	// running on the relying party's pages can obtain a sign-in without user
	// interaction, as with a password manager that fills automatically; disarm when
	// the task is done. Passkeys report a signature counter of 0 and backup flags, as
	// synced passkeys do.
	OfArmPasskey *ArmPasskeyVaultItemOperationRequestParam `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Let a
	// browser attached to the item's vault create a passkey on a website and store it
	// in an empty passkey field. Only invoke when the item advertises
	// `register_passkey`; declare the field first, for example by adding an optional
	// passkey field with a credential update. Returns immediately; there is no time
	// limit. The next passkey a page in that browser creates
	// (`navigator.credentials.create`) is generated by Kernel, stored in the field,
	// and only then returned to the page, so the website never receives a passkey
	// Kernel failed to store. Each browser has one pending registration; a later
	// `register_passkey` replaces it. Drive the website's "add a passkey" flow with
	// your own browser tools, then confirm by reading the item (the field reports
	// `has_value`) or its `credential_passkey_registered` event, and by signing in
	// with `arm_passkey`. Only ES256 passkeys are created.
	OfRegisterPasskey *RegisterPasskeyVaultItemOperationRequestParam `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Stop a
	// browser from using this item's passkeys: removes its armed passkeys and its
	// pending registration into this item. Pages that already loaded keep Kernel's
	// WebAuthn handler but get the browser's own behavior.
	OfDisarmPasskey *DisarmPasskeyVaultItemOperationRequestParam `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Request
	// access to login entries in the end-user's own, non-shared 1Password vault. No
	// browser is needed; the end-user approves access in the 1Password app.
	// Shared-vault items and passkeys are not supported. Per-entry reason and keywords
	// overrides are only supported for a single login entry.
	Of1pwCreateAccessRequest *OnePasswordRequestAccessVaultItemOperationRequestParam `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	// Retrieve the status of a 1Password access request after presenting the approval
	// link. Kernel paces checks on 1Password's schedule, timed from the first status
	// check (at once, then every 2 seconds, slowing to every 10 and 20 seconds). Each
	// call reads a fresh status, waiting up to 20 seconds for its first scheduled
	// check. If 1Password rate limits the account, it returns 429 with Retry-After.
	// After 3 minutes the approval prompt has closed; ask the owner whether they
	// approved and check once more, or invoke 1pw_create_access_request for a new
	// link. On a confirmed failed status, ask the end-user before deleting and
	// recreating the credential item for at most one new request. Do not retry an
	// uncertain dispatched request. The response contains no secret values.
	// Credentials with a customer-supplied access token also return the granted
	// references in state.access_request.resolved.
	Of1pwAccessRequestStatus *VaultItemPerformOperationParamsBody1pwAccessRequestStatus `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Fill
	// and submit an approved 1Password login in the selected browser page. The
	// 1Password extension decides whether the approved login matches the page and
	// refuses pages that don't. Supply entry_id when several entries are approved and
	// the page origin does not identify exactly one of them, and target_id when more
	// than one open page has page_url. The extension selects fields; callers cannot
	// supply selectors or secret values. Submission does not confirm website
	// authentication. Returns 409 network_telemetry_enabled without filling while the
	// browser captures network telemetry; turn it off with PATCH
	// /browsers/{id_or_name}, then retry.
	Of1pwFill *OnePasswordFillVaultItemOperationRequestParam `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Kernel
	// encountered a recoverable error while linking this 1Password account. Use this
	// action to get a new link to recover the connection. After recovery completes,
	// start a new authorization on the same item.
	Of1pwRecover *OnePasswordRecoverVaultItemOperationRequestParam `json:",inline"`
	// This field is a request body variant, only one variant field can be set. End
	// this account's 1Password connection and keep the item so it can be linked again.
	// Fills stop at once. When no other vault uses the person's connection, Kernel
	// revokes it at 1Password; if 1Password has not confirmed yet, this returns 409
	// provider_revocation_pending and Kernel keeps retrying. The account's credentials
	// stop working until it is linked again.
	Of1pwDisconnect *VaultItemPerformOperationParamsBody1pwDisconnect `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Replace
	// only the access token on a stored-token 1Password credential. Preserves its
	// integration key, request and approved references. Does not invoke 1Password or
	// retry a pending/uncertain operation. For a wallet whose grant your backend
	// refreshes, use update_access_token instead.
	Of1pwUpdateAccessToken *VaultItemPerformOperationParamsBody1pwUpdateAccessToken `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Replace
	// the stored access token on a wallet whose grant your backend refreshes, such as
	// a Link wallet imported with token_refresh=customer. The token must come from the
	// grant the wallet was imported with. Kernel stores it without contacting the
	// provider and never refreshes or revokes the grant. Call it when an operation
	// returns 409 with code access_token_rejected, then retry that operation. Existing
	// cards and pending spend requests keep their state. Requires vault write access.
	// For a stored-token 1Password credential, use 1pw_update_access_token instead.
	OfUpdateAccessToken *VaultItemPerformOperationParamsBodyUpdateAccessToken `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Invoke
	// a WebMCP tool using values from a vaulted item. The browser must be attached to
	// the item's vault. Discover the tool_ref, inputSchema, and source with GET
	// /browsers/{id_or_name}/webmcp/tools or webmcp.listTools() in the Browser REPL
	// (POST /browsers/{id_or_name}/repl) before invoking it. Input paths replace
	// existing null slots in input. Tool output is returned without redaction and may
	// include the supplied values. The tool may submit or perform other side effects.
	// Any item destination restrictions apply to the tool's top-level page and
	// registering frame (if any).
	OfWebmcpInvoke *WebmcpInvokeVaultItemOperationRequestParam `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Start
	// enrollment of a card in a connected Kernel wallet, including its first card,
	// only when the wallet advertises add_payment_method. Returns a new payment method
	// in pending_enrollment with a single-use action. Card details go directly to the
	// card vault and are never accepted by this API. With enrollment hosted (the
	// default) the action is a card_enrollment URL for the cardholder, which expires
	// after 30 minutes. With enrollment server the action is a card_ingest URL that
	// the card's issuer posts the card to from its backend, which expires after 5
	// minutes; server enrollment returns 409 when it is not configured for the
	// organization's card backend. A failed or expired enrollment does not affect the
	// wallet's other payment methods. Scoped API keys require vaults:write in addition
	// to vaults:use on this vault; otherwise the operation returns 403.
	OfAddPaymentMethod *AddPaymentMethodVaultItemOperationRequestParam `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Remove
	// one payment method from a Kernel wallet, only when the wallet advertises
	// remove_payment_method. Removal deletes the stored card and blocks new purchases,
	// fills and confirmations funded by it without affecting the wallet's other
	// payment methods; the wallet stays connected even with no payment methods left. A
	// purchase funded by the method with an unresolved outcome blocks removal with 409
	// purchase_unresolved. If the provider outcome is uncertain the method stays in
	// removal_pending and keeps refusing payments; retry the removal later. Removal is
	// not proof that a payment did not occur. Scoped API keys require vaults:write in
	// addition to vaults:use on this vault; otherwise the operation returns 403.
	OfRemovePaymentMethod *RemovePaymentMethodVaultItemOperationRequestParam `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Get the
	// Link page where the user sets up Link balance, adds money to it, and chooses an
	// approval threshold for this wallet's Link client. Kernel does not yet create
	// spend requests under that approval policy, so cards from this wallet still
	// require the user's approval even when they are paid from the balance. Available
	// on connected Link wallets. Kernel first reads Link's user info and returns 409
	// unless Link reports eligible_for_balance as true, which depends on both the user
	// and the wallet's Link client. Both amounts are suggestions the page prefills;
	// the user makes the final choice. Send only what needs to change:
	// desired_balance_amount to ask for money to be added, desired_transaction_limit
	// to set or change the threshold, or both for first-time setup.
	OfLinkBalanceSetup *LinkBalanceSetupVaultItemOperationRequestParam `json:",inline"`

	paramObj
}

func (u VaultItemPerformOperationParams) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfAuthorize,
		u.OfRestartVerification,
		u.OfConfirmTransaction,
		u.OfCollect,
		u.OfPrepareCheckout,
		u.OfFill,
		u.OfArmPasskey,
		u.OfRegisterPasskey,
		u.OfDisarmPasskey,
		u.Of1pwCreateAccessRequest,
		u.Of1pwAccessRequestStatus,
		u.Of1pwFill,
		u.Of1pwRecover,
		u.Of1pwDisconnect,
		u.Of1pwUpdateAccessToken,
		u.OfUpdateAccessToken,
		u.OfWebmcpInvoke,
		u.OfAddPaymentMethod,
		u.OfRemovePaymentMethod,
		u.OfLinkBalanceSetup)
}
func (r *VaultItemPerformOperationParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Retrieve the status of a 1Password access request after presenting the approval
// link. Kernel paces checks on 1Password's schedule, timed from the first status
// check (at once, then every 2 seconds, slowing to every 10 and 20 seconds). Each
// call reads a fresh status, waiting up to 20 seconds for its first scheduled
// check. If 1Password rate limits the account, it returns 429 with Retry-After.
// After 3 minutes the approval prompt has closed; ask the owner whether they
// approved and check once more, or invoke 1pw_create_access_request for a new
// link. On a confirmed failed status, ask the end-user before deleting and
// recreating the credential item for at most one new request. Do not retry an
// uncertain dispatched request. The response contains no secret values.
// Credentials with a customer-supplied access token also return the granted
// references in state.access_request.resolved.
//
// The property Type is required.
type VaultItemPerformOperationParamsBody1pwAccessRequestStatus struct {
	// How long to keep checking on the schedule. The call still waits for its first
	// scheduled check, at most 20 seconds, when that comes later.
	TimeoutSeconds param.Opt[int64] `json:"timeout_seconds,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "1pw_access_request_status".
	Type constant.String1pwAccessRequestStatus `json:"type" default:"1pw_access_request_status"`
	paramObj
}

func (r VaultItemPerformOperationParamsBody1pwAccessRequestStatus) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemPerformOperationParamsBody1pwAccessRequestStatus
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemPerformOperationParamsBody1pwAccessRequestStatus) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func NewVaultItemPerformOperationParamsBody1pwDisconnect() VaultItemPerformOperationParamsBody1pwDisconnect {
	return VaultItemPerformOperationParamsBody1pwDisconnect{
		Type: "1pw_disconnect",
	}
}

// End this account's 1Password connection and keep the item so it can be linked
// again. Fills stop at once. When no other vault uses the person's connection,
// Kernel revokes it at 1Password; if 1Password has not confirmed yet, this returns
// 409 provider_revocation_pending and Kernel keeps retrying. The account's
// credentials stop working until it is linked again.
//
// This struct has a constant value, construct it with
// [NewVaultItemPerformOperationParamsBody1pwDisconnect].
type VaultItemPerformOperationParamsBody1pwDisconnect struct {
	Type constant.String1pwDisconnect `json:"type" default:"1pw_disconnect"`
	paramObj
}

func (r VaultItemPerformOperationParamsBody1pwDisconnect) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemPerformOperationParamsBody1pwDisconnect
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemPerformOperationParamsBody1pwDisconnect) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Replace only the access token on a stored-token 1Password credential. Preserves
// its integration key, request and approved references. Does not invoke 1Password
// or retry a pending/uncertain operation. For a wallet whose grant your backend
// refreshes, use update_access_token instead.
//
// The properties AccessToken, Type are required.
type VaultItemPerformOperationParamsBody1pwUpdateAccessToken struct {
	AccessToken string `json:"access_token" api:"required"`
	// Optional supplied expiry. Omit to clear the old expiry.
	AccessTokenExpiresAt param.Opt[time.Time] `json:"access_token_expires_at,omitzero" format:"date-time"`
	// This field can be elided, and will marshal its zero value as
	// "1pw_update_access_token".
	Type constant.String1pwUpdateAccessToken `json:"type" default:"1pw_update_access_token"`
	paramObj
}

func (r VaultItemPerformOperationParamsBody1pwUpdateAccessToken) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemPerformOperationParamsBody1pwUpdateAccessToken
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemPerformOperationParamsBody1pwUpdateAccessToken) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Replace the stored access token on a wallet whose grant your backend refreshes,
// such as a Link wallet imported with token_refresh=customer. The token must come
// from the grant the wallet was imported with. Kernel stores it without contacting
// the provider and never refreshes or revokes the grant. Call it when an operation
// returns 409 with code access_token_rejected, then retry that operation. Existing
// cards and pending spend requests keep their state. Requires vault write access.
// For a stored-token 1Password credential, use 1pw_update_access_token instead.
//
// The properties AccessToken, Type are required.
type VaultItemPerformOperationParamsBodyUpdateAccessToken struct {
	AccessToken string `json:"access_token" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "update_access_token".
	Type constant.UpdateAccessToken `json:"type" default:"update_access_token"`
	paramObj
}

func (r VaultItemPerformOperationParamsBodyUpdateAccessToken) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemPerformOperationParamsBodyUpdateAccessToken
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemPerformOperationParamsBodyUpdateAccessToken) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VaultItemUpsertParams struct {
	IDOrName string `path:"id_or_name" api:"required" json:"-"`

	//
	// Request body variants
	//

	// This field is a request body variant, only one variant field can be set.
	OfWallet *VaultItemUpsertParamsBodyWallet `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Card
	// items are supported for Link and Kernel purchases and are required for AgentCard
	// reusable cards. Where enabled, Link and Kernel purchases can also be created as
	// payment_request items.
	OfCard *VaultItemUpsertParamsBodyCard `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Create
	// one Link or Kernel purchase under its wallet, where payment requests are enabled
	// for the organization. Kernel requests must select payment_method_id explicitly.
	OfPaymentRequest *VaultItemUpsertParamsBodyPaymentRequest `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	OfCredentialAccount *CredentialAccountVaultItemRequestParam `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Ask the
	// end-user whether to link their site credential through 1Password. If they choose
	// 1Password, connect their account and request access to a login in their own
	// non-shared vault; passkeys are not supported. If they decline or that path
	// fails, collect a Kernel-hosted credential item instead. Never automatically
	// retry an uncertain 1Password request. After an uncertain fill, inspect the page
	// to see the result of the fill. Do not use credential items for credit card data.
	// Use wallet, payment_request and card item types instead. Kernel credentials
	// declare fields and may enter pending_collection. 1Password credentials either
	// reference a connected credential_account or store a supplied access token and
	// integration key encrypted on the item. They store no login values or selectors.
	// Managed auth credentials reference a managed auth connection in the same project
	// that already has a saved credential, and read it at fill time; they store no
	// values. Repeating the original creation request returns the current item without
	// overwriting later state. A different request at the same key returns 409.
	OfCredential *CredentialVaultItemRequestParam `json:",inline"`

	paramObj
}

func (u VaultItemUpsertParams) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfWallet,
		u.OfCard,
		u.OfPaymentRequest,
		u.OfCredentialAccount,
		u.OfCredential)
}
func (r *VaultItemUpsertParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Spec, Type are required.
type VaultItemUpsertParamsBodyWallet struct {
	// AgentCard wallet. Omit provider_config to use Kernel-managed credentials, or
	// select a customer-owned configuration. Mode (sandbox vs live) is determined by
	// the selected credential; there is no per-item test flag. Without user_id,
	// creation returns a hosted enrollment action and Kernel polls until the user
	// connects. With a customer-owned provider_config, user_id imports an existing
	// connection after verifying access with the selected credentials in their sandbox
	// or live mode; no hosted enrollment is needed, even if the connected user has no
	// stored cards. With Kernel-managed credentials, user_id may only reference a user
	// already enrolled by a wallet in this organization under the same configuration.
	// The user and configuration bindings cannot be changed after creation. Import
	// validation is read-only and runs before creation: a failed validation leaves no
	// wallet or reserved key, so the user_id can be corrected and retried. Concurrent
	// imports of the same key may both validate, but create at most one wallet and
	// connected event.
	Spec VaultItemUpsertParamsBodyWalletSpecUnion `json:"spec,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "wallet".
	Type constant.Wallet `json:"type" default:"wallet"`
	paramObj
}

func (r VaultItemUpsertParamsBodyWallet) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemUpsertParamsBodyWallet
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemUpsertParamsBodyWallet) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type VaultItemUpsertParamsBodyWalletSpecUnion struct {
	OfLink      *VaultItemUpsertParamsBodyWalletSpecLink      `json:",omitzero,inline"`
	OfAgentcard *VaultItemUpsertParamsBodyWalletSpecAgentcard `json:",omitzero,inline"`
	OfKernel    *KernelWalletVaultItemSpecParam               `json:",omitzero,inline"`
	OfShopPay   *ShopPayWalletVaultItemSpecParam              `json:",omitzero,inline"`
	OfVgs       *VgsWalletVaultItemSpecParam                  `json:",omitzero,inline"`
	paramUnion
}

func (u VaultItemUpsertParamsBodyWalletSpecUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfLink,
		u.OfAgentcard,
		u.OfKernel,
		u.OfShopPay,
		u.OfVgs)
}
func (u *VaultItemUpsertParamsBodyWalletSpecUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *VaultItemUpsertParamsBodyWalletSpecUnion) asAny() any {
	if !param.IsOmitted(u.OfLink) {
		return u.OfLink
	} else if !param.IsOmitted(u.OfAgentcard) {
		return u.OfAgentcard
	} else if !param.IsOmitted(u.OfKernel) {
		return u.OfKernel
	} else if !param.IsOmitted(u.OfShopPay) {
		return u.OfShopPay
	} else if !param.IsOmitted(u.OfVgs) {
		return u.OfVgs
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u VaultItemUpsertParamsBodyWalletSpecUnion) GetUserID() *string {
	if vt := u.OfAgentcard; vt != nil && vt.UserID.Valid() {
		return &vt.UserID.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u VaultItemUpsertParamsBodyWalletSpecUnion) GetProvider() *string {
	if vt := u.OfLink; vt != nil {
		return (*string)(&vt.Provider)
	} else if vt := u.OfAgentcard; vt != nil {
		return (*string)(&vt.Provider)
	} else if vt := u.OfKernel; vt != nil {
		return (*string)(&vt.Provider)
	} else if vt := u.OfShopPay; vt != nil {
		return (*string)(&vt.Provider)
	} else if vt := u.OfVgs; vt != nil {
		return (*string)(&vt.Provider)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u VaultItemUpsertParamsBodyWalletSpecUnion) GetAuthorization() (res vaultItemUpsertParamsBodyWalletSpecUnionAuthorization) {
	if vt := u.OfLink; vt != nil {
		res.any = vt.Authorization.asAny()
	} else if vt := u.OfShopPay; vt != nil {
		res.any = &vt.Authorization
	}
	return
}

// Can have the runtime types
// [*VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInput],
// [*VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInput],
// [*ShopPayWalletVaultItemSpecAuthorizationParam]
type vaultItemUpsertParamsBodyWalletSpecUnionAuthorization struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *kernel.VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInput:
//	case *kernel.VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInput:
//	case *kernel.ShopPayWalletVaultItemSpecAuthorizationParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u vaultItemUpsertParamsBodyWalletSpecUnionAuthorization) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u vaultItemUpsertParamsBodyWalletSpecUnionAuthorization) GetTokens() *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputTokens {
	switch vt := u.any.(type) {
	case *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnion:
		return vt.GetTokens()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u vaultItemUpsertParamsBodyWalletSpecUnionAuthorization) GetTokenRefresh() *string {
	switch vt := u.any.(type) {
	case *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnion:
		return vt.GetTokenRefresh()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u vaultItemUpsertParamsBodyWalletSpecUnionAuthorization) GetMethod() *string {
	switch vt := u.any.(type) {
	case *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnion:
		return vt.GetMethod()
	case *ShopPayWalletVaultItemSpecAuthorizationParam:
		return (*string)(&vt.Method)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u vaultItemUpsertParamsBodyWalletSpecUnionAuthorization) GetClient() (res vaultItemUpsertParamsBodyWalletSpecUnionAuthorizationClient) {
	switch vt := u.any.(type) {
	case *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnion:
		res.any = vt.GetClient()
	case *ShopPayWalletVaultItemSpecAuthorizationParam:
		res.any = &vt.Client
	}
	return res
}

// Can have the runtime types
// [*VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInputClient],
// [*VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClient],
// [*ShopPayWalletVaultItemSpecAuthorizationClientParam]
type vaultItemUpsertParamsBodyWalletSpecUnionAuthorizationClient struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *kernel.VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInputClient:
//	case *kernel.VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClient:
//	case *kernel.ShopPayWalletVaultItemSpecAuthorizationClientParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u vaultItemUpsertParamsBodyWalletSpecUnionAuthorizationClient) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u vaultItemUpsertParamsBodyWalletSpecUnionAuthorizationClient) GetProviderConfig() *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClientProviderConfig {
	switch vt := u.any.(type) {
	case *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClient:
		return &vt.ProviderConfig
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u vaultItemUpsertParamsBodyWalletSpecUnionAuthorizationClient) GetType() *string {
	switch vt := u.any.(type) {
	case *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInputClient:
		return (*string)(&vt.Type)
	case *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClient:
		return (*string)(&vt.Type)
	case *ShopPayWalletVaultItemSpecAuthorizationClientParam:
		return (*string)(&vt.Type)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u VaultItemUpsertParamsBodyWalletSpecUnion) GetProviderConfig() (res vaultItemUpsertParamsBodyWalletSpecUnionProviderConfig) {
	if vt := u.OfAgentcard; vt != nil {
		res.any = &vt.ProviderConfig
	} else if vt := u.OfVgs; vt != nil {
		res.any = &vt.ProviderConfig
	}
	return
}

// Can have the runtime types
// [*VaultItemUpsertParamsBodyWalletSpecAgentcardProviderConfig],
// [*VgsWalletVaultItemSpecProviderConfigParam]
type vaultItemUpsertParamsBodyWalletSpecUnionProviderConfig struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *kernel.VaultItemUpsertParamsBodyWalletSpecAgentcardProviderConfig:
//	case *kernel.VgsWalletVaultItemSpecProviderConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u vaultItemUpsertParamsBodyWalletSpecUnionProviderConfig) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u vaultItemUpsertParamsBodyWalletSpecUnionProviderConfig) GetID() *string {
	switch vt := u.any.(type) {
	case *VaultItemUpsertParamsBodyWalletSpecAgentcardProviderConfig:
		return paramutil.AddrIfPresent(vt.ID)
	case *VgsWalletVaultItemSpecProviderConfigParam:
		return paramutil.AddrIfPresent(vt.ID)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u vaultItemUpsertParamsBodyWalletSpecUnionProviderConfig) GetName() *string {
	switch vt := u.any.(type) {
	case *VaultItemUpsertParamsBodyWalletSpecAgentcardProviderConfig:
		return paramutil.AddrIfPresent(vt.Name)
	case *VgsWalletVaultItemSpecProviderConfigParam:
		return paramutil.AddrIfPresent(vt.Name)
	}
	return nil
}

func init() {
	apijson.RegisterUnion[VaultItemUpsertParamsBodyWalletSpecUnion](
		"provider",
		apijson.Discriminator[VaultItemUpsertParamsBodyWalletSpecLink]("link"),
		apijson.Discriminator[VaultItemUpsertParamsBodyWalletSpecAgentcard]("agentcard"),
		apijson.Discriminator[KernelWalletVaultItemSpecParam]("kernel"),
		apijson.Discriminator[ShopPayWalletVaultItemSpecParam]("shop_pay"),
		apijson.Discriminator[VgsWalletVaultItemSpecParam]("vgs"),
	)
}

// The properties Authorization, Provider are required.
type VaultItemUpsertParamsBodyWalletSpecLink struct {
	// Kernel starts and completes the user's Link authorization flow.
	Authorization VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnion `json:"authorization,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "link".
	Provider constant.Link `json:"provider" default:"link"`
	paramObj
}

func (r VaultItemUpsertParamsBodyWalletSpecLink) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemUpsertParamsBodyWalletSpecLink
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemUpsertParamsBodyWalletSpecLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnion struct {
	OfVaultItemUpsertsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInput *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInput `json:",omitzero,inline"`
	OfVaultItemUpsertsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInput      *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInput      `json:",omitzero,inline"`
	paramUnion
}

func (u VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfVaultItemUpsertsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInput, u.OfVaultItemUpsertsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInput)
}
func (u *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnion) asAny() any {
	if !param.IsOmitted(u.OfVaultItemUpsertsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInput) {
		return u.OfVaultItemUpsertsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInput
	} else if !param.IsOmitted(u.OfVaultItemUpsertsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInput) {
		return u.OfVaultItemUpsertsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInput
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnion) GetTokens() *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputTokens {
	if vt := u.OfVaultItemUpsertsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInput; vt != nil {
		return &vt.Tokens
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnion) GetTokenRefresh() *string {
	if vt := u.OfVaultItemUpsertsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInput; vt != nil {
		return &vt.TokenRefresh
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnion) GetMethod() *string {
	if vt := u.OfVaultItemUpsertsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInput; vt != nil {
		return (*string)(&vt.Method)
	} else if vt := u.OfVaultItemUpsertsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInput; vt != nil {
		return (*string)(&vt.Method)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnion) GetClient() (res vaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnionClient) {
	if vt := u.OfVaultItemUpsertsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInput; vt != nil {
		res.any = &vt.Client
	} else if vt := u.OfVaultItemUpsertsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInput; vt != nil {
		res.any = &vt.Client
	}
	return
}

// Can have the runtime types
// [*VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInputClient],
// [*VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClient]
type vaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnionClient struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *kernel.VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInputClient:
//	case *kernel.VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClient:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u vaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnionClient) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u vaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnionClient) GetProviderConfig() *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClientProviderConfig {
	switch vt := u.any.(type) {
	case *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClient:
		return &vt.ProviderConfig
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u vaultItemUpsertParamsBodyWalletSpecLinkAuthorizationUnionClient) GetType() *string {
	switch vt := u.any.(type) {
	case *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInputClient:
		return (*string)(&vt.Type)
	case *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClient:
		return (*string)(&vt.Type)
	}
	return nil
}

// Kernel starts and completes the user's Link authorization flow.
//
// The properties Client, Method are required.
type VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInput struct {
	Client VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInputClient `json:"client,omitzero" api:"required"`
	// Any of "oauth".
	Method string `json:"method,omitzero" api:"required"`
	paramObj
}

func (r VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInput) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInput](
		"method", "oauth",
	)
}

// The property Type is required.
type VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInputClient struct {
	// Any of "kernel_managed".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInputClient) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInputClient
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInputClient) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationKernelManagedLinkAuthorizationInputClient](
		"type", "kernel_managed",
	)
}

// The customer's backend completes Link OAuth and supplies the resulting tokens.
// For a new wallet, Kernel verifies the access token can access Link payment
// methods without consuming or rotating the refresh token. Valid access creates a
// wallet with state.status=connected. An expired, invalid, revoked, or
// insufficiently scoped access token returns 400 and no wallet is created. Refresh
// expired tokens in your backend before importing them. A failed import does not
// modify existing wallets. By default (token_refresh=kernel), Kernel owns
// subsequent refresh-token rotation after a successful import; the customer must
// stop refreshing this grant. With token_refresh=customer, send only the access
// token: your backend keeps the refresh token and rotates the grant, and Kernel
// never refreshes or revokes it. When Link rejects the stored access token, any
// operation that reaches Link, such as creating, authorizing or filling a card,
// returns 409 with code access_token_rejected without contacting Link again. Push
// a fresh access token with the wallet's update_access_token operation, then retry
// the operation. The remainder of this description applies to
// token_refresh=kernel. With token_refresh=kernel, Kernel owns subsequent
// refresh-token rotation; the customer must stop refreshing this grant. Import
// does not verify the refresh token: if it or the configured client credentials
// are rejected during a later refresh, the imported wallet becomes degraded. An
// unknown refresh outcome also leaves it degraded; Kernel does not retry a refresh
// token that may already have been consumed. There is no in-place reauthorization
// operation for an imported wallet. If this imported wallet's credentials become
// unusable, obtain a fresh Link OAuth grant in your backend and create a wallet
// under a NEW wallet key. Use the new wallet for NEW cards and payments, not to
// retry an old payment whose outcome is uncertain. This does not replace the old
// grant, rebind existing cards, or resolve their payment outcomes. Retain the old
// wallet and its cards while reconciling any uncertain payments with the provider
// or support. Do not repeat an uncertain payment on the new wallet, and do not
// treat deletion as evidence that it did not execute. Deletion of the old wallet
// can remain blocked by unresolved child cards. Repeating a create for the same
// item key and non-secret spec returns the existing wallet without replacing
// tokens, even if they have rotated or the wallet needs reconnection. ID and name
// references resolving to the same config are equivalent. A different config or
// non-secret spec returns 409. This create operation does not replace an existing
// grant.
//
// The properties Client, Method, Tokens are required.
type VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInput struct {
	Client VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClient `json:"client,omitzero" api:"required"`
	// Any of "oauth".
	Method string `json:"method,omitzero" api:"required"`
	// Send the tokens from your backend. Supply a currently valid access token. With
	// token_refresh=kernel, also send the refresh token from the same Link grant under
	// the referenced client; Kernel refreshes when needed after import and uses the
	// expiry returned by Link for subsequent tokens. With token_refresh=customer, omit
	// the refresh token. Tokens are never returned in wallet responses, events, or
	// logs.
	Tokens VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputTokens `json:"tokens,omitzero" api:"required"`
	// Who refreshes an imported Link grant. kernel (default) means Kernel holds and
	// rotates the refresh token. customer means your backend keeps the refresh token
	// and replaces the access token with update_access_token; Kernel never refreshes
	// or revokes the grant. Fixed at wallet creation.
	//
	// Any of "kernel", "customer".
	TokenRefresh string `json:"token_refresh,omitzero"`
	paramObj
}

func (r VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInput) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInput](
		"method", "oauth",
	)
	apijson.RegisterFieldValidator[VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInput](
		"token_refresh", "kernel", "customer",
	)
}

// The properties ProviderConfig, Type are required.
type VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClient struct {
	// Select a provider config by ID or name. Responses return the ID. Renaming a
	// config does not change existing wallet bindings; an item cannot switch to a
	// different config after creation.
	ProviderConfig VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClientProviderConfig `json:"provider_config,omitzero" api:"required"`
	// Any of "customer_managed".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClient) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClient
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClient) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClient](
		"type", "customer_managed",
	)
}

// Select a provider config by ID or name. Responses return the ID. Renaming a
// config does not change existing wallet bindings; an item cannot switch to a
// different config after creation.
type VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClientProviderConfig struct {
	ID   param.Opt[string] `json:"id,omitzero"`
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClientProviderConfig) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClientProviderConfig
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputClientProviderConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Send the tokens from your backend. Supply a currently valid access token. With
// token_refresh=kernel, also send the refresh token from the same Link grant under
// the referenced client; Kernel refreshes when needed after import and uses the
// expiry returned by Link for subsequent tokens. With token_refresh=customer, omit
// the refresh token. Tokens are never returned in wallet responses, events, or
// logs.
//
// The property AccessToken is required.
type VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputTokens struct {
	AccessToken string `json:"access_token" api:"required"`
	// Required with token_refresh=kernel; rejected with token_refresh=customer.
	RefreshToken param.Opt[string] `json:"refresh_token,omitzero"`
	paramObj
}

func (r VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputTokens) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputTokens
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemUpsertParamsBodyWalletSpecLinkAuthorizationImportedLinkAuthorizationInputTokens) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AgentCard wallet. Omit provider_config to use Kernel-managed credentials, or
// select a customer-owned configuration. Mode (sandbox vs live) is determined by
// the selected credential; there is no per-item test flag. Without user_id,
// creation returns a hosted enrollment action and Kernel polls until the user
// connects. With a customer-owned provider_config, user_id imports an existing
// connection after verifying access with the selected credentials in their sandbox
// or live mode; no hosted enrollment is needed, even if the connected user has no
// stored cards. With Kernel-managed credentials, user_id may only reference a user
// already enrolled by a wallet in this organization under the same configuration.
// The user and configuration bindings cannot be changed after creation. Import
// validation is read-only and runs before creation: a failed validation leaves no
// wallet or reserved key, so the user_id can be corrected and retried. Concurrent
// imports of the same key may both validate, but create at most one wallet and
// connected event.
//
// The property Provider is required.
type VaultItemUpsertParamsBodyWalletSpecAgentcard struct {
	UserID param.Opt[string] `json:"user_id,omitzero"`
	// Select an AgentCard configuration. The wallet's configuration cannot be changed
	// after creation.
	ProviderConfig VaultItemUpsertParamsBodyWalletSpecAgentcardProviderConfig `json:"provider_config,omitzero"`
	// This field can be elided, and will marshal its zero value as "agentcard".
	Provider constant.Agentcard `json:"provider" default:"agentcard"`
	paramObj
}

func (r VaultItemUpsertParamsBodyWalletSpecAgentcard) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemUpsertParamsBodyWalletSpecAgentcard
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemUpsertParamsBodyWalletSpecAgentcard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Select an AgentCard configuration. The wallet's configuration cannot be changed
// after creation.
type VaultItemUpsertParamsBodyWalletSpecAgentcardProviderConfig struct {
	ID   param.Opt[string] `json:"id,omitzero"`
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r VaultItemUpsertParamsBodyWalletSpecAgentcardProviderConfig) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemUpsertParamsBodyWalletSpecAgentcardProviderConfig
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemUpsertParamsBodyWalletSpecAgentcardProviderConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Card items are supported for Link and Kernel purchases and are required for
// AgentCard reusable cards. Where enabled, Link and Kernel purchases can also be
// created as payment_request items.
//
// The properties Spec, Type are required.
type VaultItemUpsertParamsBodyCard struct {
	// Live Link card request. Test-mode card creation is not supported. The spec can
	// be changed with PATCH until the card is authorized at a checkout. Authorize it
	// with the browser at final checkout: Kernel inspects the checkout through WebMCP
	// and internally chooses a merchant-bound Link Pay Token when supported or a
	// virtual card otherwise. Callers do not choose how the credential is delivered;
	// after authorize, state.credential_type reports it.
	Spec CardVaultItemSpecUnionParam `json:"spec,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "card".
	Type constant.Card `json:"type" default:"card"`
	paramObj
}

func (r VaultItemUpsertParamsBodyCard) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemUpsertParamsBodyCard
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemUpsertParamsBodyCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Create one Link or Kernel purchase under its wallet, where payment requests are
// enabled for the organization. Kernel requests must select payment_method_id
// explicitly.
//
// The properties Spec, Type are required.
type VaultItemUpsertParamsBodyPaymentRequest struct {
	// Live Link card request. Test-mode card creation is not supported. The spec can
	// be changed with PATCH until the card is authorized at a checkout. Authorize it
	// with the browser at final checkout: Kernel inspects the checkout through WebMCP
	// and internally chooses a merchant-bound Link Pay Token when supported or a
	// virtual card otherwise. Callers do not choose how the credential is delivered;
	// after authorize, state.credential_type reports it.
	Spec PaymentRequestVaultItemSpecUnionParam `json:"spec,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "payment_request".
	Type constant.PaymentRequest `json:"type" default:"payment_request"`
	paramObj
}

func (r VaultItemUpsertParamsBodyPaymentRequest) MarshalJSON() (data []byte, err error) {
	type shadow VaultItemUpsertParamsBodyPaymentRequest
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VaultItemUpsertParamsBodyPaymentRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
