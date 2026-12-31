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

// PaymentService contains methods and other services that help with interacting
// with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewPaymentService] method instead.
type PaymentService struct {
	Options []option.RequestOption
}

// NewPaymentService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewPaymentService(opts ...option.RequestOption) (r *PaymentService) {
	r = &PaymentService{}
	r.Options = opts
	return
}

// Deprecated: deprecated
func (r *PaymentService) New(ctx context.Context, body PaymentNewParams, opts ...option.RequestOption) (res *PaymentNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "payments"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

func (r *PaymentService) Get(ctx context.Context, paymentID string, opts ...option.RequestOption) (res *Payment, err error) {
	opts = slices.Concat(r.Options, opts)
	if paymentID == "" {
		err = errors.New("missing required payment_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("payments/%s", paymentID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

func (r *PaymentService) List(ctx context.Context, query PaymentListParams, opts ...option.RequestOption) (res *pagination.DefaultPageNumberPagination[PaymentListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "payments"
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

func (r *PaymentService) ListAutoPaging(ctx context.Context, query PaymentListParams, opts ...option.RequestOption) *pagination.DefaultPageNumberPaginationAutoPager[PaymentListResponse] {
	return pagination.NewDefaultPageNumberPaginationAutoPager(r.List(ctx, query, opts...))
}

func (r *PaymentService) Cancel(ctx context.Context, paymentID string, opts ...option.RequestOption) (res *Payment, err error) {
	opts = slices.Concat(r.Options, opts)
	if paymentID == "" {
		err = errors.New("missing required payment_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("payments/%s/cancel", paymentID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

func (r *PaymentService) GetLineItems(ctx context.Context, paymentID string, query PaymentGetLineItemsParams, opts ...option.RequestOption) (res *PaymentGetLineItemsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if paymentID == "" {
		err = errors.New("missing required payment_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("payments/%s/line-items", paymentID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

func (r *PaymentService) GetRetryState(ctx context.Context, paymentID string, opts ...option.RequestOption) (res *ManualRetryState, err error) {
	opts = slices.Concat(r.Options, opts)
	if paymentID == "" {
		err = errors.New("missing required payment_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("payments/%s/retry", paymentID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

func (r *PaymentService) Retry(ctx context.Context, paymentID string, opts ...option.RequestOption) (res *ManualRetry, err error) {
	opts = slices.Concat(r.Options, opts)
	if paymentID == "" {
		err = errors.New("missing required payment_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("payments/%s/retry", paymentID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// The policy links of one brand that the customer accepted at checkout.
type AcceptedPolicy struct {
	// The brand of the links. The business id is the primary brand.
	BrandID        string             `json:"brand_id" api:"required"`
	TermsOfService string             `json:"terms_of_service" api:"required"`
	PrivacyPolicy  string             `json:"privacy_policy" api:"nullable"`
	RefundPolicy   string             `json:"refund_policy" api:"nullable"`
	JSON           acceptedPolicyJSON `json:"-"`
}

// acceptedPolicyJSON contains the JSON metadata for the struct [AcceptedPolicy]
type acceptedPolicyJSON struct {
	BrandID        apijson.Field
	TermsOfService apijson.Field
	PrivacyPolicy  apijson.Field
	RefundPolicy   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *AcceptedPolicy) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r acceptedPolicyJSON) RawJSON() string {
	return r.raw
}

type AttachExistingCustomerParam struct {
	CustomerID param.Field[string] `json:"customer_id" api:"required"`
}

func (r AttachExistingCustomerParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r AttachExistingCustomerParam) implementsCustomerRequestUnionParam() {}

type BillingAddress struct {
	// Two-letter ISO country code (ISO 3166-1 alpha-2)
	Country CountryCode `json:"country" api:"required"`
	// City name
	City string `json:"city" api:"nullable"`
	// State or province name
	State string `json:"state" api:"nullable"`
	// Street address including house number and unit/apartment if applicable
	Street string `json:"street" api:"nullable"`
	// Postal code or ZIP code
	Zipcode string             `json:"zipcode" api:"nullable"`
	JSON    billingAddressJSON `json:"-"`
}

// billingAddressJSON contains the JSON metadata for the struct [BillingAddress]
type billingAddressJSON struct {
	Country     apijson.Field
	City        apijson.Field
	State       apijson.Field
	Street      apijson.Field
	Zipcode     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingAddressJSON) RawJSON() string {
	return r.raw
}

type BillingAddressParam struct {
	// Two-letter ISO country code (ISO 3166-1 alpha-2)
	Country param.Field[CountryCode] `json:"country" api:"required"`
	// City name
	City param.Field[string] `json:"city"`
	// State or province name
	State param.Field[string] `json:"state"`
	// Street address including house number and unit/apartment if applicable
	Street param.Field[string] `json:"street"`
	// Postal code or ZIP code
	Zipcode param.Field[string] `json:"zipcode"`
}

func (r BillingAddressParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The type of subscription charge that a payment is for.
//
// A payment has one invoice, and the invoice has one type. Thus each payment has
// one charge type. A payment that charges no subscription has no charge type.
//
//   - `new`: the first payment of one or more subscriptions. A retry of that payment
//     is also `new`. A cart with new subscriptions and one-time products is `new`.
//     Read the one-time products from `product_cart`.
//   - `renewal`: a charge at the billing date. A dunning retry and a manual retry of
//     that charge are also `renewal`. A `renewal` does not always extend the service
//     period. For example, the usage settlement of a paused subscription is a
//     `renewal` with `includes_usage` true and no entry in `service_periods`.
//     Examine `service_periods` before you extend access.
//   - `plan_change`: a charge for a plan change. The change applies now or at the
//     next billing date.
//   - `on_demand`: an on-demand charge of an on-demand subscription.
type ChargeType string

const (
	ChargeTypeNew        ChargeType = "new"
	ChargeTypeRenewal    ChargeType = "renewal"
	ChargeTypePlanChange ChargeType = "plan_change"
	ChargeTypeOnDemand   ChargeType = "on_demand"
)

func (r ChargeType) IsKnown() bool {
	switch r {
	case ChargeTypeNew, ChargeTypeRenewal, ChargeTypePlanChange, ChargeTypeOnDemand:
		return true
	}
	return false
}

// Customer's response to a custom field
type CustomFieldResponse struct {
	// Key matching the custom field definition
	Key string `json:"key" api:"required"`
	// Value provided by customer
	Value string                  `json:"value" api:"required"`
	JSON  customFieldResponseJSON `json:"-"`
}

// customFieldResponseJSON contains the JSON metadata for the struct
// [CustomFieldResponse]
type customFieldResponseJSON struct {
	Key         apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CustomFieldResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customFieldResponseJSON) RawJSON() string {
	return r.raw
}

type CustomerLimitedDetails struct {
	// Unique identifier for the customer
	CustomerID string `json:"customer_id" api:"required"`
	// Email address of the customer
	Email string `json:"email" api:"required"`
	// Full name of the customer
	Name string `json:"name" api:"required"`
	// Additional metadata associated with the customer
	Metadata Metadata `json:"metadata"`
	// Phone number of the customer
	PhoneNumber string                     `json:"phone_number" api:"nullable" format:"password"`
	JSON        customerLimitedDetailsJSON `json:"-"`
}

// customerLimitedDetailsJSON contains the JSON metadata for the struct
// [CustomerLimitedDetails]
type customerLimitedDetailsJSON struct {
	CustomerID  apijson.Field
	Email       apijson.Field
	Name        apijson.Field
	Metadata    apijson.Field
	PhoneNumber apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CustomerLimitedDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerLimitedDetailsJSON) RawJSON() string {
	return r.raw
}

type CustomerRequestParam struct {
	CustomerID param.Field[string] `json:"customer_id"`
	// Email is required for creating a new customer
	Email param.Field[string] `json:"email"`
	// Optional full name of the customer. If provided during session creation, it is
	// persisted and becomes immutable for the session. If omitted here, it can be
	// provided later via the confirm API.
	Name        param.Field[string] `json:"name"`
	PhoneNumber param.Field[string] `json:"phone_number" format:"password"`
}

func (r CustomerRequestParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CustomerRequestParam) implementsCustomerRequestUnionParam() {}

// Satisfied by [AttachExistingCustomerParam], [NewCustomerParam],
// [CustomerRequestParam].
type CustomerRequestUnionParam interface {
	implementsCustomerRequestUnionParam()
}

type IntentStatus string

const (
	IntentStatusSucceeded                      IntentStatus = "succeeded"
	IntentStatusFailed                         IntentStatus = "failed"
	IntentStatusCancelled                      IntentStatus = "cancelled"
	IntentStatusProcessing                     IntentStatus = "processing"
	IntentStatusRequiresCustomerAction         IntentStatus = "requires_customer_action"
	IntentStatusRequiresMerchantAction         IntentStatus = "requires_merchant_action"
	IntentStatusRequiresPaymentMethod          IntentStatus = "requires_payment_method"
	IntentStatusRequiresConfirmation           IntentStatus = "requires_confirmation"
	IntentStatusRequiresCapture                IntentStatus = "requires_capture"
	IntentStatusPartiallyCaptured              IntentStatus = "partially_captured"
	IntentStatusPartiallyCapturedAndCapturable IntentStatus = "partially_captured_and_capturable"
)

func (r IntentStatus) IsKnown() bool {
	switch r {
	case IntentStatusSucceeded, IntentStatusFailed, IntentStatusCancelled, IntentStatusProcessing, IntentStatusRequiresCustomerAction, IntentStatusRequiresMerchantAction, IntentStatusRequiresPaymentMethod, IntentStatusRequiresConfirmation, IntentStatusRequiresCapture, IntentStatusPartiallyCaptured, IntentStatusPartiallyCapturedAndCapturable:
		return true
	}
	return false
}

type ManualRetry struct {
	// The invoice the send charged.
	InvoiceID string `json:"invoice_id" api:"required"`
	// Always true on this route. Tells the row apart from an automatic attempt.
	IsManualRetry bool `json:"is_manual_retry" api:"required"`
	// The payment row this send created.
	PaymentID string `json:"payment_id" api:"required"`
	// Which attempt this send is, counting manual sends on the invoice.
	RetryAttempt int64 `json:"retry_attempt" api:"required"`
	SendsAllowed int64 `json:"sends_allowed" api:"required"`
	// Manual sends spent on this invoice, including this one.
	SendsUsed int64 `json:"sends_used" api:"required"`
	// When the next send becomes available. Null when no send is left.
	RetryAvailableAt time.Time `json:"retry_available_at" api:"nullable" format:"date-time"`
	// Outcome of the charge. `processing` means the processor has not settled it yet,
	// and the payment webhooks report the result.
	Status IntentStatus    `json:"status" api:"nullable"`
	JSON   manualRetryJSON `json:"-"`
}

// manualRetryJSON contains the JSON metadata for the struct [ManualRetry]
type manualRetryJSON struct {
	InvoiceID        apijson.Field
	IsManualRetry    apijson.Field
	PaymentID        apijson.Field
	RetryAttempt     apijson.Field
	SendsAllowed     apijson.Field
	SendsUsed        apijson.Field
	RetryAvailableAt apijson.Field
	Status           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *ManualRetry) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r manualRetryJSON) RawJSON() string {
	return r.raw
}

type ManualRetryState struct {
	CanRetry     bool  `json:"can_retry" api:"required"`
	SendsAllowed int64 `json:"sends_allowed" api:"required"`
	SendsUsed    int64 `json:"sends_used" api:"required"`
	// The number of the queued automatic retry, starting at 1.
	AutomaticRetryNumber int64 `json:"automatic_retry_number" api:"nullable"`
	// The number of automatic retries that the current configuration plans for this
	// invoice. It is never less than `automatic_retry_number`.
	AutomaticRetryTotal int64 `json:"automatic_retry_total" api:"nullable"`
	// When the next automatic retry on this invoice is scheduled. Null when no
	// automatic retry is queued or automatic retries are disabled.
	NextAutomaticRetryAt time.Time `json:"next_automatic_retry_at" api:"nullable" format:"date-time"`
	// The code `POST` would fail with. Null when `can_retry` is true.
	Reason string `json:"reason" api:"nullable"`
	// When the next send becomes available. Null when no send is left, or when the
	// block has nothing to do with the cooldown.
	RetryAvailableAt time.Time            `json:"retry_available_at" api:"nullable" format:"date-time"`
	JSON             manualRetryStateJSON `json:"-"`
}

// manualRetryStateJSON contains the JSON metadata for the struct
// [ManualRetryState]
type manualRetryStateJSON struct {
	CanRetry             apijson.Field
	SendsAllowed         apijson.Field
	SendsUsed            apijson.Field
	AutomaticRetryNumber apijson.Field
	AutomaticRetryTotal  apijson.Field
	NextAutomaticRetryAt apijson.Field
	Reason               apijson.Field
	RetryAvailableAt     apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *ManualRetryState) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r manualRetryStateJSON) RawJSON() string {
	return r.raw
}

type NewCustomerParam struct {
	// Email is required for creating a new customer
	Email param.Field[string] `json:"email" api:"required"`
	// Optional full name of the customer. If provided during session creation, it is
	// persisted and becomes immutable for the session. If omitted here, it can be
	// provided later via the confirm API.
	Name        param.Field[string] `json:"name"`
	PhoneNumber param.Field[string] `json:"phone_number" format:"password"`
}

func (r NewCustomerParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r NewCustomerParam) implementsCustomerRequestUnionParam() {}

type OneTimeProductCartItem struct {
	ProductID string `json:"product_id" api:"required"`
	Quantity  int64  `json:"quantity" api:"required"`
	// The add-ons of this product line. The payment charges each add-on one time.
	Addons []AttachAddon `json:"addons" api:"nullable"`
	// Amount the customer pays if pay_what_you_want is enabled. If disabled then
	// amount will be ignored Represented in the lowest denomination of the currency
	// (e.g., cents for USD). For example, to charge $1.00, pass `100`.
	Amount int64                      `json:"amount" api:"nullable"`
	JSON   oneTimeProductCartItemJSON `json:"-"`
}

// oneTimeProductCartItemJSON contains the JSON metadata for the struct
// [OneTimeProductCartItem]
type oneTimeProductCartItemJSON struct {
	ProductID   apijson.Field
	Quantity    apijson.Field
	Addons      apijson.Field
	Amount      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *OneTimeProductCartItem) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r oneTimeProductCartItemJSON) RawJSON() string {
	return r.raw
}

type OneTimeProductCartItemParam struct {
	ProductID param.Field[string] `json:"product_id" api:"required"`
	Quantity  param.Field[int64]  `json:"quantity" api:"required"`
	// The add-ons of this product line. The payment charges each add-on one time.
	Addons param.Field[[]AttachAddonParam] `json:"addons"`
	// Amount the customer pays if pay_what_you_want is enabled. If disabled then
	// amount will be ignored Represented in the lowest denomination of the currency
	// (e.g., cents for USD). For example, to charge $1.00, pass `100`.
	Amount param.Field[int64] `json:"amount"`
}

func (r OneTimeProductCartItemParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type Payment struct {
	// The policy links that the customer accepted, one item for each brand. Empty when
	// `terms_accepted` is false.
	AcceptedPolicies []AcceptedPolicy `json:"accepted_policies" api:"required"`
	// Billing address details for payments
	Billing BillingAddress `json:"billing" api:"required"`
	// brand id this payment belongs to
	BrandID string `json:"brand_id" api:"required"`
	// Identifier of the business associated with the payment
	BusinessID string `json:"business_id" api:"required"`
	// Timestamp when the payment was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Currency used for the payment
	Currency Currency `json:"currency" api:"required"`
	// Details about the customer who made the payment
	Customer CustomerLimitedDetails `json:"customer" api:"required"`
	// Whether the digital products purchased in this payment have been delivered.
	DigitalProductsDelivered bool `json:"digital_products_delivered" api:"required"`
	// List of disputes associated with this payment
	Disputes []Dispute `json:"disputes" api:"required"`
	// True when this payment also bills metered usage or credit overage. The usage is
	// for the billing cycle before the service period, not for the service period. The
	// value is set for each payment status. It is false when `charge_type` is null.
	IncludesUsage bool `json:"includes_usage" api:"required"`
	// True when one payment starts more than one subscription. Read this field to find
	// the payment type. Do not read the length of `subscription_ids`. Do not read
	// `subscription_id` for null.
	IsMultiSubscription bool `json:"is_multi_subscription" api:"required"`
	// Whether this payment was created solely to update a subscription's payment
	// method (a zero-/setup-amount charge). `false` for normal charges.
	IsUpdatePaymentMethod bool `json:"is_update_payment_method" api:"required"`
	// Additional custom data associated with the payment
	Metadata Metadata `json:"metadata" api:"required"`
	// Unique identifier for the payment
	PaymentID string `json:"payment_id" api:"required"`
	// Which processor handled this payment. `stripe` / `adyen` for BYOP routes (the
	// merchant's own payment connector); `dodo` for everything Dodo processed itself.
	PaymentProvider PaymentPaymentProvider `json:"payment_provider" api:"required"`
	// List of refunds issued for this payment
	Refunds []RefundListItem `json:"refunds" api:"required"`
	// Retry attempt number for subscription renewal payments. `0` for the original
	// payment, `1`+ for each scheduled off-session retry after a failed renewal.
	// Always `0` for non-subscription payments.
	RetryAttempt int64 `json:"retry_attempt" api:"required"`
	// The service period of each subscription that this payment pays for. The order is
	// the same as `subscription_ids`. For a plan change charge, the period starts at
	// the plan change and ends at the next billing date. The list is empty unless the
	// payment status is `succeeded`. The list is also empty for a one-time payment, an
	// on-demand charge, or a payment method update. The list is set for `new`,
	// `renewal` and `plan_change` charges that succeeded. It can be empty for some
	// zero-amount payments. A `renewal` with no entry for its subscription bills usage
	// only. That payment does not extend the service period.
	ServicePeriods []SubscriptionServicePeriod `json:"service_periods" api:"required"`
	// The amount that will be credited to your Dodo balance after currency conversion
	// and processing. Especially relevant for adaptive pricing where the customer's
	// payment currency differs from your settlement currency.
	SettlementAmount int64 `json:"settlement_amount" api:"required"`
	// The currency in which the settlement_amount will be credited to your Dodo
	// balance. This may differ from the customer's payment currency in adaptive
	// pricing scenarios.
	SettlementCurrency Currency `json:"settlement_currency" api:"required"`
	// Every subscription that this payment starts or charges, in a stable order. It is
	// empty for a one-time payment. It holds the value of `subscription_id` when the
	// payment names one subscription.
	SubscriptionIDs []string `json:"subscription_ids" api:"required"`
	// True when the customer accepted the policy links of the merchant at checkout. A
	// later payment of the same subscription (a renewal, a retry or a plan change)
	// shows the acceptance of the first payment of the subscription.
	TermsAccepted bool `json:"terms_accepted" api:"required"`
	// Total amount charged to the customer including tax, in the currency's smallest
	// unit (e.g. cents for USD, yen for JPY, fils for KWD — see the currency's decimal
	// places)
	TotalAmount int64 `json:"total_amount" api:"required"`
	// Expiry month of the card, as two digits from `01` to `12`. For Apple Pay and
	// Google Pay, this is the expiry of the wallet token, which can differ from the
	// expiry of the physical card.
	CardExpMonth string `json:"card_exp_month" api:"nullable"`
	// Expiry year of the card, as four digits, for example `2029`. For Apple Pay and
	// Google Pay, this is the expiry of the wallet token, which can differ from the
	// expiry of the physical card.
	CardExpYear string `json:"card_exp_year" api:"nullable"`
	// Cardholder name
	CardHolderName string `json:"card_holder_name" api:"nullable"`
	// ISO2 country code of the card
	CardIssuingCountry CountryCode `json:"card_issuing_country" api:"nullable"`
	// The last four digits of the card
	CardLastFour string `json:"card_last_four" api:"nullable"`
	// Card network, in lowercase, for example `visa`, `mastercard` or `amex`. Older
	// payments can carry other casing.
	CardNetwork string `json:"card_network" api:"nullable"`
	// The type of card, in lowercase: `credit`, `debit` or `prepaid`. Older payments
	// can carry other casing.
	CardType string `json:"card_type" api:"nullable"`
	// The type of subscription charge that this payment is for. Refer to `ChargeType`.
	// The value is set for each payment status, not only for `succeeded`. The value is
	// null when this payment charges no subscription.
	ChargeType ChargeType `json:"charge_type" api:"nullable"`
	// If payment is made using a checkout session, this field is set to the id of the
	// session.
	CheckoutSessionID string `json:"checkout_session_id" api:"nullable"`
	// Customer's responses to custom fields collected during checkout
	CustomFieldResponses []CustomFieldResponse `json:"custom_field_responses" api:"nullable"`
	// DEPRECATED: Use discounts instead. Returns the first discount's ID if present.
	//
	// Deprecated: Use `discounts` instead.
	DiscountID string `json:"discount_id" api:"nullable"`
	// All stacked discounts applied, ordered by position
	Discounts []DiscountDetail `json:"discounts" api:"nullable"`
	// An error code if the payment failed
	ErrorCode string `json:"error_code" api:"nullable"`
	// An error message if the payment failed. When `error_code` is a recognised
	// unified code, this is the merchant-facing headline + recommended action (Payment
	// Details copy) rather than the raw connector text.
	ErrorMessage string `json:"error_message" api:"nullable"`
	// Invoice ID for this payment. Uses India-specific invoice ID if available.
	InvoiceID string `json:"invoice_id" api:"nullable"`
	// DEPRECATED: Use `GET /invoices/payments/{payment_id}` with an API key. URL to
	// download the invoice PDF for this payment. The URL has no signed token. If the
	// business asks for a credential on its invoice links, the URL needs an API key.
	//
	// Deprecated: Use `GET /invoices/payments/{payment_id}` with an API key.
	InvoiceURL string `json:"invoice_url" api:"nullable"`
	// Checkout URL
	PaymentLink string `json:"payment_link" api:"nullable"`
	// Payment method used by customer (e.g. "card", "bank_transfer")
	PaymentMethod string `json:"payment_method" api:"nullable"`
	// Identifier of the saved payment method used for this payment, if any.
	PaymentMethodID string `json:"payment_method_id" api:"nullable"`
	// Specific type of payment method (e.g. "visa", "mastercard")
	PaymentMethodType string `json:"payment_method_type" api:"nullable"`
	// List of products purchased in a one-time payment
	ProductCart []PaymentProductCart `json:"product_cart" api:"nullable"`
	// Summary of the refund status for this payment. None if no succeeded refunds
	// exist.
	RefundStatus PaymentRefundStatus `json:"refund_status" api:"nullable"`
	// Dodo's fees for this payment, less any fee credit, in `settlement_currency`. It
	// is null until the fees are posted. Normally they are posted when the payment
	// succeeds. For IC++ pricing, it is null until the processor settles the payment.
	// It is also null when a fee row is in another currency, for example the USD BYOP
	// fee of a payment that settles in another currency.
	SettlementFee int64 `json:"settlement_fee" api:"nullable"`
	// This represents the portion of settlement_amount that corresponds to taxes
	// collected. Especially relevant for adaptive pricing where the tax component must
	// be tracked separately in your Dodo balance.
	SettlementTax int64 `json:"settlement_tax" api:"nullable"`
	// Current status of the payment intent
	Status IntentStatus `json:"status" api:"nullable"`
	// Identifier of the subscription if payment is part of a subscription. A
	// multi-subscription payment leaves this null, because no single subscription owns
	// the payment. Read `subscription_ids` for those.
	SubscriptionID string `json:"subscription_id" api:"nullable"`
	// Amount of tax collected in the currency's smallest unit (e.g. cents for USD, yen
	// for JPY, fils for KWD)
	Tax int64 `json:"tax" api:"nullable"`
	// The time when the customer accepted the policy links. Null when `terms_accepted`
	// is false.
	TermsAcceptedAt time.Time `json:"terms_accepted_at" api:"nullable" format:"date-time"`
	// How the cardholder completed the 3DS authentication. The value is null when the
	// processor does not report it.
	ThreeDSFlow ThreeDSFlow `json:"three_ds_flow" api:"nullable"`
	// The result of the 3DS authentication, as the processor reports it. The value is
	// null when the processor reports no 3DS data, for example when the payment did
	// not use 3DS.
	ThreeDSStatus ThreeDSStatus `json:"three_ds_status" api:"nullable"`
	// The 3DS protocol version, for example `2.2.0`. The value is null when the
	// processor does not report it.
	ThreeDSVersion string `json:"three_ds_version" api:"nullable"`
	// Timestamp when the payment was last updated
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// The upsell journey, when the payment is for an upsell offer. The value is null
	// for each other payment, also for the first payment of the journey. Refer to
	// `GET /upsell-journeys/{id}`.
	UpsellJourneyID string      `json:"upsell_journey_id" api:"nullable"`
	JSON            paymentJSON `json:"-"`
}

// paymentJSON contains the JSON metadata for the struct [Payment]
type paymentJSON struct {
	AcceptedPolicies         apijson.Field
	Billing                  apijson.Field
	BrandID                  apijson.Field
	BusinessID               apijson.Field
	CreatedAt                apijson.Field
	Currency                 apijson.Field
	Customer                 apijson.Field
	DigitalProductsDelivered apijson.Field
	Disputes                 apijson.Field
	IncludesUsage            apijson.Field
	IsMultiSubscription      apijson.Field
	IsUpdatePaymentMethod    apijson.Field
	Metadata                 apijson.Field
	PaymentID                apijson.Field
	PaymentProvider          apijson.Field
	Refunds                  apijson.Field
	RetryAttempt             apijson.Field
	ServicePeriods           apijson.Field
	SettlementAmount         apijson.Field
	SettlementCurrency       apijson.Field
	SubscriptionIDs          apijson.Field
	TermsAccepted            apijson.Field
	TotalAmount              apijson.Field
	CardExpMonth             apijson.Field
	CardExpYear              apijson.Field
	CardHolderName           apijson.Field
	CardIssuingCountry       apijson.Field
	CardLastFour             apijson.Field
	CardNetwork              apijson.Field
	CardType                 apijson.Field
	ChargeType               apijson.Field
	CheckoutSessionID        apijson.Field
	CustomFieldResponses     apijson.Field
	DiscountID               apijson.Field
	Discounts                apijson.Field
	ErrorCode                apijson.Field
	ErrorMessage             apijson.Field
	InvoiceID                apijson.Field
	InvoiceURL               apijson.Field
	PaymentLink              apijson.Field
	PaymentMethod            apijson.Field
	PaymentMethodID          apijson.Field
	PaymentMethodType        apijson.Field
	ProductCart              apijson.Field
	RefundStatus             apijson.Field
	SettlementFee            apijson.Field
	SettlementTax            apijson.Field
	Status                   apijson.Field
	SubscriptionID           apijson.Field
	Tax                      apijson.Field
	TermsAcceptedAt          apijson.Field
	ThreeDSFlow              apijson.Field
	ThreeDSStatus            apijson.Field
	ThreeDSVersion           apijson.Field
	UpdatedAt                apijson.Field
	UpsellJourneyID          apijson.Field
	raw                      string
	ExtraFields              map[string]apijson.Field
}

func (r *Payment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentJSON) RawJSON() string {
	return r.raw
}

// Which processor handled this payment. `stripe` / `adyen` for BYOP routes (the
// merchant's own payment connector); `dodo` for everything Dodo processed itself.
type PaymentPaymentProvider string

const (
	PaymentPaymentProviderStripe PaymentPaymentProvider = "stripe"
	PaymentPaymentProviderAdyen  PaymentPaymentProvider = "adyen"
	PaymentPaymentProviderDodo   PaymentPaymentProvider = "dodo"
)

func (r PaymentPaymentProvider) IsKnown() bool {
	switch r {
	case PaymentPaymentProviderStripe, PaymentPaymentProviderAdyen, PaymentPaymentProviderDodo:
		return true
	}
	return false
}

type PaymentProductCart struct {
	ProductID string `json:"product_id" api:"required"`
	Quantity  int64  `json:"quantity" api:"required"`
	// The add-ons of this product line. Empty when the line has no add-ons.
	Addons []AddonCartResponseItem `json:"addons"`
	JSON   paymentProductCartJSON  `json:"-"`
}

// paymentProductCartJSON contains the JSON metadata for the struct
// [PaymentProductCart]
type paymentProductCartJSON struct {
	ProductID   apijson.Field
	Quantity    apijson.Field
	Addons      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PaymentProductCart) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentProductCartJSON) RawJSON() string {
	return r.raw
}

// All supported payment method types.
//
// Used for disabled-payment-methods filtering and validation.
type PaymentMethodTypes string

const (
	PaymentMethodTypesACH                        PaymentMethodTypes = "ach"
	PaymentMethodTypesAffirm                     PaymentMethodTypes = "affirm"
	PaymentMethodTypesAfterpayClearpay           PaymentMethodTypes = "afterpay_clearpay"
	PaymentMethodTypesAlfamart                   PaymentMethodTypes = "alfamart"
	PaymentMethodTypesAliPay                     PaymentMethodTypes = "ali_pay"
	PaymentMethodTypesAliPayHk                   PaymentMethodTypes = "ali_pay_hk"
	PaymentMethodTypesAlma                       PaymentMethodTypes = "alma"
	PaymentMethodTypesAmazonPay                  PaymentMethodTypes = "amazon_pay"
	PaymentMethodTypesApplePay                   PaymentMethodTypes = "apple_pay"
	PaymentMethodTypesAtome                      PaymentMethodTypes = "atome"
	PaymentMethodTypesBacs                       PaymentMethodTypes = "bacs"
	PaymentMethodTypesBancontactCard             PaymentMethodTypes = "bancontact_card"
	PaymentMethodTypesBecs                       PaymentMethodTypes = "becs"
	PaymentMethodTypesBenefit                    PaymentMethodTypes = "benefit"
	PaymentMethodTypesBizum                      PaymentMethodTypes = "bizum"
	PaymentMethodTypesBlik                       PaymentMethodTypes = "blik"
	PaymentMethodTypesBoleto                     PaymentMethodTypes = "boleto"
	PaymentMethodTypesBcaBankTransfer            PaymentMethodTypes = "bca_bank_transfer"
	PaymentMethodTypesBniVa                      PaymentMethodTypes = "bni_va"
	PaymentMethodTypesBriVa                      PaymentMethodTypes = "bri_va"
	PaymentMethodTypesCardRedirect               PaymentMethodTypes = "card_redirect"
	PaymentMethodTypesCimbVa                     PaymentMethodTypes = "cimb_va"
	PaymentMethodTypesClassic                    PaymentMethodTypes = "classic"
	PaymentMethodTypesCredit                     PaymentMethodTypes = "credit"
	PaymentMethodTypesCryptoCurrency             PaymentMethodTypes = "crypto_currency"
	PaymentMethodTypesCashapp                    PaymentMethodTypes = "cashapp"
	PaymentMethodTypesDana                       PaymentMethodTypes = "dana"
	PaymentMethodTypesDanamonVa                  PaymentMethodTypes = "danamon_va"
	PaymentMethodTypesDebit                      PaymentMethodTypes = "debit"
	PaymentMethodTypesDuitNow                    PaymentMethodTypes = "duit_now"
	PaymentMethodTypesEfecty                     PaymentMethodTypes = "efecty"
	PaymentMethodTypesEft                        PaymentMethodTypes = "eft"
	PaymentMethodTypesEps                        PaymentMethodTypes = "eps"
	PaymentMethodTypesFps                        PaymentMethodTypes = "fps"
	PaymentMethodTypesEvoucher                   PaymentMethodTypes = "evoucher"
	PaymentMethodTypesGiropay                    PaymentMethodTypes = "giropay"
	PaymentMethodTypesGivex                      PaymentMethodTypes = "givex"
	PaymentMethodTypesGooglePay                  PaymentMethodTypes = "google_pay"
	PaymentMethodTypesGoPay                      PaymentMethodTypes = "go_pay"
	PaymentMethodTypesGcash                      PaymentMethodTypes = "gcash"
	PaymentMethodTypesIdeal                      PaymentMethodTypes = "ideal"
	PaymentMethodTypesInterac                    PaymentMethodTypes = "interac"
	PaymentMethodTypesIndomaret                  PaymentMethodTypes = "indomaret"
	PaymentMethodTypesKlarna                     PaymentMethodTypes = "klarna"
	PaymentMethodTypesKakaoPay                   PaymentMethodTypes = "kakao_pay"
	PaymentMethodTypesLocalBankRedirect          PaymentMethodTypes = "local_bank_redirect"
	PaymentMethodTypesMandiriVa                  PaymentMethodTypes = "mandiri_va"
	PaymentMethodTypesKnet                       PaymentMethodTypes = "knet"
	PaymentMethodTypesMBWay                      PaymentMethodTypes = "mb_way"
	PaymentMethodTypesMobilePay                  PaymentMethodTypes = "mobile_pay"
	PaymentMethodTypesMomo                       PaymentMethodTypes = "momo"
	PaymentMethodTypesMomoAtm                    PaymentMethodTypes = "momo_atm"
	PaymentMethodTypesMultibanco                 PaymentMethodTypes = "multibanco"
	PaymentMethodTypesOnlineBankingThailand      PaymentMethodTypes = "online_banking_thailand"
	PaymentMethodTypesOnlineBankingCzechRepublic PaymentMethodTypes = "online_banking_czech_republic"
	PaymentMethodTypesOnlineBankingFinland       PaymentMethodTypes = "online_banking_finland"
	PaymentMethodTypesOnlineBankingFpx           PaymentMethodTypes = "online_banking_fpx"
	PaymentMethodTypesOnlineBankingPoland        PaymentMethodTypes = "online_banking_poland"
	PaymentMethodTypesOnlineBankingSlovakia      PaymentMethodTypes = "online_banking_slovakia"
	PaymentMethodTypesOxxo                       PaymentMethodTypes = "oxxo"
	PaymentMethodTypesPagoEfectivo               PaymentMethodTypes = "pago_efectivo"
	PaymentMethodTypesPermataBankTransfer        PaymentMethodTypes = "permata_bank_transfer"
	PaymentMethodTypesOpenBankingUk              PaymentMethodTypes = "open_banking_uk"
	PaymentMethodTypesPayBright                  PaymentMethodTypes = "pay_bright"
	PaymentMethodTypesPaypal                     PaymentMethodTypes = "paypal"
	PaymentMethodTypesPaze                       PaymentMethodTypes = "paze"
	PaymentMethodTypesPix                        PaymentMethodTypes = "pix"
	PaymentMethodTypesPaySafeCard                PaymentMethodTypes = "pay_safe_card"
	PaymentMethodTypesPrzelewy24                 PaymentMethodTypes = "przelewy24"
	PaymentMethodTypesPromptPay                  PaymentMethodTypes = "prompt_pay"
	PaymentMethodTypesPse                        PaymentMethodTypes = "pse"
	PaymentMethodTypesRedCompra                  PaymentMethodTypes = "red_compra"
	PaymentMethodTypesRedPagos                   PaymentMethodTypes = "red_pagos"
	PaymentMethodTypesSamsungPay                 PaymentMethodTypes = "samsung_pay"
	PaymentMethodTypesSepa                       PaymentMethodTypes = "sepa"
	PaymentMethodTypesSepaBankTransfer           PaymentMethodTypes = "sepa_bank_transfer"
	PaymentMethodTypesSofort                     PaymentMethodTypes = "sofort"
	PaymentMethodTypesSwish                      PaymentMethodTypes = "swish"
	PaymentMethodTypesTouchNGo                   PaymentMethodTypes = "touch_n_go"
	PaymentMethodTypesTrustly                    PaymentMethodTypes = "trustly"
	PaymentMethodTypesTwint                      PaymentMethodTypes = "twint"
	PaymentMethodTypesUpiCollect                 PaymentMethodTypes = "upi_collect"
	PaymentMethodTypesUpiIntent                  PaymentMethodTypes = "upi_intent"
	PaymentMethodTypesVipps                      PaymentMethodTypes = "vipps"
	PaymentMethodTypesVietQr                     PaymentMethodTypes = "viet_qr"
	PaymentMethodTypesVenmo                      PaymentMethodTypes = "venmo"
	PaymentMethodTypesWalley                     PaymentMethodTypes = "walley"
	PaymentMethodTypesWeChatPay                  PaymentMethodTypes = "we_chat_pay"
	PaymentMethodTypesSevenEleven                PaymentMethodTypes = "seven_eleven"
	PaymentMethodTypesLawson                     PaymentMethodTypes = "lawson"
	PaymentMethodTypesMiniStop                   PaymentMethodTypes = "mini_stop"
	PaymentMethodTypesFamilyMart                 PaymentMethodTypes = "family_mart"
	PaymentMethodTypesSeicomart                  PaymentMethodTypes = "seicomart"
	PaymentMethodTypesPayEasy                    PaymentMethodTypes = "pay_easy"
	PaymentMethodTypesLocalBankTransfer          PaymentMethodTypes = "local_bank_transfer"
	PaymentMethodTypesMifinity                   PaymentMethodTypes = "mifinity"
	PaymentMethodTypesOpenBankingPis             PaymentMethodTypes = "open_banking_pis"
	PaymentMethodTypesDirectCarrierBilling       PaymentMethodTypes = "direct_carrier_billing"
	PaymentMethodTypesInstantBankTransfer        PaymentMethodTypes = "instant_bank_transfer"
	PaymentMethodTypesBillie                     PaymentMethodTypes = "billie"
	PaymentMethodTypesZip                        PaymentMethodTypes = "zip"
	PaymentMethodTypesRevolutPay                 PaymentMethodTypes = "revolut_pay"
	PaymentMethodTypesNaverPay                   PaymentMethodTypes = "naver_pay"
	PaymentMethodTypesPayco                      PaymentMethodTypes = "payco"
	PaymentMethodTypesSatispay                   PaymentMethodTypes = "satispay"
	PaymentMethodTypesSplitit                    PaymentMethodTypes = "splitit"
	PaymentMethodTypesStripeLink                 PaymentMethodTypes = "stripe_link"
	PaymentMethodTypesRabbitLinePay              PaymentMethodTypes = "rabbit_line_pay"
	PaymentMethodTypesPayu                       PaymentMethodTypes = "payu"
	PaymentMethodTypesMybank                     PaymentMethodTypes = "mybank"
	PaymentMethodTypesSkrill                     PaymentMethodTypes = "skrill"
	PaymentMethodTypesSpei                       PaymentMethodTypes = "spei"
)

func (r PaymentMethodTypes) IsKnown() bool {
	switch r {
	case PaymentMethodTypesACH, PaymentMethodTypesAffirm, PaymentMethodTypesAfterpayClearpay, PaymentMethodTypesAlfamart, PaymentMethodTypesAliPay, PaymentMethodTypesAliPayHk, PaymentMethodTypesAlma, PaymentMethodTypesAmazonPay, PaymentMethodTypesApplePay, PaymentMethodTypesAtome, PaymentMethodTypesBacs, PaymentMethodTypesBancontactCard, PaymentMethodTypesBecs, PaymentMethodTypesBenefit, PaymentMethodTypesBizum, PaymentMethodTypesBlik, PaymentMethodTypesBoleto, PaymentMethodTypesBcaBankTransfer, PaymentMethodTypesBniVa, PaymentMethodTypesBriVa, PaymentMethodTypesCardRedirect, PaymentMethodTypesCimbVa, PaymentMethodTypesClassic, PaymentMethodTypesCredit, PaymentMethodTypesCryptoCurrency, PaymentMethodTypesCashapp, PaymentMethodTypesDana, PaymentMethodTypesDanamonVa, PaymentMethodTypesDebit, PaymentMethodTypesDuitNow, PaymentMethodTypesEfecty, PaymentMethodTypesEft, PaymentMethodTypesEps, PaymentMethodTypesFps, PaymentMethodTypesEvoucher, PaymentMethodTypesGiropay, PaymentMethodTypesGivex, PaymentMethodTypesGooglePay, PaymentMethodTypesGoPay, PaymentMethodTypesGcash, PaymentMethodTypesIdeal, PaymentMethodTypesInterac, PaymentMethodTypesIndomaret, PaymentMethodTypesKlarna, PaymentMethodTypesKakaoPay, PaymentMethodTypesLocalBankRedirect, PaymentMethodTypesMandiriVa, PaymentMethodTypesKnet, PaymentMethodTypesMBWay, PaymentMethodTypesMobilePay, PaymentMethodTypesMomo, PaymentMethodTypesMomoAtm, PaymentMethodTypesMultibanco, PaymentMethodTypesOnlineBankingThailand, PaymentMethodTypesOnlineBankingCzechRepublic, PaymentMethodTypesOnlineBankingFinland, PaymentMethodTypesOnlineBankingFpx, PaymentMethodTypesOnlineBankingPoland, PaymentMethodTypesOnlineBankingSlovakia, PaymentMethodTypesOxxo, PaymentMethodTypesPagoEfectivo, PaymentMethodTypesPermataBankTransfer, PaymentMethodTypesOpenBankingUk, PaymentMethodTypesPayBright, PaymentMethodTypesPaypal, PaymentMethodTypesPaze, PaymentMethodTypesPix, PaymentMethodTypesPaySafeCard, PaymentMethodTypesPrzelewy24, PaymentMethodTypesPromptPay, PaymentMethodTypesPse, PaymentMethodTypesRedCompra, PaymentMethodTypesRedPagos, PaymentMethodTypesSamsungPay, PaymentMethodTypesSepa, PaymentMethodTypesSepaBankTransfer, PaymentMethodTypesSofort, PaymentMethodTypesSwish, PaymentMethodTypesTouchNGo, PaymentMethodTypesTrustly, PaymentMethodTypesTwint, PaymentMethodTypesUpiCollect, PaymentMethodTypesUpiIntent, PaymentMethodTypesVipps, PaymentMethodTypesVietQr, PaymentMethodTypesVenmo, PaymentMethodTypesWalley, PaymentMethodTypesWeChatPay, PaymentMethodTypesSevenEleven, PaymentMethodTypesLawson, PaymentMethodTypesMiniStop, PaymentMethodTypesFamilyMart, PaymentMethodTypesSeicomart, PaymentMethodTypesPayEasy, PaymentMethodTypesLocalBankTransfer, PaymentMethodTypesMifinity, PaymentMethodTypesOpenBankingPis, PaymentMethodTypesDirectCarrierBilling, PaymentMethodTypesInstantBankTransfer, PaymentMethodTypesBillie, PaymentMethodTypesZip, PaymentMethodTypesRevolutPay, PaymentMethodTypesNaverPay, PaymentMethodTypesPayco, PaymentMethodTypesSatispay, PaymentMethodTypesSplitit, PaymentMethodTypesStripeLink, PaymentMethodTypesRabbitLinePay, PaymentMethodTypesPayu, PaymentMethodTypesMybank, PaymentMethodTypesSkrill, PaymentMethodTypesSpei:
		return true
	}
	return false
}

type PaymentRefundStatus string

const (
	PaymentRefundStatusPartial PaymentRefundStatus = "partial"
	PaymentRefundStatusFull    PaymentRefundStatus = "full"
)

func (r PaymentRefundStatus) IsKnown() bool {
	switch r {
	case PaymentRefundStatusPartial, PaymentRefundStatusFull:
		return true
	}
	return false
}

type RefundListItem struct {
	// The unique identifier of the business issuing the refund.
	BusinessID string `json:"business_id" api:"required"`
	// The timestamp of when the refund was created in UTC.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// If true the refund is a partial refund
	IsPartial bool `json:"is_partial" api:"required"`
	// True when Dodo Payments made this refund automatically because of an Ethoca
	// alert on the payment. An Ethoca alert refund is always a full refund.
	IsRefundedByEthoca bool `json:"is_refunded_by_ethoca" api:"required"`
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
	Reason string             `json:"reason" api:"nullable"`
	JSON   refundListItemJSON `json:"-"`
}

// refundListItemJSON contains the JSON metadata for the struct [RefundListItem]
type refundListItemJSON struct {
	BusinessID                apijson.Field
	CreatedAt                 apijson.Field
	IsPartial                 apijson.Field
	IsRefundedByEthoca        apijson.Field
	PaymentID                 apijson.Field
	RefundID                  apijson.Field
	Status                    apijson.Field
	Amount                    apijson.Field
	Currency                  apijson.Field
	NetworkReference          apijson.Field
	NetworkReferenceType      apijson.Field
	NetworkReferenceUpdatedAt apijson.Field
	Reason                    apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *RefundListItem) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r refundListItemJSON) RawJSON() string {
	return r.raw
}

// The service period that a payment pays for, for one subscription.
type SubscriptionServicePeriod struct {
	// End of the service period.
	EndsAt time.Time `json:"ends_at" api:"required" format:"date-time"`
	// The part of one full billing period that the plan charge pays for. The value
	// `"1"` is a full period. A value less than 1 is a partial period, for example
	// after a plan change that keeps the billing cycle. For a plan change, this is the
	// value of the new plan. The credit for the old plan is not in this value.
	ProrationFactor string `json:"proration_factor" api:"required"`
	// Start of the service period. For a renewal, this is the billing date. For a plan
	// change that applies at the next billing date, this is the time when the change
	// applied. This time can be some minutes after the billing date.
	StartsAt time.Time `json:"starts_at" api:"required" format:"date-time"`
	// Identifier of the subscription.
	SubscriptionID string                        `json:"subscription_id" api:"required"`
	JSON           subscriptionServicePeriodJSON `json:"-"`
}

// subscriptionServicePeriodJSON contains the JSON metadata for the struct
// [SubscriptionServicePeriod]
type subscriptionServicePeriodJSON struct {
	EndsAt          apijson.Field
	ProrationFactor apijson.Field
	StartsAt        apijson.Field
	SubscriptionID  apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *SubscriptionServicePeriod) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionServicePeriodJSON) RawJSON() string {
	return r.raw
}

// How the cardholder completed the 3DS authentication.
type ThreeDSFlow string

const (
	ThreeDSFlowChallenge    ThreeDSFlow = "challenge"
	ThreeDSFlowFrictionless ThreeDSFlow = "frictionless"
)

func (r ThreeDSFlow) IsKnown() bool {
	switch r {
	case ThreeDSFlowChallenge, ThreeDSFlowFrictionless:
		return true
	}
	return false
}

// The result of the 3DS authentication of a card payment, as the processor reports
// it.
type ThreeDSStatus string

const (
	ThreeDSStatusAuthenticated       ThreeDSStatus = "authenticated"
	ThreeDSStatusAttemptAcknowledged ThreeDSStatus = "attempt_acknowledged"
	ThreeDSStatusExempted            ThreeDSStatus = "exempted"
	ThreeDSStatusFailed              ThreeDSStatus = "failed"
	ThreeDSStatusNotSupported        ThreeDSStatus = "not_supported"
	ThreeDSStatusProcessingError     ThreeDSStatus = "processing_error"
)

func (r ThreeDSStatus) IsKnown() bool {
	switch r {
	case ThreeDSStatusAuthenticated, ThreeDSStatusAttemptAcknowledged, ThreeDSStatusExempted, ThreeDSStatusFailed, ThreeDSStatusNotSupported, ThreeDSStatusProcessingError:
		return true
	}
	return false
}

type PaymentNewResponse struct {
	// Client secret used to load Dodo checkout SDK NOTE : Dodo checkout SDK will be
	// coming soon
	ClientSecret string `json:"client_secret" api:"required" format:"password"`
	// Limited details about the customer making the payment
	Customer CustomerLimitedDetails `json:"customer" api:"required"`
	// Additional metadata associated with the payment
	Metadata Metadata `json:"metadata" api:"required"`
	// Unique identifier for the payment
	PaymentID string `json:"payment_id" api:"required"`
	// Total amount of the payment in the currency's smallest unit (cents for USD, yen
	// for JPY, fils for KWD)
	TotalAmount int64 `json:"total_amount" api:"required"`
	// DEPRECATED: Use discount_ids instead. Returns the first discount's ID if
	// present.
	//
	// Deprecated: Use `discounts` instead.
	DiscountID string `json:"discount_id" api:"nullable"`
	// All stacked discount IDs applied, in order of application
	DiscountIDs []string `json:"discount_ids" api:"nullable"`
	// Expiry timestamp of the payment link
	ExpiresOn time.Time `json:"expires_on" api:"nullable" format:"date-time"`
	// Optional URL to a hosted payment page
	PaymentLink string `json:"payment_link" api:"nullable"`
	// Optional list of products included in the payment
	ProductCart []OneTimeProductCartItem `json:"product_cart" api:"nullable"`
	JSON        paymentNewResponseJSON   `json:"-"`
}

// paymentNewResponseJSON contains the JSON metadata for the struct
// [PaymentNewResponse]
type paymentNewResponseJSON struct {
	ClientSecret apijson.Field
	Customer     apijson.Field
	Metadata     apijson.Field
	PaymentID    apijson.Field
	TotalAmount  apijson.Field
	DiscountID   apijson.Field
	DiscountIDs  apijson.Field
	ExpiresOn    apijson.Field
	PaymentLink  apijson.Field
	ProductCart  apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *PaymentNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentNewResponseJSON) RawJSON() string {
	return r.raw
}

type PaymentListResponse struct {
	// The country of the billing address of the payment.
	BillingCountry           CountryCode            `json:"billing_country" api:"required"`
	BrandID                  string                 `json:"brand_id" api:"required"`
	CreatedAt                time.Time              `json:"created_at" api:"required" format:"date-time"`
	Currency                 Currency               `json:"currency" api:"required"`
	Customer                 CustomerLimitedDetails `json:"customer" api:"required"`
	DigitalProductsDelivered bool                   `json:"digital_products_delivered" api:"required"`
	HasLicenseKey            bool                   `json:"has_license_key" api:"required"`
	// True when this payment also bills metered usage or credit overage. The usage is
	// for the billing cycle before the service period, not for the service period. The
	// value is set for each payment status. It is false when `charge_type` is null.
	IncludesUsage bool `json:"includes_usage" api:"required"`
	// True when one payment starts more than one subscription. Read this field to find
	// the payment type. Do not read the length of `subscription_ids`. Do not read
	// `subscription_id` for null.
	IsMultiSubscription bool `json:"is_multi_subscription" api:"required"`
	// Arbitrary key-value metadata. Values can be string, integer, number, or boolean.
	Metadata  Metadata `json:"metadata" api:"required"`
	PaymentID string   `json:"payment_id" api:"required"`
	// Which processor handled this payment. `stripe` / `adyen` for BYOP routes (the
	// merchant's own payment connector); `dodo` for everything Dodo processed itself.
	PaymentProvider PaymentListResponsePaymentProvider `json:"payment_provider" api:"required"`
	// The retry attempt number of this payment. The value is `0` for the original
	// payment. Each retry after a failed subscription renewal adds `1`. The value is
	// always `0` for a payment that is not for a subscription.
	RetryAttempt int64 `json:"retry_attempt" api:"required"`
	// The service period of each subscription that this payment pays for. The order is
	// the same as `subscription_ids`. For a plan change charge, the period starts at
	// the plan change and ends at the next billing date. The list is empty unless the
	// payment status is `succeeded`. The list is also empty for a one-time payment, an
	// on-demand charge, or a payment method update. The list is set for `new`,
	// `renewal` and `plan_change` charges that succeeded. It can be empty for some
	// zero-amount payments. A `renewal` with no entry for its subscription bills usage
	// only. That payment does not extend the service period.
	ServicePeriods []SubscriptionServicePeriod `json:"service_periods" api:"required"`
	// Every subscription that this payment starts or charges, in a stable order. It is
	// empty for a one-time payment. It holds the value of `subscription_id` when the
	// payment names one subscription.
	SubscriptionIDs []string `json:"subscription_ids" api:"required"`
	TotalAmount     int64    `json:"total_amount" api:"required"`
	// Expiry month of the card, as two digits from `01` to `12`. For Apple Pay and
	// Google Pay, this is the expiry of the wallet token, which can differ from the
	// expiry of the physical card.
	CardExpMonth string `json:"card_exp_month" api:"nullable"`
	// Expiry year of the card, as four digits, for example `2029`. For Apple Pay and
	// Google Pay, this is the expiry of the wallet token, which can differ from the
	// expiry of the physical card.
	CardExpYear string `json:"card_exp_year" api:"nullable"`
	// The last four digits of the card
	CardLastFour string `json:"card_last_four" api:"nullable"`
	// Card network, in lowercase, for example `visa`, `mastercard` or `amex`. Older
	// payments can carry other casing.
	CardNetwork string `json:"card_network" api:"nullable"`
	// The type of card, in lowercase: `credit`, `debit` or `prepaid`. Older payments
	// can carry other casing.
	CardType string `json:"card_type" api:"nullable"`
	// The type of subscription charge that this payment is for. Refer to `ChargeType`.
	// The value is set for each payment status, not only for `succeeded`. The value is
	// null when this payment charges no subscription.
	ChargeType ChargeType `json:"charge_type" api:"nullable"`
	// The ID of the checkout session for this payment. The value is null when the
	// payment does not use a checkout session.
	CheckoutSessionID string `json:"checkout_session_id" api:"nullable"`
	// The most recent dispute status for this payment. None if no disputes exist.
	DisputeStatus DisputeStatus `json:"dispute_status" api:"nullable"`
	// Invoice ID for this payment. Uses India-specific invoice ID if available.
	InvoiceID string `json:"invoice_id" api:"nullable"`
	// DEPRECATED: Use `GET /invoices/payments/{payment_id}` with an API key. URL to
	// download the invoice PDF for this payment. The URL has no signed token. If the
	// business asks for a credential on its invoice links, the URL needs an API key.
	//
	// Deprecated: Use `GET /invoices/payments/{payment_id}` with an API key.
	InvoiceURL        string `json:"invoice_url" api:"nullable"`
	PaymentMethod     string `json:"payment_method" api:"nullable"`
	PaymentMethodType string `json:"payment_method_type" api:"nullable"`
	// Summary of the refund status for this payment. None if no succeeded refunds
	// exist.
	RefundStatus   PaymentRefundStatus `json:"refund_status" api:"nullable"`
	Status         IntentStatus        `json:"status" api:"nullable"`
	SubscriptionID string              `json:"subscription_id" api:"nullable"`
	// How the cardholder completed the 3DS authentication. The value is null when the
	// processor does not report it.
	ThreeDSFlow ThreeDSFlow `json:"three_ds_flow" api:"nullable"`
	// The result of the 3DS authentication, as the processor reports it. The value is
	// null when the processor reports no 3DS data, for example when the payment did
	// not use 3DS.
	ThreeDSStatus ThreeDSStatus `json:"three_ds_status" api:"nullable"`
	// The 3DS protocol version, for example `2.2.0`. The value is null when the
	// processor does not report it.
	ThreeDSVersion string `json:"three_ds_version" api:"nullable"`
	// The upsell journey, when the payment is for an upsell offer. The value is null
	// for each other payment, also for the first payment of the journey. Refer to
	// `GET /upsell-journeys/{id}`.
	UpsellJourneyID string                  `json:"upsell_journey_id" api:"nullable"`
	JSON            paymentListResponseJSON `json:"-"`
}

// paymentListResponseJSON contains the JSON metadata for the struct
// [PaymentListResponse]
type paymentListResponseJSON struct {
	BillingCountry           apijson.Field
	BrandID                  apijson.Field
	CreatedAt                apijson.Field
	Currency                 apijson.Field
	Customer                 apijson.Field
	DigitalProductsDelivered apijson.Field
	HasLicenseKey            apijson.Field
	IncludesUsage            apijson.Field
	IsMultiSubscription      apijson.Field
	Metadata                 apijson.Field
	PaymentID                apijson.Field
	PaymentProvider          apijson.Field
	RetryAttempt             apijson.Field
	ServicePeriods           apijson.Field
	SubscriptionIDs          apijson.Field
	TotalAmount              apijson.Field
	CardExpMonth             apijson.Field
	CardExpYear              apijson.Field
	CardLastFour             apijson.Field
	CardNetwork              apijson.Field
	CardType                 apijson.Field
	ChargeType               apijson.Field
	CheckoutSessionID        apijson.Field
	DisputeStatus            apijson.Field
	InvoiceID                apijson.Field
	InvoiceURL               apijson.Field
	PaymentMethod            apijson.Field
	PaymentMethodType        apijson.Field
	RefundStatus             apijson.Field
	Status                   apijson.Field
	SubscriptionID           apijson.Field
	ThreeDSFlow              apijson.Field
	ThreeDSStatus            apijson.Field
	ThreeDSVersion           apijson.Field
	UpsellJourneyID          apijson.Field
	raw                      string
	ExtraFields              map[string]apijson.Field
}

func (r *PaymentListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentListResponseJSON) RawJSON() string {
	return r.raw
}

// Which processor handled this payment. `stripe` / `adyen` for BYOP routes (the
// merchant's own payment connector); `dodo` for everything Dodo processed itself.
type PaymentListResponsePaymentProvider string

const (
	PaymentListResponsePaymentProviderStripe PaymentListResponsePaymentProvider = "stripe"
	PaymentListResponsePaymentProviderAdyen  PaymentListResponsePaymentProvider = "adyen"
	PaymentListResponsePaymentProviderDodo   PaymentListResponsePaymentProvider = "dodo"
)

func (r PaymentListResponsePaymentProvider) IsKnown() bool {
	switch r {
	case PaymentListResponsePaymentProviderStripe, PaymentListResponsePaymentProviderAdyen, PaymentListResponsePaymentProviderDodo:
		return true
	}
	return false
}

type PaymentGetLineItemsResponse struct {
	Currency Currency                          `json:"currency" api:"required"`
	Items    []PaymentGetLineItemsResponseItem `json:"items" api:"required"`
	// False when the payment method does not allow a partial refund of this payment.
	PartialRefundAllowed bool                            `json:"partial_refund_allowed" api:"required"`
	JSON                 paymentGetLineItemsResponseJSON `json:"-"`
}

// paymentGetLineItemsResponseJSON contains the JSON metadata for the struct
// [PaymentGetLineItemsResponse]
type paymentGetLineItemsResponseJSON struct {
	Currency             apijson.Field
	Items                apijson.Field
	PartialRefundAllowed apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *PaymentGetLineItemsResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentGetLineItemsResponseJSON) RawJSON() string {
	return r.raw
}

type PaymentGetLineItemsResponseItem struct {
	Amount           int64                               `json:"amount" api:"required"`
	ItemsID          string                              `json:"items_id" api:"required"`
	RefundableAmount int64                               `json:"refundable_amount" api:"required"`
	Tax              int64                               `json:"tax" api:"required"`
	Description      string                              `json:"description" api:"nullable"`
	Name             string                              `json:"name" api:"nullable"`
	JSON             paymentGetLineItemsResponseItemJSON `json:"-"`
}

// paymentGetLineItemsResponseItemJSON contains the JSON metadata for the struct
// [PaymentGetLineItemsResponseItem]
type paymentGetLineItemsResponseItemJSON struct {
	Amount           apijson.Field
	ItemsID          apijson.Field
	RefundableAmount apijson.Field
	Tax              apijson.Field
	Description      apijson.Field
	Name             apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *PaymentGetLineItemsResponseItem) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentGetLineItemsResponseItemJSON) RawJSON() string {
	return r.raw
}

type PaymentNewParams struct {
	// Billing address details for the payment
	Billing param.Field[BillingAddressParam] `json:"billing" api:"required"`
	// Customer information for the payment
	Customer param.Field[CustomerRequestUnionParam] `json:"customer" api:"required"`
	// List of products in the cart. Must contain at least 1 and at most 100 items.
	ProductCart param.Field[[]OneTimeProductCartItemParam] `json:"product_cart" api:"required"`
	// Whether adaptive currency fees should be included in the price (true) or added
	// on top (false). If not specified, defaults to the business-level setting.
	AdaptiveCurrencyFeesInclusive param.Field[bool] `json:"adaptive_currency_fees_inclusive"`
	// If false, the customer gets no upsell offers after this purchase. The offers
	// come from the live upsell funnel of a product in the cart. You must also set
	// `payment_link` to true.
	//
	// Default is true
	AllowUpsell param.Field[bool] `json:"allow_upsell"`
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
	// Override merchant default 3DS behaviour for this payment
	Force3DS param.Field[bool] `json:"force_3ds"`
	// Additional metadata associated with the payment. Defaults to empty if not
	// provided.
	Metadata param.Field[MetadataParam] `json:"metadata"`
	// Whether to generate a payment link. Defaults to false if not specified.
	PaymentLink param.Field[bool] `json:"payment_link"`
	// Optional payment method ID to use for this payment. If provided, customer_id
	// must also be provided. The payment method will be validated for eligibility with
	// the payment's currency.
	PaymentMethodID param.Field[string] `json:"payment_method_id"`
	// If true, redirects the customer immediately after payment completion False by
	// default
	RedirectImmediately param.Field[bool] `json:"redirect_immediately"`
	// If true, the customer's phone number is required to create this payment.
	// Typically set alongside `payment_link=true` so merchants can enforce phone
	// collection on the hosted payment page. Defaults to false.
	RequirePhoneNumber param.Field[bool] `json:"require_phone_number"`
	// Optional URL to redirect the customer after payment. Must be a valid URL if
	// provided.
	ReturnURL param.Field[string] `json:"return_url"`
	// If true, returns a shortened payment link. Defaults to false if not specified.
	ShortLink param.Field[bool] `json:"short_link"`
	// Display saved payment methods of a returning customer False by default
	ShowSavedPaymentMethods param.Field[bool] `json:"show_saved_payment_methods"`
	// Tax ID in case the payment is B2B. If tax id validation fails the payment
	// creation will fail
	TaxID param.Field[string] `json:"tax_id"`
}

func (r PaymentNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type PaymentListParams struct {
	// Filter by the billing country. Each payment in the list has one of these
	// countries.
	BillingCountry param.Field[[]PaymentListParamsBillingCountry] `query:"billing_country"`
	// filter by Brand id
	BrandID param.Field[string] `query:"brand_id"`
	// Filter by the card network, for example `Visa` or `Mastercard`. The filter
	// ignores the case of letters. Each payment in the list has one of these networks.
	CardNetwork param.Field[[]string] `query:"card_network"`
	// Get events after this created time
	CreatedAtGte param.Field[time.Time] `query:"created_at_gte" format:"date-time"`
	// Get events created before this time
	CreatedAtLte param.Field[time.Time] `query:"created_at_lte" format:"date-time"`
	// Filter by currency
	Currency param.Field[PaymentListParamsCurrency] `query:"currency"`
	// Filter by customer id
	CustomerID param.Field[string] `query:"customer_id"`
	// With `true`, the list has only the payments with a minimum of one dispute. With
	// `false`, the list has only the payments with no dispute.
	HasDispute param.Field[bool] `query:"has_dispute"`
	// With `true`, the list has only the payments with a minimum of one succeeded
	// refund. With `false`, the list has only the payments with no succeeded refund.
	HasRefund param.Field[bool] `query:"has_refund"`
	// Page number default is 0. Capped to bound OFFSET-based deep pagination, which
	// forces Postgres to scan and discard every preceding row.
	PageNumber param.Field[int64] `query:"page_number"`
	// Page size default is 10 max is 100
	PageSize param.Field[int64] `query:"page_size"`
	// Filter by the payment method type, for example `credit`, `apple_pay` or
	// `upi_collect`. Each payment in the list has one of these types.
	PaymentMethodType param.Field[[]string] `query:"payment_method_type"`
	// Filter by product id
	ProductID param.Field[string] `query:"product_id"`
	// Find the payments that contain this text in the payment id, the metadata, or the
	// id, name or email of the customer. The text has 3 to 100 characters.
	Q param.Field[string] `query:"q"`
	// The field that sets the order of the list. The default is `created_at`. With no
	// `currency` filter, `amount` compares the stored USD equivalent of each payment,
	// at the exchange rate on the payment date. Thus two payments in one currency can
	// be in a different order than their `total_amount`, because the rates on their
	// dates are different. For some adaptive pricing payments, the stored value does
	// not include the adaptive pricing fee. With a `currency` filter, `amount`
	// compares `total_amount`. Payments with the same value are in `created_at` order,
	// then in `payment_id` order. These orders also follow `sort_order`.
	SortBy param.Field[PaymentListParamsSortBy] `query:"sort_by"`
	// The direction of the sort. The default is `desc`.
	SortOrder param.Field[PaymentListParamsSortOrder] `query:"sort_order"`
	// Filter by status
	Status param.Field[PaymentListParamsStatus] `query:"status"`
	// Filter by more than one status. Each payment in the list has one of these
	// statuses. With `status`, each payment must also have that status.
	Statuses param.Field[[]IntentStatus] `query:"statuses"`
	// Filter by subscription id
	SubscriptionID param.Field[string] `query:"subscription_id"`
	// Get the payments with a `total_amount` that is equal to or more than this value,
	// in the smallest unit of the payment currency.
	TotalAmountGte param.Field[int64] `query:"total_amount_gte"`
	// Get the payments with a `total_amount` that is equal to or less than this value,
	// in the smallest unit of the payment currency.
	TotalAmountLte param.Field[int64] `query:"total_amount_lte"`
	// With `true`, the list has only the payments of accepted upsell offers. With
	// `false`, the list has only the other payments.
	Upsell param.Field[bool] `query:"upsell"`
	// Filter by the upsell journey. The list has each payment of its offers, also a
	// failed one. It does not have the first payment of the journey.
	UpsellJourneyID param.Field[string] `query:"upsell_journey_id"`
}

// URLQuery serializes [PaymentListParams]'s query parameters as `url.Values`.
func (r PaymentListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// ISO country code alpha2 variant
type PaymentListParamsBillingCountry string

const (
	PaymentListParamsBillingCountryAf PaymentListParamsBillingCountry = "AF"
	PaymentListParamsBillingCountryAx PaymentListParamsBillingCountry = "AX"
	PaymentListParamsBillingCountryAl PaymentListParamsBillingCountry = "AL"
	PaymentListParamsBillingCountryDz PaymentListParamsBillingCountry = "DZ"
	PaymentListParamsBillingCountryAs PaymentListParamsBillingCountry = "AS"
	PaymentListParamsBillingCountryAd PaymentListParamsBillingCountry = "AD"
	PaymentListParamsBillingCountryAo PaymentListParamsBillingCountry = "AO"
	PaymentListParamsBillingCountryAI PaymentListParamsBillingCountry = "AI"
	PaymentListParamsBillingCountryAq PaymentListParamsBillingCountry = "AQ"
	PaymentListParamsBillingCountryAg PaymentListParamsBillingCountry = "AG"
	PaymentListParamsBillingCountryAr PaymentListParamsBillingCountry = "AR"
	PaymentListParamsBillingCountryAm PaymentListParamsBillingCountry = "AM"
	PaymentListParamsBillingCountryAw PaymentListParamsBillingCountry = "AW"
	PaymentListParamsBillingCountryAu PaymentListParamsBillingCountry = "AU"
	PaymentListParamsBillingCountryAt PaymentListParamsBillingCountry = "AT"
	PaymentListParamsBillingCountryAz PaymentListParamsBillingCountry = "AZ"
	PaymentListParamsBillingCountryBs PaymentListParamsBillingCountry = "BS"
	PaymentListParamsBillingCountryBh PaymentListParamsBillingCountry = "BH"
	PaymentListParamsBillingCountryBd PaymentListParamsBillingCountry = "BD"
	PaymentListParamsBillingCountryBb PaymentListParamsBillingCountry = "BB"
	PaymentListParamsBillingCountryBy PaymentListParamsBillingCountry = "BY"
	PaymentListParamsBillingCountryBe PaymentListParamsBillingCountry = "BE"
	PaymentListParamsBillingCountryBz PaymentListParamsBillingCountry = "BZ"
	PaymentListParamsBillingCountryBj PaymentListParamsBillingCountry = "BJ"
	PaymentListParamsBillingCountryBm PaymentListParamsBillingCountry = "BM"
	PaymentListParamsBillingCountryBt PaymentListParamsBillingCountry = "BT"
	PaymentListParamsBillingCountryBo PaymentListParamsBillingCountry = "BO"
	PaymentListParamsBillingCountryBq PaymentListParamsBillingCountry = "BQ"
	PaymentListParamsBillingCountryBa PaymentListParamsBillingCountry = "BA"
	PaymentListParamsBillingCountryBw PaymentListParamsBillingCountry = "BW"
	PaymentListParamsBillingCountryBv PaymentListParamsBillingCountry = "BV"
	PaymentListParamsBillingCountryBr PaymentListParamsBillingCountry = "BR"
	PaymentListParamsBillingCountryIo PaymentListParamsBillingCountry = "IO"
	PaymentListParamsBillingCountryBn PaymentListParamsBillingCountry = "BN"
	PaymentListParamsBillingCountryBg PaymentListParamsBillingCountry = "BG"
	PaymentListParamsBillingCountryBf PaymentListParamsBillingCountry = "BF"
	PaymentListParamsBillingCountryBi PaymentListParamsBillingCountry = "BI"
	PaymentListParamsBillingCountryKh PaymentListParamsBillingCountry = "KH"
	PaymentListParamsBillingCountryCm PaymentListParamsBillingCountry = "CM"
	PaymentListParamsBillingCountryCa PaymentListParamsBillingCountry = "CA"
	PaymentListParamsBillingCountryCv PaymentListParamsBillingCountry = "CV"
	PaymentListParamsBillingCountryKy PaymentListParamsBillingCountry = "KY"
	PaymentListParamsBillingCountryCf PaymentListParamsBillingCountry = "CF"
	PaymentListParamsBillingCountryTd PaymentListParamsBillingCountry = "TD"
	PaymentListParamsBillingCountryCl PaymentListParamsBillingCountry = "CL"
	PaymentListParamsBillingCountryCn PaymentListParamsBillingCountry = "CN"
	PaymentListParamsBillingCountryCx PaymentListParamsBillingCountry = "CX"
	PaymentListParamsBillingCountryCc PaymentListParamsBillingCountry = "CC"
	PaymentListParamsBillingCountryCo PaymentListParamsBillingCountry = "CO"
	PaymentListParamsBillingCountryKm PaymentListParamsBillingCountry = "KM"
	PaymentListParamsBillingCountryCg PaymentListParamsBillingCountry = "CG"
	PaymentListParamsBillingCountryCd PaymentListParamsBillingCountry = "CD"
	PaymentListParamsBillingCountryCk PaymentListParamsBillingCountry = "CK"
	PaymentListParamsBillingCountryCr PaymentListParamsBillingCountry = "CR"
	PaymentListParamsBillingCountryCi PaymentListParamsBillingCountry = "CI"
	PaymentListParamsBillingCountryHr PaymentListParamsBillingCountry = "HR"
	PaymentListParamsBillingCountryCu PaymentListParamsBillingCountry = "CU"
	PaymentListParamsBillingCountryCw PaymentListParamsBillingCountry = "CW"
	PaymentListParamsBillingCountryCy PaymentListParamsBillingCountry = "CY"
	PaymentListParamsBillingCountryCz PaymentListParamsBillingCountry = "CZ"
	PaymentListParamsBillingCountryDk PaymentListParamsBillingCountry = "DK"
	PaymentListParamsBillingCountryDj PaymentListParamsBillingCountry = "DJ"
	PaymentListParamsBillingCountryDm PaymentListParamsBillingCountry = "DM"
	PaymentListParamsBillingCountryDo PaymentListParamsBillingCountry = "DO"
	PaymentListParamsBillingCountryEc PaymentListParamsBillingCountry = "EC"
	PaymentListParamsBillingCountryEg PaymentListParamsBillingCountry = "EG"
	PaymentListParamsBillingCountrySv PaymentListParamsBillingCountry = "SV"
	PaymentListParamsBillingCountryGq PaymentListParamsBillingCountry = "GQ"
	PaymentListParamsBillingCountryEr PaymentListParamsBillingCountry = "ER"
	PaymentListParamsBillingCountryEe PaymentListParamsBillingCountry = "EE"
	PaymentListParamsBillingCountryEt PaymentListParamsBillingCountry = "ET"
	PaymentListParamsBillingCountryFk PaymentListParamsBillingCountry = "FK"
	PaymentListParamsBillingCountryFo PaymentListParamsBillingCountry = "FO"
	PaymentListParamsBillingCountryFj PaymentListParamsBillingCountry = "FJ"
	PaymentListParamsBillingCountryFi PaymentListParamsBillingCountry = "FI"
	PaymentListParamsBillingCountryFr PaymentListParamsBillingCountry = "FR"
	PaymentListParamsBillingCountryGf PaymentListParamsBillingCountry = "GF"
	PaymentListParamsBillingCountryPf PaymentListParamsBillingCountry = "PF"
	PaymentListParamsBillingCountryTf PaymentListParamsBillingCountry = "TF"
	PaymentListParamsBillingCountryGa PaymentListParamsBillingCountry = "GA"
	PaymentListParamsBillingCountryGm PaymentListParamsBillingCountry = "GM"
	PaymentListParamsBillingCountryGe PaymentListParamsBillingCountry = "GE"
	PaymentListParamsBillingCountryDe PaymentListParamsBillingCountry = "DE"
	PaymentListParamsBillingCountryGh PaymentListParamsBillingCountry = "GH"
	PaymentListParamsBillingCountryGi PaymentListParamsBillingCountry = "GI"
	PaymentListParamsBillingCountryGr PaymentListParamsBillingCountry = "GR"
	PaymentListParamsBillingCountryGl PaymentListParamsBillingCountry = "GL"
	PaymentListParamsBillingCountryGd PaymentListParamsBillingCountry = "GD"
	PaymentListParamsBillingCountryGp PaymentListParamsBillingCountry = "GP"
	PaymentListParamsBillingCountryGu PaymentListParamsBillingCountry = "GU"
	PaymentListParamsBillingCountryGt PaymentListParamsBillingCountry = "GT"
	PaymentListParamsBillingCountryGg PaymentListParamsBillingCountry = "GG"
	PaymentListParamsBillingCountryGn PaymentListParamsBillingCountry = "GN"
	PaymentListParamsBillingCountryGw PaymentListParamsBillingCountry = "GW"
	PaymentListParamsBillingCountryGy PaymentListParamsBillingCountry = "GY"
	PaymentListParamsBillingCountryHt PaymentListParamsBillingCountry = "HT"
	PaymentListParamsBillingCountryHm PaymentListParamsBillingCountry = "HM"
	PaymentListParamsBillingCountryVa PaymentListParamsBillingCountry = "VA"
	PaymentListParamsBillingCountryHn PaymentListParamsBillingCountry = "HN"
	PaymentListParamsBillingCountryHk PaymentListParamsBillingCountry = "HK"
	PaymentListParamsBillingCountryHu PaymentListParamsBillingCountry = "HU"
	PaymentListParamsBillingCountryIs PaymentListParamsBillingCountry = "IS"
	PaymentListParamsBillingCountryIn PaymentListParamsBillingCountry = "IN"
	PaymentListParamsBillingCountryID PaymentListParamsBillingCountry = "ID"
	PaymentListParamsBillingCountryIr PaymentListParamsBillingCountry = "IR"
	PaymentListParamsBillingCountryIq PaymentListParamsBillingCountry = "IQ"
	PaymentListParamsBillingCountryIe PaymentListParamsBillingCountry = "IE"
	PaymentListParamsBillingCountryIm PaymentListParamsBillingCountry = "IM"
	PaymentListParamsBillingCountryIl PaymentListParamsBillingCountry = "IL"
	PaymentListParamsBillingCountryIt PaymentListParamsBillingCountry = "IT"
	PaymentListParamsBillingCountryJm PaymentListParamsBillingCountry = "JM"
	PaymentListParamsBillingCountryJp PaymentListParamsBillingCountry = "JP"
	PaymentListParamsBillingCountryJe PaymentListParamsBillingCountry = "JE"
	PaymentListParamsBillingCountryJo PaymentListParamsBillingCountry = "JO"
	PaymentListParamsBillingCountryKz PaymentListParamsBillingCountry = "KZ"
	PaymentListParamsBillingCountryKe PaymentListParamsBillingCountry = "KE"
	PaymentListParamsBillingCountryKi PaymentListParamsBillingCountry = "KI"
	PaymentListParamsBillingCountryKp PaymentListParamsBillingCountry = "KP"
	PaymentListParamsBillingCountryKr PaymentListParamsBillingCountry = "KR"
	PaymentListParamsBillingCountryKw PaymentListParamsBillingCountry = "KW"
	PaymentListParamsBillingCountryKg PaymentListParamsBillingCountry = "KG"
	PaymentListParamsBillingCountryLa PaymentListParamsBillingCountry = "LA"
	PaymentListParamsBillingCountryLv PaymentListParamsBillingCountry = "LV"
	PaymentListParamsBillingCountryLb PaymentListParamsBillingCountry = "LB"
	PaymentListParamsBillingCountryLs PaymentListParamsBillingCountry = "LS"
	PaymentListParamsBillingCountryLr PaymentListParamsBillingCountry = "LR"
	PaymentListParamsBillingCountryLy PaymentListParamsBillingCountry = "LY"
	PaymentListParamsBillingCountryLi PaymentListParamsBillingCountry = "LI"
	PaymentListParamsBillingCountryLt PaymentListParamsBillingCountry = "LT"
	PaymentListParamsBillingCountryLu PaymentListParamsBillingCountry = "LU"
	PaymentListParamsBillingCountryMo PaymentListParamsBillingCountry = "MO"
	PaymentListParamsBillingCountryMk PaymentListParamsBillingCountry = "MK"
	PaymentListParamsBillingCountryMg PaymentListParamsBillingCountry = "MG"
	PaymentListParamsBillingCountryMw PaymentListParamsBillingCountry = "MW"
	PaymentListParamsBillingCountryMy PaymentListParamsBillingCountry = "MY"
	PaymentListParamsBillingCountryMv PaymentListParamsBillingCountry = "MV"
	PaymentListParamsBillingCountryMl PaymentListParamsBillingCountry = "ML"
	PaymentListParamsBillingCountryMt PaymentListParamsBillingCountry = "MT"
	PaymentListParamsBillingCountryMh PaymentListParamsBillingCountry = "MH"
	PaymentListParamsBillingCountryMq PaymentListParamsBillingCountry = "MQ"
	PaymentListParamsBillingCountryMr PaymentListParamsBillingCountry = "MR"
	PaymentListParamsBillingCountryMu PaymentListParamsBillingCountry = "MU"
	PaymentListParamsBillingCountryYt PaymentListParamsBillingCountry = "YT"
	PaymentListParamsBillingCountryMx PaymentListParamsBillingCountry = "MX"
	PaymentListParamsBillingCountryFm PaymentListParamsBillingCountry = "FM"
	PaymentListParamsBillingCountryMd PaymentListParamsBillingCountry = "MD"
	PaymentListParamsBillingCountryMc PaymentListParamsBillingCountry = "MC"
	PaymentListParamsBillingCountryMn PaymentListParamsBillingCountry = "MN"
	PaymentListParamsBillingCountryMe PaymentListParamsBillingCountry = "ME"
	PaymentListParamsBillingCountryMs PaymentListParamsBillingCountry = "MS"
	PaymentListParamsBillingCountryMa PaymentListParamsBillingCountry = "MA"
	PaymentListParamsBillingCountryMz PaymentListParamsBillingCountry = "MZ"
	PaymentListParamsBillingCountryMm PaymentListParamsBillingCountry = "MM"
	PaymentListParamsBillingCountryNa PaymentListParamsBillingCountry = "NA"
	PaymentListParamsBillingCountryNr PaymentListParamsBillingCountry = "NR"
	PaymentListParamsBillingCountryNp PaymentListParamsBillingCountry = "NP"
	PaymentListParamsBillingCountryNl PaymentListParamsBillingCountry = "NL"
	PaymentListParamsBillingCountryNc PaymentListParamsBillingCountry = "NC"
	PaymentListParamsBillingCountryNz PaymentListParamsBillingCountry = "NZ"
	PaymentListParamsBillingCountryNi PaymentListParamsBillingCountry = "NI"
	PaymentListParamsBillingCountryNe PaymentListParamsBillingCountry = "NE"
	PaymentListParamsBillingCountryNg PaymentListParamsBillingCountry = "NG"
	PaymentListParamsBillingCountryNu PaymentListParamsBillingCountry = "NU"
	PaymentListParamsBillingCountryNf PaymentListParamsBillingCountry = "NF"
	PaymentListParamsBillingCountryMp PaymentListParamsBillingCountry = "MP"
	PaymentListParamsBillingCountryNo PaymentListParamsBillingCountry = "NO"
	PaymentListParamsBillingCountryOm PaymentListParamsBillingCountry = "OM"
	PaymentListParamsBillingCountryPk PaymentListParamsBillingCountry = "PK"
	PaymentListParamsBillingCountryPw PaymentListParamsBillingCountry = "PW"
	PaymentListParamsBillingCountryPs PaymentListParamsBillingCountry = "PS"
	PaymentListParamsBillingCountryPa PaymentListParamsBillingCountry = "PA"
	PaymentListParamsBillingCountryPg PaymentListParamsBillingCountry = "PG"
	PaymentListParamsBillingCountryPy PaymentListParamsBillingCountry = "PY"
	PaymentListParamsBillingCountryPe PaymentListParamsBillingCountry = "PE"
	PaymentListParamsBillingCountryPh PaymentListParamsBillingCountry = "PH"
	PaymentListParamsBillingCountryPn PaymentListParamsBillingCountry = "PN"
	PaymentListParamsBillingCountryPl PaymentListParamsBillingCountry = "PL"
	PaymentListParamsBillingCountryPt PaymentListParamsBillingCountry = "PT"
	PaymentListParamsBillingCountryPr PaymentListParamsBillingCountry = "PR"
	PaymentListParamsBillingCountryQa PaymentListParamsBillingCountry = "QA"
	PaymentListParamsBillingCountryRe PaymentListParamsBillingCountry = "RE"
	PaymentListParamsBillingCountryRo PaymentListParamsBillingCountry = "RO"
	PaymentListParamsBillingCountryRu PaymentListParamsBillingCountry = "RU"
	PaymentListParamsBillingCountryRw PaymentListParamsBillingCountry = "RW"
	PaymentListParamsBillingCountryBl PaymentListParamsBillingCountry = "BL"
	PaymentListParamsBillingCountrySh PaymentListParamsBillingCountry = "SH"
	PaymentListParamsBillingCountryKn PaymentListParamsBillingCountry = "KN"
	PaymentListParamsBillingCountryLc PaymentListParamsBillingCountry = "LC"
	PaymentListParamsBillingCountryMf PaymentListParamsBillingCountry = "MF"
	PaymentListParamsBillingCountryPm PaymentListParamsBillingCountry = "PM"
	PaymentListParamsBillingCountryVc PaymentListParamsBillingCountry = "VC"
	PaymentListParamsBillingCountryWs PaymentListParamsBillingCountry = "WS"
	PaymentListParamsBillingCountrySm PaymentListParamsBillingCountry = "SM"
	PaymentListParamsBillingCountrySt PaymentListParamsBillingCountry = "ST"
	PaymentListParamsBillingCountrySa PaymentListParamsBillingCountry = "SA"
	PaymentListParamsBillingCountrySn PaymentListParamsBillingCountry = "SN"
	PaymentListParamsBillingCountryRs PaymentListParamsBillingCountry = "RS"
	PaymentListParamsBillingCountrySc PaymentListParamsBillingCountry = "SC"
	PaymentListParamsBillingCountrySl PaymentListParamsBillingCountry = "SL"
	PaymentListParamsBillingCountrySg PaymentListParamsBillingCountry = "SG"
	PaymentListParamsBillingCountrySx PaymentListParamsBillingCountry = "SX"
	PaymentListParamsBillingCountrySk PaymentListParamsBillingCountry = "SK"
	PaymentListParamsBillingCountrySi PaymentListParamsBillingCountry = "SI"
	PaymentListParamsBillingCountrySb PaymentListParamsBillingCountry = "SB"
	PaymentListParamsBillingCountrySo PaymentListParamsBillingCountry = "SO"
	PaymentListParamsBillingCountryZa PaymentListParamsBillingCountry = "ZA"
	PaymentListParamsBillingCountryGs PaymentListParamsBillingCountry = "GS"
	PaymentListParamsBillingCountrySS PaymentListParamsBillingCountry = "SS"
	PaymentListParamsBillingCountryEs PaymentListParamsBillingCountry = "ES"
	PaymentListParamsBillingCountryLk PaymentListParamsBillingCountry = "LK"
	PaymentListParamsBillingCountrySd PaymentListParamsBillingCountry = "SD"
	PaymentListParamsBillingCountrySr PaymentListParamsBillingCountry = "SR"
	PaymentListParamsBillingCountrySj PaymentListParamsBillingCountry = "SJ"
	PaymentListParamsBillingCountrySz PaymentListParamsBillingCountry = "SZ"
	PaymentListParamsBillingCountrySe PaymentListParamsBillingCountry = "SE"
	PaymentListParamsBillingCountryCh PaymentListParamsBillingCountry = "CH"
	PaymentListParamsBillingCountrySy PaymentListParamsBillingCountry = "SY"
	PaymentListParamsBillingCountryTw PaymentListParamsBillingCountry = "TW"
	PaymentListParamsBillingCountryTj PaymentListParamsBillingCountry = "TJ"
	PaymentListParamsBillingCountryTz PaymentListParamsBillingCountry = "TZ"
	PaymentListParamsBillingCountryTh PaymentListParamsBillingCountry = "TH"
	PaymentListParamsBillingCountryTl PaymentListParamsBillingCountry = "TL"
	PaymentListParamsBillingCountryTg PaymentListParamsBillingCountry = "TG"
	PaymentListParamsBillingCountryTk PaymentListParamsBillingCountry = "TK"
	PaymentListParamsBillingCountryTo PaymentListParamsBillingCountry = "TO"
	PaymentListParamsBillingCountryTt PaymentListParamsBillingCountry = "TT"
	PaymentListParamsBillingCountryTn PaymentListParamsBillingCountry = "TN"
	PaymentListParamsBillingCountryTr PaymentListParamsBillingCountry = "TR"
	PaymentListParamsBillingCountryTm PaymentListParamsBillingCountry = "TM"
	PaymentListParamsBillingCountryTc PaymentListParamsBillingCountry = "TC"
	PaymentListParamsBillingCountryTv PaymentListParamsBillingCountry = "TV"
	PaymentListParamsBillingCountryUg PaymentListParamsBillingCountry = "UG"
	PaymentListParamsBillingCountryUa PaymentListParamsBillingCountry = "UA"
	PaymentListParamsBillingCountryAe PaymentListParamsBillingCountry = "AE"
	PaymentListParamsBillingCountryGB PaymentListParamsBillingCountry = "GB"
	PaymentListParamsBillingCountryUm PaymentListParamsBillingCountry = "UM"
	PaymentListParamsBillingCountryUs PaymentListParamsBillingCountry = "US"
	PaymentListParamsBillingCountryUy PaymentListParamsBillingCountry = "UY"
	PaymentListParamsBillingCountryUz PaymentListParamsBillingCountry = "UZ"
	PaymentListParamsBillingCountryVu PaymentListParamsBillingCountry = "VU"
	PaymentListParamsBillingCountryVe PaymentListParamsBillingCountry = "VE"
	PaymentListParamsBillingCountryVn PaymentListParamsBillingCountry = "VN"
	PaymentListParamsBillingCountryVg PaymentListParamsBillingCountry = "VG"
	PaymentListParamsBillingCountryVi PaymentListParamsBillingCountry = "VI"
	PaymentListParamsBillingCountryWf PaymentListParamsBillingCountry = "WF"
	PaymentListParamsBillingCountryEh PaymentListParamsBillingCountry = "EH"
	PaymentListParamsBillingCountryYe PaymentListParamsBillingCountry = "YE"
	PaymentListParamsBillingCountryZm PaymentListParamsBillingCountry = "ZM"
	PaymentListParamsBillingCountryZw PaymentListParamsBillingCountry = "ZW"
)

func (r PaymentListParamsBillingCountry) IsKnown() bool {
	switch r {
	case PaymentListParamsBillingCountryAf, PaymentListParamsBillingCountryAx, PaymentListParamsBillingCountryAl, PaymentListParamsBillingCountryDz, PaymentListParamsBillingCountryAs, PaymentListParamsBillingCountryAd, PaymentListParamsBillingCountryAo, PaymentListParamsBillingCountryAI, PaymentListParamsBillingCountryAq, PaymentListParamsBillingCountryAg, PaymentListParamsBillingCountryAr, PaymentListParamsBillingCountryAm, PaymentListParamsBillingCountryAw, PaymentListParamsBillingCountryAu, PaymentListParamsBillingCountryAt, PaymentListParamsBillingCountryAz, PaymentListParamsBillingCountryBs, PaymentListParamsBillingCountryBh, PaymentListParamsBillingCountryBd, PaymentListParamsBillingCountryBb, PaymentListParamsBillingCountryBy, PaymentListParamsBillingCountryBe, PaymentListParamsBillingCountryBz, PaymentListParamsBillingCountryBj, PaymentListParamsBillingCountryBm, PaymentListParamsBillingCountryBt, PaymentListParamsBillingCountryBo, PaymentListParamsBillingCountryBq, PaymentListParamsBillingCountryBa, PaymentListParamsBillingCountryBw, PaymentListParamsBillingCountryBv, PaymentListParamsBillingCountryBr, PaymentListParamsBillingCountryIo, PaymentListParamsBillingCountryBn, PaymentListParamsBillingCountryBg, PaymentListParamsBillingCountryBf, PaymentListParamsBillingCountryBi, PaymentListParamsBillingCountryKh, PaymentListParamsBillingCountryCm, PaymentListParamsBillingCountryCa, PaymentListParamsBillingCountryCv, PaymentListParamsBillingCountryKy, PaymentListParamsBillingCountryCf, PaymentListParamsBillingCountryTd, PaymentListParamsBillingCountryCl, PaymentListParamsBillingCountryCn, PaymentListParamsBillingCountryCx, PaymentListParamsBillingCountryCc, PaymentListParamsBillingCountryCo, PaymentListParamsBillingCountryKm, PaymentListParamsBillingCountryCg, PaymentListParamsBillingCountryCd, PaymentListParamsBillingCountryCk, PaymentListParamsBillingCountryCr, PaymentListParamsBillingCountryCi, PaymentListParamsBillingCountryHr, PaymentListParamsBillingCountryCu, PaymentListParamsBillingCountryCw, PaymentListParamsBillingCountryCy, PaymentListParamsBillingCountryCz, PaymentListParamsBillingCountryDk, PaymentListParamsBillingCountryDj, PaymentListParamsBillingCountryDm, PaymentListParamsBillingCountryDo, PaymentListParamsBillingCountryEc, PaymentListParamsBillingCountryEg, PaymentListParamsBillingCountrySv, PaymentListParamsBillingCountryGq, PaymentListParamsBillingCountryEr, PaymentListParamsBillingCountryEe, PaymentListParamsBillingCountryEt, PaymentListParamsBillingCountryFk, PaymentListParamsBillingCountryFo, PaymentListParamsBillingCountryFj, PaymentListParamsBillingCountryFi, PaymentListParamsBillingCountryFr, PaymentListParamsBillingCountryGf, PaymentListParamsBillingCountryPf, PaymentListParamsBillingCountryTf, PaymentListParamsBillingCountryGa, PaymentListParamsBillingCountryGm, PaymentListParamsBillingCountryGe, PaymentListParamsBillingCountryDe, PaymentListParamsBillingCountryGh, PaymentListParamsBillingCountryGi, PaymentListParamsBillingCountryGr, PaymentListParamsBillingCountryGl, PaymentListParamsBillingCountryGd, PaymentListParamsBillingCountryGp, PaymentListParamsBillingCountryGu, PaymentListParamsBillingCountryGt, PaymentListParamsBillingCountryGg, PaymentListParamsBillingCountryGn, PaymentListParamsBillingCountryGw, PaymentListParamsBillingCountryGy, PaymentListParamsBillingCountryHt, PaymentListParamsBillingCountryHm, PaymentListParamsBillingCountryVa, PaymentListParamsBillingCountryHn, PaymentListParamsBillingCountryHk, PaymentListParamsBillingCountryHu, PaymentListParamsBillingCountryIs, PaymentListParamsBillingCountryIn, PaymentListParamsBillingCountryID, PaymentListParamsBillingCountryIr, PaymentListParamsBillingCountryIq, PaymentListParamsBillingCountryIe, PaymentListParamsBillingCountryIm, PaymentListParamsBillingCountryIl, PaymentListParamsBillingCountryIt, PaymentListParamsBillingCountryJm, PaymentListParamsBillingCountryJp, PaymentListParamsBillingCountryJe, PaymentListParamsBillingCountryJo, PaymentListParamsBillingCountryKz, PaymentListParamsBillingCountryKe, PaymentListParamsBillingCountryKi, PaymentListParamsBillingCountryKp, PaymentListParamsBillingCountryKr, PaymentListParamsBillingCountryKw, PaymentListParamsBillingCountryKg, PaymentListParamsBillingCountryLa, PaymentListParamsBillingCountryLv, PaymentListParamsBillingCountryLb, PaymentListParamsBillingCountryLs, PaymentListParamsBillingCountryLr, PaymentListParamsBillingCountryLy, PaymentListParamsBillingCountryLi, PaymentListParamsBillingCountryLt, PaymentListParamsBillingCountryLu, PaymentListParamsBillingCountryMo, PaymentListParamsBillingCountryMk, PaymentListParamsBillingCountryMg, PaymentListParamsBillingCountryMw, PaymentListParamsBillingCountryMy, PaymentListParamsBillingCountryMv, PaymentListParamsBillingCountryMl, PaymentListParamsBillingCountryMt, PaymentListParamsBillingCountryMh, PaymentListParamsBillingCountryMq, PaymentListParamsBillingCountryMr, PaymentListParamsBillingCountryMu, PaymentListParamsBillingCountryYt, PaymentListParamsBillingCountryMx, PaymentListParamsBillingCountryFm, PaymentListParamsBillingCountryMd, PaymentListParamsBillingCountryMc, PaymentListParamsBillingCountryMn, PaymentListParamsBillingCountryMe, PaymentListParamsBillingCountryMs, PaymentListParamsBillingCountryMa, PaymentListParamsBillingCountryMz, PaymentListParamsBillingCountryMm, PaymentListParamsBillingCountryNa, PaymentListParamsBillingCountryNr, PaymentListParamsBillingCountryNp, PaymentListParamsBillingCountryNl, PaymentListParamsBillingCountryNc, PaymentListParamsBillingCountryNz, PaymentListParamsBillingCountryNi, PaymentListParamsBillingCountryNe, PaymentListParamsBillingCountryNg, PaymentListParamsBillingCountryNu, PaymentListParamsBillingCountryNf, PaymentListParamsBillingCountryMp, PaymentListParamsBillingCountryNo, PaymentListParamsBillingCountryOm, PaymentListParamsBillingCountryPk, PaymentListParamsBillingCountryPw, PaymentListParamsBillingCountryPs, PaymentListParamsBillingCountryPa, PaymentListParamsBillingCountryPg, PaymentListParamsBillingCountryPy, PaymentListParamsBillingCountryPe, PaymentListParamsBillingCountryPh, PaymentListParamsBillingCountryPn, PaymentListParamsBillingCountryPl, PaymentListParamsBillingCountryPt, PaymentListParamsBillingCountryPr, PaymentListParamsBillingCountryQa, PaymentListParamsBillingCountryRe, PaymentListParamsBillingCountryRo, PaymentListParamsBillingCountryRu, PaymentListParamsBillingCountryRw, PaymentListParamsBillingCountryBl, PaymentListParamsBillingCountrySh, PaymentListParamsBillingCountryKn, PaymentListParamsBillingCountryLc, PaymentListParamsBillingCountryMf, PaymentListParamsBillingCountryPm, PaymentListParamsBillingCountryVc, PaymentListParamsBillingCountryWs, PaymentListParamsBillingCountrySm, PaymentListParamsBillingCountrySt, PaymentListParamsBillingCountrySa, PaymentListParamsBillingCountrySn, PaymentListParamsBillingCountryRs, PaymentListParamsBillingCountrySc, PaymentListParamsBillingCountrySl, PaymentListParamsBillingCountrySg, PaymentListParamsBillingCountrySx, PaymentListParamsBillingCountrySk, PaymentListParamsBillingCountrySi, PaymentListParamsBillingCountrySb, PaymentListParamsBillingCountrySo, PaymentListParamsBillingCountryZa, PaymentListParamsBillingCountryGs, PaymentListParamsBillingCountrySS, PaymentListParamsBillingCountryEs, PaymentListParamsBillingCountryLk, PaymentListParamsBillingCountrySd, PaymentListParamsBillingCountrySr, PaymentListParamsBillingCountrySj, PaymentListParamsBillingCountrySz, PaymentListParamsBillingCountrySe, PaymentListParamsBillingCountryCh, PaymentListParamsBillingCountrySy, PaymentListParamsBillingCountryTw, PaymentListParamsBillingCountryTj, PaymentListParamsBillingCountryTz, PaymentListParamsBillingCountryTh, PaymentListParamsBillingCountryTl, PaymentListParamsBillingCountryTg, PaymentListParamsBillingCountryTk, PaymentListParamsBillingCountryTo, PaymentListParamsBillingCountryTt, PaymentListParamsBillingCountryTn, PaymentListParamsBillingCountryTr, PaymentListParamsBillingCountryTm, PaymentListParamsBillingCountryTc, PaymentListParamsBillingCountryTv, PaymentListParamsBillingCountryUg, PaymentListParamsBillingCountryUa, PaymentListParamsBillingCountryAe, PaymentListParamsBillingCountryGB, PaymentListParamsBillingCountryUm, PaymentListParamsBillingCountryUs, PaymentListParamsBillingCountryUy, PaymentListParamsBillingCountryUz, PaymentListParamsBillingCountryVu, PaymentListParamsBillingCountryVe, PaymentListParamsBillingCountryVn, PaymentListParamsBillingCountryVg, PaymentListParamsBillingCountryVi, PaymentListParamsBillingCountryWf, PaymentListParamsBillingCountryEh, PaymentListParamsBillingCountryYe, PaymentListParamsBillingCountryZm, PaymentListParamsBillingCountryZw:
		return true
	}
	return false
}

// Filter by currency
type PaymentListParamsCurrency string

const (
	PaymentListParamsCurrencyAed PaymentListParamsCurrency = "AED"
	PaymentListParamsCurrencyAll PaymentListParamsCurrency = "ALL"
	PaymentListParamsCurrencyAmd PaymentListParamsCurrency = "AMD"
	PaymentListParamsCurrencyAng PaymentListParamsCurrency = "ANG"
	PaymentListParamsCurrencyAoa PaymentListParamsCurrency = "AOA"
	PaymentListParamsCurrencyArs PaymentListParamsCurrency = "ARS"
	PaymentListParamsCurrencyAud PaymentListParamsCurrency = "AUD"
	PaymentListParamsCurrencyAwg PaymentListParamsCurrency = "AWG"
	PaymentListParamsCurrencyAzn PaymentListParamsCurrency = "AZN"
	PaymentListParamsCurrencyBam PaymentListParamsCurrency = "BAM"
	PaymentListParamsCurrencyBbd PaymentListParamsCurrency = "BBD"
	PaymentListParamsCurrencyBdt PaymentListParamsCurrency = "BDT"
	PaymentListParamsCurrencyBgn PaymentListParamsCurrency = "BGN"
	PaymentListParamsCurrencyBhd PaymentListParamsCurrency = "BHD"
	PaymentListParamsCurrencyBif PaymentListParamsCurrency = "BIF"
	PaymentListParamsCurrencyBmd PaymentListParamsCurrency = "BMD"
	PaymentListParamsCurrencyBnd PaymentListParamsCurrency = "BND"
	PaymentListParamsCurrencyBob PaymentListParamsCurrency = "BOB"
	PaymentListParamsCurrencyBrl PaymentListParamsCurrency = "BRL"
	PaymentListParamsCurrencyBsd PaymentListParamsCurrency = "BSD"
	PaymentListParamsCurrencyBwp PaymentListParamsCurrency = "BWP"
	PaymentListParamsCurrencyByn PaymentListParamsCurrency = "BYN"
	PaymentListParamsCurrencyBzd PaymentListParamsCurrency = "BZD"
	PaymentListParamsCurrencyCad PaymentListParamsCurrency = "CAD"
	PaymentListParamsCurrencyChf PaymentListParamsCurrency = "CHF"
	PaymentListParamsCurrencyClp PaymentListParamsCurrency = "CLP"
	PaymentListParamsCurrencyCny PaymentListParamsCurrency = "CNY"
	PaymentListParamsCurrencyCop PaymentListParamsCurrency = "COP"
	PaymentListParamsCurrencyCrc PaymentListParamsCurrency = "CRC"
	PaymentListParamsCurrencyCup PaymentListParamsCurrency = "CUP"
	PaymentListParamsCurrencyCve PaymentListParamsCurrency = "CVE"
	PaymentListParamsCurrencyCzk PaymentListParamsCurrency = "CZK"
	PaymentListParamsCurrencyDjf PaymentListParamsCurrency = "DJF"
	PaymentListParamsCurrencyDkk PaymentListParamsCurrency = "DKK"
	PaymentListParamsCurrencyDop PaymentListParamsCurrency = "DOP"
	PaymentListParamsCurrencyDzd PaymentListParamsCurrency = "DZD"
	PaymentListParamsCurrencyEgp PaymentListParamsCurrency = "EGP"
	PaymentListParamsCurrencyEtb PaymentListParamsCurrency = "ETB"
	PaymentListParamsCurrencyEur PaymentListParamsCurrency = "EUR"
	PaymentListParamsCurrencyFjd PaymentListParamsCurrency = "FJD"
	PaymentListParamsCurrencyFkp PaymentListParamsCurrency = "FKP"
	PaymentListParamsCurrencyGbp PaymentListParamsCurrency = "GBP"
	PaymentListParamsCurrencyGel PaymentListParamsCurrency = "GEL"
	PaymentListParamsCurrencyGhs PaymentListParamsCurrency = "GHS"
	PaymentListParamsCurrencyGip PaymentListParamsCurrency = "GIP"
	PaymentListParamsCurrencyGmd PaymentListParamsCurrency = "GMD"
	PaymentListParamsCurrencyGnf PaymentListParamsCurrency = "GNF"
	PaymentListParamsCurrencyGtq PaymentListParamsCurrency = "GTQ"
	PaymentListParamsCurrencyGyd PaymentListParamsCurrency = "GYD"
	PaymentListParamsCurrencyHkd PaymentListParamsCurrency = "HKD"
	PaymentListParamsCurrencyHnl PaymentListParamsCurrency = "HNL"
	PaymentListParamsCurrencyHrk PaymentListParamsCurrency = "HRK"
	PaymentListParamsCurrencyHtg PaymentListParamsCurrency = "HTG"
	PaymentListParamsCurrencyHuf PaymentListParamsCurrency = "HUF"
	PaymentListParamsCurrencyIdr PaymentListParamsCurrency = "IDR"
	PaymentListParamsCurrencyIls PaymentListParamsCurrency = "ILS"
	PaymentListParamsCurrencyInr PaymentListParamsCurrency = "INR"
	PaymentListParamsCurrencyIqd PaymentListParamsCurrency = "IQD"
	PaymentListParamsCurrencyJmd PaymentListParamsCurrency = "JMD"
	PaymentListParamsCurrencyJod PaymentListParamsCurrency = "JOD"
	PaymentListParamsCurrencyJpy PaymentListParamsCurrency = "JPY"
	PaymentListParamsCurrencyKes PaymentListParamsCurrency = "KES"
	PaymentListParamsCurrencyKgs PaymentListParamsCurrency = "KGS"
	PaymentListParamsCurrencyKhr PaymentListParamsCurrency = "KHR"
	PaymentListParamsCurrencyKmf PaymentListParamsCurrency = "KMF"
	PaymentListParamsCurrencyKrw PaymentListParamsCurrency = "KRW"
	PaymentListParamsCurrencyKwd PaymentListParamsCurrency = "KWD"
	PaymentListParamsCurrencyKyd PaymentListParamsCurrency = "KYD"
	PaymentListParamsCurrencyKzt PaymentListParamsCurrency = "KZT"
	PaymentListParamsCurrencyLak PaymentListParamsCurrency = "LAK"
	PaymentListParamsCurrencyLbp PaymentListParamsCurrency = "LBP"
	PaymentListParamsCurrencyLkr PaymentListParamsCurrency = "LKR"
	PaymentListParamsCurrencyLrd PaymentListParamsCurrency = "LRD"
	PaymentListParamsCurrencyLsl PaymentListParamsCurrency = "LSL"
	PaymentListParamsCurrencyLyd PaymentListParamsCurrency = "LYD"
	PaymentListParamsCurrencyMad PaymentListParamsCurrency = "MAD"
	PaymentListParamsCurrencyMdl PaymentListParamsCurrency = "MDL"
	PaymentListParamsCurrencyMga PaymentListParamsCurrency = "MGA"
	PaymentListParamsCurrencyMkd PaymentListParamsCurrency = "MKD"
	PaymentListParamsCurrencyMmk PaymentListParamsCurrency = "MMK"
	PaymentListParamsCurrencyMnt PaymentListParamsCurrency = "MNT"
	PaymentListParamsCurrencyMop PaymentListParamsCurrency = "MOP"
	PaymentListParamsCurrencyMru PaymentListParamsCurrency = "MRU"
	PaymentListParamsCurrencyMur PaymentListParamsCurrency = "MUR"
	PaymentListParamsCurrencyMvr PaymentListParamsCurrency = "MVR"
	PaymentListParamsCurrencyMwk PaymentListParamsCurrency = "MWK"
	PaymentListParamsCurrencyMxn PaymentListParamsCurrency = "MXN"
	PaymentListParamsCurrencyMyr PaymentListParamsCurrency = "MYR"
	PaymentListParamsCurrencyMzn PaymentListParamsCurrency = "MZN"
	PaymentListParamsCurrencyNad PaymentListParamsCurrency = "NAD"
	PaymentListParamsCurrencyNgn PaymentListParamsCurrency = "NGN"
	PaymentListParamsCurrencyNio PaymentListParamsCurrency = "NIO"
	PaymentListParamsCurrencyNok PaymentListParamsCurrency = "NOK"
	PaymentListParamsCurrencyNpr PaymentListParamsCurrency = "NPR"
	PaymentListParamsCurrencyNzd PaymentListParamsCurrency = "NZD"
	PaymentListParamsCurrencyOmr PaymentListParamsCurrency = "OMR"
	PaymentListParamsCurrencyPab PaymentListParamsCurrency = "PAB"
	PaymentListParamsCurrencyPen PaymentListParamsCurrency = "PEN"
	PaymentListParamsCurrencyPgk PaymentListParamsCurrency = "PGK"
	PaymentListParamsCurrencyPhp PaymentListParamsCurrency = "PHP"
	PaymentListParamsCurrencyPkr PaymentListParamsCurrency = "PKR"
	PaymentListParamsCurrencyPln PaymentListParamsCurrency = "PLN"
	PaymentListParamsCurrencyPyg PaymentListParamsCurrency = "PYG"
	PaymentListParamsCurrencyQar PaymentListParamsCurrency = "QAR"
	PaymentListParamsCurrencyRon PaymentListParamsCurrency = "RON"
	PaymentListParamsCurrencyRsd PaymentListParamsCurrency = "RSD"
	PaymentListParamsCurrencyRub PaymentListParamsCurrency = "RUB"
	PaymentListParamsCurrencyRwf PaymentListParamsCurrency = "RWF"
	PaymentListParamsCurrencySar PaymentListParamsCurrency = "SAR"
	PaymentListParamsCurrencySbd PaymentListParamsCurrency = "SBD"
	PaymentListParamsCurrencyScr PaymentListParamsCurrency = "SCR"
	PaymentListParamsCurrencySek PaymentListParamsCurrency = "SEK"
	PaymentListParamsCurrencySgd PaymentListParamsCurrency = "SGD"
	PaymentListParamsCurrencyShp PaymentListParamsCurrency = "SHP"
	PaymentListParamsCurrencySle PaymentListParamsCurrency = "SLE"
	PaymentListParamsCurrencySll PaymentListParamsCurrency = "SLL"
	PaymentListParamsCurrencySos PaymentListParamsCurrency = "SOS"
	PaymentListParamsCurrencySrd PaymentListParamsCurrency = "SRD"
	PaymentListParamsCurrencySsp PaymentListParamsCurrency = "SSP"
	PaymentListParamsCurrencyStn PaymentListParamsCurrency = "STN"
	PaymentListParamsCurrencySvc PaymentListParamsCurrency = "SVC"
	PaymentListParamsCurrencySzl PaymentListParamsCurrency = "SZL"
	PaymentListParamsCurrencyThb PaymentListParamsCurrency = "THB"
	PaymentListParamsCurrencyTnd PaymentListParamsCurrency = "TND"
	PaymentListParamsCurrencyTop PaymentListParamsCurrency = "TOP"
	PaymentListParamsCurrencyTry PaymentListParamsCurrency = "TRY"
	PaymentListParamsCurrencyTtd PaymentListParamsCurrency = "TTD"
	PaymentListParamsCurrencyTwd PaymentListParamsCurrency = "TWD"
	PaymentListParamsCurrencyTzs PaymentListParamsCurrency = "TZS"
	PaymentListParamsCurrencyUah PaymentListParamsCurrency = "UAH"
	PaymentListParamsCurrencyUgx PaymentListParamsCurrency = "UGX"
	PaymentListParamsCurrencyUsd PaymentListParamsCurrency = "USD"
	PaymentListParamsCurrencyUyu PaymentListParamsCurrency = "UYU"
	PaymentListParamsCurrencyUzs PaymentListParamsCurrency = "UZS"
	PaymentListParamsCurrencyVes PaymentListParamsCurrency = "VES"
	PaymentListParamsCurrencyVnd PaymentListParamsCurrency = "VND"
	PaymentListParamsCurrencyVuv PaymentListParamsCurrency = "VUV"
	PaymentListParamsCurrencyWst PaymentListParamsCurrency = "WST"
	PaymentListParamsCurrencyXaf PaymentListParamsCurrency = "XAF"
	PaymentListParamsCurrencyXcd PaymentListParamsCurrency = "XCD"
	PaymentListParamsCurrencyXof PaymentListParamsCurrency = "XOF"
	PaymentListParamsCurrencyXpf PaymentListParamsCurrency = "XPF"
	PaymentListParamsCurrencyYer PaymentListParamsCurrency = "YER"
	PaymentListParamsCurrencyZar PaymentListParamsCurrency = "ZAR"
	PaymentListParamsCurrencyZmw PaymentListParamsCurrency = "ZMW"
)

func (r PaymentListParamsCurrency) IsKnown() bool {
	switch r {
	case PaymentListParamsCurrencyAed, PaymentListParamsCurrencyAll, PaymentListParamsCurrencyAmd, PaymentListParamsCurrencyAng, PaymentListParamsCurrencyAoa, PaymentListParamsCurrencyArs, PaymentListParamsCurrencyAud, PaymentListParamsCurrencyAwg, PaymentListParamsCurrencyAzn, PaymentListParamsCurrencyBam, PaymentListParamsCurrencyBbd, PaymentListParamsCurrencyBdt, PaymentListParamsCurrencyBgn, PaymentListParamsCurrencyBhd, PaymentListParamsCurrencyBif, PaymentListParamsCurrencyBmd, PaymentListParamsCurrencyBnd, PaymentListParamsCurrencyBob, PaymentListParamsCurrencyBrl, PaymentListParamsCurrencyBsd, PaymentListParamsCurrencyBwp, PaymentListParamsCurrencyByn, PaymentListParamsCurrencyBzd, PaymentListParamsCurrencyCad, PaymentListParamsCurrencyChf, PaymentListParamsCurrencyClp, PaymentListParamsCurrencyCny, PaymentListParamsCurrencyCop, PaymentListParamsCurrencyCrc, PaymentListParamsCurrencyCup, PaymentListParamsCurrencyCve, PaymentListParamsCurrencyCzk, PaymentListParamsCurrencyDjf, PaymentListParamsCurrencyDkk, PaymentListParamsCurrencyDop, PaymentListParamsCurrencyDzd, PaymentListParamsCurrencyEgp, PaymentListParamsCurrencyEtb, PaymentListParamsCurrencyEur, PaymentListParamsCurrencyFjd, PaymentListParamsCurrencyFkp, PaymentListParamsCurrencyGbp, PaymentListParamsCurrencyGel, PaymentListParamsCurrencyGhs, PaymentListParamsCurrencyGip, PaymentListParamsCurrencyGmd, PaymentListParamsCurrencyGnf, PaymentListParamsCurrencyGtq, PaymentListParamsCurrencyGyd, PaymentListParamsCurrencyHkd, PaymentListParamsCurrencyHnl, PaymentListParamsCurrencyHrk, PaymentListParamsCurrencyHtg, PaymentListParamsCurrencyHuf, PaymentListParamsCurrencyIdr, PaymentListParamsCurrencyIls, PaymentListParamsCurrencyInr, PaymentListParamsCurrencyIqd, PaymentListParamsCurrencyJmd, PaymentListParamsCurrencyJod, PaymentListParamsCurrencyJpy, PaymentListParamsCurrencyKes, PaymentListParamsCurrencyKgs, PaymentListParamsCurrencyKhr, PaymentListParamsCurrencyKmf, PaymentListParamsCurrencyKrw, PaymentListParamsCurrencyKwd, PaymentListParamsCurrencyKyd, PaymentListParamsCurrencyKzt, PaymentListParamsCurrencyLak, PaymentListParamsCurrencyLbp, PaymentListParamsCurrencyLkr, PaymentListParamsCurrencyLrd, PaymentListParamsCurrencyLsl, PaymentListParamsCurrencyLyd, PaymentListParamsCurrencyMad, PaymentListParamsCurrencyMdl, PaymentListParamsCurrencyMga, PaymentListParamsCurrencyMkd, PaymentListParamsCurrencyMmk, PaymentListParamsCurrencyMnt, PaymentListParamsCurrencyMop, PaymentListParamsCurrencyMru, PaymentListParamsCurrencyMur, PaymentListParamsCurrencyMvr, PaymentListParamsCurrencyMwk, PaymentListParamsCurrencyMxn, PaymentListParamsCurrencyMyr, PaymentListParamsCurrencyMzn, PaymentListParamsCurrencyNad, PaymentListParamsCurrencyNgn, PaymentListParamsCurrencyNio, PaymentListParamsCurrencyNok, PaymentListParamsCurrencyNpr, PaymentListParamsCurrencyNzd, PaymentListParamsCurrencyOmr, PaymentListParamsCurrencyPab, PaymentListParamsCurrencyPen, PaymentListParamsCurrencyPgk, PaymentListParamsCurrencyPhp, PaymentListParamsCurrencyPkr, PaymentListParamsCurrencyPln, PaymentListParamsCurrencyPyg, PaymentListParamsCurrencyQar, PaymentListParamsCurrencyRon, PaymentListParamsCurrencyRsd, PaymentListParamsCurrencyRub, PaymentListParamsCurrencyRwf, PaymentListParamsCurrencySar, PaymentListParamsCurrencySbd, PaymentListParamsCurrencyScr, PaymentListParamsCurrencySek, PaymentListParamsCurrencySgd, PaymentListParamsCurrencyShp, PaymentListParamsCurrencySle, PaymentListParamsCurrencySll, PaymentListParamsCurrencySos, PaymentListParamsCurrencySrd, PaymentListParamsCurrencySsp, PaymentListParamsCurrencyStn, PaymentListParamsCurrencySvc, PaymentListParamsCurrencySzl, PaymentListParamsCurrencyThb, PaymentListParamsCurrencyTnd, PaymentListParamsCurrencyTop, PaymentListParamsCurrencyTry, PaymentListParamsCurrencyTtd, PaymentListParamsCurrencyTwd, PaymentListParamsCurrencyTzs, PaymentListParamsCurrencyUah, PaymentListParamsCurrencyUgx, PaymentListParamsCurrencyUsd, PaymentListParamsCurrencyUyu, PaymentListParamsCurrencyUzs, PaymentListParamsCurrencyVes, PaymentListParamsCurrencyVnd, PaymentListParamsCurrencyVuv, PaymentListParamsCurrencyWst, PaymentListParamsCurrencyXaf, PaymentListParamsCurrencyXcd, PaymentListParamsCurrencyXof, PaymentListParamsCurrencyXpf, PaymentListParamsCurrencyYer, PaymentListParamsCurrencyZar, PaymentListParamsCurrencyZmw:
		return true
	}
	return false
}

// The field that sets the order of the list. The default is `created_at`. With no
// `currency` filter, `amount` compares the stored USD equivalent of each payment,
// at the exchange rate on the payment date. Thus two payments in one currency can
// be in a different order than their `total_amount`, because the rates on their
// dates are different. For some adaptive pricing payments, the stored value does
// not include the adaptive pricing fee. With a `currency` filter, `amount`
// compares `total_amount`. Payments with the same value are in `created_at` order,
// then in `payment_id` order. These orders also follow `sort_order`.
type PaymentListParamsSortBy string

const (
	PaymentListParamsSortByCreatedAt PaymentListParamsSortBy = "created_at"
	PaymentListParamsSortByAmount    PaymentListParamsSortBy = "amount"
)

func (r PaymentListParamsSortBy) IsKnown() bool {
	switch r {
	case PaymentListParamsSortByCreatedAt, PaymentListParamsSortByAmount:
		return true
	}
	return false
}

// The direction of the sort. The default is `desc`.
type PaymentListParamsSortOrder string

const (
	PaymentListParamsSortOrderAsc  PaymentListParamsSortOrder = "asc"
	PaymentListParamsSortOrderDesc PaymentListParamsSortOrder = "desc"
)

func (r PaymentListParamsSortOrder) IsKnown() bool {
	switch r {
	case PaymentListParamsSortOrderAsc, PaymentListParamsSortOrderDesc:
		return true
	}
	return false
}

// Filter by status
type PaymentListParamsStatus string

const (
	PaymentListParamsStatusSucceeded                      PaymentListParamsStatus = "succeeded"
	PaymentListParamsStatusFailed                         PaymentListParamsStatus = "failed"
	PaymentListParamsStatusCancelled                      PaymentListParamsStatus = "cancelled"
	PaymentListParamsStatusProcessing                     PaymentListParamsStatus = "processing"
	PaymentListParamsStatusRequiresCustomerAction         PaymentListParamsStatus = "requires_customer_action"
	PaymentListParamsStatusRequiresMerchantAction         PaymentListParamsStatus = "requires_merchant_action"
	PaymentListParamsStatusRequiresPaymentMethod          PaymentListParamsStatus = "requires_payment_method"
	PaymentListParamsStatusRequiresConfirmation           PaymentListParamsStatus = "requires_confirmation"
	PaymentListParamsStatusRequiresCapture                PaymentListParamsStatus = "requires_capture"
	PaymentListParamsStatusPartiallyCaptured              PaymentListParamsStatus = "partially_captured"
	PaymentListParamsStatusPartiallyCapturedAndCapturable PaymentListParamsStatus = "partially_captured_and_capturable"
)

func (r PaymentListParamsStatus) IsKnown() bool {
	switch r {
	case PaymentListParamsStatusSucceeded, PaymentListParamsStatusFailed, PaymentListParamsStatusCancelled, PaymentListParamsStatusProcessing, PaymentListParamsStatusRequiresCustomerAction, PaymentListParamsStatusRequiresMerchantAction, PaymentListParamsStatusRequiresPaymentMethod, PaymentListParamsStatusRequiresConfirmation, PaymentListParamsStatusRequiresCapture, PaymentListParamsStatusPartiallyCaptured, PaymentListParamsStatusPartiallyCapturedAndCapturable:
		return true
	}
	return false
}

type PaymentGetLineItemsParams struct {
	// The currency of the amounts. It must be the currency that the customer paid in.
	// Without it, the amounts are in the settlement currency.
	Currency param.Field[Currency] `query:"currency"`
}

// URLQuery serializes [PaymentGetLineItemsParams]'s query parameters as
// `url.Values`.
func (r PaymentGetLineItemsParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
