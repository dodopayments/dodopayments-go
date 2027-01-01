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

// EntitlementGrantService contains methods and other services that help with
// interacting with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewEntitlementGrantService] method instead.
type EntitlementGrantService struct {
	Options []option.RequestOption
}

// NewEntitlementGrantService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewEntitlementGrantService(opts ...option.RequestOption) (r *EntitlementGrantService) {
	r = &EntitlementGrantService{}
	r.Options = opts
	return
}

// POST /entitlements/{id}/grants (public API). Gives a digital files or feature
// flag entitlement to a customer with no payment, for example to a customer that
// you imported.
func (r *EntitlementGrantService) New(ctx context.Context, id string, body EntitlementGrantNewParams, opts ...option.RequestOption) (res *EntitlementGrant, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("entitlements/%s/grants", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// PATCH /entitlements/{id}/grants/{grant_id} (public API). Only a license key
// grant that has a key accepts it.
func (r *EntitlementGrantService) Update(ctx context.Context, id string, grantID string, body EntitlementGrantUpdateParams, opts ...option.RequestOption) (res *EntitlementGrant, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return nil, err
	}
	if grantID == "" {
		err = errors.New("missing required grant_id parameter")
		return nil, err
	}
	if grantID == "." || grantID == ".." {
		err = errors.New(`invalid grant_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("entitlements/%s/grants/%s", url.PathEscape(id), url.PathEscape(grantID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// GET /entitlements/{id}/grants (public API)
func (r *EntitlementGrantService) List(ctx context.Context, id string, query EntitlementGrantListParams, opts ...option.RequestOption) (res *pagination.DefaultPageNumberPagination[EntitlementGrant], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("entitlements/%s/grants", url.PathEscape(id))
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

// GET /entitlements/{id}/grants (public API)
func (r *EntitlementGrantService) ListAutoPaging(ctx context.Context, id string, query EntitlementGrantListParams, opts ...option.RequestOption) *pagination.DefaultPageNumberPaginationAutoPager[EntitlementGrant] {
	return pagination.NewDefaultPageNumberPaginationAutoPager(r.List(ctx, id, query, opts...))
}

// For entitlements whose license-key config uses `manual` fulfillment, grants are
// created in the `pending` state without a key. Call this endpoint to deliver the
// key: the grant moves to `delivered`, the customer is emailed the key, and the
// `license_key.created` and `entitlement_grant.delivered` webhook events are sent.
func (r *EntitlementGrantService) FulfillLicenseKey(ctx context.Context, grantID string, body EntitlementGrantFulfillLicenseKeyParams, opts ...option.RequestOption) (res *EntitlementGrant, err error) {
	opts = slices.Concat(r.Options, opts)
	if grantID == "" {
		err = errors.New("missing required grant_id parameter")
		return nil, err
	}
	if grantID == "." || grantID == ".." {
		err = errors.New(`invalid grant_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("grants/%s/license-key", url.PathEscape(grantID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// GET /entitlements/grants (public API)
func (r *EntitlementGrantService) ListAll(ctx context.Context, query EntitlementGrantListAllParams, opts ...option.RequestOption) (res *pagination.DefaultPageNumberPagination[EntitlementGrant], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "entitlements/grants"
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

// GET /entitlements/grants (public API)
func (r *EntitlementGrantService) ListAllAutoPaging(ctx context.Context, query EntitlementGrantListAllParams, opts ...option.RequestOption) *pagination.DefaultPageNumberPaginationAutoPager[EntitlementGrant] {
	return pagination.NewDefaultPageNumberPaginationAutoPager(r.ListAll(ctx, query, opts...))
}

// Revoke a single grant. Idempotent: re-revoking an already-revoked grant returns
// the grant in its current state.
func (r *EntitlementGrantService) Revoke(ctx context.Context, id string, grantID string, opts ...option.RequestOption) (res *EntitlementGrant, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return nil, err
	}
	if grantID == "" {
		err = errors.New("missing required grant_id parameter")
		return nil, err
	}
	if grantID == "." || grantID == ".." {
		err = errors.New(`invalid grant_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("entitlements/%s/grants/%s", url.PathEscape(id), url.PathEscape(grantID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Detailed view of a single entitlement grant: who it's for, its lifecycle state,
// and any integration-specific delivery payload.
type EntitlementGrant struct {
	// Unique identifier of the grant.
	ID string `json:"id" api:"required"`
	// Brand id this grant belongs to.
	BrandID string `json:"brand_id" api:"required"`
	// Identifier of the business that owns the grant.
	BusinessID string `json:"business_id" api:"required"`
	// Timestamp when the grant was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Identifier of the customer the grant was issued to.
	CustomerID string `json:"customer_id" api:"required"`
	// Identifier of the entitlement this grant was issued from.
	EntitlementID string `json:"entitlement_id" api:"required"`
	// The integration type of the grant's entitlement (e.g. `license_key`).
	IntegrationType EntitlementIntegrationType `json:"integration_type" api:"required"`
	// Arbitrary key-value metadata recorded on the grant.
	Metadata Metadata `json:"metadata" api:"required"`
	// Lifecycle status of the grant.
	Status EntitlementGrantStatus `json:"status" api:"required"`
	// Timestamp when the grant was last modified.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Timestamp when the grant transitioned to `delivered`, when applicable.
	DeliveredAt time.Time `json:"delivered_at" api:"nullable" format:"date-time"`
	// Digital-product-delivery payload, present when the entitlement integration is
	// `digital_files`.
	DigitalProductDelivery DigitalProductDelivery `json:"digital_product_delivery" api:"nullable"`
	// Machine-readable code reported when delivery failed, when applicable.
	ErrorCode string `json:"error_code" api:"nullable"`
	// Human-readable message reported when delivery failed, when applicable.
	ErrorMessage string `json:"error_message" api:"nullable"`
	// Typed feature payload, present only when the entitlement integration is
	// `feature_flag`; `null` for every other integration type.
	Feature Feature `json:"feature" api:"nullable"`
	// License-key delivery payload, present when the entitlement integration is
	// `license_key`.
	LicenseKey LicenseKeyGrant `json:"license_key" api:"nullable"`
	// Timestamp when `oauth_url` stops being valid, when applicable.
	OAuthExpiresAt time.Time `json:"oauth_expires_at" api:"nullable" format:"date-time"`
	// Customer-facing OAuth URL for OAuth-style integrations. Populated during the
	// customer-portal accept flow; `null` until the customer completes that step, and
	// on grants for non-OAuth integrations.
	OAuthURL string `json:"oauth_url" api:"nullable"`
	// Identifier of the payment that triggered this grant, when applicable.
	PaymentID string `json:"payment_id" api:"nullable"`
	// Reason recorded when the grant was revoked, when applicable.
	RevocationReason string `json:"revocation_reason" api:"nullable"`
	// Timestamp when the grant transitioned to `revoked`, when applicable.
	RevokedAt time.Time `json:"revoked_at" api:"nullable" format:"date-time"`
	// Identifier of the subscription that triggered this grant, when applicable.
	SubscriptionID string               `json:"subscription_id" api:"nullable"`
	JSON           entitlementGrantJSON `json:"-"`
}

// entitlementGrantJSON contains the JSON metadata for the struct
// [EntitlementGrant]
type entitlementGrantJSON struct {
	ID                     apijson.Field
	BrandID                apijson.Field
	BusinessID             apijson.Field
	CreatedAt              apijson.Field
	CustomerID             apijson.Field
	EntitlementID          apijson.Field
	IntegrationType        apijson.Field
	Metadata               apijson.Field
	Status                 apijson.Field
	UpdatedAt              apijson.Field
	DeliveredAt            apijson.Field
	DigitalProductDelivery apijson.Field
	ErrorCode              apijson.Field
	ErrorMessage           apijson.Field
	Feature                apijson.Field
	LicenseKey             apijson.Field
	OAuthExpiresAt         apijson.Field
	OAuthURL               apijson.Field
	PaymentID              apijson.Field
	RevocationReason       apijson.Field
	RevokedAt              apijson.Field
	SubscriptionID         apijson.Field
	raw                    string
	ExtraFields            map[string]apijson.Field
}

func (r *EntitlementGrant) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r entitlementGrantJSON) RawJSON() string {
	return r.raw
}

// Lifecycle status of the grant.
type EntitlementGrantStatus string

const (
	EntitlementGrantStatusPending   EntitlementGrantStatus = "Pending"
	EntitlementGrantStatusDelivered EntitlementGrantStatus = "Delivered"
	EntitlementGrantStatusFailed    EntitlementGrantStatus = "Failed"
	EntitlementGrantStatusRevoked   EntitlementGrantStatus = "Revoked"
)

func (r EntitlementGrantStatus) IsKnown() bool {
	switch r {
	case EntitlementGrantStatusPending, EntitlementGrantStatusDelivered, EntitlementGrantStatusFailed, EntitlementGrantStatusRevoked:
		return true
	}
	return false
}

// License-key delivery payload, present on grants for `license_key` entitlements.
// The grant's top-level `status` is the source of truth for the grant's lifecycle.
type LicenseKeyGrant struct {
	// Identifier of the issued license key.
	ID string `json:"id" api:"required"`
	// Number of instances currently active. Activation increments it and deactivation
	// decrements it, so it is a live count and not a total.
	ActivationsUsed int64 `json:"activations_used" api:"required"`
	// Issued license key.
	Key string `json:"key" api:"required" format:"password"`
	// Current status of the license key. Activation fails unless it is `active`, so a
	// client can warn before the customer tries.
	Status LicenseKeyStatus `json:"status" api:"required"`
	// Maximum activations allowed by the entitlement, when set.
	ActivationsLimit int64 `json:"activations_limit" api:"nullable"`
	// When the license key expires, when applicable.
	ExpiresAt time.Time `json:"expires_at" api:"nullable" format:"date-time"`
	// The ID of the license key on the platform that the business used before Dodo, if
	// it gave one. The customer portal always sends null.
	ExternalLicenseID string              `json:"external_license_id" api:"nullable"`
	JSON              licenseKeyGrantJSON `json:"-"`
}

// licenseKeyGrantJSON contains the JSON metadata for the struct [LicenseKeyGrant]
type licenseKeyGrantJSON struct {
	ID                apijson.Field
	ActivationsUsed   apijson.Field
	Key               apijson.Field
	Status            apijson.Field
	ActivationsLimit  apijson.Field
	ExpiresAt         apijson.Field
	ExternalLicenseID apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *LicenseKeyGrant) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r licenseKeyGrantJSON) RawJSON() string {
	return r.raw
}

type EntitlementGrantNewParams struct {
	// The customer that gets the entitlement.
	CustomerID param.Field[string] `json:"customer_id" api:"required"`
	// A subscription of the customer whose current product has the entitlement. The
	// grant then follows the subscription: Dodo revokes it on hold and restores it on
	// resume. Omit it for a grant that stays until you revoke it.
	SubscriptionID param.Field[string] `json:"subscription_id"`
}

func (r EntitlementGrantNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type EntitlementGrantUpdateParams struct {
	// The fields of the license key of the grant.
	LicenseKey param.Field[EntitlementGrantUpdateParamsLicenseKey] `json:"license_key"`
	// Links the grant and its license key to a subscription of the same customer. The
	// subscription then turns the key off and on, and Dodo makes no second key for it.
	// You cannot send `null`.
	SubscriptionID param.Field[string] `json:"subscription_id"`
}

func (r EntitlementGrantUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The fields of the license key of the grant.
type EntitlementGrantUpdateParamsLicenseKey struct {
	// The ID of the license key on the platform that you used before Dodo. It must be
	// unique in your business. Use `null` to remove the ID, or omit this field to
	// leave it unchanged.
	ExternalLicenseID param.Field[string] `json:"external_license_id"`
}

func (r EntitlementGrantUpdateParamsLicenseKey) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type EntitlementGrantListParams struct {
	// Filter by customer ID
	CustomerID param.Field[string] `query:"customer_id"`
	// Filter by the ID of the license key on the platform that you used before Dodo
	ExternalLicenseID param.Field[string] `query:"external_license_id"`
	// Page number (default 0)
	PageNumber param.Field[int64] `query:"page_number"`
	// Page size (default 10, max 100)
	PageSize param.Field[int64] `query:"page_size"`
	// Filter by grant status
	Status param.Field[EntitlementGrantListParamsStatus] `query:"status"`
}

// URLQuery serializes [EntitlementGrantListParams]'s query parameters as
// `url.Values`.
func (r EntitlementGrantListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter by grant status
type EntitlementGrantListParamsStatus string

const (
	EntitlementGrantListParamsStatusPending   EntitlementGrantListParamsStatus = "Pending"
	EntitlementGrantListParamsStatusDelivered EntitlementGrantListParamsStatus = "Delivered"
	EntitlementGrantListParamsStatusFailed    EntitlementGrantListParamsStatus = "Failed"
	EntitlementGrantListParamsStatusRevoked   EntitlementGrantListParamsStatus = "Revoked"
)

func (r EntitlementGrantListParamsStatus) IsKnown() bool {
	switch r {
	case EntitlementGrantListParamsStatusPending, EntitlementGrantListParamsStatusDelivered, EntitlementGrantListParamsStatusFailed, EntitlementGrantListParamsStatusRevoked:
		return true
	}
	return false
}

type EntitlementGrantFulfillLicenseKeyParams struct {
	// The license key value to deliver to the customer.
	Key param.Field[string] `json:"key" api:"required" format:"password"`
	// Per-key activation limit. Defaults to the entitlement's license-key
	// configuration.
	ActivationsLimit param.Field[int64] `json:"activations_limit"`
	// When the key expires. Defaults to the duration in the entitlement's license-key
	// configuration.
	ExpiresAt param.Field[time.Time] `json:"expires_at" format:"date-time"`
}

func (r EntitlementGrantFulfillLicenseKeyParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type EntitlementGrantListAllParams struct {
	// Filter by the ID of the license key on the platform that you used before Dodo.
	// The ID is unique in your business, thus the list has zero or one grant.
	ExternalLicenseID param.Field[string] `query:"external_license_id"`
	// Page number (default 0)
	PageNumber param.Field[int64] `query:"page_number"`
	// Page size (default 10, max 100)
	PageSize param.Field[int64] `query:"page_size"`
}

// URLQuery serializes [EntitlementGrantListAllParams]'s query parameters as
// `url.Values`.
func (r EntitlementGrantListAllParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
