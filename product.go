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

// ProductService contains methods and other services that help with interacting
// with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewProductService] method instead.
type ProductService struct {
	Options         []option.RequestOption
	Translations    *ProductTranslationService
	Images          *ProductImageService
	ShortLinks      *ProductShortLinkService
	LocalizedPrices *ProductLocalizedPriceService
}

// NewProductService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewProductService(opts ...option.RequestOption) (r *ProductService) {
	r = &ProductService{}
	r.Options = opts
	r.Translations = NewProductTranslationService(opts...)
	r.Images = NewProductImageService(opts...)
	r.ShortLinks = NewProductShortLinkService(opts...)
	r.LocalizedPrices = NewProductLocalizedPriceService(opts...)
	return
}

func (r *ProductService) New(ctx context.Context, body ProductNewParams, opts ...option.RequestOption) (res *Product, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "products"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

func (r *ProductService) Get(ctx context.Context, id string, query ProductGetParams, opts ...option.RequestOption) (res *Product, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("products/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

func (r *ProductService) Update(ctx context.Context, id string, body ProductUpdateParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return err
	}
	path := fmt.Sprintf("products/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, nil, opts...)
	return err
}

func (r *ProductService) List(ctx context.Context, query ProductListParams, opts ...option.RequestOption) (res *pagination.DefaultPageNumberPagination[ProductListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "products"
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

func (r *ProductService) ListAutoPaging(ctx context.Context, query ProductListParams, opts ...option.RequestOption) *pagination.DefaultPageNumberPaginationAutoPager[ProductListResponse] {
	return pagination.NewDefaultPageNumberPaginationAutoPager(r.List(ctx, query, opts...))
}

func (r *ProductService) Archive(ctx context.Context, id string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return err
	}
	path := fmt.Sprintf("products/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

func (r *ProductService) Unarchive(ctx context.Context, id string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return err
	}
	path := fmt.Sprintf("products/%s/unarchive", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, nil, opts...)
	return err
}

func (r *ProductService) UpdateFiles(ctx context.Context, id string, body ProductUpdateFilesParams, opts ...option.RequestOption) (res *ProductUpdateFilesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("products/%s/files", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

type AddMeterToPrice struct {
	MeterID string `json:"meter_id" api:"required"`
	// Optional credit entitlement ID to link this meter to for credit-based billing
	CreditEntitlementID string `json:"credit_entitlement_id" api:"nullable"`
	// Meter description. Will ignored on Request, but will be shown in response
	Description   string `json:"description" api:"nullable"`
	FreeThreshold int64  `json:"free_threshold" api:"nullable"`
	// Meter measurement unit. Will ignored on Request, but will be shown in response
	MeasurementUnit string `json:"measurement_unit" api:"nullable"`
	// Number of meter units that equal one credit. Required when credit_entitlement_id
	// is set.
	MeterUnitsPerCredit string `json:"meter_units_per_credit" api:"nullable"`
	// Meter name. Will ignored on Request, but will be shown in response
	Name string `json:"name" api:"nullable"`
	// The price per unit in lowest denomination. Must be greater than zero. Supports
	// up to 5 digits before decimal point and 12 decimal places.
	PricePerUnit string              `json:"price_per_unit" api:"nullable"`
	JSON         addMeterToPriceJSON `json:"-"`
}

// addMeterToPriceJSON contains the JSON metadata for the struct [AddMeterToPrice]
type addMeterToPriceJSON struct {
	MeterID             apijson.Field
	CreditEntitlementID apijson.Field
	Description         apijson.Field
	FreeThreshold       apijson.Field
	MeasurementUnit     apijson.Field
	MeterUnitsPerCredit apijson.Field
	Name                apijson.Field
	PricePerUnit        apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *AddMeterToPrice) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r addMeterToPriceJSON) RawJSON() string {
	return r.raw
}

type AddMeterToPriceParam struct {
	MeterID param.Field[string] `json:"meter_id" api:"required"`
	// Optional credit entitlement ID to link this meter to for credit-based billing
	CreditEntitlementID param.Field[string] `json:"credit_entitlement_id"`
	// Meter description. Will ignored on Request, but will be shown in response
	Description   param.Field[string] `json:"description"`
	FreeThreshold param.Field[int64]  `json:"free_threshold"`
	// Meter measurement unit. Will ignored on Request, but will be shown in response
	MeasurementUnit param.Field[string] `json:"measurement_unit"`
	// Number of meter units that equal one credit. Required when credit_entitlement_id
	// is set.
	MeterUnitsPerCredit param.Field[string] `json:"meter_units_per_credit"`
	// Meter name. Will ignored on Request, but will be shown in response
	Name param.Field[string] `json:"name"`
	// The price per unit in lowest denomination. Must be greater than zero. Supports
	// up to 5 digits before decimal point and 12 decimal places.
	PricePerUnit param.Field[string] `json:"price_per_unit"`
}

func (r AddMeterToPriceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Request struct for attaching a credit entitlement to a product
type AttachCreditEntitlementParam struct {
	// ID of the credit entitlement to attach
	CreditEntitlementID param.Field[string] `json:"credit_entitlement_id" api:"required"`
	// Number of credits to grant when this product is purchased
	CreditsAmount param.Field[string] `json:"credits_amount" api:"required"`
	// Auto top-up defaults. A new subscription copies them. Null turns auto top-up
	// off.
	AutoTopUp param.Field[AutoTopUpRequestParam] `json:"auto_top_up"`
	// Currency for credit-related pricing
	Currency param.Field[Currency] `json:"currency"`
	// Number of days after which credits expire
	ExpiresAfterDays param.Field[int64] `json:"expires_after_days"`
	// When true, the unused subscription credits expire at the next renewal or plan
	// change, in the same step that grants the new credits. Do not set it with
	// `expires_after_days`. Only for a subscription product. With `trial_credits`,
	// `trial_credits_expire_after_trial` must be true. A subscription copies this
	// value when it starts. When the subscription ends, the unused credits of its last
	// allocation stay.
	ExpiresAtRenewal param.Field[bool] `json:"expires_at_renewal"`
	// Balance threshold percentage for low balance notifications (0-100)
	LowBalanceThresholdPercent param.Field[int64] `json:"low_balance_threshold_percent"`
	// Maximum number of rollover cycles allowed
	MaxRolloverCount param.Field[int64] `json:"max_rollover_count"`
	// Controls how overage is handled at billing cycle end.
	OverageBehavior param.Field[CbbOverageBehavior] `json:"overage_behavior"`
	// Whether overage usage is allowed beyond credit balance
	OverageEnabled param.Field[bool] `json:"overage_enabled"`
	// Maximum amount of overage allowed
	OverageLimit param.Field[string] `json:"overage_limit"`
	// Price per credit unit for purchasing additional credits
	PricePerUnit param.Field[string] `json:"price_per_unit"`
	// Proration behavior for credit grants during plan changes
	ProrationBehavior param.Field[CbbProrationBehavior] `json:"proration_behavior"`
	// Whether unused credits can roll over to the next billing period
	RolloverEnabled param.Field[bool] `json:"rollover_enabled"`
	// Percentage of unused credits that can roll over (0-100)
	RolloverPercentage param.Field[int64] `json:"rollover_percentage"`
	// Number of timeframe units for rollover window
	RolloverTimeframeCount param.Field[int64] `json:"rollover_timeframe_count"`
	// Time interval for rollover window (day, week, month, year)
	RolloverTimeframeInterval param.Field[TimeInterval] `json:"rollover_timeframe_interval"`
	// Credits granted during trial period
	TrialCredits param.Field[string] `json:"trial_credits"`
	// Whether trial credits expire when trial ends
	TrialCreditsExpireAfterTrial param.Field[bool] `json:"trial_credits_expire_after_trial"`
}

func (r AttachCreditEntitlementParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Request struct for attaching an entitlement to a product.
//
// Mirrors the `credit_entitlements` attach shape — every "attach something to a
// product" array takes objects, not bare IDs. Uniform shape leaves room for
// per-attachment settings later without another API break.
type AttachProductEntitlementParam struct {
	// ID of the entitlement to attach to the product
	EntitlementID param.Field[string] `json:"entitlement_id" api:"required"`
}

func (r AttachProductEntitlementParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CbbProrationBehavior string

const (
	CbbProrationBehaviorProrate   CbbProrationBehavior = "prorate"
	CbbProrationBehaviorNoProrate CbbProrationBehavior = "no_prorate"
)

func (r CbbProrationBehavior) IsKnown() bool {
	switch r {
	case CbbProrationBehaviorProrate, CbbProrationBehaviorNoProrate:
		return true
	}
	return false
}

// Response struct for credit entitlement mapping
type CreditEntitlementMappingResponse struct {
	// Unique ID of this mapping
	ID string `json:"id" api:"required" format:"uuid"`
	// Auto top-up defaults of the credit entitlement.
	AutoTopUp AutoTopUpResponse `json:"auto_top_up" api:"required"`
	// ID of the credit entitlement
	CreditEntitlementID string `json:"credit_entitlement_id" api:"required"`
	// Name of the credit entitlement
	CreditEntitlementName string `json:"credit_entitlement_name" api:"required"`
	// Unit label for the credit entitlement
	CreditEntitlementUnit string `json:"credit_entitlement_unit" api:"required"`
	// Number of credits granted
	CreditsAmount string `json:"credits_amount" api:"required"`
	// Whether the unused subscription credits expire at the next renewal or plan
	// change
	ExpiresAtRenewal bool `json:"expires_at_renewal" api:"required"`
	// Controls how overage is handled at billing cycle end.
	OverageBehavior CbbOverageBehavior `json:"overage_behavior" api:"required"`
	// Whether overage is enabled
	OverageEnabled bool `json:"overage_enabled" api:"required"`
	// Proration behavior for credit grants during plan changes
	ProrationBehavior CbbProrationBehavior `json:"proration_behavior" api:"required"`
	// Whether rollover is enabled
	RolloverEnabled bool `json:"rollover_enabled" api:"required"`
	// Whether trial credits expire after trial
	TrialCreditsExpireAfterTrial bool `json:"trial_credits_expire_after_trial" api:"required"`
	// Currency
	Currency Currency `json:"currency" api:"nullable"`
	// Days until credits expire
	ExpiresAfterDays int64 `json:"expires_after_days" api:"nullable"`
	// Low balance threshold percentage
	LowBalanceThresholdPercent int64 `json:"low_balance_threshold_percent" api:"nullable"`
	// Maximum rollover cycles
	MaxRolloverCount int64 `json:"max_rollover_count" api:"nullable"`
	// Overage limit
	OverageLimit string `json:"overage_limit" api:"nullable"`
	// Price per unit
	PricePerUnit string `json:"price_per_unit" api:"nullable"`
	// Rollover percentage
	RolloverPercentage int64 `json:"rollover_percentage" api:"nullable"`
	// Rollover timeframe count
	RolloverTimeframeCount int64 `json:"rollover_timeframe_count" api:"nullable"`
	// Rollover timeframe interval
	RolloverTimeframeInterval TimeInterval `json:"rollover_timeframe_interval" api:"nullable"`
	// Trial credits
	TrialCredits string                               `json:"trial_credits" api:"nullable"`
	JSON         creditEntitlementMappingResponseJSON `json:"-"`
}

// creditEntitlementMappingResponseJSON contains the JSON metadata for the struct
// [CreditEntitlementMappingResponse]
type creditEntitlementMappingResponseJSON struct {
	ID                           apijson.Field
	AutoTopUp                    apijson.Field
	CreditEntitlementID          apijson.Field
	CreditEntitlementName        apijson.Field
	CreditEntitlementUnit        apijson.Field
	CreditsAmount                apijson.Field
	ExpiresAtRenewal             apijson.Field
	OverageBehavior              apijson.Field
	OverageEnabled               apijson.Field
	ProrationBehavior            apijson.Field
	RolloverEnabled              apijson.Field
	TrialCreditsExpireAfterTrial apijson.Field
	Currency                     apijson.Field
	ExpiresAfterDays             apijson.Field
	LowBalanceThresholdPercent   apijson.Field
	MaxRolloverCount             apijson.Field
	OverageLimit                 apijson.Field
	PricePerUnit                 apijson.Field
	RolloverPercentage           apijson.Field
	RolloverTimeframeCount       apijson.Field
	RolloverTimeframeInterval    apijson.Field
	TrialCredits                 apijson.Field
	raw                          string
	ExtraFields                  map[string]apijson.Field
}

func (r *CreditEntitlementMappingResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditEntitlementMappingResponseJSON) RawJSON() string {
	return r.raw
}

// Digital-product-delivery payload, present on grants for `digital_files`
// entitlements. Each file carries a short-lived presigned download URL.
type DigitalProductDelivery struct {
	// One entry per attached file.
	Files []DigitalProductDeliveryFile `json:"files" api:"required"`
	// Optional external URL, passed through from the entitlement configuration.
	ExternalURL string `json:"external_url" api:"nullable"`
	// Optional human-readable delivery instructions, passed through from the
	// entitlement configuration.
	Instructions string                     `json:"instructions" api:"nullable"`
	JSON         digitalProductDeliveryJSON `json:"-"`
}

// digitalProductDeliveryJSON contains the JSON metadata for the struct
// [DigitalProductDelivery]
type digitalProductDeliveryJSON struct {
	Files        apijson.Field
	ExternalURL  apijson.Field
	Instructions apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *DigitalProductDelivery) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r digitalProductDeliveryJSON) RawJSON() string {
	return r.raw
}

// One file in a digital-product delivery payload.
type DigitalProductDeliveryFile struct {
	// Short-lived presigned URL for downloading the file.
	DownloadURL string `json:"download_url" api:"required"`
	// Seconds until `download_url` expires.
	ExpiresIn int64 `json:"expires_in" api:"required"`
	// Identifier of the attached file.
	FileID string `json:"file_id" api:"required"`
	// Original filename of the attached file.
	Filename string `json:"filename" api:"required"`
	// Optional content-type declared at upload.
	ContentType string `json:"content_type" api:"nullable"`
	// Optional size of the file in bytes.
	FileSize int64                          `json:"file_size" api:"nullable"`
	JSON     digitalProductDeliveryFileJSON `json:"-"`
}

// digitalProductDeliveryFileJSON contains the JSON metadata for the struct
// [DigitalProductDeliveryFile]
type digitalProductDeliveryFileJSON struct {
	DownloadURL apijson.Field
	ExpiresIn   apijson.Field
	FileID      apijson.Field
	Filename    apijson.Field
	ContentType apijson.Field
	FileSize    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DigitalProductDeliveryFile) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r digitalProductDeliveryFileJSON) RawJSON() string {
	return r.raw
}

type LicenseKeyDuration struct {
	Count int64 `json:"count" api:"required"`
	// Unit of a duration count (e.g. license-key validity period).
	Interval TimeInterval           `json:"interval" api:"required"`
	JSON     licenseKeyDurationJSON `json:"-"`
}

// licenseKeyDurationJSON contains the JSON metadata for the struct
// [LicenseKeyDuration]
type licenseKeyDurationJSON struct {
	Count       apijson.Field
	Interval    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *LicenseKeyDuration) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r licenseKeyDurationJSON) RawJSON() string {
	return r.raw
}

type LicenseKeyDurationParam struct {
	Count param.Field[int64] `json:"count" api:"required"`
	// Unit of a duration count (e.g. license-key validity period).
	Interval param.Field[TimeInterval] `json:"interval" api:"required"`
}

func (r LicenseKeyDurationParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// One-time price details.
type Price struct {
	// The currency in which the payment is made.
	Currency Currency  `json:"currency" api:"required"`
	Type     PriceType `json:"type" api:"required"`
	// Deprecated: use `discount_bps` instead.
	//
	// Discount applied to the price, represented as a percentage (0 to 100). A
	// response rounds this value to the nearest whole percent. Defaults to `0`.
	//
	// Deprecated: deprecated
	Discount int64 `json:"discount"`
	// Discount applied to the price, in basis points. 100 basis points make one
	// percent, so `1250` is a discount of 12.5%.
	//
	// Use this field for a discount with a fraction of a percent. A request that sends
	// this field ignores `discount`. A value of `0` gives no discount.
	DiscountBps int64 `json:"discount_bps" api:"nullable"`
	// The fixed payment amount. Represented in the lowest denomination of the currency
	// (e.g., cents for USD). For example, to charge $1.00, pass `100`.
	FixedPrice int64 `json:"fixed_price"`
	// This field can have the runtime type of [[]AddMeterToPrice].
	Meters interface{} `json:"meters"`
	// Indicates whether the customer can pay any amount they choose. If set to `true`,
	// the [`price`](Self::price) field is the minimum amount.
	PayWhatYouWant bool `json:"pay_what_you_want"`
	// Number of `payment_frequency_interval` units between two charges. This field
	// sets the billing cycle. For example, `1` with a `payment_frequency_interval` of
	// `month` charges the customer every month.
	PaymentFrequencyCount int64 `json:"payment_frequency_count"`
	// The time unit of the billing cycle (e.g., day, month, year). Use it with
	// `payment_frequency_count`.
	PaymentFrequencyInterval TimeInterval `json:"payment_frequency_interval"`
	// The payment amount, in the smallest denomination of the currency (e.g., cents
	// for USD). For example, to charge $1.00, pass `100`.
	//
	// If [`pay_what_you_want`](Self::pay_what_you_want) is set to `true`, this field
	// represents the **minimum** amount the customer must pay.
	Price int64 `json:"price"`
	// Opts this price in to purchasing power parity. The business must also enable
	// purchasing power parity. The discount percentage per country is always
	// business-wide. Defaults to `false`.
	PurchasingPowerParity bool `json:"purchasing_power_parity"`
	// Number of `subscription_period_interval` units for the total duration of the
	// subscription. This field does not set the billing cycle. Use
	// `payment_frequency_count` for the billing cycle. When this period ends, the
	// subscription expires. Dodo Payments does not start a new billing cycle after the
	// subscription expires. Dodo Payments can still retry a failed payment for an
	// earlier billing cycle.
	//
	// For a subscription that renews until the customer cancels it, set this to `20`
	// with a `subscription_period_interval` of `year`. This is the recommended value
	// and also the maximum. The subscription expires after 20 years if the customer
	// does not cancel it before then.
	//
	// For example, a monthly plan uses a `payment_frequency_count` of `1`, a
	// `payment_frequency_interval` of `month`, and a subscription period of `20`
	// `year`. Do not set the subscription period to `1` `month` for a monthly plan:
	// the subscription then expires after one month.
	SubscriptionPeriodCount int64 `json:"subscription_period_count"`
	// The time unit of the total subscription duration (e.g., day, month, year). Use
	// it with `subscription_period_count`. The recommended value is `year`, with a
	// `subscription_period_count` of `20`.
	SubscriptionPeriodInterval TimeInterval `json:"subscription_period_interval"`
	// A suggested price for the user to pay. This value is only considered if
	// [`pay_what_you_want`](Self::pay_what_you_want) is `true`. Otherwise, it is
	// ignored.
	SuggestedPrice int64 `json:"suggested_price" api:"nullable"`
	// Indicates if the price is tax inclusive.
	TaxInclusive bool `json:"tax_inclusive" api:"nullable"`
	// Amount charged today for a paid trial, in the price currency's minor units.
	// Requires `trial_period_days > 0`. Omit or null for a free trial (the default).
	TrialAmount int64 `json:"trial_amount" api:"nullable"`
	// Whether discount codes reduce the trial charge. Defaults to false. Only
	// meaningful when a paid trial is configured.
	TrialApplyDiscounts bool `json:"trial_apply_discounts" api:"nullable"`
	// Let a customer start a free trial with no card. Defaults to false.
	TrialPaymentMethodOptional bool `json:"trial_payment_method_optional"`
	// Number of days for the trial period. A value of `0` indicates no trial period.
	TrialPeriodDays int64 `json:"trial_period_days"`
	// When the unbilled usage of a subscription reaches this amount, Dodo Payments
	// charges the unbilled usage at once. Represented in the lowest denomination of
	// the currency. A new subscription copies this value. Null turns it off. In a
	// `PATCH`, no field keeps the current value.
	UsageThresholdAmount int64 `json:"usage_threshold_amount" api:"nullable"`
	// The subscription status after a failed threshold payment. A new subscription
	// copies this value. Defaults to `continue`. In a `PATCH`, no field keeps the
	// current value.
	UsageThresholdFailureAction UsageThresholdFailureAction `json:"usage_threshold_failure_action" api:"nullable"`
	// Let a customer start a subscription with no card, when the amount due today is
	// `0` (a native `0` price, or a 100% discount). Defaults to false.
	ZeroAmountPaymentMethodOptional bool      `json:"zero_amount_payment_method_optional"`
	JSON                            priceJSON `json:"-"`
	union                           PriceUnion
}

// priceJSON contains the JSON metadata for the struct [Price]
type priceJSON struct {
	Currency                        apijson.Field
	Type                            apijson.Field
	Discount                        apijson.Field
	DiscountBps                     apijson.Field
	FixedPrice                      apijson.Field
	Meters                          apijson.Field
	PayWhatYouWant                  apijson.Field
	PaymentFrequencyCount           apijson.Field
	PaymentFrequencyInterval        apijson.Field
	Price                           apijson.Field
	PurchasingPowerParity           apijson.Field
	SubscriptionPeriodCount         apijson.Field
	SubscriptionPeriodInterval      apijson.Field
	SuggestedPrice                  apijson.Field
	TaxInclusive                    apijson.Field
	TrialAmount                     apijson.Field
	TrialApplyDiscounts             apijson.Field
	TrialPaymentMethodOptional      apijson.Field
	TrialPeriodDays                 apijson.Field
	UsageThresholdAmount            apijson.Field
	UsageThresholdFailureAction     apijson.Field
	ZeroAmountPaymentMethodOptional apijson.Field
	raw                             string
	ExtraFields                     map[string]apijson.Field
}

func (r priceJSON) RawJSON() string {
	return r.raw
}

func (r *Price) UnmarshalJSON(data []byte) (err error) {
	*r = Price{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [PriceUnion] interface which you can cast to the specific
// types for more type safety.
//
// Possible runtime types of the union are [PriceOneTimePrice],
// [PriceRecurringPrice], [PriceUsageBasedPrice].
func (r Price) AsUnion() PriceUnion {
	return r.union
}

// One-time price details.
//
// Union satisfied by [PriceOneTimePrice], [PriceRecurringPrice] or
// [PriceUsageBasedPrice].
type PriceUnion interface {
	implementsPrice()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*PriceUnion)(nil)).Elem(),
		"type",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PriceOneTimePrice{}),
			DiscriminatorValue: "one_time_price",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PriceRecurringPrice{}),
			DiscriminatorValue: "recurring_price",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PriceUsageBasedPrice{}),
			DiscriminatorValue: "usage_based_price",
		},
	)
}

// One-time price details.
type PriceOneTimePrice struct {
	// The currency in which the payment is made.
	Currency Currency `json:"currency" api:"required"`
	// The payment amount, in the smallest denomination of the currency (e.g., cents
	// for USD). For example, to charge $1.00, pass `100`.
	//
	// If [`pay_what_you_want`](Self::pay_what_you_want) is set to `true`, this field
	// represents the **minimum** amount the customer must pay.
	Price int64                 `json:"price" api:"required"`
	Type  PriceOneTimePriceType `json:"type" api:"required"`
	// Deprecated: use `discount_bps` instead.
	//
	// Discount applied to the price, represented as a percentage (0 to 100). A
	// response rounds this value to the nearest whole percent. Defaults to `0`.
	//
	// Deprecated: deprecated
	Discount int64 `json:"discount"`
	// Discount applied to the price, in basis points. 100 basis points make one
	// percent, so `1250` is a discount of 12.5%.
	//
	// Use this field for a discount with a fraction of a percent. A request that sends
	// this field ignores `discount`. A value of `0` gives no discount.
	DiscountBps int64 `json:"discount_bps" api:"nullable"`
	// Indicates whether the customer can pay any amount they choose. If set to `true`,
	// the [`price`](Self::price) field is the minimum amount.
	PayWhatYouWant bool `json:"pay_what_you_want"`
	// Opts this price in to purchasing power parity. The business must also enable
	// purchasing power parity. The discount percentage per country is always
	// business-wide. Defaults to `false`.
	PurchasingPowerParity bool `json:"purchasing_power_parity"`
	// A suggested price for the user to pay. This value is only considered if
	// [`pay_what_you_want`](Self::pay_what_you_want) is `true`. Otherwise, it is
	// ignored.
	SuggestedPrice int64 `json:"suggested_price" api:"nullable"`
	// Indicates if the price is tax inclusive.
	TaxInclusive bool                  `json:"tax_inclusive" api:"nullable"`
	JSON         priceOneTimePriceJSON `json:"-"`
}

// priceOneTimePriceJSON contains the JSON metadata for the struct
// [PriceOneTimePrice]
type priceOneTimePriceJSON struct {
	Currency              apijson.Field
	Price                 apijson.Field
	Type                  apijson.Field
	Discount              apijson.Field
	DiscountBps           apijson.Field
	PayWhatYouWant        apijson.Field
	PurchasingPowerParity apijson.Field
	SuggestedPrice        apijson.Field
	TaxInclusive          apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *PriceOneTimePrice) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r priceOneTimePriceJSON) RawJSON() string {
	return r.raw
}

func (r PriceOneTimePrice) implementsPrice() {}

type PriceOneTimePriceType string

const (
	PriceOneTimePriceTypeOneTimePrice PriceOneTimePriceType = "one_time_price"
)

func (r PriceOneTimePriceType) IsKnown() bool {
	switch r {
	case PriceOneTimePriceTypeOneTimePrice:
		return true
	}
	return false
}

// Recurring price details.
type PriceRecurringPrice struct {
	// The currency in which the payment is made.
	Currency Currency `json:"currency" api:"required"`
	// Number of `payment_frequency_interval` units between two charges. This field
	// sets the billing cycle. For example, `1` with a `payment_frequency_interval` of
	// `month` charges the customer every month.
	PaymentFrequencyCount int64 `json:"payment_frequency_count" api:"required"`
	// The time unit of the billing cycle (e.g., day, month, year). Use it with
	// `payment_frequency_count`.
	PaymentFrequencyInterval TimeInterval `json:"payment_frequency_interval" api:"required"`
	// The payment amount. Represented in the lowest denomination of the currency
	// (e.g., cents for USD). For example, to charge $1.00, pass `100`.
	Price int64 `json:"price" api:"required"`
	// Number of `subscription_period_interval` units for the total duration of the
	// subscription. This field does not set the billing cycle. Use
	// `payment_frequency_count` for the billing cycle. When this period ends, the
	// subscription expires. Dodo Payments does not start a new billing cycle after the
	// subscription expires. Dodo Payments can still retry a failed payment for an
	// earlier billing cycle.
	//
	// For a subscription that renews until the customer cancels it, set this to `20`
	// with a `subscription_period_interval` of `year`. This is the recommended value
	// and also the maximum. The subscription expires after 20 years if the customer
	// does not cancel it before then.
	//
	// For example, a monthly plan uses a `payment_frequency_count` of `1`, a
	// `payment_frequency_interval` of `month`, and a subscription period of `20`
	// `year`. Do not set the subscription period to `1` `month` for a monthly plan:
	// the subscription then expires after one month.
	SubscriptionPeriodCount int64 `json:"subscription_period_count" api:"required"`
	// The time unit of the total subscription duration (e.g., day, month, year). Use
	// it with `subscription_period_count`. The recommended value is `year`, with a
	// `subscription_period_count` of `20`.
	SubscriptionPeriodInterval TimeInterval            `json:"subscription_period_interval" api:"required"`
	Type                       PriceRecurringPriceType `json:"type" api:"required"`
	// Deprecated: use `discount_bps` instead.
	//
	// Discount applied to the price, represented as a percentage (0 to 100). A
	// response rounds this value to the nearest whole percent. Defaults to `0`.
	//
	// Deprecated: deprecated
	Discount int64 `json:"discount"`
	// Discount applied to the price, in basis points. 100 basis points make one
	// percent, so `1250` is a discount of 12.5%.
	//
	// Use this field for a discount with a fraction of a percent. A request that sends
	// this field ignores `discount`. A value of `0` gives no discount.
	DiscountBps int64 `json:"discount_bps" api:"nullable"`
	// Opts this price in to purchasing power parity. The business must also enable
	// purchasing power parity. The discount percentage per country is always
	// business-wide. Defaults to `false`.
	PurchasingPowerParity bool `json:"purchasing_power_parity"`
	// Indicates if the price is tax inclusive
	TaxInclusive bool `json:"tax_inclusive" api:"nullable"`
	// Amount charged today for a paid trial, in the price currency's minor units.
	// Requires `trial_period_days > 0`. Omit or null for a free trial (the default).
	TrialAmount int64 `json:"trial_amount" api:"nullable"`
	// Whether discount codes reduce the trial charge. Defaults to false. Only
	// meaningful when a paid trial is configured.
	TrialApplyDiscounts bool `json:"trial_apply_discounts" api:"nullable"`
	// Let a customer start a free trial with no card. Defaults to false.
	TrialPaymentMethodOptional bool `json:"trial_payment_method_optional"`
	// Number of days for the trial period. A value of `0` indicates no trial period.
	TrialPeriodDays int64 `json:"trial_period_days"`
	// Let a customer start a subscription with no card, when the amount due today is
	// `0` (a native `0` price, or a 100% discount). Defaults to false.
	ZeroAmountPaymentMethodOptional bool                    `json:"zero_amount_payment_method_optional"`
	JSON                            priceRecurringPriceJSON `json:"-"`
}

// priceRecurringPriceJSON contains the JSON metadata for the struct
// [PriceRecurringPrice]
type priceRecurringPriceJSON struct {
	Currency                        apijson.Field
	PaymentFrequencyCount           apijson.Field
	PaymentFrequencyInterval        apijson.Field
	Price                           apijson.Field
	SubscriptionPeriodCount         apijson.Field
	SubscriptionPeriodInterval      apijson.Field
	Type                            apijson.Field
	Discount                        apijson.Field
	DiscountBps                     apijson.Field
	PurchasingPowerParity           apijson.Field
	TaxInclusive                    apijson.Field
	TrialAmount                     apijson.Field
	TrialApplyDiscounts             apijson.Field
	TrialPaymentMethodOptional      apijson.Field
	TrialPeriodDays                 apijson.Field
	ZeroAmountPaymentMethodOptional apijson.Field
	raw                             string
	ExtraFields                     map[string]apijson.Field
}

func (r *PriceRecurringPrice) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r priceRecurringPriceJSON) RawJSON() string {
	return r.raw
}

