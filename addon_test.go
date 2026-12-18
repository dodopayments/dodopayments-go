// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dodopayments_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/dodopayments/dodopayments-go"
	"github.com/dodopayments/dodopayments-go/internal/testutil"
	"github.com/dodopayments/dodopayments-go/option"
)

func TestAddonNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Addons.New(context.TODO(), dodopayments.AddonNewParams{
		Currency:    dodopayments.F(dodopayments.CurrencyAed),
		Name:        dodopayments.F("name"),
		TaxCategory: dodopayments.F(dodopayments.TaxCategoryDigitalProducts),
		Description: dodopayments.F("description"),
		MaxQuantity: dodopayments.F(int64(0)),
		MinQuantity: dodopayments.F(int64(0)),
		Price:       dodopayments.F(int64(0)),
		PriceTiers: dodopayments.F([]dodopayments.AddonPriceTierParam{{
			Min:       dodopayments.F(int64(0)),
			UnitPrice: dodopayments.F(int64(0)),
			Max:       dodopayments.F(int64(0)),
		}}),
		PricingModel: dodopayments.F(dodopayments.AddonPricingModelFlat),
		TrialBilling: dodopayments.F(dodopayments.AddonTrialBillingAtTrialEnd),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAddonGetWithOptionalParams(t *testing.T) {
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
	_, err := client.Addons.Get(
		context.TODO(),
		"adn_NX1zdqW4Hbivsqz8vI9dc",
		dodopayments.AddonGetParams{
			Locale: dodopayments.F("locale"),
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

func TestAddonUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Addons.Update(
		context.TODO(),
		"adn_NX1zdqW4Hbivsqz8vI9dc",
		dodopayments.AddonUpdateParams{
			Currency:    dodopayments.F(dodopayments.CurrencyAed),
			Description: dodopayments.F("description"),
			ImageID:     dodopayments.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			MaxQuantity: dodopayments.F(int64(0)),
			MinQuantity: dodopayments.F(int64(0)),
			Name:        dodopayments.F("name"),
			Price:       dodopayments.F(int64(0)),
			PriceTiers: dodopayments.F([]dodopayments.AddonPriceTierParam{{
				Min:       dodopayments.F(int64(0)),
				UnitPrice: dodopayments.F(int64(0)),
				Max:       dodopayments.F(int64(0)),
			}}),
			PricingModel: dodopayments.F(dodopayments.AddonPricingModelFlat),
			TaxCategory:  dodopayments.F(dodopayments.TaxCategoryDigitalProducts),
			TrialBilling: dodopayments.F(dodopayments.AddonTrialBillingAtTrialEnd),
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

func TestAddonListWithOptionalParams(t *testing.T) {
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
	_, err := client.Addons.List(context.TODO(), dodopayments.AddonListParams{
		Archived:   dodopayments.F(true),
		Locale:     dodopayments.F("locale"),
		PageNumber: dodopayments.F(int64(0)),
		PageSize:   dodopayments.F(int64(0)),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAddonDelete(t *testing.T) {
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
	err := client.Addons.Delete(context.TODO(), "adn_NX1zdqW4Hbivsqz8vI9dc")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAddonUnarchive(t *testing.T) {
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
	err := client.Addons.Unarchive(context.TODO(), "adn_NX1zdqW4Hbivsqz8vI9dc")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAddonUpdateImages(t *testing.T) {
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
	_, err := client.Addons.UpdateImages(context.TODO(), "adn_NX1zdqW4Hbivsqz8vI9dc")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
