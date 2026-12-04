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

// Discover report types and submit typed reports against tasks.
//
// ReportService contains methods and other services that help with interacting
// with the kernel API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewReportService] method instead.
type ReportService struct {
	Options []option.RequestOption
}

// NewReportService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewReportService(opts ...option.RequestOption) (r ReportService) {
	r = ReportService{}
	r.Options = opts
	return
}

// Submit a typed report against a task. The data is validated against the report
// type's schema; a validation failure returns 400 with one detail per invalid
// field. A task can have at most 500 reports.
func (r *ReportService) New(ctx context.Context, body ReportNewParams, opts ...option.RequestOption) (res *Report, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "reports"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve a report.
func (r *ReportService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *Report, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("reports/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List a task's reports in the order they were submitted, oldest first.
func (r *ReportService) List(ctx context.Context, query ReportListParams, opts ...option.RequestOption) (res *pagination.OffsetPagination[Report], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "reports"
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

// List a task's reports in the order they were submitted, oldest first.
func (r *ReportService) ListAutoPaging(ctx context.Context, query ReportListParams, opts ...option.RequestOption) *pagination.OffsetPaginationAutoPager[Report] {
	return pagination.NewOffsetPaginationAutoPager(r.List(ctx, query, opts...))
}

// Aggregate reports of one type, grouped by fields of their data. Results come
// from exported analytics data, which lags by about 75 minutes, so recently
// submitted reports may not be included yet. Tasks with no matching report do not
// appear, and with count_distinct a task can be counted in more than one group. A
// query that runs for more than 10 seconds returns 422 with code query_timeout.
// Requires tasks:read on the whole project.
func (r *ReportService) Query(ctx context.Context, body ReportQueryParams, opts ...option.RequestOption) (res *ReportQueryResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "reports/query"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// A typed, schema-validated report an agent submitted against a task. Reports are
// immutable.
type Report struct {
	// Unique identifier for the report
	ID string `json:"id" api:"required"`
	// When the report was submitted
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Report data, matching the report type's schema
	Data map[string]any `json:"data" api:"required"`
	// When the reported event happened
	OccurredAt time.Time `json:"occurred_at" api:"required" format:"date-time"`
	// Version of the report type's schema that data was validated against
	SchemaVersion int64 `json:"schema_version" api:"required"`
	// ID of the task the report belongs to
	TaskID string `json:"task_id" api:"required"`
	// Report type name
	Type string `json:"type" api:"required"`
	// ID of the browser the report was observed in, if any
	SessionID string `json:"session_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		CreatedAt     respjson.Field
		Data          respjson.Field
		OccurredAt    respjson.Field
		SchemaVersion respjson.Field
		TaskID        respjson.Field
		Type          respjson.Field
		SessionID     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Report) RawJSON() string { return r.JSON.raw }
func (r *Report) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ReportQueryResponse struct {
	Groups []ReportQueryResponseGroup `json:"groups" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Groups      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ReportQueryResponse) RawJSON() string { return r.JSON.raw }
func (r *ReportQueryResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ReportQueryResponseGroup struct {
	// Value of each group_by field for this group, such as {"data.symptom":"captcha"};
	// null when reports lack the field.
	Key map[string]any `json:"key" api:"required"`
	// The aggregate for this group.
	Value float64 `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Key         respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ReportQueryResponseGroup) RawJSON() string { return r.JSON.raw }
func (r *ReportQueryResponseGroup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ReportNewParams struct {
	// Report data. It must match the schema of the report type's version and encode to
	// at most 16 KB of JSON.
	Data map[string]any `json:"data,omitzero" api:"required"`
	// ID of the task to report against.
	TaskID string `json:"task_id" api:"required"`
	// Report type name. List report types to see the available types and their
	// schemas.
	Type string `json:"type" api:"required"`
	// When the reported event happened. Defaults to the time the report is submitted.
	// Must be no more than 5 minutes in the future or 30 days in the past.
	OccurredAt param.Opt[time.Time] `json:"occurred_at,omitzero" format:"date-time"`
	// Version of the report type's schema to validate data against. Defaults to the
	// type's latest version, which the response returns.
	SchemaVersion param.Opt[int64] `json:"schema_version,omitzero"`
	// ID of the browser the report was observed in. It must belong to the task's
	// project; deleted browsers are accepted. The browser is linked to the task if it
	// is not already.
	SessionID param.Opt[string] `json:"session_id,omitzero"`
	paramObj
}

func (r ReportNewParams) MarshalJSON() (data []byte, err error) {
	type shadow ReportNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ReportNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ReportListParams struct {
	// Task whose reports to list.
	TaskID string `query:"task_id" api:"required" json:"-"`
	// Limit the number of reports to return.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Offset the number of reports to return.
	Offset param.Opt[int64] `query:"offset,omitzero" json:"-"`
	// Only return reports of this type.
	Type param.Opt[string] `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ReportListParams]'s query parameters as `url.Values`.
func (r ReportListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ReportQueryParams struct {
	// The value computed for each group.
	Aggregate ReportQueryParamsAggregate `json:"aggregate,omitzero" api:"required"`
	// Fields of the report data to group by, such as data.symptom. Enums, numbers,
	// booleans and strings of at most 255 characters can be grouped by. A report
	// without a field groups under null.
	GroupBy []string `json:"group_by,omitzero" api:"required"`
	// Include reports that occurred at or after this time.
	OccurredAfter time.Time `json:"occurred_after" api:"required" format:"date-time"`
	// Include reports that occurred before this time. At most 30 days after
	// occurred_after.
	OccurredBefore time.Time `json:"occurred_before" api:"required" format:"date-time"`
	// Report type to query.
	Type string `json:"type" api:"required"`
	// Maximum number of groups to return, largest value first.
	Limit param.Opt[int64] `json:"limit,omitzero"`
	// Schema version to query. Fields are checked against this version's schema and
	// only reports submitted with it are included. Defaults to the type's latest
	// version.
	SchemaVersion param.Opt[int64] `json:"schema_version,omitzero"`
	// Exact matches on fields of the report data, keyed by field, such as
	// {"data.site":"booking.com"}. Reports without the field do not match.
	Filters map[string]ReportQueryParamsFilterUnion `json:"filters,omitzero"`
	// Only include reports whose task matches every filter given.
	TaskFilter ReportQueryParamsTaskFilter `json:"task_filter,omitzero"`
	paramObj
}

func (r ReportQueryParams) MarshalJSON() (data []byte, err error) {
	type shadow ReportQueryParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ReportQueryParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The value computed for each group.
//
// The property Operation is required.
type ReportQueryParamsAggregate struct {
	// count counts reports; count_distinct counts distinct task_id values; sum and avg
	// aggregate a numeric field of the report data, leaving out reports without it.
	//
	// Any of "count", "count_distinct", "sum", "avg".
	Operation string `json:"operation,omitzero" api:"required"`
	// Optional for count, where it can only be id. task_id for count_distinct, or a
	// numeric data field such as data.expected_amount.minor_units for sum and avg.
	Field param.Opt[string] `json:"field,omitzero"`
	paramObj
}

func (r ReportQueryParamsAggregate) MarshalJSON() (data []byte, err error) {
	type shadow ReportQueryParamsAggregate
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ReportQueryParamsAggregate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ReportQueryParamsAggregate](
		"operation", "count", "count_distinct", "sum", "avg",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ReportQueryParamsFilterUnion struct {
	OfString param.Opt[string]  `json:",omitzero,inline"`
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfBool   param.Opt[bool]    `json:",omitzero,inline"`
	paramUnion
}

func (u ReportQueryParamsFilterUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfFloat, u.OfBool)
}
func (u *ReportQueryParamsFilterUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *ReportQueryParamsFilterUnion) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfFloat) {
		return &u.OfFloat.Value
	} else if !param.IsOmitted(u.OfBool) {
		return &u.OfBool.Value
	}
	return nil
}

// Only include reports whose task matches every filter given.
type ReportQueryParamsTaskFilter struct {
	// Only tasks that started at or after this time.
	StartedAfter param.Opt[time.Time] `json:"started_after,omitzero" format:"date-time"`
	// Only tasks that started before this time.
	StartedBefore param.Opt[time.Time] `json:"started_before,omitzero" format:"date-time"`
	// Only tasks linked to at least one of these browsers.
	BrowserIDs []string `json:"browser_ids,omitzero"`
	// Task metadata entries the task must have, with these exact values.
	Metadata map[string]string `json:"metadata,omitzero"`
	paramObj
}

func (r ReportQueryParamsTaskFilter) MarshalJSON() (data []byte, err error) {
	type shadow ReportQueryParamsTaskFilter
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ReportQueryParamsTaskFilter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
