// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dodopayments_test

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/dodopayments/dodopayments-go"
	"github.com/dodopayments/dodopayments-go/internal/testutil"
	"github.com/dodopayments/dodopayments-go/option"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
)

func TestWebhookNewWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := dodopayments.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.Webhooks.New(context.TODO(), dodopayments.WebhookNewParams{
		URL:         dodopayments.F("url"),
		Description: dodopayments.F("description"),
		Disabled:    dodopayments.F(true),
		FilterTypes: dodopayments.F([]dodopayments.WebhookEventType{dodopayments.WebhookEventTypePaymentSucceeded}),
		Headers: dodopayments.F(map[string]string{
			"foo": "string",
		}),
		IdempotencyKey: dodopayments.F("idempotency_key"),
		Metadata: dodopayments.F(map[string]string{
			"foo": "string",
		}),
		RateLimit: dodopayments.F(int64(0)),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWebhookGet(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := dodopayments.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.Webhooks.Get(context.TODO(), "whk_YdWqVEGKmSYKbsIyDxEab")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWebhookUpdateWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := dodopayments.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.Webhooks.Update(
		context.TODO(),
		"whk_YdWqVEGKmSYKbsIyDxEab",
		dodopayments.WebhookUpdateParams{
			Description: dodopayments.F("description"),
			Disabled:    dodopayments.F(true),
			FilterTypes: dodopayments.F([]dodopayments.WebhookEventType{dodopayments.WebhookEventTypePaymentSucceeded}),
			Metadata: dodopayments.F(map[string]string{
				"foo": "string",
			}),
			RateLimit: dodopayments.F(int64(0)),
			URL:       dodopayments.F("url"),
		},
	)
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWebhookListWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := dodopayments.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.Webhooks.List(context.TODO(), dodopayments.WebhookListParams{
		Iterator: dodopayments.F("iterator"),
		Limit:    dodopayments.F(int64(0)),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWebhookDelete(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := dodopayments.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	err := client.Webhooks.Delete(context.TODO(), "whk_YdWqVEGKmSYKbsIyDxEab")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWebhookGetSecret(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := dodopayments.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.Webhooks.GetSecret(context.TODO(), "whk_YdWqVEGKmSYKbsIyDxEab")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWebhookUnsafeUnwrapUnknownEventType(t *testing.T) {
	const payload = `{"business_id":"bus_1","data":{"id":"obj_1"},"timestamp":"2026-12-01T10:00:00Z","type":"brand.new_event"}`
	var event dodopayments.UnsafeUnwrapWebhookEvent
	if err := event.UnmarshalJSON([]byte(payload)); err != nil {
		t.Fatal(err)
	}
	if union := event.AsUnion(); union != nil {
		t.Errorf("expected AsUnion to return nil, got %T", union)
	}
	data, _ := event.Data.(map[string]interface{})
	if event.Type != "brand.new_event" || event.BusinessID != "bus_1" || data["id"] != "obj_1" || event.JSON.RawJSON() != payload {
		t.Errorf("expected the values of %s, got %+v", payload, event)
	}
	if err := event.UnmarshalJSON([]byte(`"brand.new_event"`)); err == nil {
		t.Error("expected an error for a payload that is not an object")
	}
}

func TestWebhookUnwrap(t *testing.T) {
	client := dodopayments.NewClient(
		option.WithWebhookKey("whsec_c2VjcmV0Cg=="),
		option.WithBearerToken("My Bearer Token"),
	)
	payload := []byte(`{"business_id":"business_id","data":{"abandoned_at":"2019-12-27T18:11:19.117Z","abandonment_reason":"payment_failed","brand_id":"brand_id","customer_id":"customer_id","payment_id":"payment_id","status":"abandoned","recovered_payment_id":"recovered_payment_id"},"timestamp":"2019-12-27T18:11:19.117Z","type":"abandoned_checkout.detected"}`)
	wh, err := standardwebhooks.NewWebhook("whsec_c2VjcmV0Cg==")
	if err != nil {
		t.Fatal("Failed to sign test webhook message", err)
	}
	msgID := "1"
	now := time.Now()
	sig, err := wh.Sign(msgID, now, payload)
	if err != nil {
		t.Fatal("Failed to sign test webhook message:", err)
	}
	headers := make(http.Header)
	headers.Set("webhook-signature", sig)
	headers.Set("webhook-id", msgID)
	headers.Set("webhook-timestamp", strconv.FormatInt(now.Unix(), 10))
	_, err = client.Webhooks.Unwrap(payload, headers)
	if err != nil {
		t.Fatal("Failed to unwrap webhook:", err)
	}
}

// The first cases are the webhook test vectors that the SDKs for all languages
// share. The cases for a split signature are for Go.
func TestWebhookUnwrapHeaders(t *testing.T) {
	client := dodopayments.NewClient(
		option.WithWebhookKey("whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"),
		option.WithBearerToken("My Bearer Token"),
	)
	wh, err := standardwebhooks.NewWebhook("whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw")
	if err != nil {
		t.Fatal(err)
	}
	const payload = `{"business_id":"bus_1","data":{"abandoned_at":"2026-12-01T10:00:00Z","abandonment_reason":"payment_failed","brand_id":"brand_1","customer_id":"cus_1","payment_id":"pay_1","status":"abandoned"},"timestamp":"2026-12-01T10:00:00Z","type":"abandoned_checkout.detected"}`
	for _, tc := range []struct {
		name    string
		offset  time.Duration
		headers [][2]string
		payload string
		valid   bool
	}{
		{
			name: "valid",
			headers: [][2]string{
				{"webhook-id", "msg_1"},
				{"webhook-timestamp", "{timestamp}"},
				{"webhook-signature", "{signature}"},
			},
			payload: payload,
			valid:   true,
		},
		{
			name: "wrong signature",
			headers: [][2]string{
				{"webhook-id", "msg_1"},
				{"webhook-timestamp", "{timestamp}"},
				{"webhook-signature", "{wrong_signature}"},
			},
			payload: payload,
			valid:   false,
		},
		{
			name: "signature without a version",
			headers: [][2]string{
				{"webhook-id", "msg_1"},
				{"webhook-timestamp", "{timestamp}"},
				{"webhook-signature", "invalid"},
			},
			payload: payload,
			valid:   false,
		},
		{
			name:   "old timestamp",
			offset: -600 * time.Second,
			headers: [][2]string{
				{"webhook-id", "msg_1"},
				{"webhook-timestamp", "{timestamp}"},
				{"webhook-signature", "{signature}"},
			},
			payload: payload,
			valid:   false,
		},
		{
			name: "several signatures",
			headers: [][2]string{
				{"webhook-id", "msg_1"},
				{"webhook-timestamp", "{timestamp}"},
				{"webhook-signature", "{wrong_signature} {signature}"},
			},
			payload: payload,
			valid:   true,
		},
		{
			name: "several signatures, all wrong",
			headers: [][2]string{
				{"webhook-id", "msg_1"},
				{"webhook-timestamp", "{timestamp}"},
				{"webhook-signature", "{wrong_signature} {wrong_signature}"},
			},
			payload: payload,
			valid:   false,
		},
		{
			name: "title case",
			headers: [][2]string{
				{"Webhook-Id", "msg_1"},
				{"Webhook-Timestamp", "{timestamp}"},
				{"Webhook-Signature", "{signature}"},
			},
			payload: payload,
			valid:   true,
		},
		{
			name: "upper case",
			headers: [][2]string{
				{"WEBHOOK-ID", "msg_1"},
				{"WEBHOOK-TIMESTAMP", "{timestamp}"},
				{"WEBHOOK-SIGNATURE", "{signature}"},
			},
			payload: payload,
			valid:   true,
		},
		{
			name: "split header, valid signature last",
			headers: [][2]string{
				{"webhook-id", "msg_1"},
				{"webhook-timestamp", "{timestamp}"},
				{"webhook-signature", "{wrong_signature}"},
				{"webhook-signature", "{signature}"},
			},
			payload: payload,
			valid:   true,
		},
		{
			name: "split header, valid signature first",
			headers: [][2]string{
				{"webhook-id", "msg_1"},
				{"webhook-timestamp", "{timestamp}"},
				{"webhook-signature", "{signature}"},
				{"webhook-signature", "{wrong_signature}"},
			},
			payload: payload,
			valid:   true,
		},
		{
			name: "folded header, comma and space",
			headers: [][2]string{
				{"webhook-id", "msg_1"},
				{"webhook-timestamp", "{timestamp}"},
				{"webhook-signature", "{wrong_signature}, {signature}"},
			},
			payload: payload,
			valid:   true,
		},
		{
			name: "folded header, comma",
			headers: [][2]string{
				{"webhook-id", "msg_1"},
				{"webhook-timestamp", "{timestamp}"},
				{"webhook-signature", "{wrong_signature},{signature}"},
			},
			payload: payload,
			valid:   true,
		},
		{
			name: "folded header, all wrong",
			headers: [][2]string{
				{"webhook-id", "msg_1"},
				{"webhook-timestamp", "{timestamp}"},
				{"webhook-signature", "{wrong_signature}, {wrong_signature}"},
			},
			payload: payload,
			valid:   false,
		},
		{
			name: "missing id",
			headers: [][2]string{
				{"webhook-timestamp", "{timestamp}"},
				{"webhook-signature", "{signature}"},
			},
			payload: payload,
			valid:   false,
		},
		{
			name: "missing timestamp",
			headers: [][2]string{
				{"webhook-id", "msg_1"},
				{"webhook-signature", "{signature}"},
			},
			payload: payload,
			valid:   false,
		},
		{
			name: "missing signature",
			headers: [][2]string{
				{"webhook-id", "msg_1"},
				{"webhook-timestamp", "{timestamp}"},
			},
			payload: payload,
			valid:   false,
		},
		{
			name: "unknown event type",
			headers: [][2]string{
				{"webhook-id", "msg_1"},
				{"webhook-timestamp", "{timestamp}"},
				{"webhook-signature", "{signature}"},
			},
			payload: `{"business_id":"bus_1","data":{"id":"obj_1"},"timestamp":"2026-12-01T10:00:00Z","type":"brand.new_event"}`,
			valid:   true,
		},
		{
			name: "signature split at its comma",
			headers: [][2]string{
				{"Webhook-Id", "msg_1"},
				{"Webhook-Timestamp", "{timestamp}"},
				{"Webhook-Signature", "v1"},
				{"Webhook-Signature", "{base64}"},
			},
			payload: payload,
			valid:   true,
		},
		{
			name: "signatures split at each comma",
			headers: [][2]string{
				{"Webhook-Id", "msg_1"},
				{"Webhook-Timestamp", "{timestamp}"},
				{"Webhook-Signature", "v1"},
				{"Webhook-Signature", "{wrong_base64} v1"},
				{"Webhook-Signature", "{base64}"},
			},
			payload: payload,
			valid:   true,
		},
		{
			name: "space after the comma of a signature",
			headers: [][2]string{
				{"Webhook-Id", "msg_1"},
				{"Webhook-Timestamp", "{timestamp}"},
				{"Webhook-Signature", "v1, {base64}"},
			},
			payload: payload,
			valid:   true,
		},
		{
			name: "signature split at its comma, wrong",
			headers: [][2]string{
				{"Webhook-Id", "msg_1"},
				{"Webhook-Timestamp", "{timestamp}"},
				{"Webhook-Signature", "v1"},
				{"Webhook-Signature", "{wrong_base64}"},
			},
			payload: payload,
			valid:   false,
		},
		{
			name: "signature of another version first",
			headers: [][2]string{
				{"Webhook-Id", "msg_1"},
				{"Webhook-Timestamp", "{timestamp}"},
				{"Webhook-Signature", "v1a,{wrong_base64} {signature}"},
			},
			payload: payload,
			valid:   true,
		},
		{
			name: "only a signature of another version",
			headers: [][2]string{
				{"Webhook-Id", "msg_1"},
				{"Webhook-Timestamp", "{timestamp}"},
				{"Webhook-Signature", "v1a,{base64}"},
			},
			payload: payload,
			valid:   false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			timestamp := time.Now().Add(tc.offset)
			sign := func(payload string) string {
				signature, err := wh.Sign("msg_1", timestamp, []byte(payload))
				if err != nil {
					t.Fatal(err)
				}
				return signature
			}
			signature, wrong := sign(tc.payload), sign("other")
			values := strings.NewReplacer(
				"{timestamp}", strconv.FormatInt(timestamp.Unix(), 10),
				"{signature}", signature, "{base64}", strings.TrimPrefix(signature, "v1,"),
				"{wrong_signature}", wrong, "{wrong_base64}", strings.TrimPrefix(wrong, "v1,"),
			)
			headers := http.Header{}
			for _, header := range tc.headers {
				// This keeps the casing of the name. http.Header.Add changes it.
				headers[header[0]] = append(headers[header[0]], values.Replace(header[1]))
			}
			_, err := client.Webhooks.Unwrap([]byte(tc.payload), headers)
			if (err == nil) != tc.valid {
				t.Fatalf("expected valid to be %t, got error %v", tc.valid, err)
			}
		})
	}
}

func TestWebhookUnwrapUnknownEventType(t *testing.T) {
	const payload = `{"business_id":"bus_1","data":{"id":"obj_1"},"timestamp":"2026-12-01T10:00:00Z","type":"brand.new_event"}`
	var event dodopayments.UnwrapWebhookEvent
	if err := event.UnmarshalJSON([]byte(payload)); err != nil {
		t.Fatal(err)
	}
	if union := event.AsUnion(); union != nil {
		t.Errorf("expected AsUnion to return nil, got %T", union)
	}
	data, _ := event.Data.(map[string]interface{})
	if event.Type != "brand.new_event" || event.BusinessID != "bus_1" || data["id"] != "obj_1" || event.JSON.RawJSON() != payload {
		t.Errorf("expected the values of %s, got %+v", payload, event)
	}
	if err := event.UnmarshalJSON([]byte(`"brand.new_event"`)); err == nil {
		t.Error("expected an error for a payload that is not an object")
	}
}
