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
	path := fmt.Sprintf("disputes/%s", disputeID)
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
	path := fmt.Sprintf("disputes/%s/accept", disputeID)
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
	path := fmt.Sprintf("disputes/%s/challenge", disputeID)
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
	// Dodo's fee for this dispute, net of reversals. It changes when the dispute is
	// resolved through Visa RDR. Null when no fee applies.
	Fee FeeAmount `json:"fee" api:"nullable"`
	// Whether the dispute was resolved by Rapid Dispute Resolution
	IsResolvedByRdr bool `json:"is_resolved_by_rdr" api:"nullable"`
	// Reason for the dispute
	Reason string `json:"reason" api:"nullable"`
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
	AcceptedPolicies apijson.Field
	Amount           apijson.Field
	BrandID          apijson.Field
	BusinessID       apijson.Field
	CreatedAt        apijson.Field
	Currency         apijson.Field
	Customer         apijson.Field
	DisputeID        apijson.Field
	DisputeStage     apijson.Field
	DisputeStatus    apijson.Field
	PaymentID        apijson.Field
	PaymentProvider  apijson.Field
	RespondBy        apijson.Field
	Fee              apijson.Field
	IsResolvedByRdr  apijson.Field
	Reason           apijson.Field
	Remarks          apijson.Field
	TermsAcceptedAt  apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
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
	// Whether the dispute was resolved by Rapid Dispute Resolution
	IsResolvedByRdr bool                    `json:"is_resolved_by_rdr" api:"nullable"`
	JSON            disputeListResponseJSON `json:"-"`
}

// disputeListResponseJSON contains the JSON metadata for the struct
// [DisputeListResponse]
type disputeListResponseJSON struct {
	Amount          apijson.Field
	BusinessID      apijson.Field
	CreatedAt       apijson.Field
	Currency        apijson.Field
	DisputeID       apijson.Field
	DisputeStage    apijson.Field
	DisputeStatus   apijson.Field
	PaymentID       apijson.Field
	PaymentProvider apijson.Field
	RespondBy       apijson.Field
	IsResolvedByRdr apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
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
	// Get events after this created time
	CreatedAtGte param.Field[time.Time] `query:"created_at_gte" format:"date-time"`
	// Get events created before this time
	CreatedAtLte param.Field[time.Time] `query:"created_at_lte" format:"date-time"`
	// Filter by customer_id
	CustomerID param.Field[string] `query:"customer_id"`
	// Filter by dispute stage
	DisputeStage param.Field[DisputeListParamsDisputeStage] `query:"dispute_stage"`
	// Filter by dispute status
	DisputeStatus param.Field[DisputeListParamsDisputeStatus] `query:"dispute_status"`
	// Page number default is 0
	PageNumber param.Field[int64] `query:"page_number"`
	// Page size default is 10 max is 100
	PageSize param.Field[int64] `query:"page_size"`
}

// URLQuery serializes [DisputeListParams]'s query parameters as `url.Values`.
func (r DisputeListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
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