func (r PriceRecurringPrice) implementsPrice() {}

type PriceRecurringPriceType string

const (
	PriceRecurringPriceTypeRecurringPrice PriceRecurringPriceType = "recurring_price"
)

func (r PriceRecurringPriceType) IsKnown() bool {
	switch r {
	case PriceRecurringPriceTypeRecurringPrice:
		return true
	}
	return false
}

// Usage Based price details.
type PriceUsageBasedPrice struct {
	// The currency in which the payment is made.
	Currency Currency `json:"currency" api:"required"`
	// The fixed payment amount. Represented in the lowest denomination of the currency
	// (e.g., cents for USD). For example, to charge $1.00, pass `100`.
	FixedPrice int64 `json:"fixed_price" api:"required"`
	// Number of `payment_frequency_interval` units between two charges. This field
	// sets the billing cycle. For example, `1` with a `payment_frequency_interval` of
	// `month` charges the customer every month.
	PaymentFrequencyCount int64 `json:"payment_frequency_count" api:"required"`
	// The time unit of the billing cycle (e.g., day, month, year). Use it with
	// `payment_frequency_count`.
	PaymentFrequencyInterval TimeInterval `json:"payment_frequency_interval" api:"required"`
	// Number of `subscription_period_interval` units for the total duration of the
	// subscription. This field does not set the billing cycle. Use
	// `payment_frequency_count` for the billing cycle. When this period ends, the
	// subscription expires. Dodo Payments does not start a new billing cycle after the
	// subscription expires. Dodo Payments can still retry a failed payment for an
	// earlier billing cycle.
	//
	// For a subscription that renews until the customer cancels it, set this to `20`
	// with a `subscription_period_interval` of `year`. This is the recommended value
	// and also the maximum. The subscription expires after 20 years if the customer
	// does not cancel it before then.
	//
	// For example, a monthly plan uses a `payment_frequency_count` of `1`, a
	// `payment_frequency_interval` of `month`, and a subscription period of `20`
	// `year`. Do not set the subscription period to `1` `month` for a monthly plan:
	// the subscription then expires after one month.
	SubscriptionPeriodCount int64 `json:"subscription_period_count" api:"required"`
	// The time unit of the total subscription duration (e.g., day, month, year). Use
	// it with `subscription_period_count`. The recommended value is `year`, with a
	// `subscription_period_count` of `20`.
	SubscriptionPeriodInterval TimeInterval             `json:"subscription_period_interval" api:"required"`
	Type                       PriceUsageBasedPriceType `json:"type" api:"required"`
	// Deprecated: use `discount_bps` instead.
	//
	// Discount applied to the price, represented as a percentage (0 to 100). A
	// response rounds this value to the nearest whole percent. Defaults to `0`.
	//
	// Deprecated: deprecated
	Discount int64 `json:"discount"`
	// Discount applied to the price, in basis points. 100 basis points make one
	// percent, so `1250` is a discount of 12.5%.
	//
	// Use this field for a discount with a fraction of a percent. A request that sends
	// this field ignores `discount`. A value of `0` gives no discount.
	DiscountBps int64             `json:"discount_bps" api:"nullable"`
	Meters      []AddMeterToPrice `json:"meters" api:"nullable"`
	// Opts this price in to purchasing power parity. The business must also enable
	// purchasing power parity. The discount percentage per country is always
	// business-wide. Applies to the fixed fee only, never to metered usage. Defaults
	// to `false`.
	PurchasingPowerParity bool `json:"purchasing_power_parity"`
	// Indicates if the price is tax inclusive
	TaxInclusive bool `json:"tax_inclusive" api:"nullable"`
	// When the unbilled usage of a subscription reaches this amount, Dodo Payments
	// charges the unbilled usage at once. Represented in the lowest denomination of
	// the currency. A new subscription copies this value. Null turns it off. In a
	// `PATCH`, no field keeps the current value.
	UsageThresholdAmount int64 `json:"usage_threshold_amount" api:"nullable"`
	// The subscription status after a failed threshold payment. A new subscription
	// copies this value. Defaults to `continue`. In a `PATCH`, no field keeps the
	// current value.
	UsageThresholdFailureAction UsageThresholdFailureAction `json:"usage_threshold_failure_action" api:"nullable"`
	JSON                        priceUsageBasedPriceJSON    `json:"-"`
}

