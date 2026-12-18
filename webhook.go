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
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/tidwall/gjson"
)

// WebhookService contains methods and other services that help with interacting
// with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewWebhookService] method instead.
type WebhookService struct {
	Options []option.RequestOption
	Headers *WebhookHeaderService
}

// NewWebhookService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewWebhookService(opts ...option.RequestOption) (r *WebhookService) {
	r = &WebhookService{}
	r.Options = opts
	r.Headers = NewWebhookHeaderService(opts...)
	return
}

// Create a new webhook
func (r *WebhookService) New(ctx context.Context, body WebhookNewParams, opts ...option.RequestOption) (res *WebhookDetails, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "webhooks"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Get a webhook by id
func (r *WebhookService) Get(ctx context.Context, webhookID string, opts ...option.RequestOption) (res *WebhookDetails, err error) {
	opts = slices.Concat(r.Options, opts)
	if webhookID == "" {
		err = errors.New("missing required webhook_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("webhooks/%s", webhookID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Patch a webhook by id
func (r *WebhookService) Update(ctx context.Context, webhookID string, body WebhookUpdateParams, opts ...option.RequestOption) (res *WebhookDetails, err error) {
	opts = slices.Concat(r.Options, opts)
	if webhookID == "" {
		err = errors.New("missing required webhook_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("webhooks/%s", webhookID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// List all webhooks
func (r *WebhookService) List(ctx context.Context, query WebhookListParams, opts ...option.RequestOption) (res *pagination.CursorPagePagination[WebhookDetails], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "webhooks"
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

// List all webhooks
func (r *WebhookService) ListAutoPaging(ctx context.Context, query WebhookListParams, opts ...option.RequestOption) *pagination.CursorPagePaginationAutoPager[WebhookDetails] {
	return pagination.NewCursorPagePaginationAutoPager(r.List(ctx, query, opts...))
}

// Delete a webhook by id
func (r *WebhookService) Delete(ctx context.Context, webhookID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if webhookID == "" {
		err = errors.New("missing required webhook_id parameter")
		return err
	}
	path := fmt.Sprintf("webhooks/%s", webhookID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Get webhook secret by id
func (r *WebhookService) GetSecret(ctx context.Context, webhookID string, opts ...option.RequestOption) (res *WebhookGetSecretResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if webhookID == "" {
		err = errors.New("missing required webhook_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("webhooks/%s/secret", webhookID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

func (r *WebhookService) UnsafeUnwrap(payload []byte, opts ...option.RequestOption) (*UnsafeUnwrapWebhookEvent, error) {
	res := &UnsafeUnwrapWebhookEvent{}
	err := res.UnmarshalJSON(payload)
	if err != nil {
		return res, err
	}
	return res, nil
}

func (r *WebhookService) Unwrap(payload []byte, headers http.Header, opts ...option.RequestOption) (*UnwrapWebhookEvent, error) {
	opts = slices.Concat(r.Options, opts)
	cfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	key := cfg.WebhookKey
	if key == "" {
		return nil, errors.New("The WebhookKey option must be set in order to verify webhook headers")
	}
	wh, err := standardwebhooks.NewWebhook(key)
	if err != nil {
		return nil, err
	}
	err = wh.Verify(payload, headers)
	if err != nil {
		return nil, err
	}
	res := &UnwrapWebhookEvent{}
	err = res.UnmarshalJSON(payload)
	if err != nil {
		return res, err
	}
	return res, nil
}

type WebhookDetails struct {
	// The webhook's ID.
	ID string `json:"id" api:"required"`
	// Created at timestamp
	CreatedAt string `json:"created_at" api:"required"`
	// An example webhook name.
	Description string `json:"description" api:"required"`
	// Metadata of the webhook
	Metadata map[string]string `json:"metadata" api:"required"`
	// Updated at timestamp
	UpdatedAt string `json:"updated_at" api:"required"`
	// Url endpoint of the webhook
	URL string `json:"url" api:"required"`
	// Status of the webhook.
	//
	// If true, events are not sent
	Disabled bool `json:"disabled" api:"nullable"`
	// Filter events to the webhook.
	//
	// Webhook event will only be sent for events in the list.
	FilterTypes []string `json:"filter_types" api:"nullable"`
	// Configured rate limit
	RateLimit int64              `json:"rate_limit" api:"nullable"`
	JSON      webhookDetailsJSON `json:"-"`
}

// webhookDetailsJSON contains the JSON metadata for the struct [WebhookDetails]
type webhookDetailsJSON struct {
	ID          apijson.Field
	CreatedAt   apijson.Field
	Description apijson.Field
	Metadata    apijson.Field
	UpdatedAt   apijson.Field
	URL         apijson.Field
	Disabled    apijson.Field
	FilterTypes apijson.Field
	RateLimit   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *WebhookDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r webhookDetailsJSON) RawJSON() string {
	return r.raw
}

type WebhookGetSecretResponse struct {
	Secret string                       `json:"secret" api:"required" format:"password"`
	JSON   webhookGetSecretResponseJSON `json:"-"`
}

// webhookGetSecretResponseJSON contains the JSON metadata for the struct
// [WebhookGetSecretResponse]
type webhookGetSecretResponseJSON struct {
	Secret      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *WebhookGetSecretResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r webhookGetSecretResponseJSON) RawJSON() string {
	return r.raw
}

type AbandonedCheckoutDetectedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Webhook payload for abandoned_checkout.detected and abandoned_checkout.recovered
	// events
	Data AbandonedCheckoutDetectedWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type AbandonedCheckoutDetectedWebhookEventType `json:"type" api:"required"`
	JSON abandonedCheckoutDetectedWebhookEventJSON `json:"-"`
}

// abandonedCheckoutDetectedWebhookEventJSON contains the JSON metadata for the
// struct [AbandonedCheckoutDetectedWebhookEvent]
type abandonedCheckoutDetectedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AbandonedCheckoutDetectedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r abandonedCheckoutDetectedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r AbandonedCheckoutDetectedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r AbandonedCheckoutDetectedWebhookEvent) implementsUnwrapWebhookEvent() {}

// Webhook payload for abandoned_checkout.detected and abandoned_checkout.recovered
// events
type AbandonedCheckoutDetectedWebhookEventData struct {
	AbandonedAt       time.Time                                                  `json:"abandoned_at" api:"required" format:"date-time"`
	AbandonmentReason AbandonedCheckoutDetectedWebhookEventDataAbandonmentReason `json:"abandonment_reason" api:"required"`
	// Brand id this abandoned checkout belongs to
	BrandID            string                                          `json:"brand_id" api:"required"`
	CustomerID         string                                          `json:"customer_id" api:"required"`
	PaymentID          string                                          `json:"payment_id" api:"required"`
	Status             AbandonedCheckoutDetectedWebhookEventDataStatus `json:"status" api:"required"`
	RecoveredPaymentID string                                          `json:"recovered_payment_id" api:"nullable"`
	JSON               abandonedCheckoutDetectedWebhookEventDataJSON   `json:"-"`
}

// abandonedCheckoutDetectedWebhookEventDataJSON contains the JSON metadata for the
// struct [AbandonedCheckoutDetectedWebhookEventData]
type abandonedCheckoutDetectedWebhookEventDataJSON struct {
	AbandonedAt        apijson.Field
	AbandonmentReason  apijson.Field
	BrandID            apijson.Field
	CustomerID         apijson.Field
	PaymentID          apijson.Field
	Status             apijson.Field
	RecoveredPaymentID apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *AbandonedCheckoutDetectedWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r abandonedCheckoutDetectedWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

type AbandonedCheckoutDetectedWebhookEventDataAbandonmentReason string

const (
	AbandonedCheckoutDetectedWebhookEventDataAbandonmentReasonPaymentFailed      AbandonedCheckoutDetectedWebhookEventDataAbandonmentReason = "payment_failed"
	AbandonedCheckoutDetectedWebhookEventDataAbandonmentReasonCheckoutIncomplete AbandonedCheckoutDetectedWebhookEventDataAbandonmentReason = "checkout_incomplete"
)

func (r AbandonedCheckoutDetectedWebhookEventDataAbandonmentReason) IsKnown() bool {
	switch r {
	case AbandonedCheckoutDetectedWebhookEventDataAbandonmentReasonPaymentFailed, AbandonedCheckoutDetectedWebhookEventDataAbandonmentReasonCheckoutIncomplete:
		return true
	}
	return false
}

type AbandonedCheckoutDetectedWebhookEventDataStatus string

const (
	AbandonedCheckoutDetectedWebhookEventDataStatusAbandoned  AbandonedCheckoutDetectedWebhookEventDataStatus = "abandoned"
	AbandonedCheckoutDetectedWebhookEventDataStatusRecovering AbandonedCheckoutDetectedWebhookEventDataStatus = "recovering"
	AbandonedCheckoutDetectedWebhookEventDataStatusRecovered  AbandonedCheckoutDetectedWebhookEventDataStatus = "recovered"
	AbandonedCheckoutDetectedWebhookEventDataStatusExhausted  AbandonedCheckoutDetectedWebhookEventDataStatus = "exhausted"
	AbandonedCheckoutDetectedWebhookEventDataStatusOptedOut   AbandonedCheckoutDetectedWebhookEventDataStatus = "opted_out"
)

func (r AbandonedCheckoutDetectedWebhookEventDataStatus) IsKnown() bool {
	switch r {
	case AbandonedCheckoutDetectedWebhookEventDataStatusAbandoned, AbandonedCheckoutDetectedWebhookEventDataStatusRecovering, AbandonedCheckoutDetectedWebhookEventDataStatusRecovered, AbandonedCheckoutDetectedWebhookEventDataStatusExhausted, AbandonedCheckoutDetectedWebhookEventDataStatusOptedOut:
		return true
	}
	return false
}

// The event type
type AbandonedCheckoutDetectedWebhookEventType string

const (
	AbandonedCheckoutDetectedWebhookEventTypeAbandonedCheckoutDetected AbandonedCheckoutDetectedWebhookEventType = "abandoned_checkout.detected"
)

func (r AbandonedCheckoutDetectedWebhookEventType) IsKnown() bool {
	switch r {
	case AbandonedCheckoutDetectedWebhookEventTypeAbandonedCheckoutDetected:
		return true
	}
	return false
}

type AbandonedCheckoutRecoveredWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Webhook payload for abandoned_checkout.detected and abandoned_checkout.recovered
	// events
	Data AbandonedCheckoutRecoveredWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type AbandonedCheckoutRecoveredWebhookEventType `json:"type" api:"required"`
	JSON abandonedCheckoutRecoveredWebhookEventJSON `json:"-"`
}

// abandonedCheckoutRecoveredWebhookEventJSON contains the JSON metadata for the
// struct [AbandonedCheckoutRecoveredWebhookEvent]
type abandonedCheckoutRecoveredWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AbandonedCheckoutRecoveredWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r abandonedCheckoutRecoveredWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r AbandonedCheckoutRecoveredWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r AbandonedCheckoutRecoveredWebhookEvent) implementsUnwrapWebhookEvent() {}

// Webhook payload for abandoned_checkout.detected and abandoned_checkout.recovered
// events
type AbandonedCheckoutRecoveredWebhookEventData struct {
	AbandonedAt       time.Time                                                   `json:"abandoned_at" api:"required" format:"date-time"`
	AbandonmentReason AbandonedCheckoutRecoveredWebhookEventDataAbandonmentReason `json:"abandonment_reason" api:"required"`
	// Brand id this abandoned checkout belongs to
	BrandID            string                                           `json:"brand_id" api:"required"`
	CustomerID         string                                           `json:"customer_id" api:"required"`
	PaymentID          string                                           `json:"payment_id" api:"required"`
	Status             AbandonedCheckoutRecoveredWebhookEventDataStatus `json:"status" api:"required"`
	RecoveredPaymentID string                                           `json:"recovered_payment_id" api:"nullable"`
	JSON               abandonedCheckoutRecoveredWebhookEventDataJSON   `json:"-"`
}

// abandonedCheckoutRecoveredWebhookEventDataJSON contains the JSON metadata for
// the struct [AbandonedCheckoutRecoveredWebhookEventData]
type abandonedCheckoutRecoveredWebhookEventDataJSON struct {
	AbandonedAt        apijson.Field
	AbandonmentReason  apijson.Field
	BrandID            apijson.Field
	CustomerID         apijson.Field
	PaymentID          apijson.Field
	Status             apijson.Field
	RecoveredPaymentID apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *AbandonedCheckoutRecoveredWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r abandonedCheckoutRecoveredWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

type AbandonedCheckoutRecoveredWebhookEventDataAbandonmentReason string

const (
	AbandonedCheckoutRecoveredWebhookEventDataAbandonmentReasonPaymentFailed      AbandonedCheckoutRecoveredWebhookEventDataAbandonmentReason = "payment_failed"
	AbandonedCheckoutRecoveredWebhookEventDataAbandonmentReasonCheckoutIncomplete AbandonedCheckoutRecoveredWebhookEventDataAbandonmentReason = "checkout_incomplete"
)

func (r AbandonedCheckoutRecoveredWebhookEventDataAbandonmentReason) IsKnown() bool {
	switch r {
	case AbandonedCheckoutRecoveredWebhookEventDataAbandonmentReasonPaymentFailed, AbandonedCheckoutRecoveredWebhookEventDataAbandonmentReasonCheckoutIncomplete:
		return true
	}
	return false
}

type AbandonedCheckoutRecoveredWebhookEventDataStatus string

const (
	AbandonedCheckoutRecoveredWebhookEventDataStatusAbandoned  AbandonedCheckoutRecoveredWebhookEventDataStatus = "abandoned"
	AbandonedCheckoutRecoveredWebhookEventDataStatusRecovering AbandonedCheckoutRecoveredWebhookEventDataStatus = "recovering"
	AbandonedCheckoutRecoveredWebhookEventDataStatusRecovered  AbandonedCheckoutRecoveredWebhookEventDataStatus = "recovered"
	AbandonedCheckoutRecoveredWebhookEventDataStatusExhausted  AbandonedCheckoutRecoveredWebhookEventDataStatus = "exhausted"
	AbandonedCheckoutRecoveredWebhookEventDataStatusOptedOut   AbandonedCheckoutRecoveredWebhookEventDataStatus = "opted_out"
)

func (r AbandonedCheckoutRecoveredWebhookEventDataStatus) IsKnown() bool {
	switch r {
	case AbandonedCheckoutRecoveredWebhookEventDataStatusAbandoned, AbandonedCheckoutRecoveredWebhookEventDataStatusRecovering, AbandonedCheckoutRecoveredWebhookEventDataStatusRecovered, AbandonedCheckoutRecoveredWebhookEventDataStatusExhausted, AbandonedCheckoutRecoveredWebhookEventDataStatusOptedOut:
		return true
	}
	return false
}

// The event type
type AbandonedCheckoutRecoveredWebhookEventType string

const (
	AbandonedCheckoutRecoveredWebhookEventTypeAbandonedCheckoutRecovered AbandonedCheckoutRecoveredWebhookEventType = "abandoned_checkout.recovered"
)

func (r AbandonedCheckoutRecoveredWebhookEventType) IsKnown() bool {
	switch r {
	case AbandonedCheckoutRecoveredWebhookEventTypeAbandonedCheckoutRecovered:
		return true
	}
	return false
}

type CheckoutSessionBlockedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// The payload of a `checkout_session.blocked` webhook.
	Data CheckoutSessionBlockedWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type CheckoutSessionBlockedWebhookEventType `json:"type" api:"required"`
	JSON checkoutSessionBlockedWebhookEventJSON `json:"-"`
}

// checkoutSessionBlockedWebhookEventJSON contains the JSON metadata for the struct
// [CheckoutSessionBlockedWebhookEvent]
type checkoutSessionBlockedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CheckoutSessionBlockedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkoutSessionBlockedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CheckoutSessionBlockedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r CheckoutSessionBlockedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The payload of a `checkout_session.blocked` webhook.
type CheckoutSessionBlockedWebhookEventData struct {
	CheckoutSessionID string `json:"checkout_session_id" api:"required"`
	// The reason that the checkout cannot start a live payment.
	Message string `json:"message" api:"required"`
	// The origin host that the session has when Dodo Payments sends the webhook. When
	// the host of `return_url` is the reason, it is that host, and `message` tells
	// this. Null when the checkout has no host, or has a host of Dodo Payments, a host
	// of a site for links (for example `l.instagram.com`) or a private address. After
	// the refusal, a page load from a different site can set the host, if the session
	// had no host or a host of Dodo Payments.
	Domain string                                     `json:"domain" api:"nullable"`
	JSON   checkoutSessionBlockedWebhookEventDataJSON `json:"-"`
}

// checkoutSessionBlockedWebhookEventDataJSON contains the JSON metadata for the
// struct [CheckoutSessionBlockedWebhookEventData]
type checkoutSessionBlockedWebhookEventDataJSON struct {
	CheckoutSessionID apijson.Field
	Message           apijson.Field
	Domain            apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *CheckoutSessionBlockedWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkoutSessionBlockedWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The event type
type CheckoutSessionBlockedWebhookEventType string

const (
	CheckoutSessionBlockedWebhookEventTypeCheckoutSessionBlocked CheckoutSessionBlockedWebhookEventType = "checkout_session.blocked"
)

func (r CheckoutSessionBlockedWebhookEventType) IsKnown() bool {
	switch r {
	case CheckoutSessionBlockedWebhookEventTypeCheckoutSessionBlocked:
		return true
	}
	return false
}

type CreditAddedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Response for a ledger entry
	Data CreditLedgerEntry `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type CreditAddedWebhookEventType `json:"type" api:"required"`
	JSON creditAddedWebhookEventJSON `json:"-"`
}

// creditAddedWebhookEventJSON contains the JSON metadata for the struct
// [CreditAddedWebhookEvent]
type creditAddedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CreditAddedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditAddedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CreditAddedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r CreditAddedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type CreditAddedWebhookEventType string

const (
	CreditAddedWebhookEventTypeCreditAdded CreditAddedWebhookEventType = "credit.added"
)

func (r CreditAddedWebhookEventType) IsKnown() bool {
	switch r {
	case CreditAddedWebhookEventTypeCreditAdded:
		return true
	}
	return false
}

type CreditAutoTopUpFailedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Webhook payload for credit.auto_top_up.succeeded and credit.auto_top_up.failed
	// events
	Data CreditAutoTopUpFailedWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type CreditAutoTopUpFailedWebhookEventType `json:"type" api:"required"`
	JSON creditAutoTopUpFailedWebhookEventJSON `json:"-"`
}

// creditAutoTopUpFailedWebhookEventJSON contains the JSON metadata for the struct
// [CreditAutoTopUpFailedWebhookEvent]
type creditAutoTopUpFailedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CreditAutoTopUpFailedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditAutoTopUpFailedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CreditAutoTopUpFailedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r CreditAutoTopUpFailedWebhookEvent) implementsUnwrapWebhookEvent() {}

// Webhook payload for credit.auto_top_up.succeeded and credit.auto_top_up.failed
// events
type CreditAutoTopUpFailedWebhookEventData struct {
	// Brand id of the subscription
	BrandID               string `json:"brand_id" api:"required"`
	CreditEntitlementID   string `json:"credit_entitlement_id" api:"required"`
	CreditEntitlementName string `json:"credit_entitlement_name" api:"required"`
	CustomerID            string `json:"customer_id" api:"required"`
	SubscriptionID        string `json:"subscription_id" api:"required"`
	// The charged amount in minor units of `currency`.
	Amount int64 `json:"amount" api:"nullable"`
	// The credits of the refill. Null when no charge was written.
	Credits  string   `json:"credits" api:"nullable"`
	Currency Currency `json:"currency" api:"nullable"`
	// The reason of the processor for a failed charge.
	FailureReason string                                    `json:"failure_reason" api:"nullable"`
	InvoiceID     string                                    `json:"invoice_id" api:"nullable"`
	PaymentID     string                                    `json:"payment_id" api:"nullable"`
	JSON          creditAutoTopUpFailedWebhookEventDataJSON `json:"-"`
}

// creditAutoTopUpFailedWebhookEventDataJSON contains the JSON metadata for the
// struct [CreditAutoTopUpFailedWebhookEventData]
type creditAutoTopUpFailedWebhookEventDataJSON struct {
	BrandID               apijson.Field
	CreditEntitlementID   apijson.Field
	CreditEntitlementName apijson.Field
	CustomerID            apijson.Field
	SubscriptionID        apijson.Field
	Amount                apijson.Field
	Credits               apijson.Field
	Currency              apijson.Field
	FailureReason         apijson.Field
	InvoiceID             apijson.Field
	PaymentID             apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *CreditAutoTopUpFailedWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditAutoTopUpFailedWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The event type
type CreditAutoTopUpFailedWebhookEventType string

const (
	CreditAutoTopUpFailedWebhookEventTypeCreditAutoTopUpFailed CreditAutoTopUpFailedWebhookEventType = "credit.auto_top_up.failed"
)

func (r CreditAutoTopUpFailedWebhookEventType) IsKnown() bool {
	switch r {
	case CreditAutoTopUpFailedWebhookEventTypeCreditAutoTopUpFailed:
		return true
	}
	return false
}

type CreditAutoTopUpSucceededWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Webhook payload for credit.auto_top_up.succeeded and credit.auto_top_up.failed
	// events
	Data CreditAutoTopUpSucceededWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type CreditAutoTopUpSucceededWebhookEventType `json:"type" api:"required"`
	JSON creditAutoTopUpSucceededWebhookEventJSON `json:"-"`
}

// creditAutoTopUpSucceededWebhookEventJSON contains the JSON metadata for the
// struct [CreditAutoTopUpSucceededWebhookEvent]
type creditAutoTopUpSucceededWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CreditAutoTopUpSucceededWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditAutoTopUpSucceededWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CreditAutoTopUpSucceededWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r CreditAutoTopUpSucceededWebhookEvent) implementsUnwrapWebhookEvent() {}

// Webhook payload for credit.auto_top_up.succeeded and credit.auto_top_up.failed
// events
type CreditAutoTopUpSucceededWebhookEventData struct {
	// Brand id of the subscription
	BrandID               string `json:"brand_id" api:"required"`
	CreditEntitlementID   string `json:"credit_entitlement_id" api:"required"`
	CreditEntitlementName string `json:"credit_entitlement_name" api:"required"`
	CustomerID            string `json:"customer_id" api:"required"`
	SubscriptionID        string `json:"subscription_id" api:"required"`
	// The charged amount in minor units of `currency`.
	Amount int64 `json:"amount" api:"nullable"`
	// The credits of the refill. Null when no charge was written.
	Credits  string   `json:"credits" api:"nullable"`
	Currency Currency `json:"currency" api:"nullable"`
	// The reason of the processor for a failed charge.
	FailureReason string                                       `json:"failure_reason" api:"nullable"`
	InvoiceID     string                                       `json:"invoice_id" api:"nullable"`
	PaymentID     string                                       `json:"payment_id" api:"nullable"`
	JSON          creditAutoTopUpSucceededWebhookEventDataJSON `json:"-"`
}

// creditAutoTopUpSucceededWebhookEventDataJSON contains the JSON metadata for the
// struct [CreditAutoTopUpSucceededWebhookEventData]
type creditAutoTopUpSucceededWebhookEventDataJSON struct {
	BrandID               apijson.Field
	CreditEntitlementID   apijson.Field
	CreditEntitlementName apijson.Field
	CustomerID            apijson.Field
	SubscriptionID        apijson.Field
	Amount                apijson.Field
	Credits               apijson.Field
	Currency              apijson.Field
	FailureReason         apijson.Field
	InvoiceID             apijson.Field
	PaymentID             apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *CreditAutoTopUpSucceededWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditAutoTopUpSucceededWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The event type
type CreditAutoTopUpSucceededWebhookEventType string

const (
	CreditAutoTopUpSucceededWebhookEventTypeCreditAutoTopUpSucceeded CreditAutoTopUpSucceededWebhookEventType = "credit.auto_top_up.succeeded"
)

func (r CreditAutoTopUpSucceededWebhookEventType) IsKnown() bool {
	switch r {
	case CreditAutoTopUpSucceededWebhookEventTypeCreditAutoTopUpSucceeded:
		return true
	}
	return false
}

type CreditBalanceLowWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Webhook payload for credit.balance_low event
	Data CreditBalanceLowWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type CreditBalanceLowWebhookEventType `json:"type" api:"required"`
	JSON creditBalanceLowWebhookEventJSON `json:"-"`
}

// creditBalanceLowWebhookEventJSON contains the JSON metadata for the struct
// [CreditBalanceLowWebhookEvent]
type creditBalanceLowWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CreditBalanceLowWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditBalanceLowWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CreditBalanceLowWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r CreditBalanceLowWebhookEvent) implementsUnwrapWebhookEvent() {}

// Webhook payload for credit.balance_low event
type CreditBalanceLowWebhookEventData struct {
	AvailableBalance string `json:"available_balance" api:"required"`
	// Brand id this credit entitlement belongs to
	BrandID                   string                               `json:"brand_id" api:"required"`
	CreditEntitlementID       string                               `json:"credit_entitlement_id" api:"required"`
	CreditEntitlementName     string                               `json:"credit_entitlement_name" api:"required"`
	CustomerID                string                               `json:"customer_id" api:"required"`
	SubscriptionCreditsAmount string                               `json:"subscription_credits_amount" api:"required"`
	SubscriptionID            string                               `json:"subscription_id" api:"required"`
	ThresholdAmount           string                               `json:"threshold_amount" api:"required"`
	ThresholdPercent          int64                                `json:"threshold_percent" api:"required"`
	JSON                      creditBalanceLowWebhookEventDataJSON `json:"-"`
}

// creditBalanceLowWebhookEventDataJSON contains the JSON metadata for the struct
// [CreditBalanceLowWebhookEventData]
type creditBalanceLowWebhookEventDataJSON struct {
	AvailableBalance          apijson.Field
	BrandID                   apijson.Field
	CreditEntitlementID       apijson.Field
	CreditEntitlementName     apijson.Field
	CustomerID                apijson.Field
	SubscriptionCreditsAmount apijson.Field
	SubscriptionID            apijson.Field
	ThresholdAmount           apijson.Field
	ThresholdPercent          apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *CreditBalanceLowWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditBalanceLowWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The event type
type CreditBalanceLowWebhookEventType string

const (
	CreditBalanceLowWebhookEventTypeCreditBalanceLow CreditBalanceLowWebhookEventType = "credit.balance_low"
)

func (r CreditBalanceLowWebhookEventType) IsKnown() bool {
	switch r {
	case CreditBalanceLowWebhookEventTypeCreditBalanceLow:
		return true
	}
	return false
}

type CreditDeductedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Response for a ledger entry
	Data CreditLedgerEntry `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type CreditDeductedWebhookEventType `json:"type" api:"required"`
	JSON creditDeductedWebhookEventJSON `json:"-"`
}

// creditDeductedWebhookEventJSON contains the JSON metadata for the struct
// [CreditDeductedWebhookEvent]
type creditDeductedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CreditDeductedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditDeductedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CreditDeductedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r CreditDeductedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type CreditDeductedWebhookEventType string

const (
	CreditDeductedWebhookEventTypeCreditDeducted CreditDeductedWebhookEventType = "credit.deducted"
)

func (r CreditDeductedWebhookEventType) IsKnown() bool {
	switch r {
	case CreditDeductedWebhookEventTypeCreditDeducted:
		return true
	}
	return false
}

type CreditExpiredWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Response for a ledger entry
	Data CreditLedgerEntry `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type CreditExpiredWebhookEventType `json:"type" api:"required"`
	JSON creditExpiredWebhookEventJSON `json:"-"`
}

// creditExpiredWebhookEventJSON contains the JSON metadata for the struct
// [CreditExpiredWebhookEvent]
type creditExpiredWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CreditExpiredWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditExpiredWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CreditExpiredWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r CreditExpiredWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type CreditExpiredWebhookEventType string

const (
	CreditExpiredWebhookEventTypeCreditExpired CreditExpiredWebhookEventType = "credit.expired"
)

func (r CreditExpiredWebhookEventType) IsKnown() bool {
	switch r {
	case CreditExpiredWebhookEventTypeCreditExpired:
		return true
	}
	return false
}

type CreditManualAdjustmentWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Response for a ledger entry
	Data CreditLedgerEntry `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type CreditManualAdjustmentWebhookEventType `json:"type" api:"required"`
	JSON creditManualAdjustmentWebhookEventJSON `json:"-"`
}

// creditManualAdjustmentWebhookEventJSON contains the JSON metadata for the struct
// [CreditManualAdjustmentWebhookEvent]
type creditManualAdjustmentWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CreditManualAdjustmentWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditManualAdjustmentWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CreditManualAdjustmentWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r CreditManualAdjustmentWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type CreditManualAdjustmentWebhookEventType string

const (
	CreditManualAdjustmentWebhookEventTypeCreditManualAdjustment CreditManualAdjustmentWebhookEventType = "credit.manual_adjustment"
)

func (r CreditManualAdjustmentWebhookEventType) IsKnown() bool {
	switch r {
	case CreditManualAdjustmentWebhookEventTypeCreditManualAdjustment:
		return true
	}
	return false
}

type CreditOverageChargedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Response for a ledger entry
	Data CreditLedgerEntry `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type CreditOverageChargedWebhookEventType `json:"type" api:"required"`
	JSON creditOverageChargedWebhookEventJSON `json:"-"`
}

// creditOverageChargedWebhookEventJSON contains the JSON metadata for the struct
// [CreditOverageChargedWebhookEvent]
type creditOverageChargedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CreditOverageChargedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditOverageChargedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CreditOverageChargedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r CreditOverageChargedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type CreditOverageChargedWebhookEventType string

const (
	CreditOverageChargedWebhookEventTypeCreditOverageCharged CreditOverageChargedWebhookEventType = "credit.overage_charged"
)

func (r CreditOverageChargedWebhookEventType) IsKnown() bool {
	switch r {
	case CreditOverageChargedWebhookEventTypeCreditOverageCharged:
		return true
	}
	return false
}

type CreditOverageResetWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Response for a ledger entry
	Data CreditLedgerEntry `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type CreditOverageResetWebhookEventType `json:"type" api:"required"`
	JSON creditOverageResetWebhookEventJSON `json:"-"`
}

// creditOverageResetWebhookEventJSON contains the JSON metadata for the struct
// [CreditOverageResetWebhookEvent]
type creditOverageResetWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CreditOverageResetWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditOverageResetWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CreditOverageResetWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r CreditOverageResetWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type CreditOverageResetWebhookEventType string

const (
	CreditOverageResetWebhookEventTypeCreditOverageReset CreditOverageResetWebhookEventType = "credit.overage_reset"
)

func (r CreditOverageResetWebhookEventType) IsKnown() bool {
	switch r {
	case CreditOverageResetWebhookEventTypeCreditOverageReset:
		return true
	}
	return false
}

type CreditRolledOverWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Response for a ledger entry
	Data CreditLedgerEntry `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type CreditRolledOverWebhookEventType `json:"type" api:"required"`
	JSON creditRolledOverWebhookEventJSON `json:"-"`
}

// creditRolledOverWebhookEventJSON contains the JSON metadata for the struct
// [CreditRolledOverWebhookEvent]
type creditRolledOverWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CreditRolledOverWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditRolledOverWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CreditRolledOverWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r CreditRolledOverWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type CreditRolledOverWebhookEventType string

const (
	CreditRolledOverWebhookEventTypeCreditRolledOver CreditRolledOverWebhookEventType = "credit.rolled_over"
)

func (r CreditRolledOverWebhookEventType) IsKnown() bool {
	switch r {
	case CreditRolledOverWebhookEventTypeCreditRolledOver:
		return true
	}
	return false
}

type CreditRolloverForfeitedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Response for a ledger entry
	Data CreditLedgerEntry `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type CreditRolloverForfeitedWebhookEventType `json:"type" api:"required"`
	JSON creditRolloverForfeitedWebhookEventJSON `json:"-"`
}

// creditRolloverForfeitedWebhookEventJSON contains the JSON metadata for the
// struct [CreditRolloverForfeitedWebhookEvent]
type creditRolloverForfeitedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CreditRolloverForfeitedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditRolloverForfeitedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CreditRolloverForfeitedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r CreditRolloverForfeitedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type CreditRolloverForfeitedWebhookEventType string

const (
	CreditRolloverForfeitedWebhookEventTypeCreditRolloverForfeited CreditRolloverForfeitedWebhookEventType = "credit.rollover_forfeited"
)

func (r CreditRolloverForfeitedWebhookEventType) IsKnown() bool {
	switch r {
	case CreditRolloverForfeitedWebhookEventTypeCreditRolloverForfeited:
		return true
	}
	return false
}

type DisputeAcceptedWebhookEvent struct {
	// The business identifier
	BusinessID string  `json:"business_id" api:"required"`
	Data       Dispute `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type DisputeAcceptedWebhookEventType `json:"type" api:"required"`
	JSON disputeAcceptedWebhookEventJSON `json:"-"`
}

// disputeAcceptedWebhookEventJSON contains the JSON metadata for the struct
// [DisputeAcceptedWebhookEvent]
type disputeAcceptedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DisputeAcceptedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r disputeAcceptedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DisputeAcceptedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r DisputeAcceptedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type DisputeAcceptedWebhookEventType string

const (
	DisputeAcceptedWebhookEventTypeDisputeAccepted DisputeAcceptedWebhookEventType = "dispute.accepted"
)

func (r DisputeAcceptedWebhookEventType) IsKnown() bool {
	switch r {
	case DisputeAcceptedWebhookEventTypeDisputeAccepted:
		return true
	}
	return false
}

type DisputeCancelledWebhookEvent struct {
	// The business identifier
	BusinessID string  `json:"business_id" api:"required"`
	Data       Dispute `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type DisputeCancelledWebhookEventType `json:"type" api:"required"`
	JSON disputeCancelledWebhookEventJSON `json:"-"`
}

// disputeCancelledWebhookEventJSON contains the JSON metadata for the struct
// [DisputeCancelledWebhookEvent]
type disputeCancelledWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DisputeCancelledWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r disputeCancelledWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DisputeCancelledWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r DisputeCancelledWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type DisputeCancelledWebhookEventType string

const (
	DisputeCancelledWebhookEventTypeDisputeCancelled DisputeCancelledWebhookEventType = "dispute.cancelled"
)

func (r DisputeCancelledWebhookEventType) IsKnown() bool {
	switch r {
	case DisputeCancelledWebhookEventTypeDisputeCancelled:
		return true
	}
	return false
}

type DisputeChallengedWebhookEvent struct {
	// The business identifier
	BusinessID string  `json:"business_id" api:"required"`
	Data       Dispute `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type DisputeChallengedWebhookEventType `json:"type" api:"required"`
	JSON disputeChallengedWebhookEventJSON `json:"-"`
}

// disputeChallengedWebhookEventJSON contains the JSON metadata for the struct
// [DisputeChallengedWebhookEvent]
type disputeChallengedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DisputeChallengedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r disputeChallengedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DisputeChallengedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r DisputeChallengedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type DisputeChallengedWebhookEventType string

const (
	DisputeChallengedWebhookEventTypeDisputeChallenged DisputeChallengedWebhookEventType = "dispute.challenged"
)

func (r DisputeChallengedWebhookEventType) IsKnown() bool {
	switch r {
	case DisputeChallengedWebhookEventTypeDisputeChallenged:
		return true
	}
	return false
}

type DisputeExpiredWebhookEvent struct {
	// The business identifier
	BusinessID string  `json:"business_id" api:"required"`
	Data       Dispute `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type DisputeExpiredWebhookEventType `json:"type" api:"required"`
	JSON disputeExpiredWebhookEventJSON `json:"-"`
}

// disputeExpiredWebhookEventJSON contains the JSON metadata for the struct
// [DisputeExpiredWebhookEvent]
type disputeExpiredWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DisputeExpiredWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r disputeExpiredWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DisputeExpiredWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r DisputeExpiredWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type DisputeExpiredWebhookEventType string

const (
	DisputeExpiredWebhookEventTypeDisputeExpired DisputeExpiredWebhookEventType = "dispute.expired"
)

func (r DisputeExpiredWebhookEventType) IsKnown() bool {
	switch r {
	case DisputeExpiredWebhookEventTypeDisputeExpired:
		return true
	}
	return false
}

type DisputeLostWebhookEvent struct {
	// The business identifier
	BusinessID string  `json:"business_id" api:"required"`
	Data       Dispute `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type DisputeLostWebhookEventType `json:"type" api:"required"`
	JSON disputeLostWebhookEventJSON `json:"-"`
}

// disputeLostWebhookEventJSON contains the JSON metadata for the struct
// [DisputeLostWebhookEvent]
type disputeLostWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DisputeLostWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r disputeLostWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DisputeLostWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r DisputeLostWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type DisputeLostWebhookEventType string

const (
	DisputeLostWebhookEventTypeDisputeLost DisputeLostWebhookEventType = "dispute.lost"
)

func (r DisputeLostWebhookEventType) IsKnown() bool {
	switch r {
	case DisputeLostWebhookEventTypeDisputeLost:
		return true
	}
	return false
}

type DisputeOpenedWebhookEvent struct {
	// The business identifier
	BusinessID string  `json:"business_id" api:"required"`
	Data       Dispute `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type DisputeOpenedWebhookEventType `json:"type" api:"required"`
	JSON disputeOpenedWebhookEventJSON `json:"-"`
}

// disputeOpenedWebhookEventJSON contains the JSON metadata for the struct
// [DisputeOpenedWebhookEvent]
type disputeOpenedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DisputeOpenedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r disputeOpenedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DisputeOpenedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r DisputeOpenedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type DisputeOpenedWebhookEventType string

const (
	DisputeOpenedWebhookEventTypeDisputeOpened DisputeOpenedWebhookEventType = "dispute.opened"
)

func (r DisputeOpenedWebhookEventType) IsKnown() bool {
	switch r {
	case DisputeOpenedWebhookEventTypeDisputeOpened:
		return true
	}
	return false
}

type DisputeWonWebhookEvent struct {
	// The business identifier
	BusinessID string  `json:"business_id" api:"required"`
	Data       Dispute `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type DisputeWonWebhookEventType `json:"type" api:"required"`
	JSON disputeWonWebhookEventJSON `json:"-"`
}

// disputeWonWebhookEventJSON contains the JSON metadata for the struct
// [DisputeWonWebhookEvent]
type disputeWonWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DisputeWonWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r disputeWonWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DisputeWonWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r DisputeWonWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type DisputeWonWebhookEventType string

const (
	DisputeWonWebhookEventTypeDisputeWon DisputeWonWebhookEventType = "dispute.won"
)

func (r DisputeWonWebhookEventType) IsKnown() bool {
	switch r {
	case DisputeWonWebhookEventTypeDisputeWon:
		return true
	}
	return false
}

type DunningRecoveredWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Webhook payload for dunning.started and dunning.recovered events
	Data DunningRecoveredWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type DunningRecoveredWebhookEventType `json:"type" api:"required"`
	JSON dunningRecoveredWebhookEventJSON `json:"-"`
}

// dunningRecoveredWebhookEventJSON contains the JSON metadata for the struct
// [DunningRecoveredWebhookEvent]
type dunningRecoveredWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DunningRecoveredWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dunningRecoveredWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DunningRecoveredWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r DunningRecoveredWebhookEvent) implementsUnwrapWebhookEvent() {}

// Webhook payload for dunning.started and dunning.recovered events
type DunningRecoveredWebhookEventData struct {
	// Brand id this dunning attempt belongs to
	BrandID        string                                       `json:"brand_id" api:"required"`
	CreatedAt      time.Time                                    `json:"created_at" api:"required" format:"date-time"`
	CustomerID     string                                       `json:"customer_id" api:"required"`
	Status         DunningRecoveredWebhookEventDataStatus       `json:"status" api:"required"`
	SubscriptionID string                                       `json:"subscription_id" api:"required"`
	TriggerState   DunningRecoveredWebhookEventDataTriggerState `json:"trigger_state" api:"required"`
	PaymentID      string                                       `json:"payment_id" api:"nullable"`
	JSON           dunningRecoveredWebhookEventDataJSON         `json:"-"`
}

// dunningRecoveredWebhookEventDataJSON contains the JSON metadata for the struct
// [DunningRecoveredWebhookEventData]
type dunningRecoveredWebhookEventDataJSON struct {
	BrandID        apijson.Field
	CreatedAt      apijson.Field
	CustomerID     apijson.Field
	Status         apijson.Field
	SubscriptionID apijson.Field
	TriggerState   apijson.Field
	PaymentID      apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *DunningRecoveredWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dunningRecoveredWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

type DunningRecoveredWebhookEventDataStatus string

const (
	DunningRecoveredWebhookEventDataStatusRecovering DunningRecoveredWebhookEventDataStatus = "recovering"
	DunningRecoveredWebhookEventDataStatusRecovered  DunningRecoveredWebhookEventDataStatus = "recovered"
	DunningRecoveredWebhookEventDataStatusExhausted  DunningRecoveredWebhookEventDataStatus = "exhausted"
)

func (r DunningRecoveredWebhookEventDataStatus) IsKnown() bool {
	switch r {
	case DunningRecoveredWebhookEventDataStatusRecovering, DunningRecoveredWebhookEventDataStatusRecovered, DunningRecoveredWebhookEventDataStatusExhausted:
		return true
	}
	return false
}

type DunningRecoveredWebhookEventDataTriggerState string

const (
	DunningRecoveredWebhookEventDataTriggerStateOnHold    DunningRecoveredWebhookEventDataTriggerState = "on_hold"
	DunningRecoveredWebhookEventDataTriggerStateCancelled DunningRecoveredWebhookEventDataTriggerState = "cancelled"
	DunningRecoveredWebhookEventDataTriggerStatePastDue   DunningRecoveredWebhookEventDataTriggerState = "past_due"
)

func (r DunningRecoveredWebhookEventDataTriggerState) IsKnown() bool {
	switch r {
	case DunningRecoveredWebhookEventDataTriggerStateOnHold, DunningRecoveredWebhookEventDataTriggerStateCancelled, DunningRecoveredWebhookEventDataTriggerStatePastDue:
		return true
	}
	return false
}

// The event type
type DunningRecoveredWebhookEventType string

const (
	DunningRecoveredWebhookEventTypeDunningRecovered DunningRecoveredWebhookEventType = "dunning.recovered"
)

func (r DunningRecoveredWebhookEventType) IsKnown() bool {
	switch r {
	case DunningRecoveredWebhookEventTypeDunningRecovered:
		return true
	}
	return false
}

type DunningStartedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Webhook payload for dunning.started and dunning.recovered events
	Data DunningStartedWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type DunningStartedWebhookEventType `json:"type" api:"required"`
	JSON dunningStartedWebhookEventJSON `json:"-"`
}

// dunningStartedWebhookEventJSON contains the JSON metadata for the struct
// [DunningStartedWebhookEvent]
type dunningStartedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DunningStartedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dunningStartedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DunningStartedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r DunningStartedWebhookEvent) implementsUnwrapWebhookEvent() {}

// Webhook payload for dunning.started and dunning.recovered events
type DunningStartedWebhookEventData struct {
	// Brand id this dunning attempt belongs to
	BrandID        string                                     `json:"brand_id" api:"required"`
	CreatedAt      time.Time                                  `json:"created_at" api:"required" format:"date-time"`
	CustomerID     string                                     `json:"customer_id" api:"required"`
	Status         DunningStartedWebhookEventDataStatus       `json:"status" api:"required"`
	SubscriptionID string                                     `json:"subscription_id" api:"required"`
	TriggerState   DunningStartedWebhookEventDataTriggerState `json:"trigger_state" api:"required"`
	PaymentID      string                                     `json:"payment_id" api:"nullable"`
	JSON           dunningStartedWebhookEventDataJSON         `json:"-"`
}

// dunningStartedWebhookEventDataJSON contains the JSON metadata for the struct
// [DunningStartedWebhookEventData]
type dunningStartedWebhookEventDataJSON struct {
	BrandID        apijson.Field
	CreatedAt      apijson.Field
	CustomerID     apijson.Field
	Status         apijson.Field
	SubscriptionID apijson.Field
	TriggerState   apijson.Field
	PaymentID      apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *DunningStartedWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dunningStartedWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

type DunningStartedWebhookEventDataStatus string

const (
	DunningStartedWebhookEventDataStatusRecovering DunningStartedWebhookEventDataStatus = "recovering"
	DunningStartedWebhookEventDataStatusRecovered  DunningStartedWebhookEventDataStatus = "recovered"
	DunningStartedWebhookEventDataStatusExhausted  DunningStartedWebhookEventDataStatus = "exhausted"
)

func (r DunningStartedWebhookEventDataStatus) IsKnown() bool {
	switch r {
	case DunningStartedWebhookEventDataStatusRecovering, DunningStartedWebhookEventDataStatusRecovered, DunningStartedWebhookEventDataStatusExhausted:
		return true
	}
	return false
}

type DunningStartedWebhookEventDataTriggerState string

const (
	DunningStartedWebhookEventDataTriggerStateOnHold    DunningStartedWebhookEventDataTriggerState = "on_hold"
	DunningStartedWebhookEventDataTriggerStateCancelled DunningStartedWebhookEventDataTriggerState = "cancelled"
	DunningStartedWebhookEventDataTriggerStatePastDue   DunningStartedWebhookEventDataTriggerState = "past_due"
)

func (r DunningStartedWebhookEventDataTriggerState) IsKnown() bool {
	switch r {
	case DunningStartedWebhookEventDataTriggerStateOnHold, DunningStartedWebhookEventDataTriggerStateCancelled, DunningStartedWebhookEventDataTriggerStatePastDue:
		return true
	}
	return false
}

// The event type
type DunningStartedWebhookEventType string

const (
	DunningStartedWebhookEventTypeDunningStarted DunningStartedWebhookEventType = "dunning.started"
)

func (r DunningStartedWebhookEventType) IsKnown() bool {
	switch r {
	case DunningStartedWebhookEventTypeDunningStarted:
		return true
	}
	return false
}

type EntitlementGrantCreatedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Detailed view of a single entitlement grant: who it's for, its lifecycle state,
	// and any integration-specific delivery payload.
	Data EntitlementGrant `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type EntitlementGrantCreatedWebhookEventType `json:"type" api:"required"`
	JSON entitlementGrantCreatedWebhookEventJSON `json:"-"`
}

// entitlementGrantCreatedWebhookEventJSON contains the JSON metadata for the
// struct [EntitlementGrantCreatedWebhookEvent]
type entitlementGrantCreatedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EntitlementGrantCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r entitlementGrantCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r EntitlementGrantCreatedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r EntitlementGrantCreatedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type EntitlementGrantCreatedWebhookEventType string

const (
	EntitlementGrantCreatedWebhookEventTypeEntitlementGrantCreated EntitlementGrantCreatedWebhookEventType = "entitlement_grant.created"
)

func (r EntitlementGrantCreatedWebhookEventType) IsKnown() bool {
	switch r {
	case EntitlementGrantCreatedWebhookEventTypeEntitlementGrantCreated:
		return true
	}
	return false
}

type EntitlementGrantDeliveredWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Detailed view of a single entitlement grant: who it's for, its lifecycle state,
	// and any integration-specific delivery payload.
	Data EntitlementGrant `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type EntitlementGrantDeliveredWebhookEventType `json:"type" api:"required"`
	JSON entitlementGrantDeliveredWebhookEventJSON `json:"-"`
}

// entitlementGrantDeliveredWebhookEventJSON contains the JSON metadata for the
// struct [EntitlementGrantDeliveredWebhookEvent]
type entitlementGrantDeliveredWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EntitlementGrantDeliveredWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r entitlementGrantDeliveredWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r EntitlementGrantDeliveredWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r EntitlementGrantDeliveredWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type EntitlementGrantDeliveredWebhookEventType string

const (
	EntitlementGrantDeliveredWebhookEventTypeEntitlementGrantDelivered EntitlementGrantDeliveredWebhookEventType = "entitlement_grant.delivered"
)

func (r EntitlementGrantDeliveredWebhookEventType) IsKnown() bool {
	switch r {
	case EntitlementGrantDeliveredWebhookEventTypeEntitlementGrantDelivered:
		return true
	}
	return false
}

type EntitlementGrantFailedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Detailed view of a single entitlement grant: who it's for, its lifecycle state,
	// and any integration-specific delivery payload.
	Data EntitlementGrant `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type EntitlementGrantFailedWebhookEventType `json:"type" api:"required"`
	JSON entitlementGrantFailedWebhookEventJSON `json:"-"`
}

// entitlementGrantFailedWebhookEventJSON contains the JSON metadata for the struct
// [EntitlementGrantFailedWebhookEvent]
type entitlementGrantFailedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EntitlementGrantFailedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r entitlementGrantFailedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r EntitlementGrantFailedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r EntitlementGrantFailedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type EntitlementGrantFailedWebhookEventType string

const (
	EntitlementGrantFailedWebhookEventTypeEntitlementGrantFailed EntitlementGrantFailedWebhookEventType = "entitlement_grant.failed"
)

func (r EntitlementGrantFailedWebhookEventType) IsKnown() bool {
	switch r {
	case EntitlementGrantFailedWebhookEventTypeEntitlementGrantFailed:
		return true
	}
	return false
}

type EntitlementGrantRevokedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Detailed view of a single entitlement grant: who it's for, its lifecycle state,
	// and any integration-specific delivery payload.
	Data EntitlementGrant `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type EntitlementGrantRevokedWebhookEventType `json:"type" api:"required"`
	JSON entitlementGrantRevokedWebhookEventJSON `json:"-"`
}

// entitlementGrantRevokedWebhookEventJSON contains the JSON metadata for the
// struct [EntitlementGrantRevokedWebhookEvent]
type entitlementGrantRevokedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EntitlementGrantRevokedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r entitlementGrantRevokedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r EntitlementGrantRevokedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r EntitlementGrantRevokedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type EntitlementGrantRevokedWebhookEventType string

const (
	EntitlementGrantRevokedWebhookEventTypeEntitlementGrantRevoked EntitlementGrantRevokedWebhookEventType = "entitlement_grant.revoked"
)

func (r EntitlementGrantRevokedWebhookEventType) IsKnown() bool {
	switch r {
	case EntitlementGrantRevokedWebhookEventTypeEntitlementGrantRevoked:
		return true
	}
	return false
}

type InvoiceFinalizedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// An invoice-led invoice. Every read and every `invoice.*` webhook uses this
	// schema.
	Data Invoice `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type InvoiceFinalizedWebhookEventType `json:"type" api:"required"`
	JSON invoiceFinalizedWebhookEventJSON `json:"-"`
}

// invoiceFinalizedWebhookEventJSON contains the JSON metadata for the struct
// [InvoiceFinalizedWebhookEvent]
type invoiceFinalizedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *InvoiceFinalizedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceFinalizedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r InvoiceFinalizedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r InvoiceFinalizedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type InvoiceFinalizedWebhookEventType string

const (
	InvoiceFinalizedWebhookEventTypeInvoiceFinalized InvoiceFinalizedWebhookEventType = "invoice.finalized"
)

func (r InvoiceFinalizedWebhookEventType) IsKnown() bool {
	switch r {
	case InvoiceFinalizedWebhookEventTypeInvoiceFinalized:
		return true
	}
	return false
}

type InvoiceMarkedUncollectableWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// An invoice-led invoice. Every read and every `invoice.*` webhook uses this
	// schema.
	Data Invoice `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type InvoiceMarkedUncollectableWebhookEventType `json:"type" api:"required"`
	JSON invoiceMarkedUncollectableWebhookEventJSON `json:"-"`
}

// invoiceMarkedUncollectableWebhookEventJSON contains the JSON metadata for the
// struct [InvoiceMarkedUncollectableWebhookEvent]
type invoiceMarkedUncollectableWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *InvoiceMarkedUncollectableWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceMarkedUncollectableWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r InvoiceMarkedUncollectableWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r InvoiceMarkedUncollectableWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type InvoiceMarkedUncollectableWebhookEventType string

const (
	InvoiceMarkedUncollectableWebhookEventTypeInvoiceMarkedUncollectable InvoiceMarkedUncollectableWebhookEventType = "invoice.marked_uncollectable"
)

func (r InvoiceMarkedUncollectableWebhookEventType) IsKnown() bool {
	switch r {
	case InvoiceMarkedUncollectableWebhookEventTypeInvoiceMarkedUncollectable:
		return true
	}
	return false
}

type InvoicePaidWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// An invoice-led invoice. Every read and every `invoice.*` webhook uses this
	// schema.
	Data Invoice `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type InvoicePaidWebhookEventType `json:"type" api:"required"`
	JSON invoicePaidWebhookEventJSON `json:"-"`
}

// invoicePaidWebhookEventJSON contains the JSON metadata for the struct
// [InvoicePaidWebhookEvent]
type invoicePaidWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *InvoicePaidWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoicePaidWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r InvoicePaidWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r InvoicePaidWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type InvoicePaidWebhookEventType string

const (
	InvoicePaidWebhookEventTypeInvoicePaid InvoicePaidWebhookEventType = "invoice.paid"
)

func (r InvoicePaidWebhookEventType) IsKnown() bool {
	switch r {
	case InvoicePaidWebhookEventTypeInvoicePaid:
		return true
	}
	return false
}

type InvoicePastDueWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// An invoice-led invoice. Every read and every `invoice.*` webhook uses this
	// schema.
	Data Invoice `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type InvoicePastDueWebhookEventType `json:"type" api:"required"`
	JSON invoicePastDueWebhookEventJSON `json:"-"`
}

// invoicePastDueWebhookEventJSON contains the JSON metadata for the struct
// [InvoicePastDueWebhookEvent]
type invoicePastDueWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *InvoicePastDueWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoicePastDueWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r InvoicePastDueWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r InvoicePastDueWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type InvoicePastDueWebhookEventType string

const (
	InvoicePastDueWebhookEventTypeInvoicePastDue InvoicePastDueWebhookEventType = "invoice.past_due"
)

func (r InvoicePastDueWebhookEventType) IsKnown() bool {
	switch r {
	case InvoicePastDueWebhookEventTypeInvoicePastDue:
		return true
	}
	return false
}

type InvoicePaymentFailedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// An invoice-led invoice. Every read and every `invoice.*` webhook uses this
	// schema.
	Data Invoice `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type InvoicePaymentFailedWebhookEventType `json:"type" api:"required"`
	JSON invoicePaymentFailedWebhookEventJSON `json:"-"`
}

// invoicePaymentFailedWebhookEventJSON contains the JSON metadata for the struct
// [InvoicePaymentFailedWebhookEvent]
type invoicePaymentFailedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *InvoicePaymentFailedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoicePaymentFailedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r InvoicePaymentFailedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r InvoicePaymentFailedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type InvoicePaymentFailedWebhookEventType string

const (
	InvoicePaymentFailedWebhookEventTypeInvoicePaymentFailed InvoicePaymentFailedWebhookEventType = "invoice.payment_failed"
)

func (r InvoicePaymentFailedWebhookEventType) IsKnown() bool {
	switch r {
	case InvoicePaymentFailedWebhookEventTypeInvoicePaymentFailed:
		return true
	}
	return false
}

type InvoiceReopenedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// An invoice-led invoice. Every read and every `invoice.*` webhook uses this
	// schema.
	Data Invoice `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type InvoiceReopenedWebhookEventType `json:"type" api:"required"`
	JSON invoiceReopenedWebhookEventJSON `json:"-"`
}

// invoiceReopenedWebhookEventJSON contains the JSON metadata for the struct
// [InvoiceReopenedWebhookEvent]
type invoiceReopenedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *InvoiceReopenedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceReopenedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r InvoiceReopenedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r InvoiceReopenedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type InvoiceReopenedWebhookEventType string

const (
	InvoiceReopenedWebhookEventTypeInvoiceReopened InvoiceReopenedWebhookEventType = "invoice.reopened"
)

func (r InvoiceReopenedWebhookEventType) IsKnown() bool {
	switch r {
	case InvoiceReopenedWebhookEventTypeInvoiceReopened:
		return true
	}
	return false
}

type InvoiceSentWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// An invoice-led invoice. Every read and every `invoice.*` webhook uses this
	// schema.
	Data Invoice `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type InvoiceSentWebhookEventType `json:"type" api:"required"`
	JSON invoiceSentWebhookEventJSON `json:"-"`
}

// invoiceSentWebhookEventJSON contains the JSON metadata for the struct
// [InvoiceSentWebhookEvent]
type invoiceSentWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *InvoiceSentWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceSentWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r InvoiceSentWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r InvoiceSentWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type InvoiceSentWebhookEventType string

const (
	InvoiceSentWebhookEventTypeInvoiceSent InvoiceSentWebhookEventType = "invoice.sent"
)

func (r InvoiceSentWebhookEventType) IsKnown() bool {
	switch r {
	case InvoiceSentWebhookEventTypeInvoiceSent:
		return true
	}
	return false
}

type InvoiceVoidedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// An invoice-led invoice. Every read and every `invoice.*` webhook uses this
	// schema.
	Data Invoice `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type InvoiceVoidedWebhookEventType `json:"type" api:"required"`
	JSON invoiceVoidedWebhookEventJSON `json:"-"`
}

// invoiceVoidedWebhookEventJSON contains the JSON metadata for the struct
// [InvoiceVoidedWebhookEvent]
type invoiceVoidedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *InvoiceVoidedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceVoidedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r InvoiceVoidedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r InvoiceVoidedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type InvoiceVoidedWebhookEventType string

const (
	InvoiceVoidedWebhookEventTypeInvoiceVoided InvoiceVoidedWebhookEventType = "invoice.voided"
)

func (r InvoiceVoidedWebhookEventType) IsKnown() bool {
	switch r {
	case InvoiceVoidedWebhookEventTypeInvoiceVoided:
		return true
	}
	return false
}

type LicenseKeyCreatedWebhookEvent struct {
	// The business identifier
	BusinessID string     `json:"business_id" api:"required"`
	Data       LicenseKey `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type LicenseKeyCreatedWebhookEventType `json:"type" api:"required"`
	JSON licenseKeyCreatedWebhookEventJSON `json:"-"`
}

// licenseKeyCreatedWebhookEventJSON contains the JSON metadata for the struct
// [LicenseKeyCreatedWebhookEvent]
type licenseKeyCreatedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *LicenseKeyCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r licenseKeyCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r LicenseKeyCreatedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r LicenseKeyCreatedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type LicenseKeyCreatedWebhookEventType string

const (
	LicenseKeyCreatedWebhookEventTypeLicenseKeyCreated LicenseKeyCreatedWebhookEventType = "license_key.created"
)

func (r LicenseKeyCreatedWebhookEventType) IsKnown() bool {
	switch r {
	case LicenseKeyCreatedWebhookEventTypeLicenseKeyCreated:
		return true
	}
	return false
}

type PaymentCancelledWebhookEvent struct {
	// The business identifier
	BusinessID string  `json:"business_id" api:"required"`
	Data       Payment `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type PaymentCancelledWebhookEventType `json:"type" api:"required"`
	JSON paymentCancelledWebhookEventJSON `json:"-"`
}

// paymentCancelledWebhookEventJSON contains the JSON metadata for the struct
// [PaymentCancelledWebhookEvent]
type paymentCancelledWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PaymentCancelledWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentCancelledWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r PaymentCancelledWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r PaymentCancelledWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type PaymentCancelledWebhookEventType string

const (
	PaymentCancelledWebhookEventTypePaymentCancelled PaymentCancelledWebhookEventType = "payment.cancelled"
)

func (r PaymentCancelledWebhookEventType) IsKnown() bool {
	switch r {
	case PaymentCancelledWebhookEventTypePaymentCancelled:
		return true
	}
	return false
}

type PaymentFailedWebhookEvent struct {
	// The business identifier
	BusinessID string  `json:"business_id" api:"required"`
	Data       Payment `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type PaymentFailedWebhookEventType `json:"type" api:"required"`
	JSON paymentFailedWebhookEventJSON `json:"-"`
}

// paymentFailedWebhookEventJSON contains the JSON metadata for the struct
// [PaymentFailedWebhookEvent]
type paymentFailedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PaymentFailedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentFailedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r PaymentFailedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r PaymentFailedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type PaymentFailedWebhookEventType string

const (
	PaymentFailedWebhookEventTypePaymentFailed PaymentFailedWebhookEventType = "payment.failed"
)

func (r PaymentFailedWebhookEventType) IsKnown() bool {
	switch r {
	case PaymentFailedWebhookEventTypePaymentFailed:
		return true
	}
	return false
}

type PaymentProcessingWebhookEvent struct {
	// The business identifier
	BusinessID string  `json:"business_id" api:"required"`
	Data       Payment `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type PaymentProcessingWebhookEventType `json:"type" api:"required"`
	JSON paymentProcessingWebhookEventJSON `json:"-"`
}

// paymentProcessingWebhookEventJSON contains the JSON metadata for the struct
// [PaymentProcessingWebhookEvent]
type paymentProcessingWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PaymentProcessingWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentProcessingWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r PaymentProcessingWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r PaymentProcessingWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type PaymentProcessingWebhookEventType string

const (
	PaymentProcessingWebhookEventTypePaymentProcessing PaymentProcessingWebhookEventType = "payment.processing"
)

func (r PaymentProcessingWebhookEventType) IsKnown() bool {
	switch r {
	case PaymentProcessingWebhookEventTypePaymentProcessing:
		return true
	}
	return false
}

type PaymentSucceededWebhookEvent struct {
	// The business identifier
	BusinessID string  `json:"business_id" api:"required"`
	Data       Payment `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type PaymentSucceededWebhookEventType `json:"type" api:"required"`
	JSON paymentSucceededWebhookEventJSON `json:"-"`
}

// paymentSucceededWebhookEventJSON contains the JSON metadata for the struct
// [PaymentSucceededWebhookEvent]
type paymentSucceededWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PaymentSucceededWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentSucceededWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r PaymentSucceededWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r PaymentSucceededWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type PaymentSucceededWebhookEventType string

const (
	PaymentSucceededWebhookEventTypePaymentSucceeded PaymentSucceededWebhookEventType = "payment.succeeded"
)

func (r PaymentSucceededWebhookEventType) IsKnown() bool {
	switch r {
	case PaymentSucceededWebhookEventTypePaymentSucceeded:
		return true
	}
	return false
}

type PayoutCreatedWebhookEvent struct {
	// The business identifier
	BusinessID string                        `json:"business_id" api:"required"`
	Data       PayoutCreatedWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type PayoutCreatedWebhookEventType `json:"type" api:"required"`
	JSON payoutCreatedWebhookEventJSON `json:"-"`
}

// payoutCreatedWebhookEventJSON contains the JSON metadata for the struct
// [PayoutCreatedWebhookEvent]
type payoutCreatedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PayoutCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r payoutCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r PayoutCreatedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r PayoutCreatedWebhookEvent) implementsUnwrapWebhookEvent() {}

