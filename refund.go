// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dodopayments

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/dodopayments/dodopayments-go/internal/apijson"
	"github.com/dodopayments/dodopayments-go/internal/apiquery"
	"github.com/dodopayments/dodopayments-go/internal/param"
	"github.com/dodopayments/dodopayments-go/internal/requestconfig"
	"github.com/dodopayments/dodopayments-go/option"
	"github.com/dodopayments/dodopayments-go/packages/pagination"
)

// RefundService contains methods and other services that help with interacting
// with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewRefundService] method instead.
type RefundService struct {
	Options []option.RequestOption
}

// NewRefundService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewRefundService(opts ...option.RequestOption) (r *RefundService) {
	r = &RefundService{}
	r.Options = opts
	return
}

func (r *RefundService) New(ctx context.Context, body RefundNewParams, opts ...option.RequestOption) (res *Refund, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "refunds"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

func (r *RefundService) Get(ctx context.Context, refundID string, opts ...option.RequestOption) (res *Refund, err error) {
	opts = slices.Concat(r.Options, opts)
	if refundID == "" {
		err = errors.New("missing required refund_id parameter")
		return nil, err
	}
	if refundID == "." || refundID == ".." {
		err = errors.New(`invalid refund_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("refunds/%s", url.PathEscape(refundID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

func (r *RefundService) List(ctx context.Context, query RefundListParams, opts ...option.RequestOption) (res *pagination.DefaultPageNumberPagination[RefundListItem], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "refunds"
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

func (r *RefundService) ListAutoPaging(ctx context.Context, query RefundListParams, opts ...option.RequestOption) *pagination.DefaultPageNumberPaginationAutoPager[RefundListItem] {
	return pagination.NewDefaultPageNumberPaginationAutoPager(r.List(ctx, query, opts...))
}

type Refund struct {
	// Brand id this refund belongs to
	BrandID string `json:"brand_id" api:"required"`
	// The unique identifier of the business issuing the refund.
	BusinessID string `json:"business_id" api:"required"`
	// The timestamp of when the refund was created in UTC.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Details about the customer for this refund (from the associated payment)
	Customer CustomerLimitedDetails `json:"customer" api:"required"`
	// If true the refund is a partial refund
	IsPartial bool `json:"is_partial" api:"required"`
	// True when Dodo Payments made this refund automatically because of an Ethoca
	// alert on the payment. An Ethoca alert refund is always a full refund.
	IsRefundedByEthoca bool `json:"is_refunded_by_ethoca" api:"required"`
	// Additional metadata stored with the refund.
	Metadata Metadata `json:"metadata" api:"required"`
	// The unique identifier of the payment associated with the refund.
	PaymentID string `json:"payment_id" api:"required"`
	// The unique identifier of the refund.
	RefundID string `json:"refund_id" api:"required"`
	// The current status of the refund.
	Status RefundStatus `json:"status" api:"required"`
	// The refunded amount.
	Amount int64 `json:"amount" api:"nullable"`
	// The currency of the refund, represented as an ISO 4217 currency code.
	Currency Currency `json:"currency" api:"nullable"`
	// Dodo's fee for this refund, net of reversals. It changes when the refund fails.
	// Null when no fee applies.
	Fee FeeAmount `json:"fee" api:"nullable"`
	// The reference number that the card network or the bank gives to the refund. The
	// customer can give this number to their bank to trace the refund. It is null
	// until the reference is available.
	NetworkReference string `json:"network_reference" api:"nullable"`
	// The kind of `network_reference`: ARN, STAN or RRN.
	NetworkReferenceType RefundNetworkReferenceType `json:"network_reference_type" api:"nullable"`
	// The time in UTC when `network_reference` became available. It is null when the
	// reference is not available, or when it became available before this field
	// existed.
	NetworkReferenceUpdatedAt time.Time `json:"network_reference_updated_at" api:"nullable" format:"date-time"`
	// The reason provided for the refund, if any. Optional.
	Reason string     `json:"reason" api:"nullable"`
	JSON   refundJSON `json:"-"`
}

// refundJSON contains the JSON metadata for the struct [Refund]
type refundJSON struct {
	BrandID                   apijson.Field
	BusinessID                apijson.Field
	CreatedAt                 apijson.Field
	Customer                  apijson.Field
	IsPartial                 apijson.Field
	IsRefundedByEthoca        apijson.Field
	Metadata                  apijson.Field
	PaymentID                 apijson.Field
	RefundID                  apijson.Field
	Status                    apijson.Field
	Amount                    apijson.Field
	Currency                  apijson.Field
	Fee                       apijson.Field
	NetworkReference          apijson.Field
	NetworkReferenceType      apijson.Field
	NetworkReferenceUpdatedAt apijson.Field
	Reason                    apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *Refund) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r refundJSON) RawJSON() string {
	return r.raw
}

// The kind of reference number that the card network or the bank gives to a
// refund.
type RefundNetworkReferenceType string

const (
	RefundNetworkReferenceTypeAcquirerReferenceNumber  RefundNetworkReferenceType = "acquirer_reference_number"
	RefundNetworkReferenceTypeSystemTraceAuditNumber   RefundNetworkReferenceType = "system_trace_audit_number"
	RefundNetworkReferenceTypeRetrievalReferenceNumber RefundNetworkReferenceType = "retrieval_reference_number"
	RefundNetworkReferenceTypeOther                    RefundNetworkReferenceType = "other"
)

func (r RefundNetworkReferenceType) IsKnown() bool {
	switch r {
	case RefundNetworkReferenceTypeAcquirerReferenceNumber, RefundNetworkReferenceTypeSystemTraceAuditNumber, RefundNetworkReferenceTypeRetrievalReferenceNumber, RefundNetworkReferenceTypeOther:
		return true
	}
	return false
}

type RefundStatus string

const (
	RefundStatusSucceeded RefundStatus = "succeeded"
	RefundStatusFailed    RefundStatus = "failed"
	RefundStatusPending   RefundStatus = "pending"
	RefundStatusReview    RefundStatus = "review"
)

func (r RefundStatus) IsKnown() bool {
	switch r {
	case RefundStatusSucceeded, RefundStatusFailed, RefundStatusPending, RefundStatusReview:
		return true
	}
	return false
}

type RefundNewParams struct {
	// The unique identifier of the payment to be refunded.
	PaymentID param.Field[string] `json:"payment_id" api:"required"`
	// The currency of every `items[].amount`. It must be the currency the customer
	// paid in. Without it, the amounts are in the settlement currency.
	Currency param.Field[Currency] `json:"currency"`
	// Partially Refund an Individual Item
	Items param.Field[[]RefundNewParamsItem] `json:"items"`
	// Additional metadata associated with the refund.
	Metadata param.Field[MetadataParam] `json:"metadata"`
	// The reason for the refund, if any. Maximum length is 3000 characters. Optional.
	Reason param.Field[string] `json:"reason"`
}

func (r RefundNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type RefundNewParamsItem struct {
	// The id of the item (i.e. `product_id` or `addon_id`)
	ItemID param.Field[string] `json:"item_id" api:"required"`
	// The amount to refund, in the smallest unit of the request `currency`. Without
	// `currency`, the amount is in the settlement currency. If null, the whole item is
	// refunded.
	Amount param.Field[int64] `json:"amount"`
	// Specify if tax is inclusive of the refund. Default true.
	TaxInclusive param.Field[bool] `json:"tax_inclusive"`
}

func (r RefundNewParamsItem) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type RefundListParams struct {
	// Get the refunds with an `amount` that is equal to or more than this value, in
	// the smallest unit of the refund currency.
	AmountGte param.Field[int64] `query:"amount_gte"`
	// Get the refunds with an `amount` that is equal to or less than this value, in
	// the smallest unit of the refund currency.
	AmountLte param.Field[int64] `query:"amount_lte"`
	// Filter by the billing country of the refunded payment. Each refund in the list
	// is for a payment with one of these countries.
	BillingCountry param.Field[[]RefundListParamsBillingCountry] `query:"billing_country"`
	// Get events after this created time
	CreatedAtGte param.Field[time.Time] `query:"created_at_gte" format:"date-time"`
	// Get events created before this time
	CreatedAtLte param.Field[time.Time] `query:"created_at_lte" format:"date-time"`
	// Filter by currency
	Currency param.Field[RefundListParamsCurrency] `query:"currency"`
	// Filter by customer_id
	CustomerID param.Field[string] `query:"customer_id"`
	// Page number default is 0
	PageNumber param.Field[int64] `query:"page_number"`
	// Page size default is 10 max is 100
	PageSize param.Field[int64] `query:"page_size"`
	// Find the refunds that contain this text in the refund id, the payment id, or the
	// id, name or email of the customer. The customer match needs the `customers:read`
	// scope. The text has 3 to 100 characters.
	Q param.Field[string] `query:"q"`
	// The field that sets the order of the list. The default is `created_at`. `amount`
	// needs a `currency` filter. Refunds with the same value are in `created_at`
	// order, then in `refund_id` order. These orders also follow `sort_order`.
	SortBy param.Field[RefundListParamsSortBy] `query:"sort_by"`
	// The direction of the sort. The default is `desc`.
	SortOrder param.Field[RefundListParamsSortOrder] `query:"sort_order"`
	// Filter by status
	Status param.Field[RefundListParamsStatus] `query:"status"`
	// Filter by more than one status. Each refund in the list has one of these
	// statuses. With `status`, each refund must also have that status.
	Statuses param.Field[[]RefundStatus] `query:"statuses"`
	// Filter by subscription id
	SubscriptionID param.Field[string] `query:"subscription_id"`
}

// URLQuery serializes [RefundListParams]'s query parameters as `url.Values`.
func (r RefundListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// ISO country code alpha2 variant
type RefundListParamsBillingCountry string

const (
	RefundListParamsBillingCountryAf RefundListParamsBillingCountry = "AF"
	RefundListParamsBillingCountryAx RefundListParamsBillingCountry = "AX"
	RefundListParamsBillingCountryAl RefundListParamsBillingCountry = "AL"
	RefundListParamsBillingCountryDz RefundListParamsBillingCountry = "DZ"
	RefundListParamsBillingCountryAs RefundListParamsBillingCountry = "AS"
	RefundListParamsBillingCountryAd RefundListParamsBillingCountry = "AD"
	RefundListParamsBillingCountryAo RefundListParamsBillingCountry = "AO"
	RefundListParamsBillingCountryAI RefundListParamsBillingCountry = "AI"
	RefundListParamsBillingCountryAq RefundListParamsBillingCountry = "AQ"
	RefundListParamsBillingCountryAg RefundListParamsBillingCountry = "AG"
	RefundListParamsBillingCountryAr RefundListParamsBillingCountry = "AR"
	RefundListParamsBillingCountryAm RefundListParamsBillingCountry = "AM"
	RefundListParamsBillingCountryAw RefundListParamsBillingCountry = "AW"
	RefundListParamsBillingCountryAu RefundListParamsBillingCountry = "AU"
	RefundListParamsBillingCountryAt RefundListParamsBillingCountry = "AT"
	RefundListParamsBillingCountryAz RefundListParamsBillingCountry = "AZ"
	RefundListParamsBillingCountryBs RefundListParamsBillingCountry = "BS"
	RefundListParamsBillingCountryBh RefundListParamsBillingCountry = "BH"
	RefundListParamsBillingCountryBd RefundListParamsBillingCountry = "BD"
	RefundListParamsBillingCountryBb RefundListParamsBillingCountry = "BB"
	RefundListParamsBillingCountryBy RefundListParamsBillingCountry = "BY"
	RefundListParamsBillingCountryBe RefundListParamsBillingCountry = "BE"
	RefundListParamsBillingCountryBz RefundListParamsBillingCountry = "BZ"
	RefundListParamsBillingCountryBj RefundListParamsBillingCountry = "BJ"
	RefundListParamsBillingCountryBm RefundListParamsBillingCountry = "BM"
	RefundListParamsBillingCountryBt RefundListParamsBillingCountry = "BT"
	RefundListParamsBillingCountryBo RefundListParamsBillingCountry = "BO"
	RefundListParamsBillingCountryBq RefundListParamsBillingCountry = "BQ"
	RefundListParamsBillingCountryBa RefundListParamsBillingCountry = "BA"
	RefundListParamsBillingCountryBw RefundListParamsBillingCountry = "BW"
	RefundListParamsBillingCountryBv RefundListParamsBillingCountry = "BV"
	RefundListParamsBillingCountryBr RefundListParamsBillingCountry = "BR"
	RefundListParamsBillingCountryIo RefundListParamsBillingCountry = "IO"
	RefundListParamsBillingCountryBn RefundListParamsBillingCountry = "BN"
	RefundListParamsBillingCountryBg RefundListParamsBillingCountry = "BG"
	RefundListParamsBillingCountryBf RefundListParamsBillingCountry = "BF"
	RefundListParamsBillingCountryBi RefundListParamsBillingCountry = "BI"
	RefundListParamsBillingCountryKh RefundListParamsBillingCountry = "KH"
	RefundListParamsBillingCountryCm RefundListParamsBillingCountry = "CM"
	RefundListParamsBillingCountryCa RefundListParamsBillingCountry = "CA"
	RefundListParamsBillingCountryCv RefundListParamsBillingCountry = "CV"
	RefundListParamsBillingCountryKy RefundListParamsBillingCountry = "KY"
	RefundListParamsBillingCountryCf RefundListParamsBillingCountry = "CF"
	RefundListParamsBillingCountryTd RefundListParamsBillingCountry = "TD"
	RefundListParamsBillingCountryCl RefundListParamsBillingCountry = "CL"
	RefundListParamsBillingCountryCn RefundListParamsBillingCountry = "CN"
	RefundListParamsBillingCountryCx RefundListParamsBillingCountry = "CX"
	RefundListParamsBillingCountryCc RefundListParamsBillingCountry = "CC"
	RefundListParamsBillingCountryCo RefundListParamsBillingCountry = "CO"
	RefundListParamsBillingCountryKm RefundListParamsBillingCountry = "KM"
	RefundListParamsBillingCountryCg RefundListParamsBillingCountry = "CG"
	RefundListParamsBillingCountryCd RefundListParamsBillingCountry = "CD"
	RefundListParamsBillingCountryCk RefundListParamsBillingCountry = "CK"
	RefundListParamsBillingCountryCr RefundListParamsBillingCountry = "CR"
	RefundListParamsBillingCountryCi RefundListParamsBillingCountry = "CI"
	RefundListParamsBillingCountryHr RefundListParamsBillingCountry = "HR"
	RefundListParamsBillingCountryCu RefundListParamsBillingCountry = "CU"
	RefundListParamsBillingCountryCw RefundListParamsBillingCountry = "CW"
	RefundListParamsBillingCountryCy RefundListParamsBillingCountry = "CY"
	RefundListParamsBillingCountryCz RefundListParamsBillingCountry = "CZ"
	RefundListParamsBillingCountryDk RefundListParamsBillingCountry = "DK"
	RefundListParamsBillingCountryDj RefundListParamsBillingCountry = "DJ"
	RefundListParamsBillingCountryDm RefundListParamsBillingCountry = "DM"
	RefundListParamsBillingCountryDo RefundListParamsBillingCountry = "DO"
	RefundListParamsBillingCountryEc RefundListParamsBillingCountry = "EC"
	RefundListParamsBillingCountryEg RefundListParamsBillingCountry = "EG"
	RefundListParamsBillingCountrySv RefundListParamsBillingCountry = "SV"
	RefundListParamsBillingCountryGq RefundListParamsBillingCountry = "GQ"
	RefundListParamsBillingCountryEr RefundListParamsBillingCountry = "ER"
	RefundListParamsBillingCountryEe RefundListParamsBillingCountry = "EE"
	RefundListParamsBillingCountryEt RefundListParamsBillingCountry = "ET"
	RefundListParamsBillingCountryFk RefundListParamsBillingCountry = "FK"
	RefundListParamsBillingCountryFo RefundListParamsBillingCountry = "FO"
	RefundListParamsBillingCountryFj RefundListParamsBillingCountry = "FJ"
	RefundListParamsBillingCountryFi RefundListParamsBillingCountry = "FI"
	RefundListParamsBillingCountryFr RefundListParamsBillingCountry = "FR"
	RefundListParamsBillingCountryGf RefundListParamsBillingCountry = "GF"
	RefundListParamsBillingCountryPf RefundListParamsBillingCountry = "PF"
	RefundListParamsBillingCountryTf RefundListParamsBillingCountry = "TF"
	RefundListParamsBillingCountryGa RefundListParamsBillingCountry = "GA"
	RefundListParamsBillingCountryGm RefundListParamsBillingCountry = "GM"
	RefundListParamsBillingCountryGe RefundListParamsBillingCountry = "GE"
	RefundListParamsBillingCountryDe RefundListParamsBillingCountry = "DE"
	RefundListParamsBillingCountryGh RefundListParamsBillingCountry = "GH"
	RefundListParamsBillingCountryGi RefundListParamsBillingCountry = "GI"
	RefundListParamsBillingCountryGr RefundListParamsBillingCountry = "GR"
	RefundListParamsBillingCountryGl RefundListParamsBillingCountry = "GL"
	RefundListParamsBillingCountryGd RefundListParamsBillingCountry = "GD"
	RefundListParamsBillingCountryGp RefundListParamsBillingCountry = "GP"
	RefundListParamsBillingCountryGu RefundListParamsBillingCountry = "GU"
	RefundListParamsBillingCountryGt RefundListParamsBillingCountry = "GT"
	RefundListParamsBillingCountryGg RefundListParamsBillingCountry = "GG"
	RefundListParamsBillingCountryGn RefundListParamsBillingCountry = "GN"
	RefundListParamsBillingCountryGw RefundListParamsBillingCountry = "GW"
	RefundListParamsBillingCountryGy RefundListParamsBillingCountry = "GY"
	RefundListParamsBillingCountryHt RefundListParamsBillingCountry = "HT"
	RefundListParamsBillingCountryHm RefundListParamsBillingCountry = "HM"
	RefundListParamsBillingCountryVa RefundListParamsBillingCountry = "VA"
	RefundListParamsBillingCountryHn RefundListParamsBillingCountry = "HN"
	RefundListParamsBillingCountryHk RefundListParamsBillingCountry = "HK"
	RefundListParamsBillingCountryHu RefundListParamsBillingCountry = "HU"
	RefundListParamsBillingCountryIs RefundListParamsBillingCountry = "IS"
	RefundListParamsBillingCountryIn RefundListParamsBillingCountry = "IN"
	RefundListParamsBillingCountryID RefundListParamsBillingCountry = "ID"
	RefundListParamsBillingCountryIr RefundListParamsBillingCountry = "IR"
	RefundListParamsBillingCountryIq RefundListParamsBillingCountry = "IQ"
	RefundListParamsBillingCountryIe RefundListParamsBillingCountry = "IE"
	RefundListParamsBillingCountryIm RefundListParamsBillingCountry = "IM"
	RefundListParamsBillingCountryIl RefundListParamsBillingCountry = "IL"
	RefundListParamsBillingCountryIt RefundListParamsBillingCountry = "IT"
	RefundListParamsBillingCountryJm RefundListParamsBillingCountry = "JM"
	RefundListParamsBillingCountryJp RefundListParamsBillingCountry = "JP"
	RefundListParamsBillingCountryJe RefundListParamsBillingCountry = "JE"
	RefundListParamsBillingCountryJo RefundListParamsBillingCountry = "JO"
	RefundListParamsBillingCountryKz RefundListParamsBillingCountry = "KZ"
	RefundListParamsBillingCountryKe RefundListParamsBillingCountry = "KE"
	RefundListParamsBillingCountryKi RefundListParamsBillingCountry = "KI"
	RefundListParamsBillingCountryKp RefundListParamsBillingCountry = "KP"
	RefundListParamsBillingCountryKr RefundListParamsBillingCountry = "KR"
	RefundListParamsBillingCountryKw RefundListParamsBillingCountry = "KW"
	RefundListParamsBillingCountryKg RefundListParamsBillingCountry = "KG"
	RefundListParamsBillingCountryLa RefundListParamsBillingCountry = "LA"
	RefundListParamsBillingCountryLv RefundListParamsBillingCountry = "LV"
	RefundListParamsBillingCountryLb RefundListParamsBillingCountry = "LB"
	RefundListParamsBillingCountryLs RefundListParamsBillingCountry = "LS"
	RefundListParamsBillingCountryLr RefundListParamsBillingCountry = "LR"
	RefundListParamsBillingCountryLy RefundListParamsBillingCountry = "LY"
	RefundListParamsBillingCountryLi RefundListParamsBillingCountry = "LI"
	RefundListParamsBillingCountryLt RefundListParamsBillingCountry = "LT"
	RefundListParamsBillingCountryLu RefundListParamsBillingCountry = "LU"
	RefundListParamsBillingCountryMo RefundListParamsBillingCountry = "MO"
	RefundListParamsBillingCountryMk RefundListParamsBillingCountry = "MK"
	RefundListParamsBillingCountryMg RefundListParamsBillingCountry = "MG"
	RefundListParamsBillingCountryMw RefundListParamsBillingCountry = "MW"
	RefundListParamsBillingCountryMy RefundListParamsBillingCountry = "MY"
	RefundListParamsBillingCountryMv RefundListParamsBillingCountry = "MV"
	RefundListParamsBillingCountryMl RefundListParamsBillingCountry = "ML"
	RefundListParamsBillingCountryMt RefundListParamsBillingCountry = "MT"
	RefundListParamsBillingCountryMh RefundListParamsBillingCountry = "MH"
	RefundListParamsBillingCountryMq RefundListParamsBillingCountry = "MQ"
	RefundListParamsBillingCountryMr RefundListParamsBillingCountry = "MR"
	RefundListParamsBillingCountryMu RefundListParamsBillingCountry = "MU"
	RefundListParamsBillingCountryYt RefundListParamsBillingCountry = "YT"
	RefundListParamsBillingCountryMx RefundListParamsBillingCountry = "MX"
	RefundListParamsBillingCountryFm RefundListParamsBillingCountry = "FM"
	RefundListParamsBillingCountryMd RefundListParamsBillingCountry = "MD"
	RefundListParamsBillingCountryMc RefundListParamsBillingCountry = "MC"
	RefundListParamsBillingCountryMn RefundListParamsBillingCountry = "MN"
	RefundListParamsBillingCountryMe RefundListParamsBillingCountry = "ME"
	RefundListParamsBillingCountryMs RefundListParamsBillingCountry = "MS"
	RefundListParamsBillingCountryMa RefundListParamsBillingCountry = "MA"
	RefundListParamsBillingCountryMz RefundListParamsBillingCountry = "MZ"
	RefundListParamsBillingCountryMm RefundListParamsBillingCountry = "MM"
	RefundListParamsBillingCountryNa RefundListParamsBillingCountry = "NA"
	RefundListParamsBillingCountryNr RefundListParamsBillingCountry = "NR"
	RefundListParamsBillingCountryNp RefundListParamsBillingCountry = "NP"
	RefundListParamsBillingCountryNl RefundListParamsBillingCountry = "NL"
	RefundListParamsBillingCountryNc RefundListParamsBillingCountry = "NC"
	RefundListParamsBillingCountryNz RefundListParamsBillingCountry = "NZ"
	RefundListParamsBillingCountryNi RefundListParamsBillingCountry = "NI"
	RefundListParamsBillingCountryNe RefundListParamsBillingCountry = "NE"
	RefundListParamsBillingCountryNg RefundListParamsBillingCountry = "NG"
	RefundListParamsBillingCountryNu RefundListParamsBillingCountry = "NU"
	RefundListParamsBillingCountryNf RefundListParamsBillingCountry = "NF"
	RefundListParamsBillingCountryMp RefundListParamsBillingCountry = "MP"
	RefundListParamsBillingCountryNo RefundListParamsBillingCountry = "NO"
	RefundListParamsBillingCountryOm RefundListParamsBillingCountry = "OM"
	RefundListParamsBillingCountryPk RefundListParamsBillingCountry = "PK"
	RefundListParamsBillingCountryPw RefundListParamsBillingCountry = "PW"
	RefundListParamsBillingCountryPs RefundListParamsBillingCountry = "PS"
	RefundListParamsBillingCountryPa RefundListParamsBillingCountry = "PA"
	RefundListParamsBillingCountryPg RefundListParamsBillingCountry = "PG"
	RefundListParamsBillingCountryPy RefundListParamsBillingCountry = "PY"
	RefundListParamsBillingCountryPe RefundListParamsBillingCountry = "PE"
	RefundListParamsBillingCountryPh RefundListParamsBillingCountry = "PH"
	RefundListParamsBillingCountryPn RefundListParamsBillingCountry = "PN"
	RefundListParamsBillingCountryPl RefundListParamsBillingCountry = "PL"
	RefundListParamsBillingCountryPt RefundListParamsBillingCountry = "PT"
	RefundListParamsBillingCountryPr RefundListParamsBillingCountry = "PR"
	RefundListParamsBillingCountryQa RefundListParamsBillingCountry = "QA"
	RefundListParamsBillingCountryRe RefundListParamsBillingCountry = "RE"
	RefundListParamsBillingCountryRo RefundListParamsBillingCountry = "RO"
	RefundListParamsBillingCountryRu RefundListParamsBillingCountry = "RU"
	RefundListParamsBillingCountryRw RefundListParamsBillingCountry = "RW"
	RefundListParamsBillingCountryBl RefundListParamsBillingCountry = "BL"
	RefundListParamsBillingCountrySh RefundListParamsBillingCountry = "SH"
	RefundListParamsBillingCountryKn RefundListParamsBillingCountry = "KN"
	RefundListParamsBillingCountryLc RefundListParamsBillingCountry = "LC"
	RefundListParamsBillingCountryMf RefundListParamsBillingCountry = "MF"
	RefundListParamsBillingCountryPm RefundListParamsBillingCountry = "PM"
	RefundListParamsBillingCountryVc RefundListParamsBillingCountry = "VC"
	RefundListParamsBillingCountryWs RefundListParamsBillingCountry = "WS"
	RefundListParamsBillingCountrySm RefundListParamsBillingCountry = "SM"
	RefundListParamsBillingCountrySt RefundListParamsBillingCountry = "ST"
	RefundListParamsBillingCountrySa RefundListParamsBillingCountry = "SA"
	RefundListParamsBillingCountrySn RefundListParamsBillingCountry = "SN"
	RefundListParamsBillingCountryRs RefundListParamsBillingCountry = "RS"
	RefundListParamsBillingCountrySc RefundListParamsBillingCountry = "SC"
	RefundListParamsBillingCountrySl RefundListParamsBillingCountry = "SL"
	RefundListParamsBillingCountrySg RefundListParamsBillingCountry = "SG"
	RefundListParamsBillingCountrySx RefundListParamsBillingCountry = "SX"
	RefundListParamsBillingCountrySk RefundListParamsBillingCountry = "SK"
	RefundListParamsBillingCountrySi RefundListParamsBillingCountry = "SI"
	RefundListParamsBillingCountrySb RefundListParamsBillingCountry = "SB"
	RefundListParamsBillingCountrySo RefundListParamsBillingCountry = "SO"
	RefundListParamsBillingCountryZa RefundListParamsBillingCountry = "ZA"
	RefundListParamsBillingCountryGs RefundListParamsBillingCountry = "GS"
	RefundListParamsBillingCountrySS RefundListParamsBillingCountry = "SS"
	RefundListParamsBillingCountryEs RefundListParamsBillingCountry = "ES"
	RefundListParamsBillingCountryLk RefundListParamsBillingCountry = "LK"
	RefundListParamsBillingCountrySd RefundListParamsBillingCountry = "SD"
	RefundListParamsBillingCountrySr RefundListParamsBillingCountry = "SR"
	RefundListParamsBillingCountrySj RefundListParamsBillingCountry = "SJ"
	RefundListParamsBillingCountrySz RefundListParamsBillingCountry = "SZ"
	RefundListParamsBillingCountrySe RefundListParamsBillingCountry = "SE"
	RefundListParamsBillingCountryCh RefundListParamsBillingCountry = "CH"
	RefundListParamsBillingCountrySy RefundListParamsBillingCountry = "SY"
	RefundListParamsBillingCountryTw RefundListParamsBillingCountry = "TW"
	RefundListParamsBillingCountryTj RefundListParamsBillingCountry = "TJ"
	RefundListParamsBillingCountryTz RefundListParamsBillingCountry = "TZ"
	RefundListParamsBillingCountryTh RefundListParamsBillingCountry = "TH"
	RefundListParamsBillingCountryTl RefundListParamsBillingCountry = "TL"
	RefundListParamsBillingCountryTg RefundListParamsBillingCountry = "TG"
	RefundListParamsBillingCountryTk RefundListParamsBillingCountry = "TK"
	RefundListParamsBillingCountryTo RefundListParamsBillingCountry = "TO"
	RefundListParamsBillingCountryTt RefundListParamsBillingCountry = "TT"
	RefundListParamsBillingCountryTn RefundListParamsBillingCountry = "TN"
	RefundListParamsBillingCountryTr RefundListParamsBillingCountry = "TR"
	RefundListParamsBillingCountryTm RefundListParamsBillingCountry = "TM"
	RefundListParamsBillingCountryTc RefundListParamsBillingCountry = "TC"
	RefundListParamsBillingCountryTv RefundListParamsBillingCountry = "TV"
	RefundListParamsBillingCountryUg RefundListParamsBillingCountry = "UG"
	RefundListParamsBillingCountryUa RefundListParamsBillingCountry = "UA"
	RefundListParamsBillingCountryAe RefundListParamsBillingCountry = "AE"
	RefundListParamsBillingCountryGB RefundListParamsBillingCountry = "GB"
	RefundListParamsBillingCountryUm RefundListParamsBillingCountry = "UM"
	RefundListParamsBillingCountryUs RefundListParamsBillingCountry = "US"
	RefundListParamsBillingCountryUy RefundListParamsBillingCountry = "UY"
	RefundListParamsBillingCountryUz RefundListParamsBillingCountry = "UZ"
	RefundListParamsBillingCountryVu RefundListParamsBillingCountry = "VU"
	RefundListParamsBillingCountryVe RefundListParamsBillingCountry = "VE"
	RefundListParamsBillingCountryVn RefundListParamsBillingCountry = "VN"
	RefundListParamsBillingCountryVg RefundListParamsBillingCountry = "VG"
	RefundListParamsBillingCountryVi RefundListParamsBillingCountry = "VI"
	RefundListParamsBillingCountryWf RefundListParamsBillingCountry = "WF"
	RefundListParamsBillingCountryEh RefundListParamsBillingCountry = "EH"
	RefundListParamsBillingCountryYe RefundListParamsBillingCountry = "YE"
	RefundListParamsBillingCountryZm RefundListParamsBillingCountry = "ZM"
	RefundListParamsBillingCountryZw RefundListParamsBillingCountry = "ZW"
)

func (r RefundListParamsBillingCountry) IsKnown() bool {
	switch r {
	case RefundListParamsBillingCountryAf, RefundListParamsBillingCountryAx, RefundListParamsBillingCountryAl, RefundListParamsBillingCountryDz, RefundListParamsBillingCountryAs, RefundListParamsBillingCountryAd, RefundListParamsBillingCountryAo, RefundListParamsBillingCountryAI, RefundListParamsBillingCountryAq, RefundListParamsBillingCountryAg, RefundListParamsBillingCountryAr, RefundListParamsBillingCountryAm, RefundListParamsBillingCountryAw, RefundListParamsBillingCountryAu, RefundListParamsBillingCountryAt, RefundListParamsBillingCountryAz, RefundListParamsBillingCountryBs, RefundListParamsBillingCountryBh, RefundListParamsBillingCountryBd, RefundListParamsBillingCountryBb, RefundListParamsBillingCountryBy, RefundListParamsBillingCountryBe, RefundListParamsBillingCountryBz, RefundListParamsBillingCountryBj, RefundListParamsBillingCountryBm, RefundListParamsBillingCountryBt, RefundListParamsBillingCountryBo, RefundListParamsBillingCountryBq, RefundListParamsBillingCountryBa, RefundListParamsBillingCountryBw, RefundListParamsBillingCountryBv, RefundListParamsBillingCountryBr, RefundListParamsBillingCountryIo, RefundListParamsBillingCountryBn, RefundListParamsBillingCountryBg, RefundListParamsBillingCountryBf, RefundListParamsBillingCountryBi, RefundListParamsBillingCountryKh, RefundListParamsBillingCountryCm, RefundListParamsBillingCountryCa, RefundListParamsBillingCountryCv, RefundListParamsBillingCountryKy, RefundListParamsBillingCountryCf, RefundListParamsBillingCountryTd, RefundListParamsBillingCountryCl, RefundListParamsBillingCountryCn, RefundListParamsBillingCountryCx, RefundListParamsBillingCountryCc, RefundListParamsBillingCountryCo, RefundListParamsBillingCountryKm, RefundListParamsBillingCountryCg, RefundListParamsBillingCountryCd, RefundListParamsBillingCountryCk, RefundListParamsBillingCountryCr, RefundListParamsBillingCountryCi, RefundListParamsBillingCountryHr, RefundListParamsBillingCountryCu, RefundListParamsBillingCountryCw, RefundListParamsBillingCountryCy, RefundListParamsBillingCountryCz, RefundListParamsBillingCountryDk, RefundListParamsBillingCountryDj, RefundListParamsBillingCountryDm, RefundListParamsBillingCountryDo, RefundListParamsBillingCountryEc, RefundListParamsBillingCountryEg, RefundListParamsBillingCountrySv, RefundListParamsBillingCountryGq, RefundListParamsBillingCountryEr, RefundListParamsBillingCountryEe, RefundListParamsBillingCountryEt, RefundListParamsBillingCountryFk, RefundListParamsBillingCountryFo, RefundListParamsBillingCountryFj, RefundListParamsBillingCountryFi, RefundListParamsBillingCountryFr, RefundListParamsBillingCountryGf, RefundListParamsBillingCountryPf, RefundListParamsBillingCountryTf, RefundListParamsBillingCountryGa, RefundListParamsBillingCountryGm, RefundListParamsBillingCountryGe, RefundListParamsBillingCountryDe, RefundListParamsBillingCountryGh, RefundListParamsBillingCountryGi, RefundListParamsBillingCountryGr, RefundListParamsBillingCountryGl, RefundListParamsBillingCountryGd, RefundListParamsBillingCountryGp, RefundListParamsBillingCountryGu, RefundListParamsBillingCountryGt, RefundListParamsBillingCountryGg, RefundListParamsBillingCountryGn, RefundListParamsBillingCountryGw, RefundListParamsBillingCountryGy, RefundListParamsBillingCountryHt, RefundListParamsBillingCountryHm, RefundListParamsBillingCountryVa, RefundListParamsBillingCountryHn, RefundListParamsBillingCountryHk, RefundListParamsBillingCountryHu, RefundListParamsBillingCountryIs, RefundListParamsBillingCountryIn, RefundListParamsBillingCountryID, RefundListParamsBillingCountryIr, RefundListParamsBillingCountryIq, RefundListParamsBillingCountryIe, RefundListParamsBillingCountryIm, RefundListParamsBillingCountryIl, RefundListParamsBillingCountryIt, RefundListParamsBillingCountryJm, RefundListParamsBillingCountryJp, RefundListParamsBillingCountryJe, RefundListParamsBillingCountryJo, RefundListParamsBillingCountryKz, RefundListParamsBillingCountryKe, RefundListParamsBillingCountryKi, RefundListParamsBillingCountryKp, RefundListParamsBillingCountryKr, RefundListParamsBillingCountryKw, RefundListParamsBillingCountryKg, RefundListParamsBillingCountryLa, RefundListParamsBillingCountryLv, RefundListParamsBillingCountryLb, RefundListParamsBillingCountryLs, RefundListParamsBillingCountryLr, RefundListParamsBillingCountryLy, RefundListParamsBillingCountryLi, RefundListParamsBillingCountryLt, RefundListParamsBillingCountryLu, RefundListParamsBillingCountryMo, RefundListParamsBillingCountryMk, RefundListParamsBillingCountryMg, RefundListParamsBillingCountryMw, RefundListParamsBillingCountryMy, RefundListParamsBillingCountryMv, RefundListParamsBillingCountryMl, RefundListParamsBillingCountryMt, RefundListParamsBillingCountryMh, RefundListParamsBillingCountryMq, RefundListParamsBillingCountryMr, RefundListParamsBillingCountryMu, RefundListParamsBillingCountryYt, RefundListParamsBillingCountryMx, RefundListParamsBillingCountryFm, RefundListParamsBillingCountryMd, RefundListParamsBillingCountryMc, RefundListParamsBillingCountryMn, RefundListParamsBillingCountryMe, RefundListParamsBillingCountryMs, RefundListParamsBillingCountryMa, RefundListParamsBillingCountryMz, RefundListParamsBillingCountryMm, RefundListParamsBillingCountryNa, RefundListParamsBillingCountryNr, RefundListParamsBillingCountryNp, RefundListParamsBillingCountryNl, RefundListParamsBillingCountryNc, RefundListParamsBillingCountryNz, RefundListParamsBillingCountryNi, RefundListParamsBillingCountryNe, RefundListParamsBillingCountryNg, RefundListParamsBillingCountryNu, RefundListParamsBillingCountryNf, RefundListParamsBillingCountryMp, RefundListParamsBillingCountryNo, RefundListParamsBillingCountryOm, RefundListParamsBillingCountryPk, RefundListParamsBillingCountryPw, RefundListParamsBillingCountryPs, RefundListParamsBillingCountryPa, RefundListParamsBillingCountryPg, RefundListParamsBillingCountryPy, RefundListParamsBillingCountryPe, RefundListParamsBillingCountryPh, RefundListParamsBillingCountryPn, RefundListParamsBillingCountryPl, RefundListParamsBillingCountryPt, RefundListParamsBillingCountryPr, RefundListParamsBillingCountryQa, RefundListParamsBillingCountryRe, RefundListParamsBillingCountryRo, RefundListParamsBillingCountryRu, RefundListParamsBillingCountryRw, RefundListParamsBillingCountryBl, RefundListParamsBillingCountrySh, RefundListParamsBillingCountryKn, RefundListParamsBillingCountryLc, RefundListParamsBillingCountryMf, RefundListParamsBillingCountryPm, RefundListParamsBillingCountryVc, RefundListParamsBillingCountryWs, RefundListParamsBillingCountrySm, RefundListParamsBillingCountrySt, RefundListParamsBillingCountrySa, RefundListParamsBillingCountrySn, RefundListParamsBillingCountryRs, RefundListParamsBillingCountrySc, RefundListParamsBillingCountrySl, RefundListParamsBillingCountrySg, RefundListParamsBillingCountrySx, RefundListParamsBillingCountrySk, RefundListParamsBillingCountrySi, RefundListParamsBillingCountrySb, RefundListParamsBillingCountrySo, RefundListParamsBillingCountryZa, RefundListParamsBillingCountryGs, RefundListParamsBillingCountrySS, RefundListParamsBillingCountryEs, RefundListParamsBillingCountryLk, RefundListParamsBillingCountrySd, RefundListParamsBillingCountrySr, RefundListParamsBillingCountrySj, RefundListParamsBillingCountrySz, RefundListParamsBillingCountrySe, RefundListParamsBillingCountryCh, RefundListParamsBillingCountrySy, RefundListParamsBillingCountryTw, RefundListParamsBillingCountryTj, RefundListParamsBillingCountryTz, RefundListParamsBillingCountryTh, RefundListParamsBillingCountryTl, RefundListParamsBillingCountryTg, RefundListParamsBillingCountryTk, RefundListParamsBillingCountryTo, RefundListParamsBillingCountryTt, RefundListParamsBillingCountryTn, RefundListParamsBillingCountryTr, RefundListParamsBillingCountryTm, RefundListParamsBillingCountryTc, RefundListParamsBillingCountryTv, RefundListParamsBillingCountryUg, RefundListParamsBillingCountryUa, RefundListParamsBillingCountryAe, RefundListParamsBillingCountryGB, RefundListParamsBillingCountryUm, RefundListParamsBillingCountryUs, RefundListParamsBillingCountryUy, RefundListParamsBillingCountryUz, RefundListParamsBillingCountryVu, RefundListParamsBillingCountryVe, RefundListParamsBillingCountryVn, RefundListParamsBillingCountryVg, RefundListParamsBillingCountryVi, RefundListParamsBillingCountryWf, RefundListParamsBillingCountryEh, RefundListParamsBillingCountryYe, RefundListParamsBillingCountryZm, RefundListParamsBillingCountryZw:
		return true
	}
	return false
}

// Filter by currency
type RefundListParamsCurrency string

const (
	RefundListParamsCurrencyAed RefundListParamsCurrency = "AED"
	RefundListParamsCurrencyAll RefundListParamsCurrency = "ALL"
	RefundListParamsCurrencyAmd RefundListParamsCurrency = "AMD"
	RefundListParamsCurrencyAng RefundListParamsCurrency = "ANG"
	RefundListParamsCurrencyAoa RefundListParamsCurrency = "AOA"
	RefundListParamsCurrencyArs RefundListParamsCurrency = "ARS"
	RefundListParamsCurrencyAud RefundListParamsCurrency = "AUD"
	RefundListParamsCurrencyAwg RefundListParamsCurrency = "AWG"
	RefundListParamsCurrencyAzn RefundListParamsCurrency = "AZN"
	RefundListParamsCurrencyBam RefundListParamsCurrency = "BAM"
	RefundListParamsCurrencyBbd RefundListParamsCurrency = "BBD"
	RefundListParamsCurrencyBdt RefundListParamsCurrency = "BDT"
	RefundListParamsCurrencyBgn RefundListParamsCurrency = "BGN"
	RefundListParamsCurrencyBhd RefundListParamsCurrency = "BHD"
	RefundListParamsCurrencyBif RefundListParamsCurrency = "BIF"
	RefundListParamsCurrencyBmd RefundListParamsCurrency = "BMD"
	RefundListParamsCurrencyBnd RefundListParamsCurrency = "BND"
	RefundListParamsCurrencyBob RefundListParamsCurrency = "BOB"
	RefundListParamsCurrencyBrl RefundListParamsCurrency = "BRL"
	RefundListParamsCurrencyBsd RefundListParamsCurrency = "BSD"
	RefundListParamsCurrencyBwp RefundListParamsCurrency = "BWP"
	RefundListParamsCurrencyByn RefundListParamsCurrency = "BYN"
	RefundListParamsCurrencyBzd RefundListParamsCurrency = "BZD"
	RefundListParamsCurrencyCad RefundListParamsCurrency = "CAD"
	RefundListParamsCurrencyChf RefundListParamsCurrency = "CHF"
	RefundListParamsCurrencyClp RefundListParamsCurrency = "CLP"
	RefundListParamsCurrencyCny RefundListParamsCurrency = "CNY"
	RefundListParamsCurrencyCop RefundListParamsCurrency = "COP"
	RefundListParamsCurrencyCrc RefundListParamsCurrency = "CRC"
	RefundListParamsCurrencyCup RefundListParamsCurrency = "CUP"
	RefundListParamsCurrencyCve RefundListParamsCurrency = "CVE"
	RefundListParamsCurrencyCzk RefundListParamsCurrency = "CZK"
	RefundListParamsCurrencyDjf RefundListParamsCurrency = "DJF"
	RefundListParamsCurrencyDkk RefundListParamsCurrency = "DKK"
	RefundListParamsCurrencyDop RefundListParamsCurrency = "DOP"
	RefundListParamsCurrencyDzd RefundListParamsCurrency = "DZD"
	RefundListParamsCurrencyEgp RefundListParamsCurrency = "EGP"
	RefundListParamsCurrencyEtb RefundListParamsCurrency = "ETB"
	RefundListParamsCurrencyEur RefundListParamsCurrency = "EUR"
	RefundListParamsCurrencyFjd RefundListParamsCurrency = "FJD"
	RefundListParamsCurrencyFkp RefundListParamsCurrency = "FKP"
	RefundListParamsCurrencyGbp RefundListParamsCurrency = "GBP"
	RefundListParamsCurrencyGel RefundListParamsCurrency = "GEL"
	RefundListParamsCurrencyGhs RefundListParamsCurrency = "GHS"
	RefundListParamsCurrencyGip RefundListParamsCurrency = "GIP"
	RefundListParamsCurrencyGmd RefundListParamsCurrency = "GMD"
	RefundListParamsCurrencyGnf RefundListParamsCurrency = "GNF"
	RefundListParamsCurrencyGtq RefundListParamsCurrency = "GTQ"
	RefundListParamsCurrencyGyd RefundListParamsCurrency = "GYD"
	RefundListParamsCurrencyHkd RefundListParamsCurrency = "HKD"
	RefundListParamsCurrencyHnl RefundListParamsCurrency = "HNL"
	RefundListParamsCurrencyHrk RefundListParamsCurrency = "HRK"
	RefundListParamsCurrencyHtg RefundListParamsCurrency = "HTG"
	RefundListParamsCurrencyHuf RefundListParamsCurrency = "HUF"
	RefundListParamsCurrencyIdr RefundListParamsCurrency = "IDR"
	RefundListParamsCurrencyIls RefundListParamsCurrency = "ILS"
	RefundListParamsCurrencyInr RefundListParamsCurrency = "INR"
	RefundListParamsCurrencyIqd RefundListParamsCurrency = "IQD"
	RefundListParamsCurrencyJmd RefundListParamsCurrency = "JMD"
	RefundListParamsCurrencyJod RefundListParamsCurrency = "JOD"
	RefundListParamsCurrencyJpy RefundListParamsCurrency = "JPY"
	RefundListParamsCurrencyKes RefundListParamsCurrency = "KES"
	RefundListParamsCurrencyKgs RefundListParamsCurrency = "KGS"
	RefundListParamsCurrencyKhr RefundListParamsCurrency = "KHR"
	RefundListParamsCurrencyKmf RefundListParamsCurrency = "KMF"
	RefundListParamsCurrencyKrw RefundListParamsCurrency = "KRW"
	RefundListParamsCurrencyKwd RefundListParamsCurrency = "KWD"
	RefundListParamsCurrencyKyd RefundListParamsCurrency = "KYD"
	RefundListParamsCurrencyKzt RefundListParamsCurrency = "KZT"
	RefundListParamsCurrencyLak RefundListParamsCurrency = "LAK"
	RefundListParamsCurrencyLbp RefundListParamsCurrency = "LBP"
	RefundListParamsCurrencyLkr RefundListParamsCurrency = "LKR"
	RefundListParamsCurrencyLrd RefundListParamsCurrency = "LRD"
	RefundListParamsCurrencyLsl RefundListParamsCurrency = "LSL"
	RefundListParamsCurrencyLyd RefundListParamsCurrency = "LYD"
	RefundListParamsCurrencyMad RefundListParamsCurrency = "MAD"
	RefundListParamsCurrencyMdl RefundListParamsCurrency = "MDL"
	RefundListParamsCurrencyMga RefundListParamsCurrency = "MGA"
	RefundListParamsCurrencyMkd RefundListParamsCurrency = "MKD"
	RefundListParamsCurrencyMmk RefundListParamsCurrency = "MMK"
	RefundListParamsCurrencyMnt RefundListParamsCurrency = "MNT"
	RefundListParamsCurrencyMop RefundListParamsCurrency = "MOP"
	RefundListParamsCurrencyMru RefundListParamsCurrency = "MRU"
	RefundListParamsCurrencyMur RefundListParamsCurrency = "MUR"
	RefundListParamsCurrencyMvr RefundListParamsCurrency = "MVR"
	RefundListParamsCurrencyMwk RefundListParamsCurrency = "MWK"
	RefundListParamsCurrencyMxn RefundListParamsCurrency = "MXN"
	RefundListParamsCurrencyMyr RefundListParamsCurrency = "MYR"
	RefundListParamsCurrencyMzn RefundListParamsCurrency = "MZN"
	RefundListParamsCurrencyNad RefundListParamsCurrency = "NAD"
	RefundListParamsCurrencyNgn RefundListParamsCurrency = "NGN"
	RefundListParamsCurrencyNio RefundListParamsCurrency = "NIO"
	RefundListParamsCurrencyNok RefundListParamsCurrency = "NOK"
	RefundListParamsCurrencyNpr RefundListParamsCurrency = "NPR"
	RefundListParamsCurrencyNzd RefundListParamsCurrency = "NZD"
	RefundListParamsCurrencyOmr RefundListParamsCurrency = "OMR"
	RefundListParamsCurrencyPab RefundListParamsCurrency = "PAB"
	RefundListParamsCurrencyPen RefundListParamsCurrency = "PEN"
	RefundListParamsCurrencyPgk RefundListParamsCurrency = "PGK"
	RefundListParamsCurrencyPhp RefundListParamsCurrency = "PHP"
	RefundListParamsCurrencyPkr RefundListParamsCurrency = "PKR"
	RefundListParamsCurrencyPln RefundListParamsCurrency = "PLN"
	RefundListParamsCurrencyPyg RefundListParamsCurrency = "PYG"
	RefundListParamsCurrencyQar RefundListParamsCurrency = "QAR"
	RefundListParamsCurrencyRon RefundListParamsCurrency = "RON"
	RefundListParamsCurrencyRsd RefundListParamsCurrency = "RSD"
	RefundListParamsCurrencyRub RefundListParamsCurrency = "RUB"
	RefundListParamsCurrencyRwf RefundListParamsCurrency = "RWF"
	RefundListParamsCurrencySar RefundListParamsCurrency = "SAR"
	RefundListParamsCurrencySbd RefundListParamsCurrency = "SBD"
	RefundListParamsCurrencyScr RefundListParamsCurrency = "SCR"
	RefundListParamsCurrencySek RefundListParamsCurrency = "SEK"
	RefundListParamsCurrencySgd RefundListParamsCurrency = "SGD"
	RefundListParamsCurrencyShp RefundListParamsCurrency = "SHP"
	RefundListParamsCurrencySle RefundListParamsCurrency = "SLE"
	RefundListParamsCurrencySll RefundListParamsCurrency = "SLL"
	RefundListParamsCurrencySos RefundListParamsCurrency = "SOS"
	RefundListParamsCurrencySrd RefundListParamsCurrency = "SRD"
	RefundListParamsCurrencySsp RefundListParamsCurrency = "SSP"
	RefundListParamsCurrencyStn RefundListParamsCurrency = "STN"
	RefundListParamsCurrencySvc RefundListParamsCurrency = "SVC"
	RefundListParamsCurrencySzl RefundListParamsCurrency = "SZL"
	RefundListParamsCurrencyThb RefundListParamsCurrency = "THB"
	RefundListParamsCurrencyTnd RefundListParamsCurrency = "TND"
	RefundListParamsCurrencyTop RefundListParamsCurrency = "TOP"
	RefundListParamsCurrencyTry RefundListParamsCurrency = "TRY"
	RefundListParamsCurrencyTtd RefundListParamsCurrency = "TTD"
	RefundListParamsCurrencyTwd RefundListParamsCurrency = "TWD"
	RefundListParamsCurrencyTzs RefundListParamsCurrency = "TZS"
	RefundListParamsCurrencyUah RefundListParamsCurrency = "UAH"
	RefundListParamsCurrencyUgx RefundListParamsCurrency = "UGX"
	RefundListParamsCurrencyUsd RefundListParamsCurrency = "USD"
	RefundListParamsCurrencyUyu RefundListParamsCurrency = "UYU"
	RefundListParamsCurrencyUzs RefundListParamsCurrency = "UZS"
	RefundListParamsCurrencyVes RefundListParamsCurrency = "VES"
	RefundListParamsCurrencyVnd RefundListParamsCurrency = "VND"
	RefundListParamsCurrencyVuv RefundListParamsCurrency = "VUV"
	RefundListParamsCurrencyWst RefundListParamsCurrency = "WST"
	RefundListParamsCurrencyXaf RefundListParamsCurrency = "XAF"
	RefundListParamsCurrencyXcd RefundListParamsCurrency = "XCD"
	RefundListParamsCurrencyXof RefundListParamsCurrency = "XOF"
	RefundListParamsCurrencyXpf RefundListParamsCurrency = "XPF"
	RefundListParamsCurrencyYer RefundListParamsCurrency = "YER"
	RefundListParamsCurrencyZar RefundListParamsCurrency = "ZAR"
	RefundListParamsCurrencyZmw RefundListParamsCurrency = "ZMW"
)

func (r RefundListParamsCurrency) IsKnown() bool {
	switch r {
	case RefundListParamsCurrencyAed, RefundListParamsCurrencyAll, RefundListParamsCurrencyAmd, RefundListParamsCurrencyAng, RefundListParamsCurrencyAoa, RefundListParamsCurrencyArs, RefundListParamsCurrencyAud, RefundListParamsCurrencyAwg, RefundListParamsCurrencyAzn, RefundListParamsCurrencyBam, RefundListParamsCurrencyBbd, RefundListParamsCurrencyBdt, RefundListParamsCurrencyBgn, RefundListParamsCurrencyBhd, RefundListParamsCurrencyBif, RefundListParamsCurrencyBmd, RefundListParamsCurrencyBnd, RefundListParamsCurrencyBob, RefundListParamsCurrencyBrl, RefundListParamsCurrencyBsd, RefundListParamsCurrencyBwp, RefundListParamsCurrencyByn, RefundListParamsCurrencyBzd, RefundListParamsCurrencyCad, RefundListParamsCurrencyChf, RefundListParamsCurrencyClp, RefundListParamsCurrencyCny, RefundListParamsCurrencyCop, RefundListParamsCurrencyCrc, RefundListParamsCurrencyCup, RefundListParamsCurrencyCve, RefundListParamsCurrencyCzk, RefundListParamsCurrencyDjf, RefundListParamsCurrencyDkk, RefundListParamsCurrencyDop, RefundListParamsCurrencyDzd, RefundListParamsCurrencyEgp, RefundListParamsCurrencyEtb, RefundListParamsCurrencyEur, RefundListParamsCurrencyFjd, RefundListParamsCurrencyFkp, RefundListParamsCurrencyGbp, RefundListParamsCurrencyGel, RefundListParamsCurrencyGhs, RefundListParamsCurrencyGip, RefundListParamsCurrencyGmd, RefundListParamsCurrencyGnf, RefundListParamsCurrencyGtq, RefundListParamsCurrencyGyd, RefundListParamsCurrencyHkd, RefundListParamsCurrencyHnl, RefundListParamsCurrencyHrk, RefundListParamsCurrencyHtg, RefundListParamsCurrencyHuf, RefundListParamsCurrencyIdr, RefundListParamsCurrencyIls, RefundListParamsCurrencyInr, RefundListParamsCurrencyIqd, RefundListParamsCurrencyJmd, RefundListParamsCurrencyJod, RefundListParamsCurrencyJpy, RefundListParamsCurrencyKes, RefundListParamsCurrencyKgs, RefundListParamsCurrencyKhr, RefundListParamsCurrencyKmf, RefundListParamsCurrencyKrw, RefundListParamsCurrencyKwd, RefundListParamsCurrencyKyd, RefundListParamsCurrencyKzt, RefundListParamsCurrencyLak, RefundListParamsCurrencyLbp, RefundListParamsCurrencyLkr, RefundListParamsCurrencyLrd, RefundListParamsCurrencyLsl, RefundListParamsCurrencyLyd, RefundListParamsCurrencyMad, RefundListParamsCurrencyMdl, RefundListParamsCurrencyMga, RefundListParamsCurrencyMkd, RefundListParamsCurrencyMmk, RefundListParamsCurrencyMnt, RefundListParamsCurrencyMop, RefundListParamsCurrencyMru, RefundListParamsCurrencyMur, RefundListParamsCurrencyMvr, RefundListParamsCurrencyMwk, RefundListParamsCurrencyMxn, RefundListParamsCurrencyMyr, RefundListParamsCurrencyMzn, RefundListParamsCurrencyNad, RefundListParamsCurrencyNgn, RefundListParamsCurrencyNio, RefundListParamsCurrencyNok, RefundListParamsCurrencyNpr, RefundListParamsCurrencyNzd, RefundListParamsCurrencyOmr, RefundListParamsCurrencyPab, RefundListParamsCurrencyPen, RefundListParamsCurrencyPgk, RefundListParamsCurrencyPhp, RefundListParamsCurrencyPkr, RefundListParamsCurrencyPln, RefundListParamsCurrencyPyg, RefundListParamsCurrencyQar, RefundListParamsCurrencyRon, RefundListParamsCurrencyRsd, RefundListParamsCurrencyRub, RefundListParamsCurrencyRwf, RefundListParamsCurrencySar, RefundListParamsCurrencySbd, RefundListParamsCurrencyScr, RefundListParamsCurrencySek, RefundListParamsCurrencySgd, RefundListParamsCurrencyShp, RefundListParamsCurrencySle, RefundListParamsCurrencySll, RefundListParamsCurrencySos, RefundListParamsCurrencySrd, RefundListParamsCurrencySsp, RefundListParamsCurrencyStn, RefundListParamsCurrencySvc, RefundListParamsCurrencySzl, RefundListParamsCurrencyThb, RefundListParamsCurrencyTnd, RefundListParamsCurrencyTop, RefundListParamsCurrencyTry, RefundListParamsCurrencyTtd, RefundListParamsCurrencyTwd, RefundListParamsCurrencyTzs, RefundListParamsCurrencyUah, RefundListParamsCurrencyUgx, RefundListParamsCurrencyUsd, RefundListParamsCurrencyUyu, RefundListParamsCurrencyUzs, RefundListParamsCurrencyVes, RefundListParamsCurrencyVnd, RefundListParamsCurrencyVuv, RefundListParamsCurrencyWst, RefundListParamsCurrencyXaf, RefundListParamsCurrencyXcd, RefundListParamsCurrencyXof, RefundListParamsCurrencyXpf, RefundListParamsCurrencyYer, RefundListParamsCurrencyZar, RefundListParamsCurrencyZmw:
		return true
	}
	return false
}

// The field that sets the order of the list. The default is `created_at`. `amount`
// needs a `currency` filter. Refunds with the same value are in `created_at`
// order, then in `refund_id` order. These orders also follow `sort_order`.
type RefundListParamsSortBy string

const (
	RefundListParamsSortByCreatedAt RefundListParamsSortBy = "created_at"
	RefundListParamsSortByAmount    RefundListParamsSortBy = "amount"
)

func (r RefundListParamsSortBy) IsKnown() bool {
	switch r {
	case RefundListParamsSortByCreatedAt, RefundListParamsSortByAmount:
		return true
	}
	return false
}

// The direction of the sort. The default is `desc`.
type RefundListParamsSortOrder string

const (
	RefundListParamsSortOrderAsc  RefundListParamsSortOrder = "asc"
	RefundListParamsSortOrderDesc RefundListParamsSortOrder = "desc"
)

func (r RefundListParamsSortOrder) IsKnown() bool {
	switch r {
	case RefundListParamsSortOrderAsc, RefundListParamsSortOrderDesc:
		return true
	}
	return false
}

// Filter by status
type RefundListParamsStatus string

const (
	RefundListParamsStatusSucceeded RefundListParamsStatus = "succeeded"
	RefundListParamsStatusFailed    RefundListParamsStatus = "failed"
	RefundListParamsStatusPending   RefundListParamsStatus = "pending"
	RefundListParamsStatusReview    RefundListParamsStatus = "review"
)

func (r RefundListParamsStatus) IsKnown() bool {
	switch r {
	case RefundListParamsStatusSucceeded, RefundListParamsStatusFailed, RefundListParamsStatusPending, RefundListParamsStatusReview:
		return true
	}
	return false
}
