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
	"github.com/dodopayments/dodopayments-go/shared"
)

func TestProductNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Products.New(context.TODO(), dodopayments.ProductNewParams{
		Name: dodopayments.F("name"),
		Price: dodopayments.F[dodopayments.PriceUnionParam](dodopayments.PriceOneTimePriceParam{
			Currency:              dodopayments.F(dodopayments.CurrencyAed),
			Price:                 dodopayments.F(int64(0)),
			Type:                  dodopayments.F(dodopayments.PriceOneTimePriceTypeOneTimePrice),
			Discount:              dodopayments.F(int64(0)),
			DiscountBps:           dodopayments.F(int64(0)),
			PayWhatYouWant:        dodopayments.F(true),
			PurchasingPowerParity: dodopayments.F(true),
			SuggestedPrice:        dodopayments.F(int64(0)),
			TaxInclusive:          dodopayments.F(true),
		}),
		TaxCategory: dodopayments.F(dodopayments.TaxCategoryDigitalProducts),
		Addons:      dodopayments.F([]string{"string"}),
		BrandID:     dodopayments.F("brand_id"),
		CreditEntitlements: dodopayments.F([]dodopayments.AttachCreditEntitlementParam{{
			CreditEntitlementID: dodopayments.F("credit_entitlement_id"),
			CreditsAmount:       dodopayments.F("credits_amount"),
			AutoTopUp: dodopayments.F(dodopayments.AutoTopUpRequestParam{
				Enabled:             dodopayments.F(true),
				Credits:             dodopayments.F("credits"),
				MaxRefillsPerPeriod: dodopayments.F(int64(0)),
				Threshold:           dodopayments.F("threshold"),
			}),
			Currency:                     dodopayments.F(dodopayments.CurrencyAed),
			ExpiresAfterDays:             dodopayments.F(int64(0)),
			ExpiresAtRenewal:             dodopayments.F(true),
			LowBalanceThresholdPercent:   dodopayments.F(int64(0)),
			MaxRolloverCount:             dodopayments.F(int64(0)),
			OverageBehavior:              dodopayments.F(dodopayments.CbbOverageBehaviorForgiveAtReset),
			OverageEnabled:               dodopayments.F(true),
			OverageLimit:                 dodopayments.F("overage_limit"),
			PricePerUnit:                 dodopayments.F("price_per_unit"),
			ProrationBehavior:            dodopayments.F(dodopayments.CbbProrationBehaviorProrate),
			RolloverEnabled:              dodopayments.F(true),
			RolloverPercentage:           dodopayments.F(int64(0)),
			RolloverTimeframeCount:       dodopayments.F(int64(0)),
			RolloverTimeframeInterval:    dodopayments.F(dodopayments.TimeIntervalDay),
			TrialCredits:                 dodopayments.F("trial_credits"),
			TrialCreditsExpireAfterTrial: dodopayments.F(true),
		}}),
		Description: dodopayments.F("description"),
		DigitalProductDelivery: dodopayments.F(dodopayments.ProductNewParamsDigitalProductDelivery{
			ExternalURL:  dodopayments.F("external_url"),
			Instructions: dodopayments.F("instructions"),
		}),
		Entitlements: dodopayments.F([]dodopayments.AttachProductEntitlementParam{{
			EntitlementID: dodopayments.F("entitlement_id"),
		}}),
		LicenseKeyActivationMessage: dodopayments.F("license_key_activation_message"),
		LicenseKeyActivationsLimit:  dodopayments.F(int64(0)),
		LicenseKeyDuration: dodopayments.F(dodopayments.LicenseKeyDurationParam{
			Count:    dodopayments.F(int64(0)),
			Interval: dodopayments.F(dodopayments.TimeIntervalDay),
		}),
		LicenseKeyEnabled: dodopayments.F(true),
		Metadata: dodopayments.F(dodopayments.MetadataParam{
			"foo": shared.UnionString("string"),
		}),
		PricingMode: dodopayments.F(dodopayments.PricingModeByCurrency),
		ReceiptNote: dodopayments.F("receipt_note"),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestProductGetWithOptionalParams(t *testing.T) {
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
	_, err := client.Products.Get(
		context.TODO(),
		"pdt_R8AWMPiV8RyJElcCKvAID",
		dodopayments.ProductGetParams{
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

func TestProductUpdateWithOptionalParams(t *testing.T) {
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
	err := client.Products.Update(
		context.TODO(),
		"pdt_R8AWMPiV8RyJElcCKvAID",
		dodopayments.ProductUpdateParams{
			Addons:  dodopayments.F([]string{"string"}),
			BrandID: dodopayments.F("brand_id"),
			CreditEntitlements: dodopayments.F([]dodopayments.AttachCreditEntitlementParam{{
				CreditEntitlementID: dodopayments.F("credit_entitlement_id"),
				CreditsAmount:       dodopayments.F("credits_amount"),
				AutoTopUp: dodopayments.F(dodopayments.AutoTopUpRequestParam{
					Enabled:             dodopayments.F(true),
					Credits:             dodopayments.F("credits"),
					MaxRefillsPerPeriod: dodopayments.F(int64(0)),
					Threshold:           dodopayments.F("threshold"),
				}),
				Currency:                     dodopayments.F(dodopayments.CurrencyAed),
				ExpiresAfterDays:             dodopayments.F(int64(0)),
				ExpiresAtRenewal:             dodopayments.F(true),
				LowBalanceThresholdPercent:   dodopayments.F(int64(0)),
				MaxRolloverCount:             dodopayments.F(int64(0)),
				OverageBehavior:              dodopayments.F(dodopayments.CbbOverageBehaviorForgiveAtReset),
				OverageEnabled:               dodopayments.F(true),
				OverageLimit:                 dodopayments.F("overage_limit"),
				PricePerUnit:                 dodopayments.F("price_per_unit"),
				ProrationBehavior:            dodopayments.F(dodopayments.CbbProrationBehaviorProrate),
				RolloverEnabled:              dodopayments.F(true),
				RolloverPercentage:           dodopayments.F(int64(0)),
				RolloverTimeframeCount:       dodopayments.F(int64(0)),
				RolloverTimeframeInterval:    dodopayments.F(dodopayments.TimeIntervalDay),
				TrialCredits:                 dodopayments.F("trial_credits"),
				TrialCreditsExpireAfterTrial: dodopayments.F(true),
			}}),
			Description: dodopayments.F("description"),
			DigitalProductDelivery: dodopayments.F(dodopayments.ProductUpdateParamsDigitalProductDelivery{
				ExternalURL:  dodopayments.F("external_url"),
				Files:        dodopayments.F([]string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"}),
				Instructions: dodopayments.F("instructions"),
			}),
			Entitlements: dodopayments.F([]dodopayments.AttachProductEntitlementParam{{
				EntitlementID: dodopayments.F("entitlement_id"),
			}}),
			ImageID:                     dodopayments.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			LicenseKeyActivationMessage: dodopayments.F("license_key_activation_message"),
			LicenseKeyActivationsLimit:  dodopayments.F(int64(0)),
			LicenseKeyDuration: dodopayments.F(dodopayments.LicenseKeyDurationParam{
				Count:    dodopayments.F(int64(0)),
				Interval: dodopayments.F(dodopayments.TimeIntervalDay),
			}),
			LicenseKeyEnabled: dodopayments.F(true),
			Metadata: dodopayments.F(dodopayments.MetadataParam{
				"foo": shared.UnionString("string"),
			}),
			Name: dodopayments.F("name"),
			Price: dodopayments.F[dodopayments.PriceUnionParam](dodopayments.PriceOneTimePriceParam{
				Currency:              dodopayments.F(dodopayments.CurrencyAed),
				Price:                 dodopayments.F(int64(0)),
				Type:                  dodopayments.F(dodopayments.PriceOneTimePriceTypeOneTimePrice),
				Discount:              dodopayments.F(int64(0)),
				DiscountBps:           dodopayments.F(int64(0)),
				PayWhatYouWant:        dodopayments.F(true),
				PurchasingPowerParity: dodopayments.F(true),
				SuggestedPrice:        dodopayments.F(int64(0)),
				TaxInclusive:          dodopayments.F(true),
			}),
			PricingMode: dodopayments.F(dodopayments.PricingModeByCurrency),
			ReceiptNote: dodopayments.F("receipt_note"),
			TaxCategory: dodopayments.F(dodopayments.TaxCategoryDigitalProducts),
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

func TestProductListWithOptionalParams(t *testing.T) {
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
	_, err := client.Products.List(context.TODO(), dodopayments.ProductListParams{
		Archived:   dodopayments.F(true),
		BrandID:    dodopayments.F("brand_id"),
		Locale:     dodopayments.F("locale"),
		PageNumber: dodopayments.F(int64(0)),
		PageSize:   dodopayments.F(int64(0)),
		Recurring:  dodopayments.F(true),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestProductArchive(t *testing.T) {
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
	err := client.Products.Archive(context.TODO(), "pdt_R8AWMPiV8RyJElcCKvAID")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestProductUnarchive(t *testing.T) {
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
	err := client.Products.Unarchive(context.TODO(), "pdt_R8AWMPiV8RyJElcCKvAID")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestProductUpdateFiles(t *testing.T) {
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
	_, err := client.Products.UpdateFiles(
		context.TODO(),
		"pdt_R8AWMPiV8RyJElcCKvAID",
		dodopayments.ProductUpdateFilesParams{
			FileName: dodopayments.F("file_name"),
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
