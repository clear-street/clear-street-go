// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package clearstreet_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/clear-street/clear-street-go"
	"github.com/clear-street/clear-street-go/internal/testutil"
	"github.com/clear-street/clear-street-go/option"
)

func TestV1InstrumentGetInstrumentByIDWithOptionalParams(t *testing.T) {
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
	_, err := client.V1.Instruments.GetInstrumentByID(
		context.TODO(),
		"x",
		clearstreet.V1InstrumentGetInstrumentByIDParams{
			IncludeOptionsExpiryDates: clearstreet.Bool(true),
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

func TestV1InstrumentGetInstrumentsWithOptionalParams(t *testing.T) {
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
	_, err := client.V1.Instruments.GetInstruments(context.TODO(), clearstreet.V1InstrumentGetInstrumentsParams{
		EasyToBorrow:        clearstreet.Bool(true),
		InstrumentIDs:       []string{"x"},
		InstrumentType:      clearstreet.V1InstrumentGetInstrumentsParamsInstrumentTypeCommonStock,
		IsLiquidationOnly:   clearstreet.Bool(true),
		IsMarginable:        clearstreet.Bool(true),
		IsPtp:               clearstreet.Bool(true),
		IsShortProhibited:   clearstreet.Bool(true),
		IsThresholdSecurity: clearstreet.Bool(true),
		PageSize:            clearstreet.Int(1),
		PageToken:           clearstreet.String("U3RhaW5sZXNzIHJvY2tz"),
	})
	if err != nil {
		var apierr *clearstreet.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1InstrumentGetOptionContractsWithOptionalParams(t *testing.T) {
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
	_, err := client.V1.Instruments.GetOptionContracts(context.TODO(), clearstreet.V1InstrumentGetOptionContractsParams{
		ContractIDs:            []clearstreet.InstrumentIDOrSymbol{"x"},
		ContractType:           clearstreet.V1InstrumentGetOptionContractsParamsContractTypeCall,
		Expiry:                 clearstreet.Time(time.Now()),
		IsSettleOnOpen:         clearstreet.Bool(true),
		PageSize:               clearstreet.Int(1),
		PageToken:              clearstreet.String("U3RhaW5sZXNzIHJvY2tz"),
		Root:                   clearstreet.String("root"),
		Underlier:              clearstreet.String("underlier"),
		UnderlyingInstrumentID: clearstreet.String("x"),
	})
	if err != nil {
		var apierr *clearstreet.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1InstrumentGetPredictionCategories(t *testing.T) {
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
	_, err := client.V1.Instruments.GetPredictionCategories(context.TODO())
	if err != nil {
		var apierr *clearstreet.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1InstrumentGetPredictionEventsWithOptionalParams(t *testing.T) {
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
	_, err := client.V1.Instruments.GetPredictionEvents(context.TODO(), clearstreet.V1InstrumentGetPredictionEventsParams{
		Categories: []string{"string"},
		CloseAt: clearstreet.V1InstrumentGetPredictionEventsParamsCloseAt{
			Gt:  clearstreet.String("gt"),
			Gte: clearstreet.String("gte"),
			Lt:  clearstreet.String("lt"),
			Lte: clearstreet.String("lte"),
		},
		EventAt: clearstreet.V1InstrumentGetPredictionEventsParamsEventAt{
			Gt:  clearstreet.String("gt"),
			Gte: clearstreet.String("gte"),
			Lt:  clearstreet.String("lt"),
			Lte: clearstreet.String("lte"),
		},
		EventCodes:     []string{"string"},
		Frequencies:    []clearstreet.PredictionSeriesFrequency{clearstreet.PredictionSeriesFrequencyFifteenMin},
		IncludeMarkets: clearstreet.Bool(true),
		IncludeSettled: clearstreet.Bool(true),
		Leagues:        []string{"string"},
		MarketIDs:      []string{"string"},
		MarketTypes:    []string{"string"},
		MinVolume24h:   clearstreet.String("min_volume_24h"),
		OpenAt: clearstreet.V1InstrumentGetPredictionEventsParamsOpenAt{
			Gt:  clearstreet.String("gt"),
			Gte: clearstreet.String("gte"),
			Lt:  clearstreet.String("lt"),
			Lte: clearstreet.String("lte"),
		},
		PageSize:      clearstreet.Int(1),
		PageToken:     clearstreet.String("U3RhaW5sZXNzIHJvY2tz"),
		Search:        clearstreet.String("search"),
		SeriesCodes:   []string{"string"},
		SortBy:        clearstreet.V1InstrumentGetPredictionEventsParamsSortByOpenAt,
		SortDirection: clearstreet.V1InstrumentGetPredictionEventsParamsSortDirectionAsc,
		Statuses:      []string{"ACTIVE"},
		Tags:          []string{"string"},
	})
	if err != nil {
		var apierr *clearstreet.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1InstrumentGetPredictionMarketsWithOptionalParams(t *testing.T) {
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
	_, err := client.V1.Instruments.GetPredictionMarkets(context.TODO(), clearstreet.V1InstrumentGetPredictionMarketsParams{
		EventCode:     clearstreet.String("event_code"),
		MarketIDs:     []string{"string"},
		MinVolume24h:  clearstreet.String("min_volume_24h"),
		PageSize:      clearstreet.Int(1),
		PageToken:     clearstreet.String("U3RhaW5sZXNzIHJvY2tz"),
		SortBy:        clearstreet.V1InstrumentGetPredictionMarketsParamsSortByVolume,
		SortDirection: clearstreet.V1InstrumentGetPredictionMarketsParamsSortDirectionAsc,
		Statuses:      []string{"OPEN"},
	})
	if err != nil {
		var apierr *clearstreet.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1InstrumentGetPredictionSeriesWithOptionalParams(t *testing.T) {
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
	_, err := client.V1.Instruments.GetPredictionSeries(context.TODO(), clearstreet.V1InstrumentGetPredictionSeriesParams{
		Categories: []string{"string"},
		PageSize:   clearstreet.Int(1),
		PageToken:  clearstreet.String("U3RhaW5sZXNzIHJvY2tz"),
	})
	if err != nil {
		var apierr *clearstreet.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1InstrumentSearchInstrumentsWithOptionalParams(t *testing.T) {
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
	_, err := client.V1.Instruments.SearchInstruments(context.TODO(), clearstreet.V1InstrumentSearchInstrumentsParams{
		Q:               "q",
		AssetClass:      clearstreet.String("asset_class"),
		Country:         clearstreet.String("country"),
		Currency:        clearstreet.String("currency"),
		IncludeInactive: clearstreet.Bool(true),
		IncludePtp:      clearstreet.Bool(true),
		PageSize:        clearstreet.Int(1),
		PageToken:       clearstreet.String("U3RhaW5sZXNzIHJvY2tz"),
	})
	if err != nil {
		var apierr *clearstreet.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