// priceUsageBasedPriceJSON contains the JSON metadata for the struct
// [PriceUsageBasedPrice]
type priceUsageBasedPriceJSON struct {
	Currency                    apijson.Field
	FixedPrice                  apijson.Field
	PaymentFrequencyCount       apijson.Field
	PaymentFrequencyInterval    apijson.Field
	SubscriptionPeriodCount     apijson.Field
	SubscriptionPeriodInterval  apijson.Field
	Type                        apijson.Field
	Discount                    apijson.Field
	DiscountBps                 apijson.Field
	Meters                      apijson.Field
	PurchasingPowerParity       apijson.Field
	TaxInclusive                apijson.Field
	UsageThresholdAmount        apijson.Field
	UsageThresholdFailureAction apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *PriceUsageBasedPrice) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r priceUsageBasedPriceJSON) RawJSON() string {
	return r.raw
}

func (r PriceUsageBasedPrice) implementsPrice() {}

type PriceUsageBasedPriceType string

const (
	PriceUsageBasedPriceTypeUsageBasedPrice PriceUsageBasedPriceType = "usage_based_price"
)

func (r PriceUsageBasedPriceType) IsKnown() bool {
	switch r {
	case PriceUsageBasedPriceTypeUsageBasedPrice:
		return true
	}
	return false
}