type PayoutCreatedWebhookEventData struct {
	// The total amount of the payout.
	Amount int64 `json:"amount" api:"required"`
	// The unique identifier of the business associated with the payout.
	BusinessID string `json:"business_id" api:"required"`
	// The total value of chargebacks associated with the payout.
	//
	// Deprecated: Use the v3 payout breakup endpoints instead. Will be removed in a
	// future release.
	Chargebacks int64 `json:"chargebacks" api:"required"`
	// The timestamp when the payout was created, in UTC.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The currency of the payout, represented as an ISO 4217 currency code.
	Currency Currency `json:"currency" api:"required"`
	// The fee charged for processing the payout.
	Fee int64 `json:"fee" api:"required"`
	// The payment method used for the payout (e.g., bank transfer, card, etc.).
	PaymentMethod string `json:"payment_method" api:"required"`
	// The unique identifier of the payout.
	PayoutID string `json:"payout_id" api:"required"`
	// The total value of refunds associated with the payout.
	//
	// Deprecated: Use the v3 payout breakup endpoints instead. Will be removed in a
	// future release.
	Refunds int64 `json:"refunds" api:"required"`
	// The current status of the payout.
	Status PayoutCreatedWebhookEventDataStatus `json:"status" api:"required"`
	// The tax applied to the payout.
	//
	// Deprecated: Use the v3 payout breakup endpoints instead. Will be removed in a
	// future release.
	Tax int64 `json:"tax" api:"required"`
	// The timestamp when the payout was last updated, in UTC.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The name of the payout recipient or purpose.
	Name string `json:"name" api:"nullable"`
	// The URL of the document associated with the payout.
	PayoutDocumentURL string `json:"payout_document_url" api:"nullable"`
	// Any additional remarks or notes associated with the payout.
	Remarks string                            `json:"remarks" api:"nullable"`
	JSON    payoutCreatedWebhookEventDataJSON `json:"-"`
}

