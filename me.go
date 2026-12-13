// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dodopayments

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/dodopayments/dodopayments-go/internal/apijson"
	"github.com/dodopayments/dodopayments-go/internal/requestconfig"
	"github.com/dodopayments/dodopayments-go/option"
)

// MeService contains methods and other services that help with interacting with
// the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMeService] method instead.
type MeService struct {
	Options []option.RequestOption
}

// NewMeService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewMeService(opts ...option.RequestOption) (r *MeService) {
	r = &MeService{}
	r.Options = opts
	return
}

// Gives the business, the mode and the credential of the API key or OAuth token
// that makes the request. It needs no scope.
func (r *MeService) Get(ctx context.Context, opts ...option.RequestOption) (res *MeResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "me"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// The kind of credential that a bearer token is.
type CredentialKind string

const (
	CredentialKindAPIKey   CredentialKind = "api_key"
	CredentialKindOAuth    CredentialKind = "oauth"
	CredentialKindWorkload CredentialKind = "workload"
)

func (r CredentialKind) IsKnown() bool {
	switch r {
	case CredentialKindAPIKey, CredentialKindOAuth, CredentialKindWorkload:
		return true
	}
	return false
}

type MeCredential struct {
	// The IP ranges that can use the credential. Empty means no IP limit.
	AllowedCidrs []string `json:"allowed_cidrs" api:"required"`
	Scopes       []string `json:"scopes" api:"required"`
	// The kind of credential that a bearer token is.
	Type CredentialKind `json:"type" api:"required"`
	// The prefix of an API key, the grant ID of an OAuth token, or the token reference
	// of a workload token.
	ID string `json:"id" api:"nullable"`
	// Absent for an OAuth token and a workload token.
	CreatedAt time.Time `json:"created_at" api:"nullable" format:"date-time"`
	// The time when the credential stops working.
	ExpiresAt time.Time `json:"expires_at" api:"nullable" format:"date-time"`
	Name      string    `json:"name" api:"nullable"`
	// True for an API key with no chosen expiry. Absent for an OAuth token and a
	// workload token.
	NeverExpires bool             `json:"never_expires" api:"nullable"`
	JSON         meCredentialJSON `json:"-"`
}

// meCredentialJSON contains the JSON metadata for the struct [MeCredential]
type meCredentialJSON struct {
	AllowedCidrs apijson.Field
	Scopes       apijson.Field
	Type         apijson.Field
	ID           apijson.Field
	CreatedAt    apijson.Field
	ExpiresAt    apijson.Field
	Name         apijson.Field
	NeverExpires apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *MeCredential) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r meCredentialJSON) RawJSON() string {
	return r.raw
}

type MeResponse struct {
	BusinessID string       `json:"business_id" api:"required"`
	Credential MeCredential `json:"credential" api:"required"`
	// True when the request is in live mode.
	LiveMode     bool           `json:"live_mode" api:"required"`
	BusinessName string         `json:"business_name" api:"nullable"`
	JSON         meResponseJSON `json:"-"`
}

// meResponseJSON contains the JSON metadata for the struct [MeResponse]
type meResponseJSON struct {
	BusinessID   apijson.Field
	Credential   apijson.Field
	LiveMode     apijson.Field
	BusinessName apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *MeResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r meResponseJSON) RawJSON() string {
	return r.raw
}