type PriceType string

const (
	PriceTypeOneTimePrice    PriceType = "one_time_price"
	PriceTypeRecurringPrice  PriceType = "recurring_price"
	PriceTypeUsageBasedPrice PriceType = "usage_based_price"
)

func (r PriceType) IsKnown() bool {
	switch r {
	case PriceTypeOneTimePrice, PriceTypeRecurringPrice, PriceTypeUsageBasedPrice:
		return true
	}
	return false
}

// One-time price details.
type PriceParam struct {
	// The currency in which the payment is made.
	Currency param.Field[Currency]  `json:"currency" api:"required"`
	Type     param.Field[PriceType] `json:"type" api:"required"`
	// Deprecated: use `discount_bps` instead.
	//
	// Discount applied to the price, represented as a percentage (0 to 100). A
	// response rounds this value to the nearest whole percent. Defaults to `0`.
	//
	// Deprecated: deprecated
	Discount param.Field[int64] `json:"discount"`
	// Discount applied to the price, in basis points. 100 basis points make one
	// percent, so `1250` is a discount of 12.5%.
	//
	// Use this field for a discount with a fraction of a percent. A request that sends
	// this field ignores `discount`. A value of `0` gives no discount.
	DiscountBps param.Field[int64] `json:"discount_bps"`
	// The fixed payment amount. Represented in the lowest denomination of the currency
	// (e.g., cents for USD). For example, to charge $1.00, pass `100`.
	FixedPrice param.Field[int64]       `json:"fixed_price"`
	Meters     param.Field[interface{}] `json:"meters"`
	// Indicates whether the customer can pay any amount they choose. If set to `true`,
	// the [`price`](Self::price) field is the minimum amount.
	PayWhatYouWant param.Field[bool] `json:"pay_what_you_want"`
	// Number of `payment_frequency_interval` units between two charges. This field
	// sets the billing cycle. For example, `1` with a `payment_frequency_interval` of
	// `month` charges the customer every month.
	PaymentFrequencyCount param.Field[int64] `json:"payment_frequency_count"`
	// The time unit of the billing cycle (e.g., day, month, year). Use it with
	// `payment_frequency_count`.
	PaymentFrequencyInterval param.Field[TimeInterval] `json:"payment_frequency_interval"`
	// The payment amount, in the smallest denomination of the currency (e.g., cents
	// for USD). For example, to charge $1.00, pass `100`.
	//
	// If [`pay_what_you_want`](Self::pay_what_you_want) is set to `true`, this field
	// represents the **minimum** amount the customer must pay.
	Price param.Field[int64] `json:"price"`
	// Opts this price in to purchasing power parity. The business must also enable
	// purchasing power parity. The discount percentage per country is always
	// business-wide. Defaults to `false`.
	PurchasingPowerParity param.Field[bool] `json:"purchasing_power_parity"`
	// Number of `subscription_period_interval` units for the total duration of the
	// subscription. This field does not set the billing cycle. Use
	// `payment_frequency_count` for the billing cycle. When this period ends, the
	// subscription expires. Dodo Payments does not start a new billing cycle after the
	// subscription expires. Dodo Payments can still retry a failed payment for an
	// earlier billing cycle.
	//
	// For a subscription that renews until the customer cancels it, set this to `20`
	// with a `subscription_period_interval` of `year`. This is the recommended value
	// and also the maximum. The subscription expires after 20 years if the customer
	// does not cancel it before then.
	//
	// For example, a monthly plan uses a `payment_frequency_count` of `1`, a
	// `payment_frequency_interval` of `month`, and a subscription period of `20`
	// `year`. Do not set the subscription period to `1` `month` for a monthly plan:
	// the subscription then expires after one month.
	SubscriptionPeriodCount param.Field[int64] `json:"subscription_period_count"`
	// The time unit of the total subscription duration (e.g., day, month, year). Use
	// it with `subscription_period_count`. The recommended value is `year`, with a
	// `subscription_period_count` of `20`.
	SubscriptionPeriodInterval param.Field[TimeInterval] `json:"subscription_period_interval"`
	// A suggested price for the user to pay. This value is only considered if
	// [`pay_what_you_want`](Self::pay_what_you_want) is `true`. Otherwise, it is
	// ignored.
	SuggestedPrice param.Field[int64] `json:"suggested_price"`
	// Indicates if the price is tax inclusive.
	TaxInclusive param.Field[bool] `json:"tax_inclusive"`
	// Amount charged today for a paid trial, in the price currency's minor units.
	// Requires `trial_period_days > 0`. Omit or null for a free trial (the default).
	TrialAmount param.Field[int64] `json:"trial_amount"`
	// Whether discount codes reduce the trial charge. Defaults to false. Only
	// meaningful when a paid trial is configured.
	TrialApplyDiscounts param.Field[bool] `json:"trial_apply_discounts"`
	// Let a customer start a free trial with no card. Defaults to false.
	TrialPaymentMethodOptional param.Field[bool] `json:"trial_payment_method_optional"`
	// Number of days for the trial period. A value of `0` indicates no trial period.
	TrialPeriodDays param.Field[int64] `json:"trial_period_days"`
	// When the unbilled usage of a subscription reaches this amount, Dodo Payments
	// charges the unbilled usage at once. Represented in the lowest denomination of
	// the currency. A new subscription copies this value. Null turns it off. In a
	// `PATCH`, no field keeps the current value.
	UsageThresholdAmount param.Field[int64] `json:"usage_threshold_amount"`
	// The subscription status after a failed threshold payment. A new subscription
	// copies this value. Defaults to `continue`. In a `PATCH`, no field keeps the
	// current value.
	UsageThresholdFailureAction param.Field[UsageThresholdFailureAction] `json:"usage_threshold_failure_action"`
	// Let a customer start a subscription with no card, when the amount due today is
	// `0` (a native `0` price, or a 100% discount). Defaults to false.
	ZeroAmountPaymentMethodOptional param.Field[bool] `json:"zero_amount_payment_method_optional"`
}

