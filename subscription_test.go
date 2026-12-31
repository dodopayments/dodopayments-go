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

func TestSubscriptionNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Subscriptions.New(context.TODO(), dodopayments.SubscriptionNewParams{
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
		ProductID: dodopayments.F("product_id"),
		Quantity:  dodopayments.F(int64(0)),
		Addons: dodopayments.F([]dodopayments.AttachAddonParam{{
			AddonID:  dodopayments.F("addon_id"),
			Quantity: dodopayments.F(int64(0)),
		}}),
		AllowUpsell:               dodopayments.F(true),
		AllowedPaymentMethodTypes: dodopayments.F([]dodopayments.PaymentMethodTypes{dodopayments.PaymentMethodTypesACH}),
		BillingCurrency:           dodopayments.F(dodopayments.CurrencyAed),
		CustomerBusinessName:      dodopayments.F("customer_business_name"),
		DiscountCode:              dodopayments.F("discount_code"),
		DiscountCodes:             dodopayments.F([]string{"string"}),
		Force3DS:                  dodopayments.F(true),
		MandateMinAmountInrPaise:  dodopayments.F(int64(0)),
		Metadata: dodopayments.F(dodopayments.MetadataParam{
			"foo": shared.UnionString("string"),
		}),
		OnDemand: dodopayments.F(dodopayments.OnDemandSubscriptionParam{
			MandateOnly:                   dodopayments.F(true),
			AdaptiveCurrencyFeesInclusive: dodopayments.F(true),
			ProductCurrency:               dodopayments.F(dodopayments.CurrencyAed),
			ProductDescription:            dodopayments.F("product_description"),
			ProductPrice:                  dodopayments.F(int64(0)),
		}),
		OneTimeProductCart: dodopayments.F([]dodopayments.OneTimeProductCartItemParam{{
			ProductID: dodopayments.F("product_id"),
			Quantity:  dodopayments.F(int64(0)),
			Addons: dodopayments.F([]dodopayments.AttachAddonParam{{
				AddonID:  dodopayments.F("addon_id"),
				Quantity: dodopayments.F(int64(0)),
			}}),
			Amount: dodopayments.F(int64(0)),
		}}),
		PaymentLink:             dodopayments.F(true),
		PaymentMethodID:         dodopayments.F("payment_method_id"),
		RedirectImmediately:     dodopayments.F(true),
		RequirePhoneNumber:      dodopayments.F(true),
		ReturnURL:               dodopayments.F("return_url"),
		ShortLink:               dodopayments.F(true),
		ShowSavedPaymentMethods: dodopayments.F(true),
		TaxID:                   dodopayments.F("tax_id"),
		TrialPeriodDays:         dodopayments.F(int64(0)),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSubscriptionGetWithOptionalParams(t *testing.T) {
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
	_, err := client.Subscriptions.Get(
		context.TODO(),
		"sub_Iuaq622bbmmfOGrVTqdXv",
		dodopayments.SubscriptionGetParams{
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

func TestSubscriptionUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Subscriptions.Update(
		context.TODO(),
		"sub_Iuaq622bbmmfOGrVTqdXv",
		dodopayments.SubscriptionUpdateParams{
			Billing: dodopayments.F(dodopayments.BillingAddressParam{
				Country: dodopayments.F(dodopayments.CountryCodeAf),
				City:    dodopayments.F("city"),
				State:   dodopayments.F("state"),
				Street:  dodopayments.F("street"),
				Zipcode: dodopayments.F("zipcode"),
			}),
			CancelAtNextBillingDate: dodopayments.F(true),
			CancelReason:            dodopayments.F(dodopayments.SubscriptionUpdateParamsCancelReasonCancelledByCustomer),
			CancellationComment:     dodopayments.F("cancellation_comment"),
			CancellationFeedback:    dodopayments.F(dodopayments.CancellationFeedbackTooExpensive),
			CreditEntitlementCart: dodopayments.F([]dodopayments.SubscriptionUpdateParamsCreditEntitlementCart{{
				CreditEntitlementID: dodopayments.F("credit_entitlement_id"),
				AutoTopUp: dodopayments.F(dodopayments.AutoTopUpRequestParam{
					Enabled:             dodopayments.F(true),
					Credits:             dodopayments.F("credits"),
					MaxRefillsPerPeriod: dodopayments.F(int64(0)),
					Threshold:           dodopayments.F("threshold"),
				}),
				CreditsAmount:              dodopayments.F("credits_amount"),
				ExpiresAfterDays:           dodopayments.F(int64(0)),
				LowBalanceThresholdPercent: dodopayments.F(int64(0)),
				MaxRolloverCount:           dodopayments.F(int64(0)),
				OverageEnabled:             dodopayments.F(true),
				OverageLimit:               dodopayments.F("overage_limit"),
				RolloverEnabled:            dodopayments.F(true),
				RolloverPercentage:         dodopayments.F(int64(0)),
				RolloverTimeframeCount:     dodopayments.F(int64(0)),
				RolloverTimeframeInterval:  dodopayments.F(dodopayments.TimeIntervalDay),
			}}),
			CustomerBusinessName: dodopayments.F("customer_business_name"),
			CustomerName:         dodopayments.F("customer_name"),
			DisableOnDemand: dodopayments.F(dodopayments.SubscriptionUpdateParamsDisableOnDemand{
				NextBillingDate: dodopayments.F(time.Now()),
			}),
			Metadata: dodopayments.F(dodopayments.MetadataParam{
				"foo": shared.UnionString("string"),
			}),
			NextBillingDate:             dodopayments.F(time.Now()),
			Pause:                       dodopayments.F(true),
			PauseAtNextBillingDate:      dodopayments.F(true),
			ResumesAt:                   dodopayments.F(time.Now()),
			Status:                      dodopayments.F(dodopayments.SubscriptionStatusPending),
			SubscriptionPeriodCount:     dodopayments.F(int64(0)),
			SubscriptionPeriodInterval:  dodopayments.F(dodopayments.TimeIntervalDay),
			TaxID:                       dodopayments.F("tax_id"),
			UsageThresholdAmount:        dodopayments.F(int64(0)),
			UsageThresholdFailureAction: dodopayments.F(dodopayments.UsageThresholdFailureActionHold),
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

func TestSubscriptionListWithOptionalParams(t *testing.T) {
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
	_, err := client.Subscriptions.List(context.TODO(), dodopayments.SubscriptionListParams{
		BillingCountry:           dodopayments.F([]dodopayments.SubscriptionListParamsBillingCountry{dodopayments.SubscriptionListParamsBillingCountryAf}),
		BrandID:                  dodopayments.F("brand_id"),
		CancelAtNextBillingDate:  dodopayments.F(true),
		CreatedAtGte:             dodopayments.F(time.Now()),
		CreatedAtLte:             dodopayments.F(time.Now()),
		Currency:                 dodopayments.F(dodopayments.SubscriptionListParamsCurrencyAed),
		CustomerID:               dodopayments.F("customer_id"),
		Locale:                   dodopayments.F("locale"),
		NextBillingDateGte:       dodopayments.F(time.Now()),
		NextBillingDateLte:       dodopayments.F(time.Now()),
		PageNumber:               dodopayments.F(int64(0)),
		PageSize:                 dodopayments.F(int64(0)),
		PaymentFrequencyInterval: dodopayments.F([]dodopayments.SubscriptionListParamsPaymentFrequencyInterval{dodopayments.SubscriptionListParamsPaymentFrequencyIntervalDay}),
		ProductID:                dodopayments.F("product_id"),
		Q:                        dodopayments.F("q"),
		RecurringPreTaxAmountGte: dodopayments.F(int64(0)),
		RecurringPreTaxAmountLte: dodopayments.F(int64(0)),
		SortBy:                   dodopayments.F(dodopayments.SubscriptionListParamsSortByCreatedAt),
		SortOrder:                dodopayments.F(dodopayments.SubscriptionListParamsSortOrderAsc),
		Status:                   dodopayments.F(dodopayments.SubscriptionListParamsStatusPending),
		Statuses:                 dodopayments.F([]dodopayments.SubscriptionStatus{dodopayments.SubscriptionStatusPending}),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSubscriptionCancelChangePlan(t *testing.T) {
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
	err := client.Subscriptions.CancelChangePlan(context.TODO(), "sub_Iuaq622bbmmfOGrVTqdXv")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSubscriptionChangePlanWithOptionalParams(t *testing.T) {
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
	_, err := client.Subscriptions.ChangePlan(
		context.TODO(),
		"sub_Iuaq622bbmmfOGrVTqdXv",
		dodopayments.SubscriptionChangePlanParams{
			UpdateSubscriptionPlanReq: dodopayments.UpdateSubscriptionPlanReqParam{
				ProductID:                     dodopayments.F("product_id"),
				ProrationBillingMode:          dodopayments.F(dodopayments.UpdateSubscriptionPlanReqProrationBillingModeProratedImmediately),
				Quantity:                      dodopayments.F(int64(0)),
				AdaptiveCurrencyFeesInclusive: dodopayments.F(true),
				Addons: dodopayments.F([]dodopayments.AttachAddonParam{{
					AddonID:  dodopayments.F("addon_id"),
					Quantity: dodopayments.F(int64(0)),
				}}),
				CancelOlderPaymentLink:    dodopayments.F(true),
				CancelScheduledChangePlan: dodopayments.F(true),
				CollectViaPaymentLink:     dodopayments.F(true),
				Credit:                    dodopayments.F(dodopayments.UpdateSubscriptionPlanReqCreditCustomerBalance),
				DiscountCode:              dodopayments.F("discount_code"),
				DiscountCodes:             dodopayments.F([]string{"string"}),
				EffectiveAt:               dodopayments.F(dodopayments.UpdateSubscriptionPlanReqEffectiveAtImmediately),
				Invoice: dodopayments.F(dodopayments.UpdateSubscriptionPlanReqInvoiceParam{
					CollectionMethod: dodopayments.F(dodopayments.CollectionMethodAutoCharge),
					Finalize:         dodopayments.F(true),
					PaymentTerms: dodopayments.F[dodopayments.UpdateSubscriptionPlanReqInvoicePaymentTermsUnionParam](dodopayments.UpdateSubscriptionPlanReqInvoicePaymentTermsDueOnReceiptParam{
						Type: dodopayments.F(dodopayments.UpdateSubscriptionPlanReqInvoicePaymentTermsDueOnReceiptTypeDueOnReceipt),
					}),
				}),
				Metadata: dodopayments.F(dodopayments.MetadataParam{
					"foo": shared.UnionString("string"),
				}),
				OnPaymentFailure: dodopayments.F(dodopayments.UpdateSubscriptionPlanReqOnPaymentFailurePreventChange),
				ReturnURL:        dodopayments.F("return_url"),
			},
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

func TestSubscriptionChargeWithOptionalParams(t *testing.T) {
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
	_, err := client.Subscriptions.Charge(
		context.TODO(),
		"sub_Iuaq622bbmmfOGrVTqdXv",
		dodopayments.SubscriptionChargeParams{
			ProductPrice:                  dodopayments.F(int64(0)),
			AdaptiveCurrencyFeesInclusive: dodopayments.F(true),
			CustomerBalanceConfig: dodopayments.F(dodopayments.SubscriptionChargeParamsCustomerBalanceConfig{
				AllowCustomerCreditsPurchase: dodopayments.F(true),
				AllowCustomerCreditsUsage:    dodopayments.F(true),
			}),
			Metadata: dodopayments.F(dodopayments.MetadataParam{
				"foo": shared.UnionString("string"),
			}),
			ProductCurrency:    dodopayments.F(dodopayments.CurrencyAed),
			ProductDescription: dodopayments.F("product_description"),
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

func TestSubscriptionPreviewChangePlanWithOptionalParams(t *testing.T) {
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
	_, err := client.Subscriptions.PreviewChangePlan(
		context.TODO(),
		"sub_Iuaq622bbmmfOGrVTqdXv",
		dodopayments.SubscriptionPreviewChangePlanParams{
			UpdateSubscriptionPlanReq: dodopayments.UpdateSubscriptionPlanReqParam{
				ProductID:                     dodopayments.F("product_id"),
				ProrationBillingMode:          dodopayments.F(dodopayments.UpdateSubscriptionPlanReqProrationBillingModeProratedImmediately),
				Quantity:                      dodopayments.F(int64(0)),
				AdaptiveCurrencyFeesInclusive: dodopayments.F(true),
				Addons: dodopayments.F([]dodopayments.AttachAddonParam{{
					AddonID:  dodopayments.F("addon_id"),
					Quantity: dodopayments.F(int64(0)),
				}}),
				CancelOlderPaymentLink:    dodopayments.F(true),
				CancelScheduledChangePlan: dodopayments.F(true),
				CollectViaPaymentLink:     dodopayments.F(true),
				Credit:                    dodopayments.F(dodopayments.UpdateSubscriptionPlanReqCreditCustomerBalance),
				DiscountCode:              dodopayments.F("discount_code"),
				DiscountCodes:             dodopayments.F([]string{"string"}),
				EffectiveAt:               dodopayments.F(dodopayments.UpdateSubscriptionPlanReqEffectiveAtImmediately),
				Invoice: dodopayments.F(dodopayments.UpdateSubscriptionPlanReqInvoiceParam{
					CollectionMethod: dodopayments.F(dodopayments.CollectionMethodAutoCharge),
					Finalize:         dodopayments.F(true),
					PaymentTerms: dodopayments.F[dodopayments.UpdateSubscriptionPlanReqInvoicePaymentTermsUnionParam](dodopayments.UpdateSubscriptionPlanReqInvoicePaymentTermsDueOnReceiptParam{
						Type: dodopayments.F(dodopayments.UpdateSubscriptionPlanReqInvoicePaymentTermsDueOnReceiptTypeDueOnReceipt),
					}),
				}),
				Metadata: dodopayments.F(dodopayments.MetadataParam{
					"foo": shared.UnionString("string"),
				}),
				OnPaymentFailure: dodopayments.F(dodopayments.UpdateSubscriptionPlanReqOnPaymentFailurePreventChange),
				ReturnURL:        dodopayments.F("return_url"),
			},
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

func TestSubscriptionGetCreditUsage(t *testing.T) {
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
	_, err := client.Subscriptions.GetCreditUsage(context.TODO(), "sub_Iuaq622bbmmfOGrVTqdXv")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSubscriptionGetUpcomingInvoice(t *testing.T) {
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
	_, err := client.Subscriptions.GetUpcomingInvoice(context.TODO(), "subscription_id")
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSubscriptionGetUsageHistoryWithOptionalParams(t *testing.T) {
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
	_, err := client.Subscriptions.GetUsageHistory(
		context.TODO(),
		"sub_Iuaq622bbmmfOGrVTqdXv",
		dodopayments.SubscriptionGetUsageHistoryParams{
			EndDate:    dodopayments.F(time.Now()),
			MeterID:    dodopayments.F("meter_id"),
			PageNumber: dodopayments.F(int64(0)),
			PageSize:   dodopayments.F(int64(0)),
			StartDate:  dodopayments.F(time.Now()),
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

func TestSubscriptionStartTrialWithOptionalParams(t *testing.T) {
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
	_, err := client.Subscriptions.StartTrial(context.TODO(), dodopayments.SubscriptionStartTrialParams{
		CollectionMethod: dodopayments.F(dodopayments.CollectionMethodAutoCharge),
		Currency:         dodopayments.F(dodopayments.CurrencyAed),
		CustomerID:       dodopayments.F("customer_id"),
		ProductID:        dodopayments.F("product_id"),
		BillingAddress: dodopayments.F(dodopayments.SubscriptionStartTrialParamsBillingAddress{
			Country: dodopayments.F(dodopayments.CountryCodeAf),
			City:    dodopayments.F("city"),
			State:   dodopayments.F("state"),
			Street:  dodopayments.F("street"),
			Zipcode: dodopayments.F("zipcode"),
		}),
		PaymentMethodID: dodopayments.F("payment_method_id"),
		PaymentTerms: dodopayments.F[dodopayments.SubscriptionStartTrialParamsPaymentTermsUnion](dodopayments.SubscriptionStartTrialParamsPaymentTermsDueOnReceipt{
			Type: dodopayments.F(dodopayments.SubscriptionStartTrialParamsPaymentTermsDueOnReceiptTypeDueOnReceipt),
		}),
		Quantity:        dodopayments.F(int64(0)),
		ReviewRequired:  dodopayments.F(true),
		TaxID:           dodopayments.F("tax_id"),
		TrialPeriodDays: dodopayments.F(int64(0)),
		IdempotencyKey:  dodopayments.F("Idempotency-Key"),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSubscriptionUpdatePaymentMethodWithOptionalParams(t *testing.T) {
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
	_, err := client.Subscriptions.UpdatePaymentMethod(
		context.TODO(),
		"sub_Iuaq622bbmmfOGrVTqdXv",
		dodopayments.SubscriptionUpdatePaymentMethodParams{
			PaymentMethod: dodopayments.SubscriptionUpdatePaymentMethodParamsPaymentMethodNew{
				Type:                      dodopayments.F(dodopayments.SubscriptionUpdatePaymentMethodParamsPaymentMethodNewTypeNew),
				AllowedPaymentMethodTypes: dodopayments.F([]dodopayments.PaymentMethodTypes{dodopayments.PaymentMethodTypesACH}),
				ReturnURL:                 dodopayments.F("return_url"),
			},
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
