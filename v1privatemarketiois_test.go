// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package clearstreet_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/clear-street/clear-street-go"
	"github.com/clear-street/clear-street-go/internal/testutil"
	"github.com/clear-street/clear-street-go/option"
)

func TestV1PrivateMarketIoisNewIoiWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := clearstreet.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.V1.PrivateMarkets.Iois.NewIoi(context.TODO(), clearstreet.V1PrivateMarketIoisNewIoiParams{
		AccountID: 0,
		CreateIoiRequest: clearstreet.CreateIoiRequestParam{
			NotionalAmount: "100000.00",
			OfferingID:     "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			NdaAcceptance: clearstreet.NdaAcceptanceRequestParam{
				Accepted:           true,
				AgreementID:        "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
				AuthorityConfirmed: true,
			},
		},
	})
	if err != nil {
		var apierr *clearstreet.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1PrivateMarketIoisDeleteIoi(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := clearstreet.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	err := client.V1.PrivateMarkets.Iois.DeleteIoi(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		clearstreet.V1PrivateMarketIoisDeleteIoiParams{
			AccountID: 0,
		},
	)
	if err != nil {
		var apierr *clearstreet.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1PrivateMarketIoisGetIois(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := clearstreet.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.V1.PrivateMarkets.Iois.GetIois(context.TODO(), clearstreet.V1PrivateMarketIoisGetIoisParams{
		AccountID: 0,
	})
	if err != nil {
		var apierr *clearstreet.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1PrivateMarketIoisUpdateIoiWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := clearstreet.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.V1.PrivateMarkets.Iois.UpdateIoi(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		clearstreet.V1PrivateMarketIoisUpdateIoiParams{
			AccountID: 0,
			UpdateIoiRequest: clearstreet.UpdateIoiRequestParam{
				NotionalAmount: "125000.00",
				NdaAcceptance: clearstreet.NdaAcceptanceRequestParam{
					Accepted:           true,
					AgreementID:        "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
					AuthorityConfirmed: true,
				},
			},
		},
	)
	if err != nil {
		var apierr *clearstreet.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
