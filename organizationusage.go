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
	"github.com/kernel/kernel-go-sdk/packages/respjson"
)

// Read and manage organization-level limits.
//
// OrganizationUsageService contains methods and other services that help with
// interacting with the kernel API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewOrganizationUsageService] method instead.
type OrganizationUsageService struct {
	Options []option.RequestOption
}

// NewOrganizationUsageService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewOrganizationUsageService(opts ...option.RequestOption) (r OrganizationUsageService) {
	r = OrganizationUsageService{}
	r.Options = opts
	return
}

// Get month-to-date organization usage, gross and net spend, active credits, meter
// breakdown, and organization spending-cap status. Usage and credit figures are
// cached for up to 5 minutes; spending cap settings and reached status are read
// live. Project-scoped credentials cannot access organization-wide usage.
func (r *OrganizationUsageService) Get(ctx context.Context, opts ...option.RequestOption) (res *OrgUsage, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "org/usage"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Month-to-date organization usage, spend, credits, and spending-cap status.
type OrgUsage struct {
	// Timestamp when usage and credit figures were fetched from billing. Usage and
	// credit figures are cached for up to 5 minutes (contract rates refresh hourly and
	// may be served stale for up to 24 hours if refresh fails); spending cap
	// configuration and reached status are read live.
	AsOf time.Time `json:"as_of" api:"required" format:"date-time"`
	// Active credit balance for the current billing period.
	Credits UsageCredits `json:"credits" api:"required"`
	// Total month-to-date gross usage spend across all meters before credits,
	// formatted as a decimal string. Excludes fixed subscription fees, taxes, and
	// invoice adjustments.
	GrossSpendUsd string `json:"gross_spend_usd" api:"required"`
	// Month-to-date usage and gross spend broken down by meter.
	Meters []UsageMeter `json:"meters" api:"required"`
	// Month-to-date out-of-pocket usage spend after subtracting credits applied to
	// this billing period's invoices, formatted as a decimal string.
	NetSpendUsd string `json:"net_spend_usd" api:"required"`
	// Current UTC month-to-date billing period.
	Period UsagePeriod `json:"period" api:"required"`
	// Configured monthly spending cap and current progress toward it.
	SpendingCap SpendingCapStatus `json:"spending_cap" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsOf          respjson.Field
		Credits       respjson.Field
		GrossSpendUsd respjson.Field
		Meters        respjson.Field
		NetSpendUsd   respjson.Field
		Period        respjson.Field
		SpendingCap   respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrgUsage) RawJSON() string { return r.JSON.raw }
func (r *OrgUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configured monthly spending cap and current progress toward it.
type SpendingCapStatus struct {
	// Configured monthly spending cap in USD, formatted as a decimal string.
	LimitUsd string `json:"limit_usd" api:"required"`
	// Percentage of the spending cap consumed. May exceed 100 if usage accrued while
	// enforcement took effect.
	PercentUsed float64 `json:"percent_used" api:"required"`
	// Whether this spending cap has been reached in the current billing period. When
	// true, billable write operations are blocked until the cap is increased or the
	// next UTC month begins.
	Reached bool `json:"reached" api:"required"`
	// Timestamp when the cap was reached in the current billing period, or null if not
	// reached.
	ReachedAt time.Time `json:"reached_at" api:"required" format:"date-time"`
	// Current month-to-date USD spend counted against this cap (gross usage spend
	// minus the cap's configured credit offset for organization caps, matching
	// spending-cap alert enforcement; gross usage spend for project caps), formatted
	// as a decimal string.
	UsedUsd string `json:"used_usd" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		LimitUsd    respjson.Field
		PercentUsed respjson.Field
		Reached     respjson.Field
		ReachedAt   respjson.Field
		UsedUsd     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SpendingCapStatus) RawJSON() string { return r.JSON.raw }
func (r *SpendingCapStatus) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Active credit balance for the current billing period.
type UsageCredits struct {
	// Total USD credit allowance active for the current period
	// (`used_usd + remaining_usd`), formatted as a decimal string.
	AllowanceUsd string `json:"allowance_usd" api:"required"`
	// Remaining active USD credit balance, formatted as a decimal string.
	RemainingUsd string `json:"remaining_usd" api:"required"`
	// Cumulative USD credits consumed across active credit grants' lifespans,
	// formatted as a decimal string. For multi-month grants this includes draws from
	// prior billing periods, so `gross_spend_usd - net_spend_usd` (which deducts only
	// credits applied to this period's invoices) may be smaller than
	// `credits.used_usd`.
	UsedUsd string `json:"used_usd" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AllowanceUsd respjson.Field
		RemainingUsd respjson.Field
		UsedUsd      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UsageCredits) RawJSON() string { return r.JSON.raw }
func (r *UsageCredits) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Month-to-date usage and gross spend for a single billable meter.
type UsageMeter struct {
	// Billable meter identifier.
	//
	// Any of "browser_uptime", "browser_uptime_gpu", "invocations".
	Meter UsageMeterMeter `json:"meter" api:"required"`
	// Total metered quantity accrued during the period.
	Quantity float64 `json:"quantity" api:"required"`
	// Gross USD spend for this meter before credits, formatted as a decimal string.
	SpendUsd string `json:"spend_usd" api:"required"`
	// Unit of measurement for `quantity`.
	//
	// Any of "gb_seconds".
	Unit UsageMeterUnit `json:"unit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Meter       respjson.Field
		Quantity    respjson.Field
		SpendUsd    respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UsageMeter) RawJSON() string { return r.JSON.raw }
func (r *UsageMeter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Billable meter identifier.
type UsageMeterMeter string

const (
	UsageMeterMeterBrowserUptime    UsageMeterMeter = "browser_uptime"
	UsageMeterMeterBrowserUptimeGPU UsageMeterMeter = "browser_uptime_gpu"
	UsageMeterMeterInvocations      UsageMeterMeter = "invocations"
)

// Unit of measurement for `quantity`.
type UsageMeterUnit string

const (
	UsageMeterUnitGBSeconds UsageMeterUnit = "gb_seconds"
)

// Current UTC month-to-date billing period.
type UsagePeriod struct {
	// Exclusive end of the current UTC billing period (first of the next month at
	// 00:00:00Z).
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Inclusive start of the current UTC billing period (first of the month at
	// 00:00:00Z).
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		End         respjson.Field
		Start       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UsagePeriod) RawJSON() string { return r.JSON.raw }
func (r *UsagePeriod) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