func (r PriceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r PriceParam) implementsPriceUnionParam() {}

// One-time price details.
//
// Satisfied by [PriceOneTimePriceParam], [PriceRecurringPriceParam],
// [PriceUsageBasedPriceParam], [PriceParam].
type PriceUnionParam interface {
	implementsPriceUnionParam()
}

// One-time price details.
type PriceOneTimePriceParam struct {
	// The currency in which the payment is made.
	Currency param.Field[Currency] `json:"currency" api:"required"`
	// The payment amount, in the smallest denomination of the currency (e.g., cents
	// for USD). For example, to charge $1.00, pass `100`.
	//
	// If [`pay_what_you_want`](Self::pay_what_you_want) is set to `true`, this field
	// represents the **minimum** amount the customer must pay.
	Price param.Field[int64]                 `json:"price" api:"required"`
	Type  param.Field[PriceOneTimePriceType] `json:"type" api:"required"`
	// Deprecated: use `discount_bps` instead.
	//
	// Discount applied to the price, represented as a percentage (0 to 100). A
	// response rounds this value to the nearest whole percent. Defaults to `0`.
	//
	// Deprecated: deprecated
	Discount param.Field[int64] `json:"discount"`
	// Discount applied to the price, in basis points. 100 basis points make one
	// percent, so `1250` is a discount of 12.5%.
	//
	// Use this field for a discount with a fraction of a percent. A request that sends
	// this field ignores `discount`. A value of `0` gives no discount.
	DiscountBps param.Field[int64] `json:"discount_bps"`
	// Indicates whether the customer can pay any amount they choose. If set to `true`,
	// the [`price`](Self::price) field is the minimum amount.
	PayWhatYouWant param.Field[bool] `json:"pay_what_you_want"`
	// Opts this price in to purchasing power parity. The business must also enable
	// purchasing power parity. The discount percentage per country is always
	// business-wide. Defaults to `false`.
	PurchasingPowerParity param.Field[bool] `json:"purchasing_power_parity"`
	// A suggested price for the user to pay. This value is only considered if
	// [`pay_what_you_want`](Self::pay_what_you_want) is `true`. Otherwise, it is
	// ignored.
	SuggestedPrice param.Field[int64] `json:"suggested_price"`
	// Indicates if the price is tax inclusive.
	TaxInclusive param.Field[bool] `json:"tax_inclusive"`
}