// payoutCreatedWebhookEventDataJSON contains the JSON metadata for the struct
// [PayoutCreatedWebhookEventData]
type payoutCreatedWebhookEventDataJSON struct {
	Amount            apijson.Field
	BusinessID        apijson.Field
	Chargebacks       apijson.Field
	CreatedAt         apijson.Field
	Currency          apijson.Field
	Fee               apijson.Field
	PaymentMethod     apijson.Field
	PayoutID          apijson.Field
	Refunds           apijson.Field
	Status            apijson.Field
	Tax               apijson.Field
	UpdatedAt         apijson.Field
	Name              apijson.Field
	PayoutDocumentURL apijson.Field
	Remarks           apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *PayoutCreatedWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r payoutCreatedWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The current status of the payout.
type PayoutCreatedWebhookEventDataStatus string

const (
	PayoutCreatedWebhookEventDataStatusNotInitiated PayoutCreatedWebhookEventDataStatus = "not_initiated"
	PayoutCreatedWebhookEventDataStatusInProgress   PayoutCreatedWebhookEventDataStatus = "in_progress"
	PayoutCreatedWebhookEventDataStatusOnHold       PayoutCreatedWebhookEventDataStatus = "on_hold"
	PayoutCreatedWebhookEventDataStatusFailed       PayoutCreatedWebhookEventDataStatus = "failed"
	PayoutCreatedWebhookEventDataStatusSuccess      PayoutCreatedWebhookEventDataStatus = "success"
)

func (r PayoutCreatedWebhookEventDataStatus) IsKnown() bool {
	switch r {
	case PayoutCreatedWebhookEventDataStatusNotInitiated, PayoutCreatedWebhookEventDataStatusInProgress, PayoutCreatedWebhookEventDataStatusOnHold, PayoutCreatedWebhookEventDataStatusFailed, PayoutCreatedWebhookEventDataStatusSuccess:
		return true
	}
	return false
}

// The event type
type PayoutCreatedWebhookEventType string

const (
	PayoutCreatedWebhookEventTypePayoutCreated PayoutCreatedWebhookEventType = "payout.created"
)

func (r PayoutCreatedWebhookEventType) IsKnown() bool {
	switch r {
	case PayoutCreatedWebhookEventTypePayoutCreated:
		return true
	}
	return false
}

type PayoutFailedWebhookEvent struct {
	// The business identifier
	BusinessID string                       `json:"business_id" api:"required"`
	Data       PayoutFailedWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type PayoutFailedWebhookEventType `json:"type" api:"required"`
	JSON payoutFailedWebhookEventJSON `json:"-"`
}

// payoutFailedWebhookEventJSON contains the JSON metadata for the struct
// [PayoutFailedWebhookEvent]
type payoutFailedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PayoutFailedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r payoutFailedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r PayoutFailedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r PayoutFailedWebhookEvent) implementsUnwrapWebhookEvent() {}

