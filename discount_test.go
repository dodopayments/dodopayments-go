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

func TestDiscountNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Discounts.New(context.TODO(), dodopayments.DiscountNewParams{
		Amount: dodopayments.F(int64(0)),
		Type:   dodopayments.F(dodopayments.DiscountTypeFlat),
		Code:   dodopayments.F("code"),
		CurrencyOptions: dodopayments.F([]dodopayments.DiscountNewParamsCurrencyOption{{
			Currency:          dodopayments.F(dodopayments.CurrencyAed),
			IsDefault:         dodopayments.F(true),
			MaxAmountPossible: dodopayments.F(int64(0)),
			MinimumSubtotal:   dodopayments.F(int64(0)),
		}}),
		CustomerEligibility: dodopayments.F(dodopayments.DiscountNewParamsCustomerEligibilityAny),
		ExpiresAt:           dodopayments.F(time.Now()),
		Metadata: dodopayments.F(dodopayments.MetadataParam{
			"foo": shared.UnionString("string"),
		}),
		Name:                  dodopayments.F("name"),
		PerCustomerUsageLimit: dodopayments.F(int64(0)),
		PreserveOnPlanChange:  dodopayments.F(true),
		RestrictedTo:          dodopayments.F([]string{"string"}),
		StartsAt:              dodopayments.F(time.Now()),
		SubscriptionCycles:    dodopayments.F(int64(0)),
		UsageLimit:            dodopayments.F(int64(0)),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDiscountGet(t *testing.T) {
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
	_, err := client.Discounts.Get(context.TODO(), "dsc_qxxEmg5PuM1uNTE0LgkP9")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDiscountUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Discounts.Update(
		context.TODO(),
		"dsc_qxxEmg5PuM1uNTE0LgkP9",
		dodopayments.DiscountUpdateParams{
			Amount: dodopayments.F(int64(0)),
			Code:   dodopayments.F("code"),
			CurrencyOptions: dodopayments.F([]dodopayments.DiscountUpdateParamsCurrencyOption{{
				Currency:          dodopayments.F(dodopayments.CurrencyAed),
				IsDefault:         dodopayments.F(true),
				MaxAmountPossible: dodopayments.F(int64(0)),
				MinimumSubtotal:   dodopayments.F(int64(0)),
			}}),
			CustomerEligibility: dodopayments.F(dodopayments.DiscountUpdateParamsCustomerEligibilityAny),
			ExpiresAt:           dodopayments.F(time.Now()),
			Metadata: dodopayments.F(dodopayments.MetadataParam{
				"foo": shared.UnionString("string"),
			}),
			Name:                  dodopayments.F("name"),
			PerCustomerUsageLimit: dodopayments.F(int64(0)),
			PreserveOnPlanChange:  dodopayments.F(true),
			RestrictedTo:          dodopayments.F([]string{"string"}),
			StartsAt:              dodopayments.F(time.Now()),
			SubscriptionCycles:    dodopayments.F(int64(0)),
			Type:                  dodopayments.F(dodopayments.DiscountTypeFlat),
			UsageLimit:            dodopayments.F(int64(0)),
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

func TestDiscountListWithOptionalParams(t *testing.T) {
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
	_, err := client.Discounts.List(context.TODO(), dodopayments.DiscountListParams{
		Active:       dodopayments.F(true),
		Code:         dodopayments.F("code"),
		DiscountType: dodopayments.F(dodopayments.DiscountTypeFlat),
		PageNumber:   dodopayments.F(int64(0)),
		PageSize:     dodopayments.F(int64(0)),
		ProductID:    dodopayments.F("product_id"),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDiscountDelete(t *testing.T) {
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
	err := client.Discounts.Delete(context.TODO(), "dsc_qxxEmg5PuM1uNTE0LgkP9")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDiscountGetByCode(t *testing.T) {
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
	_, err := client.Discounts.GetByCode(context.TODO(), "code")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDiscountGetReservations(t *testing.T) {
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
	_, err := client.Discounts.GetReservations(context.TODO(), "dsc_qxxEmg5PuM1uNTE0LgkP9")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
