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

func TestSecurityHistoryListWithOptionalParams(t *testing.T) {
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
	_, err := client.SecurityHistory.List(context.TODO(), dodopayments.SecurityHistoryListParams{
		Action:       dodopayments.F([]string{"string"}),
		ActorType:    dodopayments.F([]dodopayments.SecurityHistoryListParamsActorType{dodopayments.SecurityHistoryListParamsActorTypeMerchantUser}),
		ActorUserID:  dodopayments.F([]string{"string"}),
		Category:     dodopayments.F([]string{"string"}),
		CreatedAtGte: dodopayments.F(time.Now()),
		CreatedAtLte: dodopayments.F(time.Now()),
		CredentialID: dodopayments.F([]string{"string"}),
		Cursor:       dodopayments.F("cursor"),
		DeviceID:     dodopayments.F([]string{"string"}),
		IPAddress:    dodopayments.F("ip_address"),
		Mode:         dodopayments.F(dodopayments.SecurityHistoryListParamsModeLive),
		PageSize:     dodopayments.F(int64(0)),
		Surface:      dodopayments.F([]dodopayments.SecurityHistoryListParamsSurface{dodopayments.SecurityHistoryListParamsSurfaceDashboard}),
	})
	if err != nil {
		var apierr *dodopayments.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
