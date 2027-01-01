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

// AuditLogService contains methods and other services that help with interacting
// with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAuditLogService] method instead.
type AuditLogService struct {
	Options []option.RequestOption
}

// NewAuditLogService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAuditLogService(opts ...option.RequestOption) (r *AuditLogService) {
	r = &AuditLogService{}
	r.Options = opts
	return
}

// Gives one entry of the Audit Log, with its bodies and its headers.
func (r *AuditLogService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *AuditEntry, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if id == "." || id == ".." {
		err = errors.New(`invalid id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("audit-logs/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Gives one page of the Audit Log of the business in the mode of the API key,
// newest first.
func (r *AuditLogService) List(ctx context.Context, query AuditLogListParams, opts ...option.RequestOption) (res *pagination.ItemsCursorPagination[AuditEntry], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "audit-logs"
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

// Gives one page of the Audit Log of the business in the mode of the API key,
// newest first.
func (r *AuditLogService) ListAutoPaging(ctx context.Context, query AuditLogListParams, opts ...option.RequestOption) *pagination.ItemsCursorPaginationAutoPager[AuditEntry] {
	return pagination.NewItemsCursorPaginationAutoPager(r.List(ctx, query, opts...))
}

// One Audit Entry. A text field with no value is null.
type AuditEntry struct {
	ID string `json:"id" api:"required"`
	// The name of the operation, for example `create_refund`.
	Action   string          `json:"action" api:"required"`
	Actor    AuditEntryActor `json:"actor" api:"required"`
	Category string          `json:"category" api:"required"`
	// The fields that the action changed, each with its value before and after.
	Changes interface{}       `json:"changes" api:"required"`
	Context AuditEntryContext `json:"context" api:"required"`
	// The time of the request or of the event, in UTC.
	CreatedAt time.Time        `json:"created_at" api:"required" format:"date-time"`
	Device    AuditEntryDevice `json:"device" api:"required"`
	// The client IP address and its location.
	IP AuditEntryIP `json:"ip" api:"required"`
	// The log that holds an Audit Entry.
	Log AuditEntryLog `json:"log" api:"required"`
	// The IDs of the objects of the action.
	ObjectIDs []string          `json:"object_ids" api:"required"`
	Request   AuditEntryRequest `json:"request" api:"required"`
	// The status that a read shows. The table stores `interrupted` as `pending`.
	Status AuditEntryStatus `json:"status" api:"required"`
	// One sentence that gives the action of the Actor.
	Summary string `json:"summary" api:"required"`
	// The Surface of an Audit Entry.
	Surface AuditEntrySurface `json:"surface" api:"required"`
	// Null for an entry with no error.
	Error AuditEntryError `json:"error" api:"nullable"`
	// Null for an entry with no recorded response.
	Response AuditEntryResponse `json:"response" api:"nullable"`
	JSON     auditEntryJSON     `json:"-"`
}

// auditEntryJSON contains the JSON metadata for the struct [AuditEntry]
type auditEntryJSON struct {
	ID          apijson.Field
	Action      apijson.Field
	Actor       apijson.Field
	Category    apijson.Field
	Changes     apijson.Field
	Context     apijson.Field
	CreatedAt   apijson.Field
	Device      apijson.Field
	IP          apijson.Field
	Log         apijson.Field
	ObjectIDs   apijson.Field
	Request     apijson.Field
	Status      apijson.Field
	Summary     apijson.Field
	Surface     apijson.Field
	Error       apijson.Field
	Response    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AuditEntry) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r auditEntryJSON) RawJSON() string {
	return r.raw
}

type AuditEntryActor struct {
	// The type of the Actor of an Audit Entry.
	Type AuditEntryActorType `json:"type" api:"required"`
	// The ID of the API key or of the OAuth client.
	CredentialID   string `json:"credential_id" api:"nullable"`
	CredentialName string `json:"credential_name" api:"nullable"`
	CustomerID     string `json:"customer_id" api:"nullable"`
	// For a `customer` Actor, the email of the customer.
	Email string              `json:"email" api:"nullable"`
	Name  string              `json:"name" api:"nullable"`
	Role  string              `json:"role" api:"nullable"`
	JSON  auditEntryActorJSON `json:"-"`
}

// auditEntryActorJSON contains the JSON metadata for the struct [AuditEntryActor]
type auditEntryActorJSON struct {
	Type           apijson.Field
	CredentialID   apijson.Field
	CredentialName apijson.Field
	CustomerID     apijson.Field
	Email          apijson.Field
	Name           apijson.Field
	Role           apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *AuditEntryActor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r auditEntryActorJSON) RawJSON() string {
	return r.raw
}

// The type of the Actor of an Audit Entry.
type AuditEntryActorType string

const (
	AuditEntryActorTypeMerchantUser     AuditEntryActorType = "merchant_user"
	AuditEntryActorTypeAPIKey           AuditEntryActorType = "api_key"
	AuditEntryActorTypeOAuthClient      AuditEntryActorType = "oauth_client"
	AuditEntryActorTypeCustomer         AuditEntryActorType = "customer"
	AuditEntryActorTypeDodoTeam         AuditEntryActorType = "dodo_team"
	AuditEntryActorTypeSystem           AuditEntryActorType = "system"
	AuditEntryActorTypeConnectedAccount AuditEntryActorType = "connected_account"
)

func (r AuditEntryActorType) IsKnown() bool {
	switch r {
	case AuditEntryActorTypeMerchantUser, AuditEntryActorTypeAPIKey, AuditEntryActorTypeOAuthClient, AuditEntryActorTypeCustomer, AuditEntryActorTypeDodoTeam, AuditEntryActorTypeSystem, AuditEntryActorTypeConnectedAccount:
		return true
	}
	return false
}

type AuditEntryContext struct {
	BusinessID string `json:"business_id" api:"required"`
	BrandID    string `json:"brand_id" api:"nullable"`
	// Null for an entry with no mode. Such an entry is in each mode.
	LiveMode bool                  `json:"live_mode" api:"nullable"`
	JSON     auditEntryContextJSON `json:"-"`
}

// auditEntryContextJSON contains the JSON metadata for the struct
// [AuditEntryContext]
type auditEntryContextJSON struct {
	BusinessID  apijson.Field
	BrandID     apijson.Field
	LiveMode    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AuditEntryContext) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r auditEntryContextJSON) RawJSON() string {
	return r.raw
}

type AuditEntryDevice struct {
	// A hash of the Device ID.
	ID        string               `json:"id" api:"nullable"`
	UserAgent string               `json:"user_agent" api:"nullable"`
	JSON      auditEntryDeviceJSON `json:"-"`
}

// auditEntryDeviceJSON contains the JSON metadata for the struct
// [AuditEntryDevice]
type auditEntryDeviceJSON struct {
	ID          apijson.Field
	UserAgent   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AuditEntryDevice) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r auditEntryDeviceJSON) RawJSON() string {
	return r.raw
}

// The client IP address and its location.
type AuditEntryIP struct {
	Address   string           `json:"address" api:"nullable"`
	City      string           `json:"city" api:"nullable"`
	Country   string           `json:"country" api:"nullable"`
	Latitude  float64          `json:"latitude" api:"nullable"`
	Longitude float64          `json:"longitude" api:"nullable"`
	JSON      auditEntryIPJSON `json:"-"`
}

// auditEntryIPJSON contains the JSON metadata for the struct [AuditEntryIP]
type auditEntryIPJSON struct {
	Address     apijson.Field
	City        apijson.Field
	Country     apijson.Field
	Latitude    apijson.Field
	Longitude   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AuditEntryIP) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r auditEntryIPJSON) RawJSON() string {
	return r.raw
}

// The log that holds an Audit Entry.
type AuditEntryLog string

const (
	AuditEntryLogSecurity AuditEntryLog = "security"
	AuditEntryLogAudit    AuditEntryLog = "audit"
)

func (r AuditEntryLog) IsKnown() bool {
	switch r {
	case AuditEntryLogSecurity, AuditEntryLogAudit:
		return true
	}
	return false
}

type AuditEntryRequest struct {
	// The size of the request body in bytes.
	BodyBytes int64 `json:"body_bytes" api:"required"`
	// The request ID.
	ID string `json:"id" api:"nullable"`
	// Only the detail route gives this field. Null for an entry with no stored body.
	Body     string `json:"body" api:"nullable"`
	Endpoint string `json:"endpoint" api:"nullable"`
	// Only the detail route gives this field. Null for an entry with no stored
	// headers.
	Headers interface{} `json:"headers" api:"nullable"`
	// Null for an entry with no request.
	Method string                `json:"method" api:"nullable"`
	JSON   auditEntryRequestJSON `json:"-"`
}

// auditEntryRequestJSON contains the JSON metadata for the struct
// [AuditEntryRequest]
type auditEntryRequestJSON struct {
	BodyBytes   apijson.Field
	ID          apijson.Field
	Body        apijson.Field
	Endpoint    apijson.Field
	Headers     apijson.Field
	Method      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AuditEntryRequest) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r auditEntryRequestJSON) RawJSON() string {
	return r.raw
}

// The status that a read shows. The table stores `interrupted` as `pending`.
type AuditEntryStatus string

const (
	AuditEntryStatusPending     AuditEntryStatus = "pending"
	AuditEntryStatusSucceeded   AuditEntryStatus = "succeeded"
	AuditEntryStatusFailed      AuditEntryStatus = "failed"
	AuditEntryStatusInterrupted AuditEntryStatus = "interrupted"
)

func (r AuditEntryStatus) IsKnown() bool {
	switch r {
	case AuditEntryStatusPending, AuditEntryStatusSucceeded, AuditEntryStatusFailed, AuditEntryStatusInterrupted:
		return true
	}
	return false
}

// The Surface of an Audit Entry.
type AuditEntrySurface string

const (
	AuditEntrySurfaceDashboard              AuditEntrySurface = "dashboard"
	AuditEntrySurfaceAPI                    AuditEntrySurface = "api"
	AuditEntrySurfaceMcp                    AuditEntrySurface = "mcp"
	AuditEntrySurfaceSentra                 AuditEntrySurface = "sentra"
	AuditEntrySurfaceCustomerPortal         AuditEntrySurface = "customer_portal"
	AuditEntrySurfaceDodoInternal           AuditEntrySurface = "dodo_internal"
	AuditEntrySurfaceSystem                 AuditEntrySurface = "system"
	AuditEntrySurfaceConnectedAccountPortal AuditEntrySurface = "connected_account_portal"
)

func (r AuditEntrySurface) IsKnown() bool {
	switch r {
	case AuditEntrySurfaceDashboard, AuditEntrySurfaceAPI, AuditEntrySurfaceMcp, AuditEntrySurfaceSentra, AuditEntrySurfaceCustomerPortal, AuditEntrySurfaceDodoInternal, AuditEntrySurfaceSystem, AuditEntrySurfaceConnectedAccountPortal:
		return true
	}
	return false
}

// Null for an entry with no error.
type AuditEntryError struct {
	Code    string              `json:"code" api:"nullable"`
	Message string              `json:"message" api:"nullable"`
	JSON    auditEntryErrorJSON `json:"-"`
}

// auditEntryErrorJSON contains the JSON metadata for the struct [AuditEntryError]
type auditEntryErrorJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AuditEntryError) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r auditEntryErrorJSON) RawJSON() string {
	return r.raw
}

// Null for an entry with no recorded response.
type AuditEntryResponse struct {
	// The size of the response body in bytes.
	BodyBytes  int64 `json:"body_bytes" api:"required"`
	HTTPStatus int64 `json:"http_status" api:"required"`
	// Only the detail route gives this field. Null for an entry with no stored body.
	Body string `json:"body" api:"nullable"`
	// Only the detail route gives this field. Null for an entry with no stored
	// headers.
	Headers interface{}            `json:"headers" api:"nullable"`
	JSON    auditEntryResponseJSON `json:"-"`
}

// auditEntryResponseJSON contains the JSON metadata for the struct
// [AuditEntryResponse]
type auditEntryResponseJSON struct {
	BodyBytes   apijson.Field
	HTTPStatus  apijson.Field
	Body        apijson.Field
	Headers     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AuditEntryResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r auditEntryResponseJSON) RawJSON() string {
	return r.raw
}

type AuditLogListParams struct {
	// A maximum of 50 values, each with a maximum of 256 characters.
	Action param.Field[[]string] `query:"action"`
	// A maximum of 50 values.
	ActorType param.Field[[]AuditLogListParamsActorType] `query:"actor_type"`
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
	// Only the entries of the customer with this email. A maximum of 256 characters.
	CustomerEmail param.Field[string] `query:"customer_email"`
	// For example `POST`. A maximum of 50 values, each with a maximum of 256
	// characters.
	HTTPMethod param.Field[[]string] `query:"http_method"`
	// A maximum of 256 characters.
	IPAddress param.Field[string] `query:"ip_address"`
	// From 1 to 100. The default is 50.
	PageSize param.Field[int64] `query:"page_size"`
	// An object ID or a request ID, with a maximum of 256 characters.
	Search param.Field[string] `query:"search"`
	// A maximum of 50 values.
	Status param.Field[[]AuditLogListParamsStatus] `query:"status"`
	// A maximum of 50 values.
	Surface param.Field[[]AuditLogListParamsSurface] `query:"surface"`
}

// URLQuery serializes [AuditLogListParams]'s query parameters as `url.Values`.
func (r AuditLogListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// The type of the Actor of an Audit Entry.
type AuditLogListParamsActorType string

const (
	AuditLogListParamsActorTypeMerchantUser     AuditLogListParamsActorType = "merchant_user"
	AuditLogListParamsActorTypeAPIKey           AuditLogListParamsActorType = "api_key"
	AuditLogListParamsActorTypeOAuthClient      AuditLogListParamsActorType = "oauth_client"
	AuditLogListParamsActorTypeCustomer         AuditLogListParamsActorType = "customer"
	AuditLogListParamsActorTypeDodoTeam         AuditLogListParamsActorType = "dodo_team"
	AuditLogListParamsActorTypeSystem           AuditLogListParamsActorType = "system"
	AuditLogListParamsActorTypeConnectedAccount AuditLogListParamsActorType = "connected_account"
)

func (r AuditLogListParamsActorType) IsKnown() bool {
	switch r {
	case AuditLogListParamsActorTypeMerchantUser, AuditLogListParamsActorTypeAPIKey, AuditLogListParamsActorTypeOAuthClient, AuditLogListParamsActorTypeCustomer, AuditLogListParamsActorTypeDodoTeam, AuditLogListParamsActorTypeSystem, AuditLogListParamsActorTypeConnectedAccount:
		return true
	}
	return false
}

// The status that a read shows. The table stores `interrupted` as `pending`.
type AuditLogListParamsStatus string

const (
	AuditLogListParamsStatusPending     AuditLogListParamsStatus = "pending"
	AuditLogListParamsStatusSucceeded   AuditLogListParamsStatus = "succeeded"
	AuditLogListParamsStatusFailed      AuditLogListParamsStatus = "failed"
	AuditLogListParamsStatusInterrupted AuditLogListParamsStatus = "interrupted"
)

func (r AuditLogListParamsStatus) IsKnown() bool {
	switch r {
	case AuditLogListParamsStatusPending, AuditLogListParamsStatusSucceeded, AuditLogListParamsStatusFailed, AuditLogListParamsStatusInterrupted:
		return true
	}
	return false
}

// The Surface of an Audit Entry.
type AuditLogListParamsSurface string

const (
	AuditLogListParamsSurfaceDashboard              AuditLogListParamsSurface = "dashboard"
	AuditLogListParamsSurfaceAPI                    AuditLogListParamsSurface = "api"
	AuditLogListParamsSurfaceMcp                    AuditLogListParamsSurface = "mcp"
	AuditLogListParamsSurfaceSentra                 AuditLogListParamsSurface = "sentra"
	AuditLogListParamsSurfaceCustomerPortal         AuditLogListParamsSurface = "customer_portal"
	AuditLogListParamsSurfaceDodoInternal           AuditLogListParamsSurface = "dodo_internal"
	AuditLogListParamsSurfaceSystem                 AuditLogListParamsSurface = "system"
	AuditLogListParamsSurfaceConnectedAccountPortal AuditLogListParamsSurface = "connected_account_portal"
)

func (r AuditLogListParamsSurface) IsKnown() bool {
	switch r {
	case AuditLogListParamsSurfaceDashboard, AuditLogListParamsSurfaceAPI, AuditLogListParamsSurfaceMcp, AuditLogListParamsSurfaceSentra, AuditLogListParamsSurfaceCustomerPortal, AuditLogListParamsSurfaceDodoInternal, AuditLogListParamsSurfaceSystem, AuditLogListParamsSurfaceConnectedAccountPortal:
		return true
	}
	return false
}
