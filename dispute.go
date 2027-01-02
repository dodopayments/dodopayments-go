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

// DisputeService contains methods and other services that help with interacting
// with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewDisputeService] method instead.
type DisputeService struct {
	Options       []option.RequestOption
	Evidences     *DisputeEvidenceService
	EvidenceFiles *DisputeEvidenceFileService
}

// NewDisputeService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewDisputeService(opts ...option.RequestOption) (r *DisputeService) {
	r = &DisputeService{}
	r.Options = opts
	r.Evidences = NewDisputeEvidenceService(opts...)
	r.EvidenceFiles = NewDisputeEvidenceFileService(opts...)
	return
}

func (r *DisputeService) Get(ctx context.Context, disputeID string, opts ...option.RequestOption) (res *GetDispute, err error) {
	opts = slices.Concat(r.Options, opts)
	if disputeID == "" {
		err = errors.New("missing required dispute_id parameter")
		return nil, err
	}
	if disputeID == "." || disputeID == ".." {
		err = errors.New(`invalid dispute_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("disputes/%s", url.PathEscape(disputeID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

func (r *DisputeService) List(ctx context.Context, query DisputeListParams, opts ...option.RequestOption) (res *pagination.DefaultPageNumberPagination[DisputeListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "disputes"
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

func (r *DisputeService) ListAutoPaging(ctx context.Context, query DisputeListParams, opts ...option.RequestOption) *pagination.DefaultPageNumberPaginationAutoPager[DisputeListResponse] {
	return pagination.NewDefaultPageNumberPaginationAutoPager(r.List(ctx, query, opts...))
}

// Accept an open dispute.
func (r *DisputeService) Accept(ctx context.Context, disputeID string, opts ...option.RequestOption) (res *GetDispute, err error) {
	opts = slices.Concat(r.Options, opts)
	if disputeID == "" {
		err = errors.New("missing required dispute_id parameter")
		return nil, err
	}
	if disputeID == "." || disputeID == ".." {
		err = errors.New(`invalid dispute_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("disputes/%s/accept", url.PathEscape(disputeID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// If the dispute has a draft evidence from the dashboard, the draft becomes the
// evidence. Each field that you send replaces the draft value. Each field that you
// do not send keeps the draft value. A `files` list replaces the draft files.
func (r *DisputeService) Challenge(ctx context.Context, disputeID string, body DisputeChallengeParams, opts ...option.RequestOption) (res *GetDispute, err error) {
	opts = slices.Concat(r.Options, opts)
	if disputeID == "" {
		err = errors.New("missing required dispute_id parameter")
		return nil, err
	}
	if disputeID == "." || disputeID == ".." {
		err = errors.New(`invalid dispute_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("disputes/%s/challenge", url.PathEscape(disputeID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type Dispute struct {
	// The amount involved in the dispute, represented as a string to accommodate
	// precision.
	Amount string `json:"amount" api:"required"`
	// The unique identifier of the business involved in the dispute.
	BusinessID string `json:"business_id" api:"required"`
	// The timestamp of when the dispute was created, in UTC.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The currency of the disputed amount, represented as an ISO 4217 currency code.
	Currency string `json:"currency" api:"required"`
	// The unique identifier of the dispute.
	DisputeID string `json:"dispute_id" api:"required"`
	// The current stage of the dispute process.
	DisputeStage DisputeStage `json:"dispute_stage" api:"required"`
	// The current status of the dispute.
	DisputeStatus DisputeStatus `json:"dispute_status" api:"required"`
	// The unique identifier of the payment associated with the dispute.
	PaymentID string `json:"payment_id" api:"required"`
	// The time by which the merchant must respond to the dispute, in UTC. An open
	// dispute that has no response by this time is accepted.
	RespondBy time.Time `json:"respond_by" api:"required" format:"date-time"`
	// Dodo's fee for this dispute, net of reversals. It changes when the dispute is
	// resolved through Visa RDR. Null when no fee applies.
	Fee FeeAmount `json:"fee" api:"nullable"`
	// Whether the dispute was resolved by Rapid Dispute Resolution
	IsResolvedByRdr bool `json:"is_resolved_by_rdr" api:"nullable"`
	// Remarks
	Remarks string      `json:"remarks" api:"nullable"`
	JSON    disputeJSON `json:"-"`
}

// disputeJSON contains the JSON metadata for the struct [Dispute]
type disputeJSON struct {
	Amount          apijson.Field
	BusinessID      apijson.Field
	CreatedAt       apijson.Field
	Currency        apijson.Field
	DisputeID       apijson.Field
	DisputeStage    apijson.Field
	DisputeStatus   apijson.Field
	PaymentID       apijson.Field
	RespondBy       apijson.Field
	Fee             apijson.Field
	IsResolvedByRdr apijson.Field
	Remarks         apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *Dispute) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r disputeJSON) RawJSON() string {
	return r.raw
}

type DisputeStage string

const (
	DisputeStagePreDispute     DisputeStage = "pre_dispute"
	DisputeStageDispute        DisputeStage = "dispute"
	DisputeStagePreArbitration DisputeStage = "pre_arbitration"
)

func (r DisputeStage) IsKnown() bool {
	switch r {
	case DisputeStagePreDispute, DisputeStageDispute, DisputeStagePreArbitration:
		return true
	}
	return false
}

type DisputeStatus string

const (
	DisputeStatusDisputeOpened     DisputeStatus = "dispute_opened"
	DisputeStatusDisputeExpired    DisputeStatus = "dispute_expired"
	DisputeStatusDisputeAccepted   DisputeStatus = "dispute_accepted"
	DisputeStatusDisputeCancelled  DisputeStatus = "dispute_cancelled"
	DisputeStatusDisputeChallenged DisputeStatus = "dispute_challenged"
	DisputeStatusDisputeWon        DisputeStatus = "dispute_won"
	DisputeStatusDisputeLost       DisputeStatus = "dispute_lost"
)

func (r DisputeStatus) IsKnown() bool {
	switch r {
	case DisputeStatusDisputeOpened, DisputeStatusDisputeExpired, DisputeStatusDisputeAccepted, DisputeStatusDisputeCancelled, DisputeStatusDisputeChallenged, DisputeStatusDisputeWon, DisputeStatusDisputeLost:
		return true
	}
	return false
}

type GetDispute struct {
	// The policy links that the customer accepted, one item for each brand.
	AcceptedPolicies []AcceptedPolicy `json:"accepted_policies" api:"required"`
	// The amount involved in the dispute, represented as a string to accommodate
	// precision.
	Amount string `json:"amount" api:"required"`
	// Brand id this dispute belongs to
	BrandID string `json:"brand_id" api:"required"`
	// The unique identifier of the business involved in the dispute.
	BusinessID string `json:"business_id" api:"required"`
	// The timestamp of when the dispute was created, in UTC.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The currency of the disputed amount, represented as an ISO 4217 currency code.
	Currency string `json:"currency" api:"required"`
	// The customer who filed the dispute
	Customer CustomerLimitedDetails `json:"customer" api:"required"`
	// The unique identifier of the dispute.
	DisputeID string `json:"dispute_id" api:"required"`
	// The current stage of the dispute process.
	DisputeStage DisputeStage `json:"dispute_stage" api:"required"`
	// The current status of the dispute.
	DisputeStatus DisputeStatus `json:"dispute_status" api:"required"`
	// The unique identifier of the payment associated with the dispute.
	PaymentID string `json:"payment_id" api:"required"`
	// Which processor handled the underlying payment. `stripe` / `adyen` for BYOP
	// routes (the merchant's own payment connector); `dodo` for everything Dodo
	// processed itself.
	PaymentProvider GetDisputePaymentProvider `json:"payment_provider" api:"required"`
	// The time by which the merchant must respond to the dispute, in UTC. An open
	// dispute that has no response by this time is accepted.
	RespondBy time.Time `json:"respond_by" api:"required" format:"date-time"`
	// The last save of the draft evidence of the merchant. Null when the dispute has
	// no draft.
	DraftUpdatedAt time.Time `json:"draft_updated_at" api:"nullable" format:"date-time"`
	// Dodo's fee for this dispute, net of reversals. It changes when the dispute is
	// resolved through Visa RDR. Null when no fee applies.
	Fee FeeAmount `json:"fee" api:"nullable"`
	// Whether the dispute was resolved by Rapid Dispute Resolution
	IsResolvedByRdr bool `json:"is_resolved_by_rdr" api:"nullable"`
	// The card network that has the reason code in its code list, for example `visa`
	// or `upi`. If no list has the code, this is the network of the payment.
	Network string `json:"network" api:"nullable"`
	// The reason code that the card network gave to the dispute, for example `10.4`.
	NetworkReasonCode string `json:"network_reason_code" api:"nullable"`
	// Reason for the dispute
	Reason string `json:"reason" api:"nullable"`
	// A short name for the dispute reason, for example "Fraud: card-absent
	// transaction".
	ReasonTitle string `json:"reason_title" api:"nullable"`
	// Remarks
	Remarks string `json:"remarks" api:"nullable"`
	// The time when the customer accepted the policy links of the merchant at
	// checkout. For a payment of a subscription, this is the acceptance of the first
	// payment. Null when the customer accepted no policy links.
	TermsAcceptedAt time.Time      `json:"terms_accepted_at" api:"nullable" format:"date-time"`
	JSON            getDisputeJSON `json:"-"`
}

// getDisputeJSON contains the JSON metadata for the struct [GetDispute]
type getDisputeJSON struct {
	AcceptedPolicies  apijson.Field
	Amount            apijson.Field
	BrandID           apijson.Field
	BusinessID        apijson.Field
	CreatedAt         apijson.Field
	Currency          apijson.Field
	Customer          apijson.Field
	DisputeID         apijson.Field
	DisputeStage      apijson.Field
	DisputeStatus     apijson.Field
	PaymentID         apijson.Field
	PaymentProvider   apijson.Field
	RespondBy         apijson.Field
	DraftUpdatedAt    apijson.Field
	Fee               apijson.Field
	IsResolvedByRdr   apijson.Field
	Network           apijson.Field
	NetworkReasonCode apijson.Field
	Reason            apijson.Field
	ReasonTitle       apijson.Field
	Remarks           apijson.Field
	TermsAcceptedAt   apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *GetDispute) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r getDisputeJSON) RawJSON() string {
	return r.raw
}

// Which processor handled the underlying payment. `stripe` / `adyen` for BYOP
// routes (the merchant's own payment connector); `dodo` for everything Dodo
// processed itself.
type GetDisputePaymentProvider string

const (
	GetDisputePaymentProviderStripe GetDisputePaymentProvider = "stripe"
	GetDisputePaymentProviderAdyen  GetDisputePaymentProvider = "adyen"
	GetDisputePaymentProviderDodo   GetDisputePaymentProvider = "dodo"
)

func (r GetDisputePaymentProvider) IsKnown() bool {
	switch r {
	case GetDisputePaymentProviderStripe, GetDisputePaymentProviderAdyen, GetDisputePaymentProviderDodo:
		return true
	}
	return false
}

type DisputeListResponse struct {
	// The amount involved in the dispute, represented as a string to accommodate
	// precision.
	Amount string `json:"amount" api:"required"`
	// The unique identifier of the business involved in the dispute.
	BusinessID string `json:"business_id" api:"required"`
	// The timestamp of when the dispute was created, in UTC.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The currency of the disputed amount, represented as an ISO 4217 currency code.
	Currency string `json:"currency" api:"required"`
	// The unique identifier of the dispute.
	DisputeID string `json:"dispute_id" api:"required"`
	// The current stage of the dispute process.
	DisputeStage DisputeStage `json:"dispute_stage" api:"required"`
	// The current status of the dispute.
	DisputeStatus DisputeStatus `json:"dispute_status" api:"required"`
	// The unique identifier of the payment associated with the dispute.
	PaymentID string `json:"payment_id" api:"required"`
	// Which processor handled the underlying payment. `stripe` / `adyen` for BYOP
	// routes (the merchant's own payment connector); `dodo` for everything Dodo
	// processed itself.
	PaymentProvider DisputeListResponsePaymentProvider `json:"payment_provider" api:"required"`
	// The time by which the merchant must respond to the dispute, in UTC. An open
	// dispute that has no response by this time is accepted.
	RespondBy time.Time `json:"respond_by" api:"required" format:"date-time"`
	// The email of the customer who filed the dispute. Null when the dispute has no
	// customer.
	CustomerEmail string `json:"customer_email" api:"nullable"`
	// The last save of the draft evidence of the merchant. Null when the dispute has
	// no draft.
	DraftUpdatedAt time.Time `json:"draft_updated_at" api:"nullable" format:"date-time"`
	// Whether the dispute was resolved by Rapid Dispute Resolution
	IsResolvedByRdr bool `json:"is_resolved_by_rdr" api:"nullable"`
	// The card network that has the reason code in its code list, for example `visa`
	// or `upi`. If no list has the code, this is the network of the payment.
	Network string `json:"network" api:"nullable"`
	// The reason code that the card network gave to the dispute, for example `10.4`.
	NetworkReasonCode string `json:"network_reason_code" api:"nullable"`
	// A short name for the dispute reason, for example "Fraud: card-absent
	// transaction".
	ReasonTitle string                  `json:"reason_title" api:"nullable"`
	JSON        disputeListResponseJSON `json:"-"`
}

// disputeListResponseJSON contains the JSON metadata for the struct
// [DisputeListResponse]
type disputeListResponseJSON struct {
	Amount            apijson.Field
	BusinessID        apijson.Field
	CreatedAt         apijson.Field
	Currency          apijson.Field
	DisputeID         apijson.Field
	DisputeStage      apijson.Field
	DisputeStatus     apijson.Field
	PaymentID         apijson.Field
	PaymentProvider   apijson.Field
	RespondBy         apijson.Field
	CustomerEmail     apijson.Field
	DraftUpdatedAt    apijson.Field
	IsResolvedByRdr   apijson.Field
	Network           apijson.Field
	NetworkReasonCode apijson.Field
	ReasonTitle       apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *DisputeListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r disputeListResponseJSON) RawJSON() string {
	return r.raw
}

// Which processor handled the underlying payment. `stripe` / `adyen` for BYOP
// routes (the merchant's own payment connector); `dodo` for everything Dodo
// processed itself.
type DisputeListResponsePaymentProvider string

const (
	DisputeListResponsePaymentProviderStripe DisputeListResponsePaymentProvider = "stripe"
	DisputeListResponsePaymentProviderAdyen  DisputeListResponsePaymentProvider = "adyen"
	DisputeListResponsePaymentProviderDodo   DisputeListResponsePaymentProvider = "dodo"
)

func (r DisputeListResponsePaymentProvider) IsKnown() bool {
	switch r {
	case DisputeListResponsePaymentProviderStripe, DisputeListResponsePaymentProviderAdyen, DisputeListResponsePaymentProviderDodo:
		return true
	}
	return false
}

type DisputeListParams struct {
	// Get the disputes with an `amount` that is equal to or more than this value, in
	// the smallest unit of the dispute currency.
	AmountGte param.Field[int64] `query:"amount_gte"`
	// Get the disputes with an `amount` that is equal to or less than this value, in
	// the smallest unit of the dispute currency.
	AmountLte param.Field[int64] `query:"amount_lte"`
	// Filter by the billing country of the disputed payment. Each dispute in the list
	// is for a payment with one of these countries.
	BillingCountry param.Field[[]DisputeListParamsBillingCountry] `query:"billing_country"`
	// Get events after this created time
	CreatedAtGte param.Field[time.Time] `query:"created_at_gte" format:"date-time"`
	// Get events created before this time
	CreatedAtLte param.Field[time.Time] `query:"created_at_lte" format:"date-time"`
	// Filter by the currency of the disputed amount.
	Currency param.Field[DisputeListParamsCurrency] `query:"currency"`
	// Filter by customer_id
	CustomerID param.Field[string] `query:"customer_id"`
	// Filter by dispute stage
	DisputeStage param.Field[DisputeListParamsDisputeStage] `query:"dispute_stage"`
	// Filter by more than one stage. Each dispute in the list has one of these stages.
	// With `dispute_stage`, each dispute must also have that stage.
	DisputeStages param.Field[[]DisputeStage] `query:"dispute_stages"`
	// Filter by dispute status
	DisputeStatus param.Field[DisputeListParamsDisputeStatus] `query:"dispute_status"`
	// Filter by more than one status. Each dispute in the list has one of these
	// statuses. With `dispute_status`, each dispute must also have that status.
	DisputeStatuses param.Field[[]DisputeStatus] `query:"dispute_statuses"`
	// Page number default is 0
	PageNumber param.Field[int64] `query:"page_number"`
	// Page size default is 10 max is 100
	PageSize param.Field[int64] `query:"page_size"`
	// The column that sets the order. The default is `created_at`. With `respond_by`,
	// open disputes are first, then the deadline in the direction of `sort_order`. To
	// show the nearest deadline first, send `sort_order=asc`.
	SortBy param.Field[DisputeListParamsSortBy] `query:"sort_by"`
	// The sort direction. The default is `desc`.
	SortOrder param.Field[DisputeListParamsSortOrder] `query:"sort_order"`
}

// URLQuery serializes [DisputeListParams]'s query parameters as `url.Values`.
func (r DisputeListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// ISO country code alpha2 variant
type DisputeListParamsBillingCountry string

const (
	DisputeListParamsBillingCountryAf DisputeListParamsBillingCountry = "AF"
	DisputeListParamsBillingCountryAx DisputeListParamsBillingCountry = "AX"
	DisputeListParamsBillingCountryAl DisputeListParamsBillingCountry = "AL"
	DisputeListParamsBillingCountryDz DisputeListParamsBillingCountry = "DZ"
	DisputeListParamsBillingCountryAs DisputeListParamsBillingCountry = "AS"
	DisputeListParamsBillingCountryAd DisputeListParamsBillingCountry = "AD"
	DisputeListParamsBillingCountryAo DisputeListParamsBillingCountry = "AO"
	DisputeListParamsBillingCountryAI DisputeListParamsBillingCountry = "AI"
	DisputeListParamsBillingCountryAq DisputeListParamsBillingCountry = "AQ"
	DisputeListParamsBillingCountryAg DisputeListParamsBillingCountry = "AG"
	DisputeListParamsBillingCountryAr DisputeListParamsBillingCountry = "AR"
	DisputeListParamsBillingCountryAm DisputeListParamsBillingCountry = "AM"
	DisputeListParamsBillingCountryAw DisputeListParamsBillingCountry = "AW"
	DisputeListParamsBillingCountryAu DisputeListParamsBillingCountry = "AU"
	DisputeListParamsBillingCountryAt DisputeListParamsBillingCountry = "AT"
	DisputeListParamsBillingCountryAz DisputeListParamsBillingCountry = "AZ"
	DisputeListParamsBillingCountryBs DisputeListParamsBillingCountry = "BS"
	DisputeListParamsBillingCountryBh DisputeListParamsBillingCountry = "BH"
	DisputeListParamsBillingCountryBd DisputeListParamsBillingCountry = "BD"
	DisputeListParamsBillingCountryBb DisputeListParamsBillingCountry = "BB"
	DisputeListParamsBillingCountryBy DisputeListParamsBillingCountry = "BY"
	DisputeListParamsBillingCountryBe DisputeListParamsBillingCountry = "BE"
	DisputeListParamsBillingCountryBz DisputeListParamsBillingCountry = "BZ"
	DisputeListParamsBillingCountryBj DisputeListParamsBillingCountry = "BJ"
	DisputeListParamsBillingCountryBm DisputeListParamsBillingCountry = "BM"
	DisputeListParamsBillingCountryBt DisputeListParamsBillingCountry = "BT"
	DisputeListParamsBillingCountryBo DisputeListParamsBillingCountry = "BO"
	DisputeListParamsBillingCountryBq DisputeListParamsBillingCountry = "BQ"
	DisputeListParamsBillingCountryBa DisputeListParamsBillingCountry = "BA"
	DisputeListParamsBillingCountryBw DisputeListParamsBillingCountry = "BW"
	DisputeListParamsBillingCountryBv DisputeListParamsBillingCountry = "BV"
	DisputeListParamsBillingCountryBr DisputeListParamsBillingCountry = "BR"
	DisputeListParamsBillingCountryIo DisputeListParamsBillingCountry = "IO"
	DisputeListParamsBillingCountryBn DisputeListParamsBillingCountry = "BN"
	DisputeListParamsBillingCountryBg DisputeListParamsBillingCountry = "BG"
	DisputeListParamsBillingCountryBf DisputeListParamsBillingCountry = "BF"
	DisputeListParamsBillingCountryBi DisputeListParamsBillingCountry = "BI"
	DisputeListParamsBillingCountryKh DisputeListParamsBillingCountry = "KH"
	DisputeListParamsBillingCountryCm DisputeListParamsBillingCountry = "CM"
	DisputeListParamsBillingCountryCa DisputeListParamsBillingCountry = "CA"
	DisputeListParamsBillingCountryCv DisputeListParamsBillingCountry = "CV"
	DisputeListParamsBillingCountryKy DisputeListParamsBillingCountry = "KY"
	DisputeListParamsBillingCountryCf DisputeListParamsBillingCountry = "CF"
	DisputeListParamsBillingCountryTd DisputeListParamsBillingCountry = "TD"
	DisputeListParamsBillingCountryCl DisputeListParamsBillingCountry = "CL"
	DisputeListParamsBillingCountryCn DisputeListParamsBillingCountry = "CN"
	DisputeListParamsBillingCountryCx DisputeListParamsBillingCountry = "CX"
	DisputeListParamsBillingCountryCc DisputeListParamsBillingCountry = "CC"
	DisputeListParamsBillingCountryCo DisputeListParamsBillingCountry = "CO"
	DisputeListParamsBillingCountryKm DisputeListParamsBillingCountry = "KM"
	DisputeListParamsBillingCountryCg DisputeListParamsBillingCountry = "CG"
	DisputeListParamsBillingCountryCd DisputeListParamsBillingCountry = "CD"
	DisputeListParamsBillingCountryCk DisputeListParamsBillingCountry = "CK"
	DisputeListParamsBillingCountryCr DisputeListParamsBillingCountry = "CR"
	DisputeListParamsBillingCountryCi DisputeListParamsBillingCountry = "CI"
	DisputeListParamsBillingCountryHr DisputeListParamsBillingCountry = "HR"
	DisputeListParamsBillingCountryCu DisputeListParamsBillingCountry = "CU"
	DisputeListParamsBillingCountryCw DisputeListParamsBillingCountry = "CW"
	DisputeListParamsBillingCountryCy DisputeListParamsBillingCountry = "CY"
	DisputeListParamsBillingCountryCz DisputeListParamsBillingCountry = "CZ"
	DisputeListParamsBillingCountryDk DisputeListParamsBillingCountry = "DK"
	DisputeListParamsBillingCountryDj DisputeListParamsBillingCountry = "DJ"
	DisputeListParamsBillingCountryDm DisputeListParamsBillingCountry = "DM"
	DisputeListParamsBillingCountryDo DisputeListParamsBillingCountry = "DO"
	DisputeListParamsBillingCountryEc DisputeListParamsBillingCountry = "EC"
	DisputeListParamsBillingCountryEg DisputeListParamsBillingCountry = "EG"
	DisputeListParamsBillingCountrySv DisputeListParamsBillingCountry = "SV"
	DisputeListParamsBillingCountryGq DisputeListParamsBillingCountry = "GQ"
	DisputeListParamsBillingCountryEr DisputeListParamsBillingCountry = "ER"
	DisputeListParamsBillingCountryEe DisputeListParamsBillingCountry = "EE"
	DisputeListParamsBillingCountryEt DisputeListParamsBillingCountry = "ET"
	DisputeListParamsBillingCountryFk DisputeListParamsBillingCountry = "FK"
	DisputeListParamsBillingCountryFo DisputeListParamsBillingCountry = "FO"
	DisputeListParamsBillingCountryFj DisputeListParamsBillingCountry = "FJ"
	DisputeListParamsBillingCountryFi DisputeListParamsBillingCountry = "FI"
	DisputeListParamsBillingCountryFr DisputeListParamsBillingCountry = "FR"
	DisputeListParamsBillingCountryGf DisputeListParamsBillingCountry = "GF"
	DisputeListParamsBillingCountryPf DisputeListParamsBillingCountry = "PF"
	DisputeListParamsBillingCountryTf DisputeListParamsBillingCountry = "TF"
	DisputeListParamsBillingCountryGa DisputeListParamsBillingCountry = "GA"
	DisputeListParamsBillingCountryGm DisputeListParamsBillingCountry = "GM"
	DisputeListParamsBillingCountryGe DisputeListParamsBillingCountry = "GE"
	DisputeListParamsBillingCountryDe DisputeListParamsBillingCountry = "DE"
	DisputeListParamsBillingCountryGh DisputeListParamsBillingCountry = "GH"
	DisputeListParamsBillingCountryGi DisputeListParamsBillingCountry = "GI"
	DisputeListParamsBillingCountryGr DisputeListParamsBillingCountry = "GR"
	DisputeListParamsBillingCountryGl DisputeListParamsBillingCountry = "GL"
	DisputeListParamsBillingCountryGd DisputeListParamsBillingCountry = "GD"
	DisputeListParamsBillingCountryGp DisputeListParamsBillingCountry = "GP"
	DisputeListParamsBillingCountryGu DisputeListParamsBillingCountry = "GU"
	DisputeListParamsBillingCountryGt DisputeListParamsBillingCountry = "GT"
	DisputeListParamsBillingCountryGg DisputeListParamsBillingCountry = "GG"
	DisputeListParamsBillingCountryGn DisputeListParamsBillingCountry = "GN"
	DisputeListParamsBillingCountryGw DisputeListParamsBillingCountry = "GW"
	DisputeListParamsBillingCountryGy DisputeListParamsBillingCountry = "GY"
	DisputeListParamsBillingCountryHt DisputeListParamsBillingCountry = "HT"
	DisputeListParamsBillingCountryHm DisputeListParamsBillingCountry = "HM"
	DisputeListParamsBillingCountryVa DisputeListParamsBillingCountry = "VA"
	DisputeListParamsBillingCountryHn DisputeListParamsBillingCountry = "HN"
	DisputeListParamsBillingCountryHk DisputeListParamsBillingCountry = "HK"
	DisputeListParamsBillingCountryHu DisputeListParamsBillingCountry = "HU"
	DisputeListParamsBillingCountryIs DisputeListParamsBillingCountry = "IS"
	DisputeListParamsBillingCountryIn DisputeListParamsBillingCountry = "IN"
	DisputeListParamsBillingCountryID DisputeListParamsBillingCountry = "ID"
	DisputeListParamsBillingCountryIr DisputeListParamsBillingCountry = "IR"
	DisputeListParamsBillingCountryIq DisputeListParamsBillingCountry = "IQ"
	DisputeListParamsBillingCountryIe DisputeListParamsBillingCountry = "IE"
	DisputeListParamsBillingCountryIm DisputeListParamsBillingCountry = "IM"
	DisputeListParamsBillingCountryIl DisputeListParamsBillingCountry = "IL"
	DisputeListParamsBillingCountryIt DisputeListParamsBillingCountry = "IT"
	DisputeListParamsBillingCountryJm DisputeListParamsBillingCountry = "JM"
	DisputeListParamsBillingCountryJp DisputeListParamsBillingCountry = "JP"
	DisputeListParamsBillingCountryJe DisputeListParamsBillingCountry = "JE"
	DisputeListParamsBillingCountryJo DisputeListParamsBillingCountry = "JO"
	DisputeListParamsBillingCountryKz DisputeListParamsBillingCountry = "KZ"
	DisputeListParamsBillingCountryKe DisputeListParamsBillingCountry = "KE"
	DisputeListParamsBillingCountryKi DisputeListParamsBillingCountry = "KI"
	DisputeListParamsBillingCountryKp DisputeListParamsBillingCountry = "KP"
	DisputeListParamsBillingCountryKr DisputeListParamsBillingCountry = "KR"
	DisputeListParamsBillingCountryKw DisputeListParamsBillingCountry = "KW"
	DisputeListParamsBillingCountryKg DisputeListParamsBillingCountry = "KG"
	DisputeListParamsBillingCountryLa DisputeListParamsBillingCountry = "LA"
	DisputeListParamsBillingCountryLv DisputeListParamsBillingCountry = "LV"
	DisputeListParamsBillingCountryLb DisputeListParamsBillingCountry = "LB"
	DisputeListParamsBillingCountryLs DisputeListParamsBillingCountry = "LS"
	DisputeListParamsBillingCountryLr DisputeListParamsBillingCountry = "LR"
	DisputeListParamsBillingCountryLy DisputeListParamsBillingCountry = "LY"
	DisputeListParamsBillingCountryLi DisputeListParamsBillingCountry = "LI"
	DisputeListParamsBillingCountryLt DisputeListParamsBillingCountry = "LT"
	DisputeListParamsBillingCountryLu DisputeListParamsBillingCountry = "LU"
	DisputeListParamsBillingCountryMo DisputeListParamsBillingCountry = "MO"
	DisputeListParamsBillingCountryMk DisputeListParamsBillingCountry = "MK"
	DisputeListParamsBillingCountryMg DisputeListParamsBillingCountry = "MG"
	DisputeListParamsBillingCountryMw DisputeListParamsBillingCountry = "MW"
	DisputeListParamsBillingCountryMy DisputeListParamsBillingCountry = "MY"
	DisputeListParamsBillingCountryMv DisputeListParamsBillingCountry = "MV"
	DisputeListParamsBillingCountryMl DisputeListParamsBillingCountry = "ML"
	DisputeListParamsBillingCountryMt DisputeListParamsBillingCountry = "MT"
	DisputeListParamsBillingCountryMh DisputeListParamsBillingCountry = "MH"
	DisputeListParamsBillingCountryMq DisputeListParamsBillingCountry = "MQ"
	DisputeListParamsBillingCountryMr DisputeListParamsBillingCountry = "MR"
	DisputeListParamsBillingCountryMu DisputeListParamsBillingCountry = "MU"
	DisputeListParamsBillingCountryYt DisputeListParamsBillingCountry = "YT"
	DisputeListParamsBillingCountryMx DisputeListParamsBillingCountry = "MX"
	DisputeListParamsBillingCountryFm DisputeListParamsBillingCountry = "FM"
	DisputeListParamsBillingCountryMd DisputeListParamsBillingCountry = "MD"
	DisputeListParamsBillingCountryMc DisputeListParamsBillingCountry = "MC"
	DisputeListParamsBillingCountryMn DisputeListParamsBillingCountry = "MN"
	DisputeListParamsBillingCountryMe DisputeListParamsBillingCountry = "ME"
	DisputeListParamsBillingCountryMs DisputeListParamsBillingCountry = "MS"
	DisputeListParamsBillingCountryMa DisputeListParamsBillingCountry = "MA"
	DisputeListParamsBillingCountryMz DisputeListParamsBillingCountry = "MZ"
	DisputeListParamsBillingCountryMm DisputeListParamsBillingCountry = "MM"
	DisputeListParamsBillingCountryNa DisputeListParamsBillingCountry = "NA"
	DisputeListParamsBillingCountryNr DisputeListParamsBillingCountry = "NR"
	DisputeListParamsBillingCountryNp DisputeListParamsBillingCountry = "NP"
	DisputeListParamsBillingCountryNl DisputeListParamsBillingCountry = "NL"
	DisputeListParamsBillingCountryNc DisputeListParamsBillingCountry = "NC"
	DisputeListParamsBillingCountryNz DisputeListParamsBillingCountry = "NZ"
	DisputeListParamsBillingCountryNi DisputeListParamsBillingCountry = "NI"
	DisputeListParamsBillingCountryNe DisputeListParamsBillingCountry = "NE"
	DisputeListParamsBillingCountryNg DisputeListParamsBillingCountry = "NG"
	DisputeListParamsBillingCountryNu DisputeListParamsBillingCountry = "NU"
	DisputeListParamsBillingCountryNf DisputeListParamsBillingCountry = "NF"
	DisputeListParamsBillingCountryMp DisputeListParamsBillingCountry = "MP"
	DisputeListParamsBillingCountryNo DisputeListParamsBillingCountry = "NO"
	DisputeListParamsBillingCountryOm DisputeListParamsBillingCountry = "OM"
	DisputeListParamsBillingCountryPk DisputeListParamsBillingCountry = "PK"
	DisputeListParamsBillingCountryPw DisputeListParamsBillingCountry = "PW"
	DisputeListParamsBillingCountryPs DisputeListParamsBillingCountry = "PS"
	DisputeListParamsBillingCountryPa DisputeListParamsBillingCountry = "PA"
	DisputeListParamsBillingCountryPg DisputeListParamsBillingCountry = "PG"
	DisputeListParamsBillingCountryPy DisputeListParamsBillingCountry = "PY"
	DisputeListParamsBillingCountryPe DisputeListParamsBillingCountry = "PE"
	DisputeListParamsBillingCountryPh DisputeListParamsBillingCountry = "PH"
	DisputeListParamsBillingCountryPn DisputeListParamsBillingCountry = "PN"
	DisputeListParamsBillingCountryPl DisputeListParamsBillingCountry = "PL"
	DisputeListParamsBillingCountryPt DisputeListParamsBillingCountry = "PT"
	DisputeListParamsBillingCountryPr DisputeListParamsBillingCountry = "PR"
	DisputeListParamsBillingCountryQa DisputeListParamsBillingCountry = "QA"
	DisputeListParamsBillingCountryRe DisputeListParamsBillingCountry = "RE"
	DisputeListParamsBillingCountryRo DisputeListParamsBillingCountry = "RO"
	DisputeListParamsBillingCountryRu DisputeListParamsBillingCountry = "RU"
	DisputeListParamsBillingCountryRw DisputeListParamsBillingCountry = "RW"
	DisputeListParamsBillingCountryBl DisputeListParamsBillingCountry = "BL"
	DisputeListParamsBillingCountrySh DisputeListParamsBillingCountry = "SH"
	DisputeListParamsBillingCountryKn DisputeListParamsBillingCountry = "KN"
	DisputeListParamsBillingCountryLc DisputeListParamsBillingCountry = "LC"
	DisputeListParamsBillingCountryMf DisputeListParamsBillingCountry = "MF"
	DisputeListParamsBillingCountryPm DisputeListParamsBillingCountry = "PM"
	DisputeListParamsBillingCountryVc DisputeListParamsBillingCountry = "VC"
	DisputeListParamsBillingCountryWs DisputeListParamsBillingCountry = "WS"
	DisputeListParamsBillingCountrySm DisputeListParamsBillingCountry = "SM"
	DisputeListParamsBillingCountrySt DisputeListParamsBillingCountry = "ST"
	DisputeListParamsBillingCountrySa DisputeListParamsBillingCountry = "SA"
	DisputeListParamsBillingCountrySn DisputeListParamsBillingCountry = "SN"
	DisputeListParamsBillingCountryRs DisputeListParamsBillingCountry = "RS"
	DisputeListParamsBillingCountrySc DisputeListParamsBillingCountry = "SC"
	DisputeListParamsBillingCountrySl DisputeListParamsBillingCountry = "SL"
	DisputeListParamsBillingCountrySg DisputeListParamsBillingCountry = "SG"
	DisputeListParamsBillingCountrySx DisputeListParamsBillingCountry = "SX"
	DisputeListParamsBillingCountrySk DisputeListParamsBillingCountry = "SK"
	DisputeListParamsBillingCountrySi DisputeListParamsBillingCountry = "SI"
	DisputeListParamsBillingCountrySb DisputeListParamsBillingCountry = "SB"
	DisputeListParamsBillingCountrySo DisputeListParamsBillingCountry = "SO"
	DisputeListParamsBillingCountryZa DisputeListParamsBillingCountry = "ZA"
	DisputeListParamsBillingCountryGs DisputeListParamsBillingCountry = "GS"
	DisputeListParamsBillingCountrySS DisputeListParamsBillingCountry = "SS"
	DisputeListParamsBillingCountryEs DisputeListParamsBillingCountry = "ES"
	DisputeListParamsBillingCountryLk DisputeListParamsBillingCountry = "LK"
	DisputeListParamsBillingCountrySd DisputeListParamsBillingCountry = "SD"
	DisputeListParamsBillingCountrySr DisputeListParamsBillingCountry = "SR"
	DisputeListParamsBillingCountrySj DisputeListParamsBillingCountry = "SJ"
	DisputeListParamsBillingCountrySz DisputeListParamsBillingCountry = "SZ"
	DisputeListParamsBillingCountrySe DisputeListParamsBillingCountry = "SE"
	DisputeListParamsBillingCountryCh DisputeListParamsBillingCountry = "CH"
	DisputeListParamsBillingCountrySy DisputeListParamsBillingCountry = "SY"
	DisputeListParamsBillingCountryTw DisputeListParamsBillingCountry = "TW"
	DisputeListParamsBillingCountryTj DisputeListParamsBillingCountry = "TJ"
	DisputeListParamsBillingCountryTz DisputeListParamsBillingCountry = "TZ"
	DisputeListParamsBillingCountryTh DisputeListParamsBillingCountry = "TH"
	DisputeListParamsBillingCountryTl DisputeListParamsBillingCountry = "TL"
	DisputeListParamsBillingCountryTg DisputeListParamsBillingCountry = "TG"
	DisputeListParamsBillingCountryTk DisputeListParamsBillingCountry = "TK"
	DisputeListParamsBillingCountryTo DisputeListParamsBillingCountry = "TO"
	DisputeListParamsBillingCountryTt DisputeListParamsBillingCountry = "TT"
	DisputeListParamsBillingCountryTn DisputeListParamsBillingCountry = "TN"
	DisputeListParamsBillingCountryTr DisputeListParamsBillingCountry = "TR"
	DisputeListParamsBillingCountryTm DisputeListParamsBillingCountry = "TM"
	DisputeListParamsBillingCountryTc DisputeListParamsBillingCountry = "TC"
	DisputeListParamsBillingCountryTv DisputeListParamsBillingCountry = "TV"
	DisputeListParamsBillingCountryUg DisputeListParamsBillingCountry = "UG"
	DisputeListParamsBillingCountryUa DisputeListParamsBillingCountry = "UA"
	DisputeListParamsBillingCountryAe DisputeListParamsBillingCountry = "AE"
	DisputeListParamsBillingCountryGB DisputeListParamsBillingCountry = "GB"
	DisputeListParamsBillingCountryUm DisputeListParamsBillingCountry = "UM"
	DisputeListParamsBillingCountryUs DisputeListParamsBillingCountry = "US"
	DisputeListParamsBillingCountryUy DisputeListParamsBillingCountry = "UY"
	DisputeListParamsBillingCountryUz DisputeListParamsBillingCountry = "UZ"
	DisputeListParamsBillingCountryVu DisputeListParamsBillingCountry = "VU"
	DisputeListParamsBillingCountryVe DisputeListParamsBillingCountry = "VE"
	DisputeListParamsBillingCountryVn DisputeListParamsBillingCountry = "VN"
	DisputeListParamsBillingCountryVg DisputeListParamsBillingCountry = "VG"
	DisputeListParamsBillingCountryVi DisputeListParamsBillingCountry = "VI"
	DisputeListParamsBillingCountryWf DisputeListParamsBillingCountry = "WF"
	DisputeListParamsBillingCountryEh DisputeListParamsBillingCountry = "EH"
	DisputeListParamsBillingCountryYe DisputeListParamsBillingCountry = "YE"
	DisputeListParamsBillingCountryZm DisputeListParamsBillingCountry = "ZM"
	DisputeListParamsBillingCountryZw DisputeListParamsBillingCountry = "ZW"
)

func (r DisputeListParamsBillingCountry) IsKnown() bool {
	switch r {
	case DisputeListParamsBillingCountryAf, DisputeListParamsBillingCountryAx, DisputeListParamsBillingCountryAl, DisputeListParamsBillingCountryDz, DisputeListParamsBillingCountryAs, DisputeListParamsBillingCountryAd, DisputeListParamsBillingCountryAo, DisputeListParamsBillingCountryAI, DisputeListParamsBillingCountryAq, DisputeListParamsBillingCountryAg, DisputeListParamsBillingCountryAr, DisputeListParamsBillingCountryAm, DisputeListParamsBillingCountryAw, DisputeListParamsBillingCountryAu, DisputeListParamsBillingCountryAt, DisputeListParamsBillingCountryAz, DisputeListParamsBillingCountryBs, DisputeListParamsBillingCountryBh, DisputeListParamsBillingCountryBd, DisputeListParamsBillingCountryBb, DisputeListParamsBillingCountryBy, DisputeListParamsBillingCountryBe, DisputeListParamsBillingCountryBz, DisputeListParamsBillingCountryBj, DisputeListParamsBillingCountryBm, DisputeListParamsBillingCountryBt, DisputeListParamsBillingCountryBo, DisputeListParamsBillingCountryBq, DisputeListParamsBillingCountryBa, DisputeListParamsBillingCountryBw, DisputeListParamsBillingCountryBv, DisputeListParamsBillingCountryBr, DisputeListParamsBillingCountryIo, DisputeListParamsBillingCountryBn, DisputeListParamsBillingCountryBg, DisputeListParamsBillingCountryBf, DisputeListParamsBillingCountryBi, DisputeListParamsBillingCountryKh, DisputeListParamsBillingCountryCm, DisputeListParamsBillingCountryCa, DisputeListParamsBillingCountryCv, DisputeListParamsBillingCountryKy, DisputeListParamsBillingCountryCf, DisputeListParamsBillingCountryTd, DisputeListParamsBillingCountryCl, DisputeListParamsBillingCountryCn, DisputeListParamsBillingCountryCx, DisputeListParamsBillingCountryCc, DisputeListParamsBillingCountryCo, DisputeListParamsBillingCountryKm, DisputeListParamsBillingCountryCg, DisputeListParamsBillingCountryCd, DisputeListParamsBillingCountryCk, DisputeListParamsBillingCountryCr, DisputeListParamsBillingCountryCi, DisputeListParamsBillingCountryHr, DisputeListParamsBillingCountryCu, DisputeListParamsBillingCountryCw, DisputeListParamsBillingCountryCy, DisputeListParamsBillingCountryCz, DisputeListParamsBillingCountryDk, DisputeListParamsBillingCountryDj, DisputeListParamsBillingCountryDm, DisputeListParamsBillingCountryDo, DisputeListParamsBillingCountryEc, DisputeListParamsBillingCountryEg, DisputeListParamsBillingCountrySv, DisputeListParamsBillingCountryGq, DisputeListParamsBillingCountryEr, DisputeListParamsBillingCountryEe, DisputeListParamsBillingCountryEt, DisputeListParamsBillingCountryFk, DisputeListParamsBillingCountryFo, DisputeListParamsBillingCountryFj, DisputeListParamsBillingCountryFi, DisputeListParamsBillingCountryFr, DisputeListParamsBillingCountryGf, DisputeListParamsBillingCountryPf, DisputeListParamsBillingCountryTf, DisputeListParamsBillingCountryGa, DisputeListParamsBillingCountryGm, DisputeListParamsBillingCountryGe, DisputeListParamsBillingCountryDe, DisputeListParamsBillingCountryGh, DisputeListParamsBillingCountryGi, DisputeListParamsBillingCountryGr, DisputeListParamsBillingCountryGl, DisputeListParamsBillingCountryGd, DisputeListParamsBillingCountryGp, DisputeListParamsBillingCountryGu, DisputeListParamsBillingCountryGt, DisputeListParamsBillingCountryGg, DisputeListParamsBillingCountryGn, DisputeListParamsBillingCountryGw, DisputeListParamsBillingCountryGy, DisputeListParamsBillingCountryHt, DisputeListParamsBillingCountryHm, DisputeListParamsBillingCountryVa, DisputeListParamsBillingCountryHn, DisputeListParamsBillingCountryHk, DisputeListParamsBillingCountryHu, DisputeListParamsBillingCountryIs, DisputeListParamsBillingCountryIn, DisputeListParamsBillingCountryID, DisputeListParamsBillingCountryIr, DisputeListParamsBillingCountryIq, DisputeListParamsBillingCountryIe, DisputeListParamsBillingCountryIm, DisputeListParamsBillingCountryIl, DisputeListParamsBillingCountryIt, DisputeListParamsBillingCountryJm, DisputeListParamsBillingCountryJp, DisputeListParamsBillingCountryJe, DisputeListParamsBillingCountryJo, DisputeListParamsBillingCountryKz, DisputeListParamsBillingCountryKe, DisputeListParamsBillingCountryKi, DisputeListParamsBillingCountryKp, DisputeListParamsBillingCountryKr, DisputeListParamsBillingCountryKw, DisputeListParamsBillingCountryKg, DisputeListParamsBillingCountryLa, DisputeListParamsBillingCountryLv, DisputeListParamsBillingCountryLb, DisputeListParamsBillingCountryLs, DisputeListParamsBillingCountryLr, DisputeListParamsBillingCountryLy, DisputeListParamsBillingCountryLi, DisputeListParamsBillingCountryLt, DisputeListParamsBillingCountryLu, DisputeListParamsBillingCountryMo, DisputeListParamsBillingCountryMk, DisputeListParamsBillingCountryMg, DisputeListParamsBillingCountryMw, DisputeListParamsBillingCountryMy, DisputeListParamsBillingCountryMv, DisputeListParamsBillingCountryMl, DisputeListParamsBillingCountryMt, DisputeListParamsBillingCountryMh, DisputeListParamsBillingCountryMq, DisputeListParamsBillingCountryMr, DisputeListParamsBillingCountryMu, DisputeListParamsBillingCountryYt, DisputeListParamsBillingCountryMx, DisputeListParamsBillingCountryFm, DisputeListParamsBillingCountryMd, DisputeListParamsBillingCountryMc, DisputeListParamsBillingCountryMn, DisputeListParamsBillingCountryMe, DisputeListParamsBillingCountryMs, DisputeListParamsBillingCountryMa, DisputeListParamsBillingCountryMz, DisputeListParamsBillingCountryMm, DisputeListParamsBillingCountryNa, DisputeListParamsBillingCountryNr, DisputeListParamsBillingCountryNp, DisputeListParamsBillingCountryNl, DisputeListParamsBillingCountryNc, DisputeListParamsBillingCountryNz, DisputeListParamsBillingCountryNi, DisputeListParamsBillingCountryNe, DisputeListParamsBillingCountryNg, DisputeListParamsBillingCountryNu, DisputeListParamsBillingCountryNf, DisputeListParamsBillingCountryMp, DisputeListParamsBillingCountryNo, DisputeListParamsBillingCountryOm, DisputeListParamsBillingCountryPk, DisputeListParamsBillingCountryPw, DisputeListParamsBillingCountryPs, DisputeListParamsBillingCountryPa, DisputeListParamsBillingCountryPg, DisputeListParamsBillingCountryPy, DisputeListParamsBillingCountryPe, DisputeListParamsBillingCountryPh, DisputeListParamsBillingCountryPn, DisputeListParamsBillingCountryPl, DisputeListParamsBillingCountryPt, DisputeListParamsBillingCountryPr, DisputeListParamsBillingCountryQa, DisputeListParamsBillingCountryRe, DisputeListParamsBillingCountryRo, DisputeListParamsBillingCountryRu, DisputeListParamsBillingCountryRw, DisputeListParamsBillingCountryBl, DisputeListParamsBillingCountrySh, DisputeListParamsBillingCountryKn, DisputeListParamsBillingCountryLc, DisputeListParamsBillingCountryMf, DisputeListParamsBillingCountryPm, DisputeListParamsBillingCountryVc, DisputeListParamsBillingCountryWs, DisputeListParamsBillingCountrySm, DisputeListParamsBillingCountrySt, DisputeListParamsBillingCountrySa, DisputeListParamsBillingCountrySn, DisputeListParamsBillingCountryRs, DisputeListParamsBillingCountrySc, DisputeListParamsBillingCountrySl, DisputeListParamsBillingCountrySg, DisputeListParamsBillingCountrySx, DisputeListParamsBillingCountrySk, DisputeListParamsBillingCountrySi, DisputeListParamsBillingCountrySb, DisputeListParamsBillingCountrySo, DisputeListParamsBillingCountryZa, DisputeListParamsBillingCountryGs, DisputeListParamsBillingCountrySS, DisputeListParamsBillingCountryEs, DisputeListParamsBillingCountryLk, DisputeListParamsBillingCountrySd, DisputeListParamsBillingCountrySr, DisputeListParamsBillingCountrySj, DisputeListParamsBillingCountrySz, DisputeListParamsBillingCountrySe, DisputeListParamsBillingCountryCh, DisputeListParamsBillingCountrySy, DisputeListParamsBillingCountryTw, DisputeListParamsBillingCountryTj, DisputeListParamsBillingCountryTz, DisputeListParamsBillingCountryTh, DisputeListParamsBillingCountryTl, DisputeListParamsBillingCountryTg, DisputeListParamsBillingCountryTk, DisputeListParamsBillingCountryTo, DisputeListParamsBillingCountryTt, DisputeListParamsBillingCountryTn, DisputeListParamsBillingCountryTr, DisputeListParamsBillingCountryTm, DisputeListParamsBillingCountryTc, DisputeListParamsBillingCountryTv, DisputeListParamsBillingCountryUg, DisputeListParamsBillingCountryUa, DisputeListParamsBillingCountryAe, DisputeListParamsBillingCountryGB, DisputeListParamsBillingCountryUm, DisputeListParamsBillingCountryUs, DisputeListParamsBillingCountryUy, DisputeListParamsBillingCountryUz, DisputeListParamsBillingCountryVu, DisputeListParamsBillingCountryVe, DisputeListParamsBillingCountryVn, DisputeListParamsBillingCountryVg, DisputeListParamsBillingCountryVi, DisputeListParamsBillingCountryWf, DisputeListParamsBillingCountryEh, DisputeListParamsBillingCountryYe, DisputeListParamsBillingCountryZm, DisputeListParamsBillingCountryZw:
		return true
	}
	return false
}

// Filter by the currency of the disputed amount.
type DisputeListParamsCurrency string

const (
	DisputeListParamsCurrencyAed DisputeListParamsCurrency = "AED"
	DisputeListParamsCurrencyAll DisputeListParamsCurrency = "ALL"
	DisputeListParamsCurrencyAmd DisputeListParamsCurrency = "AMD"
	DisputeListParamsCurrencyAng DisputeListParamsCurrency = "ANG"
	DisputeListParamsCurrencyAoa DisputeListParamsCurrency = "AOA"
	DisputeListParamsCurrencyArs DisputeListParamsCurrency = "ARS"
	DisputeListParamsCurrencyAud DisputeListParamsCurrency = "AUD"
	DisputeListParamsCurrencyAwg DisputeListParamsCurrency = "AWG"
	DisputeListParamsCurrencyAzn DisputeListParamsCurrency = "AZN"
	DisputeListParamsCurrencyBam DisputeListParamsCurrency = "BAM"
	DisputeListParamsCurrencyBbd DisputeListParamsCurrency = "BBD"
	DisputeListParamsCurrencyBdt DisputeListParamsCurrency = "BDT"
	DisputeListParamsCurrencyBgn DisputeListParamsCurrency = "BGN"
	DisputeListParamsCurrencyBhd DisputeListParamsCurrency = "BHD"
	DisputeListParamsCurrencyBif DisputeListParamsCurrency = "BIF"
	DisputeListParamsCurrencyBmd DisputeListParamsCurrency = "BMD"
	DisputeListParamsCurrencyBnd DisputeListParamsCurrency = "BND"
	DisputeListParamsCurrencyBob DisputeListParamsCurrency = "BOB"
	DisputeListParamsCurrencyBrl DisputeListParamsCurrency = "BRL"
	DisputeListParamsCurrencyBsd DisputeListParamsCurrency = "BSD"
	DisputeListParamsCurrencyBwp DisputeListParamsCurrency = "BWP"
	DisputeListParamsCurrencyByn DisputeListParamsCurrency = "BYN"
	DisputeListParamsCurrencyBzd DisputeListParamsCurrency = "BZD"
	DisputeListParamsCurrencyCad DisputeListParamsCurrency = "CAD"
	DisputeListParamsCurrencyChf DisputeListParamsCurrency = "CHF"
	DisputeListParamsCurrencyClp DisputeListParamsCurrency = "CLP"
	DisputeListParamsCurrencyCny DisputeListParamsCurrency = "CNY"
	DisputeListParamsCurrencyCop DisputeListParamsCurrency = "COP"
	DisputeListParamsCurrencyCrc DisputeListParamsCurrency = "CRC"
	DisputeListParamsCurrencyCup DisputeListParamsCurrency = "CUP"
	DisputeListParamsCurrencyCve DisputeListParamsCurrency = "CVE"
	DisputeListParamsCurrencyCzk DisputeListParamsCurrency = "CZK"
	DisputeListParamsCurrencyDjf DisputeListParamsCurrency = "DJF"
	DisputeListParamsCurrencyDkk DisputeListParamsCurrency = "DKK"
	DisputeListParamsCurrencyDop DisputeListParamsCurrency = "DOP"
	DisputeListParamsCurrencyDzd DisputeListParamsCurrency = "DZD"
	DisputeListParamsCurrencyEgp DisputeListParamsCurrency = "EGP"
	DisputeListParamsCurrencyEtb DisputeListParamsCurrency = "ETB"
	DisputeListParamsCurrencyEur DisputeListParamsCurrency = "EUR"
	DisputeListParamsCurrencyFjd DisputeListParamsCurrency = "FJD"
	DisputeListParamsCurrencyFkp DisputeListParamsCurrency = "FKP"
	DisputeListParamsCurrencyGbp DisputeListParamsCurrency = "GBP"
	DisputeListParamsCurrencyGel DisputeListParamsCurrency = "GEL"
	DisputeListParamsCurrencyGhs DisputeListParamsCurrency = "GHS"
	DisputeListParamsCurrencyGip DisputeListParamsCurrency = "GIP"
	DisputeListParamsCurrencyGmd DisputeListParamsCurrency = "GMD"
	DisputeListParamsCurrencyGnf DisputeListParamsCurrency = "GNF"
	DisputeListParamsCurrencyGtq DisputeListParamsCurrency = "GTQ"
	DisputeListParamsCurrencyGyd DisputeListParamsCurrency = "GYD"
	DisputeListParamsCurrencyHkd DisputeListParamsCurrency = "HKD"
	DisputeListParamsCurrencyHnl DisputeListParamsCurrency = "HNL"
	DisputeListParamsCurrencyHrk DisputeListParamsCurrency = "HRK"
	DisputeListParamsCurrencyHtg DisputeListParamsCurrency = "HTG"
	DisputeListParamsCurrencyHuf DisputeListParamsCurrency = "HUF"
	DisputeListParamsCurrencyIdr DisputeListParamsCurrency = "IDR"
	DisputeListParamsCurrencyIls DisputeListParamsCurrency = "ILS"
	DisputeListParamsCurrencyInr DisputeListParamsCurrency = "INR"
	DisputeListParamsCurrencyIqd DisputeListParamsCurrency = "IQD"
	DisputeListParamsCurrencyJmd DisputeListParamsCurrency = "JMD"
	DisputeListParamsCurrencyJod DisputeListParamsCurrency = "JOD"
	DisputeListParamsCurrencyJpy DisputeListParamsCurrency = "JPY"
	DisputeListParamsCurrencyKes DisputeListParamsCurrency = "KES"
	DisputeListParamsCurrencyKgs DisputeListParamsCurrency = "KGS"
	DisputeListParamsCurrencyKhr DisputeListParamsCurrency = "KHR"
	DisputeListParamsCurrencyKmf DisputeListParamsCurrency = "KMF"
	DisputeListParamsCurrencyKrw DisputeListParamsCurrency = "KRW"
	DisputeListParamsCurrencyKwd DisputeListParamsCurrency = "KWD"
	DisputeListParamsCurrencyKyd DisputeListParamsCurrency = "KYD"
	DisputeListParamsCurrencyKzt DisputeListParamsCurrency = "KZT"
	DisputeListParamsCurrencyLak DisputeListParamsCurrency = "LAK"
	DisputeListParamsCurrencyLbp DisputeListParamsCurrency = "LBP"
	DisputeListParamsCurrencyLkr DisputeListParamsCurrency = "LKR"
	DisputeListParamsCurrencyLrd DisputeListParamsCurrency = "LRD"
	DisputeListParamsCurrencyLsl DisputeListParamsCurrency = "LSL"
	DisputeListParamsCurrencyLyd DisputeListParamsCurrency = "LYD"
	DisputeListParamsCurrencyMad DisputeListParamsCurrency = "MAD"
	DisputeListParamsCurrencyMdl DisputeListParamsCurrency = "MDL"
	DisputeListParamsCurrencyMga DisputeListParamsCurrency = "MGA"
	DisputeListParamsCurrencyMkd DisputeListParamsCurrency = "MKD"
	DisputeListParamsCurrencyMmk DisputeListParamsCurrency = "MMK"
	DisputeListParamsCurrencyMnt DisputeListParamsCurrency = "MNT"
	DisputeListParamsCurrencyMop DisputeListParamsCurrency = "MOP"
	DisputeListParamsCurrencyMru DisputeListParamsCurrency = "MRU"
	DisputeListParamsCurrencyMur DisputeListParamsCurrency = "MUR"
	DisputeListParamsCurrencyMvr DisputeListParamsCurrency = "MVR"
	DisputeListParamsCurrencyMwk DisputeListParamsCurrency = "MWK"
	DisputeListParamsCurrencyMxn DisputeListParamsCurrency = "MXN"
	DisputeListParamsCurrencyMyr DisputeListParamsCurrency = "MYR"
	DisputeListParamsCurrencyMzn DisputeListParamsCurrency = "MZN"
	DisputeListParamsCurrencyNad DisputeListParamsCurrency = "NAD"
	DisputeListParamsCurrencyNgn DisputeListParamsCurrency = "NGN"
	DisputeListParamsCurrencyNio DisputeListParamsCurrency = "NIO"
	DisputeListParamsCurrencyNok DisputeListParamsCurrency = "NOK"
	DisputeListParamsCurrencyNpr DisputeListParamsCurrency = "NPR"
	DisputeListParamsCurrencyNzd DisputeListParamsCurrency = "NZD"
	DisputeListParamsCurrencyOmr DisputeListParamsCurrency = "OMR"
	DisputeListParamsCurrencyPab DisputeListParamsCurrency = "PAB"
	DisputeListParamsCurrencyPen DisputeListParamsCurrency = "PEN"
	DisputeListParamsCurrencyPgk DisputeListParamsCurrency = "PGK"
	DisputeListParamsCurrencyPhp DisputeListParamsCurrency = "PHP"
	DisputeListParamsCurrencyPkr DisputeListParamsCurrency = "PKR"
	DisputeListParamsCurrencyPln DisputeListParamsCurrency = "PLN"
	DisputeListParamsCurrencyPyg DisputeListParamsCurrency = "PYG"
	DisputeListParamsCurrencyQar DisputeListParamsCurrency = "QAR"
	DisputeListParamsCurrencyRon DisputeListParamsCurrency = "RON"
	DisputeListParamsCurrencyRsd DisputeListParamsCurrency = "RSD"
	DisputeListParamsCurrencyRub DisputeListParamsCurrency = "RUB"
	DisputeListParamsCurrencyRwf DisputeListParamsCurrency = "RWF"
	DisputeListParamsCurrencySar DisputeListParamsCurrency = "SAR"
	DisputeListParamsCurrencySbd DisputeListParamsCurrency = "SBD"
	DisputeListParamsCurrencyScr DisputeListParamsCurrency = "SCR"
	DisputeListParamsCurrencySek DisputeListParamsCurrency = "SEK"
	DisputeListParamsCurrencySgd DisputeListParamsCurrency = "SGD"
	DisputeListParamsCurrencyShp DisputeListParamsCurrency = "SHP"
	DisputeListParamsCurrencySle DisputeListParamsCurrency = "SLE"
	DisputeListParamsCurrencySll DisputeListParamsCurrency = "SLL"
	DisputeListParamsCurrencySos DisputeListParamsCurrency = "SOS"
	DisputeListParamsCurrencySrd DisputeListParamsCurrency = "SRD"
	DisputeListParamsCurrencySsp DisputeListParamsCurrency = "SSP"
	DisputeListParamsCurrencyStn DisputeListParamsCurrency = "STN"
	DisputeListParamsCurrencySvc DisputeListParamsCurrency = "SVC"
	DisputeListParamsCurrencySzl DisputeListParamsCurrency = "SZL"
	DisputeListParamsCurrencyThb DisputeListParamsCurrency = "THB"
	DisputeListParamsCurrencyTnd DisputeListParamsCurrency = "TND"
	DisputeListParamsCurrencyTop DisputeListParamsCurrency = "TOP"
	DisputeListParamsCurrencyTry DisputeListParamsCurrency = "TRY"
	DisputeListParamsCurrencyTtd DisputeListParamsCurrency = "TTD"
	DisputeListParamsCurrencyTwd DisputeListParamsCurrency = "TWD"
	DisputeListParamsCurrencyTzs DisputeListParamsCurrency = "TZS"
	DisputeListParamsCurrencyUah DisputeListParamsCurrency = "UAH"
	DisputeListParamsCurrencyUgx DisputeListParamsCurrency = "UGX"
	DisputeListParamsCurrencyUsd DisputeListParamsCurrency = "USD"
	DisputeListParamsCurrencyUyu DisputeListParamsCurrency = "UYU"
	DisputeListParamsCurrencyUzs DisputeListParamsCurrency = "UZS"
	DisputeListParamsCurrencyVes DisputeListParamsCurrency = "VES"
	DisputeListParamsCurrencyVnd DisputeListParamsCurrency = "VND"
	DisputeListParamsCurrencyVuv DisputeListParamsCurrency = "VUV"
	DisputeListParamsCurrencyWst DisputeListParamsCurrency = "WST"
	DisputeListParamsCurrencyXaf DisputeListParamsCurrency = "XAF"
	DisputeListParamsCurrencyXcd DisputeListParamsCurrency = "XCD"
	DisputeListParamsCurrencyXof DisputeListParamsCurrency = "XOF"
	DisputeListParamsCurrencyXpf DisputeListParamsCurrency = "XPF"
	DisputeListParamsCurrencyYer DisputeListParamsCurrency = "YER"
	DisputeListParamsCurrencyZar DisputeListParamsCurrency = "ZAR"
	DisputeListParamsCurrencyZmw DisputeListParamsCurrency = "ZMW"
)

func (r DisputeListParamsCurrency) IsKnown() bool {
	switch r {
	case DisputeListParamsCurrencyAed, DisputeListParamsCurrencyAll, DisputeListParamsCurrencyAmd, DisputeListParamsCurrencyAng, DisputeListParamsCurrencyAoa, DisputeListParamsCurrencyArs, DisputeListParamsCurrencyAud, DisputeListParamsCurrencyAwg, DisputeListParamsCurrencyAzn, DisputeListParamsCurrencyBam, DisputeListParamsCurrencyBbd, DisputeListParamsCurrencyBdt, DisputeListParamsCurrencyBgn, DisputeListParamsCurrencyBhd, DisputeListParamsCurrencyBif, DisputeListParamsCurrencyBmd, DisputeListParamsCurrencyBnd, DisputeListParamsCurrencyBob, DisputeListParamsCurrencyBrl, DisputeListParamsCurrencyBsd, DisputeListParamsCurrencyBwp, DisputeListParamsCurrencyByn, DisputeListParamsCurrencyBzd, DisputeListParamsCurrencyCad, DisputeListParamsCurrencyChf, DisputeListParamsCurrencyClp, DisputeListParamsCurrencyCny, DisputeListParamsCurrencyCop, DisputeListParamsCurrencyCrc, DisputeListParamsCurrencyCup, DisputeListParamsCurrencyCve, DisputeListParamsCurrencyCzk, DisputeListParamsCurrencyDjf, DisputeListParamsCurrencyDkk, DisputeListParamsCurrencyDop, DisputeListParamsCurrencyDzd, DisputeListParamsCurrencyEgp, DisputeListParamsCurrencyEtb, DisputeListParamsCurrencyEur, DisputeListParamsCurrencyFjd, DisputeListParamsCurrencyFkp, DisputeListParamsCurrencyGbp, DisputeListParamsCurrencyGel, DisputeListParamsCurrencyGhs, DisputeListParamsCurrencyGip, DisputeListParamsCurrencyGmd, DisputeListParamsCurrencyGnf, DisputeListParamsCurrencyGtq, DisputeListParamsCurrencyGyd, DisputeListParamsCurrencyHkd, DisputeListParamsCurrencyHnl, DisputeListParamsCurrencyHrk, DisputeListParamsCurrencyHtg, DisputeListParamsCurrencyHuf, DisputeListParamsCurrencyIdr, DisputeListParamsCurrencyIls, DisputeListParamsCurrencyInr, DisputeListParamsCurrencyIqd, DisputeListParamsCurrencyJmd, DisputeListParamsCurrencyJod, DisputeListParamsCurrencyJpy, DisputeListParamsCurrencyKes, DisputeListParamsCurrencyKgs, DisputeListParamsCurrencyKhr, DisputeListParamsCurrencyKmf, DisputeListParamsCurrencyKrw, DisputeListParamsCurrencyKwd, DisputeListParamsCurrencyKyd, DisputeListParamsCurrencyKzt, DisputeListParamsCurrencyLak, DisputeListParamsCurrencyLbp, DisputeListParamsCurrencyLkr, DisputeListParamsCurrencyLrd, DisputeListParamsCurrencyLsl, DisputeListParamsCurrencyLyd, DisputeListParamsCurrencyMad, DisputeListParamsCurrencyMdl, DisputeListParamsCurrencyMga, DisputeListParamsCurrencyMkd, DisputeListParamsCurrencyMmk, DisputeListParamsCurrencyMnt, DisputeListParamsCurrencyMop, DisputeListParamsCurrencyMru, DisputeListParamsCurrencyMur, DisputeListParamsCurrencyMvr, DisputeListParamsCurrencyMwk, DisputeListParamsCurrencyMxn, DisputeListParamsCurrencyMyr, DisputeListParamsCurrencyMzn, DisputeListParamsCurrencyNad, DisputeListParamsCurrencyNgn, DisputeListParamsCurrencyNio, DisputeListParamsCurrencyNok, DisputeListParamsCurrencyNpr, DisputeListParamsCurrencyNzd, DisputeListParamsCurrencyOmr, DisputeListParamsCurrencyPab, DisputeListParamsCurrencyPen, DisputeListParamsCurrencyPgk, DisputeListParamsCurrencyPhp, DisputeListParamsCurrencyPkr, DisputeListParamsCurrencyPln, DisputeListParamsCurrencyPyg, DisputeListParamsCurrencyQar, DisputeListParamsCurrencyRon, DisputeListParamsCurrencyRsd, DisputeListParamsCurrencyRub, DisputeListParamsCurrencyRwf, DisputeListParamsCurrencySar, DisputeListParamsCurrencySbd, DisputeListParamsCurrencyScr, DisputeListParamsCurrencySek, DisputeListParamsCurrencySgd, DisputeListParamsCurrencyShp, DisputeListParamsCurrencySle, DisputeListParamsCurrencySll, DisputeListParamsCurrencySos, DisputeListParamsCurrencySrd, DisputeListParamsCurrencySsp, DisputeListParamsCurrencyStn, DisputeListParamsCurrencySvc, DisputeListParamsCurrencySzl, DisputeListParamsCurrencyThb, DisputeListParamsCurrencyTnd, DisputeListParamsCurrencyTop, DisputeListParamsCurrencyTry, DisputeListParamsCurrencyTtd, DisputeListParamsCurrencyTwd, DisputeListParamsCurrencyTzs, DisputeListParamsCurrencyUah, DisputeListParamsCurrencyUgx, DisputeListParamsCurrencyUsd, DisputeListParamsCurrencyUyu, DisputeListParamsCurrencyUzs, DisputeListParamsCurrencyVes, DisputeListParamsCurrencyVnd, DisputeListParamsCurrencyVuv, DisputeListParamsCurrencyWst, DisputeListParamsCurrencyXaf, DisputeListParamsCurrencyXcd, DisputeListParamsCurrencyXof, DisputeListParamsCurrencyXpf, DisputeListParamsCurrencyYer, DisputeListParamsCurrencyZar, DisputeListParamsCurrencyZmw:
		return true
	}
	return false
}

// Filter by dispute stage
type DisputeListParamsDisputeStage string

const (
	DisputeListParamsDisputeStagePreDispute     DisputeListParamsDisputeStage = "pre_dispute"
	DisputeListParamsDisputeStageDispute        DisputeListParamsDisputeStage = "dispute"
	DisputeListParamsDisputeStagePreArbitration DisputeListParamsDisputeStage = "pre_arbitration"
)

func (r DisputeListParamsDisputeStage) IsKnown() bool {
	switch r {
	case DisputeListParamsDisputeStagePreDispute, DisputeListParamsDisputeStageDispute, DisputeListParamsDisputeStagePreArbitration:
		return true
	}
	return false
}

// Filter by dispute status
type DisputeListParamsDisputeStatus string

const (
	DisputeListParamsDisputeStatusDisputeOpened     DisputeListParamsDisputeStatus = "dispute_opened"
	DisputeListParamsDisputeStatusDisputeExpired    DisputeListParamsDisputeStatus = "dispute_expired"
	DisputeListParamsDisputeStatusDisputeAccepted   DisputeListParamsDisputeStatus = "dispute_accepted"
	DisputeListParamsDisputeStatusDisputeCancelled  DisputeListParamsDisputeStatus = "dispute_cancelled"
	DisputeListParamsDisputeStatusDisputeChallenged DisputeListParamsDisputeStatus = "dispute_challenged"
	DisputeListParamsDisputeStatusDisputeWon        DisputeListParamsDisputeStatus = "dispute_won"
	DisputeListParamsDisputeStatusDisputeLost       DisputeListParamsDisputeStatus = "dispute_lost"
)

func (r DisputeListParamsDisputeStatus) IsKnown() bool {
	switch r {
	case DisputeListParamsDisputeStatusDisputeOpened, DisputeListParamsDisputeStatusDisputeExpired, DisputeListParamsDisputeStatusDisputeAccepted, DisputeListParamsDisputeStatusDisputeCancelled, DisputeListParamsDisputeStatusDisputeChallenged, DisputeListParamsDisputeStatusDisputeWon, DisputeListParamsDisputeStatusDisputeLost:
		return true
	}
	return false
}

// The column that sets the order. The default is `created_at`. With `respond_by`,
// open disputes are first, then the deadline in the direction of `sort_order`. To
// show the nearest deadline first, send `sort_order=asc`.
type DisputeListParamsSortBy string

const (
	DisputeListParamsSortByCreatedAt DisputeListParamsSortBy = "created_at"
	DisputeListParamsSortByRespondBy DisputeListParamsSortBy = "respond_by"
)

func (r DisputeListParamsSortBy) IsKnown() bool {
	switch r {
	case DisputeListParamsSortByCreatedAt, DisputeListParamsSortByRespondBy:
		return true
	}
	return false
}

// The sort direction. The default is `desc`.
type DisputeListParamsSortOrder string

const (
	DisputeListParamsSortOrderAsc  DisputeListParamsSortOrder = "asc"
	DisputeListParamsSortOrderDesc DisputeListParamsSortOrder = "desc"
)

func (r DisputeListParamsSortOrder) IsKnown() bool {
	switch r {
	case DisputeListParamsSortOrderAsc, DisputeListParamsSortOrderDesc:
		return true
	}
	return false
}

type DisputeChallengeParams struct {
	// The files of the evidence, a maximum of 10. Each file must be a PDF, JPG, PNG or
	// ZIP file of 5 MB or less. Get each `file_id` from
	// `POST /disputes/{dispute_id}/evidence-files`.
	Files param.Field[[]EvidenceFileInputParam] `json:"files"`
	// Details about the product or the service.
	ProductServiceDetails param.Field[string] `json:"product_service_details"`
	// The type of the product or of the service.
	ProductType param.Field[string] `json:"product_type"`
	// The reason that the merchant gives to win the dispute.
	ReasonToWin param.Field[string] `json:"reason_to_win"`
	// Remarks about the evidence.
	Remarks param.Field[string] `json:"remarks"`
}

func (r DisputeChallengeParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
