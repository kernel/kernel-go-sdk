// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package kernel

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/kernel/kernel-go-sdk/internal/apijson"
	"github.com/kernel/kernel-go-sdk/internal/requestconfig"
	"github.com/kernel/kernel-go-sdk/option"
	"github.com/kernel/kernel-go-sdk/packages/respjson"
)

// Create and manage projects for resource isolation within an organization.
//
// ProjectUsageService contains methods and other services that help with
// interacting with the kernel API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewProjectUsageService] method instead.
type ProjectUsageService struct {
	Options []option.RequestOption
}

// NewProjectUsageService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewProjectUsageService(opts ...option.RequestOption) (r ProjectUsageService) {
	r = ProjectUsageService{}
	r.Options = opts
	return
}

// Get month-to-date gross usage spend, meter breakdown, and spending-cap status
// for a project. Usage figures are cached for up to 5 minutes; spending cap
// settings and reached status are read live.
func (r *ProjectUsageService) Get(ctx context.Context, idOrName string, opts ...option.RequestOption) (res *ProjectUsage, err error) {
	opts = slices.Concat(r.Options, opts)
	if idOrName == "" {
		err = errors.New("missing required id_or_name parameter")
		return nil, err
	}
	path := fmt.Sprintf("org/projects/%s/usage", idOrName)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Month-to-date project usage, spend, and spending-cap status.
type ProjectUsage struct {
	// Timestamp when usage figures were fetched from billing. Usage figures are cached
	// for up to 5 minutes (contract rates refresh hourly and may be served stale for
	// up to 24 hours if refresh fails); spending cap configuration and reached status
	// are read live.
	AsOf time.Time `json:"as_of" api:"required" format:"date-time"`
	// Total month-to-date gross usage spend attributed to this project across all
	// meters before organization credits, formatted as a decimal string.
	GrossSpendUsd string `json:"gross_spend_usd" api:"required"`
	// Month-to-date project usage and gross spend broken down by meter.
	Meters []UsageMeter `json:"meters" api:"required"`
	// Whether the organization-wide spending cap has been reached in the current
	// billing period. When true, billable write operations in this project are blocked
	// even if the project cap is not reached.
	OrgSpendingCapReached bool `json:"org_spending_cap_reached" api:"required"`
	// Current UTC month-to-date billing period.
	Period UsagePeriod `json:"period" api:"required"`
	// Resolved project ID.
	ProjectID string `json:"project_id" api:"required"`
	// Configured monthly spending cap and current progress toward it.
	SpendingCap SpendingCapStatus `json:"spending_cap" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsOf                  respjson.Field
		GrossSpendUsd         respjson.Field
		Meters                respjson.Field
		OrgSpendingCapReached respjson.Field
		Period                respjson.Field
		ProjectID             respjson.Field
		SpendingCap           respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProjectUsage) RawJSON() string { return r.JSON.raw }
func (r *ProjectUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