type PayoutFailedWebhookEventData struct {
	// The total amount of the payout.
	Amount int64 `json:"amount" api:"required"`
	// The unique identifier of the business associated with the payout.
	BusinessID string `json:"business_id" api:"required"`
	// The total value of chargebacks associated with the payout.
	//
	// Deprecated: Use the v3 payout breakup endpoints instead. Will be removed in a
	// future release.
	Chargebacks int64 `json:"chargebacks" api:"required"`
	// The timestamp when the payout was created, in UTC.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The currency of the payout, represented as an ISO 4217 currency code.
	Currency Currency `json:"currency" api:"required"`
	// The fee charged for processing the payout.
	Fee int64 `json:"fee" api:"required"`
	// The payment method used for the payout (e.g., bank transfer, card, etc.).
	PaymentMethod string `json:"payment_method" api:"required"`
	// The unique identifier of the payout.
	PayoutID string `json:"payout_id" api:"required"`
	// The total value of refunds associated with the payout.
	//
	// Deprecated: Use the v3 payout breakup endpoints instead. Will be removed in a
	// future release.
	Refunds int64 `json:"refunds" api:"required"`
	// The current status of the payout.
	Status PayoutFailedWebhookEventDataStatus `json:"status" api:"required"`
	// The tax applied to the payout.
	//
	// Deprecated: Use the v3 payout breakup endpoints instead. Will be removed in a
	// future release.
	Tax int64 `json:"tax" api:"required"`
	// The timestamp when the payout was last updated, in UTC.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The name of the payout recipient or purpose.
	Name string `json:"name" api:"nullable"`
	// The URL of the document associated with the payout.
	PayoutDocumentURL string `json:"payout_document_url" api:"nullable"`
	// Any additional remarks or notes associated with the payout.
	Remarks string                           `json:"remarks" api:"nullable"`
	JSON    payoutFailedWebhookEventDataJSON `json:"-"`
}

// payoutFailedWebhookEventDataJSON contains the JSON metadata for the struct
// [PayoutFailedWebhookEventData]
type payoutFailedWebhookEventDataJSON struct {
	Amount            apijson.Field
	BusinessID        apijson.Field
	Chargebacks       apijson.Field
	CreatedAt         apijson.Field
	Currency          apijson.Field
	Fee               apijson.Field
	PaymentMethod     apijson.Field
	PayoutID          apijson.Field
	Refunds           apijson.Field
	Status            apijson.Field
	Tax               apijson.Field
	UpdatedAt         apijson.Field
	Name              apijson.Field
	PayoutDocumentURL apijson.Field
	Remarks           apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *PayoutFailedWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r payoutFailedWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The current status of the payout.
type PayoutFailedWebhookEventDataStatus string

const (
	PayoutFailedWebhookEventDataStatusNotInitiated PayoutFailedWebhookEventDataStatus = "not_initiated"
	PayoutFailedWebhookEventDataStatusInProgress   PayoutFailedWebhookEventDataStatus = "in_progress"
	PayoutFailedWebhookEventDataStatusOnHold       PayoutFailedWebhookEventDataStatus = "on_hold"
	PayoutFailedWebhookEventDataStatusFailed       PayoutFailedWebhookEventDataStatus = "failed"
	PayoutFailedWebhookEventDataStatusSuccess      PayoutFailedWebhookEventDataStatus = "success"
)

func (r PayoutFailedWebhookEventDataStatus) IsKnown() bool {
	switch r {
	case PayoutFailedWebhookEventDataStatusNotInitiated, PayoutFailedWebhookEventDataStatusInProgress, PayoutFailedWebhookEventDataStatusOnHold, PayoutFailedWebhookEventDataStatusFailed, PayoutFailedWebhookEventDataStatusSuccess:
		return true
	}
	return false
}

// The event type
type PayoutFailedWebhookEventType string

const (
	PayoutFailedWebhookEventTypePayoutFailed PayoutFailedWebhookEventType = "payout.failed"
)

func (r PayoutFailedWebhookEventType) IsKnown() bool {
	switch r {
	case PayoutFailedWebhookEventTypePayoutFailed:
		return true
	}
	return false
}

type PayoutInProgressWebhookEvent struct {
	// The business identifier
	BusinessID string                           `json:"business_id" api:"required"`
	Data       PayoutInProgressWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type PayoutInProgressWebhookEventType `json:"type" api:"required"`
	JSON payoutInProgressWebhookEventJSON `json:"-"`
}

// payoutInProgressWebhookEventJSON contains the JSON metadata for the struct
// [PayoutInProgressWebhookEvent]
type payoutInProgressWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PayoutInProgressWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r payoutInProgressWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r PayoutInProgressWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r PayoutInProgressWebhookEvent) implementsUnwrapWebhookEvent() {}

type PayoutInProgressWebhookEventData struct {
	// The total amount of the payout.
	Amount int64 `json:"amount" api:"required"`
	// The unique identifier of the business associated with the payout.
	BusinessID string `json:"business_id" api:"required"`
	// The total value of chargebacks associated with the payout.
	//
	// Deprecated: Use the v3 payout breakup endpoints instead. Will be removed in a
	// future release.
	Chargebacks int64 `json:"chargebacks" api:"required"`
	// The timestamp when the payout was created, in UTC.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The currency of the payout, represented as an ISO 4217 currency code.
	Currency Currency `json:"currency" api:"required"`
	// The fee charged for processing the payout.
	Fee int64 `json:"fee" api:"required"`
	// The payment method used for the payout (e.g., bank transfer, card, etc.).
	PaymentMethod string `json:"payment_method" api:"required"`
	// The unique identifier of the payout.
	PayoutID string `json:"payout_id" api:"required"`
	// The total value of refunds associated with the payout.
	//
	// Deprecated: Use the v3 payout breakup endpoints instead. Will be removed in a
	// future release.
	Refunds int64 `json:"refunds" api:"required"`
	// The current status of the payout.
	Status PayoutInProgressWebhookEventDataStatus `json:"status" api:"required"`
	// The tax applied to the payout.
	//
	// Deprecated: Use the v3 payout breakup endpoints instead. Will be removed in a
	// future release.
	Tax int64 `json:"tax" api:"required"`
	// The timestamp when the payout was last updated, in UTC.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The name of the payout recipient or purpose.
	Name string `json:"name" api:"nullable"`
	// The URL of the document associated with the payout.
	PayoutDocumentURL string `json:"payout_document_url" api:"nullable"`
	// Any additional remarks or notes associated with the payout.
	Remarks string                               `json:"remarks" api:"nullable"`
	JSON    payoutInProgressWebhookEventDataJSON `json:"-"`
}

// payoutInProgressWebhookEventDataJSON contains the JSON metadata for the struct
// [PayoutInProgressWebhookEventData]
type payoutInProgressWebhookEventDataJSON struct {
	Amount            apijson.Field
	BusinessID        apijson.Field
	Chargebacks       apijson.Field
	CreatedAt         apijson.Field
	Currency          apijson.Field
	Fee               apijson.Field
	PaymentMethod     apijson.Field
	PayoutID          apijson.Field
	Refunds           apijson.Field
	Status            apijson.Field
	Tax               apijson.Field
	UpdatedAt         apijson.Field
	Name              apijson.Field
	PayoutDocumentURL apijson.Field
	Remarks           apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *PayoutInProgressWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r payoutInProgressWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The current status of the payout.
type PayoutInProgressWebhookEventDataStatus string

const (
	PayoutInProgressWebhookEventDataStatusNotInitiated PayoutInProgressWebhookEventDataStatus = "not_initiated"
	PayoutInProgressWebhookEventDataStatusInProgress   PayoutInProgressWebhookEventDataStatus = "in_progress"
	PayoutInProgressWebhookEventDataStatusOnHold       PayoutInProgressWebhookEventDataStatus = "on_hold"
	PayoutInProgressWebhookEventDataStatusFailed       PayoutInProgressWebhookEventDataStatus = "failed"
	PayoutInProgressWebhookEventDataStatusSuccess      PayoutInProgressWebhookEventDataStatus = "success"
)

func (r PayoutInProgressWebhookEventDataStatus) IsKnown() bool {
	switch r {
	case PayoutInProgressWebhookEventDataStatusNotInitiated, PayoutInProgressWebhookEventDataStatusInProgress, PayoutInProgressWebhookEventDataStatusOnHold, PayoutInProgressWebhookEventDataStatusFailed, PayoutInProgressWebhookEventDataStatusSuccess:
		return true
	}
	return false
}

// The event type
type PayoutInProgressWebhookEventType string

const (
	PayoutInProgressWebhookEventTypePayoutInProgress PayoutInProgressWebhookEventType = "payout.in_progress"
)

func (r PayoutInProgressWebhookEventType) IsKnown() bool {
	switch r {
	case PayoutInProgressWebhookEventTypePayoutInProgress:
		return true
	}
	return false
}

type PayoutOnHoldWebhookEvent struct {
	// The business identifier
	BusinessID string                       `json:"business_id" api:"required"`
	Data       PayoutOnHoldWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type PayoutOnHoldWebhookEventType `json:"type" api:"required"`
	JSON payoutOnHoldWebhookEventJSON `json:"-"`
}

// payoutOnHoldWebhookEventJSON contains the JSON metadata for the struct
// [PayoutOnHoldWebhookEvent]
type payoutOnHoldWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PayoutOnHoldWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r payoutOnHoldWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r PayoutOnHoldWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r PayoutOnHoldWebhookEvent) implementsUnwrapWebhookEvent() {}

type PayoutOnHoldWebhookEventData struct {
	// The total amount of the payout.
	Amount int64 `json:"amount" api:"required"`
	// The unique identifier of the business associated with the payout.
	BusinessID string `json:"business_id" api:"required"`
	// The total value of chargebacks associated with the payout.
	//
	// Deprecated: Use the v3 payout breakup endpoints instead. Will be removed in a
	// future release.
	Chargebacks int64 `json:"chargebacks" api:"required"`
	// The timestamp when the payout was created, in UTC.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The currency of the payout, represented as an ISO 4217 currency code.
	Currency Currency `json:"currency" api:"required"`
	// The fee charged for processing the payout.
	Fee int64 `json:"fee" api:"required"`
	// The payment method used for the payout (e.g., bank transfer, card, etc.).
	PaymentMethod string `json:"payment_method" api:"required"`
	// The unique identifier of the payout.
	PayoutID string `json:"payout_id" api:"required"`
	// The total value of refunds associated with the payout.
	//
	// Deprecated: Use the v3 payout breakup endpoints instead. Will be removed in a
	// future release.
	Refunds int64 `json:"refunds" api:"required"`
	// The current status of the payout.
	Status PayoutOnHoldWebhookEventDataStatus `json:"status" api:"required"`
	// The tax applied to the payout.
	//
	// Deprecated: Use the v3 payout breakup endpoints instead. Will be removed in a
	// future release.
	Tax int64 `json:"tax" api:"required"`
	// The timestamp when the payout was last updated, in UTC.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The name of the payout recipient or purpose.
	Name string `json:"name" api:"nullable"`
	// The URL of the document associated with the payout.
	PayoutDocumentURL string `json:"payout_document_url" api:"nullable"`
	// Any additional remarks or notes associated with the payout.
	Remarks string                           `json:"remarks" api:"nullable"`
	JSON    payoutOnHoldWebhookEventDataJSON `json:"-"`
}

// payoutOnHoldWebhookEventDataJSON contains the JSON metadata for the struct
// [PayoutOnHoldWebhookEventData]
type payoutOnHoldWebhookEventDataJSON struct {
	Amount            apijson.Field
	BusinessID        apijson.Field
	Chargebacks       apijson.Field
	CreatedAt         apijson.Field
	Currency          apijson.Field
	Fee               apijson.Field
	PaymentMethod     apijson.Field
	PayoutID          apijson.Field
	Refunds           apijson.Field
	Status            apijson.Field
	Tax               apijson.Field
	UpdatedAt         apijson.Field
	Name              apijson.Field
	PayoutDocumentURL apijson.Field
	Remarks           apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *PayoutOnHoldWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r payoutOnHoldWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The current status of the payout.
type PayoutOnHoldWebhookEventDataStatus string

const (
	PayoutOnHoldWebhookEventDataStatusNotInitiated PayoutOnHoldWebhookEventDataStatus = "not_initiated"
	PayoutOnHoldWebhookEventDataStatusInProgress   PayoutOnHoldWebhookEventDataStatus = "in_progress"
	PayoutOnHoldWebhookEventDataStatusOnHold       PayoutOnHoldWebhookEventDataStatus = "on_hold"
	PayoutOnHoldWebhookEventDataStatusFailed       PayoutOnHoldWebhookEventDataStatus = "failed"
	PayoutOnHoldWebhookEventDataStatusSuccess      PayoutOnHoldWebhookEventDataStatus = "success"
)

func (r PayoutOnHoldWebhookEventDataStatus) IsKnown() bool {
	switch r {
	case PayoutOnHoldWebhookEventDataStatusNotInitiated, PayoutOnHoldWebhookEventDataStatusInProgress, PayoutOnHoldWebhookEventDataStatusOnHold, PayoutOnHoldWebhookEventDataStatusFailed, PayoutOnHoldWebhookEventDataStatusSuccess:
		return true
	}
	return false
}

// The event type
type PayoutOnHoldWebhookEventType string

const (
	PayoutOnHoldWebhookEventTypePayoutOnHold PayoutOnHoldWebhookEventType = "payout.on_hold"
)

func (r PayoutOnHoldWebhookEventType) IsKnown() bool {
	switch r {
	case PayoutOnHoldWebhookEventTypePayoutOnHold:
		return true
	}
	return false
}

type PayoutSuccessWebhookEvent struct {
	// The business identifier
	BusinessID string                        `json:"business_id" api:"required"`
	Data       PayoutSuccessWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type PayoutSuccessWebhookEventType `json:"type" api:"required"`
	JSON payoutSuccessWebhookEventJSON `json:"-"`
}

// payoutSuccessWebhookEventJSON contains the JSON metadata for the struct
// [PayoutSuccessWebhookEvent]
type payoutSuccessWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PayoutSuccessWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r payoutSuccessWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r PayoutSuccessWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r PayoutSuccessWebhookEvent) implementsUnwrapWebhookEvent() {}

type PayoutSuccessWebhookEventData struct {
	// The total amount of the payout.
	Amount int64 `json:"amount" api:"required"`
	// The unique identifier of the business associated with the payout.
	BusinessID string `json:"business_id" api:"required"`
	// The total value of chargebacks associated with the payout.
	//
	// Deprecated: Use the v3 payout breakup endpoints instead. Will be removed in a
	// future release.
	Chargebacks int64 `json:"chargebacks" api:"required"`
	// The timestamp when the payout was created, in UTC.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The currency of the payout, represented as an ISO 4217 currency code.
	Currency Currency `json:"currency" api:"required"`
	// The fee charged for processing the payout.
	Fee int64 `json:"fee" api:"required"`
	// The payment method used for the payout (e.g., bank transfer, card, etc.).
	PaymentMethod string `json:"payment_method" api:"required"`
	// The unique identifier of the payout.
	PayoutID string `json:"payout_id" api:"required"`
	// The total value of refunds associated with the payout.
	//
	// Deprecated: Use the v3 payout breakup endpoints instead. Will be removed in a
	// future release.
	Refunds int64 `json:"refunds" api:"required"`
	// The current status of the payout.
	Status PayoutSuccessWebhookEventDataStatus `json:"status" api:"required"`
	// The tax applied to the payout.
	//
	// Deprecated: Use the v3 payout breakup endpoints instead. Will be removed in a
	// future release.
	Tax int64 `json:"tax" api:"required"`
	// The timestamp when the payout was last updated, in UTC.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The name of the payout recipient or purpose.
	Name string `json:"name" api:"nullable"`
	// The URL of the document associated with the payout.
	PayoutDocumentURL string `json:"payout_document_url" api:"nullable"`
	// Any additional remarks or notes associated with the payout.
	Remarks string                            `json:"remarks" api:"nullable"`
	JSON    payoutSuccessWebhookEventDataJSON `json:"-"`
}

// payoutSuccessWebhookEventDataJSON contains the JSON metadata for the struct
// [PayoutSuccessWebhookEventData]
type payoutSuccessWebhookEventDataJSON struct {
	Amount            apijson.Field
	BusinessID        apijson.Field
	Chargebacks       apijson.Field
	CreatedAt         apijson.Field
	Currency          apijson.Field
	Fee               apijson.Field
	PaymentMethod     apijson.Field
	PayoutID          apijson.Field
	Refunds           apijson.Field
	Status            apijson.Field
	Tax               apijson.Field
	UpdatedAt         apijson.Field
	Name              apijson.Field
	PayoutDocumentURL apijson.Field
	Remarks           apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *PayoutSuccessWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r payoutSuccessWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The current status of the payout.
type PayoutSuccessWebhookEventDataStatus string

const (
	PayoutSuccessWebhookEventDataStatusNotInitiated PayoutSuccessWebhookEventDataStatus = "not_initiated"
	PayoutSuccessWebhookEventDataStatusInProgress   PayoutSuccessWebhookEventDataStatus = "in_progress"
	PayoutSuccessWebhookEventDataStatusOnHold       PayoutSuccessWebhookEventDataStatus = "on_hold"
	PayoutSuccessWebhookEventDataStatusFailed       PayoutSuccessWebhookEventDataStatus = "failed"
	PayoutSuccessWebhookEventDataStatusSuccess      PayoutSuccessWebhookEventDataStatus = "success"
)

func (r PayoutSuccessWebhookEventDataStatus) IsKnown() bool {
	switch r {
	case PayoutSuccessWebhookEventDataStatusNotInitiated, PayoutSuccessWebhookEventDataStatusInProgress, PayoutSuccessWebhookEventDataStatusOnHold, PayoutSuccessWebhookEventDataStatusFailed, PayoutSuccessWebhookEventDataStatusSuccess:
		return true
	}
	return false
}

// The event type
type PayoutSuccessWebhookEventType string

const (
	PayoutSuccessWebhookEventTypePayoutSuccess PayoutSuccessWebhookEventType = "payout.success"
)

func (r PayoutSuccessWebhookEventType) IsKnown() bool {
	switch r {
	case PayoutSuccessWebhookEventTypePayoutSuccess:
		return true
	}
	return false
}

type RefundFailedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	Data       Refund `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type RefundFailedWebhookEventType `json:"type" api:"required"`
	JSON refundFailedWebhookEventJSON `json:"-"`
}

// refundFailedWebhookEventJSON contains the JSON metadata for the struct
// [RefundFailedWebhookEvent]
type refundFailedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RefundFailedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r refundFailedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r RefundFailedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r RefundFailedWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type RefundFailedWebhookEventType string

const (
	RefundFailedWebhookEventTypeRefundFailed RefundFailedWebhookEventType = "refund.failed"
)

func (r RefundFailedWebhookEventType) IsKnown() bool {
	switch r {
	case RefundFailedWebhookEventTypeRefundFailed:
		return true
	}
	return false
}

type RefundSucceededWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	Data       Refund `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type RefundSucceededWebhookEventType `json:"type" api:"required"`
	JSON refundSucceededWebhookEventJSON `json:"-"`
}

