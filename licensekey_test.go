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

func TestLicenseKeyNewWithOptionalParams(t *testing.T) {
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
	_, err := client.LicenseKeys.New(context.TODO(), dodopayments.LicenseKeyNewParams{
		CustomerID:        dodopayments.F("customer_id"),
		Key:               dodopayments.F("key"),
		ProductID:         dodopayments.F("product_id"),
		ActivationsLimit:  dodopayments.F(int64(0)),
		ExpiresAt:         dodopayments.F(time.Now()),
		ExternalLicenseID: dodopayments.F("external_license_id"),
		SubscriptionID:    dodopayments.F("subscription_id"),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestLicenseKeyGet(t *testing.T) {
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
	_, err := client.LicenseKeys.Get(context.TODO(), "lic_7namTC0VcgrnzrF3GTSwB")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestLicenseKeyUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.LicenseKeys.Update(
		context.TODO(),
		"lic_7namTC0VcgrnzrF3GTSwB",
		dodopayments.LicenseKeyUpdateParams{
			ActivationsLimit: dodopayments.F(int64(0)),
			Disabled:         dodopayments.F(true),
			ExpiresAt:        dodopayments.F(time.Now()),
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

func TestLicenseKeyListWithOptionalParams(t *testing.T) {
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
	_, err := client.LicenseKeys.List(context.TODO(), dodopayments.LicenseKeyListParams{
		CreatedAtGte: dodopayments.F(time.Now()),
		CreatedAtLte: dodopayments.F(time.Now()),
		CustomerID:   dodopayments.F("customer_id"),
		PageNumber:   dodopayments.F(int64(0)),
		PageSize:     dodopayments.F(int64(0)),
		ProductID:    dodopayments.F("product_id"),
		Source:       dodopayments.F(dodopayments.LicenseKeyListParamsSourceAuto),
		Status:       dodopayments.F(dodopayments.LicenseKeyListParamsStatusActive),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
