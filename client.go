// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dodopayments

import (
	"context"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/dodopayments/dodopayments-go/internal/requestconfig"
	"github.com/dodopayments/dodopayments-go/option"
)

// Client creates a struct with services and top level methods that help with
// interacting with the Dodo Payments API. You should not instantiate this client
// directly, and instead use the [NewClient] method instead.
type Client struct {
	Options             []option.RequestOption
	CheckoutSessions    *CheckoutSessionService
	Payments            *PaymentService
	Subscriptions       *SubscriptionService
	Invoices            *InvoiceService
	Licenses            *LicenseService
	LicenseKeys         *LicenseKeyService
	LicenseKeyInstances *LicenseKeyInstanceService
	Customers           *CustomerService
	Blocklist           *BlocklistService
	Refunds             *RefundService
	Disputes            *DisputeService
	Payouts             *PayoutService
	Products            *ProductService
	Misc                *MiscService
	Discounts           *DiscountService
	UpsellFunnels       *UpsellFunnelService
	UpsellJourneys      *UpsellJourneyService
	Addons              *AddonService
	Brands              *BrandService
	Webhooks            *WebhookService
	WebhookEvents       *WebhookEventService
	UsageEvents         *UsageEventService
	Meters              *MeterService
	Balances            *BalanceService
	CreditEntitlements  *CreditEntitlementService
	Entitlements        *EntitlementService
	ProductCollections  *ProductCollectionService
	Moderation          *ModerationService
	AppInstallation     *AppInstallationService
	AuditLogs           *AuditLogService
	SecurityHistory     *SecurityHistoryService
	Me                  *MeService
	WorkloadIdentity    *WorkloadIdentityService
}

// DefaultClientOptions read from the environment (DODO_PAYMENTS_API_KEY,
// DODO_PAYMENTS_WEBHOOK_KEY, DODO_PAYMENTS_BASE_URL). This should be used to
// initialize new clients.
func DefaultClientOptions() []option.RequestOption {
	defaults := []option.RequestOption{option.WithHTTPClient(defaultHTTPClient()), option.WithEnvironmentLiveMode()}
	if o, ok := os.LookupEnv("DODO_PAYMENTS_BASE_URL"); ok {
		defaults = append(defaults, option.WithBaseURL(o))
	}
	if o, ok := os.LookupEnv("DODO_PAYMENTS_API_KEY"); ok {
		defaults = append(defaults, option.WithBearerToken(o))
	}
	if o, ok := os.LookupEnv("DODO_PAYMENTS_WEBHOOK_KEY"); ok {
		defaults = append(defaults, option.WithWebhookKey(o))
	}
	defaults = append(defaults, requestconfig.WithWorkloadIdentityFromEnvironment())
	if o, ok := os.LookupEnv("DODO_PAYMENTS_CUSTOM_HEADERS"); ok {
		for _, line := range strings.Split(o, "\n") {
			colon := strings.Index(line, ":")
			if colon >= 0 {
				defaults = append(defaults, option.WithHeader(strings.TrimSpace(line[:colon]), strings.TrimSpace(line[colon+1:])))
			}
		}
	}
	return defaults
}