// refundSucceededWebhookEventJSON contains the JSON metadata for the struct
// [RefundSucceededWebhookEvent]
type refundSucceededWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RefundSucceededWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r refundSucceededWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r RefundSucceededWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r RefundSucceededWebhookEvent) implementsUnwrapWebhookEvent() {}

// The event type
type RefundSucceededWebhookEventType string

const (
	RefundSucceededWebhookEventTypeRefundSucceeded RefundSucceededWebhookEventType = "refund.succeeded"
)

func (r RefundSucceededWebhookEventType) IsKnown() bool {
	switch r {
	case RefundSucceededWebhookEventTypeRefundSucceeded:
		return true
	}
	return false
}

type SubscriptionActiveWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Subscription payload sent on a webhook. It carries every field of
	// `SubscriptionResponse`, plus the grace-period deadline.
	Data SubscriptionActiveWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type SubscriptionActiveWebhookEventType `json:"type" api:"required"`
	JSON subscriptionActiveWebhookEventJSON `json:"-"`
}

// subscriptionActiveWebhookEventJSON contains the JSON metadata for the struct
// [SubscriptionActiveWebhookEvent]
type subscriptionActiveWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionActiveWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionActiveWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r SubscriptionActiveWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r SubscriptionActiveWebhookEvent) implementsUnwrapWebhookEvent() {}

// Subscription payload sent on a webhook. It carries every field of
// `SubscriptionResponse`, plus the grace-period deadline.
type SubscriptionActiveWebhookEventData struct {
	// Time when the grace period ends. The subscription moves to `on_hold` or to
	// `cancelled` at this time.
	//
	// Read in the same query as the rest of the payload, so it always comes from the
	// row snapshot that produced `status`. It is set whenever the subscription sits in
	// a window at that moment. A delayed event of another type therefore carries the
	// deadline too, next to a `past_due` status.
	PastDueEndsAt time.Time `json:"past_due_ends_at" api:"nullable" format:"date-time"`
	// Identifier of the payment that caused this event. It is set only for
	// `subscription.renewed`. It is null for all other subscription events.
	PaymentID string                                 `json:"payment_id" api:"nullable"`
	JSON      subscriptionActiveWebhookEventDataJSON `json:"-"`
	Subscription
}

// subscriptionActiveWebhookEventDataJSON contains the JSON metadata for the struct
// [SubscriptionActiveWebhookEventData]
type subscriptionActiveWebhookEventDataJSON struct {
	PastDueEndsAt apijson.Field
	PaymentID     apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *SubscriptionActiveWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionActiveWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The event type
type SubscriptionActiveWebhookEventType string

const (
	SubscriptionActiveWebhookEventTypeSubscriptionActive SubscriptionActiveWebhookEventType = "subscription.active"
)

func (r SubscriptionActiveWebhookEventType) IsKnown() bool {
	switch r {
	case SubscriptionActiveWebhookEventTypeSubscriptionActive:
		return true
	}
	return false
}

type SubscriptionCancelledWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Subscription payload sent on a webhook. It carries every field of
	// `SubscriptionResponse`, plus the grace-period deadline.
	Data SubscriptionCancelledWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type SubscriptionCancelledWebhookEventType `json:"type" api:"required"`
	JSON subscriptionCancelledWebhookEventJSON `json:"-"`
}

// subscriptionCancelledWebhookEventJSON contains the JSON metadata for the struct
// [SubscriptionCancelledWebhookEvent]
type subscriptionCancelledWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionCancelledWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionCancelledWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r SubscriptionCancelledWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r SubscriptionCancelledWebhookEvent) implementsUnwrapWebhookEvent() {}

// Subscription payload sent on a webhook. It carries every field of
// `SubscriptionResponse`, plus the grace-period deadline.
type SubscriptionCancelledWebhookEventData struct {
	// Time when the grace period ends. The subscription moves to `on_hold` or to
	// `cancelled` at this time.
	//
	// Read in the same query as the rest of the payload, so it always comes from the
	// row snapshot that produced `status`. It is set whenever the subscription sits in
	// a window at that moment. A delayed event of another type therefore carries the
	// deadline too, next to a `past_due` status.
	PastDueEndsAt time.Time `json:"past_due_ends_at" api:"nullable" format:"date-time"`
	// Identifier of the payment that caused this event. It is set only for
	// `subscription.renewed`. It is null for all other subscription events.
	PaymentID string                                    `json:"payment_id" api:"nullable"`
	JSON      subscriptionCancelledWebhookEventDataJSON `json:"-"`
	Subscription
}

// subscriptionCancelledWebhookEventDataJSON contains the JSON metadata for the
// struct [SubscriptionCancelledWebhookEventData]
type subscriptionCancelledWebhookEventDataJSON struct {
	PastDueEndsAt apijson.Field
	PaymentID     apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *SubscriptionCancelledWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionCancelledWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The event type
type SubscriptionCancelledWebhookEventType string

const (
	SubscriptionCancelledWebhookEventTypeSubscriptionCancelled SubscriptionCancelledWebhookEventType = "subscription.cancelled"
)

func (r SubscriptionCancelledWebhookEventType) IsKnown() bool {
	switch r {
	case SubscriptionCancelledWebhookEventTypeSubscriptionCancelled:
		return true
	}
	return false
}

type SubscriptionExpiredWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Subscription payload sent on a webhook. It carries every field of
	// `SubscriptionResponse`, plus the grace-period deadline.
	Data SubscriptionExpiredWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type SubscriptionExpiredWebhookEventType `json:"type" api:"required"`
	JSON subscriptionExpiredWebhookEventJSON `json:"-"`
}

// subscriptionExpiredWebhookEventJSON contains the JSON metadata for the struct
// [SubscriptionExpiredWebhookEvent]
type subscriptionExpiredWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionExpiredWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionExpiredWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r SubscriptionExpiredWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r SubscriptionExpiredWebhookEvent) implementsUnwrapWebhookEvent() {}

// Subscription payload sent on a webhook. It carries every field of
// `SubscriptionResponse`, plus the grace-period deadline.
type SubscriptionExpiredWebhookEventData struct {
	// Time when the grace period ends. The subscription moves to `on_hold` or to
	// `cancelled` at this time.
	//
	// Read in the same query as the rest of the payload, so it always comes from the
	// row snapshot that produced `status`. It is set whenever the subscription sits in
	// a window at that moment. A delayed event of another type therefore carries the
	// deadline too, next to a `past_due` status.
	PastDueEndsAt time.Time `json:"past_due_ends_at" api:"nullable" format:"date-time"`
	// Identifier of the payment that caused this event. It is set only for
	// `subscription.renewed`. It is null for all other subscription events.
	PaymentID string                                  `json:"payment_id" api:"nullable"`
	JSON      subscriptionExpiredWebhookEventDataJSON `json:"-"`
	Subscription
}

// subscriptionExpiredWebhookEventDataJSON contains the JSON metadata for the
// struct [SubscriptionExpiredWebhookEventData]
type subscriptionExpiredWebhookEventDataJSON struct {
	PastDueEndsAt apijson.Field
	PaymentID     apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *SubscriptionExpiredWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionExpiredWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The event type
type SubscriptionExpiredWebhookEventType string

const (
	SubscriptionExpiredWebhookEventTypeSubscriptionExpired SubscriptionExpiredWebhookEventType = "subscription.expired"
)

func (r SubscriptionExpiredWebhookEventType) IsKnown() bool {
	switch r {
	case SubscriptionExpiredWebhookEventTypeSubscriptionExpired:
		return true
	}
	return false
}

type SubscriptionFailedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Subscription payload sent on a webhook. It carries every field of
	// `SubscriptionResponse`, plus the grace-period deadline.
	Data SubscriptionFailedWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type SubscriptionFailedWebhookEventType `json:"type" api:"required"`
	JSON subscriptionFailedWebhookEventJSON `json:"-"`
}

// subscriptionFailedWebhookEventJSON contains the JSON metadata for the struct
// [SubscriptionFailedWebhookEvent]
type subscriptionFailedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionFailedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionFailedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r SubscriptionFailedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r SubscriptionFailedWebhookEvent) implementsUnwrapWebhookEvent() {}

// Subscription payload sent on a webhook. It carries every field of
// `SubscriptionResponse`, plus the grace-period deadline.
type SubscriptionFailedWebhookEventData struct {
	// Time when the grace period ends. The subscription moves to `on_hold` or to
	// `cancelled` at this time.
	//
	// Read in the same query as the rest of the payload, so it always comes from the
	// row snapshot that produced `status`. It is set whenever the subscription sits in
	// a window at that moment. A delayed event of another type therefore carries the
	// deadline too, next to a `past_due` status.
	PastDueEndsAt time.Time `json:"past_due_ends_at" api:"nullable" format:"date-time"`
	// Identifier of the payment that caused this event. It is set only for
	// `subscription.renewed`. It is null for all other subscription events.
	PaymentID string                                 `json:"payment_id" api:"nullable"`
	JSON      subscriptionFailedWebhookEventDataJSON `json:"-"`
	Subscription
}

// subscriptionFailedWebhookEventDataJSON contains the JSON metadata for the struct
// [SubscriptionFailedWebhookEventData]
type subscriptionFailedWebhookEventDataJSON struct {
	PastDueEndsAt apijson.Field
	PaymentID     apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *SubscriptionFailedWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionFailedWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The event type
type SubscriptionFailedWebhookEventType string

const (
	SubscriptionFailedWebhookEventTypeSubscriptionFailed SubscriptionFailedWebhookEventType = "subscription.failed"
)

func (r SubscriptionFailedWebhookEventType) IsKnown() bool {
	switch r {
	case SubscriptionFailedWebhookEventTypeSubscriptionFailed:
		return true
	}
	return false
}

type SubscriptionOnHoldWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Subscription payload sent on a webhook. It carries every field of
	// `SubscriptionResponse`, plus the grace-period deadline.
	Data SubscriptionOnHoldWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type SubscriptionOnHoldWebhookEventType `json:"type" api:"required"`
	JSON subscriptionOnHoldWebhookEventJSON `json:"-"`
}

// subscriptionOnHoldWebhookEventJSON contains the JSON metadata for the struct
// [SubscriptionOnHoldWebhookEvent]
type subscriptionOnHoldWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionOnHoldWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionOnHoldWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r SubscriptionOnHoldWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r SubscriptionOnHoldWebhookEvent) implementsUnwrapWebhookEvent() {}

// Subscription payload sent on a webhook. It carries every field of
// `SubscriptionResponse`, plus the grace-period deadline.
type SubscriptionOnHoldWebhookEventData struct {
	// Time when the grace period ends. The subscription moves to `on_hold` or to
	// `cancelled` at this time.
	//
	// Read in the same query as the rest of the payload, so it always comes from the
	// row snapshot that produced `status`. It is set whenever the subscription sits in
	// a window at that moment. A delayed event of another type therefore carries the
	// deadline too, next to a `past_due` status.
	PastDueEndsAt time.Time `json:"past_due_ends_at" api:"nullable" format:"date-time"`
	// Identifier of the payment that caused this event. It is set only for
	// `subscription.renewed`. It is null for all other subscription events.
	PaymentID string                                 `json:"payment_id" api:"nullable"`
	JSON      subscriptionOnHoldWebhookEventDataJSON `json:"-"`
	Subscription
}

// subscriptionOnHoldWebhookEventDataJSON contains the JSON metadata for the struct
// [SubscriptionOnHoldWebhookEventData]
type subscriptionOnHoldWebhookEventDataJSON struct {
	PastDueEndsAt apijson.Field
	PaymentID     apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *SubscriptionOnHoldWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionOnHoldWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The event type
type SubscriptionOnHoldWebhookEventType string

const (
	SubscriptionOnHoldWebhookEventTypeSubscriptionOnHold SubscriptionOnHoldWebhookEventType = "subscription.on_hold"
)

func (r SubscriptionOnHoldWebhookEventType) IsKnown() bool {
	switch r {
	case SubscriptionOnHoldWebhookEventTypeSubscriptionOnHold:
		return true
	}
	return false
}

type SubscriptionPastDueWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Subscription payload sent on a webhook. It carries every field of
	// `SubscriptionResponse`, plus the grace-period deadline.
	Data SubscriptionPastDueWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type SubscriptionPastDueWebhookEventType `json:"type" api:"required"`
	JSON subscriptionPastDueWebhookEventJSON `json:"-"`
}

// subscriptionPastDueWebhookEventJSON contains the JSON metadata for the struct
// [SubscriptionPastDueWebhookEvent]
type subscriptionPastDueWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionPastDueWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionPastDueWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r SubscriptionPastDueWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r SubscriptionPastDueWebhookEvent) implementsUnwrapWebhookEvent() {}

// Subscription payload sent on a webhook. It carries every field of
// `SubscriptionResponse`, plus the grace-period deadline.
type SubscriptionPastDueWebhookEventData struct {
	// Time when the grace period ends. The subscription moves to `on_hold` or to
	// `cancelled` at this time.
	//
	// Read in the same query as the rest of the payload, so it always comes from the
	// row snapshot that produced `status`. It is set whenever the subscription sits in
	// a window at that moment. A delayed event of another type therefore carries the
	// deadline too, next to a `past_due` status.
	PastDueEndsAt time.Time `json:"past_due_ends_at" api:"nullable" format:"date-time"`
	// Identifier of the payment that caused this event. It is set only for
	// `subscription.renewed`. It is null for all other subscription events.
	PaymentID string                                  `json:"payment_id" api:"nullable"`
	JSON      subscriptionPastDueWebhookEventDataJSON `json:"-"`
	Subscription
}

// subscriptionPastDueWebhookEventDataJSON contains the JSON metadata for the
// struct [SubscriptionPastDueWebhookEventData]
type subscriptionPastDueWebhookEventDataJSON struct {
	PastDueEndsAt apijson.Field
	PaymentID     apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *SubscriptionPastDueWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionPastDueWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The event type
type SubscriptionPastDueWebhookEventType string

const (
	SubscriptionPastDueWebhookEventTypeSubscriptionPastDue SubscriptionPastDueWebhookEventType = "subscription.past_due"
)

func (r SubscriptionPastDueWebhookEventType) IsKnown() bool {
	switch r {
	case SubscriptionPastDueWebhookEventTypeSubscriptionPastDue:
		return true
	}
	return false
}

type SubscriptionPausedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Subscription payload sent on a webhook. It carries every field of
	// `SubscriptionResponse`, plus the grace-period deadline.
	Data SubscriptionPausedWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type SubscriptionPausedWebhookEventType `json:"type" api:"required"`
	JSON subscriptionPausedWebhookEventJSON `json:"-"`
}

// subscriptionPausedWebhookEventJSON contains the JSON metadata for the struct
// [SubscriptionPausedWebhookEvent]
type subscriptionPausedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionPausedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionPausedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r SubscriptionPausedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r SubscriptionPausedWebhookEvent) implementsUnwrapWebhookEvent() {}

// Subscription payload sent on a webhook. It carries every field of
// `SubscriptionResponse`, plus the grace-period deadline.
type SubscriptionPausedWebhookEventData struct {
	// Time when the grace period ends. The subscription moves to `on_hold` or to
	// `cancelled` at this time.
	//
	// Read in the same query as the rest of the payload, so it always comes from the
	// row snapshot that produced `status`. It is set whenever the subscription sits in
	// a window at that moment. A delayed event of another type therefore carries the
	// deadline too, next to a `past_due` status.
	PastDueEndsAt time.Time `json:"past_due_ends_at" api:"nullable" format:"date-time"`
	// Identifier of the payment that caused this event. It is set only for
	// `subscription.renewed`. It is null for all other subscription events.
	PaymentID string                                 `json:"payment_id" api:"nullable"`
	JSON      subscriptionPausedWebhookEventDataJSON `json:"-"`
	Subscription
}

// subscriptionPausedWebhookEventDataJSON contains the JSON metadata for the struct
// [SubscriptionPausedWebhookEventData]
type subscriptionPausedWebhookEventDataJSON struct {
	PastDueEndsAt apijson.Field
	PaymentID     apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *SubscriptionPausedWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionPausedWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The event type
type SubscriptionPausedWebhookEventType string

const (
	SubscriptionPausedWebhookEventTypeSubscriptionPaused SubscriptionPausedWebhookEventType = "subscription.paused"
)

func (r SubscriptionPausedWebhookEventType) IsKnown() bool {
	switch r {
	case SubscriptionPausedWebhookEventTypeSubscriptionPaused:
		return true
	}
	return false
}

type SubscriptionPaymentMethodInactiveWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Subscription payload sent on a webhook. It carries every field of
	// `SubscriptionResponse`, plus the grace-period deadline.
	Data SubscriptionPaymentMethodInactiveWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type SubscriptionPaymentMethodInactiveWebhookEventType `json:"type" api:"required"`
	JSON subscriptionPaymentMethodInactiveWebhookEventJSON `json:"-"`
}

// subscriptionPaymentMethodInactiveWebhookEventJSON contains the JSON metadata for
// the struct [SubscriptionPaymentMethodInactiveWebhookEvent]
type subscriptionPaymentMethodInactiveWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionPaymentMethodInactiveWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionPaymentMethodInactiveWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r SubscriptionPaymentMethodInactiveWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r SubscriptionPaymentMethodInactiveWebhookEvent) implementsUnwrapWebhookEvent() {}

// Subscription payload sent on a webhook. It carries every field of
// `SubscriptionResponse`, plus the grace-period deadline.
type SubscriptionPaymentMethodInactiveWebhookEventData struct {
	// Time when the grace period ends. The subscription moves to `on_hold` or to
	// `cancelled` at this time.
	//
	// Read in the same query as the rest of the payload, so it always comes from the
	// row snapshot that produced `status`. It is set whenever the subscription sits in
	// a window at that moment. A delayed event of another type therefore carries the
	// deadline too, next to a `past_due` status.
	PastDueEndsAt time.Time `json:"past_due_ends_at" api:"nullable" format:"date-time"`
	// Identifier of the payment that caused this event. It is set only for
	// `subscription.renewed`. It is null for all other subscription events.
	PaymentID string                                                `json:"payment_id" api:"nullable"`
	JSON      subscriptionPaymentMethodInactiveWebhookEventDataJSON `json:"-"`
	Subscription
}

// subscriptionPaymentMethodInactiveWebhookEventDataJSON contains the JSON metadata
// for the struct [SubscriptionPaymentMethodInactiveWebhookEventData]
type subscriptionPaymentMethodInactiveWebhookEventDataJSON struct {
	PastDueEndsAt apijson.Field
	PaymentID     apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *SubscriptionPaymentMethodInactiveWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionPaymentMethodInactiveWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The event type
type SubscriptionPaymentMethodInactiveWebhookEventType string

const (
	SubscriptionPaymentMethodInactiveWebhookEventTypeSubscriptionPaymentMethodInactive SubscriptionPaymentMethodInactiveWebhookEventType = "subscription.payment_method_inactive"
)

func (r SubscriptionPaymentMethodInactiveWebhookEventType) IsKnown() bool {
	switch r {
	case SubscriptionPaymentMethodInactiveWebhookEventTypeSubscriptionPaymentMethodInactive:
		return true
	}
	return false
}

type SubscriptionPlanChangedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Subscription payload sent on a webhook. It carries every field of
	// `SubscriptionResponse`, plus the grace-period deadline.
	Data SubscriptionPlanChangedWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type SubscriptionPlanChangedWebhookEventType `json:"type" api:"required"`
	JSON subscriptionPlanChangedWebhookEventJSON `json:"-"`
}

// subscriptionPlanChangedWebhookEventJSON contains the JSON metadata for the
// struct [SubscriptionPlanChangedWebhookEvent]
type subscriptionPlanChangedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionPlanChangedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionPlanChangedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r SubscriptionPlanChangedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r SubscriptionPlanChangedWebhookEvent) implementsUnwrapWebhookEvent() {}

// Subscription payload sent on a webhook. It carries every field of
// `SubscriptionResponse`, plus the grace-period deadline.
type SubscriptionPlanChangedWebhookEventData struct {
	// Time when the grace period ends. The subscription moves to `on_hold` or to
	// `cancelled` at this time.
	//
	// Read in the same query as the rest of the payload, so it always comes from the
	// row snapshot that produced `status`. It is set whenever the subscription sits in
	// a window at that moment. A delayed event of another type therefore carries the
	// deadline too, next to a `past_due` status.
	PastDueEndsAt time.Time `json:"past_due_ends_at" api:"nullable" format:"date-time"`
	// Identifier of the payment that caused this event. It is set only for
	// `subscription.renewed`. It is null for all other subscription events.
	PaymentID string                                      `json:"payment_id" api:"nullable"`
	JSON      subscriptionPlanChangedWebhookEventDataJSON `json:"-"`
	Subscription
}

