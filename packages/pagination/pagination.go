// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package pagination

import (
	"net/http"
	"strconv"

	"github.com/kernel/kernel-go-sdk/internal/apijson"
	"github.com/kernel/kernel-go-sdk/internal/requestconfig"
	"github.com/kernel/kernel-go-sdk/option"
	"github.com/kernel/kernel-go-sdk/packages/param"
	"github.com/kernel/kernel-go-sdk/packages/respjson"
)

// aliased to make [param.APIUnion] private when embedding
type paramUnion = param.APIUnion

// aliased to make [param.APIObject] private when embedding
type paramObj = param.APIObject

type PageTokenPagination[T any] struct {
	Items []T `json:",inline"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r PageTokenPagination[T]) RawJSON() string { return r.JSON.raw }
func (r *PageTokenPagination[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *PageTokenPagination[T]) GetNextPage() (res *PageTokenPagination[T], err error) {
	next := r.res.Header.Get("X-Next-Page-Token")
	if len(next) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	err = cfg.Apply(option.WithQuery("page_token", next))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *PageTokenPagination[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &PageTokenPagination[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type PageTokenPaginationAutoPager[T any] struct {
	page *PageTokenPagination[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewPageTokenPaginationAutoPager[T any](page *PageTokenPagination[T], err error) *PageTokenPaginationAutoPager[T] {
	return &PageTokenPaginationAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *PageTokenPaginationAutoPager[T]) Next() bool {
	if r.page == nil {
		return false
	}
	if r.idx >= len(r.page.Items) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil {
			return false
		}
	}
	// if the API returned empty data then keep iterating
	// until we either get more data or there are no more pages
	// to fetch
	for len(r.page.Items) == 0 {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil {
			return false
		}
	}
	r.cur = r.page.Items[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *PageTokenPaginationAutoPager[T]) Current() T {
	return r.cur
}

func (r *PageTokenPaginationAutoPager[T]) Err() error {
	return r.err
}

func (r *PageTokenPaginationAutoPager[T]) Index() int {
	return r.run
}

type OffsetPagination[T any] struct {
	Items []T `json:",inline"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r OffsetPagination[T]) RawJSON() string { return r.JSON.raw }
func (r *OffsetPagination[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *OffsetPagination[T]) GetNextPage() (res *OffsetPagination[T], err error) {
	cfg := r.cfg.Clone(r.cfg.Context)

	nextStr := r.res.Header.Get("X-Next-Offset")
	if nextStr == "" && len(r.Items) == 0 {
		return nil, nil
	}
	next, err := strconv.ParseInt(nextStr, 10, 64)
	if err != nil {
		return nil, err
	}

	// An empty page can still have more pages behind it. Cursors can move in
	// either direction, so only 0 or a repeated cursor ends pagination.
	requested, _ := strconv.ParseInt(cfg.Request.URL.Query().Get("offset"), 10, 64)
	if next == 0 || next == requested {
		return nil, nil
	}
	err = cfg.Apply(option.WithQuery("offset", strconv.FormatInt(next, 10)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *OffsetPagination[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &OffsetPagination[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type OffsetPaginationAutoPager[T any] struct {
	page *OffsetPagination[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewOffsetPaginationAutoPager[T any](page *OffsetPagination[T], err error) *OffsetPaginationAutoPager[T] {
	return &OffsetPaginationAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *OffsetPaginationAutoPager[T]) Next() bool {
	if r.page == nil {
		return false
	}
	if r.idx >= len(r.page.Items) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil {
			return false
		}
	}
	// if the API returned empty data then keep iterating
	// until we either get more data or there are no more pages
	// to fetch
	for len(r.page.Items) == 0 {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil {
			return false
		}
	}
	r.cur = r.page.Items[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *OffsetPaginationAutoPager[T]) Current() T {
	return r.cur
}

func (r *OffsetPaginationAutoPager[T]) Err() error {
	return r.err
}

func (r *OffsetPaginationAutoPager[T]) Index() int {
	return r.run
}
