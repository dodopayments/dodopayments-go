// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dodopayments

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/dodopayments/dodopayments-go/internal/apiquery"
	"github.com/dodopayments/dodopayments-go/internal/param"
	"github.com/dodopayments/dodopayments-go/internal/requestconfig"
	"github.com/dodopayments/dodopayments-go/option"
	"github.com/dodopayments/dodopayments-go/packages/pagination"
)

// SecurityHistoryService contains methods and other services that help with
// interacting with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSecurityHistoryService] method instead.
type SecurityHistoryService struct {
	Options []option.RequestOption
}

// NewSecurityHistoryService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewSecurityHistoryService(opts ...option.RequestOption) (r *SecurityHistoryService) {
	r = &SecurityHistoryService{}
	r.Options = opts
	return
}

// Gives one page of the Security History of the business, newest first.
func (r *SecurityHistoryService) List(ctx context.Context, query SecurityHistoryListParams, opts ...option.RequestOption) (res *pagination.ItemsCursorPagination[AuditEntry], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "security-history"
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

// Gives one page of the Security History of the business, newest first.
func (r *SecurityHistoryService) ListAutoPaging(ctx context.Context, query SecurityHistoryListParams, opts ...option.RequestOption) *pagination.ItemsCursorPaginationAutoPager[AuditEntry] {
	return pagination.NewItemsCursorPaginationAutoPager(r.List(ctx, query, opts...))
}

type SecurityHistoryListParams struct {
	// A maximum of 50 values, each with a maximum of 256 characters.
	Action param.Field[[]string] `query:"action"`
	// A maximum of 50 values.
	ActorType param.Field[[]SecurityHistoryListParamsActorType] `query:"actor_type"`
	// A maximum of 50 values, each with a maximum of 256 characters.
	ActorUserID param.Field[[]string] `query:"actor_user_id"`
	// A maximum of 50 values, each with a maximum of 256 characters.
	Category param.Field[[]string] `query:"category"`
	// Only the entries at this time or later, in UTC. The default is 30 days before
	// `created_at_lte`.
	CreatedAtGte param.Field[time.Time] `query:"created_at_gte" format:"date-time"`
	// Only the entries at this time or before, in UTC. The default is the current
	// time.
	CreatedAtLte param.Field[time.Time] `query:"created_at_lte" format:"date-time"`
	// A maximum of 50 values, each with a maximum of 256 characters.
	CredentialID param.Field[[]string] `query:"credential_id"`
	// The `next_cursor` value of the page before.
	Cursor param.Field[string] `query:"cursor"`
	// A maximum of 50 values, each with a maximum of 256 characters.
	DeviceID param.Field[[]string] `query:"device_id"`
	// A maximum of 256 characters.
	IPAddress param.Field[string] `query:"ip_address"`
	// Only the entries of this mode. With no value, the result has the entries of the
	// two modes.
	Mode param.Field[SecurityHistoryListParamsMode] `query:"mode"`
	// From 1 to 100. The default is 50.
	PageSize param.Field[int64] `query:"page_size"`
	// A maximum of 50 values.
	Surface param.Field[[]SecurityHistoryListParamsSurface] `query:"surface"`
}

// URLQuery serializes [SecurityHistoryListParams]'s query parameters as
// `url.Values`.
func (r SecurityHistoryListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// The type of the Actor of an Audit Entry.
type SecurityHistoryListParamsActorType string

const (
	SecurityHistoryListParamsActorTypeMerchantUser     SecurityHistoryListParamsActorType = "merchant_user"
	SecurityHistoryListParamsActorTypeAPIKey           SecurityHistoryListParamsActorType = "api_key"
	SecurityHistoryListParamsActorTypeOAuthClient      SecurityHistoryListParamsActorType = "oauth_client"
	SecurityHistoryListParamsActorTypeCustomer         SecurityHistoryListParamsActorType = "customer"
	SecurityHistoryListParamsActorTypeDodoTeam         SecurityHistoryListParamsActorType = "dodo_team"
	SecurityHistoryListParamsActorTypeSystem           SecurityHistoryListParamsActorType = "system"
	SecurityHistoryListParamsActorTypeConnectedAccount SecurityHistoryListParamsActorType = "connected_account"
)

func (r SecurityHistoryListParamsActorType) IsKnown() bool {
	switch r {
	case SecurityHistoryListParamsActorTypeMerchantUser, SecurityHistoryListParamsActorTypeAPIKey, SecurityHistoryListParamsActorTypeOAuthClient, SecurityHistoryListParamsActorTypeCustomer, SecurityHistoryListParamsActorTypeDodoTeam, SecurityHistoryListParamsActorTypeSystem, SecurityHistoryListParamsActorTypeConnectedAccount:
		return true
	}
	return false
}

// Only the entries of this mode. With no value, the result has the entries of the
// two modes.
type SecurityHistoryListParamsMode string

const (
	SecurityHistoryListParamsModeLive SecurityHistoryListParamsMode = "live"
	SecurityHistoryListParamsModeTest SecurityHistoryListParamsMode = "test"
)

func (r SecurityHistoryListParamsMode) IsKnown() bool {
	switch r {
	case SecurityHistoryListParamsModeLive, SecurityHistoryListParamsModeTest:
		return true
	}
	return false
}

// The Surface of an Audit Entry.
type SecurityHistoryListParamsSurface string

const (
	SecurityHistoryListParamsSurfaceDashboard              SecurityHistoryListParamsSurface = "dashboard"
	SecurityHistoryListParamsSurfaceAPI                    SecurityHistoryListParamsSurface = "api"
	SecurityHistoryListParamsSurfaceMcp                    SecurityHistoryListParamsSurface = "mcp"
	SecurityHistoryListParamsSurfaceSentra                 SecurityHistoryListParamsSurface = "sentra"
	SecurityHistoryListParamsSurfaceCustomerPortal         SecurityHistoryListParamsSurface = "customer_portal"
	SecurityHistoryListParamsSurfaceDodoInternal           SecurityHistoryListParamsSurface = "dodo_internal"
	SecurityHistoryListParamsSurfaceSystem                 SecurityHistoryListParamsSurface = "system"
	SecurityHistoryListParamsSurfaceConnectedAccountPortal SecurityHistoryListParamsSurface = "connected_account_portal"
)

func (r SecurityHistoryListParamsSurface) IsKnown() bool {
	switch r {
	case SecurityHistoryListParamsSurfaceDashboard, SecurityHistoryListParamsSurfaceAPI, SecurityHistoryListParamsSurfaceMcp, SecurityHistoryListParamsSurfaceSentra, SecurityHistoryListParamsSurfaceCustomerPortal, SecurityHistoryListParamsSurfaceDodoInternal, SecurityHistoryListParamsSurfaceSystem, SecurityHistoryListParamsSurfaceConnectedAccountPortal:
		return true
	}
	return false
}