// subscriptionPlanChangedWebhookEventDataJSON contains the JSON metadata for the
// struct [SubscriptionPlanChangedWebhookEventData]
type subscriptionPlanChangedWebhookEventDataJSON struct {
	PastDueEndsAt apijson.Field
	PaymentID     apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *SubscriptionPlanChangedWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionPlanChangedWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The event type
type SubscriptionPlanChangedWebhookEventType string

const (
	SubscriptionPlanChangedWebhookEventTypeSubscriptionPlanChanged SubscriptionPlanChangedWebhookEventType = "subscription.plan_changed"
)

func (r SubscriptionPlanChangedWebhookEventType) IsKnown() bool {
	switch r {
	case SubscriptionPlanChangedWebhookEventTypeSubscriptionPlanChanged:
		return true
	}
	return false
}

type SubscriptionRenewedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Subscription payload sent on a webhook. It carries every field of
	// `SubscriptionResponse`, plus the grace-period deadline.
	Data SubscriptionRenewedWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type SubscriptionRenewedWebhookEventType `json:"type" api:"required"`
	JSON subscriptionRenewedWebhookEventJSON `json:"-"`
}

// subscriptionRenewedWebhookEventJSON contains the JSON metadata for the struct
// [SubscriptionRenewedWebhookEvent]
type subscriptionRenewedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionRenewedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionRenewedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r SubscriptionRenewedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r SubscriptionRenewedWebhookEvent) implementsUnwrapWebhookEvent() {}

// Subscription payload sent on a webhook. It carries every field of
// `SubscriptionResponse`, plus the grace-period deadline.
type SubscriptionRenewedWebhookEventData struct {
	// Time when the grace period ends. The subscription moves to `on_hold` or to
	// `cancelled` at this time.
	//
	// Read in the same query as the rest of the payload, so it always comes from the
	// row snapshot that produced `status`. It is set whenever the subscription sits in
	// a window at that moment. A delayed event of another type therefore carries the
	// deadline too, next to a `past_due` status.
	PastDueEndsAt time.Time `json:"past_due_ends_at" api:"nullable" format:"date-time"`
	// Identifier of the payment that caused this event. It is set only for
	// `subscription.renewed`. It is null for all other subscription events.
	PaymentID string                                  `json:"payment_id" api:"nullable"`
	JSON      subscriptionRenewedWebhookEventDataJSON `json:"-"`
	Subscription
}

// subscriptionRenewedWebhookEventDataJSON contains the JSON metadata for the
// struct [SubscriptionRenewedWebhookEventData]
type subscriptionRenewedWebhookEventDataJSON struct {
	PastDueEndsAt apijson.Field
	PaymentID     apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *SubscriptionRenewedWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionRenewedWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The event type
type SubscriptionRenewedWebhookEventType string

const (
	SubscriptionRenewedWebhookEventTypeSubscriptionRenewed SubscriptionRenewedWebhookEventType = "subscription.renewed"
)

func (r SubscriptionRenewedWebhookEventType) IsKnown() bool {
	switch r {
	case SubscriptionRenewedWebhookEventTypeSubscriptionRenewed:
		return true
	}
	return false
}

type SubscriptionUnpausedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Subscription payload sent on a webhook. It carries every field of
	// `SubscriptionResponse`, plus the grace-period deadline.
	Data SubscriptionUnpausedWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type SubscriptionUnpausedWebhookEventType `json:"type" api:"required"`
	JSON subscriptionUnpausedWebhookEventJSON `json:"-"`
}

// subscriptionUnpausedWebhookEventJSON contains the JSON metadata for the struct
// [SubscriptionUnpausedWebhookEvent]
type subscriptionUnpausedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionUnpausedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionUnpausedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r SubscriptionUnpausedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r SubscriptionUnpausedWebhookEvent) implementsUnwrapWebhookEvent() {}

// Subscription payload sent on a webhook. It carries every field of
// `SubscriptionResponse`, plus the grace-period deadline.
type SubscriptionUnpausedWebhookEventData struct {
	// Time when the grace period ends. The subscription moves to `on_hold` or to
	// `cancelled` at this time.
	//
	// Read in the same query as the rest of the payload, so it always comes from the
	// row snapshot that produced `status`. It is set whenever the subscription sits in
	// a window at that moment. A delayed event of another type therefore carries the
	// deadline too, next to a `past_due` status.
	PastDueEndsAt time.Time `json:"past_due_ends_at" api:"nullable" format:"date-time"`
	// Identifier of the payment that caused this event. It is set only for
	// `subscription.renewed`. It is null for all other subscription events.
	PaymentID string                                   `json:"payment_id" api:"nullable"`
	JSON      subscriptionUnpausedWebhookEventDataJSON `json:"-"`
	Subscription
}

// subscriptionUnpausedWebhookEventDataJSON contains the JSON metadata for the
// struct [SubscriptionUnpausedWebhookEventData]
type subscriptionUnpausedWebhookEventDataJSON struct {
	PastDueEndsAt apijson.Field
	PaymentID     apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *SubscriptionUnpausedWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionUnpausedWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The event type
type SubscriptionUnpausedWebhookEventType string

const (
	SubscriptionUnpausedWebhookEventTypeSubscriptionUnpaused SubscriptionUnpausedWebhookEventType = "subscription.unpaused"
)

func (r SubscriptionUnpausedWebhookEventType) IsKnown() bool {
	switch r {
	case SubscriptionUnpausedWebhookEventTypeSubscriptionUnpaused:
		return true
	}
	return false
}

type SubscriptionUpdatePaymentMethodWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Subscription payload sent on a webhook. It carries every field of
	// `SubscriptionResponse`, plus the grace-period deadline.
	Data SubscriptionUpdatePaymentMethodWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type SubscriptionUpdatePaymentMethodWebhookEventType `json:"type" api:"required"`
	JSON subscriptionUpdatePaymentMethodWebhookEventJSON `json:"-"`
}

// subscriptionUpdatePaymentMethodWebhookEventJSON contains the JSON metadata for
// the struct [SubscriptionUpdatePaymentMethodWebhookEvent]
type subscriptionUpdatePaymentMethodWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionUpdatePaymentMethodWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionUpdatePaymentMethodWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r SubscriptionUpdatePaymentMethodWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r SubscriptionUpdatePaymentMethodWebhookEvent) implementsUnwrapWebhookEvent() {}

// Subscription payload sent on a webhook. It carries every field of
// `SubscriptionResponse`, plus the grace-period deadline.
type SubscriptionUpdatePaymentMethodWebhookEventData struct {
	// Time when the grace period ends. The subscription moves to `on_hold` or to
	// `cancelled` at this time.
	//
	// Read in the same query as the rest of the payload, so it always comes from the
	// row snapshot that produced `status`. It is set whenever the subscription sits in
	// a window at that moment. A delayed event of another type therefore carries the
	// deadline too, next to a `past_due` status.
	PastDueEndsAt time.Time `json:"past_due_ends_at" api:"nullable" format:"date-time"`
	// Identifier of the payment that caused this event. It is set only for
	// `subscription.renewed`. It is null for all other subscription events.
	PaymentID string                                              `json:"payment_id" api:"nullable"`
	JSON      subscriptionUpdatePaymentMethodWebhookEventDataJSON `json:"-"`
	Subscription
}

// subscriptionUpdatePaymentMethodWebhookEventDataJSON contains the JSON metadata
// for the struct [SubscriptionUpdatePaymentMethodWebhookEventData]
type subscriptionUpdatePaymentMethodWebhookEventDataJSON struct {
	PastDueEndsAt apijson.Field
	PaymentID     apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *SubscriptionUpdatePaymentMethodWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionUpdatePaymentMethodWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The event type
type SubscriptionUpdatePaymentMethodWebhookEventType string

const (
	SubscriptionUpdatePaymentMethodWebhookEventTypeSubscriptionUpdatePaymentMethod SubscriptionUpdatePaymentMethodWebhookEventType = "subscription.update_payment_method"
)

func (r SubscriptionUpdatePaymentMethodWebhookEventType) IsKnown() bool {
	switch r {
	case SubscriptionUpdatePaymentMethodWebhookEventTypeSubscriptionUpdatePaymentMethod:
		return true
	}
	return false
}

type SubscriptionUpdatedWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// Subscription payload sent on a webhook. It carries every field of
	// `SubscriptionResponse`, plus the grace-period deadline.
	Data SubscriptionUpdatedWebhookEventData `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type SubscriptionUpdatedWebhookEventType `json:"type" api:"required"`
	JSON subscriptionUpdatedWebhookEventJSON `json:"-"`
}

// subscriptionUpdatedWebhookEventJSON contains the JSON metadata for the struct
// [SubscriptionUpdatedWebhookEvent]
type subscriptionUpdatedWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubscriptionUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r SubscriptionUpdatedWebhookEvent) implementsUnsafeUnwrapWebhookEvent() {}

func (r SubscriptionUpdatedWebhookEvent) implementsUnwrapWebhookEvent() {}

// Subscription payload sent on a webhook. It carries every field of
// `SubscriptionResponse`, plus the grace-period deadline.
type SubscriptionUpdatedWebhookEventData struct {
	// Time when the grace period ends. The subscription moves to `on_hold` or to
	// `cancelled` at this time.
	//
	// Read in the same query as the rest of the payload, so it always comes from the
	// row snapshot that produced `status`. It is set whenever the subscription sits in
	// a window at that moment. A delayed event of another type therefore carries the
	// deadline too, next to a `past_due` status.
	PastDueEndsAt time.Time `json:"past_due_ends_at" api:"nullable" format:"date-time"`
	// Identifier of the payment that caused this event. It is set only for
	// `subscription.renewed`. It is null for all other subscription events.
	PaymentID string                                  `json:"payment_id" api:"nullable"`
	JSON      subscriptionUpdatedWebhookEventDataJSON `json:"-"`
	Subscription
}

// subscriptionUpdatedWebhookEventDataJSON contains the JSON metadata for the
// struct [SubscriptionUpdatedWebhookEventData]
type subscriptionUpdatedWebhookEventDataJSON struct {
	PastDueEndsAt apijson.Field
	PaymentID     apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *SubscriptionUpdatedWebhookEventData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r subscriptionUpdatedWebhookEventDataJSON) RawJSON() string {
	return r.raw
}

// The event type
type SubscriptionUpdatedWebhookEventType string

const (
	SubscriptionUpdatedWebhookEventTypeSubscriptionUpdated SubscriptionUpdatedWebhookEventType = "subscription.updated"
)

func (r SubscriptionUpdatedWebhookEventType) IsKnown() bool {
	switch r {
	case SubscriptionUpdatedWebhookEventTypeSubscriptionUpdated:
		return true
	}
	return false
}

type UnsafeUnwrapWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// This field can have the runtime type of
	// [AbandonedCheckoutDetectedWebhookEventData],
	// [AbandonedCheckoutRecoveredWebhookEventData],
	// [CheckoutSessionBlockedWebhookEventData], [CreditLedgerEntry],
	// [CreditAutoTopUpFailedWebhookEventData],
	// [CreditAutoTopUpSucceededWebhookEventData], [CreditBalanceLowWebhookEventData],
	// [Dispute], [DunningRecoveredWebhookEventData], [DunningStartedWebhookEventData],
	// [EntitlementGrant], [Invoice], [LicenseKey], [Payment],
	// [PayoutCreatedWebhookEventData], [PayoutFailedWebhookEventData],
	// [PayoutInProgressWebhookEventData], [PayoutOnHoldWebhookEventData],
	// [PayoutSuccessWebhookEventData], [Refund], [SubscriptionActiveWebhookEventData],
	// [SubscriptionCancelledWebhookEventData], [SubscriptionExpiredWebhookEventData],
	// [SubscriptionFailedWebhookEventData], [SubscriptionOnHoldWebhookEventData],
	// [SubscriptionPastDueWebhookEventData], [SubscriptionPausedWebhookEventData],
	// [SubscriptionPaymentMethodInactiveWebhookEventData],
	// [SubscriptionPlanChangedWebhookEventData],
	// [SubscriptionRenewedWebhookEventData], [SubscriptionUnpausedWebhookEventData],
	// [SubscriptionUpdatePaymentMethodWebhookEventData],
	// [SubscriptionUpdatedWebhookEventData].
	Data interface{} `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type  UnsafeUnwrapWebhookEventType `json:"type" api:"required"`
	JSON  unsafeUnwrapWebhookEventJSON `json:"-"`
	union UnsafeUnwrapWebhookEventUnion
}

// unsafeUnwrapWebhookEventJSON contains the JSON metadata for the struct
// [UnsafeUnwrapWebhookEvent]
type unsafeUnwrapWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r unsafeUnwrapWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r *UnsafeUnwrapWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	*r = UnsafeUnwrapWebhookEvent{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [UnsafeUnwrapWebhookEventUnion] interface which you can cast
// to the specific types for more type safety.
//
// Possible runtime types of the union are [AbandonedCheckoutDetectedWebhookEvent],
// [AbandonedCheckoutRecoveredWebhookEvent], [CheckoutSessionBlockedWebhookEvent],
// [CreditAddedWebhookEvent], [CreditAutoTopUpFailedWebhookEvent],
// [CreditAutoTopUpSucceededWebhookEvent], [CreditBalanceLowWebhookEvent],
// [CreditDeductedWebhookEvent], [CreditExpiredWebhookEvent],
// [CreditManualAdjustmentWebhookEvent], [CreditOverageChargedWebhookEvent],
// [CreditOverageResetWebhookEvent], [CreditRolledOverWebhookEvent],
// [CreditRolloverForfeitedWebhookEvent], [DisputeAcceptedWebhookEvent],
// [DisputeCancelledWebhookEvent], [DisputeChallengedWebhookEvent],
// [DisputeExpiredWebhookEvent], [DisputeLostWebhookEvent],
// [DisputeOpenedWebhookEvent], [DisputeWonWebhookEvent],
// [DunningRecoveredWebhookEvent], [DunningStartedWebhookEvent],
// [EntitlementGrantCreatedWebhookEvent], [EntitlementGrantDeliveredWebhookEvent],
// [EntitlementGrantFailedWebhookEvent], [EntitlementGrantRevokedWebhookEvent],
// [InvoiceFinalizedWebhookEvent], [InvoiceMarkedUncollectableWebhookEvent],
// [InvoicePaidWebhookEvent], [InvoicePastDueWebhookEvent],
// [InvoicePaymentFailedWebhookEvent], [InvoiceReopenedWebhookEvent],
// [InvoiceSentWebhookEvent], [InvoiceVoidedWebhookEvent],
// [LicenseKeyCreatedWebhookEvent], [PaymentCancelledWebhookEvent],
// [PaymentFailedWebhookEvent], [PaymentProcessingWebhookEvent],
// [PaymentSucceededWebhookEvent], [PayoutCreatedWebhookEvent],
// [PayoutFailedWebhookEvent], [PayoutInProgressWebhookEvent],
// [PayoutOnHoldWebhookEvent], [PayoutSuccessWebhookEvent],
// [RefundFailedWebhookEvent], [RefundSucceededWebhookEvent],
// [SubscriptionActiveWebhookEvent], [SubscriptionCancelledWebhookEvent],
// [SubscriptionExpiredWebhookEvent], [SubscriptionFailedWebhookEvent],
// [SubscriptionOnHoldWebhookEvent], [SubscriptionPastDueWebhookEvent],
// [SubscriptionPausedWebhookEvent],
// [SubscriptionPaymentMethodInactiveWebhookEvent],
// [SubscriptionPlanChangedWebhookEvent], [SubscriptionRenewedWebhookEvent],
// [SubscriptionUnpausedWebhookEvent],
// [SubscriptionUpdatePaymentMethodWebhookEvent],
// [SubscriptionUpdatedWebhookEvent].
func (r UnsafeUnwrapWebhookEvent) AsUnion() UnsafeUnwrapWebhookEventUnion {
	return r.union
}

// Union satisfied by [AbandonedCheckoutDetectedWebhookEvent],
// [AbandonedCheckoutRecoveredWebhookEvent], [CheckoutSessionBlockedWebhookEvent],
// [CreditAddedWebhookEvent], [CreditAutoTopUpFailedWebhookEvent],
// [CreditAutoTopUpSucceededWebhookEvent], [CreditBalanceLowWebhookEvent],
// [CreditDeductedWebhookEvent], [CreditExpiredWebhookEvent],
// [CreditManualAdjustmentWebhookEvent], [CreditOverageChargedWebhookEvent],
// [CreditOverageResetWebhookEvent], [CreditRolledOverWebhookEvent],
// [CreditRolloverForfeitedWebhookEvent], [DisputeAcceptedWebhookEvent],
// [DisputeCancelledWebhookEvent], [DisputeChallengedWebhookEvent],
// [DisputeExpiredWebhookEvent], [DisputeLostWebhookEvent],
// [DisputeOpenedWebhookEvent], [DisputeWonWebhookEvent],
// [DunningRecoveredWebhookEvent], [DunningStartedWebhookEvent],
// [EntitlementGrantCreatedWebhookEvent], [EntitlementGrantDeliveredWebhookEvent],
// [EntitlementGrantFailedWebhookEvent], [EntitlementGrantRevokedWebhookEvent],
// [InvoiceFinalizedWebhookEvent], [InvoiceMarkedUncollectableWebhookEvent],
// [InvoicePaidWebhookEvent], [InvoicePastDueWebhookEvent],
// [InvoicePaymentFailedWebhookEvent], [InvoiceReopenedWebhookEvent],
// [InvoiceSentWebhookEvent], [InvoiceVoidedWebhookEvent],
// [LicenseKeyCreatedWebhookEvent], [PaymentCancelledWebhookEvent],
// [PaymentFailedWebhookEvent], [PaymentProcessingWebhookEvent],
// [PaymentSucceededWebhookEvent], [PayoutCreatedWebhookEvent],
// [PayoutFailedWebhookEvent], [PayoutInProgressWebhookEvent],
// [PayoutOnHoldWebhookEvent], [PayoutSuccessWebhookEvent],
// [RefundFailedWebhookEvent], [RefundSucceededWebhookEvent],
// [SubscriptionActiveWebhookEvent], [SubscriptionCancelledWebhookEvent],
// [SubscriptionExpiredWebhookEvent], [SubscriptionFailedWebhookEvent],
// [SubscriptionOnHoldWebhookEvent], [SubscriptionPastDueWebhookEvent],
// [SubscriptionPausedWebhookEvent],
// [SubscriptionPaymentMethodInactiveWebhookEvent],
// [SubscriptionPlanChangedWebhookEvent], [SubscriptionRenewedWebhookEvent],
// [SubscriptionUnpausedWebhookEvent],
// [SubscriptionUpdatePaymentMethodWebhookEvent] or
// [SubscriptionUpdatedWebhookEvent].
type UnsafeUnwrapWebhookEventUnion interface {
	implementsUnsafeUnwrapWebhookEvent()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*UnsafeUnwrapWebhookEventUnion)(nil)).Elem(),
		"type",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(AbandonedCheckoutDetectedWebhookEvent{}),
			DiscriminatorValue: "abandoned_checkout.detected",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(AbandonedCheckoutRecoveredWebhookEvent{}),
			DiscriminatorValue: "abandoned_checkout.recovered",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CheckoutSessionBlockedWebhookEvent{}),
			DiscriminatorValue: "checkout_session.blocked",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditAddedWebhookEvent{}),
			DiscriminatorValue: "credit.added",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditAutoTopUpFailedWebhookEvent{}),
			DiscriminatorValue: "credit.auto_top_up.failed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditAutoTopUpSucceededWebhookEvent{}),
			DiscriminatorValue: "credit.auto_top_up.succeeded",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditBalanceLowWebhookEvent{}),
			DiscriminatorValue: "credit.balance_low",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditDeductedWebhookEvent{}),
			DiscriminatorValue: "credit.deducted",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditExpiredWebhookEvent{}),
			DiscriminatorValue: "credit.expired",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditManualAdjustmentWebhookEvent{}),
			DiscriminatorValue: "credit.manual_adjustment",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditOverageChargedWebhookEvent{}),
			DiscriminatorValue: "credit.overage_charged",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditOverageResetWebhookEvent{}),
			DiscriminatorValue: "credit.overage_reset",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditRolledOverWebhookEvent{}),
			DiscriminatorValue: "credit.rolled_over",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditRolloverForfeitedWebhookEvent{}),
			DiscriminatorValue: "credit.rollover_forfeited",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DisputeAcceptedWebhookEvent{}),
			DiscriminatorValue: "dispute.accepted",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DisputeCancelledWebhookEvent{}),
			DiscriminatorValue: "dispute.cancelled",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DisputeChallengedWebhookEvent{}),
			DiscriminatorValue: "dispute.challenged",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DisputeExpiredWebhookEvent{}),
			DiscriminatorValue: "dispute.expired",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DisputeLostWebhookEvent{}),
			DiscriminatorValue: "dispute.lost",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DisputeOpenedWebhookEvent{}),
			DiscriminatorValue: "dispute.opened",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DisputeWonWebhookEvent{}),
			DiscriminatorValue: "dispute.won",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DunningRecoveredWebhookEvent{}),
			DiscriminatorValue: "dunning.recovered",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DunningStartedWebhookEvent{}),
			DiscriminatorValue: "dunning.started",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(EntitlementGrantCreatedWebhookEvent{}),
			DiscriminatorValue: "entitlement_grant.created",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(EntitlementGrantDeliveredWebhookEvent{}),
			DiscriminatorValue: "entitlement_grant.delivered",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(EntitlementGrantFailedWebhookEvent{}),
			DiscriminatorValue: "entitlement_grant.failed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(EntitlementGrantRevokedWebhookEvent{}),
			DiscriminatorValue: "entitlement_grant.revoked",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(InvoiceFinalizedWebhookEvent{}),
			DiscriminatorValue: "invoice.finalized",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(InvoiceMarkedUncollectableWebhookEvent{}),
			DiscriminatorValue: "invoice.marked_uncollectable",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(InvoicePaidWebhookEvent{}),
			DiscriminatorValue: "invoice.paid",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(InvoicePastDueWebhookEvent{}),
			DiscriminatorValue: "invoice.past_due",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(InvoicePaymentFailedWebhookEvent{}),
			DiscriminatorValue: "invoice.payment_failed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(InvoiceReopenedWebhookEvent{}),
			DiscriminatorValue: "invoice.reopened",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(InvoiceSentWebhookEvent{}),
			DiscriminatorValue: "invoice.sent",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(InvoiceVoidedWebhookEvent{}),
			DiscriminatorValue: "invoice.voided",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(LicenseKeyCreatedWebhookEvent{}),
			DiscriminatorValue: "license_key.created",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PaymentCancelledWebhookEvent{}),
			DiscriminatorValue: "payment.cancelled",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PaymentFailedWebhookEvent{}),
			DiscriminatorValue: "payment.failed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PaymentProcessingWebhookEvent{}),
			DiscriminatorValue: "payment.processing",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PaymentSucceededWebhookEvent{}),
			DiscriminatorValue: "payment.succeeded",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PayoutCreatedWebhookEvent{}),
			DiscriminatorValue: "payout.created",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PayoutFailedWebhookEvent{}),
			DiscriminatorValue: "payout.failed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PayoutInProgressWebhookEvent{}),
			DiscriminatorValue: "payout.in_progress",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PayoutOnHoldWebhookEvent{}),
			DiscriminatorValue: "payout.on_hold",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PayoutSuccessWebhookEvent{}),
			DiscriminatorValue: "payout.success",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(RefundFailedWebhookEvent{}),
			DiscriminatorValue: "refund.failed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(RefundSucceededWebhookEvent{}),
			DiscriminatorValue: "refund.succeeded",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionActiveWebhookEvent{}),
			DiscriminatorValue: "subscription.active",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionCancelledWebhookEvent{}),
			DiscriminatorValue: "subscription.cancelled",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionExpiredWebhookEvent{}),
			DiscriminatorValue: "subscription.expired",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionFailedWebhookEvent{}),
			DiscriminatorValue: "subscription.failed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionOnHoldWebhookEvent{}),
			DiscriminatorValue: "subscription.on_hold",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionPastDueWebhookEvent{}),
			DiscriminatorValue: "subscription.past_due",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionPausedWebhookEvent{}),
			DiscriminatorValue: "subscription.paused",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionPaymentMethodInactiveWebhookEvent{}),
			DiscriminatorValue: "subscription.payment_method_inactive",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionPlanChangedWebhookEvent{}),
			DiscriminatorValue: "subscription.plan_changed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionRenewedWebhookEvent{}),
			DiscriminatorValue: "subscription.renewed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionUnpausedWebhookEvent{}),
			DiscriminatorValue: "subscription.unpaused",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionUpdatePaymentMethodWebhookEvent{}),
			DiscriminatorValue: "subscription.update_payment_method",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionUpdatedWebhookEvent{}),
			DiscriminatorValue: "subscription.updated",
		},
	)
}

