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

func TestPaymentNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Payments.New(context.TODO(), dodopayments.PaymentNewParams{
		Billing: dodopayments.F(dodopayments.BillingAddressParam{
			Country: dodopayments.F(dodopayments.CountryCodeAf),
			City:    dodopayments.F("city"),
			State:   dodopayments.F("state"),
			Street:  dodopayments.F("street"),
			Zipcode: dodopayments.F("zipcode"),
		}),
		Customer: dodopayments.F[dodopayments.CustomerRequestUnionParam](dodopayments.AttachExistingCustomerParam{
			CustomerID: dodopayments.F("customer_id"),
		}),
		ProductCart: dodopayments.F([]dodopayments.OneTimeProductCartItemParam{{
			ProductID: dodopayments.F("product_id"),
			Quantity:  dodopayments.F(int64(0)),
			Addons: dodopayments.F([]dodopayments.AttachAddonParam{{
				AddonID:  dodopayments.F("addon_id"),
				Quantity: dodopayments.F(int64(0)),
			}}),
			Amount: dodopayments.F(int64(0)),
		}}),
		AdaptiveCurrencyFeesInclusive: dodopayments.F(true),
		AllowUpsell:                   dodopayments.F(true),
		AllowedPaymentMethodTypes:     dodopayments.F([]dodopayments.PaymentMethodTypes{dodopayments.PaymentMethodTypesACH}),
		BillingCurrency:               dodopayments.F(dodopayments.CurrencyAed),
		CustomerBusinessName:          dodopayments.F("customer_business_name"),
		DiscountCode:                  dodopayments.F("discount_code"),
		DiscountCodes:                 dodopayments.F([]string{"string"}),
		Force3DS:                      dodopayments.F(true),
		Metadata: dodopayments.F(dodopayments.MetadataParam{
			"foo": shared.UnionString("string"),
		}),
		PaymentLink:             dodopayments.F(true),
		PaymentMethodID:         dodopayments.F("payment_method_id"),
		RedirectImmediately:     dodopayments.F(true),
		RequirePhoneNumber:      dodopayments.F(true),
		ReturnURL:               dodopayments.F("return_url"),
		ShortLink:               dodopayments.F(true),
		ShowSavedPaymentMethods: dodopayments.F(true),
		TaxID:                   dodopayments.F("tax_id"),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestPaymentGet(t *testing.T) {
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
	_, err := client.Payments.Get(context.TODO(), "pay_gr4RizvMOXFJ6xca3y2tU")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestPaymentListWithOptionalParams(t *testing.T) {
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
	_, err := client.Payments.List(context.TODO(), dodopayments.PaymentListParams{
		BillingCountry:    dodopayments.F([]dodopayments.PaymentListParamsBillingCountry{dodopayments.PaymentListParamsBillingCountryAf}),
		BrandID:           dodopayments.F("brand_id"),
		CardNetwork:       dodopayments.F([]string{"string"}),
		CreatedAtGte:      dodopayments.F(time.Now()),
		CreatedAtLte:      dodopayments.F(time.Now()),
		Currency:          dodopayments.F(dodopayments.PaymentListParamsCurrencyAed),
		CustomerID:        dodopayments.F("customer_id"),
		HasDispute:        dodopayments.F(true),
		HasRefund:         dodopayments.F(true),
		PageNumber:        dodopayments.F(int64(0)),
		PageSize:          dodopayments.F(int64(0)),
		PaymentMethodType: dodopayments.F([]string{"string"}),
		ProductID:         dodopayments.F("product_id"),
		Q:                 dodopayments.F("q"),
		SortBy:            dodopayments.F(dodopayments.PaymentListParamsSortByCreatedAt),
		SortOrder:         dodopayments.F(dodopayments.PaymentListParamsSortOrderAsc),
		Status:            dodopayments.F(dodopayments.PaymentListParamsStatusSucceeded),
		Statuses:          dodopayments.F([]dodopayments.IntentStatus{dodopayments.IntentStatusSucceeded}),
		SubscriptionID:    dodopayments.F("subscription_id"),
		TotalAmountGte:    dodopayments.F(int64(0)),
		TotalAmountLte:    dodopayments.F(int64(0)),
		Upsell:            dodopayments.F(true),
		UpsellJourneyID:   dodopayments.F("upsell_journey_id"),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestPaymentCancel(t *testing.T) {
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
	_, err := client.Payments.Cancel(context.TODO(), "payment_id")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestPaymentGetLineItemsWithOptionalParams(t *testing.T) {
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
	_, err := client.Payments.GetLineItems(
		context.TODO(),
		"pay_gr4RizvMOXFJ6xca3y2tU",
		dodopayments.PaymentGetLineItemsParams{
			Currency: dodopayments.F(dodopayments.CurrencyAed),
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

func TestPaymentGetRetryState(t *testing.T) {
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
	_, err := client.Payments.GetRetryState(context.TODO(), "payment_id")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestPaymentRetry(t *testing.T) {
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
	_, err := client.Payments.Retry(context.TODO(), "payment_id")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
