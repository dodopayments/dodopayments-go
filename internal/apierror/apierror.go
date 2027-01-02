// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package apierror

import (
	"fmt"
	"net/http"
	"net/http/httputil"

	"github.com/dodopayments/dodopayments-go/internal"
	"github.com/dodopayments/dodopayments-go/internal/apijson"
	"github.com/tidwall/gjson"
)

// Error represents an error that originates from the API, i.e. when a request is
// made and the API returns a response with a HTTP status code. Other errors are
// not wrapped by this SDK.
type Error struct {
	JSON       errorJSON `json:"-"`
	StatusCode int
	// Code is the code of the API error, for example "NOT_FOUND". It is empty if the
	// response has no code.
	Code     string
	Request  *http.Request
	Response *http.Response
}

// errorJSON contains the JSON metadata for the struct [Error]
type errorJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r errorJSON) RawJSON() string {
	return r.raw
}

func (r *Error) UnmarshalJSON(data []byte) (err error) {
	if err = apijson.UnmarshalRoot(data, r); err != nil {
		return err
	}
	if code := gjson.Parse(r.JSON.ExtraFields["code"].Raw()); code.Type == gjson.String {
		r.Code = code.String()
	}
	return nil
}

func (r *Error) Error() string {
	// Attempt to re-populate the response body
	return fmt.Sprintf("%s \"%s\": %d %s %s", r.Request.Method, r.Request.URL, r.Response.StatusCode, http.StatusText(r.Response.StatusCode), r.JSON.RawJSON())
}

// DumpRequest returns the HTTP request as text, without credentials.
func (r *Error) DumpRequest(body bool) []byte {
	if r.Request.GetBody != nil {
		r.Request.Body, _ = r.Request.GetBody()
	}
	out, _ := httputil.DumpRequestOut(r.Request, body)
	return internal.RedactDump(out)
}

// DumpResponse returns the HTTP response as text, without credentials.
func (r *Error) DumpResponse(body bool) []byte {
	out, _ := httputil.DumpResponse(r.Response, body)
	return internal.RedactDump(out)
}