// The event type
type UnsafeUnwrapWebhookEventType string

const (
	UnsafeUnwrapWebhookEventTypeAbandonedCheckoutDetected         UnsafeUnwrapWebhookEventType = "abandoned_checkout.detected"
	UnsafeUnwrapWebhookEventTypeAbandonedCheckoutRecovered        UnsafeUnwrapWebhookEventType = "abandoned_checkout.recovered"
	UnsafeUnwrapWebhookEventTypeCheckoutSessionBlocked            UnsafeUnwrapWebhookEventType = "checkout_session.blocked"
	UnsafeUnwrapWebhookEventTypeCreditAdded                       UnsafeUnwrapWebhookEventType = "credit.added"
	UnsafeUnwrapWebhookEventTypeCreditAutoTopUpFailed             UnsafeUnwrapWebhookEventType = "credit.auto_top_up.failed"
	UnsafeUnwrapWebhookEventTypeCreditAutoTopUpSucceeded          UnsafeUnwrapWebhookEventType = "credit.auto_top_up.succeeded"
	UnsafeUnwrapWebhookEventTypeCreditBalanceLow                  UnsafeUnwrapWebhookEventType = "credit.balance_low"
	UnsafeUnwrapWebhookEventTypeCreditDeducted                    UnsafeUnwrapWebhookEventType = "credit.deducted"
	UnsafeUnwrapWebhookEventTypeCreditExpired                     UnsafeUnwrapWebhookEventType = "credit.expired"
	UnsafeUnwrapWebhookEventTypeCreditManualAdjustment            UnsafeUnwrapWebhookEventType = "credit.manual_adjustment"
	UnsafeUnwrapWebhookEventTypeCreditOverageCharged              UnsafeUnwrapWebhookEventType = "credit.overage_charged"
	UnsafeUnwrapWebhookEventTypeCreditOverageReset                UnsafeUnwrapWebhookEventType = "credit.overage_reset"
	UnsafeUnwrapWebhookEventTypeCreditRolledOver                  UnsafeUnwrapWebhookEventType = "credit.rolled_over"
	UnsafeUnwrapWebhookEventTypeCreditRolloverForfeited           UnsafeUnwrapWebhookEventType = "credit.rollover_forfeited"
	UnsafeUnwrapWebhookEventTypeDisputeAccepted                   UnsafeUnwrapWebhookEventType = "dispute.accepted"
	UnsafeUnwrapWebhookEventTypeDisputeCancelled                  UnsafeUnwrapWebhookEventType = "dispute.cancelled"
	UnsafeUnwrapWebhookEventTypeDisputeChallenged                 UnsafeUnwrapWebhookEventType = "dispute.challenged"
	UnsafeUnwrapWebhookEventTypeDisputeExpired                    UnsafeUnwrapWebhookEventType = "dispute.expired"
	UnsafeUnwrapWebhookEventTypeDisputeLost                       UnsafeUnwrapWebhookEventType = "dispute.lost"
	UnsafeUnwrapWebhookEventTypeDisputeOpened                     UnsafeUnwrapWebhookEventType = "dispute.opened"
	UnsafeUnwrapWebhookEventTypeDisputeWon                        UnsafeUnwrapWebhookEventType = "dispute.won"
	UnsafeUnwrapWebhookEventTypeDunningRecovered                  UnsafeUnwrapWebhookEventType = "dunning.recovered"
	UnsafeUnwrapWebhookEventTypeDunningStarted                    UnsafeUnwrapWebhookEventType = "dunning.started"
	UnsafeUnwrapWebhookEventTypeEntitlementGrantCreated           UnsafeUnwrapWebhookEventType = "entitlement_grant.created"
	UnsafeUnwrapWebhookEventTypeEntitlementGrantDelivered         UnsafeUnwrapWebhookEventType = "entitlement_grant.delivered"
	UnsafeUnwrapWebhookEventTypeEntitlementGrantFailed            UnsafeUnwrapWebhookEventType = "entitlement_grant.failed"
	UnsafeUnwrapWebhookEventTypeEntitlementGrantRevoked           UnsafeUnwrapWebhookEventType = "entitlement_grant.revoked"
	UnsafeUnwrapWebhookEventTypeInvoiceFinalized                  UnsafeUnwrapWebhookEventType = "invoice.finalized"
	UnsafeUnwrapWebhookEventTypeInvoiceMarkedUncollectable        UnsafeUnwrapWebhookEventType = "invoice.marked_uncollectable"
	UnsafeUnwrapWebhookEventTypeInvoicePaid                       UnsafeUnwrapWebhookEventType = "invoice.paid"
	UnsafeUnwrapWebhookEventTypeInvoicePastDue                    UnsafeUnwrapWebhookEventType = "invoice.past_due"
	UnsafeUnwrapWebhookEventTypeInvoicePaymentFailed              UnsafeUnwrapWebhookEventType = "invoice.payment_failed"
	UnsafeUnwrapWebhookEventTypeInvoiceReopened                   UnsafeUnwrapWebhookEventType = "invoice.reopened"
	UnsafeUnwrapWebhookEventTypeInvoiceSent                       UnsafeUnwrapWebhookEventType = "invoice.sent"
	UnsafeUnwrapWebhookEventTypeInvoiceVoided                     UnsafeUnwrapWebhookEventType = "invoice.voided"
	UnsafeUnwrapWebhookEventTypeLicenseKeyCreated                 UnsafeUnwrapWebhookEventType = "license_key.created"
	UnsafeUnwrapWebhookEventTypePaymentCancelled                  UnsafeUnwrapWebhookEventType = "payment.cancelled"
	UnsafeUnwrapWebhookEventTypePaymentFailed                     UnsafeUnwrapWebhookEventType = "payment.failed"
	UnsafeUnwrapWebhookEventTypePaymentProcessing                 UnsafeUnwrapWebhookEventType = "payment.processing"
	UnsafeUnwrapWebhookEventTypePaymentSucceeded                  UnsafeUnwrapWebhookEventType = "payment.succeeded"
	UnsafeUnwrapWebhookEventTypePayoutCreated                     UnsafeUnwrapWebhookEventType = "payout.created"
	UnsafeUnwrapWebhookEventTypePayoutFailed                      UnsafeUnwrapWebhookEventType = "payout.failed"
	UnsafeUnwrapWebhookEventTypePayoutInProgress                  UnsafeUnwrapWebhookEventType = "payout.in_progress"
	UnsafeUnwrapWebhookEventTypePayoutOnHold                      UnsafeUnwrapWebhookEventType = "payout.on_hold"
	UnsafeUnwrapWebhookEventTypePayoutSuccess                     UnsafeUnwrapWebhookEventType = "payout.success"
	UnsafeUnwrapWebhookEventTypeRefundFailed                      UnsafeUnwrapWebhookEventType = "refund.failed"
	UnsafeUnwrapWebhookEventTypeRefundSucceeded                   UnsafeUnwrapWebhookEventType = "refund.succeeded"
	UnsafeUnwrapWebhookEventTypeSubscriptionActive                UnsafeUnwrapWebhookEventType = "subscription.active"
	UnsafeUnwrapWebhookEventTypeSubscriptionCancelled             UnsafeUnwrapWebhookEventType = "subscription.cancelled"
	UnsafeUnwrapWebhookEventTypeSubscriptionExpired               UnsafeUnwrapWebhookEventType = "subscription.expired"
	UnsafeUnwrapWebhookEventTypeSubscriptionFailed                UnsafeUnwrapWebhookEventType = "subscription.failed"
	UnsafeUnwrapWebhookEventTypeSubscriptionOnHold                UnsafeUnwrapWebhookEventType = "subscription.on_hold"
	UnsafeUnwrapWebhookEventTypeSubscriptionPastDue               UnsafeUnwrapWebhookEventType = "subscription.past_due"
	UnsafeUnwrapWebhookEventTypeSubscriptionPaused                UnsafeUnwrapWebhookEventType = "subscription.paused"
	UnsafeUnwrapWebhookEventTypeSubscriptionPaymentMethodInactive UnsafeUnwrapWebhookEventType = "subscription.payment_method_inactive"
	UnsafeUnwrapWebhookEventTypeSubscriptionPlanChanged           UnsafeUnwrapWebhookEventType = "subscription.plan_changed"
	UnsafeUnwrapWebhookEventTypeSubscriptionRenewed               UnsafeUnwrapWebhookEventType = "subscription.renewed"
	UnsafeUnwrapWebhookEventTypeSubscriptionUnpaused              UnsafeUnwrapWebhookEventType = "subscription.unpaused"
	UnsafeUnwrapWebhookEventTypeSubscriptionUpdatePaymentMethod   UnsafeUnwrapWebhookEventType = "subscription.update_payment_method"
	UnsafeUnwrapWebhookEventTypeSubscriptionUpdated               UnsafeUnwrapWebhookEventType = "subscription.updated"
)

func (r UnsafeUnwrapWebhookEventType) IsKnown() bool {
	switch r {
	case UnsafeUnwrapWebhookEventTypeAbandonedCheckoutDetected, UnsafeUnwrapWebhookEventTypeAbandonedCheckoutRecovered, UnsafeUnwrapWebhookEventTypeCheckoutSessionBlocked, UnsafeUnwrapWebhookEventTypeCreditAdded, UnsafeUnwrapWebhookEventTypeCreditAutoTopUpFailed, UnsafeUnwrapWebhookEventTypeCreditAutoTopUpSucceeded, UnsafeUnwrapWebhookEventTypeCreditBalanceLow, UnsafeUnwrapWebhookEventTypeCreditDeducted, UnsafeUnwrapWebhookEventTypeCreditExpired, UnsafeUnwrapWebhookEventTypeCreditManualAdjustment, UnsafeUnwrapWebhookEventTypeCreditOverageCharged, UnsafeUnwrapWebhookEventTypeCreditOverageReset, UnsafeUnwrapWebhookEventTypeCreditRolledOver, UnsafeUnwrapWebhookEventTypeCreditRolloverForfeited, UnsafeUnwrapWebhookEventTypeDisputeAccepted, UnsafeUnwrapWebhookEventTypeDisputeCancelled, UnsafeUnwrapWebhookEventTypeDisputeChallenged, UnsafeUnwrapWebhookEventTypeDisputeExpired, UnsafeUnwrapWebhookEventTypeDisputeLost, UnsafeUnwrapWebhookEventTypeDisputeOpened, UnsafeUnwrapWebhookEventTypeDisputeWon, UnsafeUnwrapWebhookEventTypeDunningRecovered, UnsafeUnwrapWebhookEventTypeDunningStarted, UnsafeUnwrapWebhookEventTypeEntitlementGrantCreated, UnsafeUnwrapWebhookEventTypeEntitlementGrantDelivered, UnsafeUnwrapWebhookEventTypeEntitlementGrantFailed, UnsafeUnwrapWebhookEventTypeEntitlementGrantRevoked, UnsafeUnwrapWebhookEventTypeInvoiceFinalized, UnsafeUnwrapWebhookEventTypeInvoiceMarkedUncollectable, UnsafeUnwrapWebhookEventTypeInvoicePaid, UnsafeUnwrapWebhookEventTypeInvoicePastDue, UnsafeUnwrapWebhookEventTypeInvoicePaymentFailed, UnsafeUnwrapWebhookEventTypeInvoiceReopened, UnsafeUnwrapWebhookEventTypeInvoiceSent, UnsafeUnwrapWebhookEventTypeInvoiceVoided, UnsafeUnwrapWebhookEventTypeLicenseKeyCreated, UnsafeUnwrapWebhookEventTypePaymentCancelled, UnsafeUnwrapWebhookEventTypePaymentFailed, UnsafeUnwrapWebhookEventTypePaymentProcessing, UnsafeUnwrapWebhookEventTypePaymentSucceeded, UnsafeUnwrapWebhookEventTypePayoutCreated, UnsafeUnwrapWebhookEventTypePayoutFailed, UnsafeUnwrapWebhookEventTypePayoutInProgress, UnsafeUnwrapWebhookEventTypePayoutOnHold, UnsafeUnwrapWebhookEventTypePayoutSuccess, UnsafeUnwrapWebhookEventTypeRefundFailed, UnsafeUnwrapWebhookEventTypeRefundSucceeded, UnsafeUnwrapWebhookEventTypeSubscriptionActive, UnsafeUnwrapWebhookEventTypeSubscriptionCancelled, UnsafeUnwrapWebhookEventTypeSubscriptionExpired, UnsafeUnwrapWebhookEventTypeSubscriptionFailed, UnsafeUnwrapWebhookEventTypeSubscriptionOnHold, UnsafeUnwrapWebhookEventTypeSubscriptionPastDue, UnsafeUnwrapWebhookEventTypeSubscriptionPaused, UnsafeUnwrapWebhookEventTypeSubscriptionPaymentMethodInactive, UnsafeUnwrapWebhookEventTypeSubscriptionPlanChanged, UnsafeUnwrapWebhookEventTypeSubscriptionRenewed, UnsafeUnwrapWebhookEventTypeSubscriptionUnpaused, UnsafeUnwrapWebhookEventTypeSubscriptionUpdatePaymentMethod, UnsafeUnwrapWebhookEventTypeSubscriptionUpdated:
		return true
	}
	return false
}

type UnwrapWebhookEvent struct {
	// The business identifier
	BusinessID string `json:"business_id" api:"required"`
	// This field can have the runtime type of
	// [AbandonedCheckoutDetectedWebhookEventData],
	// [AbandonedCheckoutRecoveredWebhookEventData],
	// [CheckoutSessionBlockedWebhookEventData], [CreditLedgerEntry],
	// [CreditAutoTopUpFailedWebhookEventData],
	// [CreditAutoTopUpSucceededWebhookEventData], [CreditBalanceLowWebhookEventData],
	// [Dispute], [DunningRecoveredWebhookEventData], [DunningStartedWebhookEventData],
	// [EntitlementGrant], [Invoice], [LicenseKey], [Payment],
	// [PayoutCreatedWebhookEventData], [PayoutFailedWebhookEventData],
	// [PayoutInProgressWebhookEventData], [PayoutOnHoldWebhookEventData],
	// [PayoutSuccessWebhookEventData], [Refund], [SubscriptionActiveWebhookEventData],
	// [SubscriptionCancelledWebhookEventData], [SubscriptionExpiredWebhookEventData],
	// [SubscriptionFailedWebhookEventData], [SubscriptionOnHoldWebhookEventData],
	// [SubscriptionPastDueWebhookEventData], [SubscriptionPausedWebhookEventData],
	// [SubscriptionPaymentMethodInactiveWebhookEventData],
	// [SubscriptionPlanChangedWebhookEventData],
	// [SubscriptionRenewedWebhookEventData], [SubscriptionUnpausedWebhookEventData],
	// [SubscriptionUpdatePaymentMethodWebhookEventData],
	// [SubscriptionUpdatedWebhookEventData].
	Data interface{} `json:"data" api:"required"`
	// The timestamp of when the event occurred
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The event type
	Type  UnwrapWebhookEventType `json:"type" api:"required"`
	JSON  unwrapWebhookEventJSON `json:"-"`
	union UnwrapWebhookEventUnion
}