func (r PriceOneTimePriceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r PriceOneTimePriceParam) implementsPriceUnionParam() {}

// Recurring price details.
type PriceRecurringPriceParam struct {
	// The currency in which the payment is made.
	Currency param.Field[Currency] `json:"currency" api:"required"`
	// Number of `payment_frequency_interval` units between two charges. This field
	// sets the billing cycle. For example, `1` with a `payment_frequency_interval` of
	// `month` charges the customer every month.
	PaymentFrequencyCount param.Field[int64] `json:"payment_frequency_count" api:"required"`
	// The time unit of the billing cycle (e.g., day, month, year). Use it with
	// `payment_frequency_count`.
	PaymentFrequencyInterval param.Field[TimeInterval] `json:"payment_frequency_interval" api:"required"`
	// The payment amount. Represented in the lowest denomination of the currency
	// (e.g., cents for USD). For example, to charge $1.00, pass `100`.
	Price param.Field[int64] `json:"price" api:"required"`
	// Number of `subscription_period_interval` units for the total duration of the
	// subscription. This field does not set the billing cycle. Use
	// `payment_frequency_count` for the billing cycle. When this period ends, the
	// subscription expires. Dodo Payments does not start a new billing cycle after the
	// subscription expires. Dodo Payments can still retry a failed payment for an
	// earlier billing cycle.
	//
	// For a subscription that renews until the customer cancels it, set this to `20`
	// with a `subscription_period_interval` of `year`. This is the recommended value
	// and also the maximum. The subscription expires after 20 years if the customer
	// does not cancel it before then.
	//
	// For example, a monthly plan uses a `payment_frequency_count` of `1`, a
	// `payment_frequency_interval` of `month`, and a subscription period of `20`
	// `year`. Do not set the subscription period to `1` `month` for a monthly plan:
	// the subscription then expires after one month.
	SubscriptionPeriodCount param.Field[int64] `json:"subscription_period_count" api:"required"`
	// The time unit of the total subscription duration (e.g., day, month, year). Use
	// it with `subscription_period_count`. The recommended value is `year`, with a
	// `subscription_period_count` of `20`.
	SubscriptionPeriodInterval param.Field[TimeInterval]            `json:"subscription_period_interval" api:"required"`
	Type                       param.Field[PriceRecurringPriceType] `json:"type" api:"required"`
	// Deprecated: use `discount_bps` instead.
	//
	// Discount applied to the price, represented as a percentage (0 to 100). A
	// response rounds this value to the nearest whole percent. Defaults to `0`.
	//
	// Deprecated: deprecated
	Discount param.Field[int64] `json:"discount"`
	// Discount applied to the price, in basis points. 100 basis points make one
	// percent, so `1250` is a discount of 12.5%.
	//
	// Use this field for a discount with a fraction of a percent. A request that sends
	// this field ignores `discount`. A value of `0` gives no discount.
	DiscountBps param.Field[int64] `json:"discount_bps"`
	// Opts this price in to purchasing power parity. The business must also enable
	// purchasing power parity. The discount percentage per country is always
	// business-wide. Defaults to `false`.
	PurchasingPowerParity param.Field[bool] `json:"purchasing_power_parity"`
	// Indicates if the price is tax inclusive
	TaxInclusive param.Field[bool] `json:"tax_inclusive"`
	// Amount charged today for a paid trial, in the price currency's minor units.
	// Requires `trial_period_days > 0`. Omit or null for a free trial (the default).
	TrialAmount param.Field[int64] `json:"trial_amount"`
	// Whether discount codes reduce the trial charge. Defaults to false. Only
	// meaningful when a paid trial is configured.
	TrialApplyDiscounts param.Field[bool] `json:"trial_apply_discounts"`
	// Let a customer start a free trial with no card. Defaults to false.
	TrialPaymentMethodOptional param.Field[bool] `json:"trial_payment_method_optional"`
	// Number of days for the trial period. A value of `0` indicates no trial period.
	TrialPeriodDays param.Field[int64] `json:"trial_period_days"`
	// Let a customer start a subscription with no card, when the amount due today is
	// `0` (a native `0` price, or a 100% discount). Defaults to false.
	ZeroAmountPaymentMethodOptional param.Field[bool] `json:"zero_amount_payment_method_optional"`
}

func (r PriceRecurringPriceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r PriceRecurringPriceParam) implementsPriceUnionParam() {}

// Usage Based price details.
type PriceUsageBasedPriceParam struct {
	// The currency in which the payment is made.
	Currency param.Field[Currency] `json:"currency" api:"required"`
	// The fixed payment amount. Represented in the lowest denomination of the currency
	// (e.g., cents for USD). For example, to charge $1.00, pass `100`.
	FixedPrice param.Field[int64] `json:"fixed_price" api:"required"`
	// Number of `payment_frequency_interval` units between two charges. This field
	// sets the billing cycle. For example, `1` with a `payment_frequency_interval` of
	// `month` charges the customer every month.
	PaymentFrequencyCount param.Field[int64] `json:"payment_frequency_count" api:"required"`
	// The time unit of the billing cycle (e.g., day, month, year). Use it with
	// `payment_frequency_count`.
	PaymentFrequencyInterval param.Field[TimeInterval] `json:"payment_frequency_interval" api:"required"`
	// Number of `subscription_period_interval` units for the total duration of the
	// subscription. This field does not set the billing cycle. Use
	// `payment_frequency_count` for the billing cycle. When this period ends, the
	// subscription expires. Dodo Payments does not start a new billing cycle after the
	// subscription expires. Dodo Payments can still retry a failed payment for an
	// earlier billing cycle.
	//
	// For a subscription that renews until the customer cancels it, set this to `20`
	// with a `subscription_period_interval` of `year`. This is the recommended value
	// and also the maximum. The subscription expires after 20 years if the customer
	// does not cancel it before then.
	//
	// For example, a monthly plan uses a `payment_frequency_count` of `1`, a
	// `payment_frequency_interval` of `month`, and a subscription period of `20`
	// `year`. Do not set the subscription period to `1` `month` for a monthly plan:
	// the subscription then expires after one month.
	SubscriptionPeriodCount param.Field[int64] `json:"subscription_period_count" api:"required"`
	// The time unit of the total subscription duration (e.g., day, month, year). Use
	// it with `subscription_period_count`. The recommended value is `year`, with a
	// `subscription_period_count` of `20`.
	SubscriptionPeriodInterval param.Field[TimeInterval]             `json:"subscription_period_interval" api:"required"`
	Type                       param.Field[PriceUsageBasedPriceType] `json:"type" api:"required"`
	// Deprecated: use `discount_bps` instead.
	//
	// Discount applied to the price, represented as a percentage (0 to 100). A
	// response rounds this value to the nearest whole percent. Defaults to `0`.
	//
	// Deprecated: deprecated
	Discount param.Field[int64] `json:"discount"`
	// Discount applied to the price, in basis points. 100 basis points make one
	// percent, so `1250` is a discount of 12.5%.
	//
	// Use this field for a discount with a fraction of a percent. A request that sends
	// this field ignores `discount`. A value of `0` gives no discount.
	DiscountBps param.Field[int64]                  `json:"discount_bps"`
	Meters      param.Field[[]AddMeterToPriceParam] `json:"meters"`
	// Opts this price in to purchasing power parity. The business must also enable
	// purchasing power parity. The discount percentage per country is always
	// business-wide. Applies to the fixed fee only, never to metered usage. Defaults
	// to `false`.
	PurchasingPowerParity param.Field[bool] `json:"purchasing_power_parity"`
	// Indicates if the price is tax inclusive
	TaxInclusive param.Field[bool] `json:"tax_inclusive"`
	// When the unbilled usage of a subscription reaches this amount, Dodo Payments
	// charges the unbilled usage at once. Represented in the lowest denomination of
	// the currency. A new subscription copies this value. Null turns it off. In a
	// `PATCH`, no field keeps the current value.
	UsageThresholdAmount param.Field[int64] `json:"usage_threshold_amount"`
	// The subscription status after a failed threshold payment. A new subscription
	// copies this value. Defaults to `continue`. In a `PATCH`, no field keeps the
	// current value.
	UsageThresholdFailureAction param.Field[UsageThresholdFailureAction] `json:"usage_threshold_failure_action"`
}

func (r PriceUsageBasedPriceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r PriceUsageBasedPriceParam) implementsPriceUnionParam() {}

