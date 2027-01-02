// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dodopayments

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/dodopayments/dodopayments-go/internal/apiquery"
	"github.com/dodopayments/dodopayments-go/internal/param"
	"github.com/dodopayments/dodopayments-go/internal/requestconfig"
	"github.com/dodopayments/dodopayments-go/option"
)

// InvoicePaymentService contains methods and other services that help with
// interacting with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewInvoicePaymentService] method instead.
type InvoicePaymentService struct {
	Options []option.RequestOption
}

// NewInvoicePaymentService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewInvoicePaymentService(opts ...option.RequestOption) (r *InvoicePaymentService) {
	r = &InvoicePaymentService{}
	r.Options = opts
	return
}

func (r *InvoicePaymentService) Get(ctx context.Context, paymentID string, query InvoicePaymentGetParams, opts ...option.RequestOption) (res *http.Response, err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "application/pdf")}, opts...)
	if paymentID == "" {
		err = errors.New("missing required payment_id parameter")
		return nil, err
	}
	if paymentID == "." || paymentID == ".." {
		err = errors.New(`invalid payment_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("invoices/payments/%s", url.PathEscape(paymentID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

func (r *InvoicePaymentService) GetPayout(ctx context.Context, payoutID string, query InvoicePaymentGetPayoutParams, opts ...option.RequestOption) (res *http.Response, err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "application/pdf")}, opts...)
	if payoutID == "" {
		err = errors.New("missing required payout_id parameter")
		return nil, err
	}
	if payoutID == "." || payoutID == ".." {
		err = errors.New(`invalid payout_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("invoices/payouts/%s", url.PathEscape(payoutID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

func (r *InvoicePaymentService) GetRefund(ctx context.Context, refundID string, query InvoicePaymentGetRefundParams, opts ...option.RequestOption) (res *http.Response, err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "application/pdf")}, opts...)
	if refundID == "" {
		err = errors.New("missing required refund_id parameter")
		return nil, err
	}
	if refundID == "." || refundID == ".." {
		err = errors.New(`invalid refund_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("invoices/refunds/%s", url.PathEscape(refundID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type InvoicePaymentGetParams struct {
	// The signed link token. A valid token for this record replaces the credential.
	Token param.Field[string] `query:"token"`
}

// URLQuery serializes [InvoicePaymentGetParams]'s query parameters as
// `url.Values`.
func (r InvoicePaymentGetParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type InvoicePaymentGetPayoutParams struct {
	// The signed link token. A valid token for this record replaces the credential.
	Token param.Field[string] `query:"token"`
}

// URLQuery serializes [InvoicePaymentGetPayoutParams]'s query parameters as
// `url.Values`.
func (r InvoicePaymentGetPayoutParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type InvoicePaymentGetRefundParams struct {
	// The signed link token. A valid token for this record replaces the credential.
	Token param.Field[string] `query:"token"`
}

// URLQuery serializes [InvoicePaymentGetRefundParams]'s query parameters as
// `url.Values`.
func (r InvoicePaymentGetRefundParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