// unwrapWebhookEventJSON contains the JSON metadata for the struct
// [UnwrapWebhookEvent]
type unwrapWebhookEventJSON struct {
	BusinessID  apijson.Field
	Data        apijson.Field
	Timestamp   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r unwrapWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r *UnwrapWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	*r = UnwrapWebhookEvent{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [UnwrapWebhookEventUnion] interface which you can cast to the
// specific types for more type safety.
//
// Possible runtime types of the union are [AbandonedCheckoutDetectedWebhookEvent],
// [AbandonedCheckoutRecoveredWebhookEvent], [CheckoutSessionBlockedWebhookEvent],
// [CreditAddedWebhookEvent], [CreditAutoTopUpFailedWebhookEvent],
// [CreditAutoTopUpSucceededWebhookEvent], [CreditBalanceLowWebhookEvent],
// [CreditDeductedWebhookEvent], [CreditExpiredWebhookEvent],
// [CreditManualAdjustmentWebhookEvent], [CreditOverageChargedWebhookEvent],
// [CreditOverageResetWebhookEvent], [CreditRolledOverWebhookEvent],
// [CreditRolloverForfeitedWebhookEvent], [DisputeAcceptedWebhookEvent],
// [DisputeCancelledWebhookEvent], [DisputeChallengedWebhookEvent],
// [DisputeExpiredWebhookEvent], [DisputeLostWebhookEvent],
// [DisputeOpenedWebhookEvent], [DisputeWonWebhookEvent],
// [DunningRecoveredWebhookEvent], [DunningStartedWebhookEvent],
// [EntitlementGrantCreatedWebhookEvent], [EntitlementGrantDeliveredWebhookEvent],
// [EntitlementGrantFailedWebhookEvent], [EntitlementGrantRevokedWebhookEvent],
// [InvoiceFinalizedWebhookEvent], [InvoiceMarkedUncollectableWebhookEvent],
// [InvoicePaidWebhookEvent], [InvoicePastDueWebhookEvent],
// [InvoicePaymentFailedWebhookEvent], [InvoiceReopenedWebhookEvent],
// [InvoiceSentWebhookEvent], [InvoiceVoidedWebhookEvent],
// [LicenseKeyCreatedWebhookEvent], [PaymentCancelledWebhookEvent],
// [PaymentFailedWebhookEvent], [PaymentProcessingWebhookEvent],
// [PaymentSucceededWebhookEvent], [PayoutCreatedWebhookEvent],
// [PayoutFailedWebhookEvent], [PayoutInProgressWebhookEvent],
// [PayoutOnHoldWebhookEvent], [PayoutSuccessWebhookEvent],
// [RefundFailedWebhookEvent], [RefundSucceededWebhookEvent],
// [SubscriptionActiveWebhookEvent], [SubscriptionCancelledWebhookEvent],
// [SubscriptionExpiredWebhookEvent], [SubscriptionFailedWebhookEvent],
// [SubscriptionOnHoldWebhookEvent], [SubscriptionPastDueWebhookEvent],
// [SubscriptionPausedWebhookEvent],
// [SubscriptionPaymentMethodInactiveWebhookEvent],
// [SubscriptionPlanChangedWebhookEvent], [SubscriptionRenewedWebhookEvent],
// [SubscriptionUnpausedWebhookEvent],
// [SubscriptionUpdatePaymentMethodWebhookEvent],
// [SubscriptionUpdatedWebhookEvent].
func (r UnwrapWebhookEvent) AsUnion() UnwrapWebhookEventUnion {
	return r.union
}

// Union satisfied by [AbandonedCheckoutDetectedWebhookEvent],
// [AbandonedCheckoutRecoveredWebhookEvent], [CheckoutSessionBlockedWebhookEvent],
// [CreditAddedWebhookEvent], [CreditAutoTopUpFailedWebhookEvent],
// [CreditAutoTopUpSucceededWebhookEvent], [CreditBalanceLowWebhookEvent],
// [CreditDeductedWebhookEvent], [CreditExpiredWebhookEvent],
// [CreditManualAdjustmentWebhookEvent], [CreditOverageChargedWebhookEvent],
// [CreditOverageResetWebhookEvent], [CreditRolledOverWebhookEvent],
// [CreditRolloverForfeitedWebhookEvent], [DisputeAcceptedWebhookEvent],
// [DisputeCancelledWebhookEvent], [DisputeChallengedWebhookEvent],
// [DisputeExpiredWebhookEvent], [DisputeLostWebhookEvent],
// [DisputeOpenedWebhookEvent], [DisputeWonWebhookEvent],
// [DunningRecoveredWebhookEvent], [DunningStartedWebhookEvent],
// [EntitlementGrantCreatedWebhookEvent], [EntitlementGrantDeliveredWebhookEvent],
// [EntitlementGrantFailedWebhookEvent], [EntitlementGrantRevokedWebhookEvent],
// [InvoiceFinalizedWebhookEvent], [InvoiceMarkedUncollectableWebhookEvent],
// [InvoicePaidWebhookEvent], [InvoicePastDueWebhookEvent],
// [InvoicePaymentFailedWebhookEvent], [InvoiceReopenedWebhookEvent],
// [InvoiceSentWebhookEvent], [InvoiceVoidedWebhookEvent],
// [LicenseKeyCreatedWebhookEvent], [PaymentCancelledWebhookEvent],
// [PaymentFailedWebhookEvent], [PaymentProcessingWebhookEvent],
// [PaymentSucceededWebhookEvent], [PayoutCreatedWebhookEvent],
// [PayoutFailedWebhookEvent], [PayoutInProgressWebhookEvent],
// [PayoutOnHoldWebhookEvent], [PayoutSuccessWebhookEvent],
// [RefundFailedWebhookEvent], [RefundSucceededWebhookEvent],
// [SubscriptionActiveWebhookEvent], [SubscriptionCancelledWebhookEvent],
// [SubscriptionExpiredWebhookEvent], [SubscriptionFailedWebhookEvent],
// [SubscriptionOnHoldWebhookEvent], [SubscriptionPastDueWebhookEvent],
// [SubscriptionPausedWebhookEvent],
// [SubscriptionPaymentMethodInactiveWebhookEvent],
// [SubscriptionPlanChangedWebhookEvent], [SubscriptionRenewedWebhookEvent],
// [SubscriptionUnpausedWebhookEvent],
// [SubscriptionUpdatePaymentMethodWebhookEvent] or
// [SubscriptionUpdatedWebhookEvent].
type UnwrapWebhookEventUnion interface {
	implementsUnwrapWebhookEvent()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*UnwrapWebhookEventUnion)(nil)).Elem(),
		"type",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(AbandonedCheckoutDetectedWebhookEvent{}),
			DiscriminatorValue: "abandoned_checkout.detected",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(AbandonedCheckoutRecoveredWebhookEvent{}),
			DiscriminatorValue: "abandoned_checkout.recovered",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CheckoutSessionBlockedWebhookEvent{}),
			DiscriminatorValue: "checkout_session.blocked",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditAddedWebhookEvent{}),
			DiscriminatorValue: "credit.added",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditAutoTopUpFailedWebhookEvent{}),
			DiscriminatorValue: "credit.auto_top_up.failed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditAutoTopUpSucceededWebhookEvent{}),
			DiscriminatorValue: "credit.auto_top_up.succeeded",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditBalanceLowWebhookEvent{}),
			DiscriminatorValue: "credit.balance_low",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditDeductedWebhookEvent{}),
			DiscriminatorValue: "credit.deducted",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditExpiredWebhookEvent{}),
			DiscriminatorValue: "credit.expired",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditManualAdjustmentWebhookEvent{}),
			DiscriminatorValue: "credit.manual_adjustment",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditOverageChargedWebhookEvent{}),
			DiscriminatorValue: "credit.overage_charged",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditOverageResetWebhookEvent{}),
			DiscriminatorValue: "credit.overage_reset",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditRolledOverWebhookEvent{}),
			DiscriminatorValue: "credit.rolled_over",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditRolloverForfeitedWebhookEvent{}),
			DiscriminatorValue: "credit.rollover_forfeited",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DisputeAcceptedWebhookEvent{}),
			DiscriminatorValue: "dispute.accepted",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DisputeCancelledWebhookEvent{}),
			DiscriminatorValue: "dispute.cancelled",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DisputeChallengedWebhookEvent{}),
			DiscriminatorValue: "dispute.challenged",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DisputeExpiredWebhookEvent{}),
			DiscriminatorValue: "dispute.expired",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DisputeLostWebhookEvent{}),
			DiscriminatorValue: "dispute.lost",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DisputeOpenedWebhookEvent{}),
			DiscriminatorValue: "dispute.opened",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DisputeWonWebhookEvent{}),
			DiscriminatorValue: "dispute.won",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DunningRecoveredWebhookEvent{}),
			DiscriminatorValue: "dunning.recovered",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DunningStartedWebhookEvent{}),
			DiscriminatorValue: "dunning.started",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(EntitlementGrantCreatedWebhookEvent{}),
			DiscriminatorValue: "entitlement_grant.created",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(EntitlementGrantDeliveredWebhookEvent{}),
			DiscriminatorValue: "entitlement_grant.delivered",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(EntitlementGrantFailedWebhookEvent{}),
			DiscriminatorValue: "entitlement_grant.failed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(EntitlementGrantRevokedWebhookEvent{}),
			DiscriminatorValue: "entitlement_grant.revoked",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(InvoiceFinalizedWebhookEvent{}),
			DiscriminatorValue: "invoice.finalized",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(InvoiceMarkedUncollectableWebhookEvent{}),
			DiscriminatorValue: "invoice.marked_uncollectable",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(InvoicePaidWebhookEvent{}),
			DiscriminatorValue: "invoice.paid",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(InvoicePastDueWebhookEvent{}),
			DiscriminatorValue: "invoice.past_due",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(InvoicePaymentFailedWebhookEvent{}),
			DiscriminatorValue: "invoice.payment_failed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(InvoiceReopenedWebhookEvent{}),
			DiscriminatorValue: "invoice.reopened",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(InvoiceSentWebhookEvent{}),
			DiscriminatorValue: "invoice.sent",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(InvoiceVoidedWebhookEvent{}),
			DiscriminatorValue: "invoice.voided",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(LicenseKeyCreatedWebhookEvent{}),
			DiscriminatorValue: "license_key.created",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PaymentCancelledWebhookEvent{}),
			DiscriminatorValue: "payment.cancelled",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PaymentFailedWebhookEvent{}),
			DiscriminatorValue: "payment.failed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PaymentProcessingWebhookEvent{}),
			DiscriminatorValue: "payment.processing",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PaymentSucceededWebhookEvent{}),
			DiscriminatorValue: "payment.succeeded",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PayoutCreatedWebhookEvent{}),
			DiscriminatorValue: "payout.created",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PayoutFailedWebhookEvent{}),
			DiscriminatorValue: "payout.failed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PayoutInProgressWebhookEvent{}),
			DiscriminatorValue: "payout.in_progress",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PayoutOnHoldWebhookEvent{}),
			DiscriminatorValue: "payout.on_hold",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(PayoutSuccessWebhookEvent{}),
			DiscriminatorValue: "payout.success",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(RefundFailedWebhookEvent{}),
			DiscriminatorValue: "refund.failed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(RefundSucceededWebhookEvent{}),
			DiscriminatorValue: "refund.succeeded",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionActiveWebhookEvent{}),
			DiscriminatorValue: "subscription.active",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionCancelledWebhookEvent{}),
			DiscriminatorValue: "subscription.cancelled",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionExpiredWebhookEvent{}),
			DiscriminatorValue: "subscription.expired",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionFailedWebhookEvent{}),
			DiscriminatorValue: "subscription.failed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionOnHoldWebhookEvent{}),
			DiscriminatorValue: "subscription.on_hold",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionPastDueWebhookEvent{}),
			DiscriminatorValue: "subscription.past_due",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionPausedWebhookEvent{}),
			DiscriminatorValue: "subscription.paused",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionPaymentMethodInactiveWebhookEvent{}),
			DiscriminatorValue: "subscription.payment_method_inactive",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionPlanChangedWebhookEvent{}),
			DiscriminatorValue: "subscription.plan_changed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionRenewedWebhookEvent{}),
			DiscriminatorValue: "subscription.renewed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionUnpausedWebhookEvent{}),
			DiscriminatorValue: "subscription.unpaused",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionUpdatePaymentMethodWebhookEvent{}),
			DiscriminatorValue: "subscription.update_payment_method",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(SubscriptionUpdatedWebhookEvent{}),
			DiscriminatorValue: "subscription.updated",
		},
	)
}

// The event type
type UnwrapWebhookEventType string

const (
	UnwrapWebhookEventTypeAbandonedCheckoutDetected         UnwrapWebhookEventType = "abandoned_checkout.detected"
	UnwrapWebhookEventTypeAbandonedCheckoutRecovered        UnwrapWebhookEventType = "abandoned_checkout.recovered"
	UnwrapWebhookEventTypeCheckoutSessionBlocked            UnwrapWebhookEventType = "checkout_session.blocked"
	UnwrapWebhookEventTypeCreditAdded                       UnwrapWebhookEventType = "credit.added"
	UnwrapWebhookEventTypeCreditAutoTopUpFailed             UnwrapWebhookEventType = "credit.auto_top_up.failed"
	UnwrapWebhookEventTypeCreditAutoTopUpSucceeded          UnwrapWebhookEventType = "credit.auto_top_up.succeeded"
	UnwrapWebhookEventTypeCreditBalanceLow                  UnwrapWebhookEventType = "credit.balance_low"
	UnwrapWebhookEventTypeCreditDeducted                    UnwrapWebhookEventType = "credit.deducted"
	UnwrapWebhookEventTypeCreditExpired                     UnwrapWebhookEventType = "credit.expired"
	UnwrapWebhookEventTypeCreditManualAdjustment            UnwrapWebhookEventType = "credit.manual_adjustment"
	UnwrapWebhookEventTypeCreditOverageCharged              UnwrapWebhookEventType = "credit.overage_charged"
	UnwrapWebhookEventTypeCreditOverageReset                UnwrapWebhookEventType = "credit.overage_reset"
	UnwrapWebhookEventTypeCreditRolledOver                  UnwrapWebhookEventType = "credit.rolled_over"
	UnwrapWebhookEventTypeCreditRolloverForfeited           UnwrapWebhookEventType = "credit.rollover_forfeited"
	UnwrapWebhookEventTypeDisputeAccepted                   UnwrapWebhookEventType = "dispute.accepted"
	UnwrapWebhookEventTypeDisputeCancelled                  UnwrapWebhookEventType = "dispute.cancelled"
	UnwrapWebhookEventTypeDisputeChallenged                 UnwrapWebhookEventType = "dispute.challenged"
	UnwrapWebhookEventTypeDisputeExpired                    UnwrapWebhookEventType = "dispute.expired"
	UnwrapWebhookEventTypeDisputeLost                       UnwrapWebhookEventType = "dispute.lost"
	UnwrapWebhookEventTypeDisputeOpened                     UnwrapWebhookEventType = "dispute.opened"
	UnwrapWebhookEventTypeDisputeWon                        UnwrapWebhookEventType = "dispute.won"
	UnwrapWebhookEventTypeDunningRecovered                  UnwrapWebhookEventType = "dunning.recovered"
	UnwrapWebhookEventTypeDunningStarted                    UnwrapWebhookEventType = "dunning.started"
	UnwrapWebhookEventTypeEntitlementGrantCreated           UnwrapWebhookEventType = "entitlement_grant.created"
	UnwrapWebhookEventTypeEntitlementGrantDelivered         UnwrapWebhookEventType = "entitlement_grant.delivered"
	UnwrapWebhookEventTypeEntitlementGrantFailed            UnwrapWebhookEventType = "entitlement_grant.failed"
	UnwrapWebhookEventTypeEntitlementGrantRevoked           UnwrapWebhookEventType = "entitlement_grant.revoked"
	UnwrapWebhookEventTypeInvoiceFinalized                  UnwrapWebhookEventType = "invoice.finalized"
	UnwrapWebhookEventTypeInvoiceMarkedUncollectable        UnwrapWebhookEventType = "invoice.marked_uncollectable"
	UnwrapWebhookEventTypeInvoicePaid                       UnwrapWebhookEventType = "invoice.paid"
	UnwrapWebhookEventTypeInvoicePastDue                    UnwrapWebhookEventType = "invoice.past_due"
	UnwrapWebhookEventTypeInvoicePaymentFailed              UnwrapWebhookEventType = "invoice.payment_failed"
	UnwrapWebhookEventTypeInvoiceReopened                   UnwrapWebhookEventType = "invoice.reopened"
	UnwrapWebhookEventTypeInvoiceSent                       UnwrapWebhookEventType = "invoice.sent"
	UnwrapWebhookEventTypeInvoiceVoided                     UnwrapWebhookEventType = "invoice.voided"
	UnwrapWebhookEventTypeLicenseKeyCreated                 UnwrapWebhookEventType = "license_key.created"
	UnwrapWebhookEventTypePaymentCancelled                  UnwrapWebhookEventType = "payment.cancelled"
	UnwrapWebhookEventTypePaymentFailed                     UnwrapWebhookEventType = "payment.failed"
	UnwrapWebhookEventTypePaymentProcessing                 UnwrapWebhookEventType = "payment.processing"
	UnwrapWebhookEventTypePaymentSucceeded                  UnwrapWebhookEventType = "payment.succeeded"
	UnwrapWebhookEventTypePayoutCreated                     UnwrapWebhookEventType = "payout.created"
	UnwrapWebhookEventTypePayoutFailed                      UnwrapWebhookEventType = "payout.failed"
	UnwrapWebhookEventTypePayoutInProgress                  UnwrapWebhookEventType = "payout.in_progress"
	UnwrapWebhookEventTypePayoutOnHold                      UnwrapWebhookEventType = "payout.on_hold"
	UnwrapWebhookEventTypePayoutSuccess                     UnwrapWebhookEventType = "payout.success"
	UnwrapWebhookEventTypeRefundFailed                      UnwrapWebhookEventType = "refund.failed"
	UnwrapWebhookEventTypeRefundSucceeded                   UnwrapWebhookEventType = "refund.succeeded"
	UnwrapWebhookEventTypeSubscriptionActive                UnwrapWebhookEventType = "subscription.active"
	UnwrapWebhookEventTypeSubscriptionCancelled             UnwrapWebhookEventType = "subscription.cancelled"
	UnwrapWebhookEventTypeSubscriptionExpired               UnwrapWebhookEventType = "subscription.expired"
	UnwrapWebhookEventTypeSubscriptionFailed                UnwrapWebhookEventType = "subscription.failed"
	UnwrapWebhookEventTypeSubscriptionOnHold                UnwrapWebhookEventType = "subscription.on_hold"
	UnwrapWebhookEventTypeSubscriptionPastDue               UnwrapWebhookEventType = "subscription.past_due"
	UnwrapWebhookEventTypeSubscriptionPaused                UnwrapWebhookEventType = "subscription.paused"
	UnwrapWebhookEventTypeSubscriptionPaymentMethodInactive UnwrapWebhookEventType = "subscription.payment_method_inactive"
	UnwrapWebhookEventTypeSubscriptionPlanChanged           UnwrapWebhookEventType = "subscription.plan_changed"
	UnwrapWebhookEventTypeSubscriptionRenewed               UnwrapWebhookEventType = "subscription.renewed"
	UnwrapWebhookEventTypeSubscriptionUnpaused              UnwrapWebhookEventType = "subscription.unpaused"
	UnwrapWebhookEventTypeSubscriptionUpdatePaymentMethod   UnwrapWebhookEventType = "subscription.update_payment_method"
	UnwrapWebhookEventTypeSubscriptionUpdated               UnwrapWebhookEventType = "subscription.updated"
)

func (r UnwrapWebhookEventType) IsKnown() bool {
	switch r {
	case UnwrapWebhookEventTypeAbandonedCheckoutDetected, UnwrapWebhookEventTypeAbandonedCheckoutRecovered, UnwrapWebhookEventTypeCheckoutSessionBlocked, UnwrapWebhookEventTypeCreditAdded, UnwrapWebhookEventTypeCreditAutoTopUpFailed, UnwrapWebhookEventTypeCreditAutoTopUpSucceeded, UnwrapWebhookEventTypeCreditBalanceLow, UnwrapWebhookEventTypeCreditDeducted, UnwrapWebhookEventTypeCreditExpired, UnwrapWebhookEventTypeCreditManualAdjustment, UnwrapWebhookEventTypeCreditOverageCharged, UnwrapWebhookEventTypeCreditOverageReset, UnwrapWebhookEventTypeCreditRolledOver, UnwrapWebhookEventTypeCreditRolloverForfeited, UnwrapWebhookEventTypeDisputeAccepted, UnwrapWebhookEventTypeDisputeCancelled, UnwrapWebhookEventTypeDisputeChallenged, UnwrapWebhookEventTypeDisputeExpired, UnwrapWebhookEventTypeDisputeLost, UnwrapWebhookEventTypeDisputeOpened, UnwrapWebhookEventTypeDisputeWon, UnwrapWebhookEventTypeDunningRecovered, UnwrapWebhookEventTypeDunningStarted, UnwrapWebhookEventTypeEntitlementGrantCreated, UnwrapWebhookEventTypeEntitlementGrantDelivered, UnwrapWebhookEventTypeEntitlementGrantFailed, UnwrapWebhookEventTypeEntitlementGrantRevoked, UnwrapWebhookEventTypeInvoiceFinalized, UnwrapWebhookEventTypeInvoiceMarkedUncollectable, UnwrapWebhookEventTypeInvoicePaid, UnwrapWebhookEventTypeInvoicePastDue, UnwrapWebhookEventTypeInvoicePaymentFailed, UnwrapWebhookEventTypeInvoiceReopened, UnwrapWebhookEventTypeInvoiceSent, UnwrapWebhookEventTypeInvoiceVoided, UnwrapWebhookEventTypeLicenseKeyCreated, UnwrapWebhookEventTypePaymentCancelled, UnwrapWebhookEventTypePaymentFailed, UnwrapWebhookEventTypePaymentProcessing, UnwrapWebhookEventTypePaymentSucceeded, UnwrapWebhookEventTypePayoutCreated, UnwrapWebhookEventTypePayoutFailed, UnwrapWebhookEventTypePayoutInProgress, UnwrapWebhookEventTypePayoutOnHold, UnwrapWebhookEventTypePayoutSuccess, UnwrapWebhookEventTypeRefundFailed, UnwrapWebhookEventTypeRefundSucceeded, UnwrapWebhookEventTypeSubscriptionActive, UnwrapWebhookEventTypeSubscriptionCancelled, UnwrapWebhookEventTypeSubscriptionExpired, UnwrapWebhookEventTypeSubscriptionFailed, UnwrapWebhookEventTypeSubscriptionOnHold, UnwrapWebhookEventTypeSubscriptionPastDue, UnwrapWebhookEventTypeSubscriptionPaused, UnwrapWebhookEventTypeSubscriptionPaymentMethodInactive, UnwrapWebhookEventTypeSubscriptionPlanChanged, UnwrapWebhookEventTypeSubscriptionRenewed, UnwrapWebhookEventTypeSubscriptionUnpaused, UnwrapWebhookEventTypeSubscriptionUpdatePaymentMethod, UnwrapWebhookEventTypeSubscriptionUpdated:
		return true
	}
	return false
}

type WebhookNewParams struct {
	// Url of the webhook
	URL         param.Field[string] `json:"url" api:"required"`
	Description param.Field[string] `json:"description"`
	// Create the webhook in a disabled state.
	//
	// Default is false
	Disabled param.Field[bool] `json:"disabled"`
	// Filter events to the webhook.
	//
	// Webhook event will only be sent for events in the list.
	FilterTypes param.Field[[]WebhookEventType] `json:"filter_types"`
	// Custom headers to be passed
	Headers param.Field[map[string]string] `json:"headers" format:"password"`
	// The request's idempotency key
	IdempotencyKey param.Field[string] `json:"idempotency_key"`
	// Metadata to be passed to the webhook Defaut is {}
	Metadata  param.Field[map[string]string] `json:"metadata"`
	RateLimit param.Field[int64]             `json:"rate_limit"`
}

func (r WebhookNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type WebhookUpdateParams struct {
	// Description of the webhook
	Description param.Field[string] `json:"description"`
	// To Disable the endpoint, set it to true.
	Disabled param.Field[bool] `json:"disabled"`
	// Filter events to the endpoint.
	//
	// Webhook event will only be sent for events in the list.
	FilterTypes param.Field[[]WebhookEventType] `json:"filter_types"`
	// Metadata
	Metadata param.Field[map[string]string] `json:"metadata"`
	// Rate limit
	RateLimit param.Field[int64] `json:"rate_limit"`
	// Url endpoint
	URL param.Field[string] `json:"url"`
}

func (r WebhookUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type WebhookListParams struct {
	// The iterator returned from a prior invocation
	Iterator param.Field[string] `query:"iterator"`
	// Limit the number of returned items
	Limit param.Field[int64] `query:"limit"`
}

// URLQuery serializes [WebhookListParams]'s query parameters as `url.Values`.
func (r WebhookListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