type Product struct {
	BrandID string `json:"brand_id" api:"required"`
	// Unique identifier for the business to which the product belongs.
	BusinessID string `json:"business_id" api:"required"`
	// Timestamp when the product was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Attached credit entitlements with settings
	CreditEntitlements []CreditEntitlementMappingResponse `json:"credit_entitlements" api:"required"`
	// Attached entitlements (integration-based access grants)
	Entitlements []ProductEntitlementSummary `json:"entitlements" api:"required"`
	// Indicates if the product is recurring (e.g., subscriptions).
	IsRecurring bool `json:"is_recurring" api:"required"`
	// Indicates whether the product requires a license key.
	//
	// Deprecated: Use the dedicated entitlements API to configure license-key
	// delivery.
	LicenseKeyEnabled bool `json:"license_key_enabled" api:"required"`
	// Additional custom data associated with the product
	Metadata Metadata `json:"metadata" api:"required"`
	// Pricing information for the product.
	Price Price `json:"price" api:"required"`
	// Unique identifier for the product.
	ProductID string `json:"product_id" api:"required"`
	// Tax category associated with the product.
	TaxCategory TaxCategory `json:"tax_category" api:"required"`
	// Timestamp when the product was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Available Addons for subscription products
	Addons []string `json:"addons" api:"nullable"`
	// Description of the product, optional.
	Description            string                        `json:"description" api:"nullable"`
	DigitalProductDelivery ProductDigitalProductDelivery `json:"digital_product_delivery" api:"nullable"`
	// URL of the product image, optional.
	Image string `json:"image" api:"nullable"`
	// Message sent upon license key activation, if applicable.
	//
	// Deprecated: Use the dedicated entitlements API to configure license-key
	// delivery.
	LicenseKeyActivationMessage string `json:"license_key_activation_message" api:"nullable"`
	// Limit on the number of activations for the license key, if enabled.
	//
	// Deprecated: Use the dedicated entitlements API to configure license-key
	// delivery.
	LicenseKeyActivationsLimit int64 `json:"license_key_activations_limit" api:"nullable"`
	// Duration of the license key validity, if enabled.
	LicenseKeyDuration LicenseKeyDuration `json:"license_key_duration" api:"nullable"`
	// Name of the product, optional.
	Name string `json:"name" api:"nullable"`
	// Pricing mode for localized pricing. NULL means base-only (no localized rules
	// apply).
	PricingMode PricingMode `json:"pricing_mode" api:"nullable"`
	// The product collection ID this product belongs to, if any
	ProductCollectionID string `json:"product_collection_id" api:"nullable"`
	// The note that the receipt email and the receipt PDF of a purchase show for this
	// product. `null` shows that the product has no note.
	ReceiptNote string      `json:"receipt_note" api:"nullable"`
	JSON        productJSON `json:"-"`
}

// productJSON contains the JSON metadata for the struct [Product]
type productJSON struct {
	BrandID                     apijson.Field
	BusinessID                  apijson.Field
	CreatedAt                   apijson.Field
	CreditEntitlements          apijson.Field
	Entitlements                apijson.Field
	IsRecurring                 apijson.Field
	LicenseKeyEnabled           apijson.Field
	Metadata                    apijson.Field
	Price                       apijson.Field
	ProductID                   apijson.Field
	TaxCategory                 apijson.Field
	UpdatedAt                   apijson.Field
	Addons                      apijson.Field
	Description                 apijson.Field
	DigitalProductDelivery      apijson.Field
	Image                       apijson.Field
	LicenseKeyActivationMessage apijson.Field
	LicenseKeyActivationsLimit  apijson.Field
	LicenseKeyDuration          apijson.Field
	Name                        apijson.Field
	PricingMode                 apijson.Field
	ProductCollectionID         apijson.Field
	ReceiptNote                 apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *Product) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r productJSON) RawJSON() string {
	return r.raw
}

type ProductDigitalProductDelivery struct {
	// External URL to digital product
	ExternalURL string `json:"external_url" api:"nullable"`
	// Uploaded files of digital product
	Files []ProductDigitalProductDeliveryFile `json:"files" api:"nullable"`
	// Instructions to download and use the digital product
	Instructions string                            `json:"instructions" api:"nullable"`
	JSON         productDigitalProductDeliveryJSON `json:"-"`
}

// productDigitalProductDeliveryJSON contains the JSON metadata for the struct
// [ProductDigitalProductDelivery]
type productDigitalProductDeliveryJSON struct {
	ExternalURL  apijson.Field
	Files        apijson.Field
	Instructions apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *ProductDigitalProductDelivery) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r productDigitalProductDeliveryJSON) RawJSON() string {
	return r.raw
}

type ProductDigitalProductDeliveryFile struct {
	// Identifier of the uploaded file
	FileID string `json:"file_id" api:"required" format:"uuid"`
	// Name of the uploaded file
	FileName string `json:"file_name" api:"required"`
	// URL for downloading the file
	URL  string                                `json:"url" api:"required"`
	JSON productDigitalProductDeliveryFileJSON `json:"-"`
}

// productDigitalProductDeliveryFileJSON contains the JSON metadata for the struct
// [ProductDigitalProductDeliveryFile]
type productDigitalProductDeliveryFileJSON struct {
	FileID      apijson.Field
	FileName    apijson.Field
	URL         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ProductDigitalProductDeliveryFile) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r productDigitalProductDeliveryFileJSON) RawJSON() string {
	return r.raw
}

// Summary of an entitlement attached to a product.
//
// `integration_config` uses [`IntegrationConfigResponse`] (NOT the persisted
// [`IntegrationConfig`]) so digital_files entitlements embed the resolved
// `digital_files` object — matching what `GET /entitlements/{id}` returns. All
// other variants pass through unchanged via `#[serde(untagged)]`.
type ProductEntitlementSummary struct {
	ID string `json:"id" api:"required"`
	// Integration-specific configuration on an entitlement read response.
	//
	// For `digital_files` entitlements the response includes presigned download URLs
	// for each attached file; other integrations match the shape supplied at creation.
	IntegrationConfig IntegrationConfigResponse     `json:"integration_config" api:"required"`
	IntegrationType   EntitlementIntegrationType    `json:"integration_type" api:"required"`
	Name              string                        `json:"name" api:"required"`
	Description       string                        `json:"description" api:"nullable"`
	JSON              productEntitlementSummaryJSON `json:"-"`
}

// productEntitlementSummaryJSON contains the JSON metadata for the struct
// [ProductEntitlementSummary]
type productEntitlementSummaryJSON struct {
	ID                apijson.Field
	IntegrationConfig apijson.Field
	IntegrationType   apijson.Field
	Name              apijson.Field
	Description       apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *ProductEntitlementSummary) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r productEntitlementSummaryJSON) RawJSON() string {
	return r.raw
}

type ProductListResponse struct {
	// Brand ID of the product. For the Primary Brand, this is the business ID.
	BrandID string `json:"brand_id" api:"required"`
	// Unique identifier for the business to which the product belongs.
	BusinessID string `json:"business_id" api:"required"`
	// Timestamp when the product was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Entitlements linked to this product
	Entitlements []ProductEntitlementSummary `json:"entitlements" api:"required"`
	// Indicates if the product is recurring (e.g., subscriptions).
	IsRecurring bool `json:"is_recurring" api:"required"`
	// Additional custom data associated with the product
	Metadata Metadata `json:"metadata" api:"required"`
	// Unique identifier for the product.
	ProductID string `json:"product_id" api:"required"`
	// Tax category associated with the product.
	TaxCategory TaxCategory `json:"tax_category" api:"required"`
	// Timestamp when the product was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Currency of the price
	Currency Currency `json:"currency" api:"nullable"`
	// Description of the product, optional.
	Description string `json:"description" api:"nullable"`
	// URL of the product image, optional.
	Image string `json:"image" api:"nullable"`
	// Name of the product, optional.
	Name string `json:"name" api:"nullable"`
	// Price of the product, optional.
	//
	// The price is represented in the lowest denomination of the currency. For
	// example:
	//
	// - In USD, a price of `$12.34` would be represented as `1234` (cents).
	// - In JPY, a price of `¥1500` would be represented as `1500` (yen).
	// - In INR, a price of `₹1234.56` would be represented as `123456` (paise).
	//
	// This ensures precision and avoids floating-point rounding errors.
	Price int64 `json:"price" api:"nullable"`
	// Details of the price
	PriceDetail Price `json:"price_detail" api:"nullable"`
	// Pricing mode for localized pricing. NULL means base-only (no localized rules
	// apply).
	PricingMode PricingMode `json:"pricing_mode" api:"nullable"`
	// Indicates if the price is tax inclusive
	TaxInclusive bool                    `json:"tax_inclusive" api:"nullable"`
	JSON         productListResponseJSON `json:"-"`
}

// productListResponseJSON contains the JSON metadata for the struct
// [ProductListResponse]
type productListResponseJSON struct {
	BrandID      apijson.Field
	BusinessID   apijson.Field
	CreatedAt    apijson.Field
	Entitlements apijson.Field
	IsRecurring  apijson.Field
	Metadata     apijson.Field
	ProductID    apijson.Field
	TaxCategory  apijson.Field
	UpdatedAt    apijson.Field
	Currency     apijson.Field
	Description  apijson.Field
	Image        apijson.Field
	Name         apijson.Field
	Price        apijson.Field
	PriceDetail  apijson.Field
	PricingMode  apijson.Field
	TaxInclusive apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *ProductListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r productListResponseJSON) RawJSON() string {
	return r.raw
}

