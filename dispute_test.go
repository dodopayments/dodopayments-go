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
)

func TestDisputeGet(t *testing.T) {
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
	_, err := client.Disputes.Get(context.TODO(), "dispute_id")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDisputeListWithOptionalParams(t *testing.T) {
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
	_, err := client.Disputes.List(context.TODO(), dodopayments.DisputeListParams{
		AmountGte:       dodopayments.F(int64(0)),
		AmountLte:       dodopayments.F(int64(0)),
		BillingCountry:  dodopayments.F([]dodopayments.DisputeListParamsBillingCountry{dodopayments.DisputeListParamsBillingCountryAf}),
		CreatedAtGte:    dodopayments.F(time.Now()),
		CreatedAtLte:    dodopayments.F(time.Now()),
		Currency:        dodopayments.F(dodopayments.DisputeListParamsCurrencyAed),
		CustomerID:      dodopayments.F("customer_id"),
		DisputeStage:    dodopayments.F(dodopayments.DisputeListParamsDisputeStagePreDispute),
		DisputeStages:   dodopayments.F([]dodopayments.DisputeListParamsDisputeStage{dodopayments.DisputeListParamsDisputeStagePreDispute}),
		DisputeStatus:   dodopayments.F(dodopayments.DisputeListParamsDisputeStatusDisputeOpened),
		DisputeStatuses: dodopayments.F([]dodopayments.DisputeListParamsDisputeStatus{dodopayments.DisputeListParamsDisputeStatusDisputeOpened}),
		PageNumber:      dodopayments.F(int64(0)),
		PageSize:        dodopayments.F(int64(0)),
		SortBy:          dodopayments.F(dodopayments.DisputeListParamsSortByCreatedAt),
		SortOrder:       dodopayments.F(dodopayments.DisputeListParamsSortOrderAsc),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDisputeAccept(t *testing.T) {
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
	_, err := client.Disputes.Accept(context.TODO(), "dispute_id")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDisputeChallengeWithOptionalParams(t *testing.T) {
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
	_, err := client.Disputes.Challenge(
		context.TODO(),
		"dispute_id",
		dodopayments.DisputeChallengeParams{
			Files: dodopayments.F([]dodopayments.EvidenceFileInputParam{{
				FileID:       dodopayments.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				FileName:     dodopayments.F("file_name"),
				EvidenceType: dodopayments.F(dodopayments.EvidenceFileTypeReceipt),
			}}),
			ProductServiceDetails: dodopayments.F("product_service_details"),
			ProductType:           dodopayments.F("product_type"),
			ReasonToWin:           dodopayments.F("reason_to_win"),
			Remarks:               dodopayments.F("remarks"),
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
