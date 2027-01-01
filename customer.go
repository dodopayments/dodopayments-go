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

// CustomerService contains methods and other services that help with interacting
// with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCustomerService] method instead.
type CustomerService struct {
	Options        []option.RequestOption
	CustomerPortal *CustomerCustomerPortalService
	Wallets        *CustomerWalletService
	Emails         *CustomerEmailService
}

// NewCustomerService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewCustomerService(opts ...option.RequestOption) (r *CustomerService) {
	r = &CustomerService{}
	r.Options = opts
	r.CustomerPortal = NewCustomerCustomerPortalService(opts...)
	r.Wallets = NewCustomerWalletService(opts...)
	r.Emails = NewCustomerEmailService(opts...)
	return
}

func (r *CustomerService) New(ctx context.Context, body CustomerNewParams, opts ...option.RequestOption) (res *Customer, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "customers"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

func (r *CustomerService) Get(ctx context.Context, customerID string, opts ...option.RequestOption) (res *Customer, err error) {
	opts = slices.Concat(r.Options, opts)
	if customerID == "" {
		err = errors.New("missing required customer_id parameter")
		return nil, err
	}
	if customerID == "." || customerID == ".." {
		err = errors.New(`invalid customer_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("customers/%s", url.PathEscape(customerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

func (r *CustomerService) Update(ctx context.Context, customerID string, body CustomerUpdateParams, opts ...option.RequestOption) (res *Customer, err error) {
	opts = slices.Concat(r.Options, opts)
	if customerID == "" {
		err = errors.New("missing required customer_id parameter")
		return nil, err
	}
	if customerID == "." || customerID == ".." {
		err = errors.New(`invalid customer_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("customers/%s", url.PathEscape(customerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

func (r *CustomerService) List(ctx context.Context, query CustomerListParams, opts ...option.RequestOption) (res *pagination.DefaultPageNumberPagination[Customer], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "customers"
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

func (r *CustomerService) ListAutoPaging(ctx context.Context, query CustomerListParams, opts ...option.RequestOption) *pagination.DefaultPageNumberPaginationAutoPager[Customer] {
	return pagination.NewDefaultPageNumberPaginationAutoPager(r.List(ctx, query, opts...))
}

func (r *CustomerService) DeletePaymentMethod(ctx context.Context, customerID string, paymentMethodID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if customerID == "" {
		err = errors.New("missing required customer_id parameter")
		return err
	}
	if customerID == "." || customerID == ".." {
		err = errors.New(`invalid customer_id parameter: it must not be "." or ".."`)
		return err
	}
	if paymentMethodID == "" {
		err = errors.New("missing required payment_method_id parameter")
		return err
	}
	if paymentMethodID == "." || paymentMethodID == ".." {
		err = errors.New(`invalid payment_method_id parameter: it must not be "." or ".."`)
		return err
	}
	path := fmt.Sprintf("customers/%s/payment-methods/%s", url.PathEscape(customerID), url.PathEscape(paymentMethodID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// List all credit entitlements for a customer with their current balances
func (r *CustomerService) ListCreditEntitlements(ctx context.Context, customerID string, opts ...option.RequestOption) (res *CustomerListCreditEntitlementsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if customerID == "" {
		err = errors.New("missing required customer_id parameter")
		return nil, err
	}
	if customerID == "." || customerID == ".." {
		err = errors.New(`invalid customer_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("customers/%s/credit-entitlements", url.PathEscape(customerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List all of a customer's entitlement grants across every entitlement. One row
// per grant.
func (r *CustomerService) ListEntitlementGrants(ctx context.Context, customerID string, query CustomerListEntitlementGrantsParams, opts ...option.RequestOption) (res *pagination.DefaultPageNumberPagination[EntitlementGrant], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if customerID == "" {
		err = errors.New("missing required customer_id parameter")
		return nil, err
	}
	if customerID == "." || customerID == ".." {
		err = errors.New(`invalid customer_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("customers/%s/entitlement-grants", url.PathEscape(customerID))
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

// List all of a customer's entitlement grants across every entitlement. One row
// per grant.
func (r *CustomerService) ListEntitlementGrantsAutoPaging(ctx context.Context, customerID string, query CustomerListEntitlementGrantsParams, opts ...option.RequestOption) *pagination.DefaultPageNumberPaginationAutoPager[EntitlementGrant] {
	return pagination.NewDefaultPageNumberPaginationAutoPager(r.ListEntitlementGrants(ctx, customerID, query, opts...))
}

// List all entitlement grants delivered (or in flight) to a customer.
func (r *CustomerService) ListEntitlements(ctx context.Context, customerID string, opts ...option.RequestOption) (res *CustomerListEntitlementsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if customerID == "" {
		err = errors.New("missing required customer_id parameter")
		return nil, err
	}
	if customerID == "." || customerID == ".." {
		err = errors.New(`invalid customer_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("customers/%s/entitlements", url.PathEscape(customerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

func (r *CustomerService) GetPaymentMethods(ctx context.Context, customerID string, query CustomerGetPaymentMethodsParams, opts ...option.RequestOption) (res *CustomerGetPaymentMethodsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if customerID == "" {
		err = errors.New("missing required customer_id parameter")
		return nil, err
	}
	if customerID == "." || customerID == ".." {
		err = errors.New(`invalid customer_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("customers/%s/payment-methods", url.PathEscape(customerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type Customer struct {
	BusinessID string    `json:"business_id" api:"required"`
	CreatedAt  time.Time `json:"created_at" api:"required" format:"date-time"`
	CustomerID string    `json:"customer_id" api:"required"`
	Email      string    `json:"email" api:"required"`
	Name       string    `json:"name" api:"required"`
	// When the merchant blocked this customer. The dashboard shows the "Blocked" badge
	// and the unblock action from it. The list route leaves it empty; only the
	// single-customer route resolves it.
	BlockedAt time.Time `json:"blocked_at" api:"nullable" format:"date-time"`
	// Blocklist entry behind `blocked_at`, so the dashboard can link to it.
	BlocklistEntryID string `json:"blocklist_entry_id" api:"nullable"`
	// Additional metadata for the customer
	Metadata    Metadata `json:"metadata"`
	PhoneNumber string   `json:"phone_number" api:"nullable" format:"password"`
	// The language of the customer emails. `null` gives English.
	PreferredLocale Locale       `json:"preferred_locale" api:"nullable"`
	JSON            customerJSON `json:"-"`
}

// customerJSON contains the JSON metadata for the struct [Customer]
type customerJSON struct {
	BusinessID       apijson.Field
	CreatedAt        apijson.Field
	CustomerID       apijson.Field
	Email            apijson.Field
	Name             apijson.Field
	BlockedAt        apijson.Field
	BlocklistEntryID apijson.Field
	Metadata         apijson.Field
	PhoneNumber      apijson.Field
	PreferredLocale  apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *Customer) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerJSON) RawJSON() string {
	return r.raw
}

type CustomerPortalSession struct {
	Link string                    `json:"link" api:"required"`
	JSON customerPortalSessionJSON `json:"-"`
}

// customerPortalSessionJSON contains the JSON metadata for the struct
// [CustomerPortalSession]
type customerPortalSessionJSON struct {
	Link        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CustomerPortalSession) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerPortalSessionJSON) RawJSON() string {
	return r.raw
}

type CustomerListCreditEntitlementsResponse struct {
	Items []CustomerListCreditEntitlementsResponseItem `json:"items" api:"required"`
	JSON  customerListCreditEntitlementsResponseJSON   `json:"-"`
}

// customerListCreditEntitlementsResponseJSON contains the JSON metadata for the
// struct [CustomerListCreditEntitlementsResponse]
type customerListCreditEntitlementsResponseJSON struct {
	Items       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CustomerListCreditEntitlementsResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerListCreditEntitlementsResponseJSON) RawJSON() string {
	return r.raw
}

// A credit entitlement with the customer's current balance
type CustomerListCreditEntitlementsResponseItem struct {
	// Customer's current remaining credit balance
	Balance string `json:"balance" api:"required"`
	// Credit entitlement ID
	CreditEntitlementID string `json:"credit_entitlement_id" api:"required"`
	// Name of the credit entitlement
	Name string `json:"name" api:"required"`
	// Customer's current overage balance
	Overage string `json:"overage" api:"required"`
	// Unit label (e.g. "API Calls", "Tokens")
	Unit string `json:"unit" api:"required"`
	// Description of the credit entitlement
	Description string                                         `json:"description" api:"nullable"`
	JSON        customerListCreditEntitlementsResponseItemJSON `json:"-"`
}

// customerListCreditEntitlementsResponseItemJSON contains the JSON metadata for
// the struct [CustomerListCreditEntitlementsResponseItem]
type customerListCreditEntitlementsResponseItemJSON struct {
	Balance             apijson.Field
	CreditEntitlementID apijson.Field
	Name                apijson.Field
	Overage             apijson.Field
	Unit                apijson.Field
	Description         apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *CustomerListCreditEntitlementsResponseItem) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerListCreditEntitlementsResponseItemJSON) RawJSON() string {
	return r.raw
}

type CustomerListEntitlementsResponse struct {
	Items []CustomerListEntitlementsResponseItem `json:"items" api:"required"`
	JSON  customerListEntitlementsResponseJSON   `json:"-"`
}

// customerListEntitlementsResponseJSON contains the JSON metadata for the struct
// [CustomerListEntitlementsResponse]
type customerListEntitlementsResponseJSON struct {
	Items       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CustomerListEntitlementsResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerListEntitlementsResponseJSON) RawJSON() string {
	return r.raw
}

type CustomerListEntitlementsResponseItem struct {
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The entitlement this grant belongs to.
	EntitlementID   string `json:"entitlement_id" api:"required"`
	EntitlementName string `json:"entitlement_name" api:"required"`
	// Grant id (the per-customer row in `entitlement_grants`).
	GrantID                string                                      `json:"grant_id" api:"required"`
	IntegrationType        EntitlementIntegrationType                  `json:"integration_type" api:"required"`
	Status                 CustomerListEntitlementsResponseItemsStatus `json:"status" api:"required"`
	UpdatedAt              time.Time                                   `json:"updated_at" api:"required" format:"date-time"`
	DeliveredAt            time.Time                                   `json:"delivered_at" api:"nullable" format:"date-time"`
	EntitlementDescription string                                      `json:"entitlement_description" api:"nullable"`
	RevokedAt              time.Time                                   `json:"revoked_at" api:"nullable" format:"date-time"`
	JSON                   customerListEntitlementsResponseItemJSON    `json:"-"`
}

// customerListEntitlementsResponseItemJSON contains the JSON metadata for the
// struct [CustomerListEntitlementsResponseItem]
type customerListEntitlementsResponseItemJSON struct {
	CreatedAt              apijson.Field
	EntitlementID          apijson.Field
	EntitlementName        apijson.Field
	GrantID                apijson.Field
	IntegrationType        apijson.Field
	Status                 apijson.Field
	UpdatedAt              apijson.Field
	DeliveredAt            apijson.Field
	EntitlementDescription apijson.Field
	RevokedAt              apijson.Field
	raw                    string
	ExtraFields            map[string]apijson.Field
}

func (r *CustomerListEntitlementsResponseItem) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerListEntitlementsResponseItemJSON) RawJSON() string {
	return r.raw
}

type CustomerListEntitlementsResponseItemsStatus string

const (
	CustomerListEntitlementsResponseItemsStatusPending   CustomerListEntitlementsResponseItemsStatus = "pending"
	CustomerListEntitlementsResponseItemsStatusDelivered CustomerListEntitlementsResponseItemsStatus = "delivered"
	CustomerListEntitlementsResponseItemsStatusFailed    CustomerListEntitlementsResponseItemsStatus = "failed"
	CustomerListEntitlementsResponseItemsStatusRevoked   CustomerListEntitlementsResponseItemsStatus = "revoked"
)

func (r CustomerListEntitlementsResponseItemsStatus) IsKnown() bool {
	switch r {
	case CustomerListEntitlementsResponseItemsStatusPending, CustomerListEntitlementsResponseItemsStatusDelivered, CustomerListEntitlementsResponseItemsStatusFailed, CustomerListEntitlementsResponseItemsStatusRevoked:
		return true
	}
	return false
}

type CustomerGetPaymentMethodsResponse struct {
	Items []CustomerGetPaymentMethodsResponseItem `json:"items" api:"required"`
	JSON  customerGetPaymentMethodsResponseJSON   `json:"-"`
}

// customerGetPaymentMethodsResponseJSON contains the JSON metadata for the struct
// [CustomerGetPaymentMethodsResponse]
type customerGetPaymentMethodsResponseJSON struct {
	Items       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CustomerGetPaymentMethodsResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerGetPaymentMethodsResponseJSON) RawJSON() string {
	return r.raw
}

type CustomerGetPaymentMethodsResponseItem struct {
	PaymentMethod   CustomerGetPaymentMethodsResponseItemsPaymentMethod `json:"payment_method" api:"required"`
	PaymentMethodID string                                              `json:"payment_method_id" api:"required"`
	// False for a card that is saved without its card number, only with its mandate
	// (RBI card-on-file rules for cards issued in India). Renewals and other
	// merchant-initiated charges can use it. A payment that the customer starts
	// cannot: the customer must enter the card details again. True for every other
	// saved payment method.
	VaultStored bool `json:"vault_stored" api:"required"`
	// The card behind a payment method, as a succeeded payment recorded it.
	Card       CustomerGetPaymentMethodsResponseItemsCard `json:"card" api:"nullable"`
	LastUsedAt time.Time                                  `json:"last_used_at" api:"nullable" format:"date-time"`
	// All supported payment method types.
	//
	// Used for disabled-payment-methods filtering and validation.
	PaymentMethodType PaymentMethodTypes                        `json:"payment_method_type" api:"nullable"`
	RecurringEnabled  bool                                      `json:"recurring_enabled" api:"nullable"`
	JSON              customerGetPaymentMethodsResponseItemJSON `json:"-"`
}

// customerGetPaymentMethodsResponseItemJSON contains the JSON metadata for the
// struct [CustomerGetPaymentMethodsResponseItem]
type customerGetPaymentMethodsResponseItemJSON struct {
	PaymentMethod     apijson.Field
	PaymentMethodID   apijson.Field
	VaultStored       apijson.Field
	Card              apijson.Field
	LastUsedAt        apijson.Field
	PaymentMethodType apijson.Field
	RecurringEnabled  apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *CustomerGetPaymentMethodsResponseItem) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerGetPaymentMethodsResponseItemJSON) RawJSON() string {
	return r.raw
}

type CustomerGetPaymentMethodsResponseItemsPaymentMethod string

const (
	CustomerGetPaymentMethodsResponseItemsPaymentMethodCard            CustomerGetPaymentMethodsResponseItemsPaymentMethod = "card"
	CustomerGetPaymentMethodsResponseItemsPaymentMethodCardRedirect    CustomerGetPaymentMethodsResponseItemsPaymentMethod = "card_redirect"
	CustomerGetPaymentMethodsResponseItemsPaymentMethodPayLater        CustomerGetPaymentMethodsResponseItemsPaymentMethod = "pay_later"
	CustomerGetPaymentMethodsResponseItemsPaymentMethodWallet          CustomerGetPaymentMethodsResponseItemsPaymentMethod = "wallet"
	CustomerGetPaymentMethodsResponseItemsPaymentMethodBankRedirect    CustomerGetPaymentMethodsResponseItemsPaymentMethod = "bank_redirect"
	CustomerGetPaymentMethodsResponseItemsPaymentMethodBankTransfer    CustomerGetPaymentMethodsResponseItemsPaymentMethod = "bank_transfer"
	CustomerGetPaymentMethodsResponseItemsPaymentMethodCrypto          CustomerGetPaymentMethodsResponseItemsPaymentMethod = "crypto"
	CustomerGetPaymentMethodsResponseItemsPaymentMethodBankDebit       CustomerGetPaymentMethodsResponseItemsPaymentMethod = "bank_debit"
	CustomerGetPaymentMethodsResponseItemsPaymentMethodReward          CustomerGetPaymentMethodsResponseItemsPaymentMethod = "reward"
	CustomerGetPaymentMethodsResponseItemsPaymentMethodRealTimePayment CustomerGetPaymentMethodsResponseItemsPaymentMethod = "real_time_payment"
	CustomerGetPaymentMethodsResponseItemsPaymentMethodUpi             CustomerGetPaymentMethodsResponseItemsPaymentMethod = "upi"
	CustomerGetPaymentMethodsResponseItemsPaymentMethodVoucher         CustomerGetPaymentMethodsResponseItemsPaymentMethod = "voucher"
	CustomerGetPaymentMethodsResponseItemsPaymentMethodGiftCard        CustomerGetPaymentMethodsResponseItemsPaymentMethod = "gift_card"
	CustomerGetPaymentMethodsResponseItemsPaymentMethodOpenBanking     CustomerGetPaymentMethodsResponseItemsPaymentMethod = "open_banking"
	CustomerGetPaymentMethodsResponseItemsPaymentMethodMobilePayment   CustomerGetPaymentMethodsResponseItemsPaymentMethod = "mobile_payment"
)

func (r CustomerGetPaymentMethodsResponseItemsPaymentMethod) IsKnown() bool {
	switch r {
	case CustomerGetPaymentMethodsResponseItemsPaymentMethodCard, CustomerGetPaymentMethodsResponseItemsPaymentMethodCardRedirect, CustomerGetPaymentMethodsResponseItemsPaymentMethodPayLater, CustomerGetPaymentMethodsResponseItemsPaymentMethodWallet, CustomerGetPaymentMethodsResponseItemsPaymentMethodBankRedirect, CustomerGetPaymentMethodsResponseItemsPaymentMethodBankTransfer, CustomerGetPaymentMethodsResponseItemsPaymentMethodCrypto, CustomerGetPaymentMethodsResponseItemsPaymentMethodBankDebit, CustomerGetPaymentMethodsResponseItemsPaymentMethodReward, CustomerGetPaymentMethodsResponseItemsPaymentMethodRealTimePayment, CustomerGetPaymentMethodsResponseItemsPaymentMethodUpi, CustomerGetPaymentMethodsResponseItemsPaymentMethodVoucher, CustomerGetPaymentMethodsResponseItemsPaymentMethodGiftCard, CustomerGetPaymentMethodsResponseItemsPaymentMethodOpenBanking, CustomerGetPaymentMethodsResponseItemsPaymentMethodMobilePayment:
		return true
	}
	return false
}

// The card behind a payment method, as a succeeded payment recorded it.
type CustomerGetPaymentMethodsResponseItemsCard struct {
	CardHolderName string `json:"card_holder_name" api:"nullable"`
	// ISO country code alpha2 variant
	CardIssuingCountry CountryCode                                    `json:"card_issuing_country" api:"nullable"`
	CardNetwork        string                                         `json:"card_network" api:"nullable"`
	CardType           string                                         `json:"card_type" api:"nullable"`
	ExpiryMonth        string                                         `json:"expiry_month" api:"nullable"`
	ExpiryYear         string                                         `json:"expiry_year" api:"nullable"`
	Last4Digits        string                                         `json:"last4_digits" api:"nullable"`
	JSON               customerGetPaymentMethodsResponseItemsCardJSON `json:"-"`
}

// customerGetPaymentMethodsResponseItemsCardJSON contains the JSON metadata for
// the struct [CustomerGetPaymentMethodsResponseItemsCard]
type customerGetPaymentMethodsResponseItemsCardJSON struct {
	CardHolderName     apijson.Field
	CardIssuingCountry apijson.Field
	CardNetwork        apijson.Field
	CardType           apijson.Field
	ExpiryMonth        apijson.Field
	ExpiryYear         apijson.Field
	Last4Digits        apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CustomerGetPaymentMethodsResponseItemsCard) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerGetPaymentMethodsResponseItemsCardJSON) RawJSON() string {
	return r.raw
}

type CustomerNewParams struct {
	Email param.Field[string] `json:"email" api:"required"`
	Name  param.Field[string] `json:"name" api:"required"`
	// Additional metadata for the customer
	Metadata    param.Field[MetadataParam] `json:"metadata"`
	PhoneNumber param.Field[string]        `json:"phone_number" format:"password"`
	// The language of the customer emails, a code from `GET /locales`. With no value,
	// the emails are in English until a checkout or the customer portal sets a
	// language.
	PreferredLocale param.Field[Locale] `json:"preferred_locale"`
}

func (r CustomerNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CustomerUpdateParams struct {
	Email param.Field[string] `json:"email"`
	// Additional metadata for the customer
	Metadata    param.Field[MetadataParam] `json:"metadata"`
	Name        param.Field[string]        `json:"name"`
	PhoneNumber param.Field[string]        `json:"phone_number" format:"password"`
	// The language of the customer emails, a code from `GET /locales`. A value
	// replaces the current language, and `null` removes it. Send this field only to
	// change the language on purpose. With no language, the emails are in English.
	PreferredLocale param.Field[Locale] `json:"preferred_locale"`
}

func (r CustomerUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CustomerListParams struct {
	// Filter by billing country. Each customer in the list has a minimum of one
	// payment with one of these countries.
	BillingCountry param.Field[[]CustomerListParamsBillingCountry] `query:"billing_country"`
	// Filter customers created on or after this timestamp
	CreatedAtGte param.Field[time.Time] `query:"created_at_gte" format:"date-time"`
	// Filter customers created on or before this timestamp
	CreatedAtLte param.Field[time.Time] `query:"created_at_lte" format:"date-time"`
	// Filter by customer email
	Email param.Field[string] `query:"email"`
	// With `true`, the list has only the customers with a minimum of one subscription
	// that gives access: status `active` or `past_due`. With `false`, the list has
	// only the customers with no such subscription.
	HasActiveSubscription param.Field[bool] `query:"has_active_subscription"`
	// With `true`, the list has only the customers with a minimum of one succeeded
	// payment. With `false`, the list has only the customers with no succeeded
	// payment.
	HasSucceededPayment param.Field[bool] `query:"has_succeeded_payment"`
	// Filter by customer name (partial match, case-insensitive)
	Name param.Field[string] `query:"name"`
	// Page number default is 0
	PageNumber param.Field[int64] `query:"page_number"`
	// Page size default is 10 max is 100
	PageSize param.Field[int64] `query:"page_size"`
	// Find the customers that contain this text in the customer id, the name or the
	// email. The text has 3 to 100 characters.
	Q param.Field[string] `query:"q"`
	// The field that sets the order of the list. The default is `created_at`.
	// Customers with the same value are in `created_at` order, then in `customer_id`
	// order. These orders also follow `sort_order`.
	SortBy param.Field[CustomerListParamsSortBy] `query:"sort_by"`
	// The direction of the sort. The default is `desc`.
	SortOrder param.Field[CustomerListParamsSortOrder] `query:"sort_order"`
}

// URLQuery serializes [CustomerListParams]'s query parameters as `url.Values`.
func (r CustomerListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// ISO country code alpha2 variant
type CustomerListParamsBillingCountry string

const (
	CustomerListParamsBillingCountryAf CustomerListParamsBillingCountry = "AF"
	CustomerListParamsBillingCountryAx CustomerListParamsBillingCountry = "AX"
	CustomerListParamsBillingCountryAl CustomerListParamsBillingCountry = "AL"
	CustomerListParamsBillingCountryDz CustomerListParamsBillingCountry = "DZ"
	CustomerListParamsBillingCountryAs CustomerListParamsBillingCountry = "AS"
	CustomerListParamsBillingCountryAd CustomerListParamsBillingCountry = "AD"
	CustomerListParamsBillingCountryAo CustomerListParamsBillingCountry = "AO"
	CustomerListParamsBillingCountryAI CustomerListParamsBillingCountry = "AI"
	CustomerListParamsBillingCountryAq CustomerListParamsBillingCountry = "AQ"
	CustomerListParamsBillingCountryAg CustomerListParamsBillingCountry = "AG"
	CustomerListParamsBillingCountryAr CustomerListParamsBillingCountry = "AR"
	CustomerListParamsBillingCountryAm CustomerListParamsBillingCountry = "AM"
	CustomerListParamsBillingCountryAw CustomerListParamsBillingCountry = "AW"
	CustomerListParamsBillingCountryAu CustomerListParamsBillingCountry = "AU"
	CustomerListParamsBillingCountryAt CustomerListParamsBillingCountry = "AT"
	CustomerListParamsBillingCountryAz CustomerListParamsBillingCountry = "AZ"
	CustomerListParamsBillingCountryBs CustomerListParamsBillingCountry = "BS"
	CustomerListParamsBillingCountryBh CustomerListParamsBillingCountry = "BH"
	CustomerListParamsBillingCountryBd CustomerListParamsBillingCountry = "BD"
	CustomerListParamsBillingCountryBb CustomerListParamsBillingCountry = "BB"
	CustomerListParamsBillingCountryBy CustomerListParamsBillingCountry = "BY"
	CustomerListParamsBillingCountryBe CustomerListParamsBillingCountry = "BE"
	CustomerListParamsBillingCountryBz CustomerListParamsBillingCountry = "BZ"
	CustomerListParamsBillingCountryBj CustomerListParamsBillingCountry = "BJ"
	CustomerListParamsBillingCountryBm CustomerListParamsBillingCountry = "BM"
	CustomerListParamsBillingCountryBt CustomerListParamsBillingCountry = "BT"
	CustomerListParamsBillingCountryBo CustomerListParamsBillingCountry = "BO"
	CustomerListParamsBillingCountryBq CustomerListParamsBillingCountry = "BQ"
	CustomerListParamsBillingCountryBa CustomerListParamsBillingCountry = "BA"
	CustomerListParamsBillingCountryBw CustomerListParamsBillingCountry = "BW"
	CustomerListParamsBillingCountryBv CustomerListParamsBillingCountry = "BV"
	CustomerListParamsBillingCountryBr CustomerListParamsBillingCountry = "BR"
	CustomerListParamsBillingCountryIo CustomerListParamsBillingCountry = "IO"
	CustomerListParamsBillingCountryBn CustomerListParamsBillingCountry = "BN"
	CustomerListParamsBillingCountryBg CustomerListParamsBillingCountry = "BG"
	CustomerListParamsBillingCountryBf CustomerListParamsBillingCountry = "BF"
	CustomerListParamsBillingCountryBi CustomerListParamsBillingCountry = "BI"
	CustomerListParamsBillingCountryKh CustomerListParamsBillingCountry = "KH"
	CustomerListParamsBillingCountryCm CustomerListParamsBillingCountry = "CM"
	CustomerListParamsBillingCountryCa CustomerListParamsBillingCountry = "CA"
	CustomerListParamsBillingCountryCv CustomerListParamsBillingCountry = "CV"
	CustomerListParamsBillingCountryKy CustomerListParamsBillingCountry = "KY"
	CustomerListParamsBillingCountryCf CustomerListParamsBillingCountry = "CF"
	CustomerListParamsBillingCountryTd CustomerListParamsBillingCountry = "TD"
	CustomerListParamsBillingCountryCl CustomerListParamsBillingCountry = "CL"
	CustomerListParamsBillingCountryCn CustomerListParamsBillingCountry = "CN"
	CustomerListParamsBillingCountryCx CustomerListParamsBillingCountry = "CX"
	CustomerListParamsBillingCountryCc CustomerListParamsBillingCountry = "CC"
	CustomerListParamsBillingCountryCo CustomerListParamsBillingCountry = "CO"
	CustomerListParamsBillingCountryKm CustomerListParamsBillingCountry = "KM"
	CustomerListParamsBillingCountryCg CustomerListParamsBillingCountry = "CG"
	CustomerListParamsBillingCountryCd CustomerListParamsBillingCountry = "CD"
	CustomerListParamsBillingCountryCk CustomerListParamsBillingCountry = "CK"
	CustomerListParamsBillingCountryCr CustomerListParamsBillingCountry = "CR"
	CustomerListParamsBillingCountryCi CustomerListParamsBillingCountry = "CI"
	CustomerListParamsBillingCountryHr CustomerListParamsBillingCountry = "HR"
	CustomerListParamsBillingCountryCu CustomerListParamsBillingCountry = "CU"
	CustomerListParamsBillingCountryCw CustomerListParamsBillingCountry = "CW"
	CustomerListParamsBillingCountryCy CustomerListParamsBillingCountry = "CY"
	CustomerListParamsBillingCountryCz CustomerListParamsBillingCountry = "CZ"
	CustomerListParamsBillingCountryDk CustomerListParamsBillingCountry = "DK"
	CustomerListParamsBillingCountryDj CustomerListParamsBillingCountry = "DJ"
	CustomerListParamsBillingCountryDm CustomerListParamsBillingCountry = "DM"
	CustomerListParamsBillingCountryDo CustomerListParamsBillingCountry = "DO"
	CustomerListParamsBillingCountryEc CustomerListParamsBillingCountry = "EC"
	CustomerListParamsBillingCountryEg CustomerListParamsBillingCountry = "EG"
	CustomerListParamsBillingCountrySv CustomerListParamsBillingCountry = "SV"
	CustomerListParamsBillingCountryGq CustomerListParamsBillingCountry = "GQ"
	CustomerListParamsBillingCountryEr CustomerListParamsBillingCountry = "ER"
	CustomerListParamsBillingCountryEe CustomerListParamsBillingCountry = "EE"
	CustomerListParamsBillingCountryEt CustomerListParamsBillingCountry = "ET"
	CustomerListParamsBillingCountryFk CustomerListParamsBillingCountry = "FK"
	CustomerListParamsBillingCountryFo CustomerListParamsBillingCountry = "FO"
	CustomerListParamsBillingCountryFj CustomerListParamsBillingCountry = "FJ"
	CustomerListParamsBillingCountryFi CustomerListParamsBillingCountry = "FI"
	CustomerListParamsBillingCountryFr CustomerListParamsBillingCountry = "FR"
	CustomerListParamsBillingCountryGf CustomerListParamsBillingCountry = "GF"
	CustomerListParamsBillingCountryPf CustomerListParamsBillingCountry = "PF"
	CustomerListParamsBillingCountryTf CustomerListParamsBillingCountry = "TF"
	CustomerListParamsBillingCountryGa CustomerListParamsBillingCountry = "GA"
	CustomerListParamsBillingCountryGm CustomerListParamsBillingCountry = "GM"
	CustomerListParamsBillingCountryGe CustomerListParamsBillingCountry = "GE"
	CustomerListParamsBillingCountryDe CustomerListParamsBillingCountry = "DE"
	CustomerListParamsBillingCountryGh CustomerListParamsBillingCountry = "GH"
	CustomerListParamsBillingCountryGi CustomerListParamsBillingCountry = "GI"
	CustomerListParamsBillingCountryGr CustomerListParamsBillingCountry = "GR"
	CustomerListParamsBillingCountryGl CustomerListParamsBillingCountry = "GL"
	CustomerListParamsBillingCountryGd CustomerListParamsBillingCountry = "GD"
	CustomerListParamsBillingCountryGp CustomerListParamsBillingCountry = "GP"
	CustomerListParamsBillingCountryGu CustomerListParamsBillingCountry = "GU"
	CustomerListParamsBillingCountryGt CustomerListParamsBillingCountry = "GT"
	CustomerListParamsBillingCountryGg CustomerListParamsBillingCountry = "GG"
	CustomerListParamsBillingCountryGn CustomerListParamsBillingCountry = "GN"
	CustomerListParamsBillingCountryGw CustomerListParamsBillingCountry = "GW"
	CustomerListParamsBillingCountryGy CustomerListParamsBillingCountry = "GY"
	CustomerListParamsBillingCountryHt CustomerListParamsBillingCountry = "HT"
	CustomerListParamsBillingCountryHm CustomerListParamsBillingCountry = "HM"
	CustomerListParamsBillingCountryVa CustomerListParamsBillingCountry = "VA"
	CustomerListParamsBillingCountryHn CustomerListParamsBillingCountry = "HN"
	CustomerListParamsBillingCountryHk CustomerListParamsBillingCountry = "HK"
	CustomerListParamsBillingCountryHu CustomerListParamsBillingCountry = "HU"
	CustomerListParamsBillingCountryIs CustomerListParamsBillingCountry = "IS"
	CustomerListParamsBillingCountryIn CustomerListParamsBillingCountry = "IN"
	CustomerListParamsBillingCountryID CustomerListParamsBillingCountry = "ID"
	CustomerListParamsBillingCountryIr CustomerListParamsBillingCountry = "IR"
	CustomerListParamsBillingCountryIq CustomerListParamsBillingCountry = "IQ"
	CustomerListParamsBillingCountryIe CustomerListParamsBillingCountry = "IE"
	CustomerListParamsBillingCountryIm CustomerListParamsBillingCountry = "IM"
	CustomerListParamsBillingCountryIl CustomerListParamsBillingCountry = "IL"
	CustomerListParamsBillingCountryIt CustomerListParamsBillingCountry = "IT"
	CustomerListParamsBillingCountryJm CustomerListParamsBillingCountry = "JM"
	CustomerListParamsBillingCountryJp CustomerListParamsBillingCountry = "JP"
	CustomerListParamsBillingCountryJe CustomerListParamsBillingCountry = "JE"
	CustomerListParamsBillingCountryJo CustomerListParamsBillingCountry = "JO"
	CustomerListParamsBillingCountryKz CustomerListParamsBillingCountry = "KZ"
	CustomerListParamsBillingCountryKe CustomerListParamsBillingCountry = "KE"
	CustomerListParamsBillingCountryKi CustomerListParamsBillingCountry = "KI"
	CustomerListParamsBillingCountryKp CustomerListParamsBillingCountry = "KP"
	CustomerListParamsBillingCountryKr CustomerListParamsBillingCountry = "KR"
	CustomerListParamsBillingCountryKw CustomerListParamsBillingCountry = "KW"
	CustomerListParamsBillingCountryKg CustomerListParamsBillingCountry = "KG"
	CustomerListParamsBillingCountryLa CustomerListParamsBillingCountry = "LA"
	CustomerListParamsBillingCountryLv CustomerListParamsBillingCountry = "LV"
	CustomerListParamsBillingCountryLb CustomerListParamsBillingCountry = "LB"
	CustomerListParamsBillingCountryLs CustomerListParamsBillingCountry = "LS"
	CustomerListParamsBillingCountryLr CustomerListParamsBillingCountry = "LR"
	CustomerListParamsBillingCountryLy CustomerListParamsBillingCountry = "LY"
	CustomerListParamsBillingCountryLi CustomerListParamsBillingCountry = "LI"
	CustomerListParamsBillingCountryLt CustomerListParamsBillingCountry = "LT"
	CustomerListParamsBillingCountryLu CustomerListParamsBillingCountry = "LU"
	CustomerListParamsBillingCountryMo CustomerListParamsBillingCountry = "MO"
	CustomerListParamsBillingCountryMk CustomerListParamsBillingCountry = "MK"
	CustomerListParamsBillingCountryMg CustomerListParamsBillingCountry = "MG"
	CustomerListParamsBillingCountryMw CustomerListParamsBillingCountry = "MW"
	CustomerListParamsBillingCountryMy CustomerListParamsBillingCountry = "MY"
	CustomerListParamsBillingCountryMv CustomerListParamsBillingCountry = "MV"
	CustomerListParamsBillingCountryMl CustomerListParamsBillingCountry = "ML"
	CustomerListParamsBillingCountryMt CustomerListParamsBillingCountry = "MT"
	CustomerListParamsBillingCountryMh CustomerListParamsBillingCountry = "MH"
	CustomerListParamsBillingCountryMq CustomerListParamsBillingCountry = "MQ"
	CustomerListParamsBillingCountryMr CustomerListParamsBillingCountry = "MR"
	CustomerListParamsBillingCountryMu CustomerListParamsBillingCountry = "MU"
	CustomerListParamsBillingCountryYt CustomerListParamsBillingCountry = "YT"
	CustomerListParamsBillingCountryMx CustomerListParamsBillingCountry = "MX"
	CustomerListParamsBillingCountryFm CustomerListParamsBillingCountry = "FM"
	CustomerListParamsBillingCountryMd CustomerListParamsBillingCountry = "MD"
	CustomerListParamsBillingCountryMc CustomerListParamsBillingCountry = "MC"
	CustomerListParamsBillingCountryMn CustomerListParamsBillingCountry = "MN"
	CustomerListParamsBillingCountryMe CustomerListParamsBillingCountry = "ME"
	CustomerListParamsBillingCountryMs CustomerListParamsBillingCountry = "MS"
	CustomerListParamsBillingCountryMa CustomerListParamsBillingCountry = "MA"
	CustomerListParamsBillingCountryMz CustomerListParamsBillingCountry = "MZ"
	CustomerListParamsBillingCountryMm CustomerListParamsBillingCountry = "MM"
	CustomerListParamsBillingCountryNa CustomerListParamsBillingCountry = "NA"
	CustomerListParamsBillingCountryNr CustomerListParamsBillingCountry = "NR"
	CustomerListParamsBillingCountryNp CustomerListParamsBillingCountry = "NP"
	CustomerListParamsBillingCountryNl CustomerListParamsBillingCountry = "NL"
	CustomerListParamsBillingCountryNc CustomerListParamsBillingCountry = "NC"
	CustomerListParamsBillingCountryNz CustomerListParamsBillingCountry = "NZ"
	CustomerListParamsBillingCountryNi CustomerListParamsBillingCountry = "NI"
	CustomerListParamsBillingCountryNe CustomerListParamsBillingCountry = "NE"
	CustomerListParamsBillingCountryNg CustomerListParamsBillingCountry = "NG"
	CustomerListParamsBillingCountryNu CustomerListParamsBillingCountry = "NU"
	CustomerListParamsBillingCountryNf CustomerListParamsBillingCountry = "NF"
	CustomerListParamsBillingCountryMp CustomerListParamsBillingCountry = "MP"
	CustomerListParamsBillingCountryNo CustomerListParamsBillingCountry = "NO"
	CustomerListParamsBillingCountryOm CustomerListParamsBillingCountry = "OM"
	CustomerListParamsBillingCountryPk CustomerListParamsBillingCountry = "PK"
	CustomerListParamsBillingCountryPw CustomerListParamsBillingCountry = "PW"
	CustomerListParamsBillingCountryPs CustomerListParamsBillingCountry = "PS"
	CustomerListParamsBillingCountryPa CustomerListParamsBillingCountry = "PA"
	CustomerListParamsBillingCountryPg CustomerListParamsBillingCountry = "PG"
	CustomerListParamsBillingCountryPy CustomerListParamsBillingCountry = "PY"
	CustomerListParamsBillingCountryPe CustomerListParamsBillingCountry = "PE"
	CustomerListParamsBillingCountryPh CustomerListParamsBillingCountry = "PH"
	CustomerListParamsBillingCountryPn CustomerListParamsBillingCountry = "PN"
	CustomerListParamsBillingCountryPl CustomerListParamsBillingCountry = "PL"
	CustomerListParamsBillingCountryPt CustomerListParamsBillingCountry = "PT"
	CustomerListParamsBillingCountryPr CustomerListParamsBillingCountry = "PR"
	CustomerListParamsBillingCountryQa CustomerListParamsBillingCountry = "QA"
	CustomerListParamsBillingCountryRe CustomerListParamsBillingCountry = "RE"
	CustomerListParamsBillingCountryRo CustomerListParamsBillingCountry = "RO"
	CustomerListParamsBillingCountryRu CustomerListParamsBillingCountry = "RU"
	CustomerListParamsBillingCountryRw CustomerListParamsBillingCountry = "RW"
	CustomerListParamsBillingCountryBl CustomerListParamsBillingCountry = "BL"
	CustomerListParamsBillingCountrySh CustomerListParamsBillingCountry = "SH"
	CustomerListParamsBillingCountryKn CustomerListParamsBillingCountry = "KN"
	CustomerListParamsBillingCountryLc CustomerListParamsBillingCountry = "LC"
	CustomerListParamsBillingCountryMf CustomerListParamsBillingCountry = "MF"
	CustomerListParamsBillingCountryPm CustomerListParamsBillingCountry = "PM"
	CustomerListParamsBillingCountryVc CustomerListParamsBillingCountry = "VC"
	CustomerListParamsBillingCountryWs CustomerListParamsBillingCountry = "WS"
	CustomerListParamsBillingCountrySm CustomerListParamsBillingCountry = "SM"
	CustomerListParamsBillingCountrySt CustomerListParamsBillingCountry = "ST"
	CustomerListParamsBillingCountrySa CustomerListParamsBillingCountry = "SA"
	CustomerListParamsBillingCountrySn CustomerListParamsBillingCountry = "SN"
	CustomerListParamsBillingCountryRs CustomerListParamsBillingCountry = "RS"
	CustomerListParamsBillingCountrySc CustomerListParamsBillingCountry = "SC"
	CustomerListParamsBillingCountrySl CustomerListParamsBillingCountry = "SL"
	CustomerListParamsBillingCountrySg CustomerListParamsBillingCountry = "SG"
	CustomerListParamsBillingCountrySx CustomerListParamsBillingCountry = "SX"
	CustomerListParamsBillingCountrySk CustomerListParamsBillingCountry = "SK"
	CustomerListParamsBillingCountrySi CustomerListParamsBillingCountry = "SI"
	CustomerListParamsBillingCountrySb CustomerListParamsBillingCountry = "SB"
	CustomerListParamsBillingCountrySo CustomerListParamsBillingCountry = "SO"
	CustomerListParamsBillingCountryZa CustomerListParamsBillingCountry = "ZA"
	CustomerListParamsBillingCountryGs CustomerListParamsBillingCountry = "GS"
	CustomerListParamsBillingCountrySS CustomerListParamsBillingCountry = "SS"
	CustomerListParamsBillingCountryEs CustomerListParamsBillingCountry = "ES"
	CustomerListParamsBillingCountryLk CustomerListParamsBillingCountry = "LK"
	CustomerListParamsBillingCountrySd CustomerListParamsBillingCountry = "SD"
	CustomerListParamsBillingCountrySr CustomerListParamsBillingCountry = "SR"
	CustomerListParamsBillingCountrySj CustomerListParamsBillingCountry = "SJ"
	CustomerListParamsBillingCountrySz CustomerListParamsBillingCountry = "SZ"
	CustomerListParamsBillingCountrySe CustomerListParamsBillingCountry = "SE"
	CustomerListParamsBillingCountryCh CustomerListParamsBillingCountry = "CH"
	CustomerListParamsBillingCountrySy CustomerListParamsBillingCountry = "SY"
	CustomerListParamsBillingCountryTw CustomerListParamsBillingCountry = "TW"
	CustomerListParamsBillingCountryTj CustomerListParamsBillingCountry = "TJ"
	CustomerListParamsBillingCountryTz CustomerListParamsBillingCountry = "TZ"
	CustomerListParamsBillingCountryTh CustomerListParamsBillingCountry = "TH"
	CustomerListParamsBillingCountryTl CustomerListParamsBillingCountry = "TL"
	CustomerListParamsBillingCountryTg CustomerListParamsBillingCountry = "TG"
	CustomerListParamsBillingCountryTk CustomerListParamsBillingCountry = "TK"
	CustomerListParamsBillingCountryTo CustomerListParamsBillingCountry = "TO"
	CustomerListParamsBillingCountryTt CustomerListParamsBillingCountry = "TT"
	CustomerListParamsBillingCountryTn CustomerListParamsBillingCountry = "TN"
	CustomerListParamsBillingCountryTr CustomerListParamsBillingCountry = "TR"
	CustomerListParamsBillingCountryTm CustomerListParamsBillingCountry = "TM"
	CustomerListParamsBillingCountryTc CustomerListParamsBillingCountry = "TC"
	CustomerListParamsBillingCountryTv CustomerListParamsBillingCountry = "TV"
	CustomerListParamsBillingCountryUg CustomerListParamsBillingCountry = "UG"
	CustomerListParamsBillingCountryUa CustomerListParamsBillingCountry = "UA"
	CustomerListParamsBillingCountryAe CustomerListParamsBillingCountry = "AE"
	CustomerListParamsBillingCountryGB CustomerListParamsBillingCountry = "GB"
	CustomerListParamsBillingCountryUm CustomerListParamsBillingCountry = "UM"
	CustomerListParamsBillingCountryUs CustomerListParamsBillingCountry = "US"
	CustomerListParamsBillingCountryUy CustomerListParamsBillingCountry = "UY"
	CustomerListParamsBillingCountryUz CustomerListParamsBillingCountry = "UZ"
	CustomerListParamsBillingCountryVu CustomerListParamsBillingCountry = "VU"
	CustomerListParamsBillingCountryVe CustomerListParamsBillingCountry = "VE"
	CustomerListParamsBillingCountryVn CustomerListParamsBillingCountry = "VN"
	CustomerListParamsBillingCountryVg CustomerListParamsBillingCountry = "VG"
	CustomerListParamsBillingCountryVi CustomerListParamsBillingCountry = "VI"
	CustomerListParamsBillingCountryWf CustomerListParamsBillingCountry = "WF"
	CustomerListParamsBillingCountryEh CustomerListParamsBillingCountry = "EH"
	CustomerListParamsBillingCountryYe CustomerListParamsBillingCountry = "YE"
	CustomerListParamsBillingCountryZm CustomerListParamsBillingCountry = "ZM"
	CustomerListParamsBillingCountryZw CustomerListParamsBillingCountry = "ZW"
)

func (r CustomerListParamsBillingCountry) IsKnown() bool {
	switch r {
	case CustomerListParamsBillingCountryAf, CustomerListParamsBillingCountryAx, CustomerListParamsBillingCountryAl, CustomerListParamsBillingCountryDz, CustomerListParamsBillingCountryAs, CustomerListParamsBillingCountryAd, CustomerListParamsBillingCountryAo, CustomerListParamsBillingCountryAI, CustomerListParamsBillingCountryAq, CustomerListParamsBillingCountryAg, CustomerListParamsBillingCountryAr, CustomerListParamsBillingCountryAm, CustomerListParamsBillingCountryAw, CustomerListParamsBillingCountryAu, CustomerListParamsBillingCountryAt, CustomerListParamsBillingCountryAz, CustomerListParamsBillingCountryBs, CustomerListParamsBillingCountryBh, CustomerListParamsBillingCountryBd, CustomerListParamsBillingCountryBb, CustomerListParamsBillingCountryBy, CustomerListParamsBillingCountryBe, CustomerListParamsBillingCountryBz, CustomerListParamsBillingCountryBj, CustomerListParamsBillingCountryBm, CustomerListParamsBillingCountryBt, CustomerListParamsBillingCountryBo, CustomerListParamsBillingCountryBq, CustomerListParamsBillingCountryBa, CustomerListParamsBillingCountryBw, CustomerListParamsBillingCountryBv, CustomerListParamsBillingCountryBr, CustomerListParamsBillingCountryIo, CustomerListParamsBillingCountryBn, CustomerListParamsBillingCountryBg, CustomerListParamsBillingCountryBf, CustomerListParamsBillingCountryBi, CustomerListParamsBillingCountryKh, CustomerListParamsBillingCountryCm, CustomerListParamsBillingCountryCa, CustomerListParamsBillingCountryCv, CustomerListParamsBillingCountryKy, CustomerListParamsBillingCountryCf, CustomerListParamsBillingCountryTd, CustomerListParamsBillingCountryCl, CustomerListParamsBillingCountryCn, CustomerListParamsBillingCountryCx, CustomerListParamsBillingCountryCc, CustomerListParamsBillingCountryCo, CustomerListParamsBillingCountryKm, CustomerListParamsBillingCountryCg, CustomerListParamsBillingCountryCd, CustomerListParamsBillingCountryCk, CustomerListParamsBillingCountryCr, CustomerListParamsBillingCountryCi, CustomerListParamsBillingCountryHr, CustomerListParamsBillingCountryCu, CustomerListParamsBillingCountryCw, CustomerListParamsBillingCountryCy, CustomerListParamsBillingCountryCz, CustomerListParamsBillingCountryDk, CustomerListParamsBillingCountryDj, CustomerListParamsBillingCountryDm, CustomerListParamsBillingCountryDo, CustomerListParamsBillingCountryEc, CustomerListParamsBillingCountryEg, CustomerListParamsBillingCountrySv, CustomerListParamsBillingCountryGq, CustomerListParamsBillingCountryEr, CustomerListParamsBillingCountryEe, CustomerListParamsBillingCountryEt, CustomerListParamsBillingCountryFk, CustomerListParamsBillingCountryFo, CustomerListParamsBillingCountryFj, CustomerListParamsBillingCountryFi, CustomerListParamsBillingCountryFr, CustomerListParamsBillingCountryGf, CustomerListParamsBillingCountryPf, CustomerListParamsBillingCountryTf, CustomerListParamsBillingCountryGa, CustomerListParamsBillingCountryGm, CustomerListParamsBillingCountryGe, CustomerListParamsBillingCountryDe, CustomerListParamsBillingCountryGh, CustomerListParamsBillingCountryGi, CustomerListParamsBillingCountryGr, CustomerListParamsBillingCountryGl, CustomerListParamsBillingCountryGd, CustomerListParamsBillingCountryGp, CustomerListParamsBillingCountryGu, CustomerListParamsBillingCountryGt, CustomerListParamsBillingCountryGg, CustomerListParamsBillingCountryGn, CustomerListParamsBillingCountryGw, CustomerListParamsBillingCountryGy, CustomerListParamsBillingCountryHt, CustomerListParamsBillingCountryHm, CustomerListParamsBillingCountryVa, CustomerListParamsBillingCountryHn, CustomerListParamsBillingCountryHk, CustomerListParamsBillingCountryHu, CustomerListParamsBillingCountryIs, CustomerListParamsBillingCountryIn, CustomerListParamsBillingCountryID, CustomerListParamsBillingCountryIr, CustomerListParamsBillingCountryIq, CustomerListParamsBillingCountryIe, CustomerListParamsBillingCountryIm, CustomerListParamsBillingCountryIl, CustomerListParamsBillingCountryIt, CustomerListParamsBillingCountryJm, CustomerListParamsBillingCountryJp, CustomerListParamsBillingCountryJe, CustomerListParamsBillingCountryJo, CustomerListParamsBillingCountryKz, CustomerListParamsBillingCountryKe, CustomerListParamsBillingCountryKi, CustomerListParamsBillingCountryKp, CustomerListParamsBillingCountryKr, CustomerListParamsBillingCountryKw, CustomerListParamsBillingCountryKg, CustomerListParamsBillingCountryLa, CustomerListParamsBillingCountryLv, CustomerListParamsBillingCountryLb, CustomerListParamsBillingCountryLs, CustomerListParamsBillingCountryLr, CustomerListParamsBillingCountryLy, CustomerListParamsBillingCountryLi, CustomerListParamsBillingCountryLt, CustomerListParamsBillingCountryLu, CustomerListParamsBillingCountryMo, CustomerListParamsBillingCountryMk, CustomerListParamsBillingCountryMg, CustomerListParamsBillingCountryMw, CustomerListParamsBillingCountryMy, CustomerListParamsBillingCountryMv, CustomerListParamsBillingCountryMl, CustomerListParamsBillingCountryMt, CustomerListParamsBillingCountryMh, CustomerListParamsBillingCountryMq, CustomerListParamsBillingCountryMr, CustomerListParamsBillingCountryMu, CustomerListParamsBillingCountryYt, CustomerListParamsBillingCountryMx, CustomerListParamsBillingCountryFm, CustomerListParamsBillingCountryMd, CustomerListParamsBillingCountryMc, CustomerListParamsBillingCountryMn, CustomerListParamsBillingCountryMe, CustomerListParamsBillingCountryMs, CustomerListParamsBillingCountryMa, CustomerListParamsBillingCountryMz, CustomerListParamsBillingCountryMm, CustomerListParamsBillingCountryNa, CustomerListParamsBillingCountryNr, CustomerListParamsBillingCountryNp, CustomerListParamsBillingCountryNl, CustomerListParamsBillingCountryNc, CustomerListParamsBillingCountryNz, CustomerListParamsBillingCountryNi, CustomerListParamsBillingCountryNe, CustomerListParamsBillingCountryNg, CustomerListParamsBillingCountryNu, CustomerListParamsBillingCountryNf, CustomerListParamsBillingCountryMp, CustomerListParamsBillingCountryNo, CustomerListParamsBillingCountryOm, CustomerListParamsBillingCountryPk, CustomerListParamsBillingCountryPw, CustomerListParamsBillingCountryPs, CustomerListParamsBillingCountryPa, CustomerListParamsBillingCountryPg, CustomerListParamsBillingCountryPy, CustomerListParamsBillingCountryPe, CustomerListParamsBillingCountryPh, CustomerListParamsBillingCountryPn, CustomerListParamsBillingCountryPl, CustomerListParamsBillingCountryPt, CustomerListParamsBillingCountryPr, CustomerListParamsBillingCountryQa, CustomerListParamsBillingCountryRe, CustomerListParamsBillingCountryRo, CustomerListParamsBillingCountryRu, CustomerListParamsBillingCountryRw, CustomerListParamsBillingCountryBl, CustomerListParamsBillingCountrySh, CustomerListParamsBillingCountryKn, CustomerListParamsBillingCountryLc, CustomerListParamsBillingCountryMf, CustomerListParamsBillingCountryPm, CustomerListParamsBillingCountryVc, CustomerListParamsBillingCountryWs, CustomerListParamsBillingCountrySm, CustomerListParamsBillingCountrySt, CustomerListParamsBillingCountrySa, CustomerListParamsBillingCountrySn, CustomerListParamsBillingCountryRs, CustomerListParamsBillingCountrySc, CustomerListParamsBillingCountrySl, CustomerListParamsBillingCountrySg, CustomerListParamsBillingCountrySx, CustomerListParamsBillingCountrySk, CustomerListParamsBillingCountrySi, CustomerListParamsBillingCountrySb, CustomerListParamsBillingCountrySo, CustomerListParamsBillingCountryZa, CustomerListParamsBillingCountryGs, CustomerListParamsBillingCountrySS, CustomerListParamsBillingCountryEs, CustomerListParamsBillingCountryLk, CustomerListParamsBillingCountrySd, CustomerListParamsBillingCountrySr, CustomerListParamsBillingCountrySj, CustomerListParamsBillingCountrySz, CustomerListParamsBillingCountrySe, CustomerListParamsBillingCountryCh, CustomerListParamsBillingCountrySy, CustomerListParamsBillingCountryTw, CustomerListParamsBillingCountryTj, CustomerListParamsBillingCountryTz, CustomerListParamsBillingCountryTh, CustomerListParamsBillingCountryTl, CustomerListParamsBillingCountryTg, CustomerListParamsBillingCountryTk, CustomerListParamsBillingCountryTo, CustomerListParamsBillingCountryTt, CustomerListParamsBillingCountryTn, CustomerListParamsBillingCountryTr, CustomerListParamsBillingCountryTm, CustomerListParamsBillingCountryTc, CustomerListParamsBillingCountryTv, CustomerListParamsBillingCountryUg, CustomerListParamsBillingCountryUa, CustomerListParamsBillingCountryAe, CustomerListParamsBillingCountryGB, CustomerListParamsBillingCountryUm, CustomerListParamsBillingCountryUs, CustomerListParamsBillingCountryUy, CustomerListParamsBillingCountryUz, CustomerListParamsBillingCountryVu, CustomerListParamsBillingCountryVe, CustomerListParamsBillingCountryVn, CustomerListParamsBillingCountryVg, CustomerListParamsBillingCountryVi, CustomerListParamsBillingCountryWf, CustomerListParamsBillingCountryEh, CustomerListParamsBillingCountryYe, CustomerListParamsBillingCountryZm, CustomerListParamsBillingCountryZw:
		return true
	}
	return false
}

// The field that sets the order of the list. The default is `created_at`.
// Customers with the same value are in `created_at` order, then in `customer_id`
// order. These orders also follow `sort_order`.
type CustomerListParamsSortBy string

const (
	CustomerListParamsSortByCreatedAt CustomerListParamsSortBy = "created_at"
	CustomerListParamsSortByName      CustomerListParamsSortBy = "name"
)

func (r CustomerListParamsSortBy) IsKnown() bool {
	switch r {
	case CustomerListParamsSortByCreatedAt, CustomerListParamsSortByName:
		return true
	}
	return false
}

// The direction of the sort. The default is `desc`.
type CustomerListParamsSortOrder string

const (
	CustomerListParamsSortOrderAsc  CustomerListParamsSortOrder = "asc"
	CustomerListParamsSortOrderDesc CustomerListParamsSortOrder = "desc"
)

func (r CustomerListParamsSortOrder) IsKnown() bool {
	switch r {
	case CustomerListParamsSortOrderAsc, CustomerListParamsSortOrderDesc:
		return true
	}
	return false
}

type CustomerListEntitlementGrantsParams struct {
	// Filter by integration type (e.g. `feature_flag`)
	IntegrationType param.Field[CustomerListEntitlementGrantsParamsIntegrationType] `query:"integration_type"`
	// Page number (default 0)
	PageNumber param.Field[int64] `query:"page_number"`
	// Page size (default 10, max 100)
	PageSize param.Field[int64] `query:"page_size"`
	// Filter by grant status
	Status param.Field[CustomerListEntitlementGrantsParamsStatus] `query:"status"`
}

// URLQuery serializes [CustomerListEntitlementGrantsParams]'s query parameters as
// `url.Values`.
func (r CustomerListEntitlementGrantsParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter by integration type (e.g. `feature_flag`)
type CustomerListEntitlementGrantsParamsIntegrationType string

const (
	CustomerListEntitlementGrantsParamsIntegrationTypeDiscord      CustomerListEntitlementGrantsParamsIntegrationType = "discord"
	CustomerListEntitlementGrantsParamsIntegrationTypeTelegram     CustomerListEntitlementGrantsParamsIntegrationType = "telegram"
	CustomerListEntitlementGrantsParamsIntegrationTypeGitHub       CustomerListEntitlementGrantsParamsIntegrationType = "github"
	CustomerListEntitlementGrantsParamsIntegrationTypeFigma        CustomerListEntitlementGrantsParamsIntegrationType = "figma"
	CustomerListEntitlementGrantsParamsIntegrationTypeFramer       CustomerListEntitlementGrantsParamsIntegrationType = "framer"
	CustomerListEntitlementGrantsParamsIntegrationTypeNotion       CustomerListEntitlementGrantsParamsIntegrationType = "notion"
	CustomerListEntitlementGrantsParamsIntegrationTypeDigitalFiles CustomerListEntitlementGrantsParamsIntegrationType = "digital_files"
	CustomerListEntitlementGrantsParamsIntegrationTypeLicenseKey   CustomerListEntitlementGrantsParamsIntegrationType = "license_key"
	CustomerListEntitlementGrantsParamsIntegrationTypeFeatureFlag  CustomerListEntitlementGrantsParamsIntegrationType = "feature_flag"
)

func (r CustomerListEntitlementGrantsParamsIntegrationType) IsKnown() bool {
	switch r {
	case CustomerListEntitlementGrantsParamsIntegrationTypeDiscord, CustomerListEntitlementGrantsParamsIntegrationTypeTelegram, CustomerListEntitlementGrantsParamsIntegrationTypeGitHub, CustomerListEntitlementGrantsParamsIntegrationTypeFigma, CustomerListEntitlementGrantsParamsIntegrationTypeFramer, CustomerListEntitlementGrantsParamsIntegrationTypeNotion, CustomerListEntitlementGrantsParamsIntegrationTypeDigitalFiles, CustomerListEntitlementGrantsParamsIntegrationTypeLicenseKey, CustomerListEntitlementGrantsParamsIntegrationTypeFeatureFlag:
		return true
	}
	return false
}

// Filter by grant status
type CustomerListEntitlementGrantsParamsStatus string

const (
	CustomerListEntitlementGrantsParamsStatusPending   CustomerListEntitlementGrantsParamsStatus = "Pending"
	CustomerListEntitlementGrantsParamsStatusDelivered CustomerListEntitlementGrantsParamsStatus = "Delivered"
	CustomerListEntitlementGrantsParamsStatusFailed    CustomerListEntitlementGrantsParamsStatus = "Failed"
	CustomerListEntitlementGrantsParamsStatusRevoked   CustomerListEntitlementGrantsParamsStatus = "Revoked"
)

func (r CustomerListEntitlementGrantsParamsStatus) IsKnown() bool {
	switch r {
	case CustomerListEntitlementGrantsParamsStatusPending, CustomerListEntitlementGrantsParamsStatusDelivered, CustomerListEntitlementGrantsParamsStatusFailed, CustomerListEntitlementGrantsParamsStatusRevoked:
		return true
	}
	return false
}

type CustomerGetPaymentMethodsParams struct {
	// ISO country code alpha2 variant
	BillingCountry param.Field[CountryCode] `query:"billing_country"`
	Currency       param.Field[Currency]    `query:"currency"`
}

// URLQuery serializes [CustomerGetPaymentMethodsParams]'s query parameters as
// `url.Values`.
func (r CustomerGetPaymentMethodsParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
