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
)

// BrandService contains methods and other services that help with interacting with
// the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBrandService] method instead.
type BrandService struct {
	Options  []option.RequestOption
	Policies *BrandPolicyService
}

// NewBrandService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewBrandService(opts ...option.RequestOption) (r *BrandService) {
	r = &BrandService{}
	r.Options = opts
	r.Policies = NewBrandPolicyService(opts...)
	return
}

func (r *BrandService) New(ctx context.Context, body BrandNewParams, opts ...option.RequestOption) (res *Brand, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "brands"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Thin handler just calls `get_brand` and wraps in `Json(...)`
func (r *BrandService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *Brand, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("brands/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

func (r *BrandService) Update(ctx context.Context, id string, body BrandUpdateParams, opts ...option.RequestOption) (res *Brand, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("brands/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

func (r *BrandService) List(ctx context.Context, query BrandListParams, opts ...option.RequestOption) (res *BrandListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "brands"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Archive a brand. Its products, live subscriptions, product collections, and
// active website domains move to the `move_products_to` brand. Archive is
// permanent.
func (r *BrandService) Archive(ctx context.Context, id string, body BrandArchiveParams, opts ...option.RequestOption) (res *BrandArchiveResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("brands/%s/archive", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

func (r *BrandService) UpdateImages(ctx context.Context, id string, opts ...option.RequestOption) (res *BrandUpdateImagesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("brands/%s/images", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, nil, &res, opts...)
	return res, err
}

type Brand struct {
	BrandID             string                  `json:"brand_id" api:"required"`
	BusinessID          string                  `json:"business_id" api:"required"`
	Enabled             bool                    `json:"enabled" api:"required"`
	StatementDescriptor string                  `json:"statement_descriptor" api:"required"`
	VerificationEnabled bool                    `json:"verification_enabled" api:"required"`
	VerificationStatus  BrandVerificationStatus `json:"verification_status" api:"required"`
	// Time the brand was archived. Null for an active brand.
	ArchivedAt  time.Time `json:"archived_at" api:"nullable" format:"date-time"`
	Description string    `json:"description" api:"nullable"`
	Image       string    `json:"image" api:"nullable"`
	Name        string    `json:"name" api:"nullable"`
	// Incase the brand verification fails or is put on hold
	ReasonForHold string    `json:"reason_for_hold" api:"nullable"`
	SupportEmail  string    `json:"support_email" api:"nullable"`
	URL           string    `json:"url" api:"nullable"`
	JSON          brandJSON `json:"-"`
}

// brandJSON contains the JSON metadata for the struct [Brand]
type brandJSON struct {
	BrandID             apijson.Field
	BusinessID          apijson.Field
	Enabled             apijson.Field
	StatementDescriptor apijson.Field
	VerificationEnabled apijson.Field
	VerificationStatus  apijson.Field
	ArchivedAt          apijson.Field
	Description         apijson.Field
	Image               apijson.Field
	Name                apijson.Field
	ReasonForHold       apijson.Field
	SupportEmail        apijson.Field
	URL                 apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *Brand) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r brandJSON) RawJSON() string {
	return r.raw
}

type BrandVerificationStatus string

const (
	BrandVerificationStatusSuccess BrandVerificationStatus = "Success"
	BrandVerificationStatusFail    BrandVerificationStatus = "Fail"
	BrandVerificationStatusReview  BrandVerificationStatus = "Review"
	BrandVerificationStatusHold    BrandVerificationStatus = "Hold"
)

func (r BrandVerificationStatus) IsKnown() bool {
	switch r {
	case BrandVerificationStatusSuccess, BrandVerificationStatusFail, BrandVerificationStatusReview, BrandVerificationStatusHold:
		return true
	}
	return false
}

type BrandListResponse struct {
	// List of brands for this business
	Items []Brand `json:"items" api:"required"`
	// The active website domains of the business, the oldest first. The `brand_id` of
	// each domain is its brand, and the business id is the primary brand. The response
	// does not have this field while website approval is not available.
	WebsiteDomains []BrandListResponseWebsiteDomain `json:"website_domains"`
	JSON           brandListResponseJSON            `json:"-"`
}

// brandListResponseJSON contains the JSON metadata for the struct
// [BrandListResponse]
type brandListResponseJSON struct {
	Items          apijson.Field
	WebsiteDomains apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *BrandListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r brandListResponseJSON) RawJSON() string {
	return r.raw
}

type BrandListResponseWebsiteDomain struct {
	// False when the reviewer failed the domain with no appeal.
	AppealAllowed bool `json:"appeal_allowed" api:"required"`
	// The brand of the domain. The business id is the primary brand.
	BrandID string `json:"brand_id" api:"required"`
	// True when the merchant can send an appeal now. A domain gets one appeal.
	CanAppeal bool `json:"can_appeal" api:"required"`
	// True when the reviewer lets the merchant change this on hold or failed domain
	// and submit it again. The merchant deletes it and adds the changed domain, which
	// gets a new review.
	CanResubmit bool      `json:"can_resubmit" api:"required"`
	CreatedAt   time.Time `json:"created_at" api:"required" format:"date-time"`
	// The normalized name, for example `cakecoco.com`.
	DomainName string `json:"domain_name" api:"required"`
	// True when a shared host, for example `vercel.app`, gives the domain. The
	// approval applies only to this host.
	SharedHost bool `json:"shared_host" api:"required"`
	// The review state of a website domain. The order matches the Postgres enum.
	Status BrandListResponseWebsiteDomainsStatus `json:"status" api:"required"`
	// The pages that the merchant sent, the oldest first, for example
	// `https://cakecoco.com/pricing`. The review is for the full host. Empty for a
	// domain that Dodo Payments found in earlier payments, and for a domain that is
	// older than this field.
	SubmittedURLs   []string `json:"submitted_urls" api:"required"`
	WebsiteDomainID string   `json:"website_domain_id" api:"required"`
	// The last appeal of the domain. Null when the domain has no appeal, and after a
	// reviewer reopened the domain.
	Appeal BrandListResponseWebsiteDomainsAppeal `json:"appeal" api:"nullable"`
	// The reason of a failed review.
	FailureReason string `json:"failure_reason" api:"nullable"`
	// The reason of an on hold domain. The merchant answers the request for
	// information.
	HoldReason string                             `json:"hold_reason" api:"nullable"`
	JSON       brandListResponseWebsiteDomainJSON `json:"-"`
}

// brandListResponseWebsiteDomainJSON contains the JSON metadata for the struct
// [BrandListResponseWebsiteDomain]
type brandListResponseWebsiteDomainJSON struct {
	AppealAllowed   apijson.Field
	BrandID         apijson.Field
	CanAppeal       apijson.Field
	CanResubmit     apijson.Field
	CreatedAt       apijson.Field
	DomainName      apijson.Field
	SharedHost      apijson.Field
	Status          apijson.Field
	SubmittedURLs   apijson.Field
	WebsiteDomainID apijson.Field
	Appeal          apijson.Field
	FailureReason   apijson.Field
	HoldReason      apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *BrandListResponseWebsiteDomain) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r brandListResponseWebsiteDomainJSON) RawJSON() string {
	return r.raw
}

// The review state of a website domain. The order matches the Postgres enum.
type BrandListResponseWebsiteDomainsStatus string

const (
	BrandListResponseWebsiteDomainsStatusDraft       BrandListResponseWebsiteDomainsStatus = "draft"
	BrandListResponseWebsiteDomainsStatusUnderReview BrandListResponseWebsiteDomainsStatus = "under_review"
	BrandListResponseWebsiteDomainsStatusOnHold      BrandListResponseWebsiteDomainsStatus = "on_hold"
	BrandListResponseWebsiteDomainsStatusApproved    BrandListResponseWebsiteDomainsStatus = "approved"
	BrandListResponseWebsiteDomainsStatusFailed      BrandListResponseWebsiteDomainsStatus = "failed"
)

func (r BrandListResponseWebsiteDomainsStatus) IsKnown() bool {
	switch r {
	case BrandListResponseWebsiteDomainsStatusDraft, BrandListResponseWebsiteDomainsStatusUnderReview, BrandListResponseWebsiteDomainsStatusOnHold, BrandListResponseWebsiteDomainsStatusApproved, BrandListResponseWebsiteDomainsStatusFailed:
		return true
	}
	return false
}

// The last appeal of the domain. Null when the domain has no appeal, and after a
// reviewer reopened the domain.
type BrandListResponseWebsiteDomainsAppeal struct {
	// What the merchant changed after the failed review.
	Note   string                                      `json:"note" api:"required"`
	SentAt time.Time                                   `json:"sent_at" api:"required" format:"date-time"`
	Status BrandListResponseWebsiteDomainsAppealStatus `json:"status" api:"required"`
	// Null while the appeal waits for a review.
	DecidedAt time.Time `json:"decided_at" api:"nullable" format:"date-time"`
	// A page of the domain that shows the change.
	URL  string                                    `json:"url" api:"nullable"`
	JSON brandListResponseWebsiteDomainsAppealJSON `json:"-"`
}

// brandListResponseWebsiteDomainsAppealJSON contains the JSON metadata for the
// struct [BrandListResponseWebsiteDomainsAppeal]
type brandListResponseWebsiteDomainsAppealJSON struct {
	Note        apijson.Field
	SentAt      apijson.Field
	Status      apijson.Field
	DecidedAt   apijson.Field
	URL         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BrandListResponseWebsiteDomainsAppeal) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r brandListResponseWebsiteDomainsAppealJSON) RawJSON() string {
	return r.raw
}

type BrandListResponseWebsiteDomainsAppealStatus string

const (
	BrandListResponseWebsiteDomainsAppealStatusPending  BrandListResponseWebsiteDomainsAppealStatus = "pending"
	BrandListResponseWebsiteDomainsAppealStatusApproved BrandListResponseWebsiteDomainsAppealStatus = "approved"
	BrandListResponseWebsiteDomainsAppealStatusRejected BrandListResponseWebsiteDomainsAppealStatus = "rejected"
)

func (r BrandListResponseWebsiteDomainsAppealStatus) IsKnown() bool {
	switch r {
	case BrandListResponseWebsiteDomainsAppealStatusPending, BrandListResponseWebsiteDomainsAppealStatusApproved, BrandListResponseWebsiteDomainsAppealStatusRejected:
		return true
	}
	return false
}

type BrandArchiveResponse struct {
	// Time the brand was archived.
	ArchivedAt time.Time `json:"archived_at" api:"required" format:"date-time"`
	// The archived brand.
	BrandID string `json:"brand_id" api:"required"`
	// Count of product collections moved to the target brand.
	CollectionsMoved int64 `json:"collections_moved" api:"required"`
	// Count of products moved to the target brand.
	ProductsMoved int64 `json:"products_moved" api:"required"`
	// Count of live subscriptions moved to the target brand.
	SubscriptionsMoved int64 `json:"subscriptions_moved" api:"required"`
	// The number of active website domains that moved to the target brand.
	WebsiteDomainsMoved int64 `json:"website_domains_moved" api:"required"`
	// Brand that received the moved records. Null when no target was given.
	MovedToBrandID string                   `json:"moved_to_brand_id" api:"nullable"`
	JSON           brandArchiveResponseJSON `json:"-"`
}

// brandArchiveResponseJSON contains the JSON metadata for the struct
// [BrandArchiveResponse]
type brandArchiveResponseJSON struct {
	ArchivedAt          apijson.Field
	BrandID             apijson.Field
	CollectionsMoved    apijson.Field
	ProductsMoved       apijson.Field
	SubscriptionsMoved  apijson.Field
	WebsiteDomainsMoved apijson.Field
	MovedToBrandID      apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *BrandArchiveResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r brandArchiveResponseJSON) RawJSON() string {
	return r.raw
}

type BrandUpdateImagesResponse struct {
	// UUID that will be used as the image identifier/key suffix
	ImageID string `json:"image_id" api:"required" format:"uuid"`
	// Presigned URL to upload the image
	URL  string                        `json:"url" api:"required"`
	JSON brandUpdateImagesResponseJSON `json:"-"`
}

// brandUpdateImagesResponseJSON contains the JSON metadata for the struct
// [BrandUpdateImagesResponse]
type brandUpdateImagesResponseJSON struct {
	ImageID     apijson.Field
	URL         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BrandUpdateImagesResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r brandUpdateImagesResponseJSON) RawJSON() string {
	return r.raw
}

type BrandNewParams struct {
	Description         param.Field[string] `json:"description"`
	Name                param.Field[string] `json:"name"`
	StatementDescriptor param.Field[string] `json:"statement_descriptor"`
	SupportEmail        param.Field[string] `json:"support_email"`
	URL                 param.Field[string] `json:"url"`
}

func (r BrandNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type BrandUpdateParams struct {
	Description param.Field[string] `json:"description"`
	// The UUID you got back from the presigned‐upload call
	ImageID             param.Field[string] `json:"image_id" format:"uuid"`
	Name                param.Field[string] `json:"name"`
	StatementDescriptor param.Field[string] `json:"statement_descriptor"`
	SupportEmail        param.Field[string] `json:"support_email"`
	URL                 param.Field[string] `json:"url"`
}

func (r BrandUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type BrandListParams struct {
	// Set to true to also list archived brands. Default false.
	IncludeArchived param.Field[bool] `query:"include_archived"`
}

// URLQuery serializes [BrandListParams]'s query parameters as `url.Values`.
func (r BrandListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BrandArchiveParams struct {
	// The brand that gets the products, the live subscriptions, the product
	// collections and the active website domains of the brand that you archive. It
	// must be a brand of the same business, and it must not be archived. The primary
	// brand (its brand id is the business id) is a valid target. Omit this field only
	// when the brand has none of these records.
	MoveProductsTo param.Field[string] `json:"move_products_to"`
}

func (r BrandArchiveParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
