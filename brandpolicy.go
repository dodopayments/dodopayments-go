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
	"github.com/dodopayments/dodopayments-go/internal/param"
	"github.com/dodopayments/dodopayments-go/internal/requestconfig"
	"github.com/dodopayments/dodopayments-go/option"
)

// BrandPolicyService contains methods and other services that help with
// interacting with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBrandPolicyService] method instead.
type BrandPolicyService struct {
	Options []option.RequestOption
}

// NewBrandPolicyService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewBrandPolicyService(opts ...option.RequestOption) (r *BrandPolicyService) {
	r = &BrandPolicyService{}
	r.Options = opts
	return
}

// Get the current policy links of a brand.
func (r *BrandPolicyService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *BrandPolicies, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("brands/%s/policies", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Add a version of the policy links of a brand. The checkout shows these links
// when the session has `require_terms_acceptance`. A request equal to the current
// links adds no version.
func (r *BrandPolicyService) Update(ctx context.Context, id string, body BrandPolicyUpdateParams, opts ...option.RequestOption) (res *BrandPolicies, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("brands/%s/policies", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// The current version of the policy links of a brand.
type BrandPolicies struct {
	// The brand of the links. The business id is the primary brand.
	BrandID string `json:"brand_id" api:"required"`
	// The policy links of one version.
	Policies BrandPoliciesPolicies `json:"policies" api:"required"`
	// The time when this version was added.
	UpdatedAt time.Time         `json:"updated_at" api:"required" format:"date-time"`
	JSON      brandPoliciesJSON `json:"-"`
}

// brandPoliciesJSON contains the JSON metadata for the struct [BrandPolicies]
type brandPoliciesJSON struct {
	BrandID     apijson.Field
	Policies    apijson.Field
	UpdatedAt   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BrandPolicies) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r brandPoliciesJSON) RawJSON() string {
	return r.raw
}

// The policy links of one version.
type BrandPoliciesPolicies struct {
	TermsOfService string                    `json:"terms_of_service" api:"required"`
	PrivacyPolicy  string                    `json:"privacy_policy" api:"nullable"`
	RefundPolicy   string                    `json:"refund_policy" api:"nullable"`
	JSON           brandPoliciesPoliciesJSON `json:"-"`
}

// brandPoliciesPoliciesJSON contains the JSON metadata for the struct
// [BrandPoliciesPolicies]
type brandPoliciesPoliciesJSON struct {
	TermsOfService apijson.Field
	PrivacyPolicy  apijson.Field
	RefundPolicy   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *BrandPoliciesPolicies) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r brandPoliciesPoliciesJSON) RawJSON() string {
	return r.raw
}

type BrandPolicyUpdateParams struct {
	// URL of the Terms of Service page. Only http and https URLs are valid.
	TermsOfService param.Field[string] `json:"terms_of_service" api:"required"`
	// URL of the Privacy Policy page. Only http and https URLs are valid. An empty
	// value is no link.
	PrivacyPolicy param.Field[string] `json:"privacy_policy"`
	// URL of the Refund Policy page. Only http and https URLs are valid. An empty
	// value is no link.
	RefundPolicy param.Field[string] `json:"refund_policy"`
}

func (r BrandPolicyUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