// NewClient generates a new client with the default option read from the
// environment (DODO_PAYMENTS_API_KEY, DODO_PAYMENTS_WEBHOOK_KEY,
// DODO_PAYMENTS_BASE_URL). The option passed in as arguments are applied after
// these default arguments, and all option will be passed down to the services and
// requests that this client makes.
func NewClient(opts ...option.RequestOption) (r *Client) {
	opts = append(DefaultClientOptions(), opts...)

	r = &Client{Options: opts}

	r.CheckoutSessions = NewCheckoutSessionService(opts...)
	r.Payments = NewPaymentService(opts...)
	r.Subscriptions = NewSubscriptionService(opts...)
	r.Invoices = NewInvoiceService(opts...)
	r.Licenses = NewLicenseService(opts...)
	r.LicenseKeys = NewLicenseKeyService(opts...)
	r.LicenseKeyInstances = NewLicenseKeyInstanceService(opts...)
	r.Customers = NewCustomerService(opts...)
	r.Blocklist = NewBlocklistService(opts...)
	r.Refunds = NewRefundService(opts...)
	r.Disputes = NewDisputeService(opts...)
	r.Payouts = NewPayoutService(opts...)
	r.Products = NewProductService(opts...)
	r.Misc = NewMiscService(opts...)
	r.Discounts = NewDiscountService(opts...)
	r.UpsellFunnels = NewUpsellFunnelService(opts...)
	r.UpsellJourneys = NewUpsellJourneyService(opts...)
	r.Addons = NewAddonService(opts...)
	r.Brands = NewBrandService(opts...)
	r.Webhooks = NewWebhookService(opts...)
	r.WebhookEvents = NewWebhookEventService(opts...)
	r.UsageEvents = NewUsageEventService(opts...)
	r.Meters = NewMeterService(opts...)
	r.Balances = NewBalanceService(opts...)
	r.CreditEntitlements = NewCreditEntitlementService(opts...)
	r.Entitlements = NewEntitlementService(opts...)
	r.ProductCollections = NewProductCollectionService(opts...)
	r.Moderation = NewModerationService(opts...)
	r.AppInstallation = NewAppInstallationService(opts...)
	r.AuditLogs = NewAuditLogService(opts...)
	r.SecurityHistory = NewSecurityHistoryService(opts...)
	r.Me = NewMeService(opts...)
	r.WorkloadIdentity = NewWorkloadIdentityService(opts...)

	return
}

// Execute makes a request with the given context, method, URL, request params,
// response, and request options. This is useful for hitting undocumented endpoints
// while retaining the base URL, auth, retries, and other options from the client.
//
// If a byte slice or an [io.Reader] is supplied to params, it will be used as-is
// for the request body.
//
// The params is by default serialized into the body using [encoding/json]. If your
// type implements a MarshalJSON function, it will be used instead to serialize the
// request. If a URLQuery method is implemented, the returned [url.Values] will be
// used as query strings to the url.
//
// If your params struct uses [param.Field], you must provide either [MarshalJSON],
// [URLQuery], and/or [MarshalForm] functions. It is undefined behavior to use a
// struct uses [param.Field] without specifying how it is serialized.
//
// Any "…Params" object defined in this library can be used as the request
// argument. Note that 'path' arguments will not be forwarded into the url.
//
// The response body will be deserialized into the res variable, depending on its
// type:
//
//   - A pointer to a [*http.Response] is populated by the raw response.
//   - A pointer to a byte array will be populated with the contents of the request
//     body.
//   - A pointer to any other type uses this library's default JSON decoding, which
//     respects UnmarshalJSON if it is defined on the type.
//   - A nil value will not read the response body.
//
// For even greater flexibility, see [option.WithResponseInto] and
// [option.WithResponseBodyInto].
func (r *Client) Execute(ctx context.Context, method string, path string, params interface{}, res interface{}, opts ...option.RequestOption) error {
	opts = slices.Concat(r.Options, opts)
	return requestconfig.ExecuteNewRequest(ctx, method, path, params, res, opts...)
}

// Get makes a GET request with the given URL, params, and optionally deserializes
// to a response. See [Execute] documentation on the params and response.
func (r *Client) Get(ctx context.Context, path string, params interface{}, res interface{}, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodGet, path, params, res, opts...)
}

// Post makes a POST request with the given URL, params, and optionally
// deserializes to a response. See [Execute] documentation on the params and
// response.
func (r *Client) Post(ctx context.Context, path string, params interface{}, res interface{}, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodPost, path, params, res, opts...)
}

// Put makes a PUT request with the given URL, params, and optionally deserializes
// to a response. See [Execute] documentation on the params and response.
func (r *Client) Put(ctx context.Context, path string, params interface{}, res interface{}, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodPut, path, params, res, opts...)
}

// Patch makes a PATCH request with the given URL, params, and optionally
// deserializes to a response. See [Execute] documentation on the params and
// response.
func (r *Client) Patch(ctx context.Context, path string, params interface{}, res interface{}, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodPatch, path, params, res, opts...)
}

// Delete makes a DELETE request with the given URL, params, and optionally
// deserializes to a response. See [Execute] documentation on the params and
// response.
func (r *Client) Delete(ctx context.Context, path string, params interface{}, res interface{}, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodDelete, path, params, res, opts...)
}
