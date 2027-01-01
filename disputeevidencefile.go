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
	"github.com/dodopayments/dodopayments-go/internal/requestconfig"
	"github.com/dodopayments/dodopayments-go/option"
)

// DisputeEvidenceFileService contains methods and other services that help with
// interacting with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewDisputeEvidenceFileService] method instead.
type DisputeEvidenceFileService struct {
	Options []option.RequestOption
}

// NewDisputeEvidenceFileService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewDisputeEvidenceFileService(opts ...option.RequestOption) (r *DisputeEvidenceFileService) {
	r = &DisputeEvidenceFileService{}
	r.Options = opts
	return
}

// Create an upload URL for one evidence file of the dispute. Upload the file to
// this URL. Then send its `file_id` in the challenge request.
func (r *DisputeEvidenceFileService) New(ctx context.Context, disputeID string, opts ...option.RequestOption) (res *EvidenceFileUpload, err error) {
	opts = slices.Concat(r.Options, opts)
	if disputeID == "" {
		err = errors.New("missing required dispute_id parameter")
		return nil, err
	}
	if disputeID == "." || disputeID == ".." {
		err = errors.New(`invalid dispute_id parameter: it must not be "." or ".."`)
		return nil, err
	}
	path := fmt.Sprintf("disputes/%s/evidence-files", url.PathEscape(disputeID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// The upload URL of one evidence file.
type EvidenceFileUpload struct {
	// The time after which the upload URL is not valid.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// The ID of the evidence file. Put this ID in `files` of
	// `POST /disputes/{dispute_id}/challenge`.
	FileID string `json:"file_id" api:"required" format:"uuid"`
	// Send the file bytes to this URL with an HTTP PUT request before `expires_at`.
	// The file must be a PDF, JPG, PNG or ZIP file of a maximum of 5 MB.
	UploadURL string                 `json:"upload_url" api:"required"`
	JSON      evidenceFileUploadJSON `json:"-"`
}

// evidenceFileUploadJSON contains the JSON metadata for the struct
// [EvidenceFileUpload]
type evidenceFileUploadJSON struct {
	ExpiresAt   apijson.Field
	FileID      apijson.Field
	UploadURL   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EvidenceFileUpload) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evidenceFileUploadJSON) RawJSON() string {
	return r.raw
}
