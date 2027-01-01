// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dodopayments

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"time"

	"github.com/dodopayments/dodopayments-go/internal/apijson"
	"github.com/dodopayments/dodopayments-go/internal/apiquery"
	"github.com/dodopayments/dodopayments-go/internal/param"
	"github.com/dodopayments/dodopayments-go/internal/requestconfig"
	"github.com/dodopayments/dodopayments-go/option"
	"github.com/dodopayments/dodopayments-go/packages/pagination"
	"github.com/tidwall/gjson"
)

// SubscriptionService contains methods and other services that help with
// interacting with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSubscriptionService] method instead.
type SubscriptionService struct {
	Options []option.RequestOption
}

// NewSubscriptionService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewSubscriptionService(opts ...option.RequestOption) (r *SubscriptionService) {
	r = &SubscriptionService{}
	r.Options = opts
	return
}

// Deprecated: deprecated
func (r *SubscriptionService) New(ctx context.Context, body SubscriptionNewParams, opts ...option.RequestOption) (res *SubscriptionNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "subscriptions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

func (r *SubscriptionService) Get(ctx context.Context, subscriptionID string, query SubscriptionGetParams, opts ...option.RequestOption) (res *Subscription, err error) {
	opts = slices.Concat(r.Options, opts)
	if subscriptionID == "" {
		err = errors.New("missing required subscription_id parameter")
		return nil, err
	}
	if subscriptionID == "." || subscriptionID == ".." {
		err = errors.New(`invalid subscription_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("subscriptions/%s", url.PathEscape(subscriptionID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

func (r *SubscriptionService) Update(ctx context.Context, subscriptionID string, body SubscriptionUpdateParams, opts ...option.RequestOption) (res *Subscription, err error) {
	opts = slices.Concat(r.Options, opts)
	if subscriptionID == "" {
		err = errors.New("missing required subscription_id parameter")
		return nil, err
	}
	if subscriptionID == "." || subscriptionID == ".." {
		err = errors.New(`invalid subscription_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("subscriptions/%s", url.PathEscape(subscriptionID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

func (r *SubscriptionService) List(ctx context.Context, query SubscriptionListParams, opts ...option.RequestOption) (res *pagination.DefaultPageNumberPagination[SubscriptionListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "subscriptions"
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

func (r *SubscriptionService) ListAutoPaging(ctx context.Context, query SubscriptionListParams, opts ...option.RequestOption) *pagination.DefaultPageNumberPaginationAutoPager[SubscriptionListResponse] {
	return pagination.NewDefaultPageNumberPaginationAutoPager(r.List(ctx, query, opts...))
}

func (r *SubscriptionService) CancelChangePlan(ctx context.Context, subscriptionID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if subscriptionID == "" {
		err = errors.New("missing required subscription_id parameter")
		return err
	}
	if subscriptionID == "." || subscriptionID == ".." {
		err = errors.New(`invalid subscription_id parameter: it must not be "." or ".."`)
		return err
	}
	path := fmt.Sprintf("subscriptions/%s/change-plan/scheduled", url.PathEscape(subscriptionID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

func (r *SubscriptionService) ChangePlan(ctx context.Context, subscriptionID string, body SubscriptionChangePlanParams, opts ...option.RequestOption) (res *SubscriptionChangePlanResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if subscriptionID == "" {
		err = errors.New("missing required subscription_id parameter")
		return nil, err
	}
	if subscriptionID == "." || subscriptionID == ".." {
		err = errors.New(`invalid subscription_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("subscriptions/%s/change-plan", url.PathEscape(subscriptionID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

func (r *SubscriptionService) Charge(ctx context.Context, subscriptionID string, body SubscriptionChargeParams, opts ...option.RequestOption) (res *SubscriptionChargeResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if subscriptionID == "" {
		err = errors.New("missing required subscription_id parameter")
		return nil, err
	}
	if subscriptionID == "." || subscriptionID == ".." {
		err = errors.New(`invalid subscription_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("subscriptions/%s/charge", url.PathEscape(subscriptionID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

func (r *SubscriptionService) PreviewChangePlan(ctx context.Context, subscriptionID string, body SubscriptionPreviewChangePlanParams, opts ...option.RequestOption) (res *SubscriptionPreviewChangePlanResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if subscriptionID == "" {
		err = errors.New("missing required subscription_id parameter")
		return nil, err
	}
	if subscriptionID == "." || subscriptionID == ".." {
		err = errors.New(`invalid subscription_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("subscriptions/%s/change-plan/preview", url.PathEscape(subscriptionID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

func (r *SubscriptionService) GetCreditUsage(ctx context.Context, subscriptionID string, opts ...option.RequestOption) (res *SubscriptionGetCreditUsageResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if subscriptionID == "" {
		err = errors.New("missing required subscription_id parameter")
		return nil, err
	}
	if subscriptionID == "." || subscriptionID == ".." {
		err = errors.New(`invalid subscription_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("subscriptions/%s/credit-usage", url.PathEscape(subscriptionID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Prices the next cycle invoice of an invoice-led subscription. The invoice ID in
// the response is not stored, so the response has no allowed actions and no
// editable fields.
func (r *SubscriptionService) GetUpcomingInvoice(ctx context.Context, subscriptionID string, opts ...option.RequestOption) (res *Invoice, err error) {
	opts = slices.Concat(r.Options, opts)
	if subscriptionID == "" {
		err = errors.New("missing required subscription_id parameter")
		return nil, err
	}
	if subscriptionID == "." || subscriptionID == ".." {
		err = errors.New(`invalid subscription_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("subscriptions/%s/upcoming-invoice", url.PathEscape(subscriptionID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Get detailed usage history for a subscription that includes usage-based billing
// (metered components). This endpoint provides insights into customer usage
// patterns and billing calculations over time.
//
// ## What You'll Get:
//
//   - **Billing periods**: Each item represents a billing cycle with start and end
//     dates
//   - **Meter usage**: Detailed breakdown of usage for each meter configured on the
//     subscription
//   - **Usage calculations**: Total units consumed, free threshold units, and
//     chargeable units
//   - **Historical tracking**: Complete audit trail of usage-based charges
//
// ## Use Cases:
//
// - **Customer support**: Investigate billing questions and usage discrepancies
// - **Usage analytics**: Analyze customer consumption patterns over time
// - **Billing transparency**: Provide customers with detailed usage breakdowns
// - **Revenue optimization**: Identify usage trends to optimize pricing strategies
//
// ## Filtering Options:
//
// - **Date range filtering**: Get usage history for specific time periods
// - **Meter-specific filtering**: Focus on usage for a particular meter
// - **Pagination**: Navigate through large usage histories efficiently
//
// ## Important Notes:
//
//   - Only returns data for subscriptions with usage-based (metered) components
//   - Usage history is organized by billing periods (subscription cycles)
//   - Free threshold units are calculated and displayed separately from chargeable
//     units
//   - Historical data is preserved even if meter configurations change
//
// ## Example Query Patterns:
//
//   - Get last 3 months:
//     `?start_date=2024-01-01T00:00:00Z&end_date=2024-03-31T23:59:59Z`
//   - Filter by meter: `?meter_id=mtr_api_requests`
//   - Paginate results: `?page_size=20&page_number=1`
//   - Recent usage: `?start_date=2024-03-01T00:00:00Z` (from March 1st to now)
func (r *SubscriptionService) GetUsageHistory(ctx context.Context, subscriptionID string, query SubscriptionGetUsageHistoryParams, opts ...option.RequestOption) (res *pagination.DefaultPageNumberPagination[SubscriptionGetUsageHistoryResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if subscriptionID == "" {
		err = errors.New("missing required subscription_id parameter")
		return nil, err
	}
	if subscriptionID == "." || subscriptionID == ".." {
		err = errors.New(`invalid subscription_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("subscriptions/%s/usage-history", url.PathEscape(subscriptionID))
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

// Get detailed usage history for a subscription that includes usage-based billing
// (metered components). This endpoint provides insights into customer usage
// patterns and billing calculations over time.
//
// ## What You'll Get:
//
//   - **Billing periods**: Each item represents a billing cycle with start and end
//     dates
//   - **Meter usage**: Detailed breakdown of usage for each meter configured on the
//     subscription
//   - **Usage calculations**: Total units consumed, free threshold units, and
//     chargeable units
//   - **Historical tracking**: Complete audit trail of usage-based charges
//
// ## Use Cases:
//
// - **Customer support**: Investigate billing questions and usage discrepancies
// - **Usage analytics**: Analyze customer consumption patterns over time
// - **Billing transparency**: Provide customers with detailed usage breakdowns
// - **Revenue optimization**: Identify usage trends to optimize pricing strategies
//
// ## Filtering Options:
//
// - **Date range filtering**: Get usage history for specific time periods
// - **Meter-specific filtering**: Focus on usage for a particular meter
// - **Pagination**: Navigate through large usage histories efficiently
//
// ## Important Notes:
//
//   - Only returns data for subscriptions with usage-based (metered) components
//   - Usage history is organized by billing periods (subscription cycles)
//   - Free threshold units are calculated and displayed separately from chargeable
//     units
//   - Historical data is preserved even if meter configurations change
//
// ## Example Query Patterns:
//
//   - Get last 3 months:
//     `?start_date=2024-01-01T00:00:00Z&end_date=2024-03-31T23:59:59Z`
//   - Filter by meter: `?meter_id=mtr_api_requests`
//   - Paginate results: `?page_size=20&page_number=1`
//   - Recent usage: `?start_date=2024-03-01T00:00:00Z` (from March 1st to now)
func (r *SubscriptionService) GetUsageHistoryAutoPaging(ctx context.Context, subscriptionID string, query SubscriptionGetUsageHistoryParams, opts ...option.RequestOption) *pagination.DefaultPageNumberPaginationAutoPager[SubscriptionGetUsageHistoryResponse] {
	return pagination.NewDefaultPageNumberPaginationAutoPager(r.GetUsageHistory(ctx, subscriptionID, query, opts...))
}

// Creates an invoice-led subscription and a first invoice for the trial. A free
// trial gets a paid $0 invoice. A paid trial gets an open invoice for the trial
// fee, and the subscription starts when the customer pays it. The first invoice
// after the trial bills the full price at `trial_ends_at`.
func (r *SubscriptionService) StartTrial(ctx context.Context, params SubscriptionStartTrialParams, opts ...option.RequestOption) (res *SubscriptionStartTrialResponse, err error) {
	if params.IdempotencyKey.Present {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "billing/subscriptions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// For an invoice-led subscription, billing charges the open invoices after the
// change, so the response has no payment.
func (r *SubscriptionService) UpdatePaymentMethod(ctx context.Context, subscriptionID string, body SubscriptionUpdatePaymentMethodParams, opts ...option.RequestOption) (res *SubscriptionUpdatePaymentMethodResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if subscriptionID == "" {
		err = errors.New("missing required subscription_id parameter")
		return nil, err
	}
	if subscriptionID == "." || subscriptionID == ".." {
		err = errors.New(`invalid subscription_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("subscriptions/%s/update-payment-method", url.PathEscape(subscriptionID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Response struct representing subscription details
type AddonCartResponseItem struct {
	AddonID  string                    `json:"addon_id" api:"required"`
	Quantity int64                     `json:"quantity" api:"required"`
	JSON     addonCartResponseItemJSON `json:"-"`
}

// addonCartResponseItemJSON contains the JSON metadata for the struct
// [AddonCartResponseItem]
type addonCartResponseItemJSON struct {
	AddonID     apijson.Field
	Quantity    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AddonCartResponseItem) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r addonCartResponseItemJSON) RawJSON() string {
	return r.raw
}

type AttachAddon struct {
	AddonID string `json:"addon_id" api:"required"`
	// Number of units of this addon.
	Quantity int64           `json:"quantity" api:"required"`
	JSON     attachAddonJSON `json:"-"`
}

// attachAddonJSON contains the JSON metadata for the struct [AttachAddon]
type attachAddonJSON struct {
	AddonID     apijson.Field
	Quantity    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AttachAddon) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r attachAddonJSON) RawJSON() string {
	return r.raw
}

type AttachAddonParam struct {
	AddonID param.Field[string] `json:"addon_id" api:"required"`
	// Number of units of this addon.
	Quantity param.Field[int64] `json:"quantity" api:"required"`
}

func (r AttachAddonParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CancellationFeedback string

const (
	CancellationFeedbackTooExpensive    CancellationFeedback = "too_expensive"
	CancellationFeedbackMissingFeatures CancellationFeedback = "missing_features"
	CancellationFeedbackSwitchedService CancellationFeedback = "switched_service"
	CancellationFeedbackUnused          CancellationFeedback = "unused"
	CancellationFeedbackCustomerService CancellationFeedback = "customer_service"
	CancellationFeedbackLowQuality      CancellationFeedback = "low_quality"
	CancellationFeedbackTooComplex      CancellationFeedback = "too_complex"
	CancellationFeedbackOther           CancellationFeedback = "other"
)

func (r CancellationFeedback) IsKnown() bool {
	switch r {
	case CancellationFeedbackTooExpensive, CancellationFeedbackMissingFeatures, CancellationFeedbackSwitchedService, CancellationFeedbackUnused, CancellationFeedbackCustomerService, CancellationFeedbackLowQuality, CancellationFeedbackTooComplex, CancellationFeedbackOther:
		return true
	}
	return false
}

// Response struct representing credit entitlement cart details for a subscription
type CreditEntitlementCartResponse struct {
	// Auto top-up settings of this credit entitlement on the subscription.
	AutoTopUp             AutoTopUpResponse `json:"auto_top_up" api:"required"`
	CreditEntitlementID   string            `json:"credit_entitlement_id" api:"required"`
	CreditEntitlementName string            `json:"credit_entitlement_name" api:"required"`
	CreditsAmount         string            `json:"credits_amount" api:"required"`
	// Whether the unused credits expire at the next renewal or plan change
	ExpiresAtRenewal bool `json:"expires_at_renewal" api:"required"`
	// Customer's current overage balance for this entitlement
	OverageBalance string `json:"overage_balance" api:"required"`
	// Controls how overage is handled at the end of a billing cycle.
	//
	// | Preset                     | Charge at billing | Credits reduce overage | Preserve overage at reset |
	// | -------------------------- | :---------------: | :--------------------: | :-----------------------: |
	// | `forgive_at_reset`         |        No         |           No           |            No             |
	// | `invoice_at_billing`       |        Yes        |           No           |            No             |
	// | `carry_deficit`            |        No         |           No           |            Yes            |
	// | `carry_deficit_auto_repay` |        No         |          Yes           |            Yes            |
	OverageBehavior CbbOverageBehavior `json:"overage_behavior" api:"required"`
	OverageEnabled  bool               `json:"overage_enabled" api:"required"`
	ProductID       string             `json:"product_id" api:"required"`
	// Customer's current remaining credit balance for this entitlement
	RemainingBalance string `json:"remaining_balance" api:"required"`
	RolloverEnabled  bool   `json:"rollover_enabled" api:"required"`
	// Unit label for the credit entitlement (e.g., "API Calls", "Tokens")
	Unit string `json:"unit" api:"required"`
	// True after 3 failed auto top-up refills in sequence. A new payment method or a
	// turn on ends the pause. Only `GET /subscriptions/{subscription_id}` returns it.
	AutoTopUpPaused bool `json:"auto_top_up_paused" api:"nullable"`
	// The auto top-up refills of the current billing period that count toward the cap.
	// Only `GET /subscriptions/{subscription_id}` returns it.
	AutoTopUpRefillsThisPeriod int64  `json:"auto_top_up_refills_this_period" api:"nullable"`
	ExpiresAfterDays           int64  `json:"expires_after_days" api:"nullable"`
	LowBalanceThresholdPercent int64  `json:"low_balance_threshold_percent" api:"nullable"`
	MaxRolloverCount           int64  `json:"max_rollover_count" api:"nullable"`
	OverageLimit               string `json:"overage_limit" api:"nullable"`
	RolloverPercentage         int64  `json:"rollover_percentage" api:"nullable"`
	RolloverTimeframeCount     int64  `json:"rollover_timeframe_count" api:"nullable"`
	// Unit of a duration count (e.g. license-key validity period).
	RolloverTimeframeInterval TimeInterval                      `json:"rollover_timeframe_interval" api:"nullable"`
	JSON                      creditEntitlementCartResponseJSON `json:"-"`
}

// creditEntitlementCartResponseJSON contains the JSON metadata for the struct
// [CreditEntitlementCartResponse]
type creditEntitlementCartResponseJSON struct {
	AutoTopUp                  apijson.Field
	CreditEntitlementID        apijson.Field
	CreditEntitlementName      apijson.Field
	CreditsAmount              apijson.Field
	ExpiresAtRenewal           apijson.Field
	OverageBalance             apijson.Field
	OverageBehavior            apijson.Field
	OverageEnabled             apijson.Field
	ProductID                  apijson.Field
	RemainingBalance           apijson.Field
	RolloverEnabled            apijson.Field
	Unit                       apijson.Field
	AutoTopUpPaused            apijson.Field
	AutoTopUpRefillsThisPeriod apijson.Field
	ExpiresAfterDays           apijson.Field
	LowBalanceThresholdPercent apijson.Field
	MaxRolloverCount           apijson.Field
	OverageLimit               apijson.Field
	RolloverPercentage         apijson.Field
	RolloverTimeframeCount     apijson.Field
	RolloverTimeframeInterval  apijson.Field
	raw                        string
	ExtraFields                map[string]apijson.Field
}

func (r *CreditEntitlementCartResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditEntitlementCartResponseJSON) RawJSON() string {
	return r.raw
}

// One block of renewals at the same amount. A new block starts each time a code
// ends.
type FuturePayment struct {
	// The amount of each renewal, including tax, in the response currency. A block
	// after a code ends is an estimate: that renewal can round the price again, for
	// example to a charm price.
	Amount int64 `json:"amount" api:"required"`
	// The date of the first renewal of the block.
	StartsAt time.Time `json:"starts_at" api:"required" format:"date"`
	// The tax in `amount`. It is an estimate when `amount` is an estimate.
	Tax int64 `json:"tax" api:"required"`
	// The number of renewals at this amount. `None` has no end.
	Cycles int64             `json:"cycles" api:"nullable"`
	JSON   futurePaymentJSON `json:"-"`
}

// futurePaymentJSON contains the JSON metadata for the struct [FuturePayment]
type futurePaymentJSON struct {
	Amount      apijson.Field
	StartsAt    apijson.Field
	Tax         apijson.Field
	Cycles      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *FuturePayment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r futurePaymentJSON) RawJSON() string {
	return r.raw
}

// Response struct representing usage-based meter cart details for a subscription
type MeterCartResponseItem struct {
	Currency        Currency                  `json:"currency" api:"required"`
	FreeThreshold   int64                     `json:"free_threshold" api:"required"`
	MeasurementUnit string                    `json:"measurement_unit" api:"required"`
	MeterID         string                    `json:"meter_id" api:"required"`
	Name            string                    `json:"name" api:"required"`
	Description     string                    `json:"description" api:"nullable"`
	PricePerUnit    string                    `json:"price_per_unit" api:"nullable"`
	JSON            meterCartResponseItemJSON `json:"-"`
}

// meterCartResponseItemJSON contains the JSON metadata for the struct
// [MeterCartResponseItem]
type meterCartResponseItemJSON struct {
	Currency        apijson.Field
	FreeThreshold   apijson.Field
	MeasurementUnit apijson.Field
	MeterID         apijson.Field
	Name            apijson.Field
	Description     apijson.Field
	PricePerUnit    apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *MeterCartResponseItem) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r meterCartResponseItemJSON) RawJSON() string {
	return r.raw
}

// Response struct representing meter-credit entitlement mapping cart details for a
// subscription
type MeterCreditEntitlementCartResponse struct {
	CreditEntitlementID string                                 `json:"credit_entitlement_id" api:"required"`
	MeterID             string                                 `json:"meter_id" api:"required"`
	MeterName           string                                 `json:"meter_name" api:"required"`
	MeterUnitsPerCredit string                                 `json:"meter_units_per_credit" api:"required"`
	ProductID           string                                 `json:"product_id" api:"required"`
	JSON                meterCreditEntitlementCartResponseJSON `json:"-"`
}

// meterCreditEntitlementCartResponseJSON contains the JSON metadata for the struct
// [MeterCreditEntitlementCartResponse]
type meterCreditEntitlementCartResponseJSON struct {
	CreditEntitlementID apijson.Field
	MeterID             apijson.Field
	MeterName           apijson.Field
	MeterUnitsPerCredit apijson.Field
	ProductID           apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *MeterCreditEntitlementCartResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r meterCreditEntitlementCartResponseJSON) RawJSON() string {
	return r.raw
}

type OnDemandSubscriptionParam struct {
	// If set as True, does not perform any charge and only authorizes payment method
	// details for future use.
	MandateOnly param.Field[bool] `json:"mandate_only" api:"required"`
	// Whether adaptive currency fees should be included in the product_price (true) or
	// added on top (false). This field is ignored if adaptive pricing is not enabled
	// for the business.
	AdaptiveCurrencyFeesInclusive param.Field[bool] `json:"adaptive_currency_fees_inclusive"`
	// Optional currency of the product price. If not specified, defaults to the
	// currency of the product.
	ProductCurrency param.Field[Currency] `json:"product_currency"`
	// Optional product description override for billing and line items. If not
	// specified, the stored description of the product will be used.
	ProductDescription param.Field[string] `json:"product_description"`
	// Product price for the initial charge to customer If not specified the stored
	// price of the product will be used Represented in the lowest denomination of the
	// currency (e.g., cents for USD). For example, to charge $1.00, pass `100`.
	ProductPrice param.Field[int64] `json:"product_price"`
}

func (r OnDemandSubscriptionParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ScheduledPlanChange struct {
	// The scheduled plan change ID
	ID string `json:"id" api:"required"`
	// Addons included in the scheduled change
	Addons []ScheduledPlanChangeAddon `json:"addons" api:"required"`
	// When this scheduled change was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// When the change will be applied
	EffectiveAt time.Time `json:"effective_at" api:"required" format:"date-time"`
	// The number of `payment_frequency_interval` units in one billing period of the
	// new plan.
	PaymentFrequencyCount int64 `json:"payment_frequency_count" api:"required"`
	// The time unit of one billing period of the new plan.
	PaymentFrequencyInterval TimeInterval `json:"payment_frequency_interval" api:"required"`
	// The product ID the subscription will change to
	ProductID string `json:"product_id" api:"required"`
	// Quantity for the new plan
	Quantity int64 `json:"quantity" api:"required"`
	// The recurring amount of the new plan for one billing period, in the lowest
	// denomination of the subscription `currency`. It includes the quantity, the
	// addons and the discounts at the time of the schedule. It does not include usage
	// charges. When `tax_inclusive` is true, this amount includes the tax. Dodo
	// Payments converts the amount again at the exchange rate on `effective_at`. Thus
	// the charged amount can be different.
	RecurringPreTaxAmount int64 `json:"recurring_pre_tax_amount" api:"required"`
	// True when `recurring_pre_tax_amount` includes the tax.
	TaxInclusive bool `json:"tax_inclusive" api:"required"`
	// Description of the product being changed to
	ProductDescription string `json:"product_description" api:"nullable"`
	// Name of the product being changed to
	ProductName string                  `json:"product_name" api:"nullable"`
	JSON        scheduledPlanChangeJSON `json:"-"`
}

// scheduledPlanChangeJSON contains the JSON metadata for the struct
// [ScheduledPlanChange]
type scheduledPlanChangeJSON struct {
	ID                       apijson.Field
	Addons                   apijson.Field
	CreatedAt                apijson.Field
	EffectiveAt              apijson.Field
	PaymentFrequencyCount    apijson.Field
	PaymentFrequencyInterval apijson.Field
	ProductID                apijson.Field
	Quantity                 apijson.Field
	RecurringPreTaxAmount    apijson.Field
	TaxInclusive             apijson.Field
	ProductDescription       apijson.Field
	ProductName              apijson.Field
	raw                      string
	ExtraFields              map[string]apijson.Field
}

func (r *ScheduledPlanChange) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scheduledPlanChangeJSON) RawJSON() string {
	return r.raw
}

type ScheduledPlanChangeAddon struct {
	// The addon ID
	AddonID string `json:"addon_id" api:"required"`
	// Name of the addon
	Name string `json:"name" api:"required"`
	// Quantity of the addon
	Quantity int64                        `json:"quantity" api:"required"`
	JSON     scheduledPlanChangeAddonJSON `json:"-"`
}

// scheduledPlanChangeAddonJSON contains the JSON metadata for the struct
// [ScheduledPlanChangeAddon]
type scheduledPlanChangeAddonJSON struct {
	AddonID     apijson.Field
	Name        apijson.Field
	Quantity    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ScheduledPlanChangeAddon) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scheduledPlanChangeAddonJSON) RawJSON() string {
	return r.raw
}

// Response struct representing subscription details
type Subscription struct {
	// Addons associated with this subscription
	Addons []AddonCartResponseItem `json:"addons" api:"required"`
	// Billing address details for payments
	Billing BillingAddress `json:"billing" api:"required"`
	// `invoice_led` when invoices bill the subscription. `normal` otherwise.
	BillingMode SubscriptionBillingMode `json:"billing_mode" api:"required"`
	// Brand id this subscription belongs to
	BrandID string `json:"brand_id" api:"required"`
	// Indicates if the subscription will cancel at the next billing date
	CancelAtNextBillingDate bool `json:"cancel_at_next_billing_date" api:"required"`
	// Timestamp when the subscription was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Credit entitlement cart settings for this subscription
	CreditEntitlementCart []CreditEntitlementCartResponse `json:"credit_entitlement_cart" api:"required"`
	// Currency used for the subscription payments
	Currency Currency `json:"currency" api:"required"`
	// Customer details associated with the subscription
	Customer CustomerLimitedDetails `json:"customer" api:"required"`
	// Whether a payment method is on file. False while a card-optional subscription
	// waits for the customer to add one.
	HasPaymentMethod bool `json:"has_payment_method" api:"required"`
	// Additional custom data associated with the subscription
	Metadata Metadata `json:"metadata" api:"required"`
	// Meter credit entitlement cart settings for this subscription
	MeterCreditEntitlementCart []MeterCreditEntitlementCartResponse `json:"meter_credit_entitlement_cart" api:"required"`
	// Meters associated with this subscription (for usage-based billing)
	Meters []MeterCartResponseItem `json:"meters" api:"required"`
	// Timestamp of the next scheduled billing. Indicates the end of current billing
	// period
	NextBillingDate time.Time `json:"next_billing_date" api:"required" format:"date-time"`
	// Wether the subscription is on-demand or not
	OnDemand bool `json:"on_demand" api:"required"`
	// Indicates if the subscription will pause at the next billing date
	PauseAtNextBillingDate bool `json:"pause_at_next_billing_date" api:"required"`
	// Number of payment frequency intervals
	PaymentFrequencyCount int64 `json:"payment_frequency_count" api:"required"`
	// Time interval for payment frequency (e.g. month, year)
	PaymentFrequencyInterval TimeInterval `json:"payment_frequency_interval" api:"required"`
	// Timestamp of the last payment. Indicates the start of current billing period
	PreviousBillingDate time.Time `json:"previous_billing_date" api:"required" format:"date-time"`
	// Identifier of the product associated with this subscription
	ProductID string `json:"product_id" api:"required"`
	// Number of units/items included in the subscription
	Quantity int64 `json:"quantity" api:"required"`
	// Amount charged before tax for each recurring payment in the currency's smallest
	// unit (cents for USD, yen for JPY, fils for KWD)
	RecurringPreTaxAmount int64 `json:"recurring_pre_tax_amount" api:"required"`
	// Current status of the subscription
	Status SubscriptionStatus `json:"status" api:"required"`
	// Unique identifier for the subscription
	SubscriptionID string `json:"subscription_id" api:"required"`
	// Number of subscription period intervals
	SubscriptionPeriodCount int64 `json:"subscription_period_count" api:"required"`
	// Time interval for the subscription period (e.g. month, year)
	SubscriptionPeriodInterval TimeInterval `json:"subscription_period_interval" api:"required"`
	// Indicates if the recurring_pre_tax_amount is tax inclusive
	TaxInclusive bool `json:"tax_inclusive" api:"required"`
	// Number of days in the trial period (0 if no trial)
	TrialPeriodDays int64 `json:"trial_period_days" api:"required"`
	// The type of the trial. `none` when the subscription has no trial. An imported
	// subscription shows `none`.
	TrialType TrialType `json:"trial_type" api:"required"`
	// Free-text cancellation comment, if any
	CancellationComment string `json:"cancellation_comment" api:"nullable"`
	// Customer-supplied churn reason, if any
	CancellationFeedback CancellationFeedback `json:"cancellation_feedback" api:"nullable"`
	// Cancelled timestamp if the subscription is cancelled
	CancelledAt time.Time `json:"cancelled_at" api:"nullable" format:"date-time"`
	// The caller that cancelled the subscription or scheduled its cancel. `null` when
	// no caller is known, for example when the system cancelled the subscription.
	CancelledBy SubscriptionCancelledBy `json:"cancelled_by" api:"nullable"`
	// How an invoice-led subscription collects each invoice. `null` for `normal`.
	CollectionMethod CollectionMethod `json:"collection_method" api:"nullable"`
	// Customer's responses to custom fields collected during checkout
	CustomFieldResponses []CustomFieldResponse `json:"custom_field_responses" api:"nullable"`
	// Business / legal name associated with the tax id (B2B). When set this is used on
	// the invoice in place of the customer's personal name.
	CustomerBusinessName string `json:"customer_business_name" api:"nullable"`
	// DEPRECATED: Use discounts[].cycles_remaining instead.
	DiscountCyclesRemaining int64 `json:"discount_cycles_remaining" api:"nullable"`
	// DEPRECATED: Use discounts instead. Returns the first discount's ID if present.
	DiscountID string `json:"discount_id" api:"nullable"`
	// All stacked discounts applied, ordered by position
	Discounts []DiscountDetail `json:"discounts" api:"nullable"`
	// Timestamp when the subscription will expire
	ExpiresAt time.Time `json:"expires_at" api:"nullable" format:"date-time"`
	// Timestamp when the subscription was paused, if it currently is (or is `OnHold`
	// due to an unresolved pause settlement). `null` otherwise.
	PausedAt time.Time `json:"paused_at" api:"nullable" format:"date-time"`
	// Saved payment method id used for recurring charges
	PaymentMethodID string `json:"payment_method_id" api:"nullable"`
	// Days from the invoice date to the due date. `null` for `normal`.
	PaymentTermsDays int64 `json:"payment_terms_days" api:"nullable"`
	// The date of the automatic resume of a paused subscription, or of a scheduled
	// pause. `null` when the subscription has no resume date.
	ResumesAt time.Time `json:"resumes_at" api:"nullable" format:"date-time"`
	// Scheduled plan change details, if any
	ScheduledChange ScheduledPlanChange `json:"scheduled_change" api:"nullable"`
	// Tax identifier provided for this subscription (if applicable)
	TaxID string `json:"tax_id" api:"nullable"`
	// Per-unit trial amount after discounts, snapshotted at subscription creation
	// (price currency minor units, pre-quantity, pre-tax). Null for a free trial or no
	// trial.
	TrialAmount int64 `json:"trial_amount" api:"nullable"`
	// The time when the trial ends. While the trial runs, it is equal to
	// `next_billing_date`. After the trial, it is the start of the first paid billing
	// period, and it does not change. `null` when the subscription has no trial. A
	// trial runs when `status` is `active` and `trial_end` is after the current time.
	TrialEnd time.Time `json:"trial_end" api:"nullable" format:"date-time"`
	// The time when the trial started. This is the activation time of the
	// subscription. `null` when the subscription has no trial.
	TrialStart time.Time `json:"trial_start" api:"nullable" format:"date-time"`
	// When the unbilled usage reaches this amount, Dodo Payments charges the unbilled
	// usage at once. Represented in the lowest denomination of the subscription
	// currency. `null` when the subscription has no usage threshold.
	UsageThresholdAmount int64 `json:"usage_threshold_amount" api:"nullable"`
	// The subscription status after a failed threshold payment. `null` when the
	// subscription has no usage threshold.
	UsageThresholdFailureAction UsageThresholdFailureAction `json:"usage_threshold_failure_action" api:"nullable"`
	JSON                        subscriptionJSON            `json:"-"`
}

// subscriptionJSON contains the JSON metadata for the struct [Subscription]
type subscriptionJSON struct {
	Addons                      apijson.Field
	Billing                     apijson.Field
	BillingMode                 apijson.Field
	BrandID                     apijson.Field
	CancelAtNextBillingDate     apijson.Field
	CreatedAt                   apijson.Field
	CreditEntitlementCart       apijson.Field
	Currency                    apijson.Field
	Customer                    apijson.Field
	HasPaymentMethod            apijson.Field
	Metadata                    apijson.Field
	MeterCreditEntitlementCart  apijson.Field
	Meters                      apijson.Field
	NextBillingDate             apijson.Field
	OnDemand                    apijson.Field
	PauseAtNextBillingDate      apijson.Field
	PaymentFrequencyCount       apijson.Field
	PaymentFrequencyInterval    apijson.Field
	PreviousBillingDate         apijson.Field
	ProductID                   apijson.Field
	Quantity                    apijson.Field
	RecurringPreTaxAmount       apijson.Field
	Status                      apijson.Field
	SubscriptionID              apijson.Field
	SubscriptionPeriodCount     apijson.Field
	SubscriptionPeriodInterval  apijson.Field
	TaxInclusive                apijson.Field
	TrialPeriodDays             apijson.Field
	TrialType                   apijson.Field
	CancellationComment         apijson.Field
	CancellationFeedback        apijson.Field
	CancelledAt                 apijson.Field
	CancelledBy                 apijson.Field
	CollectionMethod            apijson.Field
	CustomFieldResponses        apijson.Field
	CustomerBusinessName        apijson.Field
	DiscountCyclesRemaining     apijson.Field
	DiscountID                  apijson.Field
	Discounts                   apijson.Field
	ExpiresAt                   apijson.Field
	PausedAt                    apijson.Field
	PaymentMethodID             apijson.Field
	PaymentTermsDays            apijson.Field
	ResumesAt                   apijson.Field
	ScheduledChange             apijson.Field
	TaxID                       apijson.Field
	TrialAmount                 apijson.Field
	TrialEnd                    apijson.Field
	TrialStart                  apijson.Field
	UsageThresholdAmount        apijson.Field
	UsageThresholdFailureAction apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *Subscription) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionJSON) RawJSON() string {
	return r.raw
}

// `invoice_led` when invoices bill the subscription. `normal` otherwise.
type SubscriptionBillingMode string

const (
	SubscriptionBillingModeNormal     SubscriptionBillingMode = "normal"
	SubscriptionBillingModeInvoiceLed SubscriptionBillingMode = "invoice_led"
)

func (r SubscriptionBillingMode) IsKnown() bool {
	switch r {
	case SubscriptionBillingModeNormal, SubscriptionBillingModeInvoiceLed:
		return true
	}
	return false
}

// The caller that cancelled a subscription or scheduled its cancel.
type SubscriptionCancelledBy struct {
	// The kind of caller.
	ActorType SubscriptionCancelledByActorType `json:"actor_type" api:"required"`
	// Email of the customer or of the dashboard user. `null` for an API key or the
	// Dodo Payments team.
	Email string `json:"email" api:"nullable"`
	// Name of the customer or of the dashboard user. `null` for an API key or the Dodo
	// Payments team.
	Name string                      `json:"name" api:"nullable"`
	JSON subscriptionCancelledByJSON `json:"-"`
}

// subscriptionCancelledByJSON contains the JSON metadata for the struct
// [SubscriptionCancelledBy]
type subscriptionCancelledByJSON struct {
	ActorType   apijson.Field
	Email       apijson.Field
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionCancelledBy) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionCancelledByJSON) RawJSON() string {
	return r.raw
}

// The kind of caller.
type SubscriptionCancelledByActorType string

const (
	SubscriptionCancelledByActorTypeCustomer     SubscriptionCancelledByActorType = "customer"
	SubscriptionCancelledByActorTypeMerchantUser SubscriptionCancelledByActorType = "merchant_user"
	SubscriptionCancelledByActorTypeAPIKey       SubscriptionCancelledByActorType = "api_key"
	SubscriptionCancelledByActorTypeDodoTeam     SubscriptionCancelledByActorType = "dodo_team"
)

func (r SubscriptionCancelledByActorType) IsKnown() bool {
	switch r {
	case SubscriptionCancelledByActorTypeCustomer, SubscriptionCancelledByActorTypeMerchantUser, SubscriptionCancelledByActorTypeAPIKey, SubscriptionCancelledByActorTypeDodoTeam:
		return true
	}
	return false
}

type SubscriptionStatus string

const (
	SubscriptionStatusPending   SubscriptionStatus = "pending"
	SubscriptionStatusActive    SubscriptionStatus = "active"
	SubscriptionStatusOnHold    SubscriptionStatus = "on_hold"
	SubscriptionStatusPaused    SubscriptionStatus = "paused"
	SubscriptionStatusCancelled SubscriptionStatus = "cancelled"
	SubscriptionStatusFailed    SubscriptionStatus = "failed"
	SubscriptionStatusExpired   SubscriptionStatus = "expired"
	SubscriptionStatusPastDue   SubscriptionStatus = "past_due"
)

func (r SubscriptionStatus) IsKnown() bool {
	switch r {
	case SubscriptionStatusPending, SubscriptionStatusActive, SubscriptionStatusOnHold, SubscriptionStatusPaused, SubscriptionStatusCancelled, SubscriptionStatusFailed, SubscriptionStatusExpired, SubscriptionStatusPastDue:
		return true
	}
	return false
}

// Unit of a duration count (e.g. license-key validity period).
type TimeInterval string

const (
	TimeIntervalDay   TimeInterval = "Day"
	TimeIntervalWeek  TimeInterval = "Week"
	TimeIntervalMonth TimeInterval = "Month"
	TimeIntervalYear  TimeInterval = "Year"
)

func (r TimeInterval) IsKnown() bool {
	switch r {
	case TimeIntervalDay, TimeIntervalWeek, TimeIntervalMonth, TimeIntervalYear:
		return true
	}
	return false
}

// The type of a trial: no trial, a free trial or a paid trial.
type TrialType string

const (
	TrialTypeNone TrialType = "none"
	TrialTypeFree TrialType = "free"
	TrialTypePaid TrialType = "paid"
)

func (r TrialType) IsKnown() bool {
	switch r {
	case TrialTypeNone, TrialTypeFree, TrialTypePaid:
		return true
	}
	return false
}

type UpdateSubscriptionPlanReqParam struct {
	// Unique identifier of the product to subscribe to
	ProductID param.Field[string] `json:"product_id" api:"required"`
	// Proration Billing Mode
	ProrationBillingMode param.Field[UpdateSubscriptionPlanReqProrationBillingMode] `json:"proration_billing_mode" api:"required"`
	// Number of units to subscribe for. Must be at least 1.
	Quantity param.Field[int64] `json:"quantity" api:"required"`
	// Whether adaptive currency fees should be included in the price (true) or added
	// on top (false). If not specified, uses the subscription's stored setting.
	AdaptiveCurrencyFeesInclusive param.Field[bool] `json:"adaptive_currency_fees_inclusive"`
	// Addons for the new plan. Note : Leaving this empty would remove any existing
	// addons
	Addons param.Field[[]AttachAddonParam] `json:"addons"`
	// Cancel the payment link of a pending plan change, so that this change can
	// replace it.
	//
	// The link is cancelled only if the customer has not started to pay. A paid or
	// in-progress payment gives a `409`. A failed cancel gives a `503`, and a retry is
	// safe.
	//
	// The request is validated before the cancel. A later failure, for example an
	// amount below the minimum, leaves the subscription on its current plan with no
	// open link. A retry is safe.
	//
	// The preview route shares this request body and ignores this field.
	CancelOlderPaymentLink param.Field[bool] `json:"cancel_older_payment_link"`
	// Replace a scheduled plan change with this one.
	//
	// The scheduled change is cancelled by the transaction that applies this change. A
	// change that never applies leaves the schedule in place.
	//
	// `effective_at: next_billing_date` is allowed. The new schedule then replaces the
	// old one in the request transaction.
	//
	// A pending plan change still gets a `409`. This field does not affect it.
	//
	// The preview route shares this request body, so a preview that sets this field
	// also passes the scheduled-change `409`.
	CancelScheduledChangePlan param.Field[bool] `json:"cancel_scheduled_change_plan"`
	// Collect the plan-change amount with a payment link. The customer then pays on a
	// checkout page.
	//
	// The business needs the `allow_plan_change_via_payment_link` capability. The
	// request needs `effective_at: immediately`. The request also needs
	// `on_payment_failure: prevent_change`.
	//
	// The preview route shares this request body and ignores this field.
	CollectViaPaymentLink param.Field[bool] `json:"collect_via_payment_link"`
	// Where a downgrade credit goes. Only invoice-led subscriptions read it. The
	// default is `customer_balance`.
	Credit param.Field[UpdateSubscriptionPlanReqCredit] `json:"credit"`
	// DEPRECATED: Use discount_codes instead. Cannot be used together with
	// discount_codes.
	//
	// Deprecated: Use `discount_id` instead.
	DiscountCode param.Field[string] `json:"discount_code"`
	// Stacked discount codes to apply to the new plan. Max 20. Cannot be used together
	// with discount_code. If provided, replaces any existing discount codes. Empty
	// array removes all discounts. If not provided (None), existing discounts with
	// preserve_on_plan_change=true are preserved.
	DiscountCodes param.Field[[]string] `json:"discount_codes"`
	// When to apply the plan change.
	//
	// - `immediately` (default): Apply the plan change right away
	// - `next_billing_date`: Schedule the change for the next billing date
	EffectiveAt param.Field[UpdateSubscriptionPlanReqEffectiveAt] `json:"effective_at"`
	// The invoice of a plan change billed now. Only invoice-led subscriptions read it.
	Invoice param.Field[UpdateSubscriptionPlanReqInvoiceParam] `json:"invoice"`
	// Metadata for the payment. If not passed, the metadata of the subscription will
	// be taken
	Metadata param.Field[MetadataParam] `json:"metadata"`
	// Controls behavior when the plan change payment fails.
	//
	//   - `prevent_change`: Keep subscription on current plan until payment succeeds
	//   - `apply_change` (default): Apply plan change immediately regardless of payment
	//     outcome
	//
	// With `effective_at: next_billing_date`, the plan change payment replaces the
	// renewal payment. If that payment fails with `prevent_change`, the plan change is
	// cancelled. The subscription then renews on the current plan, with the usual
	// payment retries.
	//
	// If not specified, uses the business-level default setting.
	OnPaymentFailure param.Field[UpdateSubscriptionPlanReqOnPaymentFailure] `json:"on_payment_failure"`
	// The URL that receives the customer after they pay the payment link. Needs
	// `collect_via_payment_link: true`. Without it, the request gets a `422`. A change
	// that collects no money issues no link and does not use the URL. The preview
	// route validates this field but does not use it.
	//
	// The redirect adds `subscription_id`, `payment_id` and `status`. The `status`
	// value is the status of the plan-change payment. It is not the status of the
	// subscription. When that payment fails, the subscription stays active on its
	// current plan. To try again, call this endpoint again to get a new link. The new
	// plan can apply after the redirect, when the payment webhook arrives.
	ReturnURL param.Field[string] `json:"return_url"`
}

func (r UpdateSubscriptionPlanReqParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Proration Billing Mode
type UpdateSubscriptionPlanReqProrationBillingMode string

const (
	UpdateSubscriptionPlanReqProrationBillingModeProratedImmediately          UpdateSubscriptionPlanReqProrationBillingMode = "prorated_immediately"
	UpdateSubscriptionPlanReqProrationBillingModeFullImmediately              UpdateSubscriptionPlanReqProrationBillingMode = "full_immediately"
	UpdateSubscriptionPlanReqProrationBillingModeDifferenceImmediately        UpdateSubscriptionPlanReqProrationBillingMode = "difference_immediately"
	UpdateSubscriptionPlanReqProrationBillingModeDoNotBill                    UpdateSubscriptionPlanReqProrationBillingMode = "do_not_bill"
	UpdateSubscriptionPlanReqProrationBillingModeProratedImmediatelyKeepCycle UpdateSubscriptionPlanReqProrationBillingMode = "prorated_immediately_keep_cycle"
)

func (r UpdateSubscriptionPlanReqProrationBillingMode) IsKnown() bool {
	switch r {
	case UpdateSubscriptionPlanReqProrationBillingModeProratedImmediately, UpdateSubscriptionPlanReqProrationBillingModeFullImmediately, UpdateSubscriptionPlanReqProrationBillingModeDifferenceImmediately, UpdateSubscriptionPlanReqProrationBillingModeDoNotBill, UpdateSubscriptionPlanReqProrationBillingModeProratedImmediatelyKeepCycle:
		return true
	}
	return false
}

// Where a downgrade credit goes. Only invoice-led subscriptions read it. The
// default is `customer_balance`.
type UpdateSubscriptionPlanReqCredit string

const (
	UpdateSubscriptionPlanReqCreditCustomerBalance UpdateSubscriptionPlanReqCredit = "customer_balance"
	UpdateSubscriptionPlanReqCreditRefund          UpdateSubscriptionPlanReqCredit = "refund"
)

func (r UpdateSubscriptionPlanReqCredit) IsKnown() bool {
	switch r {
	case UpdateSubscriptionPlanReqCreditCustomerBalance, UpdateSubscriptionPlanReqCreditRefund:
		return true
	}
	return false
}

// When to apply the plan change.
//
// - `immediately` (default): Apply the plan change right away
// - `next_billing_date`: Schedule the change for the next billing date
type UpdateSubscriptionPlanReqEffectiveAt string

const (
	UpdateSubscriptionPlanReqEffectiveAtImmediately     UpdateSubscriptionPlanReqEffectiveAt = "immediately"
	UpdateSubscriptionPlanReqEffectiveAtNextBillingDate UpdateSubscriptionPlanReqEffectiveAt = "next_billing_date"
)

func (r UpdateSubscriptionPlanReqEffectiveAt) IsKnown() bool {
	switch r {
	case UpdateSubscriptionPlanReqEffectiveAtImmediately, UpdateSubscriptionPlanReqEffectiveAtNextBillingDate:
		return true
	}
	return false
}

// The invoice of a plan change billed now. Only invoice-led subscriptions read it.
type UpdateSubscriptionPlanReqInvoiceParam struct {
	// The collection method of the invoice. The subscription value applies when
	// absent.
	CollectionMethod param.Field[CollectionMethod] `json:"collection_method"`
	// `false` keeps the invoice as a draft for review. Default `true`.
	Finalize param.Field[bool] `json:"finalize"`
	// The terms of the plan-change invoice. The subscription terms apply when absent.
	PaymentTerms param.Field[UpdateSubscriptionPlanReqInvoicePaymentTermsUnionParam] `json:"payment_terms"`
}

func (r UpdateSubscriptionPlanReqInvoiceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The terms of the plan-change invoice. The subscription terms apply when absent.
type UpdateSubscriptionPlanReqInvoicePaymentTermsParam struct {
	Type param.Field[UpdateSubscriptionPlanReqInvoicePaymentTermsType] `json:"type" api:"required"`
	Days param.Field[int64]                                            `json:"days"`
}

func (r UpdateSubscriptionPlanReqInvoicePaymentTermsParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r UpdateSubscriptionPlanReqInvoicePaymentTermsParam) implementsUpdateSubscriptionPlanReqInvoicePaymentTermsUnionParam() {
}

// The terms of the plan-change invoice. The subscription terms apply when absent.
//
// Satisfied by [UpdateSubscriptionPlanReqInvoicePaymentTermsDueOnReceiptParam],
// [UpdateSubscriptionPlanReqInvoicePaymentTermsNetParam],
// [UpdateSubscriptionPlanReqInvoicePaymentTermsParam].
type UpdateSubscriptionPlanReqInvoicePaymentTermsUnionParam interface {
	implementsUpdateSubscriptionPlanReqInvoicePaymentTermsUnionParam()
}

type UpdateSubscriptionPlanReqInvoicePaymentTermsDueOnReceiptParam struct {
	Type param.Field[UpdateSubscriptionPlanReqInvoicePaymentTermsDueOnReceiptType] `json:"type" api:"required"`
}

func (r UpdateSubscriptionPlanReqInvoicePaymentTermsDueOnReceiptParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r UpdateSubscriptionPlanReqInvoicePaymentTermsDueOnReceiptParam) implementsUpdateSubscriptionPlanReqInvoicePaymentTermsUnionParam() {
}

type UpdateSubscriptionPlanReqInvoicePaymentTermsDueOnReceiptType string

const (
	UpdateSubscriptionPlanReqInvoicePaymentTermsDueOnReceiptTypeDueOnReceipt UpdateSubscriptionPlanReqInvoicePaymentTermsDueOnReceiptType = "due_on_receipt"
)

func (r UpdateSubscriptionPlanReqInvoicePaymentTermsDueOnReceiptType) IsKnown() bool {
	switch r {
	case UpdateSubscriptionPlanReqInvoicePaymentTermsDueOnReceiptTypeDueOnReceipt:
		return true
	}
	return false
}

type UpdateSubscriptionPlanReqInvoicePaymentTermsNetParam struct {
	Days param.Field[int64]                                               `json:"days" api:"required"`
	Type param.Field[UpdateSubscriptionPlanReqInvoicePaymentTermsNetType] `json:"type" api:"required"`
}

func (r UpdateSubscriptionPlanReqInvoicePaymentTermsNetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r UpdateSubscriptionPlanReqInvoicePaymentTermsNetParam) implementsUpdateSubscriptionPlanReqInvoicePaymentTermsUnionParam() {
}

type UpdateSubscriptionPlanReqInvoicePaymentTermsNetType string

const (
	UpdateSubscriptionPlanReqInvoicePaymentTermsNetTypeNet UpdateSubscriptionPlanReqInvoicePaymentTermsNetType = "net"
)

func (r UpdateSubscriptionPlanReqInvoicePaymentTermsNetType) IsKnown() bool {
	switch r {
	case UpdateSubscriptionPlanReqInvoicePaymentTermsNetTypeNet:
		return true
	}
	return false
}

type UpdateSubscriptionPlanReqInvoicePaymentTermsType string

const (
	UpdateSubscriptionPlanReqInvoicePaymentTermsTypeDueOnReceipt UpdateSubscriptionPlanReqInvoicePaymentTermsType = "due_on_receipt"
	UpdateSubscriptionPlanReqInvoicePaymentTermsTypeNet          UpdateSubscriptionPlanReqInvoicePaymentTermsType = "net"
)

func (r UpdateSubscriptionPlanReqInvoicePaymentTermsType) IsKnown() bool {
	switch r {
	case UpdateSubscriptionPlanReqInvoicePaymentTermsTypeDueOnReceipt, UpdateSubscriptionPlanReqInvoicePaymentTermsTypeNet:
		return true
	}
	return false
}

// Controls behavior when the plan change payment fails.
//
//   - `prevent_change`: Keep subscription on current plan until payment succeeds
//   - `apply_change` (default): Apply plan change immediately regardless of payment
//     outcome
//
// With `effective_at: next_billing_date`, the plan change payment replaces the
// renewal payment. If that payment fails with `prevent_change`, the plan change is
// cancelled. The subscription then renews on the current plan, with the usual
// payment retries.
//
// If not specified, uses the business-level default setting.
type UpdateSubscriptionPlanReqOnPaymentFailure string

const (
	UpdateSubscriptionPlanReqOnPaymentFailurePreventChange UpdateSubscriptionPlanReqOnPaymentFailure = "prevent_change"
	UpdateSubscriptionPlanReqOnPaymentFailureApplyChange   UpdateSubscriptionPlanReqOnPaymentFailure = "apply_change"
)

func (r UpdateSubscriptionPlanReqOnPaymentFailure) IsKnown() bool {
	switch r {
	case UpdateSubscriptionPlanReqOnPaymentFailurePreventChange, UpdateSubscriptionPlanReqOnPaymentFailureApplyChange:
		return true
	}
	return false
}

// The subscription status after a failed threshold payment. Both values use the
// current retries and dunning.
type UsageThresholdFailureAction string

const (
	UsageThresholdFailureActionHold     UsageThresholdFailureAction = "hold"
	UsageThresholdFailureActionContinue UsageThresholdFailureAction = "continue"
)

func (r UsageThresholdFailureAction) IsKnown() bool {
	switch r {
	case UsageThresholdFailureActionHold, UsageThresholdFailureActionContinue:
		return true
	}
	return false
}

type SubscriptionNewResponse struct {
	// Addons associated with this subscription
	Addons []AddonCartResponseItem `json:"addons" api:"required"`
	// Customer details associated with this subscription
	Customer CustomerLimitedDetails `json:"customer" api:"required"`
	// Additional metadata associated with the subscription
	Metadata Metadata `json:"metadata" api:"required"`
	// First payment id for the subscription
	PaymentID string `json:"payment_id" api:"required"`
	// False when the customer can start this subscription with no card. True for every
	// other subscription.
	PaymentMethodRequired bool `json:"payment_method_required" api:"required"`
	// Tax will be added to the amount and charged to the customer on each billing
	// cycle
	RecurringPreTaxAmount int64 `json:"recurring_pre_tax_amount" api:"required"`
	// Unique identifier for the subscription
	SubscriptionID string `json:"subscription_id" api:"required"`
	// Client secret used to load Dodo checkout SDK NOTE : Dodo checkout SDK will be
	// coming soon
	ClientSecret string `json:"client_secret" api:"nullable" format:"password"`
	// DEPRECATED: Use discount_ids instead. Returns the first discount's ID if
	// present.
	//
	// Deprecated: Use `discounts` instead.
	DiscountID string `json:"discount_id" api:"nullable"`
	// All stacked discount IDs applied, in order of application
	DiscountIDs []string `json:"discount_ids" api:"nullable"`
	// Expiry timestamp of the payment link
	ExpiresOn time.Time `json:"expires_on" api:"nullable" format:"date-time"`
	// One time products associated with the purchase of subscription
	OneTimeProductCart []SubscriptionNewResponseOneTimeProductCart `json:"one_time_product_cart" api:"nullable"`
	// URL to checkout page
	PaymentLink string `json:"payment_link" api:"nullable"`
	// Per-unit trial amount after discounts, in the price currency's minor units
	// (pre-quantity, pre-tax). Null for a free trial or no trial.
	TrialAmount int64                       `json:"trial_amount" api:"nullable"`
	JSON        subscriptionNewResponseJSON `json:"-"`
}

// subscriptionNewResponseJSON contains the JSON metadata for the struct
// [SubscriptionNewResponse]
type subscriptionNewResponseJSON struct {
	Addons                apijson.Field
	Customer              apijson.Field
	Metadata              apijson.Field
	PaymentID             apijson.Field
	PaymentMethodRequired apijson.Field
	RecurringPreTaxAmount apijson.Field
	SubscriptionID        apijson.Field
	ClientSecret          apijson.Field
	DiscountID            apijson.Field
	DiscountIDs           apijson.Field
	ExpiresOn             apijson.Field
	OneTimeProductCart    apijson.Field
	PaymentLink           apijson.Field
	TrialAmount           apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *SubscriptionNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionNewResponseJSON) RawJSON() string {
	return r.raw
}

type SubscriptionNewResponseOneTimeProductCart struct {
	ProductID string `json:"product_id" api:"required"`
	Quantity  int64  `json:"quantity" api:"required"`
	// The add-ons of this product line. Empty when the line has no add-ons.
	Addons []AddonCartResponseItem                       `json:"addons"`
	JSON   subscriptionNewResponseOneTimeProductCartJSON `json:"-"`
}

// subscriptionNewResponseOneTimeProductCartJSON contains the JSON metadata for the
// struct [SubscriptionNewResponseOneTimeProductCart]
type subscriptionNewResponseOneTimeProductCartJSON struct {
	ProductID   apijson.Field
	Quantity    apijson.Field
	Addons      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionNewResponseOneTimeProductCart) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionNewResponseOneTimeProductCartJSON) RawJSON() string {
	return r.raw
}

// Response struct representing subscription details
type SubscriptionListResponse struct {
	// Billing address details for payments
	Billing BillingAddress `json:"billing" api:"required"`
	// `invoice_led` when invoices bill the subscription. `normal` otherwise.
	BillingMode SubscriptionListResponseBillingMode `json:"billing_mode" api:"required"`
	// Indicates if the subscription will cancel at the next billing date
	CancelAtNextBillingDate bool `json:"cancel_at_next_billing_date" api:"required"`
	// Timestamp when the subscription was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Currency used for the subscription payments
	Currency Currency `json:"currency" api:"required"`
	// Customer details associated with the subscription
	Customer CustomerLimitedDetails `json:"customer" api:"required"`
	// All stacked discounts applied, in order of application
	Discounts []SubscriptionListResponseDiscount `json:"discounts" api:"required"`
	// Whether a payment method is on file. False while a card-optional subscription
	// waits for the customer to add one.
	HasPaymentMethod bool `json:"has_payment_method" api:"required"`
	// Additional custom data associated with the subscription
	Metadata Metadata `json:"metadata" api:"required"`
	// Timestamp of the next scheduled billing. Indicates the end of current billing
	// period
	NextBillingDate time.Time `json:"next_billing_date" api:"required" format:"date-time"`
	// Wether the subscription is on-demand or not
	OnDemand bool `json:"on_demand" api:"required"`
	// Indicates if the subscription will pause at the next billing date
	PauseAtNextBillingDate bool `json:"pause_at_next_billing_date" api:"required"`
	// Number of payment frequency intervals
	PaymentFrequencyCount int64 `json:"payment_frequency_count" api:"required"`
	// Time interval for payment frequency (e.g. month, year)
	PaymentFrequencyInterval TimeInterval `json:"payment_frequency_interval" api:"required"`
	// Timestamp of the last payment. Indicates the start of current billing period
	PreviousBillingDate time.Time `json:"previous_billing_date" api:"required" format:"date-time"`
	// Identifier of the product associated with this subscription
	ProductID string `json:"product_id" api:"required"`
	// Number of units/items included in the subscription
	Quantity int64 `json:"quantity" api:"required"`
	// Amount charged before tax for each recurring payment in the currency's smallest
	// unit (cents for USD, yen for JPY, fils for KWD)
	RecurringPreTaxAmount int64 `json:"recurring_pre_tax_amount" api:"required"`
	// Current status of the subscription
	Status SubscriptionStatus `json:"status" api:"required"`
	// Unique identifier for the subscription
	SubscriptionID string `json:"subscription_id" api:"required"`
	// Number of subscription period intervals
	SubscriptionPeriodCount int64 `json:"subscription_period_count" api:"required"`
	// Time interval for the subscription period (e.g. month, year)
	SubscriptionPeriodInterval TimeInterval `json:"subscription_period_interval" api:"required"`
	// Indicates if the recurring_pre_tax_amount is tax inclusive
	TaxInclusive bool `json:"tax_inclusive" api:"required"`
	// Number of days in the trial period (0 if no trial)
	TrialPeriodDays int64 `json:"trial_period_days" api:"required"`
	// The type of the trial. `none` when the subscription has no trial. An imported
	// subscription shows `none`.
	TrialType TrialType `json:"trial_type" api:"required"`
	// Cancelled timestamp if the subscription is cancelled
	CancelledAt time.Time `json:"cancelled_at" api:"nullable" format:"date-time"`
	// The caller that cancelled the subscription or scheduled its cancel. `null` when
	// no caller is known, for example when the system cancelled the subscription.
	CancelledBy SubscriptionCancelledBy `json:"cancelled_by" api:"nullable"`
	// How an invoice-led subscription collects each invoice. `null` for `normal`.
	CollectionMethod CollectionMethod `json:"collection_method" api:"nullable"`
	// Business / legal name associated with the tax id (B2B). When set this is used on
	// the invoice in place of the customer's personal name.
	CustomerBusinessName string `json:"customer_business_name" api:"nullable"`
	// DEPRECATED: Use discounts[].cycles_remaining instead.
	DiscountCyclesRemaining int64 `json:"discount_cycles_remaining" api:"nullable"`
	// DEPRECATED: Use discounts instead.
	DiscountID string `json:"discount_id" api:"nullable"`
	// Timestamp when the subscription was paused, if it currently is (or is `OnHold`
	// due to an unresolved pause settlement). `null` otherwise.
	PausedAt time.Time `json:"paused_at" api:"nullable" format:"date-time"`
	// Saved payment method id used for recurring charges
	PaymentMethodID string `json:"payment_method_id" api:"nullable"`
	// Days from the invoice date to the due date. `null` for `normal`.
	PaymentTermsDays int64 `json:"payment_terms_days" api:"nullable"`
	// Name of the product associated with this subscription
	ProductName string `json:"product_name" api:"nullable"`
	// The date of the automatic resume of a paused subscription, or of a scheduled
	// pause. `null` when the subscription has no resume date.
	ResumesAt time.Time `json:"resumes_at" api:"nullable" format:"date-time"`
	// Scheduled plan change details, if any
	ScheduledChange ScheduledPlanChange `json:"scheduled_change" api:"nullable"`
	// Tax identifier provided for this subscription (if applicable)
	TaxID string `json:"tax_id" api:"nullable"`
	// Per-unit trial amount after discounts, snapshotted at subscription creation
	// (price currency minor units, pre-quantity, pre-tax). Null for a free trial or no
	// trial.
	TrialAmount int64 `json:"trial_amount" api:"nullable"`
	// The time when the trial ends. While the trial runs, it is equal to
	// `next_billing_date`. After the trial, it is the start of the first paid billing
	// period, and it does not change. `null` when the subscription has no trial. A
	// trial runs when `status` is `active` and `trial_end` is after the current time.
	TrialEnd time.Time `json:"trial_end" api:"nullable" format:"date-time"`
	// The time when the trial started. This is the activation time of the
	// subscription. `null` when the subscription has no trial.
	TrialStart time.Time `json:"trial_start" api:"nullable" format:"date-time"`
	// When the unbilled usage reaches this amount, Dodo Payments charges the unbilled
	// usage at once. Represented in the lowest denomination of the subscription
	// currency. `null` when the subscription has no usage threshold.
	UsageThresholdAmount int64 `json:"usage_threshold_amount" api:"nullable"`
	// The subscription status after a failed threshold payment. `null` when the
	// subscription has no usage threshold.
	UsageThresholdFailureAction UsageThresholdFailureAction  `json:"usage_threshold_failure_action" api:"nullable"`
	JSON                        subscriptionListResponseJSON `json:"-"`
}

// subscriptionListResponseJSON contains the JSON metadata for the struct
// [SubscriptionListResponse]
type subscriptionListResponseJSON struct {
	Billing                     apijson.Field
	BillingMode                 apijson.Field
	CancelAtNextBillingDate     apijson.Field
	CreatedAt                   apijson.Field
	Currency                    apijson.Field
	Customer                    apijson.Field
	Discounts                   apijson.Field
	HasPaymentMethod            apijson.Field
	Metadata                    apijson.Field
	NextBillingDate             apijson.Field
	OnDemand                    apijson.Field
	PauseAtNextBillingDate      apijson.Field
	PaymentFrequencyCount       apijson.Field
	PaymentFrequencyInterval    apijson.Field
	PreviousBillingDate         apijson.Field
	ProductID                   apijson.Field
	Quantity                    apijson.Field
	RecurringPreTaxAmount       apijson.Field
	Status                      apijson.Field
	SubscriptionID              apijson.Field
	SubscriptionPeriodCount     apijson.Field
	SubscriptionPeriodInterval  apijson.Field
	TaxInclusive                apijson.Field
	TrialPeriodDays             apijson.Field
	TrialType                   apijson.Field
	CancelledAt                 apijson.Field
	CancelledBy                 apijson.Field
	CollectionMethod            apijson.Field
	CustomerBusinessName        apijson.Field
	DiscountCyclesRemaining     apijson.Field
	DiscountID                  apijson.Field
	PausedAt                    apijson.Field
	PaymentMethodID             apijson.Field
	PaymentTermsDays            apijson.Field
	ProductName                 apijson.Field
	ResumesAt                   apijson.Field
	ScheduledChange             apijson.Field
	TaxID                       apijson.Field
	TrialAmount                 apijson.Field
	TrialEnd                    apijson.Field
	TrialStart                  apijson.Field
	UsageThresholdAmount        apijson.Field
	UsageThresholdFailureAction apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *SubscriptionListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionListResponseJSON) RawJSON() string {
	return r.raw
}

// `invoice_led` when invoices bill the subscription. `normal` otherwise.
type SubscriptionListResponseBillingMode string

const (
	SubscriptionListResponseBillingModeNormal     SubscriptionListResponseBillingMode = "normal"
	SubscriptionListResponseBillingModeInvoiceLed SubscriptionListResponseBillingMode = "invoice_led"
)

func (r SubscriptionListResponseBillingMode) IsKnown() bool {
	switch r {
	case SubscriptionListResponseBillingModeNormal, SubscriptionListResponseBillingModeInvoiceLed:
		return true
	}
	return false
}

// Lightweight discount info for list endpoints. Array order represents position
// (no explicit position field).
type SubscriptionListResponseDiscount struct {
	// The unique discount ID
	DiscountID string `json:"discount_id" api:"required"`
	// Remaining billing cycles for this discount on this subscription
	DiscountCyclesRemaining int64                                `json:"discount_cycles_remaining" api:"nullable"`
	JSON                    subscriptionListResponseDiscountJSON `json:"-"`
}

// subscriptionListResponseDiscountJSON contains the JSON metadata for the struct
// [SubscriptionListResponseDiscount]
type subscriptionListResponseDiscountJSON struct {
	DiscountID              apijson.Field
	DiscountCyclesRemaining apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *SubscriptionListResponseDiscount) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionListResponseDiscountJSON) RawJSON() string {
	return r.raw
}

// Handles for a hosted checkout page that settles a plan change.
//
// The four fields repeat `UpdatePaymentMethodResponse` and a subset of
// `CreateSubscriptionResponse`. A shared type would rename the generated SDK types
// for all three routes, so each route keeps its own.
type SubscriptionChangePlanResponse struct {
	// Client secret for an embedded checkout.
	ClientSecret string `json:"client_secret" api:"nullable" format:"password"`
	// When the link stops working.
	ExpiresOn time.Time `json:"expires_on" api:"nullable" format:"date-time"`
	// The invoice that bills the plan change. Set only for an invoice-led
	// subscription.
	InvoiceID string `json:"invoice_id" api:"nullable"`
	// Id of the payment that settles the plan change.
	PaymentID string `json:"payment_id" api:"nullable"`
	// Checkout page URL. Give this to the customer.
	PaymentLink string `json:"payment_link" api:"nullable"`
	// The refund of a downgrade with `credit: refund`.
	RefundID string                             `json:"refund_id" api:"nullable"`
	JSON     subscriptionChangePlanResponseJSON `json:"-"`
}

// subscriptionChangePlanResponseJSON contains the JSON metadata for the struct
// [SubscriptionChangePlanResponse]
type subscriptionChangePlanResponseJSON struct {
	ClientSecret apijson.Field
	ExpiresOn    apijson.Field
	InvoiceID    apijson.Field
	PaymentID    apijson.Field
	PaymentLink  apijson.Field
	RefundID     apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *SubscriptionChangePlanResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionChangePlanResponseJSON) RawJSON() string {
	return r.raw
}

type SubscriptionChargeResponse struct {
	PaymentID string                         `json:"payment_id" api:"required"`
	JSON      subscriptionChargeResponseJSON `json:"-"`
}

// subscriptionChargeResponseJSON contains the JSON metadata for the struct
// [SubscriptionChargeResponse]
type subscriptionChargeResponseJSON struct {
	PaymentID   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionChargeResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionChargeResponseJSON) RawJSON() string {
	return r.raw
}

type SubscriptionPreviewChangePlanResponse struct {
	ImmediateCharge SubscriptionPreviewChangePlanResponseImmediateCharge `json:"immediate_charge" api:"required"`
	// Response struct representing subscription details
	NewPlan Subscription `json:"new_plan" api:"required"`
	// The renewals of the new plan, one item each time a code ends. Absent when the
	// add-on discounts are off.
	FuturePayments []FuturePayment                           `json:"future_payments" api:"nullable"`
	JSON           subscriptionPreviewChangePlanResponseJSON `json:"-"`
}

// subscriptionPreviewChangePlanResponseJSON contains the JSON metadata for the
// struct [SubscriptionPreviewChangePlanResponse]
type subscriptionPreviewChangePlanResponseJSON struct {
	ImmediateCharge apijson.Field
	NewPlan         apijson.Field
	FuturePayments  apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *SubscriptionPreviewChangePlanResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionPreviewChangePlanResponseJSON) RawJSON() string {
	return r.raw
}

type SubscriptionPreviewChangePlanResponseImmediateCharge struct {
	// When the plan change will be effective
	EffectiveAt time.Time                                                      `json:"effective_at" api:"required" format:"date-time"`
	LineItems   []SubscriptionPreviewChangePlanResponseImmediateChargeLineItem `json:"line_items" api:"required"`
	Summary     SubscriptionPreviewChangePlanResponseImmediateChargeSummary    `json:"summary" api:"required"`
	JSON        subscriptionPreviewChangePlanResponseImmediateChargeJSON       `json:"-"`
}

// subscriptionPreviewChangePlanResponseImmediateChargeJSON contains the JSON
// metadata for the struct [SubscriptionPreviewChangePlanResponseImmediateCharge]
type subscriptionPreviewChangePlanResponseImmediateChargeJSON struct {
	EffectiveAt apijson.Field
	LineItems   apijson.Field
	Summary     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionPreviewChangePlanResponseImmediateCharge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionPreviewChangePlanResponseImmediateChargeJSON) RawJSON() string {
	return r.raw
}

type SubscriptionPreviewChangePlanResponseImmediateChargeLineItem struct {
	ID              string                                                            `json:"id" api:"required"`
	Currency        Currency                                                          `json:"currency" api:"required"`
	TaxInclusive    bool                                                              `json:"tax_inclusive" api:"required"`
	Type            SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsType `json:"type" api:"required"`
	ChargeableUnits string                                                            `json:"chargeable_units"`
	Description     string                                                            `json:"description" api:"nullable"`
	FreeThreshold   int64                                                             `json:"free_threshold"`
	// The amount of the line in `currency` minor units, before `proration_factor`.
	// Like `unit_price`, it includes the tax when `tax_inclusive` is true. `tax` holds
	// the tax of the line. `unit_price` is rounded, so `unit_price` times `quantity`
	// can differ from this value.
	LineTotal int64  `json:"line_total" api:"nullable"`
	Name      string `json:"name" api:"nullable"`
	// The tiers that set the line price, in the addon currency. Absent for a flat
	// addon. `unit_price` of a graduated addon is an average.
	PriceBreakdown PriceBreakdown `json:"price_breakdown" api:"nullable"`
	PricePerUnit   string         `json:"price_per_unit"`
	// The pricing model of the addon line.
	PricingModel    AddonPricingModel `json:"pricing_model"`
	ProductID       string            `json:"product_id"`
	ProrationFactor float64           `json:"proration_factor"`
	Quantity        int64             `json:"quantity"`
	Subtotal        int64             `json:"subtotal"`
	Tax             int64             `json:"tax" api:"nullable"`
	// Represents the different categories of taxation applicable to various products
	// and services.
	TaxCategory   TaxCategory                                                      `json:"tax_category"`
	TaxRate       float64                                                          `json:"tax_rate" api:"nullable"`
	UnitPrice     int64                                                            `json:"unit_price"`
	UnitsConsumed string                                                           `json:"units_consumed"`
	JSON          subscriptionPreviewChangePlanResponseImmediateChargeLineItemJSON `json:"-"`
	union         SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsUnion
}

// subscriptionPreviewChangePlanResponseImmediateChargeLineItemJSON contains the
// JSON metadata for the struct
// [SubscriptionPreviewChangePlanResponseImmediateChargeLineItem]
type subscriptionPreviewChangePlanResponseImmediateChargeLineItemJSON struct {
	ID              apijson.Field
	Currency        apijson.Field
	TaxInclusive    apijson.Field
	Type            apijson.Field
	ChargeableUnits apijson.Field
	Description     apijson.Field
	FreeThreshold   apijson.Field
	LineTotal       apijson.Field
	Name            apijson.Field
	PriceBreakdown  apijson.Field
	PricePerUnit    apijson.Field
	PricingModel    apijson.Field
	ProductID       apijson.Field
	ProrationFactor apijson.Field
	Quantity        apijson.Field
	Subtotal        apijson.Field
	Tax             apijson.Field
	TaxCategory     apijson.Field
	TaxRate         apijson.Field
	UnitPrice       apijson.Field
	UnitsConsumed   apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r subscriptionPreviewChangePlanResponseImmediateChargeLineItemJSON) RawJSON() string {
	return r.raw
}

func (r *SubscriptionPreviewChangePlanResponseImmediateChargeLineItem) UnmarshalJSON(data []byte) (err error) {
	*r = SubscriptionPreviewChangePlanResponseImmediateChargeLineItem{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a
// [SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsUnion] interface
// which you can cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsSubscription],
// [SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsAddon],
// [SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsMeter].
func (r SubscriptionPreviewChangePlanResponseImmediateChargeLineItem) AsUnion() SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsUnion {
	return r.union
}

// Union satisfied by
// [SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsSubscription],
// [SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsAddon] or
// [SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsMeter].
type SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsUnion interface {
	implementsSubscriptionPreviewChangePlanResponseImmediateChargeLineItem()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsUnion)(nil)).Elem(),
		"type",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsSubscription{}),
			DiscriminatorValue: "subscription",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsAddon{}),
			DiscriminatorValue: "addon",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsMeter{}),
			DiscriminatorValue: "meter",
		},
	)
}

type SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsSubscription struct {
	ID              string                                                                        `json:"id" api:"required"`
	Currency        Currency                                                                      `json:"currency" api:"required"`
	ProductID       string                                                                        `json:"product_id" api:"required"`
	ProrationFactor float64                                                                       `json:"proration_factor" api:"required"`
	Quantity        int64                                                                         `json:"quantity" api:"required"`
	TaxInclusive    bool                                                                          `json:"tax_inclusive" api:"required"`
	Type            SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsSubscriptionType `json:"type" api:"required"`
	UnitPrice       int64                                                                         `json:"unit_price" api:"required"`
	Description     string                                                                        `json:"description" api:"nullable"`
	Name            string                                                                        `json:"name" api:"nullable"`
	Tax             int64                                                                         `json:"tax" api:"nullable"`
	TaxRate         float64                                                                       `json:"tax_rate" api:"nullable"`
	JSON            subscriptionPreviewChangePlanResponseImmediateChargeLineItemsSubscriptionJSON `json:"-"`
}

// subscriptionPreviewChangePlanResponseImmediateChargeLineItemsSubscriptionJSON
// contains the JSON metadata for the struct
// [SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsSubscription]
type subscriptionPreviewChangePlanResponseImmediateChargeLineItemsSubscriptionJSON struct {
	ID              apijson.Field
	Currency        apijson.Field
	ProductID       apijson.Field
	ProrationFactor apijson.Field
	Quantity        apijson.Field
	TaxInclusive    apijson.Field
	Type            apijson.Field
	UnitPrice       apijson.Field
	Description     apijson.Field
	Name            apijson.Field
	Tax             apijson.Field
	TaxRate         apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsSubscription) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionPreviewChangePlanResponseImmediateChargeLineItemsSubscriptionJSON) RawJSON() string {
	return r.raw
}

func (r SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsSubscription) implementsSubscriptionPreviewChangePlanResponseImmediateChargeLineItem() {
}

type SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsSubscriptionType string

const (
	SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsSubscriptionTypeSubscription SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsSubscriptionType = "subscription"
)

func (r SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsSubscriptionType) IsKnown() bool {
	switch r {
	case SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsSubscriptionTypeSubscription:
		return true
	}
	return false
}

type SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsAddon struct {
	ID       string   `json:"id" api:"required"`
	Currency Currency `json:"currency" api:"required"`
	Name     string   `json:"name" api:"required"`
	// The pricing model of the addon line.
	PricingModel    AddonPricingModel `json:"pricing_model" api:"required"`
	ProrationFactor float64           `json:"proration_factor" api:"required"`
	Quantity        int64             `json:"quantity" api:"required"`
	// Represents the different categories of taxation applicable to various products
	// and services.
	TaxCategory  TaxCategory                                                            `json:"tax_category" api:"required"`
	TaxInclusive bool                                                                   `json:"tax_inclusive" api:"required"`
	TaxRate      float64                                                                `json:"tax_rate" api:"required"`
	Type         SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsAddonType `json:"type" api:"required"`
	UnitPrice    int64                                                                  `json:"unit_price" api:"required"`
	Description  string                                                                 `json:"description" api:"nullable"`
	// The amount of the line in `currency` minor units, before `proration_factor`.
	// Like `unit_price`, it includes the tax when `tax_inclusive` is true. `tax` holds
	// the tax of the line. `unit_price` is rounded, so `unit_price` times `quantity`
	// can differ from this value.
	LineTotal int64 `json:"line_total" api:"nullable"`
	// The tiers that set the line price, in the addon currency. Absent for a flat
	// addon. `unit_price` of a graduated addon is an average.
	PriceBreakdown PriceBreakdown                                                         `json:"price_breakdown" api:"nullable"`
	Tax            int64                                                                  `json:"tax" api:"nullable"`
	JSON           subscriptionPreviewChangePlanResponseImmediateChargeLineItemsAddonJSON `json:"-"`
}

// subscriptionPreviewChangePlanResponseImmediateChargeLineItemsAddonJSON contains
// the JSON metadata for the struct
// [SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsAddon]
type subscriptionPreviewChangePlanResponseImmediateChargeLineItemsAddonJSON struct {
	ID              apijson.Field
	Currency        apijson.Field
	Name            apijson.Field
	PricingModel    apijson.Field
	ProrationFactor apijson.Field
	Quantity        apijson.Field
	TaxCategory     apijson.Field
	TaxInclusive    apijson.Field
	TaxRate         apijson.Field
	Type            apijson.Field
	UnitPrice       apijson.Field
	Description     apijson.Field
	LineTotal       apijson.Field
	PriceBreakdown  apijson.Field
	Tax             apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsAddon) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionPreviewChangePlanResponseImmediateChargeLineItemsAddonJSON) RawJSON() string {
	return r.raw
}

func (r SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsAddon) implementsSubscriptionPreviewChangePlanResponseImmediateChargeLineItem() {
}

type SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsAddonType string

const (
	SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsAddonTypeAddon SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsAddonType = "addon"
)

func (r SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsAddonType) IsKnown() bool {
	switch r {
	case SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsAddonTypeAddon:
		return true
	}
	return false
}

type SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsMeter struct {
	ID              string                                                                 `json:"id" api:"required"`
	ChargeableUnits string                                                                 `json:"chargeable_units" api:"required"`
	Currency        Currency                                                               `json:"currency" api:"required"`
	FreeThreshold   int64                                                                  `json:"free_threshold" api:"required"`
	Name            string                                                                 `json:"name" api:"required"`
	PricePerUnit    string                                                                 `json:"price_per_unit" api:"required"`
	Subtotal        int64                                                                  `json:"subtotal" api:"required"`
	TaxInclusive    bool                                                                   `json:"tax_inclusive" api:"required"`
	TaxRate         float64                                                                `json:"tax_rate" api:"required"`
	Type            SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsMeterType `json:"type" api:"required"`
	UnitsConsumed   string                                                                 `json:"units_consumed" api:"required"`
	Description     string                                                                 `json:"description" api:"nullable"`
	Tax             int64                                                                  `json:"tax" api:"nullable"`
	JSON            subscriptionPreviewChangePlanResponseImmediateChargeLineItemsMeterJSON `json:"-"`
}

// subscriptionPreviewChangePlanResponseImmediateChargeLineItemsMeterJSON contains
// the JSON metadata for the struct
// [SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsMeter]
type subscriptionPreviewChangePlanResponseImmediateChargeLineItemsMeterJSON struct {
	ID              apijson.Field
	ChargeableUnits apijson.Field
	Currency        apijson.Field
	FreeThreshold   apijson.Field
	Name            apijson.Field
	PricePerUnit    apijson.Field
	Subtotal        apijson.Field
	TaxInclusive    apijson.Field
	TaxRate         apijson.Field
	Type            apijson.Field
	UnitsConsumed   apijson.Field
	Description     apijson.Field
	Tax             apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsMeter) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionPreviewChangePlanResponseImmediateChargeLineItemsMeterJSON) RawJSON() string {
	return r.raw
}

func (r SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsMeter) implementsSubscriptionPreviewChangePlanResponseImmediateChargeLineItem() {
}

type SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsMeterType string

const (
	SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsMeterTypeMeter SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsMeterType = "meter"
)

func (r SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsMeterType) IsKnown() bool {
	switch r {
	case SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsMeterTypeMeter:
		return true
	}
	return false
}

type SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsType string

const (
	SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsTypeSubscription SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsType = "subscription"
	SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsTypeAddon        SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsType = "addon"
	SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsTypeMeter        SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsType = "meter"
)

func (r SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsType) IsKnown() bool {
	switch r {
	case SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsTypeSubscription, SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsTypeAddon, SubscriptionPreviewChangePlanResponseImmediateChargeLineItemsTypeMeter:
		return true
	}
	return false
}

type SubscriptionPreviewChangePlanResponseImmediateChargeSummary struct {
	Currency Currency `json:"currency" api:"required"`
	// Net credit movement in the smallest unit of `customer_credits_currency` (e.g.
	// cents). Read `customer_credits_currency` for the currency. It can differ from
	// `currency`. **Negative** – credits were deducted from the customer's balance to
	// offset the charge (typical on upgrades). **Positive** – credits were added to
	// the customer's balance, either from a downgrade proration refund or from
	// topping-up the wallet to meet a gateway minimum-charge threshold. **Zero** – no
	// credit movement occurred.
	CustomerCredits int64 `json:"customer_credits" api:"required"`
	// This field gives the currency of `customer_credits`. The credit wallet uses the
	// subscription currency.
	CustomerCreditsCurrency Currency                                                        `json:"customer_credits_currency" api:"required"`
	SettlementAmount        int64                                                           `json:"settlement_amount" api:"required"`
	SettlementCurrency      Currency                                                        `json:"settlement_currency" api:"required"`
	TotalAmount             int64                                                           `json:"total_amount" api:"required"`
	SettlementTax           int64                                                           `json:"settlement_tax" api:"nullable"`
	Tax                     int64                                                           `json:"tax" api:"nullable"`
	JSON                    subscriptionPreviewChangePlanResponseImmediateChargeSummaryJSON `json:"-"`
}

// subscriptionPreviewChangePlanResponseImmediateChargeSummaryJSON contains the
// JSON metadata for the struct
// [SubscriptionPreviewChangePlanResponseImmediateChargeSummary]
type subscriptionPreviewChangePlanResponseImmediateChargeSummaryJSON struct {
	Currency                apijson.Field
	CustomerCredits         apijson.Field
	CustomerCreditsCurrency apijson.Field
	SettlementAmount        apijson.Field
	SettlementCurrency      apijson.Field
	TotalAmount             apijson.Field
	SettlementTax           apijson.Field
	Tax                     apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *SubscriptionPreviewChangePlanResponseImmediateChargeSummary) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionPreviewChangePlanResponseImmediateChargeSummaryJSON) RawJSON() string {
	return r.raw
}

// Credit usage status for all entitlements linked to a subscription
type SubscriptionGetCreditUsageResponse struct {
	Items          []SubscriptionGetCreditUsageResponseItem `json:"items" api:"required"`
	SubscriptionID string                                   `json:"subscription_id" api:"required"`
	JSON           subscriptionGetCreditUsageResponseJSON   `json:"-"`
}

// subscriptionGetCreditUsageResponseJSON contains the JSON metadata for the struct
// [SubscriptionGetCreditUsageResponse]
type subscriptionGetCreditUsageResponseJSON struct {
	Items          apijson.Field
	SubscriptionID apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *SubscriptionGetCreditUsageResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionGetCreditUsageResponseJSON) RawJSON() string {
	return r.raw
}

// Per-entitlement credit usage status for a subscription
type SubscriptionGetCreditUsageResponseItem struct {
	// Customer's current credit balance for this entitlement (customer-wide)
	Balance               string `json:"balance" api:"required"`
	CreditEntitlementID   string `json:"credit_entitlement_id" api:"required"`
	CreditEntitlementName string `json:"credit_entitlement_name" api:"required"`
	// True if overage has reached or exceeded the limit. When true, further deductions
	// that would increase overage will fail.
	LimitReached bool `json:"limit_reached" api:"required"`
	// Current overage amount accrued (customer-wide)
	Overage string `json:"overage" api:"required"`
	// Whether overage is enabled for this entitlement on this subscription
	OverageEnabled bool `json:"overage_enabled" api:"required"`
	// Unit label for the credit entitlement (e.g. "API Calls", "Tokens")
	Unit string `json:"unit" api:"required"`
	// Maximum allowed overage before deductions are blocked. None means unlimited
	// overage (when overage_enabled is true).
	OverageLimit string `json:"overage_limit" api:"nullable"`
	// How much more overage can accumulate before being blocked. None if overage is
	// not enabled or there is no limit (unlimited). A value of 0 means the next
	// deduction that increases overage will be blocked.
	RemainingHeadroom string                                     `json:"remaining_headroom" api:"nullable"`
	JSON              subscriptionGetCreditUsageResponseItemJSON `json:"-"`
}

// subscriptionGetCreditUsageResponseItemJSON contains the JSON metadata for the
// struct [SubscriptionGetCreditUsageResponseItem]
type subscriptionGetCreditUsageResponseItemJSON struct {
	Balance               apijson.Field
	CreditEntitlementID   apijson.Field
	CreditEntitlementName apijson.Field
	LimitReached          apijson.Field
	Overage               apijson.Field
	OverageEnabled        apijson.Field
	Unit                  apijson.Field
	OverageLimit          apijson.Field
	RemainingHeadroom     apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *SubscriptionGetCreditUsageResponseItem) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionGetCreditUsageResponseItemJSON) RawJSON() string {
	return r.raw
}

type SubscriptionGetUsageHistoryResponse struct {
	// End date of the billing period
	EndDate time.Time `json:"end_date" api:"required" format:"date-time"`
	// List of meters and their usage for this billing period
	Meters []SubscriptionGetUsageHistoryResponseMeter `json:"meters" api:"required"`
	// Start date of the billing period
	StartDate time.Time                               `json:"start_date" api:"required" format:"date-time"`
	JSON      subscriptionGetUsageHistoryResponseJSON `json:"-"`
}

// subscriptionGetUsageHistoryResponseJSON contains the JSON metadata for the
// struct [SubscriptionGetUsageHistoryResponse]
type subscriptionGetUsageHistoryResponseJSON struct {
	EndDate     apijson.Field
	Meters      apijson.Field
	StartDate   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionGetUsageHistoryResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionGetUsageHistoryResponseJSON) RawJSON() string {
	return r.raw
}

type SubscriptionGetUsageHistoryResponseMeter struct {
	// Meter identifier
	ID string `json:"id" api:"required"`
	// Chargeable units (after free threshold) as string for precision
	ChargeableUnits string `json:"chargeable_units" api:"required"`
	// Total units consumed as string for precision
	ConsumedUnits string `json:"consumed_units" api:"required"`
	// Currency for the price per unit
	Currency Currency `json:"currency" api:"required"`
	// Free threshold units for this meter
	FreeThreshold int64 `json:"free_threshold" api:"required"`
	// Meter name
	Name string `json:"name" api:"required"`
	// Price per unit in string format for precision
	PricePerUnit string `json:"price_per_unit" api:"required"`
	// Total price charged for this meter in the currency's smallest unit (cents for
	// USD, yen for JPY, fils for KWD)
	TotalPrice int64                                        `json:"total_price" api:"required"`
	JSON       subscriptionGetUsageHistoryResponseMeterJSON `json:"-"`
}

// subscriptionGetUsageHistoryResponseMeterJSON contains the JSON metadata for the
// struct [SubscriptionGetUsageHistoryResponseMeter]
type subscriptionGetUsageHistoryResponseMeterJSON struct {
	ID              apijson.Field
	ChargeableUnits apijson.Field
	ConsumedUnits   apijson.Field
	Currency        apijson.Field
	FreeThreshold   apijson.Field
	Name            apijson.Field
	PricePerUnit    apijson.Field
	TotalPrice      apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *SubscriptionGetUsageHistoryResponseMeter) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionGetUsageHistoryResponseMeterJSON) RawJSON() string {
	return r.raw
}

type SubscriptionStartTrialResponse struct {
	// The first invoice. It covers the trial.
	InvoiceID      string `json:"invoice_id" api:"required"`
	SubscriptionID string `json:"subscription_id" api:"required"`
	// The first invoice after the trial bills at this time.
	TrialEndsAt time.Time                          `json:"trial_ends_at" api:"required" format:"date-time"`
	JSON        subscriptionStartTrialResponseJSON `json:"-"`
}

// subscriptionStartTrialResponseJSON contains the JSON metadata for the struct
// [SubscriptionStartTrialResponse]
type subscriptionStartTrialResponseJSON struct {
	InvoiceID      apijson.Field
	SubscriptionID apijson.Field
	TrialEndsAt    apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *SubscriptionStartTrialResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionStartTrialResponseJSON) RawJSON() string {
	return r.raw
}

type SubscriptionUpdatePaymentMethodResponse struct {
	ClientSecret string                                      `json:"client_secret" api:"nullable" format:"password"`
	ExpiresOn    time.Time                                   `json:"expires_on" api:"nullable" format:"date-time"`
	PaymentID    string                                      `json:"payment_id" api:"nullable"`
	PaymentLink  string                                      `json:"payment_link" api:"nullable"`
	JSON         subscriptionUpdatePaymentMethodResponseJSON `json:"-"`
}

// subscriptionUpdatePaymentMethodResponseJSON contains the JSON metadata for the
// struct [SubscriptionUpdatePaymentMethodResponse]
type subscriptionUpdatePaymentMethodResponseJSON struct {
	ClientSecret apijson.Field
	ExpiresOn    apijson.Field
	PaymentID    apijson.Field
	PaymentLink  apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *SubscriptionUpdatePaymentMethodResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionUpdatePaymentMethodResponseJSON) RawJSON() string {
	return r.raw
}

type SubscriptionNewParams struct {
	// Billing address information for the subscription
	Billing param.Field[BillingAddressParam] `json:"billing" api:"required"`
	// Customer details for the subscription
	Customer param.Field[CustomerRequestUnionParam] `json:"customer" api:"required"`
	// Unique identifier of the product to subscribe to
	ProductID param.Field[string] `json:"product_id" api:"required"`
	// Number of units to subscribe for. Must be at least 1.
	Quantity param.Field[int64] `json:"quantity" api:"required"`
	// Attach addons to this subscription
	Addons param.Field[[]AttachAddonParam] `json:"addons"`
	// List of payment methods allowed during checkout.
	//
	// Customers will **never** see payment methods that are **not** in this list.
	// However, adding a method here **does not guarantee** customers will see it.
	// Availability still depends on other factors (e.g., customer location, merchant
	// settings).
	AllowedPaymentMethodTypes param.Field[[]PaymentMethodTypes] `json:"allowed_payment_method_types"`
	// Fix the currency in which the end customer is billed. If Dodo Payments cannot
	// support that currency for this transaction, it will not proceed
	BillingCurrency param.Field[Currency] `json:"billing_currency"`
	// Optional business / legal name associated with the tax id. When provided
	// together with a valid tax id for a B2B purchase, this name is rendered on the
	// invoice instead of the customer's personal name.
	CustomerBusinessName param.Field[string] `json:"customer_business_name"`
	// DEPRECATED: Use discount_codes instead. Cannot be used together with
	// discount_codes.
	DiscountCode param.Field[string] `json:"discount_code"`
	// Stacked discount codes to apply, in order of application. Max 20. Cannot be used
	// together with discount_code.
	DiscountCodes param.Field[[]string] `json:"discount_codes"`
	// Override merchant default 3DS behaviour for this subscription
	Force3DS param.Field[bool] `json:"force_3ds"`
	// Override the merchant-level mandate floor (in INR paise) for INR e-mandates on
	// Indian-card recurring payments. The mandate amount sent to the processor is
	// `max(this_floor, actual_billing_amount)`, so this is effectively the
	// customer-facing authorization ceiling whenever billing is lower. When unset, the
	// merchant setting applies; when that's also unset, the system default of ₹15,000
	// applies.
	MandateMinAmountInrPaise param.Field[int64] `json:"mandate_min_amount_inr_paise"`
	// Additional metadata for the subscription Defaults to empty if not specified
	Metadata param.Field[MetadataParam]             `json:"metadata"`
	OnDemand param.Field[OnDemandSubscriptionParam] `json:"on_demand"`
	// List of one time products that will be bundled with the first payment for this
	// subscription
	OneTimeProductCart param.Field[[]OneTimeProductCartItemParam] `json:"one_time_product_cart"`
	// If true, generates a payment link. Defaults to false if not specified.
	PaymentLink param.Field[bool] `json:"payment_link"`
	// Optional payment method ID to use for this subscription. If provided,
	// customer_id must also be provided (via AttachExistingCustomer). The payment
	// method will be validated for eligibility with the subscription's currency.
	PaymentMethodID param.Field[string] `json:"payment_method_id"`
	// If true, redirects the customer immediately after payment completion False by
	// default
	RedirectImmediately param.Field[bool] `json:"redirect_immediately"`
	// If true, the customer's phone number is required to create this subscription.
	// Typically set alongside `payment_link=true` so merchants can enforce phone
	// collection on the hosted payment page. Defaults to false.
	RequirePhoneNumber param.Field[bool] `json:"require_phone_number"`
	// Optional URL to redirect after successful subscription creation
	ReturnURL param.Field[string] `json:"return_url"`
	// If true, returns a shortened payment link. Defaults to false if not specified.
	ShortLink param.Field[bool] `json:"short_link"`
	// Display saved payment methods of a returning customer False by default
	ShowSavedPaymentMethods param.Field[bool] `json:"show_saved_payment_methods"`
	// Tax ID in case the payment is B2B. If tax id validation fails the payment
	// creation will fail
	TaxID param.Field[string] `json:"tax_id"`
	// Optional trial period in days If specified, this value overrides the trial
	// period set in the product's price Must be between 0 and 10000 days
	TrialPeriodDays param.Field[int64] `json:"trial_period_days"`
}

func (r SubscriptionNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type SubscriptionGetParams struct {
	// Shows the translated name, description and unit of the catalog entities in this
	// locale. The value must be a code from `GET /locales`, for example `fr`. A field
	// with no translation, an unknown code, or no code shows the base text.
	//
	// Do not send a text from a localized response back in a create or update request.
	// The base text then changes to the translated text.
	Locale param.Field[string] `query:"locale"`
}

// URLQuery serializes [SubscriptionGetParams]'s query parameters as `url.Values`.
func (r SubscriptionGetParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type SubscriptionUpdateParams struct {
	Billing param.Field[BillingAddressParam] `json:"billing"`
	// When set, the subscription will remain active until the end of billing period
	//
	// An on-demand subscription has no next billing date. For it, `true` fails with
	// 400, unless the same request sends `disable_on_demand`. `false` removes a
	// scheduled cancel. To cancel an on-demand subscription now, send
	// `status: cancelled`.
	CancelAtNextBillingDate param.Field[bool]                                 `json:"cancel_at_next_billing_date"`
	CancelReason            param.Field[SubscriptionUpdateParamsCancelReason] `json:"cancel_reason"`
	// Free-text cancellation comment (only valid when cancelling or scheduling
	// cancellation).
	CancellationComment param.Field[string] `json:"cancellation_comment"`
	// Customer-supplied churn reason (only valid when cancelling or scheduling
	// cancellation).
	CancellationFeedback param.Field[CancellationFeedback] `json:"cancellation_feedback"`
	// Update credit entitlement cart settings
	CreditEntitlementCart param.Field[[]SubscriptionUpdateParamsCreditEntitlementCart] `json:"credit_entitlement_cart"`
	// Optional business / legal name associated with the tax id. When provided
	// together with a valid tax id for a B2B subscription, this name is rendered on
	// the invoice instead of the customer's personal name. Send `null` to explicitly
	// clear the business name.
	CustomerBusinessName param.Field[string]                                  `json:"customer_business_name"`
	CustomerName         param.Field[string]                                  `json:"customer_name"`
	DisableOnDemand      param.Field[SubscriptionUpdateParamsDisableOnDemand] `json:"disable_on_demand"`
	// Arbitrary key-value metadata. Values can be string, integer, number, or boolean.
	Metadata        param.Field[MetadataParam] `json:"metadata"`
	NextBillingDate param.Field[time.Time]     `json:"next_billing_date" format:"date-time"`
	// Removed. Use `status: paused` to pause and `status: active` to resume. This
	// field always fails with 422, so a caller still on it gets a loud error instead
	// of a silent no-op.
	Pause param.Field[bool] `json:"pause"`
	// `true` pauses the subscription at `next_billing_date`, the end of the paid
	// period. `false` removes the scheduled pause and its resume date. Send it alone,
	// or with `resumes_at`.
	PauseAtNextBillingDate param.Field[bool] `json:"pause_at_next_billing_date"`
	// The date of the automatic resume. On the resume date, the subscription becomes
	// `active` again and starts a new period. `null` removes the date. No field keeps
	// the current value.
	//
	// Send it with `pause_at_next_billing_date: true`, with `status: paused`, or alone
	// for a subscription that is paused or has a scheduled pause.
	ResumesAt param.Field[time.Time] `json:"resumes_at" format:"date-time"`
	// Set to `cancelled` to cancel the subscription. See `cancel_reason`,
	// `cancellation_feedback`, `cancellation_comment`, and
	// `cancel_at_next_billing_date` for cancellation options.
	//
	// Set to `paused` to pause an active subscription. Set to `active` to resume a
	// `paused` subscription. `active` also resumes an `on_hold` subscription that has
	// an unpaid pause invoice. This voids that invoice.
	//
	// Send `paused` or `active` alone. A request that combines either with any other
	// field fails with 422. `cancelled` is not exclusive this way — see
	// `cancel_reason` and friends below.
	Status param.Field[SubscriptionStatus] `json:"status"`
	// New number of `subscription_period_interval` units the subscription entitlement
	// should span. Used together with `subscription_period_interval` to extend the
	// subscription period. The resulting period must not be shorter than the current
	// one (this endpoint only extends).
	SubscriptionPeriodCount param.Field[int64] `json:"subscription_period_count"`
	// New interval unit for the subscription period. When changing the period, this
	// may be supplied alongside `subscription_period_count`; if omitted the existing
	// interval is retained.
	SubscriptionPeriodInterval param.Field[TimeInterval] `json:"subscription_period_interval"`
	TaxID                      param.Field[string]       `json:"tax_id"`
	// When the unbilled usage reaches this amount, Dodo Payments charges the unbilled
	// usage at once. Represented in the lowest denomination of the subscription
	// currency. `null` removes the usage threshold. No field keeps the current value.
	UsageThresholdAmount param.Field[int64] `json:"usage_threshold_amount"`
	// The subscription status after a failed threshold payment. The subscription must
	// have a usage threshold. No field keeps the current value.
	UsageThresholdFailureAction param.Field[UsageThresholdFailureAction] `json:"usage_threshold_failure_action"`
}

func (r SubscriptionUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type SubscriptionUpdateParamsCancelReason string

const (
	SubscriptionUpdateParamsCancelReasonCancelledByCustomer                   SubscriptionUpdateParamsCancelReason = "cancelled_by_customer"
	SubscriptionUpdateParamsCancelReasonCancelledByMerchant                   SubscriptionUpdateParamsCancelReason = "cancelled_by_merchant"
	SubscriptionUpdateParamsCancelReasonCancelledByMerchantSendDunning        SubscriptionUpdateParamsCancelReason = "cancelled_by_merchant_send_dunning"
	SubscriptionUpdateParamsCancelReasonCancelledByMerchantGracePeriodExpired SubscriptionUpdateParamsCancelReason = "cancelled_by_merchant_grace_period_expired"
	SubscriptionUpdateParamsCancelReasonDodoTeam                              SubscriptionUpdateParamsCancelReason = "dodo_team"
)

func (r SubscriptionUpdateParamsCancelReason) IsKnown() bool {
	switch r {
	case SubscriptionUpdateParamsCancelReasonCancelledByCustomer, SubscriptionUpdateParamsCancelReasonCancelledByMerchant, SubscriptionUpdateParamsCancelReasonCancelledByMerchantSendDunning, SubscriptionUpdateParamsCancelReasonCancelledByMerchantGracePeriodExpired, SubscriptionUpdateParamsCancelReasonDodoTeam:
		return true
	}
	return false
}

type SubscriptionUpdateParamsCreditEntitlementCart struct {
	CreditEntitlementID param.Field[string] `json:"credit_entitlement_id" api:"required"`
	// Auto top-up settings of this credit entitlement on the subscription. The object
	// replaces all 4 settings.
	AutoTopUp     param.Field[AutoTopUpRequestParam] `json:"auto_top_up"`
	CreditsAmount param.Field[string]                `json:"credits_amount"`
	// The number of days until the credits of each new grant expire. On a row with
	// `expires_at_renewal`, the credits also expire at the next renewal or plan
	// change. The earlier time applies.
	ExpiresAfterDays           param.Field[int64]  `json:"expires_after_days"`
	LowBalanceThresholdPercent param.Field[int64]  `json:"low_balance_threshold_percent"`
	MaxRolloverCount           param.Field[int64]  `json:"max_rollover_count"`
	OverageEnabled             param.Field[bool]   `json:"overage_enabled"`
	OverageLimit               param.Field[string] `json:"overage_limit"`
	RolloverEnabled            param.Field[bool]   `json:"rollover_enabled"`
	RolloverPercentage         param.Field[int64]  `json:"rollover_percentage"`
	RolloverTimeframeCount     param.Field[int64]  `json:"rollover_timeframe_count"`
	// Unit of a duration count (e.g. license-key validity period).
	RolloverTimeframeInterval param.Field[TimeInterval] `json:"rollover_timeframe_interval"`
}

func (r SubscriptionUpdateParamsCreditEntitlementCart) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type SubscriptionUpdateParamsDisableOnDemand struct {
	NextBillingDate param.Field[time.Time] `json:"next_billing_date" api:"required" format:"date-time"`
}

func (r SubscriptionUpdateParamsDisableOnDemand) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type SubscriptionListParams struct {
	// Filter by the billing country. Each subscription in the list has one of these
	// countries.
	BillingCountry param.Field[[]SubscriptionListParamsBillingCountry] `query:"billing_country"`
	// filter by Brand id
	BrandID param.Field[string] `query:"brand_id"`
	// Filter by cancel_at_next_billing_date (subscriptions scheduled for cancellation)
	CancelAtNextBillingDate param.Field[bool] `query:"cancel_at_next_billing_date"`
	// Get events after this created time
	CreatedAtGte param.Field[time.Time] `query:"created_at_gte" format:"date-time"`
	// Get events created before this time
	CreatedAtLte param.Field[time.Time] `query:"created_at_lte" format:"date-time"`
	// Filter by currency
	Currency param.Field[SubscriptionListParamsCurrency] `query:"currency"`
	// Filter by customer id
	CustomerID param.Field[string] `query:"customer_id"`
	// Filter by the trial. `true` gives the subscriptions with a trial that runs now:
	// `status` is `active` and `trial_end` is after the current time. `false` gives
	// all other subscriptions. For a business with a very large number of
	// subscriptions, `false` can use all of the time of a list query. Then add a
	// filter, for example `created_at_gte`.
	InTrial param.Field[bool] `query:"in_trial"`
	// Shows the translated name, description and unit of the catalog entities in this
	// locale. The value must be a code from `GET /locales`, for example `fr`. A field
	// with no translation, an unknown code, or no code shows the base text.
	//
	// Do not send a text from a localized response back in a create or update request.
	// The base text then changes to the translated text.
	Locale param.Field[string] `query:"locale"`
	// Get the subscriptions with a next billing date at or after this time
	NextBillingDateGte param.Field[time.Time] `query:"next_billing_date_gte" format:"date-time"`
	// Get the subscriptions with a next billing date at or before this time
	NextBillingDateLte param.Field[time.Time] `query:"next_billing_date_lte" format:"date-time"`
	// Page number default is 0
	PageNumber param.Field[int64] `query:"page_number"`
	// Page size default is 10 max is 100
	PageSize param.Field[int64] `query:"page_size"`
	// Filter by the payment interval, for example `Month` or `Year`. Each subscription
	// in the list has one of these intervals.
	PaymentFrequencyInterval param.Field[[]SubscriptionListParamsPaymentFrequencyInterval] `query:"payment_frequency_interval"`
	// Filter by product id
	ProductID param.Field[string] `query:"product_id"`
	// Find the subscriptions that contain this text in the subscription id, the
	// metadata, or the id, name or email of the customer. The text has 3 to 100
	// characters.
	Q param.Field[string] `query:"q"`
	// Get the subscriptions with a `recurring_pre_tax_amount` that is equal to or more
	// than this value, in the smallest unit of the subscription currency.
	RecurringPreTaxAmountGte param.Field[int64] `query:"recurring_pre_tax_amount_gte"`
	// Get the subscriptions with a `recurring_pre_tax_amount` that is equal to or less
	// than this value, in the smallest unit of the subscription currency.
	RecurringPreTaxAmountLte param.Field[int64] `query:"recurring_pre_tax_amount_lte"`
	// The field that sets the order of the list. The default is `created_at`. `amount`
	// compares `recurring_pre_tax_amount`, and it needs a `currency` filter.
	// Subscriptions with the same value are in `created_at` order, then in
	// `subscription_id` order. These orders also follow `sort_order`.
	SortBy param.Field[SubscriptionListParamsSortBy] `query:"sort_by"`
	// The direction of the sort. The default is `desc`.
	SortOrder param.Field[SubscriptionListParamsSortOrder] `query:"sort_order"`
	// Filter by status
	Status param.Field[SubscriptionListParamsStatus] `query:"status"`
	// Filter by more than one status. Each subscription in the list has one of these
	// statuses. With `status`, each subscription must also have that status.
	Statuses param.Field[[]SubscriptionStatus] `query:"statuses"`
}

// URLQuery serializes [SubscriptionListParams]'s query parameters as `url.Values`.
func (r SubscriptionListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// ISO country code alpha2 variant
type SubscriptionListParamsBillingCountry string

const (
	SubscriptionListParamsBillingCountryAf SubscriptionListParamsBillingCountry = "AF"
	SubscriptionListParamsBillingCountryAx SubscriptionListParamsBillingCountry = "AX"
	SubscriptionListParamsBillingCountryAl SubscriptionListParamsBillingCountry = "AL"
	SubscriptionListParamsBillingCountryDz SubscriptionListParamsBillingCountry = "DZ"
	SubscriptionListParamsBillingCountryAs SubscriptionListParamsBillingCountry = "AS"
	SubscriptionListParamsBillingCountryAd SubscriptionListParamsBillingCountry = "AD"
	SubscriptionListParamsBillingCountryAo SubscriptionListParamsBillingCountry = "AO"
	SubscriptionListParamsBillingCountryAI SubscriptionListParamsBillingCountry = "AI"
	SubscriptionListParamsBillingCountryAq SubscriptionListParamsBillingCountry = "AQ"
	SubscriptionListParamsBillingCountryAg SubscriptionListParamsBillingCountry = "AG"
	SubscriptionListParamsBillingCountryAr SubscriptionListParamsBillingCountry = "AR"
	SubscriptionListParamsBillingCountryAm SubscriptionListParamsBillingCountry = "AM"
	SubscriptionListParamsBillingCountryAw SubscriptionListParamsBillingCountry = "AW"
	SubscriptionListParamsBillingCountryAu SubscriptionListParamsBillingCountry = "AU"
	SubscriptionListParamsBillingCountryAt SubscriptionListParamsBillingCountry = "AT"
	SubscriptionListParamsBillingCountryAz SubscriptionListParamsBillingCountry = "AZ"
	SubscriptionListParamsBillingCountryBs SubscriptionListParamsBillingCountry = "BS"
	SubscriptionListParamsBillingCountryBh SubscriptionListParamsBillingCountry = "BH"
	SubscriptionListParamsBillingCountryBd SubscriptionListParamsBillingCountry = "BD"
	SubscriptionListParamsBillingCountryBb SubscriptionListParamsBillingCountry = "BB"
	SubscriptionListParamsBillingCountryBy SubscriptionListParamsBillingCountry = "BY"
	SubscriptionListParamsBillingCountryBe SubscriptionListParamsBillingCountry = "BE"
	SubscriptionListParamsBillingCountryBz SubscriptionListParamsBillingCountry = "BZ"
	SubscriptionListParamsBillingCountryBj SubscriptionListParamsBillingCountry = "BJ"
	SubscriptionListParamsBillingCountryBm SubscriptionListParamsBillingCountry = "BM"
	SubscriptionListParamsBillingCountryBt SubscriptionListParamsBillingCountry = "BT"
	SubscriptionListParamsBillingCountryBo SubscriptionListParamsBillingCountry = "BO"
	SubscriptionListParamsBillingCountryBq SubscriptionListParamsBillingCountry = "BQ"
	SubscriptionListParamsBillingCountryBa SubscriptionListParamsBillingCountry = "BA"
	SubscriptionListParamsBillingCountryBw SubscriptionListParamsBillingCountry = "BW"
	SubscriptionListParamsBillingCountryBv SubscriptionListParamsBillingCountry = "BV"
	SubscriptionListParamsBillingCountryBr SubscriptionListParamsBillingCountry = "BR"
	SubscriptionListParamsBillingCountryIo SubscriptionListParamsBillingCountry = "IO"
	SubscriptionListParamsBillingCountryBn SubscriptionListParamsBillingCountry = "BN"
	SubscriptionListParamsBillingCountryBg SubscriptionListParamsBillingCountry = "BG"
	SubscriptionListParamsBillingCountryBf SubscriptionListParamsBillingCountry = "BF"
	SubscriptionListParamsBillingCountryBi SubscriptionListParamsBillingCountry = "BI"
	SubscriptionListParamsBillingCountryKh SubscriptionListParamsBillingCountry = "KH"
	SubscriptionListParamsBillingCountryCm SubscriptionListParamsBillingCountry = "CM"
	SubscriptionListParamsBillingCountryCa SubscriptionListParamsBillingCountry = "CA"
	SubscriptionListParamsBillingCountryCv SubscriptionListParamsBillingCountry = "CV"
	SubscriptionListParamsBillingCountryKy SubscriptionListParamsBillingCountry = "KY"
	SubscriptionListParamsBillingCountryCf SubscriptionListParamsBillingCountry = "CF"
	SubscriptionListParamsBillingCountryTd SubscriptionListParamsBillingCountry = "TD"
	SubscriptionListParamsBillingCountryCl SubscriptionListParamsBillingCountry = "CL"
	SubscriptionListParamsBillingCountryCn SubscriptionListParamsBillingCountry = "CN"
	SubscriptionListParamsBillingCountryCx SubscriptionListParamsBillingCountry = "CX"
	SubscriptionListParamsBillingCountryCc SubscriptionListParamsBillingCountry = "CC"
	SubscriptionListParamsBillingCountryCo SubscriptionListParamsBillingCountry = "CO"
	SubscriptionListParamsBillingCountryKm SubscriptionListParamsBillingCountry = "KM"
	SubscriptionListParamsBillingCountryCg SubscriptionListParamsBillingCountry = "CG"
	SubscriptionListParamsBillingCountryCd SubscriptionListParamsBillingCountry = "CD"
	SubscriptionListParamsBillingCountryCk SubscriptionListParamsBillingCountry = "CK"
	SubscriptionListParamsBillingCountryCr SubscriptionListParamsBillingCountry = "CR"
	SubscriptionListParamsBillingCountryCi SubscriptionListParamsBillingCountry = "CI"
	SubscriptionListParamsBillingCountryHr SubscriptionListParamsBillingCountry = "HR"
	SubscriptionListParamsBillingCountryCu SubscriptionListParamsBillingCountry = "CU"
	SubscriptionListParamsBillingCountryCw SubscriptionListParamsBillingCountry = "CW"
	SubscriptionListParamsBillingCountryCy SubscriptionListParamsBillingCountry = "CY"
	SubscriptionListParamsBillingCountryCz SubscriptionListParamsBillingCountry = "CZ"
	SubscriptionListParamsBillingCountryDk SubscriptionListParamsBillingCountry = "DK"
	SubscriptionListParamsBillingCountryDj SubscriptionListParamsBillingCountry = "DJ"
	SubscriptionListParamsBillingCountryDm SubscriptionListParamsBillingCountry = "DM"
	SubscriptionListParamsBillingCountryDo SubscriptionListParamsBillingCountry = "DO"
	SubscriptionListParamsBillingCountryEc SubscriptionListParamsBillingCountry = "EC"
	SubscriptionListParamsBillingCountryEg SubscriptionListParamsBillingCountry = "EG"
	SubscriptionListParamsBillingCountrySv SubscriptionListParamsBillingCountry = "SV"
	SubscriptionListParamsBillingCountryGq SubscriptionListParamsBillingCountry = "GQ"
	SubscriptionListParamsBillingCountryEr SubscriptionListParamsBillingCountry = "ER"
	SubscriptionListParamsBillingCountryEe SubscriptionListParamsBillingCountry = "EE"
	SubscriptionListParamsBillingCountryEt SubscriptionListParamsBillingCountry = "ET"
	SubscriptionListParamsBillingCountryFk SubscriptionListParamsBillingCountry = "FK"
	SubscriptionListParamsBillingCountryFo SubscriptionListParamsBillingCountry = "FO"
	SubscriptionListParamsBillingCountryFj SubscriptionListParamsBillingCountry = "FJ"
	SubscriptionListParamsBillingCountryFi SubscriptionListParamsBillingCountry = "FI"
	SubscriptionListParamsBillingCountryFr SubscriptionListParamsBillingCountry = "FR"
	SubscriptionListParamsBillingCountryGf SubscriptionListParamsBillingCountry = "GF"
	SubscriptionListParamsBillingCountryPf SubscriptionListParamsBillingCountry = "PF"
	SubscriptionListParamsBillingCountryTf SubscriptionListParamsBillingCountry = "TF"
	SubscriptionListParamsBillingCountryGa SubscriptionListParamsBillingCountry = "GA"
	SubscriptionListParamsBillingCountryGm SubscriptionListParamsBillingCountry = "GM"
	SubscriptionListParamsBillingCountryGe SubscriptionListParamsBillingCountry = "GE"
	SubscriptionListParamsBillingCountryDe SubscriptionListParamsBillingCountry = "DE"
	SubscriptionListParamsBillingCountryGh SubscriptionListParamsBillingCountry = "GH"
	SubscriptionListParamsBillingCountryGi SubscriptionListParamsBillingCountry = "GI"
	SubscriptionListParamsBillingCountryGr SubscriptionListParamsBillingCountry = "GR"
	SubscriptionListParamsBillingCountryGl SubscriptionListParamsBillingCountry = "GL"
	SubscriptionListParamsBillingCountryGd SubscriptionListParamsBillingCountry = "GD"
	SubscriptionListParamsBillingCountryGp SubscriptionListParamsBillingCountry = "GP"
	SubscriptionListParamsBillingCountryGu SubscriptionListParamsBillingCountry = "GU"
	SubscriptionListParamsBillingCountryGt SubscriptionListParamsBillingCountry = "GT"
	SubscriptionListParamsBillingCountryGg SubscriptionListParamsBillingCountry = "GG"
	SubscriptionListParamsBillingCountryGn SubscriptionListParamsBillingCountry = "GN"
	SubscriptionListParamsBillingCountryGw SubscriptionListParamsBillingCountry = "GW"
	SubscriptionListParamsBillingCountryGy SubscriptionListParamsBillingCountry = "GY"
	SubscriptionListParamsBillingCountryHt SubscriptionListParamsBillingCountry = "HT"
	SubscriptionListParamsBillingCountryHm SubscriptionListParamsBillingCountry = "HM"
	SubscriptionListParamsBillingCountryVa SubscriptionListParamsBillingCountry = "VA"
	SubscriptionListParamsBillingCountryHn SubscriptionListParamsBillingCountry = "HN"
	SubscriptionListParamsBillingCountryHk SubscriptionListParamsBillingCountry = "HK"
	SubscriptionListParamsBillingCountryHu SubscriptionListParamsBillingCountry = "HU"
	SubscriptionListParamsBillingCountryIs SubscriptionListParamsBillingCountry = "IS"
	SubscriptionListParamsBillingCountryIn SubscriptionListParamsBillingCountry = "IN"
	SubscriptionListParamsBillingCountryID SubscriptionListParamsBillingCountry = "ID"
	SubscriptionListParamsBillingCountryIr SubscriptionListParamsBillingCountry = "IR"
	SubscriptionListParamsBillingCountryIq SubscriptionListParamsBillingCountry = "IQ"
	SubscriptionListParamsBillingCountryIe SubscriptionListParamsBillingCountry = "IE"
	SubscriptionListParamsBillingCountryIm SubscriptionListParamsBillingCountry = "IM"
	SubscriptionListParamsBillingCountryIl SubscriptionListParamsBillingCountry = "IL"
	SubscriptionListParamsBillingCountryIt SubscriptionListParamsBillingCountry = "IT"
	SubscriptionListParamsBillingCountryJm SubscriptionListParamsBillingCountry = "JM"
	SubscriptionListParamsBillingCountryJp SubscriptionListParamsBillingCountry = "JP"
	SubscriptionListParamsBillingCountryJe SubscriptionListParamsBillingCountry = "JE"
	SubscriptionListParamsBillingCountryJo SubscriptionListParamsBillingCountry = "JO"
	SubscriptionListParamsBillingCountryKz SubscriptionListParamsBillingCountry = "KZ"
	SubscriptionListParamsBillingCountryKe SubscriptionListParamsBillingCountry = "KE"
	SubscriptionListParamsBillingCountryKi SubscriptionListParamsBillingCountry = "KI"
	SubscriptionListParamsBillingCountryKp SubscriptionListParamsBillingCountry = "KP"
	SubscriptionListParamsBillingCountryKr SubscriptionListParamsBillingCountry = "KR"
	SubscriptionListParamsBillingCountryKw SubscriptionListParamsBillingCountry = "KW"
	SubscriptionListParamsBillingCountryKg SubscriptionListParamsBillingCountry = "KG"
	SubscriptionListParamsBillingCountryLa SubscriptionListParamsBillingCountry = "LA"
	SubscriptionListParamsBillingCountryLv SubscriptionListParamsBillingCountry = "LV"
	SubscriptionListParamsBillingCountryLb SubscriptionListParamsBillingCountry = "LB"
	SubscriptionListParamsBillingCountryLs SubscriptionListParamsBillingCountry = "LS"
	SubscriptionListParamsBillingCountryLr SubscriptionListParamsBillingCountry = "LR"
	SubscriptionListParamsBillingCountryLy SubscriptionListParamsBillingCountry = "LY"
	SubscriptionListParamsBillingCountryLi SubscriptionListParamsBillingCountry = "LI"
	SubscriptionListParamsBillingCountryLt SubscriptionListParamsBillingCountry = "LT"
	SubscriptionListParamsBillingCountryLu SubscriptionListParamsBillingCountry = "LU"
	SubscriptionListParamsBillingCountryMo SubscriptionListParamsBillingCountry = "MO"
	SubscriptionListParamsBillingCountryMk SubscriptionListParamsBillingCountry = "MK"
	SubscriptionListParamsBillingCountryMg SubscriptionListParamsBillingCountry = "MG"
	SubscriptionListParamsBillingCountryMw SubscriptionListParamsBillingCountry = "MW"
	SubscriptionListParamsBillingCountryMy SubscriptionListParamsBillingCountry = "MY"
	SubscriptionListParamsBillingCountryMv SubscriptionListParamsBillingCountry = "MV"
	SubscriptionListParamsBillingCountryMl SubscriptionListParamsBillingCountry = "ML"
	SubscriptionListParamsBillingCountryMt SubscriptionListParamsBillingCountry = "MT"
	SubscriptionListParamsBillingCountryMh SubscriptionListParamsBillingCountry = "MH"
	SubscriptionListParamsBillingCountryMq SubscriptionListParamsBillingCountry = "MQ"
	SubscriptionListParamsBillingCountryMr SubscriptionListParamsBillingCountry = "MR"
	SubscriptionListParamsBillingCountryMu SubscriptionListParamsBillingCountry = "MU"
	SubscriptionListParamsBillingCountryYt SubscriptionListParamsBillingCountry = "YT"
	SubscriptionListParamsBillingCountryMx SubscriptionListParamsBillingCountry = "MX"
	SubscriptionListParamsBillingCountryFm SubscriptionListParamsBillingCountry = "FM"
	SubscriptionListParamsBillingCountryMd SubscriptionListParamsBillingCountry = "MD"
	SubscriptionListParamsBillingCountryMc SubscriptionListParamsBillingCountry = "MC"
	SubscriptionListParamsBillingCountryMn SubscriptionListParamsBillingCountry = "MN"
	SubscriptionListParamsBillingCountryMe SubscriptionListParamsBillingCountry = "ME"
	SubscriptionListParamsBillingCountryMs SubscriptionListParamsBillingCountry = "MS"
	SubscriptionListParamsBillingCountryMa SubscriptionListParamsBillingCountry = "MA"
	SubscriptionListParamsBillingCountryMz SubscriptionListParamsBillingCountry = "MZ"
	SubscriptionListParamsBillingCountryMm SubscriptionListParamsBillingCountry = "MM"
	SubscriptionListParamsBillingCountryNa SubscriptionListParamsBillingCountry = "NA"
	SubscriptionListParamsBillingCountryNr SubscriptionListParamsBillingCountry = "NR"
	SubscriptionListParamsBillingCountryNp SubscriptionListParamsBillingCountry = "NP"
	SubscriptionListParamsBillingCountryNl SubscriptionListParamsBillingCountry = "NL"
	SubscriptionListParamsBillingCountryNc SubscriptionListParamsBillingCountry = "NC"
	SubscriptionListParamsBillingCountryNz SubscriptionListParamsBillingCountry = "NZ"
	SubscriptionListParamsBillingCountryNi SubscriptionListParamsBillingCountry = "NI"
	SubscriptionListParamsBillingCountryNe SubscriptionListParamsBillingCountry = "NE"
	SubscriptionListParamsBillingCountryNg SubscriptionListParamsBillingCountry = "NG"
	SubscriptionListParamsBillingCountryNu SubscriptionListParamsBillingCountry = "NU"
	SubscriptionListParamsBillingCountryNf SubscriptionListParamsBillingCountry = "NF"
	SubscriptionListParamsBillingCountryMp SubscriptionListParamsBillingCountry = "MP"
	SubscriptionListParamsBillingCountryNo SubscriptionListParamsBillingCountry = "NO"
	SubscriptionListParamsBillingCountryOm SubscriptionListParamsBillingCountry = "OM"
	SubscriptionListParamsBillingCountryPk SubscriptionListParamsBillingCountry = "PK"
	SubscriptionListParamsBillingCountryPw SubscriptionListParamsBillingCountry = "PW"
	SubscriptionListParamsBillingCountryPs SubscriptionListParamsBillingCountry = "PS"
	SubscriptionListParamsBillingCountryPa SubscriptionListParamsBillingCountry = "PA"
	SubscriptionListParamsBillingCountryPg SubscriptionListParamsBillingCountry = "PG"
	SubscriptionListParamsBillingCountryPy SubscriptionListParamsBillingCountry = "PY"
	SubscriptionListParamsBillingCountryPe SubscriptionListParamsBillingCountry = "PE"
	SubscriptionListParamsBillingCountryPh SubscriptionListParamsBillingCountry = "PH"
	SubscriptionListParamsBillingCountryPn SubscriptionListParamsBillingCountry = "PN"
	SubscriptionListParamsBillingCountryPl SubscriptionListParamsBillingCountry = "PL"
	SubscriptionListParamsBillingCountryPt SubscriptionListParamsBillingCountry = "PT"
	SubscriptionListParamsBillingCountryPr SubscriptionListParamsBillingCountry = "PR"
	SubscriptionListParamsBillingCountryQa SubscriptionListParamsBillingCountry = "QA"
	SubscriptionListParamsBillingCountryRe SubscriptionListParamsBillingCountry = "RE"
	SubscriptionListParamsBillingCountryRo SubscriptionListParamsBillingCountry = "RO"
	SubscriptionListParamsBillingCountryRu SubscriptionListParamsBillingCountry = "RU"
	SubscriptionListParamsBillingCountryRw SubscriptionListParamsBillingCountry = "RW"
	SubscriptionListParamsBillingCountryBl SubscriptionListParamsBillingCountry = "BL"
	SubscriptionListParamsBillingCountrySh SubscriptionListParamsBillingCountry = "SH"
	SubscriptionListParamsBillingCountryKn SubscriptionListParamsBillingCountry = "KN"
	SubscriptionListParamsBillingCountryLc SubscriptionListParamsBillingCountry = "LC"
	SubscriptionListParamsBillingCountryMf SubscriptionListParamsBillingCountry = "MF"
	SubscriptionListParamsBillingCountryPm SubscriptionListParamsBillingCountry = "PM"
	SubscriptionListParamsBillingCountryVc SubscriptionListParamsBillingCountry = "VC"
	SubscriptionListParamsBillingCountryWs SubscriptionListParamsBillingCountry = "WS"
	SubscriptionListParamsBillingCountrySm SubscriptionListParamsBillingCountry = "SM"
	SubscriptionListParamsBillingCountrySt SubscriptionListParamsBillingCountry = "ST"
	SubscriptionListParamsBillingCountrySa SubscriptionListParamsBillingCountry = "SA"
	SubscriptionListParamsBillingCountrySn SubscriptionListParamsBillingCountry = "SN"
	SubscriptionListParamsBillingCountryRs SubscriptionListParamsBillingCountry = "RS"
	SubscriptionListParamsBillingCountrySc SubscriptionListParamsBillingCountry = "SC"
	SubscriptionListParamsBillingCountrySl SubscriptionListParamsBillingCountry = "SL"
	SubscriptionListParamsBillingCountrySg SubscriptionListParamsBillingCountry = "SG"
	SubscriptionListParamsBillingCountrySx SubscriptionListParamsBillingCountry = "SX"
	SubscriptionListParamsBillingCountrySk SubscriptionListParamsBillingCountry = "SK"
	SubscriptionListParamsBillingCountrySi SubscriptionListParamsBillingCountry = "SI"
	SubscriptionListParamsBillingCountrySb SubscriptionListParamsBillingCountry = "SB"
	SubscriptionListParamsBillingCountrySo SubscriptionListParamsBillingCountry = "SO"
	SubscriptionListParamsBillingCountryZa SubscriptionListParamsBillingCountry = "ZA"
	SubscriptionListParamsBillingCountryGs SubscriptionListParamsBillingCountry = "GS"
	SubscriptionListParamsBillingCountrySS SubscriptionListParamsBillingCountry = "SS"
	SubscriptionListParamsBillingCountryEs SubscriptionListParamsBillingCountry = "ES"
	SubscriptionListParamsBillingCountryLk SubscriptionListParamsBillingCountry = "LK"
	SubscriptionListParamsBillingCountrySd SubscriptionListParamsBillingCountry = "SD"
	SubscriptionListParamsBillingCountrySr SubscriptionListParamsBillingCountry = "SR"
	SubscriptionListParamsBillingCountrySj SubscriptionListParamsBillingCountry = "SJ"
	SubscriptionListParamsBillingCountrySz SubscriptionListParamsBillingCountry = "SZ"
	SubscriptionListParamsBillingCountrySe SubscriptionListParamsBillingCountry = "SE"
	SubscriptionListParamsBillingCountryCh SubscriptionListParamsBillingCountry = "CH"
	SubscriptionListParamsBillingCountrySy SubscriptionListParamsBillingCountry = "SY"
	SubscriptionListParamsBillingCountryTw SubscriptionListParamsBillingCountry = "TW"
	SubscriptionListParamsBillingCountryTj SubscriptionListParamsBillingCountry = "TJ"
	SubscriptionListParamsBillingCountryTz SubscriptionListParamsBillingCountry = "TZ"
	SubscriptionListParamsBillingCountryTh SubscriptionListParamsBillingCountry = "TH"
	SubscriptionListParamsBillingCountryTl SubscriptionListParamsBillingCountry = "TL"
	SubscriptionListParamsBillingCountryTg SubscriptionListParamsBillingCountry = "TG"
	SubscriptionListParamsBillingCountryTk SubscriptionListParamsBillingCountry = "TK"
	SubscriptionListParamsBillingCountryTo SubscriptionListParamsBillingCountry = "TO"
	SubscriptionListParamsBillingCountryTt SubscriptionListParamsBillingCountry = "TT"
	SubscriptionListParamsBillingCountryTn SubscriptionListParamsBillingCountry = "TN"
	SubscriptionListParamsBillingCountryTr SubscriptionListParamsBillingCountry = "TR"
	SubscriptionListParamsBillingCountryTm SubscriptionListParamsBillingCountry = "TM"
	SubscriptionListParamsBillingCountryTc SubscriptionListParamsBillingCountry = "TC"
	SubscriptionListParamsBillingCountryTv SubscriptionListParamsBillingCountry = "TV"
	SubscriptionListParamsBillingCountryUg SubscriptionListParamsBillingCountry = "UG"
	SubscriptionListParamsBillingCountryUa SubscriptionListParamsBillingCountry = "UA"
	SubscriptionListParamsBillingCountryAe SubscriptionListParamsBillingCountry = "AE"
	SubscriptionListParamsBillingCountryGB SubscriptionListParamsBillingCountry = "GB"
	SubscriptionListParamsBillingCountryUm SubscriptionListParamsBillingCountry = "UM"
	SubscriptionListParamsBillingCountryUs SubscriptionListParamsBillingCountry = "US"
	SubscriptionListParamsBillingCountryUy SubscriptionListParamsBillingCountry = "UY"
	SubscriptionListParamsBillingCountryUz SubscriptionListParamsBillingCountry = "UZ"
	SubscriptionListParamsBillingCountryVu SubscriptionListParamsBillingCountry = "VU"
	SubscriptionListParamsBillingCountryVe SubscriptionListParamsBillingCountry = "VE"
	SubscriptionListParamsBillingCountryVn SubscriptionListParamsBillingCountry = "VN"
	SubscriptionListParamsBillingCountryVg SubscriptionListParamsBillingCountry = "VG"
	SubscriptionListParamsBillingCountryVi SubscriptionListParamsBillingCountry = "VI"
	SubscriptionListParamsBillingCountryWf SubscriptionListParamsBillingCountry = "WF"
	SubscriptionListParamsBillingCountryEh SubscriptionListParamsBillingCountry = "EH"
	SubscriptionListParamsBillingCountryYe SubscriptionListParamsBillingCountry = "YE"
	SubscriptionListParamsBillingCountryZm SubscriptionListParamsBillingCountry = "ZM"
	SubscriptionListParamsBillingCountryZw SubscriptionListParamsBillingCountry = "ZW"
)

func (r SubscriptionListParamsBillingCountry) IsKnown() bool {
	switch r {
	case SubscriptionListParamsBillingCountryAf, SubscriptionListParamsBillingCountryAx, SubscriptionListParamsBillingCountryAl, SubscriptionListParamsBillingCountryDz, SubscriptionListParamsBillingCountryAs, SubscriptionListParamsBillingCountryAd, SubscriptionListParamsBillingCountryAo, SubscriptionListParamsBillingCountryAI, SubscriptionListParamsBillingCountryAq, SubscriptionListParamsBillingCountryAg, SubscriptionListParamsBillingCountryAr, SubscriptionListParamsBillingCountryAm, SubscriptionListParamsBillingCountryAw, SubscriptionListParamsBillingCountryAu, SubscriptionListParamsBillingCountryAt, SubscriptionListParamsBillingCountryAz, SubscriptionListParamsBillingCountryBs, SubscriptionListParamsBillingCountryBh, SubscriptionListParamsBillingCountryBd, SubscriptionListParamsBillingCountryBb, SubscriptionListParamsBillingCountryBy, SubscriptionListParamsBillingCountryBe, SubscriptionListParamsBillingCountryBz, SubscriptionListParamsBillingCountryBj, SubscriptionListParamsBillingCountryBm, SubscriptionListParamsBillingCountryBt, SubscriptionListParamsBillingCountryBo, SubscriptionListParamsBillingCountryBq, SubscriptionListParamsBillingCountryBa, SubscriptionListParamsBillingCountryBw, SubscriptionListParamsBillingCountryBv, SubscriptionListParamsBillingCountryBr, SubscriptionListParamsBillingCountryIo, SubscriptionListParamsBillingCountryBn, SubscriptionListParamsBillingCountryBg, SubscriptionListParamsBillingCountryBf, SubscriptionListParamsBillingCountryBi, SubscriptionListParamsBillingCountryKh, SubscriptionListParamsBillingCountryCm, SubscriptionListParamsBillingCountryCa, SubscriptionListParamsBillingCountryCv, SubscriptionListParamsBillingCountryKy, SubscriptionListParamsBillingCountryCf, SubscriptionListParamsBillingCountryTd, SubscriptionListParamsBillingCountryCl, SubscriptionListParamsBillingCountryCn, SubscriptionListParamsBillingCountryCx, SubscriptionListParamsBillingCountryCc, SubscriptionListParamsBillingCountryCo, SubscriptionListParamsBillingCountryKm, SubscriptionListParamsBillingCountryCg, SubscriptionListParamsBillingCountryCd, SubscriptionListParamsBillingCountryCk, SubscriptionListParamsBillingCountryCr, SubscriptionListParamsBillingCountryCi, SubscriptionListParamsBillingCountryHr, SubscriptionListParamsBillingCountryCu, SubscriptionListParamsBillingCountryCw, SubscriptionListParamsBillingCountryCy, SubscriptionListParamsBillingCountryCz, SubscriptionListParamsBillingCountryDk, SubscriptionListParamsBillingCountryDj, SubscriptionListParamsBillingCountryDm, SubscriptionListParamsBillingCountryDo, SubscriptionListParamsBillingCountryEc, SubscriptionListParamsBillingCountryEg, SubscriptionListParamsBillingCountrySv, SubscriptionListParamsBillingCountryGq, SubscriptionListParamsBillingCountryEr, SubscriptionListParamsBillingCountryEe, SubscriptionListParamsBillingCountryEt, SubscriptionListParamsBillingCountryFk, SubscriptionListParamsBillingCountryFo, SubscriptionListParamsBillingCountryFj, SubscriptionListParamsBillingCountryFi, SubscriptionListParamsBillingCountryFr, SubscriptionListParamsBillingCountryGf, SubscriptionListParamsBillingCountryPf, SubscriptionListParamsBillingCountryTf, SubscriptionListParamsBillingCountryGa, SubscriptionListParamsBillingCountryGm, SubscriptionListParamsBillingCountryGe, SubscriptionListParamsBillingCountryDe, SubscriptionListParamsBillingCountryGh, SubscriptionListParamsBillingCountryGi, SubscriptionListParamsBillingCountryGr, SubscriptionListParamsBillingCountryGl, SubscriptionListParamsBillingCountryGd, SubscriptionListParamsBillingCountryGp, SubscriptionListParamsBillingCountryGu, SubscriptionListParamsBillingCountryGt, SubscriptionListParamsBillingCountryGg, SubscriptionListParamsBillingCountryGn, SubscriptionListParamsBillingCountryGw, SubscriptionListParamsBillingCountryGy, SubscriptionListParamsBillingCountryHt, SubscriptionListParamsBillingCountryHm, SubscriptionListParamsBillingCountryVa, SubscriptionListParamsBillingCountryHn, SubscriptionListParamsBillingCountryHk, SubscriptionListParamsBillingCountryHu, SubscriptionListParamsBillingCountryIs, SubscriptionListParamsBillingCountryIn, SubscriptionListParamsBillingCountryID, SubscriptionListParamsBillingCountryIr, SubscriptionListParamsBillingCountryIq, SubscriptionListParamsBillingCountryIe, SubscriptionListParamsBillingCountryIm, SubscriptionListParamsBillingCountryIl, SubscriptionListParamsBillingCountryIt, SubscriptionListParamsBillingCountryJm, SubscriptionListParamsBillingCountryJp, SubscriptionListParamsBillingCountryJe, SubscriptionListParamsBillingCountryJo, SubscriptionListParamsBillingCountryKz, SubscriptionListParamsBillingCountryKe, SubscriptionListParamsBillingCountryKi, SubscriptionListParamsBillingCountryKp, SubscriptionListParamsBillingCountryKr, SubscriptionListParamsBillingCountryKw, SubscriptionListParamsBillingCountryKg, SubscriptionListParamsBillingCountryLa, SubscriptionListParamsBillingCountryLv, SubscriptionListParamsBillingCountryLb, SubscriptionListParamsBillingCountryLs, SubscriptionListParamsBillingCountryLr, SubscriptionListParamsBillingCountryLy, SubscriptionListParamsBillingCountryLi, SubscriptionListParamsBillingCountryLt, SubscriptionListParamsBillingCountryLu, SubscriptionListParamsBillingCountryMo, SubscriptionListParamsBillingCountryMk, SubscriptionListParamsBillingCountryMg, SubscriptionListParamsBillingCountryMw, SubscriptionListParamsBillingCountryMy, SubscriptionListParamsBillingCountryMv, SubscriptionListParamsBillingCountryMl, SubscriptionListParamsBillingCountryMt, SubscriptionListParamsBillingCountryMh, SubscriptionListParamsBillingCountryMq, SubscriptionListParamsBillingCountryMr, SubscriptionListParamsBillingCountryMu, SubscriptionListParamsBillingCountryYt, SubscriptionListParamsBillingCountryMx, SubscriptionListParamsBillingCountryFm, SubscriptionListParamsBillingCountryMd, SubscriptionListParamsBillingCountryMc, SubscriptionListParamsBillingCountryMn, SubscriptionListParamsBillingCountryMe, SubscriptionListParamsBillingCountryMs, SubscriptionListParamsBillingCountryMa, SubscriptionListParamsBillingCountryMz, SubscriptionListParamsBillingCountryMm, SubscriptionListParamsBillingCountryNa, SubscriptionListParamsBillingCountryNr, SubscriptionListParamsBillingCountryNp, SubscriptionListParamsBillingCountryNl, SubscriptionListParamsBillingCountryNc, SubscriptionListParamsBillingCountryNz, SubscriptionListParamsBillingCountryNi, SubscriptionListParamsBillingCountryNe, SubscriptionListParamsBillingCountryNg, SubscriptionListParamsBillingCountryNu, SubscriptionListParamsBillingCountryNf, SubscriptionListParamsBillingCountryMp, SubscriptionListParamsBillingCountryNo, SubscriptionListParamsBillingCountryOm, SubscriptionListParamsBillingCountryPk, SubscriptionListParamsBillingCountryPw, SubscriptionListParamsBillingCountryPs, SubscriptionListParamsBillingCountryPa, SubscriptionListParamsBillingCountryPg, SubscriptionListParamsBillingCountryPy, SubscriptionListParamsBillingCountryPe, SubscriptionListParamsBillingCountryPh, SubscriptionListParamsBillingCountryPn, SubscriptionListParamsBillingCountryPl, SubscriptionListParamsBillingCountryPt, SubscriptionListParamsBillingCountryPr, SubscriptionListParamsBillingCountryQa, SubscriptionListParamsBillingCountryRe, SubscriptionListParamsBillingCountryRo, SubscriptionListParamsBillingCountryRu, SubscriptionListParamsBillingCountryRw, SubscriptionListParamsBillingCountryBl, SubscriptionListParamsBillingCountrySh, SubscriptionListParamsBillingCountryKn, SubscriptionListParamsBillingCountryLc, SubscriptionListParamsBillingCountryMf, SubscriptionListParamsBillingCountryPm, SubscriptionListParamsBillingCountryVc, SubscriptionListParamsBillingCountryWs, SubscriptionListParamsBillingCountrySm, SubscriptionListParamsBillingCountrySt, SubscriptionListParamsBillingCountrySa, SubscriptionListParamsBillingCountrySn, SubscriptionListParamsBillingCountryRs, SubscriptionListParamsBillingCountrySc, SubscriptionListParamsBillingCountrySl, SubscriptionListParamsBillingCountrySg, SubscriptionListParamsBillingCountrySx, SubscriptionListParamsBillingCountrySk, SubscriptionListParamsBillingCountrySi, SubscriptionListParamsBillingCountrySb, SubscriptionListParamsBillingCountrySo, SubscriptionListParamsBillingCountryZa, SubscriptionListParamsBillingCountryGs, SubscriptionListParamsBillingCountrySS, SubscriptionListParamsBillingCountryEs, SubscriptionListParamsBillingCountryLk, SubscriptionListParamsBillingCountrySd, SubscriptionListParamsBillingCountrySr, SubscriptionListParamsBillingCountrySj, SubscriptionListParamsBillingCountrySz, SubscriptionListParamsBillingCountrySe, SubscriptionListParamsBillingCountryCh, SubscriptionListParamsBillingCountrySy, SubscriptionListParamsBillingCountryTw, SubscriptionListParamsBillingCountryTj, SubscriptionListParamsBillingCountryTz, SubscriptionListParamsBillingCountryTh, SubscriptionListParamsBillingCountryTl, SubscriptionListParamsBillingCountryTg, SubscriptionListParamsBillingCountryTk, SubscriptionListParamsBillingCountryTo, SubscriptionListParamsBillingCountryTt, SubscriptionListParamsBillingCountryTn, SubscriptionListParamsBillingCountryTr, SubscriptionListParamsBillingCountryTm, SubscriptionListParamsBillingCountryTc, SubscriptionListParamsBillingCountryTv, SubscriptionListParamsBillingCountryUg, SubscriptionListParamsBillingCountryUa, SubscriptionListParamsBillingCountryAe, SubscriptionListParamsBillingCountryGB, SubscriptionListParamsBillingCountryUm, SubscriptionListParamsBillingCountryUs, SubscriptionListParamsBillingCountryUy, SubscriptionListParamsBillingCountryUz, SubscriptionListParamsBillingCountryVu, SubscriptionListParamsBillingCountryVe, SubscriptionListParamsBillingCountryVn, SubscriptionListParamsBillingCountryVg, SubscriptionListParamsBillingCountryVi, SubscriptionListParamsBillingCountryWf, SubscriptionListParamsBillingCountryEh, SubscriptionListParamsBillingCountryYe, SubscriptionListParamsBillingCountryZm, SubscriptionListParamsBillingCountryZw:
		return true
	}
	return false
}

// Filter by currency
type SubscriptionListParamsCurrency string

const (
	SubscriptionListParamsCurrencyAed SubscriptionListParamsCurrency = "AED"
	SubscriptionListParamsCurrencyAll SubscriptionListParamsCurrency = "ALL"
	SubscriptionListParamsCurrencyAmd SubscriptionListParamsCurrency = "AMD"
	SubscriptionListParamsCurrencyAng SubscriptionListParamsCurrency = "ANG"
	SubscriptionListParamsCurrencyAoa SubscriptionListParamsCurrency = "AOA"
	SubscriptionListParamsCurrencyArs SubscriptionListParamsCurrency = "ARS"
	SubscriptionListParamsCurrencyAud SubscriptionListParamsCurrency = "AUD"
	SubscriptionListParamsCurrencyAwg SubscriptionListParamsCurrency = "AWG"
	SubscriptionListParamsCurrencyAzn SubscriptionListParamsCurrency = "AZN"
	SubscriptionListParamsCurrencyBam SubscriptionListParamsCurrency = "BAM"
	SubscriptionListParamsCurrencyBbd SubscriptionListParamsCurrency = "BBD"
	SubscriptionListParamsCurrencyBdt SubscriptionListParamsCurrency = "BDT"
	SubscriptionListParamsCurrencyBgn SubscriptionListParamsCurrency = "BGN"
	SubscriptionListParamsCurrencyBhd SubscriptionListParamsCurrency = "BHD"
	SubscriptionListParamsCurrencyBif SubscriptionListParamsCurrency = "BIF"
	SubscriptionListParamsCurrencyBmd SubscriptionListParamsCurrency = "BMD"
	SubscriptionListParamsCurrencyBnd SubscriptionListParamsCurrency = "BND"
	SubscriptionListParamsCurrencyBob SubscriptionListParamsCurrency = "BOB"
	SubscriptionListParamsCurrencyBrl SubscriptionListParamsCurrency = "BRL"
	SubscriptionListParamsCurrencyBsd SubscriptionListParamsCurrency = "BSD"
	SubscriptionListParamsCurrencyBwp SubscriptionListParamsCurrency = "BWP"
	SubscriptionListParamsCurrencyByn SubscriptionListParamsCurrency = "BYN"
	SubscriptionListParamsCurrencyBzd SubscriptionListParamsCurrency = "BZD"
	SubscriptionListParamsCurrencyCad SubscriptionListParamsCurrency = "CAD"
	SubscriptionListParamsCurrencyChf SubscriptionListParamsCurrency = "CHF"
	SubscriptionListParamsCurrencyClp SubscriptionListParamsCurrency = "CLP"
	SubscriptionListParamsCurrencyCny SubscriptionListParamsCurrency = "CNY"
	SubscriptionListParamsCurrencyCop SubscriptionListParamsCurrency = "COP"
	SubscriptionListParamsCurrencyCrc SubscriptionListParamsCurrency = "CRC"
	SubscriptionListParamsCurrencyCup SubscriptionListParamsCurrency = "CUP"
	SubscriptionListParamsCurrencyCve SubscriptionListParamsCurrency = "CVE"
	SubscriptionListParamsCurrencyCzk SubscriptionListParamsCurrency = "CZK"
	SubscriptionListParamsCurrencyDjf SubscriptionListParamsCurrency = "DJF"
	SubscriptionListParamsCurrencyDkk SubscriptionListParamsCurrency = "DKK"
	SubscriptionListParamsCurrencyDop SubscriptionListParamsCurrency = "DOP"
	SubscriptionListParamsCurrencyDzd SubscriptionListParamsCurrency = "DZD"
	SubscriptionListParamsCurrencyEgp SubscriptionListParamsCurrency = "EGP"
	SubscriptionListParamsCurrencyEtb SubscriptionListParamsCurrency = "ETB"
	SubscriptionListParamsCurrencyEur SubscriptionListParamsCurrency = "EUR"
	SubscriptionListParamsCurrencyFjd SubscriptionListParamsCurrency = "FJD"
	SubscriptionListParamsCurrencyFkp SubscriptionListParamsCurrency = "FKP"
	SubscriptionListParamsCurrencyGbp SubscriptionListParamsCurrency = "GBP"
	SubscriptionListParamsCurrencyGel SubscriptionListParamsCurrency = "GEL"
	SubscriptionListParamsCurrencyGhs SubscriptionListParamsCurrency = "GHS"
	SubscriptionListParamsCurrencyGip SubscriptionListParamsCurrency = "GIP"
	SubscriptionListParamsCurrencyGmd SubscriptionListParamsCurrency = "GMD"
	SubscriptionListParamsCurrencyGnf SubscriptionListParamsCurrency = "GNF"
	SubscriptionListParamsCurrencyGtq SubscriptionListParamsCurrency = "GTQ"
	SubscriptionListParamsCurrencyGyd SubscriptionListParamsCurrency = "GYD"
	SubscriptionListParamsCurrencyHkd SubscriptionListParamsCurrency = "HKD"
	SubscriptionListParamsCurrencyHnl SubscriptionListParamsCurrency = "HNL"
	SubscriptionListParamsCurrencyHrk SubscriptionListParamsCurrency = "HRK"
	SubscriptionListParamsCurrencyHtg SubscriptionListParamsCurrency = "HTG"
	SubscriptionListParamsCurrencyHuf SubscriptionListParamsCurrency = "HUF"
	SubscriptionListParamsCurrencyIdr SubscriptionListParamsCurrency = "IDR"
	SubscriptionListParamsCurrencyIls SubscriptionListParamsCurrency = "ILS"
	SubscriptionListParamsCurrencyInr SubscriptionListParamsCurrency = "INR"
	SubscriptionListParamsCurrencyIqd SubscriptionListParamsCurrency = "IQD"
	SubscriptionListParamsCurrencyJmd SubscriptionListParamsCurrency = "JMD"
	SubscriptionListParamsCurrencyJod SubscriptionListParamsCurrency = "JOD"
	SubscriptionListParamsCurrencyJpy SubscriptionListParamsCurrency = "JPY"
	SubscriptionListParamsCurrencyKes SubscriptionListParamsCurrency = "KES"
	SubscriptionListParamsCurrencyKgs SubscriptionListParamsCurrency = "KGS"
	SubscriptionListParamsCurrencyKhr SubscriptionListParamsCurrency = "KHR"
	SubscriptionListParamsCurrencyKmf SubscriptionListParamsCurrency = "KMF"
	SubscriptionListParamsCurrencyKrw SubscriptionListParamsCurrency = "KRW"
	SubscriptionListParamsCurrencyKwd SubscriptionListParamsCurrency = "KWD"
	SubscriptionListParamsCurrencyKyd SubscriptionListParamsCurrency = "KYD"
	SubscriptionListParamsCurrencyKzt SubscriptionListParamsCurrency = "KZT"
	SubscriptionListParamsCurrencyLak SubscriptionListParamsCurrency = "LAK"
	SubscriptionListParamsCurrencyLbp SubscriptionListParamsCurrency = "LBP"
	SubscriptionListParamsCurrencyLkr SubscriptionListParamsCurrency = "LKR"
	SubscriptionListParamsCurrencyLrd SubscriptionListParamsCurrency = "LRD"
	SubscriptionListParamsCurrencyLsl SubscriptionListParamsCurrency = "LSL"
	SubscriptionListParamsCurrencyLyd SubscriptionListParamsCurrency = "LYD"
	SubscriptionListParamsCurrencyMad SubscriptionListParamsCurrency = "MAD"
	SubscriptionListParamsCurrencyMdl SubscriptionListParamsCurrency = "MDL"
	SubscriptionListParamsCurrencyMga SubscriptionListParamsCurrency = "MGA"
	SubscriptionListParamsCurrencyMkd SubscriptionListParamsCurrency = "MKD"
	SubscriptionListParamsCurrencyMmk SubscriptionListParamsCurrency = "MMK"
	SubscriptionListParamsCurrencyMnt SubscriptionListParamsCurrency = "MNT"
	SubscriptionListParamsCurrencyMop SubscriptionListParamsCurrency = "MOP"
	SubscriptionListParamsCurrencyMru SubscriptionListParamsCurrency = "MRU"
	SubscriptionListParamsCurrencyMur SubscriptionListParamsCurrency = "MUR"
	SubscriptionListParamsCurrencyMvr SubscriptionListParamsCurrency = "MVR"
	SubscriptionListParamsCurrencyMwk SubscriptionListParamsCurrency = "MWK"
	SubscriptionListParamsCurrencyMxn SubscriptionListParamsCurrency = "MXN"
	SubscriptionListParamsCurrencyMyr SubscriptionListParamsCurrency = "MYR"
	SubscriptionListParamsCurrencyMzn SubscriptionListParamsCurrency = "MZN"
	SubscriptionListParamsCurrencyNad SubscriptionListParamsCurrency = "NAD"
	SubscriptionListParamsCurrencyNgn SubscriptionListParamsCurrency = "NGN"
	SubscriptionListParamsCurrencyNio SubscriptionListParamsCurrency = "NIO"
	SubscriptionListParamsCurrencyNok SubscriptionListParamsCurrency = "NOK"
	SubscriptionListParamsCurrencyNpr SubscriptionListParamsCurrency = "NPR"
	SubscriptionListParamsCurrencyNzd SubscriptionListParamsCurrency = "NZD"
	SubscriptionListParamsCurrencyOmr SubscriptionListParamsCurrency = "OMR"
	SubscriptionListParamsCurrencyPab SubscriptionListParamsCurrency = "PAB"
	SubscriptionListParamsCurrencyPen SubscriptionListParamsCurrency = "PEN"
	SubscriptionListParamsCurrencyPgk SubscriptionListParamsCurrency = "PGK"
	SubscriptionListParamsCurrencyPhp SubscriptionListParamsCurrency = "PHP"
	SubscriptionListParamsCurrencyPkr SubscriptionListParamsCurrency = "PKR"
	SubscriptionListParamsCurrencyPln SubscriptionListParamsCurrency = "PLN"
	SubscriptionListParamsCurrencyPyg SubscriptionListParamsCurrency = "PYG"
	SubscriptionListParamsCurrencyQar SubscriptionListParamsCurrency = "QAR"
	SubscriptionListParamsCurrencyRon SubscriptionListParamsCurrency = "RON"
	SubscriptionListParamsCurrencyRsd SubscriptionListParamsCurrency = "RSD"
	SubscriptionListParamsCurrencyRub SubscriptionListParamsCurrency = "RUB"
	SubscriptionListParamsCurrencyRwf SubscriptionListParamsCurrency = "RWF"
	SubscriptionListParamsCurrencySar SubscriptionListParamsCurrency = "SAR"
	SubscriptionListParamsCurrencySbd SubscriptionListParamsCurrency = "SBD"
	SubscriptionListParamsCurrencyScr SubscriptionListParamsCurrency = "SCR"
	SubscriptionListParamsCurrencySek SubscriptionListParamsCurrency = "SEK"
	SubscriptionListParamsCurrencySgd SubscriptionListParamsCurrency = "SGD"
	SubscriptionListParamsCurrencyShp SubscriptionListParamsCurrency = "SHP"
	SubscriptionListParamsCurrencySle SubscriptionListParamsCurrency = "SLE"
	SubscriptionListParamsCurrencySll SubscriptionListParamsCurrency = "SLL"
	SubscriptionListParamsCurrencySos SubscriptionListParamsCurrency = "SOS"
	SubscriptionListParamsCurrencySrd SubscriptionListParamsCurrency = "SRD"
	SubscriptionListParamsCurrencySsp SubscriptionListParamsCurrency = "SSP"
	SubscriptionListParamsCurrencyStn SubscriptionListParamsCurrency = "STN"
	SubscriptionListParamsCurrencySvc SubscriptionListParamsCurrency = "SVC"
	SubscriptionListParamsCurrencySzl SubscriptionListParamsCurrency = "SZL"
	SubscriptionListParamsCurrencyThb SubscriptionListParamsCurrency = "THB"
	SubscriptionListParamsCurrencyTnd SubscriptionListParamsCurrency = "TND"
	SubscriptionListParamsCurrencyTop SubscriptionListParamsCurrency = "TOP"
	SubscriptionListParamsCurrencyTry SubscriptionListParamsCurrency = "TRY"
	SubscriptionListParamsCurrencyTtd SubscriptionListParamsCurrency = "TTD"
	SubscriptionListParamsCurrencyTwd SubscriptionListParamsCurrency = "TWD"
	SubscriptionListParamsCurrencyTzs SubscriptionListParamsCurrency = "TZS"
	SubscriptionListParamsCurrencyUah SubscriptionListParamsCurrency = "UAH"
	SubscriptionListParamsCurrencyUgx SubscriptionListParamsCurrency = "UGX"
	SubscriptionListParamsCurrencyUsd SubscriptionListParamsCurrency = "USD"
	SubscriptionListParamsCurrencyUyu SubscriptionListParamsCurrency = "UYU"
	SubscriptionListParamsCurrencyUzs SubscriptionListParamsCurrency = "UZS"
	SubscriptionListParamsCurrencyVes SubscriptionListParamsCurrency = "VES"
	SubscriptionListParamsCurrencyVnd SubscriptionListParamsCurrency = "VND"
	SubscriptionListParamsCurrencyVuv SubscriptionListParamsCurrency = "VUV"
	SubscriptionListParamsCurrencyWst SubscriptionListParamsCurrency = "WST"
	SubscriptionListParamsCurrencyXaf SubscriptionListParamsCurrency = "XAF"
	SubscriptionListParamsCurrencyXcd SubscriptionListParamsCurrency = "XCD"
	SubscriptionListParamsCurrencyXof SubscriptionListParamsCurrency = "XOF"
	SubscriptionListParamsCurrencyXpf SubscriptionListParamsCurrency = "XPF"
	SubscriptionListParamsCurrencyYer SubscriptionListParamsCurrency = "YER"
	SubscriptionListParamsCurrencyZar SubscriptionListParamsCurrency = "ZAR"
	SubscriptionListParamsCurrencyZmw SubscriptionListParamsCurrency = "ZMW"
)

func (r SubscriptionListParamsCurrency) IsKnown() bool {
	switch r {
	case SubscriptionListParamsCurrencyAed, SubscriptionListParamsCurrencyAll, SubscriptionListParamsCurrencyAmd, SubscriptionListParamsCurrencyAng, SubscriptionListParamsCurrencyAoa, SubscriptionListParamsCurrencyArs, SubscriptionListParamsCurrencyAud, SubscriptionListParamsCurrencyAwg, SubscriptionListParamsCurrencyAzn, SubscriptionListParamsCurrencyBam, SubscriptionListParamsCurrencyBbd, SubscriptionListParamsCurrencyBdt, SubscriptionListParamsCurrencyBgn, SubscriptionListParamsCurrencyBhd, SubscriptionListParamsCurrencyBif, SubscriptionListParamsCurrencyBmd, SubscriptionListParamsCurrencyBnd, SubscriptionListParamsCurrencyBob, SubscriptionListParamsCurrencyBrl, SubscriptionListParamsCurrencyBsd, SubscriptionListParamsCurrencyBwp, SubscriptionListParamsCurrencyByn, SubscriptionListParamsCurrencyBzd, SubscriptionListParamsCurrencyCad, SubscriptionListParamsCurrencyChf, SubscriptionListParamsCurrencyClp, SubscriptionListParamsCurrencyCny, SubscriptionListParamsCurrencyCop, SubscriptionListParamsCurrencyCrc, SubscriptionListParamsCurrencyCup, SubscriptionListParamsCurrencyCve, SubscriptionListParamsCurrencyCzk, SubscriptionListParamsCurrencyDjf, SubscriptionListParamsCurrencyDkk, SubscriptionListParamsCurrencyDop, SubscriptionListParamsCurrencyDzd, SubscriptionListParamsCurrencyEgp, SubscriptionListParamsCurrencyEtb, SubscriptionListParamsCurrencyEur, SubscriptionListParamsCurrencyFjd, SubscriptionListParamsCurrencyFkp, SubscriptionListParamsCurrencyGbp, SubscriptionListParamsCurrencyGel, SubscriptionListParamsCurrencyGhs, SubscriptionListParamsCurrencyGip, SubscriptionListParamsCurrencyGmd, SubscriptionListParamsCurrencyGnf, SubscriptionListParamsCurrencyGtq, SubscriptionListParamsCurrencyGyd, SubscriptionListParamsCurrencyHkd, SubscriptionListParamsCurrencyHnl, SubscriptionListParamsCurrencyHrk, SubscriptionListParamsCurrencyHtg, SubscriptionListParamsCurrencyHuf, SubscriptionListParamsCurrencyIdr, SubscriptionListParamsCurrencyIls, SubscriptionListParamsCurrencyInr, SubscriptionListParamsCurrencyIqd, SubscriptionListParamsCurrencyJmd, SubscriptionListParamsCurrencyJod, SubscriptionListParamsCurrencyJpy, SubscriptionListParamsCurrencyKes, SubscriptionListParamsCurrencyKgs, SubscriptionListParamsCurrencyKhr, SubscriptionListParamsCurrencyKmf, SubscriptionListParamsCurrencyKrw, SubscriptionListParamsCurrencyKwd, SubscriptionListParamsCurrencyKyd, SubscriptionListParamsCurrencyKzt, SubscriptionListParamsCurrencyLak, SubscriptionListParamsCurrencyLbp, SubscriptionListParamsCurrencyLkr, SubscriptionListParamsCurrencyLrd, SubscriptionListParamsCurrencyLsl, SubscriptionListParamsCurrencyLyd, SubscriptionListParamsCurrencyMad, SubscriptionListParamsCurrencyMdl, SubscriptionListParamsCurrencyMga, SubscriptionListParamsCurrencyMkd, SubscriptionListParamsCurrencyMmk, SubscriptionListParamsCurrencyMnt, SubscriptionListParamsCurrencyMop, SubscriptionListParamsCurrencyMru, SubscriptionListParamsCurrencyMur, SubscriptionListParamsCurrencyMvr, SubscriptionListParamsCurrencyMwk, SubscriptionListParamsCurrencyMxn, SubscriptionListParamsCurrencyMyr, SubscriptionListParamsCurrencyMzn, SubscriptionListParamsCurrencyNad, SubscriptionListParamsCurrencyNgn, SubscriptionListParamsCurrencyNio, SubscriptionListParamsCurrencyNok, SubscriptionListParamsCurrencyNpr, SubscriptionListParamsCurrencyNzd, SubscriptionListParamsCurrencyOmr, SubscriptionListParamsCurrencyPab, SubscriptionListParamsCurrencyPen, SubscriptionListParamsCurrencyPgk, SubscriptionListParamsCurrencyPhp, SubscriptionListParamsCurrencyPkr, SubscriptionListParamsCurrencyPln, SubscriptionListParamsCurrencyPyg, SubscriptionListParamsCurrencyQar, SubscriptionListParamsCurrencyRon, SubscriptionListParamsCurrencyRsd, SubscriptionListParamsCurrencyRub, SubscriptionListParamsCurrencyRwf, SubscriptionListParamsCurrencySar, SubscriptionListParamsCurrencySbd, SubscriptionListParamsCurrencyScr, SubscriptionListParamsCurrencySek, SubscriptionListParamsCurrencySgd, SubscriptionListParamsCurrencyShp, SubscriptionListParamsCurrencySle, SubscriptionListParamsCurrencySll, SubscriptionListParamsCurrencySos, SubscriptionListParamsCurrencySrd, SubscriptionListParamsCurrencySsp, SubscriptionListParamsCurrencyStn, SubscriptionListParamsCurrencySvc, SubscriptionListParamsCurrencySzl, SubscriptionListParamsCurrencyThb, SubscriptionListParamsCurrencyTnd, SubscriptionListParamsCurrencyTop, SubscriptionListParamsCurrencyTry, SubscriptionListParamsCurrencyTtd, SubscriptionListParamsCurrencyTwd, SubscriptionListParamsCurrencyTzs, SubscriptionListParamsCurrencyUah, SubscriptionListParamsCurrencyUgx, SubscriptionListParamsCurrencyUsd, SubscriptionListParamsCurrencyUyu, SubscriptionListParamsCurrencyUzs, SubscriptionListParamsCurrencyVes, SubscriptionListParamsCurrencyVnd, SubscriptionListParamsCurrencyVuv, SubscriptionListParamsCurrencyWst, SubscriptionListParamsCurrencyXaf, SubscriptionListParamsCurrencyXcd, SubscriptionListParamsCurrencyXof, SubscriptionListParamsCurrencyXpf, SubscriptionListParamsCurrencyYer, SubscriptionListParamsCurrencyZar, SubscriptionListParamsCurrencyZmw:
		return true
	}
	return false
}

// Unit of a duration count (e.g. license-key validity period).
type SubscriptionListParamsPaymentFrequencyInterval string

const (
	SubscriptionListParamsPaymentFrequencyIntervalDay   SubscriptionListParamsPaymentFrequencyInterval = "Day"
	SubscriptionListParamsPaymentFrequencyIntervalWeek  SubscriptionListParamsPaymentFrequencyInterval = "Week"
	SubscriptionListParamsPaymentFrequencyIntervalMonth SubscriptionListParamsPaymentFrequencyInterval = "Month"
	SubscriptionListParamsPaymentFrequencyIntervalYear  SubscriptionListParamsPaymentFrequencyInterval = "Year"
)

func (r SubscriptionListParamsPaymentFrequencyInterval) IsKnown() bool {
	switch r {
	case SubscriptionListParamsPaymentFrequencyIntervalDay, SubscriptionListParamsPaymentFrequencyIntervalWeek, SubscriptionListParamsPaymentFrequencyIntervalMonth, SubscriptionListParamsPaymentFrequencyIntervalYear:
		return true
	}
	return false
}

// The field that sets the order of the list. The default is `created_at`. `amount`
// compares `recurring_pre_tax_amount`, and it needs a `currency` filter.
// Subscriptions with the same value are in `created_at` order, then in
// `subscription_id` order. These orders also follow `sort_order`.
type SubscriptionListParamsSortBy string

const (
	SubscriptionListParamsSortByCreatedAt       SubscriptionListParamsSortBy = "created_at"
	SubscriptionListParamsSortByNextBillingDate SubscriptionListParamsSortBy = "next_billing_date"
	SubscriptionListParamsSortByAmount          SubscriptionListParamsSortBy = "amount"
)

func (r SubscriptionListParamsSortBy) IsKnown() bool {
	switch r {
	case SubscriptionListParamsSortByCreatedAt, SubscriptionListParamsSortByNextBillingDate, SubscriptionListParamsSortByAmount:
		return true
	}
	return false
}

// The direction of the sort. The default is `desc`.
type SubscriptionListParamsSortOrder string

const (
	SubscriptionListParamsSortOrderAsc  SubscriptionListParamsSortOrder = "asc"
	SubscriptionListParamsSortOrderDesc SubscriptionListParamsSortOrder = "desc"
)

func (r SubscriptionListParamsSortOrder) IsKnown() bool {
	switch r {
	case SubscriptionListParamsSortOrderAsc, SubscriptionListParamsSortOrderDesc:
		return true
	}
	return false
}

// Filter by status
type SubscriptionListParamsStatus string

const (
	SubscriptionListParamsStatusPending   SubscriptionListParamsStatus = "pending"
	SubscriptionListParamsStatusActive    SubscriptionListParamsStatus = "active"
	SubscriptionListParamsStatusOnHold    SubscriptionListParamsStatus = "on_hold"
	SubscriptionListParamsStatusPaused    SubscriptionListParamsStatus = "paused"
	SubscriptionListParamsStatusCancelled SubscriptionListParamsStatus = "cancelled"
	SubscriptionListParamsStatusFailed    SubscriptionListParamsStatus = "failed"
	SubscriptionListParamsStatusExpired   SubscriptionListParamsStatus = "expired"
	SubscriptionListParamsStatusPastDue   SubscriptionListParamsStatus = "past_due"
)

func (r SubscriptionListParamsStatus) IsKnown() bool {
	switch r {
	case SubscriptionListParamsStatusPending, SubscriptionListParamsStatusActive, SubscriptionListParamsStatusOnHold, SubscriptionListParamsStatusPaused, SubscriptionListParamsStatusCancelled, SubscriptionListParamsStatusFailed, SubscriptionListParamsStatusExpired, SubscriptionListParamsStatusPastDue:
		return true
	}
	return false
}

type SubscriptionChangePlanParams struct {
	UpdateSubscriptionPlanReq UpdateSubscriptionPlanReqParam `json:"update_subscription_plan_req" api:"required"`
}

func (r SubscriptionChangePlanParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.UpdateSubscriptionPlanReq)
}

type SubscriptionChargeParams struct {
	// The product price. Represented in the lowest denomination of the currency (e.g.,
	// cents for USD). For example, to charge $1.00, pass `100`.
	ProductPrice param.Field[int64] `json:"product_price" api:"required"`
	// Whether adaptive currency fees should be included in the product_price (true) or
	// added on top (false). This field is ignored if adaptive pricing is not enabled
	// for the business.
	AdaptiveCurrencyFeesInclusive param.Field[bool] `json:"adaptive_currency_fees_inclusive"`
	// Specify how customer balance is used for the payment
	CustomerBalanceConfig param.Field[SubscriptionChargeParamsCustomerBalanceConfig] `json:"customer_balance_config"`
	// Metadata for the payment. If not passed, the metadata of the subscription will
	// be taken
	Metadata param.Field[MetadataParam] `json:"metadata"`
	// Optional currency of the product price. If not specified, defaults to the
	// currency of the product.
	ProductCurrency param.Field[Currency] `json:"product_currency"`
	// Optional product description override for billing and line items. If not
	// specified, the stored description of the product will be used.
	ProductDescription param.Field[string] `json:"product_description"`
}

func (r SubscriptionChargeParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Specify how customer balance is used for the payment
type SubscriptionChargeParamsCustomerBalanceConfig struct {
	// Allows Customer Credit to be purchased to settle payments
	AllowCustomerCreditsPurchase param.Field[bool] `json:"allow_customer_credits_purchase"`
	// Allows Customer Credit Balance to be used to settle payments
	AllowCustomerCreditsUsage param.Field[bool] `json:"allow_customer_credits_usage"`
}

func (r SubscriptionChargeParamsCustomerBalanceConfig) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type SubscriptionPreviewChangePlanParams struct {
	UpdateSubscriptionPlanReq UpdateSubscriptionPlanReqParam `json:"update_subscription_plan_req" api:"required"`
}

func (r SubscriptionPreviewChangePlanParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.UpdateSubscriptionPlanReq)
}

type SubscriptionGetUsageHistoryParams struct {
	// Filter by end date (inclusive)
	EndDate param.Field[time.Time] `query:"end_date" format:"date-time"`
	// Filter by specific meter ID
	MeterID param.Field[string] `query:"meter_id"`
	// Page number (default: 0)
	PageNumber param.Field[int64] `query:"page_number"`
	// Page size (default: 10, max: 100)
	PageSize param.Field[int64] `query:"page_size"`
	// Filter by start date (inclusive)
	StartDate param.Field[time.Time] `query:"start_date" format:"date-time"`
}

// URLQuery serializes [SubscriptionGetUsageHistoryParams]'s query parameters as
// `url.Values`.
func (r SubscriptionGetUsageHistoryParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type SubscriptionStartTrialParams struct {
	CollectionMethod param.Field[CollectionMethod] `json:"collection_method" api:"required"`
	Currency         param.Field[Currency]         `json:"currency" api:"required"`
	CustomerID       param.Field[string]           `json:"customer_id" api:"required"`
	// A recurring product.
	ProductID param.Field[string] `json:"product_id" api:"required"`
	// The billing address of an invoice request.
	BillingAddress param.Field[SubscriptionStartTrialParamsBillingAddress] `json:"billing_address"`
	// A saved card of the customer. Automatic charge needs it.
	PaymentMethodID param.Field[string] `json:"payment_method_id"`
	// The terms of the trial fee invoice and of the invoices after the trial.
	PaymentTerms param.Field[SubscriptionStartTrialParamsPaymentTermsUnion] `json:"payment_terms"`
	Quantity     param.Field[int64]                                         `json:"quantity"`
	// `true` keeps each renewal draft for review before it finalises.
	ReviewRequired param.Field[bool]   `json:"review_required"`
	TaxID          param.Field[string] `json:"tax_id"`
	// 1 to 730 days. When this is not set, the product trial applies and the trial
	// misuse check runs.
	TrialPeriodDays param.Field[int64]  `json:"trial_period_days"`
	IdempotencyKey  param.Field[string] `header:"Idempotency-Key"`
}

func (r SubscriptionStartTrialParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The billing address of an invoice request.
type SubscriptionStartTrialParamsBillingAddress struct {
	// Two-letter ISO country code (ISO 3166-1 alpha-2)
	Country param.Field[CountryCode] `json:"country" api:"required"`
	City    param.Field[string]      `json:"city"`
	State   param.Field[string]      `json:"state"`
	Street  param.Field[string]      `json:"street"`
	Zipcode param.Field[string]      `json:"zipcode"`
}

func (r SubscriptionStartTrialParamsBillingAddress) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The terms of the trial fee invoice and of the invoices after the trial.
type SubscriptionStartTrialParamsPaymentTerms struct {
	Type param.Field[SubscriptionStartTrialParamsPaymentTermsType] `json:"type" api:"required"`
	Days param.Field[int64]                                        `json:"days"`
}

func (r SubscriptionStartTrialParamsPaymentTerms) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r SubscriptionStartTrialParamsPaymentTerms) implementsSubscriptionStartTrialParamsPaymentTermsUnion() {
}

// The terms of the trial fee invoice and of the invoices after the trial.
//
// Satisfied by [SubscriptionStartTrialParamsPaymentTermsDueOnReceipt],
// [SubscriptionStartTrialParamsPaymentTermsNet],
// [SubscriptionStartTrialParamsPaymentTerms].
type SubscriptionStartTrialParamsPaymentTermsUnion interface {
	implementsSubscriptionStartTrialParamsPaymentTermsUnion()
}

type SubscriptionStartTrialParamsPaymentTermsDueOnReceipt struct {
	Type param.Field[SubscriptionStartTrialParamsPaymentTermsDueOnReceiptType] `json:"type" api:"required"`
}

func (r SubscriptionStartTrialParamsPaymentTermsDueOnReceipt) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r SubscriptionStartTrialParamsPaymentTermsDueOnReceipt) implementsSubscriptionStartTrialParamsPaymentTermsUnion() {
}

type SubscriptionStartTrialParamsPaymentTermsDueOnReceiptType string

const (
	SubscriptionStartTrialParamsPaymentTermsDueOnReceiptTypeDueOnReceipt SubscriptionStartTrialParamsPaymentTermsDueOnReceiptType = "due_on_receipt"
)

func (r SubscriptionStartTrialParamsPaymentTermsDueOnReceiptType) IsKnown() bool {
	switch r {
	case SubscriptionStartTrialParamsPaymentTermsDueOnReceiptTypeDueOnReceipt:
		return true
	}
	return false
}

type SubscriptionStartTrialParamsPaymentTermsNet struct {
	Days param.Field[int64]                                           `json:"days" api:"required"`
	Type param.Field[SubscriptionStartTrialParamsPaymentTermsNetType] `json:"type" api:"required"`
}

func (r SubscriptionStartTrialParamsPaymentTermsNet) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r SubscriptionStartTrialParamsPaymentTermsNet) implementsSubscriptionStartTrialParamsPaymentTermsUnion() {
}

type SubscriptionStartTrialParamsPaymentTermsNetType string

const (
	SubscriptionStartTrialParamsPaymentTermsNetTypeNet SubscriptionStartTrialParamsPaymentTermsNetType = "net"
)

func (r SubscriptionStartTrialParamsPaymentTermsNetType) IsKnown() bool {
	switch r {
	case SubscriptionStartTrialParamsPaymentTermsNetTypeNet:
		return true
	}
	return false
}

type SubscriptionStartTrialParamsPaymentTermsType string

const (
	SubscriptionStartTrialParamsPaymentTermsTypeDueOnReceipt SubscriptionStartTrialParamsPaymentTermsType = "due_on_receipt"
	SubscriptionStartTrialParamsPaymentTermsTypeNet          SubscriptionStartTrialParamsPaymentTermsType = "net"
)

func (r SubscriptionStartTrialParamsPaymentTermsType) IsKnown() bool {
	switch r {
	case SubscriptionStartTrialParamsPaymentTermsTypeDueOnReceipt, SubscriptionStartTrialParamsPaymentTermsTypeNet:
		return true
	}
	return false
}

type SubscriptionUpdatePaymentMethodParams struct {
	PaymentMethod SubscriptionUpdatePaymentMethodParamsPaymentMethodUnion `json:"payment_method" api:"required"`
}

func (r SubscriptionUpdatePaymentMethodParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.PaymentMethod)
}

type SubscriptionUpdatePaymentMethodParamsPaymentMethod struct {
	Type                      param.Field[SubscriptionUpdatePaymentMethodParamsPaymentMethodType] `json:"type" api:"required"`
	AllowedPaymentMethodTypes param.Field[interface{}]                                            `json:"allowed_payment_method_types"`
	PaymentMethodID           param.Field[string]                                                 `json:"payment_method_id"`
	ReturnURL                 param.Field[string]                                                 `json:"return_url"`
}

func (r SubscriptionUpdatePaymentMethodParamsPaymentMethod) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r SubscriptionUpdatePaymentMethodParamsPaymentMethod) implementsSubscriptionUpdatePaymentMethodParamsPaymentMethodUnion() {
}

// Satisfied by [SubscriptionUpdatePaymentMethodParamsPaymentMethodNew],
// [SubscriptionUpdatePaymentMethodParamsPaymentMethodExisting],
// [SubscriptionUpdatePaymentMethodParamsPaymentMethod].
type SubscriptionUpdatePaymentMethodParamsPaymentMethodUnion interface {
	implementsSubscriptionUpdatePaymentMethodParamsPaymentMethodUnion()
}

type SubscriptionUpdatePaymentMethodParamsPaymentMethodNew struct {
	Type param.Field[SubscriptionUpdatePaymentMethodParamsPaymentMethodNewType] `json:"type" api:"required"`
	// List of payment methods allowed during checkout.
	//
	// Customers will **never** see payment methods that are **not** in this list.
	// However, adding a method here **does not guarantee** customers will see it.
	// Availability still depends on other factors (e.g., customer location, merchant
	// settings).
	AllowedPaymentMethodTypes param.Field[[]PaymentMethodTypes] `json:"allowed_payment_method_types"`
	ReturnURL                 param.Field[string]               `json:"return_url"`
}

func (r SubscriptionUpdatePaymentMethodParamsPaymentMethodNew) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r SubscriptionUpdatePaymentMethodParamsPaymentMethodNew) implementsSubscriptionUpdatePaymentMethodParamsPaymentMethodUnion() {
}

type SubscriptionUpdatePaymentMethodParamsPaymentMethodNewType string

const (
	SubscriptionUpdatePaymentMethodParamsPaymentMethodNewTypeNew SubscriptionUpdatePaymentMethodParamsPaymentMethodNewType = "new"
)

func (r SubscriptionUpdatePaymentMethodParamsPaymentMethodNewType) IsKnown() bool {
	switch r {
	case SubscriptionUpdatePaymentMethodParamsPaymentMethodNewTypeNew:
		return true
	}
	return false
}

type SubscriptionUpdatePaymentMethodParamsPaymentMethodExisting struct {
	PaymentMethodID param.Field[string]                                                         `json:"payment_method_id" api:"required"`
	Type            param.Field[SubscriptionUpdatePaymentMethodParamsPaymentMethodExistingType] `json:"type" api:"required"`
}

func (r SubscriptionUpdatePaymentMethodParamsPaymentMethodExisting) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r SubscriptionUpdatePaymentMethodParamsPaymentMethodExisting) implementsSubscriptionUpdatePaymentMethodParamsPaymentMethodUnion() {
}

type SubscriptionUpdatePaymentMethodParamsPaymentMethodExistingType string

const (
	SubscriptionUpdatePaymentMethodParamsPaymentMethodExistingTypeExisting SubscriptionUpdatePaymentMethodParamsPaymentMethodExistingType = "existing"
)

func (r SubscriptionUpdatePaymentMethodParamsPaymentMethodExistingType) IsKnown() bool {
	switch r {
	case SubscriptionUpdatePaymentMethodParamsPaymentMethodExistingTypeExisting:
		return true
	}
	return false
}

type SubscriptionUpdatePaymentMethodParamsPaymentMethodType string

const (
	SubscriptionUpdatePaymentMethodParamsPaymentMethodTypeNew      SubscriptionUpdatePaymentMethodParamsPaymentMethodType = "new"
	SubscriptionUpdatePaymentMethodParamsPaymentMethodTypeExisting SubscriptionUpdatePaymentMethodParamsPaymentMethodType = "existing"
)

func (r SubscriptionUpdatePaymentMethodParamsPaymentMethodType) IsKnown() bool {
	switch r {
	case SubscriptionUpdatePaymentMethodParamsPaymentMethodTypeNew, SubscriptionUpdatePaymentMethodParamsPaymentMethodTypeExisting:
		return true
	}
	return false
}
