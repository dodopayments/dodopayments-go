// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dodopayments

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/dodopayments/dodopayments-go/internal/apijson"
	"github.com/dodopayments/dodopayments-go/internal/requestconfig"
	"github.com/dodopayments/dodopayments-go/option"
)

// UpsellJourneyService contains methods and other services that help with
// interacting with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewUpsellJourneyService] method instead.
type UpsellJourneyService struct {
	Options []option.RequestOption
}

// NewUpsellJourneyService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewUpsellJourneyService(opts ...option.RequestOption) (r *UpsellJourneyService) {
	r = &UpsellJourneyService{}
	r.Options = opts
	return
}

// Gives the offers that a customer got after a first payment, with the payments of
// each offer.
func (r *UpsellJourneyService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *UpsellJourney, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("upsell-journeys/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// The journey that one first payment started, for the merchant.
type UpsellJourney struct {
	ID         string    `json:"id" api:"required"`
	CreatedAt  time.Time `json:"created_at" api:"required" format:"date-time"`
	CustomerID string    `json:"customer_id" api:"required"`
	// The customer gets no offer after this time.
	ExpiresAt      time.Time `json:"expires_at" api:"required" format:"date-time"`
	FirstPaymentID string    `json:"first_payment_id" api:"required"`
	FunnelID       string    `json:"funnel_id" api:"required"`
	// The state of an upsell journey.
	Status UpsellJourneyStatus `json:"status" api:"required"`
	// The offers of the journey, in the order that the customer reached them.
	Steps []UpsellJourneyStep `json:"steps" api:"required"`
	// The version of the funnel that the customer saw.
	VersionNo int64             `json:"version_no" api:"required"`
	JSON      upsellJourneyJSON `json:"-"`
}

// upsellJourneyJSON contains the JSON metadata for the struct [UpsellJourney]
type upsellJourneyJSON struct {
	ID             apijson.Field
	CreatedAt      apijson.Field
	CustomerID     apijson.Field
	ExpiresAt      apijson.Field
	FirstPaymentID apijson.Field
	FunnelID       apijson.Field
	Status         apijson.Field
	Steps          apijson.Field
	VersionNo      apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *UpsellJourney) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellJourneyJSON) RawJSON() string {
	return r.raw
}

// The state of an upsell journey.
type UpsellJourneyStatus string

const (
	UpsellJourneyStatusActive    UpsellJourneyStatus = "active"
	UpsellJourneyStatusCompleted UpsellJourneyStatus = "completed"
	UpsellJourneyStatusExpired   UpsellJourneyStatus = "expired"
)

func (r UpsellJourneyStatus) IsKnown() bool {
	switch r {
	case UpsellJourneyStatusActive, UpsellJourneyStatusCompleted, UpsellJourneyStatusExpired:
		return true
	}
	return false
}

type UpsellJourneyStep struct {
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The currency of the first payment.
	Currency Currency `json:"currency" api:"required"`
	OfferID  string   `json:"offer_id" api:"required"`
	// The state of one offer in a journey.
	Outcome UpsellStepOutcome `json:"outcome" api:"required"`
	// Each payment of the offer, also a failed one. The oldest comes first.
	PaymentIDs []string `json:"payment_ids" api:"required"`
	// The position of the offer in the journey. The first offer has `1`.
	Seq       int64     `json:"seq" api:"required"`
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// `null` for an offer that the customer did not see.
	PayMode UpsellPayMode `json:"pay_mode" api:"nullable"`
	// The price that the customer saw, with tax, in the smallest unit of `currency`.
	QuoteTotal int64                 `json:"quote_total" api:"nullable"`
	JSON       upsellJourneyStepJSON `json:"-"`
}

// upsellJourneyStepJSON contains the JSON metadata for the struct
// [UpsellJourneyStep]
type upsellJourneyStepJSON struct {
	CreatedAt   apijson.Field
	Currency    apijson.Field
	OfferID     apijson.Field
	Outcome     apijson.Field
	PaymentIDs  apijson.Field
	Seq         apijson.Field
	UpdatedAt   apijson.Field
	PayMode     apijson.Field
	QuoteTotal  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *UpsellJourneyStep) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellJourneyStepJSON) RawJSON() string {
	return r.raw
}

// How the customer pays for an offer.
type UpsellPayMode string

const (
	UpsellPayModeOneClick UpsellPayMode = "one_click"
	UpsellPayModeWallet   UpsellPayMode = "wallet"
	UpsellPayModeForm     UpsellPayMode = "form"
)

func (r UpsellPayMode) IsKnown() bool {
	switch r {
	case UpsellPayModeOneClick, UpsellPayModeWallet, UpsellPayModeForm:
		return true
	}
	return false
}

// The state of one offer in a journey.
type UpsellStepOutcome string

const (
	UpsellStepOutcomeShown      UpsellStepOutcome = "shown"
	UpsellStepOutcomeSkipped    UpsellStepOutcome = "skipped"
	UpsellStepOutcomePaying     UpsellStepOutcome = "paying"
	UpsellStepOutcomeProcessing UpsellStepOutcome = "processing"
	UpsellStepOutcomeAccepted   UpsellStepOutcome = "accepted"
	UpsellStepOutcomeDeclined   UpsellStepOutcome = "declined"
	UpsellStepOutcomeTimedOut   UpsellStepOutcome = "timed_out"
	UpsellStepOutcomeFailed     UpsellStepOutcome = "failed"
)

func (r UpsellStepOutcome) IsKnown() bool {
	switch r {
	case UpsellStepOutcomeShown, UpsellStepOutcomeSkipped, UpsellStepOutcomePaying, UpsellStepOutcomeProcessing, UpsellStepOutcomeAccepted, UpsellStepOutcomeDeclined, UpsellStepOutcomeTimedOut, UpsellStepOutcomeFailed:
		return true
	}
	return false
}
