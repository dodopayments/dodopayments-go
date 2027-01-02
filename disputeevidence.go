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

// DisputeEvidenceService contains methods and other services that help with
// interacting with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewDisputeEvidenceService] method instead.
type DisputeEvidenceService struct {
	Options []option.RequestOption
}

// NewDisputeEvidenceService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewDisputeEvidenceService(opts ...option.RequestOption) (r *DisputeEvidenceService) {
	r = &DisputeEvidenceService{}
	r.Options = opts
	return
}

// Get one evidence of a dispute.
func (r *DisputeEvidenceService) Get(ctx context.Context, disputeID string, evidenceID string, opts ...option.RequestOption) (res *DisputeEvidence, err error) {
	opts = slices.Concat(r.Options, opts)
	if disputeID == "" {
		err = errors.New("missing required dispute_id parameter")
		return nil, err
	}
	if disputeID == "." || disputeID == ".." {
		err = errors.New(`invalid dispute_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	if evidenceID == "" {
		err = errors.New("missing required evidence_id parameter")
		return nil, err
	}
	if evidenceID == "." || evidenceID == ".." {
		err = errors.New(`invalid evidence_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("disputes/%s/evidences/%s", url.PathEscape(disputeID), url.PathEscape(evidenceID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List the evidences of a dispute, newest first.
func (r *DisputeEvidenceService) List(ctx context.Context, disputeID string, query DisputeEvidenceListParams, opts ...option.RequestOption) (res *pagination.DefaultPageNumberPagination[DisputeEvidence], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if disputeID == "" {
		err = errors.New("missing required dispute_id parameter")
		return nil, err
	}
	if disputeID == "." || disputeID == ".." {
		err = errors.New(`invalid dispute_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("disputes/%s/evidences", url.PathEscape(disputeID))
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

// List the evidences of a dispute, newest first.
func (r *DisputeEvidenceService) ListAutoPaging(ctx context.Context, disputeID string, query DisputeEvidenceListParams, opts ...option.RequestOption) *pagination.DefaultPageNumberPaginationAutoPager[DisputeEvidence] {
	return pagination.NewDefaultPageNumberPaginationAutoPager(r.List(ctx, disputeID, query, opts...))
}

type DisputeEvidence struct {
	// Unique identifier for the evidence record
	ID string `json:"id" api:"required" format:"uuid"`
	// When the evidence was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The files of the evidence. For an evidence from before the file list, the files
	// are `evidence_doc_id` and `access_log_id`.
	Files []DisputeEvidenceFile `json:"files" api:"required"`
	// UUID of the access log
	AccessLogID string `json:"access_log_id" api:"nullable" format:"uuid"`
	// The dispute ID this evidence is associated with
	DisputeID string `json:"dispute_id" api:"nullable"`
	// UUID of the evidence document
	EvidenceDocID string `json:"evidence_doc_id" api:"nullable" format:"uuid"`
	// Details about the product or service
	ProductServiceDetails string `json:"product_service_details" api:"nullable"`
	// Product type
	ProductType string `json:"product_type" api:"nullable"`
	// Reason why the merchant believes they should win the dispute
	ReasonToWin string `json:"reason_to_win" api:"nullable"`
	// Remarks about the evidence
	Remarks string              `json:"remarks" api:"nullable"`
	JSON    disputeEvidenceJSON `json:"-"`
}

// disputeEvidenceJSON contains the JSON metadata for the struct [DisputeEvidence]
type disputeEvidenceJSON struct {
	ID                    apijson.Field
	CreatedAt             apijson.Field
	Files                 apijson.Field
	AccessLogID           apijson.Field
	DisputeID             apijson.Field
	EvidenceDocID         apijson.Field
	ProductServiceDetails apijson.Field
	ProductType           apijson.Field
	ReasonToWin           apijson.Field
	Remarks               apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *DisputeEvidence) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r disputeEvidenceJSON) RawJSON() string {
	return r.raw
}

// A file of the evidence in a response.
type DisputeEvidenceFile struct {
	// The ID of the file. Only the dashboard can download the file.
	FileID string `json:"file_id" api:"required" format:"uuid"`
	// The content type of the file, for example `application/pdf`. Null for a file of
	// an evidence from before the file list.
	ContentType string `json:"content_type" api:"nullable"`
	// The type of the file.
	EvidenceType EvidenceFileType `json:"evidence_type" api:"nullable"`
	// The file name. Null for a file of an evidence from before the file list.
	FileName string `json:"file_name" api:"nullable"`
	// The size of the file in bytes. Null for a file of an evidence from before the
	// file list.
	SizeBytes int64                   `json:"size_bytes" api:"nullable"`
	JSON      disputeEvidenceFileJSON `json:"-"`
}

// disputeEvidenceFileJSON contains the JSON metadata for the struct
// [DisputeEvidenceFile]
type disputeEvidenceFileJSON struct {
	FileID       apijson.Field
	ContentType  apijson.Field
	EvidenceType apijson.Field
	FileName     apijson.Field
	SizeBytes    apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *DisputeEvidenceFile) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r disputeEvidenceFileJSON) RawJSON() string {
	return r.raw
}

// A file of the evidence in the request.
type EvidenceFileInputParam struct {
	// The ID of the uploaded file, from `POST /disputes/{dispute_id}/evidence-files`
	// or `POST /dashboard/private-files`.
	FileID param.Field[string] `json:"file_id" api:"required" format:"uuid"`
	// The file name to show, for example `receipt.pdf`.
	FileName param.Field[string] `json:"file_name" api:"required"`
	// The type of the file.
	EvidenceType param.Field[EvidenceFileType] `json:"evidence_type"`
}

func (r EvidenceFileInputParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The type of an evidence file.
type EvidenceFileType string

const (
	EvidenceFileTypeReceipt               EvidenceFileType = "receipt"
	EvidenceFileTypeCustomerCommunication EvidenceFileType = "customer_communication"
	EvidenceFileTypeShippingDocumentation EvidenceFileType = "shipping_documentation"
	EvidenceFileTypeServiceDocumentation  EvidenceFileType = "service_documentation"
	EvidenceFileTypeRefundPolicy          EvidenceFileType = "refund_policy"
	EvidenceFileTypeCancellationPolicy    EvidenceFileType = "cancellation_policy"
	EvidenceFileTypeTermsOfService        EvidenceFileType = "terms_of_service"
	EvidenceFileTypeAccessActivityLog     EvidenceFileType = "access_activity_log"
	EvidenceFileTypeOther                 EvidenceFileType = "other"
)

func (r EvidenceFileType) IsKnown() bool {
	switch r {
	case EvidenceFileTypeReceipt, EvidenceFileTypeCustomerCommunication, EvidenceFileTypeShippingDocumentation, EvidenceFileTypeServiceDocumentation, EvidenceFileTypeRefundPolicy, EvidenceFileTypeCancellationPolicy, EvidenceFileTypeTermsOfService, EvidenceFileTypeAccessActivityLog, EvidenceFileTypeOther:
		return true
	}
	return false
}

type DisputeEvidenceListParams struct {
	// Page number default is 0
	PageNumber param.Field[int64] `query:"page_number"`
	// Page size default is 10 max is 100
	PageSize param.Field[int64] `query:"page_size"`
}

// URLQuery serializes [DisputeEvidenceListParams]'s query parameters as
// `url.Values`.
func (r DisputeEvidenceListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
