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

// UpsellFunnelService contains methods and other services that help with
// interacting with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewUpsellFunnelService] method instead.
type UpsellFunnelService struct {
	Options []option.RequestOption
}

// NewUpsellFunnelService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewUpsellFunnelService(opts ...option.RequestOption) (r *UpsellFunnelService) {
	r = &UpsellFunnelService{}
	r.Options = opts
	return
}

// Adds a funnel with the status `draft` and an empty draft.
func (r *UpsellFunnelService) New(ctx context.Context, body UpsellFunnelNewParams, opts ...option.RequestOption) (res *UpsellFunnel, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "upsell-funnels"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Gives one funnel with its live version and its draft.
func (r *UpsellFunnelService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *UpsellFunnel, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("upsell-funnels/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Changes the name of the funnel. The versions do not change.
func (r *UpsellFunnelService) Update(ctx context.Context, id string, body UpsellFunnelUpdateParams, opts ...option.RequestOption) (res *UpsellFunnel, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("upsell-funnels/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Lists the funnels of the business, the newest first.
func (r *UpsellFunnelService) List(ctx context.Context, query UpsellFunnelListParams, opts ...option.RequestOption) (res *pagination.DefaultPageNumberPagination[UpsellFunnelListItem], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "upsell-funnels"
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

// Lists the funnels of the business, the newest first.
func (r *UpsellFunnelService) ListAutoPaging(ctx context.Context, query UpsellFunnelListParams, opts ...option.RequestOption) *pagination.DefaultPageNumberPaginationAutoPager[UpsellFunnelListItem] {
	return pagination.NewDefaultPageNumberPaginationAutoPager(r.List(ctx, query, opts...))
}

// Archives the funnel. A live funnel stops its offers. The funnel keeps its offers
// for a restore.
func (r *UpsellFunnelService) Archive(ctx context.Context, id string, opts ...option.RequestOption) (res *UpsellFunnel, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("upsell-funnels/%s/archive", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Makes the draft the live version of the funnel.
func (r *UpsellFunnelService) Publish(ctx context.Context, id string, opts ...option.RequestOption) (res *UpsellFunnel, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("upsell-funnels/%s/publish", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Puts an archived funnel back to `draft`.
func (r *UpsellFunnelService) Restore(ctx context.Context, id string, opts ...option.RequestOption) (res *UpsellFunnel, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("upsell-funnels/%s/restore", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Gives the products and the collections that live funnels hold, and the products
// that can be an upgrade of `upgrade_from`. A publish can still refuse a product.
func (r *UpsellFunnelService) GetProductOptions(ctx context.Context, query UpsellFunnelGetProductOptionsParams, opts ...option.RequestOption) (res *UpsellProductOptions, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "upsell-funnels/product-options"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Gives the result of each offer of one version, and the paths of the customers.
// The counts can be some minutes late.
func (r *UpsellFunnelService) GetReport(ctx context.Context, id string, query UpsellFunnelGetReportParams, opts ...option.RequestOption) (res *UpsellReport, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("upsell-funnels/%s/report", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Stops the offers of a live funnel. The funnel goes back to `draft` and keeps its
// offers.
func (r *UpsellFunnelService) Unpublish(ctx context.Context, id string, opts ...option.RequestOption) (res *UpsellFunnel, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("upsell-funnels/%s/unpublish", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Replaces the draft of the funnel. The live version does not change until the
// next publish. The response has new offer IDs, which the next request can use as
// offer keys.
func (r *UpsellFunnelService) UpdateDraft(ctx context.Context, id string, body UpsellFunnelUpdateDraftParams, opts ...option.RequestOption) (res *UpsellFunnel, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("upsell-funnels/%s/draft", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

type UpsellDraftOfferParam struct {
	// The name of the offer in this request. The server gives each saved offer a new
	// ID.
	Key param.Field[string] `json:"key" api:"required"`
	// `purchase` sells one more product. `upgrade` replaces the subscription of the
	// first payment.
	Kind      param.Field[UpsellOfferKind] `json:"kind" api:"required"`
	ProductID param.Field[string]          `json:"product_id" api:"required"`
	// The key of the next offer after an accept. Only the first offer can have it.
	Accepted param.Field[string]                  `json:"accepted"`
	Addons   param.Field[[]UpsellOfferAddonParam] `json:"addons"`
	// A customer who does not match the condition skips the offer.
	Condition param.Field[UpsellOfferConditionUnionParam] `json:"condition"`
	// The key of the next offer after a decline, a skip or a timeout. Only the first
	// offer can have it.
	Declined   param.Field[string] `json:"declined"`
	DiscountID param.Field[string] `json:"discount_id"`
	Headline   param.Field[string] `json:"headline"`
	// 300, 600 or 900 seconds. `null` means that the offer has no timer.
	TimerSeconds param.Field[int64] `json:"timer_seconds"`
}

func (r UpsellDraftOfferParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// An upsell funnel with its live version and its draft.
type UpsellFunnel struct {
	ID        string    `json:"id" api:"required"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	Name      string    `json:"name" api:"required"`
	// The status of an upsell funnel. Only a live funnel shows offers.
	Status    UpsellFunnelStatus `json:"status" api:"required"`
	UpdatedAt time.Time          `json:"updated_at" api:"required" format:"date-time"`
	// The changes that are not published. `null` when a live funnel has no changes.
	Draft UpsellFunnelVersion `json:"draft" api:"nullable"`
	// The version that customers see. `null` when the funnel is not live.
	LiveVersion UpsellFunnelVersion `json:"live_version" api:"nullable"`
	JSON        upsellFunnelJSON    `json:"-"`
}

// upsellFunnelJSON contains the JSON metadata for the struct [UpsellFunnel]
type upsellFunnelJSON struct {
	ID          apijson.Field
	CreatedAt   apijson.Field
	Name        apijson.Field
	Status      apijson.Field
	UpdatedAt   apijson.Field
	Draft       apijson.Field
	LiveVersion apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *UpsellFunnel) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellFunnelJSON) RawJSON() string {
	return r.raw
}

// The full draft of a funnel. It replaces the stored draft.
type UpsellFunnelDraftParam struct {
	Offers param.Field[[]UpsellDraftOfferParam] `json:"offers" api:"required"`
	// One or more products, or exactly one collection.
	Triggers param.Field[[]UpsellFunnelTriggerParam] `json:"triggers" api:"required"`
	// The key of the first offer. Necessary when the draft has offers.
	FirstOffer param.Field[string] `json:"first_offer"`
}

func (r UpsellFunnelDraftParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// `triggers` and `offer_count` come from the live version, or from the draft of a
// funnel that is not live.
type UpsellFunnelListItem struct {
	ID        string    `json:"id" api:"required"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// For a live funnel, `true` means that it has changes to publish. Always `true`
	// for a funnel that is not live.
	HasDraft   bool   `json:"has_draft" api:"required"`
	Name       string `json:"name" api:"required"`
	OfferCount int64  `json:"offer_count" api:"required"`
	// The status of an upsell funnel. Only a live funnel shows offers.
	Status        UpsellFunnelStatus       `json:"status" api:"required"`
	Triggers      []UpsellTriggerSummary   `json:"triggers" api:"required"`
	UpdatedAt     time.Time                `json:"updated_at" api:"required" format:"date-time"`
	LiveVersionID string                   `json:"live_version_id" api:"nullable" format:"uuid"`
	JSON          upsellFunnelListItemJSON `json:"-"`
}

// upsellFunnelListItemJSON contains the JSON metadata for the struct
// [UpsellFunnelListItem]
type upsellFunnelListItemJSON struct {
	ID            apijson.Field
	CreatedAt     apijson.Field
	HasDraft      apijson.Field
	Name          apijson.Field
	OfferCount    apijson.Field
	Status        apijson.Field
	Triggers      apijson.Field
	UpdatedAt     apijson.Field
	LiveVersionID apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *UpsellFunnelListItem) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellFunnelListItemJSON) RawJSON() string {
	return r.raw
}

// The status of an upsell funnel. Only a live funnel shows offers.
type UpsellFunnelStatus string

const (
	UpsellFunnelStatusDraft    UpsellFunnelStatus = "draft"
	UpsellFunnelStatusLive     UpsellFunnelStatus = "live"
	UpsellFunnelStatusArchived UpsellFunnelStatus = "archived"
)

func (r UpsellFunnelStatus) IsKnown() bool {
	switch r {
	case UpsellFunnelStatusDraft, UpsellFunnelStatusLive, UpsellFunnelStatusArchived:
		return true
	}
	return false
}

// A product or a collection that starts the funnel.
type UpsellFunnelTrigger struct {
	// The ID of the product or of the collection.
	RefID string `json:"ref_id" api:"required"`
	// The kind of item that `ref_id` of a trigger names.
	Scope UpsellTriggerScope      `json:"scope" api:"required"`
	JSON  upsellFunnelTriggerJSON `json:"-"`
}

// upsellFunnelTriggerJSON contains the JSON metadata for the struct
// [UpsellFunnelTrigger]
type upsellFunnelTriggerJSON struct {
	RefID       apijson.Field
	Scope       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *UpsellFunnelTrigger) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellFunnelTriggerJSON) RawJSON() string {
	return r.raw
}

// A product or a collection that starts the funnel.
type UpsellFunnelTriggerParam struct {
	// The ID of the product or of the collection.
	RefID param.Field[string] `json:"ref_id" api:"required"`
	// The kind of item that `ref_id` of a trigger names.
	Scope param.Field[UpsellTriggerScope] `json:"scope" api:"required"`
}

func (r UpsellFunnelTriggerParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type UpsellFunnelVersion struct {
	ID        string                `json:"id" api:"required" format:"uuid"`
	Offers    []UpsellOffer         `json:"offers" api:"required"`
	Triggers  []UpsellFunnelTrigger `json:"triggers" api:"required"`
	VersionNo int64                 `json:"version_no" api:"required"`
	// The ID of the first offer.
	FirstOffer string `json:"first_offer" api:"nullable"`
	// `null` for a draft.
	PublishedAt time.Time               `json:"published_at" api:"nullable" format:"date-time"`
	JSON        upsellFunnelVersionJSON `json:"-"`
}

// upsellFunnelVersionJSON contains the JSON metadata for the struct
// [UpsellFunnelVersion]
type upsellFunnelVersionJSON struct {
	ID          apijson.Field
	Offers      apijson.Field
	Triggers    apijson.Field
	VersionNo   apijson.Field
	FirstOffer  apijson.Field
	PublishedAt apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *UpsellFunnelVersion) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellFunnelVersionJSON) RawJSON() string {
	return r.raw
}

type UpsellLiveCollection struct {
	CollectionID string                   `json:"collection_id" api:"required"`
	FunnelID     string                   `json:"funnel_id" api:"required"`
	FunnelName   string                   `json:"funnel_name" api:"required"`
	JSON         upsellLiveCollectionJSON `json:"-"`
}

// upsellLiveCollectionJSON contains the JSON metadata for the struct
// [UpsellLiveCollection]
type upsellLiveCollectionJSON struct {
	CollectionID apijson.Field
	FunnelID     apijson.Field
	FunnelName   apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *UpsellLiveCollection) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellLiveCollectionJSON) RawJSON() string {
	return r.raw
}

type UpsellLiveProduct struct {
	FunnelID   string `json:"funnel_id" api:"required"`
	FunnelName string `json:"funnel_name" api:"required"`
	ProductID  string `json:"product_id" api:"required"`
	// The trigger collection, when the funnel holds the product through a collection.
	CollectionID string                `json:"collection_id" api:"nullable"`
	JSON         upsellLiveProductJSON `json:"-"`
}

// upsellLiveProductJSON contains the JSON metadata for the struct
// [UpsellLiveProduct]
type upsellLiveProductJSON struct {
	FunnelID     apijson.Field
	FunnelName   apijson.Field
	ProductID    apijson.Field
	CollectionID apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *UpsellLiveProduct) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellLiveProductJSON) RawJSON() string {
	return r.raw
}

// An offer of a version. A client can send the IDs back as the keys of a draft.
type UpsellOffer struct {
	// The ID of the offer. Each save of the draft gives new IDs.
	ID     string             `json:"id" api:"required"`
	Addons []UpsellOfferAddon `json:"addons" api:"required"`
	// `purchase` sells one more product. `upgrade` replaces the subscription of the
	// first payment.
	Kind      UpsellOfferKind `json:"kind" api:"required"`
	ProductID string          `json:"product_id" api:"required"`
	// The ID of the next offer after an accept.
	Accepted string `json:"accepted" api:"nullable"`
	// A customer who does not match the condition skips the offer.
	Condition UpsellOfferCondition `json:"condition" api:"nullable"`
	// The ID of the next offer after a decline, a skip or a timeout.
	Declined   string `json:"declined" api:"nullable"`
	DiscountID string `json:"discount_id" api:"nullable"`
	Headline   string `json:"headline" api:"nullable"`
	// `null` means that the offer has no timer.
	TimerSeconds int64           `json:"timer_seconds" api:"nullable"`
	JSON         upsellOfferJSON `json:"-"`
}

// upsellOfferJSON contains the JSON metadata for the struct [UpsellOffer]
type upsellOfferJSON struct {
	ID           apijson.Field
	Addons       apijson.Field
	Kind         apijson.Field
	ProductID    apijson.Field
	Accepted     apijson.Field
	Condition    apijson.Field
	Declined     apijson.Field
	DiscountID   apijson.Field
	Headline     apijson.Field
	TimerSeconds apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *UpsellOffer) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellOfferJSON) RawJSON() string {
	return r.raw
}

// An add-on that the customer can add to the offer product.
type UpsellOfferAddon struct {
	AddonID string `json:"addon_id" api:"required"`
	// The quantity that the offer shows first.
	DefaultQuantity int64                `json:"default_quantity" api:"required"`
	MaxQuantity     int64                `json:"max_quantity" api:"required"`
	JSON            upsellOfferAddonJSON `json:"-"`
}

// upsellOfferAddonJSON contains the JSON metadata for the struct
// [UpsellOfferAddon]
type upsellOfferAddonJSON struct {
	AddonID         apijson.Field
	DefaultQuantity apijson.Field
	MaxQuantity     apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *UpsellOfferAddon) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellOfferAddonJSON) RawJSON() string {
	return r.raw
}

// An add-on that the customer can add to the offer product.
type UpsellOfferAddonParam struct {
	AddonID param.Field[string] `json:"addon_id" api:"required"`
	// The quantity that the offer shows first.
	DefaultQuantity param.Field[int64] `json:"default_quantity" api:"required"`
	MaxQuantity     param.Field[int64] `json:"max_quantity" api:"required"`
}

func (r UpsellOfferAddonParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// A customer who does not match the condition skips the offer.
type UpsellOfferCondition struct {
	Kind UpsellOfferConditionKind `json:"kind" api:"required"`
	// This field can have the runtime type of [interface{}],
	// [UpsellOfferConditionCountryInParams],
	// [UpsellOfferConditionProductBoughtInParams].
	Params interface{}              `json:"params" api:"required"`
	JSON   upsellOfferConditionJSON `json:"-"`
	union  UpsellOfferConditionUnion
}

// upsellOfferConditionJSON contains the JSON metadata for the struct
// [UpsellOfferCondition]
type upsellOfferConditionJSON struct {
	Kind        apijson.Field
	Params      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r upsellOfferConditionJSON) RawJSON() string {
	return r.raw
}

func (r *UpsellOfferCondition) UnmarshalJSON(data []byte) (err error) {
	*r = UpsellOfferCondition{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [UpsellOfferConditionUnion] interface which you can cast to
// the specific types for more type safety.
//
// Possible runtime types of the union are [UpsellOfferConditionOneClickAvailable],
// [UpsellOfferConditionCountryIn], [UpsellOfferConditionProductBoughtIn].
func (r UpsellOfferCondition) AsUnion() UpsellOfferConditionUnion {
	return r.union
}

// A customer who does not match the condition skips the offer.
//
// Union satisfied by [UpsellOfferConditionOneClickAvailable],
// [UpsellOfferConditionCountryIn] or [UpsellOfferConditionProductBoughtIn].
type UpsellOfferConditionUnion interface {
	implementsUpsellOfferCondition()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*UpsellOfferConditionUnion)(nil)).Elem(),
		"kind",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(UpsellOfferConditionOneClickAvailable{}),
			DiscriminatorValue: "one_click_available",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(UpsellOfferConditionCountryIn{}),
			DiscriminatorValue: "country_in",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(UpsellOfferConditionProductBoughtIn{}),
			DiscriminatorValue: "product_bought_in",
		},
	)
}

// The customer can pay for the offer with one click.
type UpsellOfferConditionOneClickAvailable struct {
	Kind UpsellOfferConditionOneClickAvailableKind `json:"kind" api:"required"`
	// The customer can pay for the offer with one click.
	Params interface{}                               `json:"params" api:"required"`
	JSON   upsellOfferConditionOneClickAvailableJSON `json:"-"`
}

// upsellOfferConditionOneClickAvailableJSON contains the JSON metadata for the
// struct [UpsellOfferConditionOneClickAvailable]
type upsellOfferConditionOneClickAvailableJSON struct {
	Kind        apijson.Field
	Params      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *UpsellOfferConditionOneClickAvailable) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellOfferConditionOneClickAvailableJSON) RawJSON() string {
	return r.raw
}

func (r UpsellOfferConditionOneClickAvailable) implementsUpsellOfferCondition() {}

type UpsellOfferConditionOneClickAvailableKind string

const (
	UpsellOfferConditionOneClickAvailableKindOneClickAvailable UpsellOfferConditionOneClickAvailableKind = "one_click_available"
)

func (r UpsellOfferConditionOneClickAvailableKind) IsKnown() bool {
	switch r {
	case UpsellOfferConditionOneClickAvailableKindOneClickAvailable:
		return true
	}
	return false
}

// The billing country of the first payment is one of `countries`.
type UpsellOfferConditionCountryIn struct {
	Kind UpsellOfferConditionCountryInKind `json:"kind" api:"required"`
	// The billing country of the first payment is one of `countries`.
	Params UpsellOfferConditionCountryInParams `json:"params" api:"required"`
	JSON   upsellOfferConditionCountryInJSON   `json:"-"`
}

// upsellOfferConditionCountryInJSON contains the JSON metadata for the struct
// [UpsellOfferConditionCountryIn]
type upsellOfferConditionCountryInJSON struct {
	Kind        apijson.Field
	Params      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *UpsellOfferConditionCountryIn) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellOfferConditionCountryInJSON) RawJSON() string {
	return r.raw
}

func (r UpsellOfferConditionCountryIn) implementsUpsellOfferCondition() {}

type UpsellOfferConditionCountryInKind string

const (
	UpsellOfferConditionCountryInKindCountryIn UpsellOfferConditionCountryInKind = "country_in"
)

func (r UpsellOfferConditionCountryInKind) IsKnown() bool {
	switch r {
	case UpsellOfferConditionCountryInKindCountryIn:
		return true
	}
	return false
}

// The billing country of the first payment is one of `countries`.
type UpsellOfferConditionCountryInParams struct {
	Countries []CountryCode                           `json:"countries" api:"required"`
	JSON      upsellOfferConditionCountryInParamsJSON `json:"-"`
}

// upsellOfferConditionCountryInParamsJSON contains the JSON metadata for the
// struct [UpsellOfferConditionCountryInParams]
type upsellOfferConditionCountryInParamsJSON struct {
	Countries   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *UpsellOfferConditionCountryInParams) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellOfferConditionCountryInParamsJSON) RawJSON() string {
	return r.raw
}

// The first payment has one of `product_ids`. The funnel trigger must be a
// collection.
type UpsellOfferConditionProductBoughtIn struct {
	Kind UpsellOfferConditionProductBoughtInKind `json:"kind" api:"required"`
	// The first payment has one of `product_ids`. The funnel trigger must be a
	// collection.
	Params UpsellOfferConditionProductBoughtInParams `json:"params" api:"required"`
	JSON   upsellOfferConditionProductBoughtInJSON   `json:"-"`
}

// upsellOfferConditionProductBoughtInJSON contains the JSON metadata for the
// struct [UpsellOfferConditionProductBoughtIn]
type upsellOfferConditionProductBoughtInJSON struct {
	Kind        apijson.Field
	Params      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *UpsellOfferConditionProductBoughtIn) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellOfferConditionProductBoughtInJSON) RawJSON() string {
	return r.raw
}

func (r UpsellOfferConditionProductBoughtIn) implementsUpsellOfferCondition() {}

type UpsellOfferConditionProductBoughtInKind string

const (
	UpsellOfferConditionProductBoughtInKindProductBoughtIn UpsellOfferConditionProductBoughtInKind = "product_bought_in"
)

func (r UpsellOfferConditionProductBoughtInKind) IsKnown() bool {
	switch r {
	case UpsellOfferConditionProductBoughtInKindProductBoughtIn:
		return true
	}
	return false
}

// The first payment has one of `product_ids`. The funnel trigger must be a
// collection.
type UpsellOfferConditionProductBoughtInParams struct {
	ProductIDs []string                                      `json:"product_ids" api:"required"`
	JSON       upsellOfferConditionProductBoughtInParamsJSON `json:"-"`
}

// upsellOfferConditionProductBoughtInParamsJSON contains the JSON metadata for the
// struct [UpsellOfferConditionProductBoughtInParams]
type upsellOfferConditionProductBoughtInParamsJSON struct {
	ProductIDs  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *UpsellOfferConditionProductBoughtInParams) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellOfferConditionProductBoughtInParamsJSON) RawJSON() string {
	return r.raw
}

type UpsellOfferConditionKind string

const (
	UpsellOfferConditionKindOneClickAvailable UpsellOfferConditionKind = "one_click_available"
	UpsellOfferConditionKindCountryIn         UpsellOfferConditionKind = "country_in"
	UpsellOfferConditionKindProductBoughtIn   UpsellOfferConditionKind = "product_bought_in"
)

func (r UpsellOfferConditionKind) IsKnown() bool {
	switch r {
	case UpsellOfferConditionKindOneClickAvailable, UpsellOfferConditionKindCountryIn, UpsellOfferConditionKindProductBoughtIn:
		return true
	}
	return false
}

// A customer who does not match the condition skips the offer.
type UpsellOfferConditionParam struct {
	Kind   param.Field[UpsellOfferConditionKind] `json:"kind" api:"required"`
	Params param.Field[interface{}]              `json:"params" api:"required"`
}

func (r UpsellOfferConditionParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r UpsellOfferConditionParam) implementsUpsellOfferConditionUnionParam() {}

// A customer who does not match the condition skips the offer.
//
// Satisfied by [UpsellOfferConditionOneClickAvailableParam],
// [UpsellOfferConditionCountryInParam],
// [UpsellOfferConditionProductBoughtInParam], [UpsellOfferConditionParam].
type UpsellOfferConditionUnionParam interface {
	implementsUpsellOfferConditionUnionParam()
}

// The customer can pay for the offer with one click.
type UpsellOfferConditionOneClickAvailableParam struct {
	Kind param.Field[UpsellOfferConditionOneClickAvailableKind] `json:"kind" api:"required"`
	// The customer can pay for the offer with one click.
	Params param.Field[interface{}] `json:"params" api:"required"`
}

func (r UpsellOfferConditionOneClickAvailableParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r UpsellOfferConditionOneClickAvailableParam) implementsUpsellOfferConditionUnionParam() {}

// The billing country of the first payment is one of `countries`.
type UpsellOfferConditionCountryInParam struct {
	Kind param.Field[UpsellOfferConditionCountryInKind] `json:"kind" api:"required"`
	// The billing country of the first payment is one of `countries`.
	Params param.Field[UpsellOfferConditionCountryInParamsParam] `json:"params" api:"required"`
}

func (r UpsellOfferConditionCountryInParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r UpsellOfferConditionCountryInParam) implementsUpsellOfferConditionUnionParam() {}

// The billing country of the first payment is one of `countries`.
type UpsellOfferConditionCountryInParamsParam struct {
	Countries param.Field[[]CountryCode] `json:"countries" api:"required"`
}

func (r UpsellOfferConditionCountryInParamsParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The first payment has one of `product_ids`. The funnel trigger must be a
// collection.
type UpsellOfferConditionProductBoughtInParam struct {
	Kind param.Field[UpsellOfferConditionProductBoughtInKind] `json:"kind" api:"required"`
	// The first payment has one of `product_ids`. The funnel trigger must be a
	// collection.
	Params param.Field[UpsellOfferConditionProductBoughtInParamsParam] `json:"params" api:"required"`
}

func (r UpsellOfferConditionProductBoughtInParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r UpsellOfferConditionProductBoughtInParam) implementsUpsellOfferConditionUnionParam() {}

// The first payment has one of `product_ids`. The funnel trigger must be a
// collection.
type UpsellOfferConditionProductBoughtInParamsParam struct {
	ProductIDs param.Field[[]string] `json:"product_ids" api:"required"`
}

func (r UpsellOfferConditionProductBoughtInParamsParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// `purchase` sells one more product. `upgrade` replaces the subscription of the
// first payment.
type UpsellOfferKind string

const (
	UpsellOfferKindPurchase UpsellOfferKind = "purchase"
	UpsellOfferKindUpgrade  UpsellOfferKind = "upgrade"
)

func (r UpsellOfferKind) IsKnown() bool {
	switch r {
	case UpsellOfferKindPurchase, UpsellOfferKindUpgrade:
		return true
	}
	return false
}

// The facts that a product picker shows. Publish makes the decision.
type UpsellProductOptions struct {
	// Each active collection that is a live trigger, or that has a product with a live
	// trigger. A collection has one row for each funnel.
	LiveCollections []UpsellLiveCollection `json:"live_collections" api:"required"`
	// Each product that a live funnel holds.
	LiveProducts []UpsellLiveProduct `json:"live_products" api:"required"`
	// The products that can be an upgrade of `upgrade_from`. Empty without
	// `upgrade_from`.
	UpgradeProducts []UpsellUpgradeProduct   `json:"upgrade_products" api:"required"`
	JSON            upsellProductOptionsJSON `json:"-"`
}

// upsellProductOptionsJSON contains the JSON metadata for the struct
// [UpsellProductOptions]
type upsellProductOptionsJSON struct {
	LiveCollections apijson.Field
	LiveProducts    apijson.Field
	UpgradeProducts apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *UpsellProductOptions) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellProductOptionsJSON) RawJSON() string {
	return r.raw
}

// The result of one version of a funnel.
type UpsellReport struct {
	// The paths of the customers. An edge with no customer is not in the list.
	Edges []UpsellReportEdge `json:"edges" api:"required"`
	// How many journeys started in the date range.
	Journeys int64 `json:"journeys" api:"required"`
	// Each offer of the version, the first offer first.
	Offers    []UpsellReportOffer `json:"offers" api:"required"`
	VersionNo int64               `json:"version_no" api:"required"`
	JSON      upsellReportJSON    `json:"-"`
}

// upsellReportJSON contains the JSON metadata for the struct [UpsellReport]
type upsellReportJSON struct {
	Edges       apijson.Field
	Journeys    apijson.Field
	Offers      apijson.Field
	VersionNo   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *UpsellReport) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellReportJSON) RawJSON() string {
	return r.raw
}

type UpsellReportEdge struct {
	Count int64 `json:"count" api:"required"`
	// `start` or an offer ID.
	From string `json:"from" api:"required"`
	// An offer ID, `ended`, or `open` for an offer with no result at this time.
	To string `json:"to" api:"required"`
	// The result of the offer `from`: `accepted`, `declined`, `timed_out`, `skipped`,
	// `failed` or `open`. `null` when `from` is `start`.
	Outcome string               `json:"outcome" api:"nullable"`
	JSON    upsellReportEdgeJSON `json:"-"`
}

// upsellReportEdgeJSON contains the JSON metadata for the struct
// [UpsellReportEdge]
type upsellReportEdgeJSON struct {
	Count       apijson.Field
	From        apijson.Field
	To          apijson.Field
	Outcome     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *UpsellReportEdge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellReportEdgeJSON) RawJSON() string {
	return r.raw
}

type UpsellReportOffer struct {
	Accepted int64 `json:"accepted" api:"required"`
	// How many customers selected "No thanks".
	Declined int64 `json:"declined" api:"required"`
	Failed   int64 `json:"failed" api:"required"`
	// `purchase` sells one more product. `upgrade` replaces the subscription of the
	// first payment.
	Kind    UpsellOfferKind `json:"kind" api:"required"`
	OfferID string          `json:"offer_id" api:"required"`
	// The offers with no result at this time.
	Open      int64  `json:"open" api:"required"`
	ProductID string `json:"product_id" api:"required"`
	// One item for each currency.
	Revenue []UpsellReportRevenue `json:"revenue" api:"required"`
	// How many customers saw the offer. It includes each result other than `skipped`.
	Shown    int64 `json:"shown" api:"required"`
	Skipped  int64 `json:"skipped" api:"required"`
	TimedOut int64 `json:"timed_out" api:"required"`
	// A customer who does not match the condition skips the offer.
	Condition   UpsellOfferCondition `json:"condition" api:"nullable"`
	ProductName string               `json:"product_name" api:"nullable"`
	// `accepted` divided by `shown`, from 0 to 1. `null` when no customer saw the
	// offer.
	TakeRate float64               `json:"take_rate" api:"nullable"`
	JSON     upsellReportOfferJSON `json:"-"`
}

// upsellReportOfferJSON contains the JSON metadata for the struct
// [UpsellReportOffer]
type upsellReportOfferJSON struct {
	Accepted    apijson.Field
	Declined    apijson.Field
	Failed      apijson.Field
	Kind        apijson.Field
	OfferID     apijson.Field
	Open        apijson.Field
	ProductID   apijson.Field
	Revenue     apijson.Field
	Shown       apijson.Field
	Skipped     apijson.Field
	TimedOut    apijson.Field
	Condition   apijson.Field
	ProductName apijson.Field
	TakeRate    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *UpsellReportOffer) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellReportOfferJSON) RawJSON() string {
	return r.raw
}

// The succeeded payments of an offer in one currency. A refund does not decrease
// the amount.
type UpsellReportRevenue struct {
	// In the smallest unit of the currency.
	Amount   int64                   `json:"amount" api:"required"`
	Currency string                  `json:"currency" api:"required"`
	Payments int64                   `json:"payments" api:"required"`
	JSON     upsellReportRevenueJSON `json:"-"`
}

// upsellReportRevenueJSON contains the JSON metadata for the struct
// [UpsellReportRevenue]
type upsellReportRevenueJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	Payments    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *UpsellReportRevenue) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellReportRevenueJSON) RawJSON() string {
	return r.raw
}

// The kind of item that `ref_id` of a trigger names.
type UpsellTriggerScope string

const (
	UpsellTriggerScopeProduct    UpsellTriggerScope = "product"
	UpsellTriggerScopeCollection UpsellTriggerScope = "collection"
)

func (r UpsellTriggerScope) IsKnown() bool {
	switch r {
	case UpsellTriggerScopeProduct, UpsellTriggerScopeCollection:
		return true
	}
	return false
}

type UpsellTriggerSummary struct {
	RefID string `json:"ref_id" api:"required"`
	// The kind of item that `ref_id` of a trigger names.
	Scope UpsellTriggerScope `json:"scope" api:"required"`
	// The name of the product or of the collection.
	Name string                   `json:"name" api:"nullable"`
	JSON upsellTriggerSummaryJSON `json:"-"`
}

// upsellTriggerSummaryJSON contains the JSON metadata for the struct
// [UpsellTriggerSummary]
type upsellTriggerSummaryJSON struct {
	RefID       apijson.Field
	Scope       apijson.Field
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *UpsellTriggerSummary) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellTriggerSummaryJSON) RawJSON() string {
	return r.raw
}

type UpsellUpgradeProduct struct {
	ProductID string                   `json:"product_id" api:"required"`
	Name      string                   `json:"name" api:"nullable"`
	JSON      upsellUpgradeProductJSON `json:"-"`
}

// upsellUpgradeProductJSON contains the JSON metadata for the struct
// [UpsellUpgradeProduct]
type upsellUpgradeProductJSON struct {
	ProductID   apijson.Field
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *UpsellUpgradeProduct) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r upsellUpgradeProductJSON) RawJSON() string {
	return r.raw
}

type UpsellFunnelNewParams struct {
	// The name that the merchant sees. Customers do not see it.
	Name param.Field[string] `json:"name" api:"required"`
}

func (r UpsellFunnelNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type UpsellFunnelUpdateParams struct {
	// The name that the merchant sees. Customers do not see it.
	Name param.Field[string] `json:"name" api:"required"`
}

func (r UpsellFunnelUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type UpsellFunnelListParams struct {
	// The default is 0, the first page.
	PageNumber param.Field[int64] `query:"page_number"`
	// 1 to 100. The default is 10.
	PageSize param.Field[int64] `query:"page_size"`
	// With no status, the list has the funnels of each status.
	Status param.Field[UpsellFunnelStatus] `query:"status"`
}

// URLQuery serializes [UpsellFunnelListParams]'s query parameters as `url.Values`.
func (r UpsellFunnelListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type UpsellFunnelGetProductOptionsParams struct {
	// The trigger product of an upgrade offer. The response then has
	// `upgrade_products`.
	UpgradeFrom param.Field[string] `query:"upgrade_from"`
}

// URLQuery serializes [UpsellFunnelGetProductOptionsParams]'s query parameters as
// `url.Values`.
func (r UpsellFunnelGetProductOptionsParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type UpsellFunnelGetReportParams struct {
	// The report counts the journeys that started at or after this time. The default
	// is 30 days before `to`.
	From param.Field[time.Time] `query:"from" format:"date-time"`
	// The end of the date range. The default is now, and a later time counts as now.
	// The range can have a maximum of 366 days.
	To param.Field[time.Time] `query:"to" format:"date-time"`
	// The number of a published version. The default is the live version.
	Version param.Field[int64] `query:"version"`
}

// URLQuery serializes [UpsellFunnelGetReportParams]'s query parameters as
// `url.Values`.
func (r UpsellFunnelGetReportParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type UpsellFunnelUpdateDraftParams struct {
	// The full draft of a funnel. It replaces the stored draft.
	UpsellFunnelDraft UpsellFunnelDraftParam `json:"upsell_funnel_draft" api:"required"`
}

func (r UpsellFunnelUpdateDraftParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.UpsellFunnelDraft)
}