type ProductUpdateFilesResponse struct {
	FileID string                         `json:"file_id" api:"required" format:"uuid"`
	URL    string                         `json:"url" api:"required"`
	JSON   productUpdateFilesResponseJSON `json:"-"`
}

// productUpdateFilesResponseJSON contains the JSON metadata for the struct
// [ProductUpdateFilesResponse]
type productUpdateFilesResponseJSON struct {
	FileID      apijson.Field
	URL         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ProductUpdateFilesResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r productUpdateFilesResponseJSON) RawJSON() string {
	return r.raw
}

type ProductNewParams struct {
	// Name of the product
	Name param.Field[string] `json:"name" api:"required"`
	// Price configuration for the product
	Price param.Field[PriceUnionParam] `json:"price" api:"required"`
	// Tax category applied to this product
	TaxCategory param.Field[TaxCategory] `json:"tax_category" api:"required"`
	// Addons available for subscription product
	Addons param.Field[[]string] `json:"addons"`
	// Brand id for the product, if not provided will default to primary brand
	BrandID param.Field[string] `json:"brand_id"`
	// Optional credit entitlements to attach (max 5)
	CreditEntitlements param.Field[[]AttachCreditEntitlementParam] `json:"credit_entitlements"`
	// Optional description of the product
	Description param.Field[string] `json:"description"`
	// Choose how you would like you digital product delivered
	//
	// deprecated: use entitlements instead
	DigitalProductDelivery param.Field[ProductNewParamsDigitalProductDelivery] `json:"digital_product_delivery"`
	// Optional entitlements to attach to this product (max 50)
	Entitlements param.Field[[]AttachProductEntitlementParam] `json:"entitlements"`
	// Optional message displayed during license key activation
	//
	// deprecated: use entitlements instead. Ignored when a `license_key` entitlement
	// is attached via the `entitlements` field.
	LicenseKeyActivationMessage param.Field[string] `json:"license_key_activation_message"`
	// The number of times the license key can be activated. Must be 0 or greater
	//
	// deprecated: use entitlements instead. Ignored when a `license_key` entitlement
	// is attached via the `entitlements` field.
	LicenseKeyActivationsLimit param.Field[int64] `json:"license_key_activations_limit"`
	// Duration configuration for the license key. Set to null if you don't want the
	// license key to expire. For subscriptions, the lifetime of the license key is
	// tied to the subscription period
	//
	// deprecated: use entitlements instead. Ignored when a `license_key` entitlement
	// is attached via the `entitlements` field.
	LicenseKeyDuration param.Field[LicenseKeyDurationParam] `json:"license_key_duration"`
	// When true, generates and sends a license key to your customer. Defaults to false
	//
	// deprecated: use entitlements instead. If a `license_key` entitlement is also
	// attached via the `entitlements` field, the `license_key_*` config fields below
	// are ignored — the attached entitlement's config is the source of truth.
	LicenseKeyEnabled param.Field[bool] `json:"license_key_enabled"`
	// Additional metadata for the product
	Metadata param.Field[MetadataParam] `json:"metadata"`
	// Pricing mode for localized pricing. When set, rules from
	// /products/{id}/localized-prices apply at checkout. NULL means base-only
	// (existing behavior).
	PricingMode param.Field[PricingMode] `json:"pricing_mode"`
	// The note that the receipt email and the receipt PDF of a purchase show for this
	// product, 1 to 1000 characters, not only white space.
	ReceiptNote param.Field[string] `json:"receipt_note"`
}

func (r ProductNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Choose how you would like you digital product delivered
//
// deprecated: use entitlements instead
type ProductNewParamsDigitalProductDelivery struct {
	// External URL to digital product
	ExternalURL param.Field[string] `json:"external_url"`
	// Instructions to download and use the digital product
	Instructions param.Field[string] `json:"instructions"`
}

func (r ProductNewParamsDigitalProductDelivery) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ProductGetParams struct {
	// Shows the translated name, description and unit of the catalog entities in this
	// locale. The value must be a code from `GET /locales`, for example `fr`. A field
	// with no translation, an unknown code, or no code shows the base text.
	//
	// Do not send a text from a localized response back in a create or update request.
	// The base text then changes to the translated text.
	Locale param.Field[string] `query:"locale"`
}

// URLQuery serializes [ProductGetParams]'s query parameters as `url.Values`.
func (r ProductGetParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ProductUpdateParams struct {
	// Available Addons for subscription products
	Addons  param.Field[[]string] `json:"addons"`
	BrandID param.Field[string]   `json:"brand_id"`
	// Credit entitlements to update (replaces all existing when present) Send empty
	// array to remove all, omit field to leave unchanged
	CreditEntitlements param.Field[[]AttachCreditEntitlementParam] `json:"credit_entitlements"`
	// Description of the product, optional and must be at most 1000 characters.
	Description param.Field[string] `json:"description"`
	// Choose how you would like you digital product delivered
	//
	// deprecated: use entitlements instead
	DigitalProductDelivery param.Field[ProductUpdateParamsDigitalProductDelivery] `json:"digital_product_delivery"`
	// Entitlements to attach (replaces all existing when present) Send empty array to
	// remove all, omit field to leave unchanged
	Entitlements param.Field[[]AttachProductEntitlementParam] `json:"entitlements"`
	// Product image id after its uploaded to S3
	ImageID param.Field[string] `json:"image_id" format:"uuid"`
	// Message sent to the customer upon license key activation.
	//
	// Only applicable if `license_key_enabled` is `true`. This message contains
	// instructions for activating the license key.
	//
	// deprecated: use entitlements instead
	LicenseKeyActivationMessage param.Field[string] `json:"license_key_activation_message"`
	// Limit for the number of activations for the license key.
	//
	// Only applicable if `license_key_enabled` is `true`. Represents the maximum
	// number of times the license key can be activated.
	//
	// deprecated: use entitlements instead
	LicenseKeyActivationsLimit param.Field[int64] `json:"license_key_activations_limit"`
	// Duration of the license key if enabled.
	//
	// Only applicable if `license_key_enabled` is `true`. Represents the duration in
	// days for which the license key is valid.
	//
	// deprecated: use entitlements instead
	LicenseKeyDuration param.Field[LicenseKeyDurationParam] `json:"license_key_duration"`
	// Whether the product requires a license key.
	//
	// If `true`, additional fields related to license key (duration, activations
	// limit, activation message) become applicable.
	//
	// deprecated: use entitlements instead
	LicenseKeyEnabled param.Field[bool] `json:"license_key_enabled"`
	// Additional metadata for the product
	Metadata param.Field[MetadataParam] `json:"metadata"`
	// Name of the product, optional and must be at most 100 characters.
	Name param.Field[string] `json:"name"`
	// Price details of the product.
	Price param.Field[PriceUnionParam] `json:"price"`
	// Update the pricing mode. Omit to leave unchanged; set to null to clear (which
	// archives all active localized rules for this product). Changing to a different
	// non-null mode also archives any rules whose mode doesn't match the new mode.
	PricingMode param.Field[PricingMode] `json:"pricing_mode"`
	// The note that the receipt email and the receipt PDF of a purchase show for this
	// product, 1 to 1000 characters, not only white space. Send `null` to remove the
	// note. Omit the field to keep the note.
	ReceiptNote param.Field[string] `json:"receipt_note"`
	// Tax category of the product.
	TaxCategory param.Field[TaxCategory] `json:"tax_category"`
}

func (r ProductUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Choose how you would like you digital product delivered
//
// deprecated: use entitlements instead
type ProductUpdateParamsDigitalProductDelivery struct {
	// External URL to digital product
	ExternalURL param.Field[string] `json:"external_url"`
	// Uploaded files ids of digital product
	Files param.Field[[]string] `json:"files" format:"uuid"`
	// Instructions to download and use the digital product
	Instructions param.Field[string] `json:"instructions"`
}

func (r ProductUpdateParamsDigitalProductDelivery) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ProductListParams struct {
	// List archived products
	Archived param.Field[bool] `query:"archived"`
	// filter by Brand id
	BrandID param.Field[string] `query:"brand_id"`
	// Shows the translated name, description and unit of the catalog entities in this
	// locale. The value must be a code from `GET /locales`, for example `fr`. A field
	// with no translation, an unknown code, or no code shows the base text.
	//
	// Do not send a text from a localized response back in a create or update request.
	// The base text then changes to the translated text.
	Locale param.Field[string] `query:"locale"`
	// Page number default is 0
	PageNumber param.Field[int64] `query:"page_number"`
	// Page size default is 10 max is 100
	PageSize param.Field[int64] `query:"page_size"`
	// Filter products by pricing type:
	//
	// - `true`: Show only recurring pricing products (e.g. subscriptions)
	// - `false`: Show only one-time price products
	// - `null` or absent: Show both types of products
	Recurring param.Field[bool] `query:"recurring"`
}

// URLQuery serializes [ProductListParams]'s query parameters as `url.Values`.
func (r ProductListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ProductUpdateFilesParams struct {
	FileName param.Field[string] `json:"file_name" api:"required"`
}

func (r ProductUpdateFilesParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
