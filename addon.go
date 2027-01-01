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

// AddonService contains methods and other services that help with interacting with
// the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAddonService] method instead.
type AddonService struct {
	Options      []option.RequestOption
	Translations *AddonTranslationService
}

// NewAddonService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewAddonService(opts ...option.RequestOption) (r *AddonService) {
	r = &AddonService{}
	r.Options = opts
	r.Translations = NewAddonTranslationService(opts...)
	return
}

func (r *AddonService) New(ctx context.Context, body AddonNewParams, opts ...option.RequestOption) (res *AddonResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "addons"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

func (r *AddonService) Get(ctx context.Context, id string, query AddonGetParams, opts ...option.RequestOption) (res *AddonResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("addons/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

func (r *AddonService) Update(ctx context.Context, id string, body AddonUpdateParams, opts ...option.RequestOption) (res *AddonResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("addons/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

func (r *AddonService) List(ctx context.Context, query AddonListParams, opts ...option.RequestOption) (res *pagination.DefaultPageNumberPagination[AddonResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "addons"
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

func (r *AddonService) ListAutoPaging(ctx context.Context, query AddonListParams, opts ...option.RequestOption) *pagination.DefaultPageNumberPaginationAutoPager[AddonResponse] {
	return pagination.NewDefaultPageNumberPaginationAutoPager(r.List(ctx, query, opts...))
}

func (r *AddonService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (err error) {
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
	path := fmt.Sprintf("addons/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

func (r *AddonService) Unarchive(ctx context.Context, id string, opts ...option.RequestOption) (err error) {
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
	path := fmt.Sprintf("addons/%s/unarchive", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, nil, opts...)
	return err
}

func (r *AddonService) UpdateImages(ctx context.Context, id string, opts ...option.RequestOption) (res *AddonUpdateImagesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("addons/%s/images", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, nil, &res, opts...)
	return res, err
}

// One tier of a Volume or Graduated add-on.
type AddonPriceTier struct {
	// The first quantity of the tier. The first tier starts at 1.
	Min int64 `json:"min" api:"required"`
	// The price of one unit in this tier, in the lowest unit of the add-on currency.
	// It must be 0 or more.
	UnitPrice int64 `json:"unit_price" api:"required"`
	// The last quantity of the tier. Only the last tier has null, and it must have
	// null.
	Max  int64              `json:"max" api:"nullable"`
	JSON addonPriceTierJSON `json:"-"`
}

// addonPriceTierJSON contains the JSON metadata for the struct [AddonPriceTier]
type addonPriceTierJSON struct {
	Min         apijson.Field
	UnitPrice   apijson.Field
	Max         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AddonPriceTier) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r addonPriceTierJSON) RawJSON() string {
	return r.raw
}

// One tier of a Volume or Graduated add-on.
type AddonPriceTierParam struct {
	// The first quantity of the tier. The first tier starts at 1.
	Min param.Field[int64] `json:"min" api:"required"`
	// The price of one unit in this tier, in the lowest unit of the add-on currency.
	// It must be 0 or more.
	UnitPrice param.Field[int64] `json:"unit_price" api:"required"`
	// The last quantity of the tier. Only the last tier has null, and it must have
	// null.
	Max param.Field[int64] `json:"max"`
}

func (r AddonPriceTierParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The rule that calculates the line total of an add-on from its quantity.
type AddonPricingModel string

const (
	AddonPricingModelFlat      AddonPricingModel = "flat"
	AddonPricingModelVolume    AddonPricingModel = "volume"
	AddonPricingModelGraduated AddonPricingModel = "graduated"
)

func (r AddonPricingModel) IsKnown() bool {
	switch r {
	case AddonPricingModelFlat, AddonPricingModelVolume, AddonPricingModelGraduated:
		return true
	}
	return false
}

type AddonResponse struct {
	// id of the Addon
	ID string `json:"id" api:"required"`
	// Unique identifier for the business to which the addon belongs.
	BusinessID string `json:"business_id" api:"required"`
	// Created time
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Currency of the Addon
	Currency Currency `json:"currency" api:"required"`
	// The minimum quantity of the addon for each unit of the product. A value of 1 or
	// more makes the addon required.
	MinQuantity int64 `json:"min_quantity" api:"required"`
	// Name of the Addon
	Name string `json:"name" api:"required"`
	// The unit price of a flat addon. For the volume and graduated pricing models, the
	// first tier price.
	Price int64 `json:"price" api:"required"`
	// The pricing model of the addon.
	PricingModel AddonPricingModel `json:"pricing_model" api:"required"`
	// Tax category applied to this Addon
	TaxCategory TaxCategory `json:"tax_category" api:"required"`
	// When the addon bills in a trial of its subscription.
	TrialBilling AddonTrialBilling `json:"trial_billing" api:"required"`
	// Updated time
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Optional description of the Addon
	Description string `json:"description" api:"nullable"`
	// Image of the Addon
	Image string `json:"image" api:"nullable"`
	// The maximum quantity of the addon for each unit of the product. Null means no
	// limit.
	MaxQuantity int64 `json:"max_quantity" api:"nullable"`
	// The tiers of a volume or a graduated addon. Absent for a flat addon.
	PriceTiers []AddonPriceTier  `json:"price_tiers" api:"nullable"`
	JSON       addonResponseJSON `json:"-"`
}

// addonResponseJSON contains the JSON metadata for the struct [AddonResponse]
type addonResponseJSON struct {
	ID           apijson.Field
	BusinessID   apijson.Field
	CreatedAt    apijson.Field
	Currency     apijson.Field
	MinQuantity  apijson.Field
	Name         apijson.Field
	Price        apijson.Field
	PricingModel apijson.Field
	TaxCategory  apijson.Field
	TrialBilling apijson.Field
	UpdatedAt    apijson.Field
	Description  apijson.Field
	Image        apijson.Field
	MaxQuantity  apijson.Field
	PriceTiers   apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *AddonResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r addonResponseJSON) RawJSON() string {
	return r.raw
}

// When an add-on bills while its subscription is in a trial. Outside a trial, both
// settings bill as a normal add-on.
type AddonTrialBilling string

const (
	AddonTrialBillingAtTrialEnd AddonTrialBilling = "at_trial_end"
	AddonTrialBillingUpfront    AddonTrialBilling = "upfront"
)

func (r AddonTrialBilling) IsKnown() bool {
	switch r {
	case AddonTrialBillingAtTrialEnd, AddonTrialBillingUpfront:
		return true
	}
	return false
}

// The tiers that set the price of a Volume or Graduated line, with the quantity
// and the amount of each tier.
type PriceBreakdown struct {
	// The currency of the tier prices and amounts: the add-on currency.
	Currency Currency `json:"currency" api:"required"`
	// The pricing model of the line. It is `volume` or `graduated`.
	Model AddonPricingModel `json:"model" api:"required"`
	// All the tiers of the add-on when the price was calculated, in the order of
	// `min`.
	Tiers []PriceBreakdownTier `json:"tiers" api:"required"`
	JSON  priceBreakdownJSON   `json:"-"`
}

// priceBreakdownJSON contains the JSON metadata for the struct [PriceBreakdown]
type priceBreakdownJSON struct {
	Currency    apijson.Field
	Model       apijson.Field
	Tiers       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PriceBreakdown) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r priceBreakdownJSON) RawJSON() string {
	return r.raw
}

// One tier of a [`PriceBreakdown`].
type PriceBreakdownTier struct {
	// `quantity` × `unit_price`, before discounts.
	Amount int64 `json:"amount" api:"required"`
	Min    int64 `json:"min" api:"required"`
	// The units of the line in this tier. It is 0 when the quantity does not reach the
	// tier.
	Quantity int64 `json:"quantity" api:"required"`
	// The price of one unit in this tier, in the lowest unit of the add-on currency.
	UnitPrice int64 `json:"unit_price" api:"required"`
	// Null for the last tier.
	Max  int64                  `json:"max" api:"nullable"`
	JSON priceBreakdownTierJSON `json:"-"`
}

// priceBreakdownTierJSON contains the JSON metadata for the struct
// [PriceBreakdownTier]
type priceBreakdownTierJSON struct {
	Amount      apijson.Field
	Min         apijson.Field
	Quantity    apijson.Field
	UnitPrice   apijson.Field
	Max         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PriceBreakdownTier) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r priceBreakdownTierJSON) RawJSON() string {
	return r.raw
}

type AddonUpdateImagesResponse struct {
	ImageID string                        `json:"image_id" api:"required" format:"uuid"`
	URL     string                        `json:"url" api:"required"`
	JSON    addonUpdateImagesResponseJSON `json:"-"`
}

// addonUpdateImagesResponseJSON contains the JSON metadata for the struct
// [AddonUpdateImagesResponse]
type addonUpdateImagesResponseJSON struct {
	ImageID     apijson.Field
	URL         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AddonUpdateImagesResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r addonUpdateImagesResponseJSON) RawJSON() string {
	return r.raw
}

type AddonNewParams struct {
	// The currency of the Addon
	Currency param.Field[Currency] `json:"currency" api:"required"`
	// Name of the Addon
	Name param.Field[string] `json:"name" api:"required"`
	// Tax category applied to this Addon
	TaxCategory param.Field[TaxCategory] `json:"tax_category" api:"required"`
	// Optional description of the Addon
	Description param.Field[string] `json:"description"`
	// The maximum quantity of the addon for each unit of the product. It must be equal
	// to or more than `min_quantity`, and 1 or more. Omit it for no limit.
	MaxQuantity param.Field[int64] `json:"max_quantity"`
	// The minimum quantity of the addon for each unit of the product. A value of 1 or
	// more makes the addon required. The default is 0.
	MinQuantity param.Field[int64] `json:"min_quantity"`
	// The unit price of a flat addon. It is necessary for the flat pricing model. For
	// the volume and graduated pricing models, the server stores the first tier price.
	Price param.Field[int64] `json:"price"`
	// The tiers of a volume or a graduated addon: 2 to 20 tiers. The first tier starts
	// at 1. Each next tier starts at the max of the previous tier plus 1. Only the
	// last tier has a null max. A volume tier needs a unit_price of 1 or more. A
	// graduated tier can have a unit_price of 0, but not all tiers.
	PriceTiers param.Field[[]AddonPriceTierParam] `json:"price_tiers"`
	// The pricing model of the addon. The default is `flat`.
	PricingModel param.Field[AddonPricingModel] `json:"pricing_model"`
	// When the addon bills in a trial of its subscription. `at_trial_end` (the
	// default) bills it with the plan at the trial end. `upfront` charges it at signup
	// and at each change in the trial, for the time until the trial end.
	TrialBilling param.Field[AddonTrialBilling] `json:"trial_billing"`
}

func (r AddonNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type AddonGetParams struct {
	// Shows the translated name, description and unit of the catalog entities in this
	// locale. The value must be a code from `GET /locales`, for example `fr`. A field
	// with no translation, an unknown code, or no code shows the base text.
	//
	// Do not send a text from a localized response back in a create or update request.
	// The base text then changes to the translated text.
	Locale param.Field[string] `query:"locale"`
}

// URLQuery serializes [AddonGetParams]'s query parameters as `url.Values`.
func (r AddonGetParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AddonUpdateParams struct {
	// The currency of the Addon
	Currency param.Field[Currency] `json:"currency"`
	// Description of the Addon, optional and must be at most 1000 characters.
	Description param.Field[string] `json:"description"`
	// Addon image id after its uploaded to S3. Pass `null` to remove the existing
	// image, omit to keep it unchanged.
	ImageID param.Field[string] `json:"image_id" format:"uuid"`
	// The maximum quantity of the addon for each unit of the product. Pass `null` to
	// remove the limit, omit to keep it unchanged. Current subscriptions do not
	// change.
	MaxQuantity param.Field[int64] `json:"max_quantity"`
	// The minimum quantity of the addon for each unit of the product. A value of 1 or
	// more makes the addon required. Omit it to keep the current value. Current
	// subscriptions do not change.
	MinQuantity param.Field[int64] `json:"min_quantity"`
	// Name of the Addon, optional and must be at most 100 characters.
	Name param.Field[string] `json:"name"`
	// The unit price of a flat addon. For the volume and graduated pricing models, the
	// server stores the first tier price.
	Price param.Field[int64] `json:"price"`
	// The tiers of a volume or a graduated addon. Omit them to keep the current tiers.
	// A change to the flat pricing model removes the tiers.
	PriceTiers param.Field[[]AddonPriceTierParam] `json:"price_tiers"`
	// The pricing model of the addon. Omit it to keep the current model. A change
	// applies to new carts and later changes, not to renewals.
	PricingModel param.Field[AddonPricingModel] `json:"pricing_model"`
	// Tax category of the Addon.
	TaxCategory param.Field[TaxCategory] `json:"tax_category"`
	// When the addon bills in a trial of its subscription. Omit it to keep the current
	// value. A change applies to new signups and later changes, not to complete
	// charges.
	TrialBilling param.Field[AddonTrialBilling] `json:"trial_billing"`
}

func (r AddonUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type AddonListParams struct {
	// List archived addons. The default is false.
	Archived param.Field[bool] `query:"archived"`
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
}

// URLQuery serializes [AddonListParams]'s query parameters as `url.Values`.
func (r AddonListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
