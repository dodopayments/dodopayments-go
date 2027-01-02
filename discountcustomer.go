// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dodopayments

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/dodopayments/dodopayments-go/internal/apijson"
	"github.com/dodopayments/dodopayments-go/internal/apiquery"
	"github.com/dodopayments/dodopayments-go/internal/param"
	"github.com/dodopayments/dodopayments-go/internal/requestconfig"
	"github.com/dodopayments/dodopayments-go/option"
	"github.com/dodopayments/dodopayments-go/packages/pagination"
)

// DiscountCustomerService contains methods and other services that help with
// interacting with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewDiscountCustomerService] method instead.
type DiscountCustomerService struct {
	Options []option.RequestOption
}

// NewDiscountCustomerService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewDiscountCustomerService(opts ...option.RequestOption) (r *DiscountCustomerService) {
	r = &DiscountCustomerService{}
	r.Options = opts
	return
}

// GET /discounts/{discount_id}/customers
func (r *DiscountCustomerService) List(ctx context.Context, discountID string, query DiscountCustomerListParams, opts ...option.RequestOption) (res *pagination.DefaultPageNumberPagination[DiscountCustomer], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if discountID == "" {
		err = errors.New("missing required discount_id parameter")
		return nil, err
	}
	if discountID == "." || discountID == ".." {
		err = errors.New(`invalid discount_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("discounts/%s/customers", url.PathEscape(discountID))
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

// GET /discounts/{discount_id}/customers
func (r *DiscountCustomerService) ListAutoPaging(ctx context.Context, discountID string, query DiscountCustomerListParams, opts ...option.RequestOption) *pagination.DefaultPageNumberPaginationAutoPager[DiscountCustomer] {
	return pagination.NewDefaultPageNumberPaginationAutoPager(r.List(ctx, discountID, query, opts...))
}

// Idempotently attaches customers to a discount's allowlist (backs
// `customer_eligibility = 'specific'`). All `customer_ids` must already exist in
// the caller's business; unknown/foreign ids reject the whole request with 422.
func (r *DiscountCustomerService) Attach(ctx context.Context, discountID string, body DiscountCustomerAttachParams, opts ...option.RequestOption) (res *DiscountCustomerAttachResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if discountID == "" {
		err = errors.New("missing required discount_id parameter")
		return nil, err
	}
	if discountID == "." || discountID == ".." {
		err = errors.New(`invalid discount_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("discounts/%s/customers", url.PathEscape(discountID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// DELETE /discounts/{discount_id}/customers/{customer_id}
func (r *DiscountCustomerService) Detach(ctx context.Context, discountID string, customerID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if discountID == "" {
		err = errors.New("missing required discount_id parameter")
		return err
	}
	if discountID == "." || discountID == ".." {
		err = errors.New(`invalid discount_id parameter: it must not be "." or ".."`)
		return err
	}
	if customerID == "" {
		err = errors.New("missing required customer_id parameter")
		return err
	}
	if customerID == "." || customerID == ".." {
		err = errors.New(`invalid customer_id parameter: it must not be "." or ".."`)
		return err
	}
	path := fmt.Sprintf("discounts/%s/customers/%s", url.PathEscape(discountID), url.PathEscape(customerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

type DiscountCustomer struct {
	CustomerID string               `json:"customer_id" api:"required"`
	JSON       discountCustomerJSON `json:"-"`
}

// discountCustomerJSON contains the JSON metadata for the struct
// [DiscountCustomer]
type discountCustomerJSON struct {
	CustomerID  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DiscountCustomer) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r discountCustomerJSON) RawJSON() string {
	return r.raw
}

type DiscountCustomerAttachResponse struct {
	Items []DiscountCustomer                 `json:"items" api:"required"`
	JSON  discountCustomerAttachResponseJSON `json:"-"`
}

// discountCustomerAttachResponseJSON contains the JSON metadata for the struct
// [DiscountCustomerAttachResponse]
type discountCustomerAttachResponseJSON struct {
	Items       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DiscountCustomerAttachResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r discountCustomerAttachResponseJSON) RawJSON() string {
	return r.raw
}

type DiscountCustomerListParams struct {
	// Page number (default = 0).
	PageNumber param.Field[int64] `query:"page_number"`
	// Page size (default = 10, max = 100).
	PageSize param.Field[int64] `query:"page_size"`
}

// URLQuery serializes [DiscountCustomerListParams]'s query parameters as
// `url.Values`.
func (r DiscountCustomerListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type DiscountCustomerAttachParams struct {
	// Customer IDs to attach (1..=1000). All must exist in the caller's business.
	CustomerIDs param.Field[[]string] `json:"customer_ids" api:"required"`
}

func (r DiscountCustomerAttachParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
