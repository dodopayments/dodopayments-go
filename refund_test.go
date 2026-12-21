// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dodopayments_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/dodopayments/dodopayments-go"
	"github.com/dodopayments/dodopayments-go/internal/testutil"
	"github.com/dodopayments/dodopayments-go/option"
	"github.com/dodopayments/dodopayments-go/shared"
)

func TestRefundNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Refunds.New(context.TODO(), dodopayments.RefundNewParams{
		PaymentID: dodopayments.F("payment_id"),
		Currency:  dodopayments.F(dodopayments.CurrencyAed),
		Items: dodopayments.F([]dodopayments.RefundNewParamsItem{{
			ItemID:       dodopayments.F("item_id"),
			Amount:       dodopayments.F(int64(0)),
			TaxInclusive: dodopayments.F(true),
		}}),
		Metadata: dodopayments.F(dodopayments.MetadataParam{
			"foo": shared.UnionString("string"),
		}),
		Reason: dodopayments.F("reason"),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRefundGet(t *testing.T) {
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
	_, err := client.Refunds.Get(context.TODO(), "ref_F0gZetLvTxxBrMU2CZcmy")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRefundListWithOptionalParams(t *testing.T) {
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
	_, err := client.Refunds.List(context.TODO(), dodopayments.RefundListParams{
		AmountGte:      dodopayments.F(int64(0)),
		AmountLte:      dodopayments.F(int64(0)),
		BillingCountry: dodopayments.F([]dodopayments.RefundListParamsBillingCountry{dodopayments.RefundListParamsBillingCountryAf}),
		CreatedAtGte:   dodopayments.F(time.Now()),
		CreatedAtLte:   dodopayments.F(time.Now()),
		Currency:       dodopayments.F(dodopayments.RefundListParamsCurrencyAed),
		CustomerID:     dodopayments.F("customer_id"),
		PageNumber:     dodopayments.F(int64(0)),
		PageSize:       dodopayments.F(int64(0)),
		Q:              dodopayments.F("q"),
		SortBy:         dodopayments.F(dodopayments.RefundListParamsSortByCreatedAt),
		SortOrder:      dodopayments.F(dodopayments.RefundListParamsSortOrderAsc),
		Status:         dodopayments.F(dodopayments.RefundListParamsStatusSucceeded),
		Statuses:       dodopayments.F([]dodopayments.RefundListParamsStatus{dodopayments.RefundListParamsStatusSucceeded}),
		SubscriptionID: dodopayments.F("subscription_id"),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
