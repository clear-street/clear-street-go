// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package clearstreet

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/clear-street/clear-street-go/internal/apijson"
	"github.com/clear-street/clear-street-go/internal/apiquery"
	shimjson "github.com/clear-street/clear-street-go/internal/encoding/json"
	"github.com/clear-street/clear-street-go/internal/requestconfig"
	"github.com/clear-street/clear-street-go/option"
	"github.com/clear-street/clear-street-go/packages/param"
	"github.com/clear-street/clear-street-go/packages/respjson"
	"github.com/clear-street/clear-street-go/shared"
)

// Manage trading accounts, balances, and portfolio history.
//
// V1AccountService contains methods and other services that help with interacting
// with the clear-street API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewV1AccountService] method instead.
type V1AccountService struct {
	options []option.RequestOption
}

// NewV1AccountService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewV1AccountService(opts ...option.RequestOption) (r V1AccountService) {
	r = V1AccountService{}
	r.options = opts
	return
}

// Fetch account balance information
func (r *V1AccountService) GetAccountBalances(ctx context.Context, accountID int64, query V1AccountGetAccountBalancesParams, opts ...option.RequestOption) (res *V1AccountGetAccountBalancesResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := fmt.Sprintf("v1/accounts/%v/balances", accountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Fetch account details by ID, including the mailing address, date of birth, phone
// number, and country of tax residency of the account-holder entity when on file.
func (r *V1AccountService) GetAccountByID(ctx context.Context, accountID int64, opts ...option.RequestOption) (res *V1AccountGetAccountByIDResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := fmt.Sprintf("v1/accounts/%v", accountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List accounts the authenticated user has permission to access.
//
// Results can be narrowed with the optional `account_id` and `account_name`
// filters. `account_id` is a lexicographic prefix match on the decimal account id
// (e.g. `100` matches `100345` and `100567`); `account_name` is a case-insensitive
// substring match on the account's full name. When both are supplied an account
// must match both. When neither is supplied every accessible account is returned.
func (r *V1AccountService) GetAccounts(ctx context.Context, query V1AccountGetAccountsParams, opts ...option.RequestOption) (res *V1AccountGetAccountsResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "v1/accounts"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Results are paginated.
func (r *V1AccountService) GetNonTradeActivities(ctx context.Context, accountID int64, query V1AccountGetNonTradeActivitiesParams, opts ...option.RequestOption) (res *V1AccountGetNonTradeActivitiesResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := fmt.Sprintf("v1/accounts/%v/non-trade-activities", accountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Retrieves daily portfolio history for the specified account.
func (r *V1AccountService) GetPortfolioHistory(ctx context.Context, accountID int64, query V1AccountGetPortfolioHistoryParams, opts ...option.RequestOption) (res *V1AccountGetPortfolioHistoryResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := fmt.Sprintf("v1/accounts/%v/portfolio-history", accountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Update account risk settings
func (r *V1AccountService) PatchAccountByID(ctx context.Context, accountID int64, body V1AccountPatchAccountByIDParams, opts ...option.RequestOption) (res *V1AccountPatchAccountByIDResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := fmt.Sprintf("v1/accounts/%v", accountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Represents a trading account
type Account struct {
	// The unique identifier for the account
	ID int64 `json:"id" api:"required"`
	// The account holder entity identifier
	AccountHolderEntityID int64 `json:"account_holder_entity_id" api:"required"`
	// Whether the account holder is a natural person or a legal entity.
	//
	// Any of "NATURAL_PERSON", "LEGAL_ENTITY", "OTHER".
	AccountHolderEntityKind AccountHolderEntityKind `json:"account_holder_entity_kind" api:"required"`
	// The full legal name of the account
	FullName string `json:"full_name" api:"required"`
	// The date the account was opened
	OpenDate time.Time `json:"open_date" api:"required" format:"date"`
	// The options level of the account
	OptionsLevel int64 `json:"options_level" api:"required"`
	// The short name of the account
	ShortName string `json:"short_name" api:"required"`
	// The current status of the account
	//
	// Any of "ACTIVE", "INACTIVE", "CLOSED".
	Status AccountStatus `json:"status" api:"required"`
	// The sub-type of account
	//
	// Any of "CASH", "MARGIN", "OTHER".
	Subtype AccountSubtype `json:"subtype" api:"required"`
	// The type of account
	//
	// Any of "CUSTOMER", "OTHER".
	Type AccountType `json:"type" api:"required"`
	// The date the account was closed, if applicable When a null/undefined value is
	// observed, it indicates it does not apply.
	CloseDate time.Time `json:"close_date" api:"nullable" format:"date"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		AccountHolderEntityID   respjson.Field
		AccountHolderEntityKind respjson.Field
		FullName                respjson.Field
		OpenDate                respjson.Field
		OptionsLevel            respjson.Field
		ShortName               respjson.Field
		Status                  respjson.Field
		Subtype                 respjson.Field
		Type                    respjson.Field
		CloseDate               respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Account) RawJSON() string { return r.JSON.raw }
func (r *Account) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Represents the balance details for a trading account
type AccountBalances struct {
	// The unique identifier for the account
	AccountID int64 `json:"account_id" api:"required"`
	// The total buying power available in the account: base buying power plus the open
	// order adjustment, where base buying power is maintenance margin excess times the
	// multiplier for intraday and overnight margin excess times the multiplier for
	// overnight.
	BuyingPower string `json:"buying_power" api:"required"`
	// Currency identifier for all monetary values.
	Currency string `json:"currency" api:"required"`
	// The session whose values the engine is applying to these balances.
	// `buying_power`, `multiplier`, and `margin_details.usage` reflect this session. A
	// closed market reports `overnight`.
	//
	// Any of "intraday", "overnight".
	CurrentSession MarginSession `json:"current_session" api:"required"`
	// Difference between current equity and start-of-day equity.
	DailyChange string `json:"daily_change" api:"required"`
	// Total profit or loss since start of day.
	DailyPnl string `json:"daily_pnl" api:"required"`
	// Realized profit or loss since start of day.
	DailyRealizedPnl string `json:"daily_realized_pnl" api:"required"`
	// Total unrealized profit or loss across all positions relative to prior close.
	DailyUnrealizedPnl string `json:"daily_unrealized_pnl" api:"required"`
	// The total equity in the account: cash plus long market value plus short market
	// value, where short market value is negative.
	Equity string `json:"equity" api:"required"`
	// The total market value of all long positions.
	LongMarketValue string `json:"long_market_value" api:"required"`
	// The applicable margin model for the account
	//
	// Any of "OTHER", "NONE", "PORTFOLIO_MARGIN", "RISK_BASED_HAIRCUT_BROKER_DEALER",
	// "REG_T", "RISK_BASED_HAIRCUT_MARKET_MAKER", "CIRO", "FUTURES_NLV",
	// "FUTURES_TOT_EQ".
	MarginType MarginType `json:"margin_type" api:"required"`
	// Buying power correction from open orders, computed as projected buying power
	// minus actual buying power. A negative value means open orders are consuming
	// buying power.
	OpenOrderAdjustment string `json:"open_order_adjustment" api:"required"`
	// The amount of cash that is settled and available for withdrawal or trading.
	SettledCash string `json:"settled_cash" api:"required"`
	// Start-of-day snapshot balances.
	Sod AccountBalancesSod `json:"sod" api:"required"`
	// Trade-date effective cash.
	TradeCash string `json:"trade_cash" api:"required"`
	// Total unrealized profit or loss across all open positions.
	UnrealizedPnl string `json:"unrealized_pnl" api:"required"`
	// Trade-date unsettled cash credits.
	UnsettledCredits string `json:"unsettled_credits" api:"required"`
	// Trade-date unsettled cash debits.
	UnsettledDebits string `json:"unsettled_debits" api:"required"`
	// The amount of cash currently available to withdraw.
	WithdrawableCash string `json:"withdrawable_cash" api:"required"`
	// Margin-account-only details. When a null/undefined value is observed, it
	// indicates it does not apply.
	MarginDetails MarginDetails `json:"margin_details" api:"nullable"`
	// Margin multiplier: 4 during intraday sessions (pre-market, regular, and
	// after-hours) and 2 during the overnight session. When a null/undefined value is
	// observed, it indicates it does not apply.
	Multiplier string `json:"multiplier" api:"nullable"`
	// Prediction-market buying power in the same currency as the account balances.
	PredictionMarket PredictionMarketBalances `json:"prediction_market"`
	// The total market value of all short positions. When null/undefined, the value
	// should be assumed to be zero. The field is omitted to simplify the response.
	ShortMarketValue string `json:"short_market_value" api:"nullable"`
	// The intraday special memorandum account (SMA) of the account holder. Omitted
	// when no SMA is available for the current trade date, or when the account holder
	// has more than one open account. When a null/undefined value is observed, it
	// indicates that there is no available data.
	Sma AccountBalancesSma `json:"sma" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AccountID           respjson.Field
		BuyingPower         respjson.Field
		Currency            respjson.Field
		CurrentSession      respjson.Field
		DailyChange         respjson.Field
		DailyPnl            respjson.Field
		DailyRealizedPnl    respjson.Field
		DailyUnrealizedPnl  respjson.Field
		Equity              respjson.Field
		LongMarketValue     respjson.Field
		MarginType          respjson.Field
		OpenOrderAdjustment respjson.Field
		SettledCash         respjson.Field
		Sod                 respjson.Field
		TradeCash           respjson.Field
		UnrealizedPnl       respjson.Field
		UnsettledCredits    respjson.Field
		UnsettledDebits     respjson.Field
		WithdrawableCash    respjson.Field
		MarginDetails       respjson.Field
		Multiplier          respjson.Field
		PredictionMarket    respjson.Field
		ShortMarketValue    respjson.Field
		Sma                 respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountBalances) RawJSON() string { return r.JSON.raw }
func (r *AccountBalances) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The intraday special memorandum account (SMA) of an account holder.
//
// The SMA belongs to the account holder, not to one account. The API returns it
// only when the account holder has a single open account.
type AccountBalancesSma struct {
	// The time the SMA was calculated as of (UTC). During a trade date the API returns
	// the last published value, so use this time to judge how current the value is.
	Asof time.Time `json:"asof" api:"required" format:"date-time"`
	// The SMA amount in the account currency. The value can be negative.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Asof        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountBalancesSma) RawJSON() string { return r.JSON.raw }
func (r *AccountBalancesSma) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountBalancesSod struct {
	// Start-of-day buying power.
	BuyingPower string `json:"buying_power" api:"required"`
	// Start-of-day equity.
	Equity string `json:"equity" api:"required"`
	// Start-of-day long market value.
	LongMarketValue string `json:"long_market_value" api:"required"`
	// Start-of-day short market value.
	ShortMarketValue string `json:"short_market_value" api:"required"`
	// Timestamp for the start-of-day values. When a null/undefined value is observed,
	// it indicates that there is no available data.
	Asof time.Time `json:"asof" api:"nullable" format:"date"`
	// Start-of-day maintenance margin excess: the difference between equity and the
	// maintenance margin requirement. When a null/undefined value is observed, it
	// indicates it does not apply.
	MaintenanceMarginExcess string `json:"maintenance_margin_excess" api:"nullable"`
	// Start-of-day maintenance margin requirement: the amount of equity required to
	// maintain current positions. When a null/undefined value is observed, it
	// indicates it does not apply.
	MaintenanceMarginRequirement string `json:"maintenance_margin_requirement" api:"nullable"`
	// Start-of-day trade cash. When a null/undefined value is observed, it indicates
	// it does not apply.
	TradeCash string `json:"trade_cash" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BuyingPower                  respjson.Field
		Equity                       respjson.Field
		LongMarketValue              respjson.Field
		ShortMarketValue             respjson.Field
		Asof                         respjson.Field
		MaintenanceMarginExcess      respjson.Field
		MaintenanceMarginRequirement respjson.Field
		TradeCash                    respjson.Field
		ExtraFields                  map[string]respjson.Field
		raw                          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountBalancesSod) RawJSON() string { return r.JSON.raw }
func (r *AccountBalancesSod) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether an account holder is a natural person or a legal entity.
type AccountHolderEntityKind string

const (
	AccountHolderEntityKindNaturalPerson AccountHolderEntityKind = "NATURAL_PERSON"
	AccountHolderEntityKindLegalEntity   AccountHolderEntityKind = "LEGAL_ENTITY"
	AccountHolderEntityKindOther         AccountHolderEntityKind = "OTHER"
)

type AccountList []Account

type AccountSettings struct {
	// Risk settings for the account When a null/undefined value is observed, it
	// indicates that there is no available data.
	Risk RiskSettings `json:"risk" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Risk        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountSettings) RawJSON() string { return r.JSON.raw }
func (r *AccountSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Account status
type AccountStatus string

const (
	AccountStatusActive   AccountStatus = "ACTIVE"
	AccountStatusInactive AccountStatus = "INACTIVE"
	AccountStatusClosed   AccountStatus = "CLOSED"
)

// Account subtype classification providing more granular categorization
type AccountSubtype string

const (
	AccountSubtypeCash   AccountSubtype = "CASH"
	AccountSubtypeMargin AccountSubtype = "MARGIN"
	AccountSubtypeOther  AccountSubtype = "OTHER"
)

// Account type classification
type AccountType string

const (
	AccountTypeCustomer AccountType = "CUSTOMER"
	AccountTypeOther    AccountType = "OTHER"
)

// Represents a trading account
type AccountWithPersonalDetails struct {
	// The unique identifier for the account
	ID int64 `json:"id" api:"required"`
	// The account holder entity identifier
	AccountHolderEntityID int64 `json:"account_holder_entity_id" api:"required"`
	// Whether the account holder is a natural person or a legal entity.
	//
	// Any of "NATURAL_PERSON", "LEGAL_ENTITY", "OTHER".
	AccountHolderEntityKind AccountHolderEntityKind `json:"account_holder_entity_kind" api:"required"`
	// The full legal name of the account
	FullName string `json:"full_name" api:"required"`
	// The date the account was opened
	OpenDate time.Time `json:"open_date" api:"required" format:"date"`
	// The options level of the account
	OptionsLevel int64 `json:"options_level" api:"required"`
	// The short name of the account
	ShortName string `json:"short_name" api:"required"`
	// The current status of the account
	//
	// Any of "ACTIVE", "INACTIVE", "CLOSED".
	Status AccountStatus `json:"status" api:"required"`
	// The sub-type of account
	//
	// Any of "CASH", "MARGIN", "OTHER".
	Subtype AccountSubtype `json:"subtype" api:"required"`
	// The type of account
	//
	// Any of "CUSTOMER", "OTHER".
	Type AccountType `json:"type" api:"required"`
	// The date the account was closed, if applicable When a null/undefined value is
	// observed, it indicates it does not apply.
	CloseDate time.Time `json:"close_date" api:"nullable" format:"date"`
	// The country of tax residency of the account-holder entity. `null` when not on
	// file or entity reference data is unavailable. When a null/undefined value is
	// observed, it indicates that there is no available data.
	CountryOfTaxResidency string `json:"country_of_tax_residency" api:"nullable"`
	// The date of birth of the account holder's primary contact. `null` when not on
	// file or entity reference data is unavailable. When a null/undefined value is
	// observed, it indicates that there is no available data.
	DateOfBirth time.Time `json:"date_of_birth" api:"nullable" format:"date"`
	// The mailing address of the account-holder entity. `null` when no mailing address
	// is on file or entity reference data is unavailable. When a null/undefined value
	// is observed, it indicates that there is no available data.
	MailingAddress Address `json:"mailing_address" api:"nullable"`
	// The phone number of the account holder's primary contact. `null` when not on
	// file or entity reference data is unavailable. When a null/undefined value is
	// observed, it indicates that there is no available data.
	PhoneNumber string `json:"phone_number" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		AccountHolderEntityID   respjson.Field
		AccountHolderEntityKind respjson.Field
		FullName                respjson.Field
		OpenDate                respjson.Field
		OptionsLevel            respjson.Field
		ShortName               respjson.Field
		Status                  respjson.Field
		Subtype                 respjson.Field
		Type                    respjson.Field
		CloseDate               respjson.Field
		CountryOfTaxResidency   respjson.Field
		DateOfBirth             respjson.Field
		MailingAddress          respjson.Field
		PhoneNumber             respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountWithPersonalDetails) RawJSON() string { return r.JSON.raw }
func (r *AccountWithPersonalDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The states exposed by this endpoint.
type ActivityState string

const (
	ActivityStateSettled   ActivityState = "SETTLED"
	ActivityStateCancelled ActivityState = "CANCELLED"
)

// Type of an activity.
type ActivityType string

const (
	ActivityTypeMoneyMovement   ActivityType = "MONEY_MOVEMENT"
	ActivityTypeInterest        ActivityType = "INTEREST"
	ActivityTypeFee             ActivityType = "FEE"
	ActivityTypeDividend        ActivityType = "DIVIDEND"
	ActivityTypeOptionEvent     ActivityType = "OPTION_EVENT"
	ActivityTypeTransfer        ActivityType = "TRANSFER"
	ActivityTypeCorporateAction ActivityType = "CORPORATE_ACTION"
	ActivityTypeTaxWithholding  ActivityType = "TAX_WITHHOLDING"
	ActivityTypeAdjustment      ActivityType = "ADJUSTMENT"
	ActivityTypeRewards         ActivityType = "REWARDS"
	ActivityTypeOther           ActivityType = "OTHER"
)

// A postal address.
type Address struct {
	// City
	City string `json:"city" api:"required"`
	// Country
	Country string `json:"country" api:"required"`
	// First street address line
	Line1 string `json:"line1" api:"required"`
	// Postal code
	PostalCode string `json:"postal_code" api:"required"`
	// Second street address line When a null/undefined value is observed, it indicates
	// it does not apply.
	Line2 string `json:"line2" api:"nullable"`
	// State or province When a null/undefined value is observed, it indicates it does
	// not apply.
	State string `json:"state" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City        respjson.Field
		Country     respjson.Field
		Line1       respjson.Field
		PostalCode  respjson.Field
		Line2       respjson.Field
		State       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Address) RawJSON() string { return r.JSON.raw }
func (r *Address) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarginDetails struct {
	// The difference between equity and the initial margin requirement.
	InitialMarginExcess string `json:"initial_margin_excess" api:"required"`
	// The amount of equity required to open new positions.
	InitialMarginRequirement string `json:"initial_margin_requirement" api:"required"`
	// Intraday session margin calculation details.
	IntradayDetails MarginSessionDetails `json:"intraday_details" api:"required"`
	// The difference between equity and the maintenance margin requirement.
	MaintenanceMarginExcess string `json:"maintenance_margin_excess" api:"required"`
	// The amount of equity required to maintain current positions.
	MaintenanceMarginRequirement string `json:"maintenance_margin_requirement" api:"required"`
	// Overnight session margin calculation details.
	OvernightDetails MarginSessionDetails `json:"overnight_details" api:"required"`
	// The difference between equity and the overnight margin requirement.
	OvernightMarginExcess string `json:"overnight_margin_excess" api:"required"`
	// The amount of equity required to hold current positions overnight.
	OvernightMarginRequirement string `json:"overnight_margin_requirement" api:"required"`
	// Optional top margin contributors, returned only when explicitly requested.
	TopContributors []MarginTopContributor `json:"top_contributors"`
	// Current usage totals. When a null/undefined value is observed, it indicates that
	// there is no available data.
	Usage MarginDetailsUsage `json:"usage" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InitialMarginExcess          respjson.Field
		InitialMarginRequirement     respjson.Field
		IntradayDetails              respjson.Field
		MaintenanceMarginExcess      respjson.Field
		MaintenanceMarginRequirement respjson.Field
		OvernightDetails             respjson.Field
		OvernightMarginExcess        respjson.Field
		OvernightMarginRequirement   respjson.Field
		TopContributors              respjson.Field
		Usage                        respjson.Field
		ExtraFields                  map[string]respjson.Field
		raw                          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarginDetails) RawJSON() string { return r.JSON.raw }
func (r *MarginDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarginDetailsUsage struct {
	// The total margin available in the current model.
	Total string `json:"total" api:"required"`
	// The amount of margin that is currently being utilized.
	Used string `json:"used" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Total       respjson.Field
		Used        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarginDetailsUsage) RawJSON() string { return r.JSON.raw }
func (r *MarginDetailsUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The leverage of a Reg T margin account.
type MarginMultiplier string

const (
	MarginMultiplier1 MarginMultiplier = "1"
	MarginMultiplier4 MarginMultiplier = "4"
)

// The margin session applied to an account's balances.
type MarginSession string

const (
	MarginSessionIntraday  MarginSession = "intraday"
	MarginSessionOvernight MarginSession = "overnight"
)

type MarginSessionDetails struct {
	// Maximum buying power available in the account during the session: base buying
	// power plus the open order adjustment, where base buying power is maintenance
	// margin excess times the multiplier for intraday and overnight margin excess
	// times the multiplier for overnight.
	BuyingPower string `json:"buying_power" api:"required"`
	// Margin multiplier for the session: 4 during intraday sessions (pre-market,
	// regular, and after-hours) and 2 during the overnight session.
	Multiplier string `json:"multiplier" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BuyingPower respjson.Field
		Multiplier  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarginSessionDetails) RawJSON() string { return r.JSON.raw }
func (r *MarginSessionDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarginTopContributor struct {
	// Initial margin requirement attributable to this underlying.
	InitialMarginRequirement string `json:"initial_margin_requirement" api:"required"`
	// Maintenance margin requirement attributable to this underlying.
	MaintenanceMarginRequirement string `json:"maintenance_margin_requirement" api:"required"`
	// Net market value attributable to this underlying.
	MarketValue string `json:"market_value" api:"required"`
	// Overnight margin requirement attributable to this underlying.
	OvernightMarginRequirement string `json:"overnight_margin_requirement" api:"required"`
	// UUID of the underlying security contributing to margin requirement.
	UnderlyingInstrumentID string `json:"underlying_instrument_id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InitialMarginRequirement     respjson.Field
		MaintenanceMarginRequirement respjson.Field
		MarketValue                  respjson.Field
		OvernightMarginRequirement   respjson.Field
		UnderlyingInstrumentID       respjson.Field
		ExtraFields                  map[string]respjson.Field
		raw                          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarginTopContributor) RawJSON() string { return r.JSON.raw }
func (r *MarginTopContributor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An account's margin type
type MarginType string

const (
	MarginTypeOther                        MarginType = "OTHER"
	MarginTypeNone                         MarginType = "NONE"
	MarginTypePortfolioMargin              MarginType = "PORTFOLIO_MARGIN"
	MarginTypeRiskBasedHaircutBrokerDealer MarginType = "RISK_BASED_HAIRCUT_BROKER_DEALER"
	MarginTypeRegT                         MarginType = "REG_T"
	MarginTypeRiskBasedHaircutMarketMaker  MarginType = "RISK_BASED_HAIRCUT_MARKET_MAKER"
	MarginTypeCiro                         MarginType = "CIRO"
	MarginTypeFuturesNlv                   MarginType = "FUTURES_NLV"
	MarginTypeFuturesTotEq                 MarginType = "FUTURES_TOT_EQ"
)

type NonTradeActivity struct {
	// ID for the activity, in UUID-v7 format.
	ID string `json:"id" api:"required" format:"uuid"`
	// Account ID
	AccountID string `json:"account_id" api:"required"`
	// Subtype within its `activity_type`.
	ActivitySubtype string `json:"activity_subtype" api:"required"`
	// Categorization for the activity.
	//
	// Any of "MONEY_MOVEMENT", "INTEREST", "FEE", "DIVIDEND", "OPTION_EVENT",
	// "TRANSFER", "CORPORATE_ACTION", "TAX_WITHHOLDING", "ADJUSTMENT", "REWARDS",
	// "OTHER".
	ActivityType ActivityType `json:"activity_type" api:"required"`
	// Cash amount change.
	Amount string `json:"amount" api:"required"`
	// The creation time at UTC, when this activity became part of the ledger
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Currency of the cash amount. Always USD for now.
	Currency string `json:"currency" api:"required"`
	// Effective date for the activity
	EffectiveDate time.Time `json:"effective_date" api:"required" format:"date"`
	// Memo
	Memo string `json:"memo" api:"required"`
	// Quantity change in the instrument.
	Qty string `json:"qty" api:"required"`
	// State for this activity.
	//
	// Any of "SETTLED", "CANCELLED".
	State ActivityState `json:"state" api:"required"`
	// Reference ID for the record that is being cancelled. Present only on records
	// where the activity state is 'cancelled'. The contents of this fields points at
	// the reference_id of the original record that is being cancelled by this record.
	CancelledReferenceID string `json:"cancelled_reference_id" api:"nullable"`
	// Instrument identifier. Omitted when the activity has no single resolvable
	// instrument.
	InstrumentID string `json:"instrument_id" api:"nullable" format:"uuid"`
	// The security type. Omitted when the activity has no single resolvable
	// instrument.
	//
	// Any of "COMMON_STOCK", "INDEX", "OPTION", "CASH", "EVENT_CONTRACT".
	InstrumentType SecurityType `json:"instrument_type" api:"nullable"`
	// Reference ID for the activity, in ULID format. Present only on records where
	// activity state is 'settled'. When a activity is cancelled, the cancelation
	// record is pointing at this reference_id.
	ReferenceID string `json:"reference_id" api:"nullable"`
	// Symbol of the instrument. Omitted when the activity has no single resolvable
	// instrument.
	Symbol string `json:"symbol" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                   respjson.Field
		AccountID            respjson.Field
		ActivitySubtype      respjson.Field
		ActivityType         respjson.Field
		Amount               respjson.Field
		CreatedAt            respjson.Field
		Currency             respjson.Field
		EffectiveDate        respjson.Field
		Memo                 respjson.Field
		Qty                  respjson.Field
		State                respjson.Field
		CancelledReferenceID respjson.Field
		InstrumentID         respjson.Field
		InstrumentType       respjson.Field
		ReferenceID          respjson.Field
		Symbol               respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NonTradeActivity) RawJSON() string { return r.JSON.raw }
func (r *NonTradeActivity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NonTradeActivityList []NonTradeActivity

type PortfolioHistoryResponse struct {
	Segments []PortfolioHistorySegment `json:"segments" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Segments    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PortfolioHistoryResponse) RawJSON() string { return r.JSON.raw }
func (r *PortfolioHistoryResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PortfolioHistorySegment struct {
	// The date for this segment
	Date time.Time `json:"date" api:"required" format:"date"`
	// The equity at the end of the trading day.
	EodEquity string `json:"eod_equity" api:"required"`
	// Sum of the profit and loss realized from position closing trading activity.
	RealizedPnl string `json:"realized_pnl" api:"required"`
	// The equity at the start of the trading day.
	SodEquity string `json:"sod_equity" api:"required"`
	// Sum of the profit and loss from market changes.
	UnrealizedPnl string `json:"unrealized_pnl" api:"required"`
	// Amount bought MTM
	BoughtNotional string `json:"bought_notional" api:"nullable"`
	// Sum of the profit and loss from intraday trading activities for the trading day.
	DayPnl string `json:"day_pnl" api:"nullable"`
	// P&L after netting all realized and unrealized P&L, adjustments, dividends,
	// change in accruals, income and expenses
	NetPnl string `json:"net_pnl" api:"nullable"`
	// P&L attributable to start-of-day (carried) positions from market movement during
	// this trading day.
	PositionPnl string `json:"position_pnl" api:"nullable"`
	// Amount sold MTM
	SoldNotional string `json:"sold_notional" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Date           respjson.Field
		EodEquity      respjson.Field
		RealizedPnl    respjson.Field
		SodEquity      respjson.Field
		UnrealizedPnl  respjson.Field
		BoughtNotional respjson.Field
		DayPnl         respjson.Field
		NetPnl         respjson.Field
		PositionPnl    respjson.Field
		SoldNotional   respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PortfolioHistorySegment) RawJSON() string { return r.JSON.raw }
func (r *PortfolioHistorySegment) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Prediction-market buying power in the same currency as the account balances.
type PredictionMarketBalances struct {
	// Unlevered prediction-market buying power from the shared cash pool, after order
	// and withdrawal holds. This draws on the same funds as Securities buying power;
	// the two values must not be added together.
	BuyingPower string `json:"buying_power" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BuyingPower respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PredictionMarketBalances) RawJSON() string { return r.JSON.raw }
func (r *PredictionMarketBalances) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Risk settings for an account
type RiskSettings struct {
	// When a null/undefined value is observed, it indicates that there is no available
	// data.
	//
	// Any of "1", "4".
	MarginMultiplier MarginMultiplier `json:"margin_multiplier" api:"nullable"`
	// The maximum notional value available to the account. On update, a value must be
	// 0 or greater, `null` clears the limit, and omitting the field leaves the limit
	// unchanged. When a null/undefined value is observed, it indicates that there is
	// no available data.
	MaxNotional string `json:"max_notional" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MarginMultiplier respjson.Field
		MaxNotional      respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RiskSettings) RawJSON() string { return r.JSON.raw }
func (r *RiskSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Changes to an account's risk settings. Omit a field to leave it unchanged.
type RiskSettingsUpdateParam struct {
	// The maximum notional value available to the account: 0 or greater. `null` clears
	// the limit.
	MaxNotional param.Opt[string] `json:"max_notional,omitzero"`
	// The margin multiplier of a Reg T margin account: `"1"` for cash only, `"4"` for
	// full Reg T margin. Only a Reg T margin account may set it. `"4"` replaces a
	// `"1"` the account chose, never a limit Clear Street set, so the response can
	// give `"1"` after a request for `"4"`. It cannot be `null`.
	//
	// Any of "1", "4".
	MarginMultiplier MarginMultiplier `json:"margin_multiplier,omitzero"`
	paramObj
}

func (r RiskSettingsUpdateParam) MarshalJSON() (data []byte, err error) {
	type shadow RiskSettingsUpdateParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RiskSettingsUpdateParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request to update account settings
type UpdateAccountSettingsRequestParam struct {
	// Risk settings for the account
	Risk RiskSettingsUpdateParam `json:"risk,omitzero"`
	paramObj
}

func (r UpdateAccountSettingsRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow UpdateAccountSettingsRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *UpdateAccountSettingsRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1AccountGetAccountBalancesResponse struct {
	// Represents the balance details for a trading account
	Data AccountBalances `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1AccountGetAccountBalancesResponse) RawJSON() string { return r.JSON.raw }
func (r *V1AccountGetAccountBalancesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1AccountGetAccountByIDResponse struct {
	// Represents a trading account
	Data AccountWithPersonalDetails `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1AccountGetAccountByIDResponse) RawJSON() string { return r.JSON.raw }
func (r *V1AccountGetAccountByIDResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1AccountGetAccountsResponse struct {
	Data AccountList `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1AccountGetAccountsResponse) RawJSON() string { return r.JSON.raw }
func (r *V1AccountGetAccountsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1AccountGetNonTradeActivitiesResponse struct {
	Data NonTradeActivityList `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1AccountGetNonTradeActivitiesResponse) RawJSON() string { return r.JSON.raw }
func (r *V1AccountGetNonTradeActivitiesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1AccountGetPortfolioHistoryResponse struct {
	Data PortfolioHistoryResponse `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1AccountGetPortfolioHistoryResponse) RawJSON() string { return r.JSON.raw }
func (r *V1AccountGetPortfolioHistoryResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1AccountPatchAccountByIDResponse struct {
	Data AccountSettings `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1AccountPatchAccountByIDResponse) RawJSON() string { return r.JSON.raw }
func (r *V1AccountPatchAccountByIDResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1AccountGetAccountBalancesParams struct {
	// Limit the number of top margin contributors returned.
	TopMarginContributorsLimit param.Opt[int64] `query:"top_margin_contributors_limit,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [V1AccountGetAccountBalancesParams]'s query parameters as
// `url.Values`.
func (r V1AccountGetAccountBalancesParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type V1AccountGetAccountsParams struct {
	// Filter to accounts whose id starts with this value (lexicographic prefix match
	// on the decimal id, e.g. `100` matches `100345`).
	AccountID param.Opt[string] `query:"account_id,omitzero" json:"-"`
	// Filter to accounts whose full name contains this value (case-insensitive
	// substring match).
	AccountName param.Opt[string] `query:"account_name,omitzero" json:"-"`
	// The number of items to return per page. Only used when page_token is not
	// provided. A value of 0 is rejected; a value above the maximum is treated as the
	// maximum.
	PageSize param.Opt[int64] `query:"page_size,omitzero" json:"-"`
	// Token for retrieving the next or previous page of results. Contains encoded
	// pagination state; when provided, page_size is ignored.
	PageToken param.Opt[string] `query:"page_token,omitzero" format:"byte" json:"-"`
	paramObj
}

// URLQuery serializes [V1AccountGetAccountsParams]'s query parameters as
// `url.Values`.
func (r V1AccountGetAccountsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type V1AccountGetNonTradeActivitiesParams struct {
	// The start date and time for the query range, inclusive (ISO 8601 format)
	From param.Opt[time.Time] `query:"from,omitzero" format:"date-time" json:"-"`
	// The number of items to return per page. Only used when page_token is not
	// provided. A value of 0 is rejected; a value above the maximum is treated as the
	// maximum.
	PageSize param.Opt[int64] `query:"page_size,omitzero" json:"-"`
	// Token for retrieving the next or previous page of results. Contains encoded
	// pagination state; when provided, page_size is ignored.
	PageToken param.Opt[string] `query:"page_token,omitzero" format:"byte" json:"-"`
	// The end date and time for the query range, inclusive (ISO 8601 format)
	To param.Opt[time.Time] `query:"to,omitzero" format:"date-time" json:"-"`
	// Filter by activity type(s). Comma-delimited list. Example:
	// `activity_type=dividend,fee`.
	//
	// Any of "MONEY_MOVEMENT", "INTEREST", "FEE", "DIVIDEND", "OPTION_EVENT",
	// "TRANSFER", "CORPORATE_ACTION", "TAX_WITHHOLDING", "ADJUSTMENT", "REWARDS",
	// "OTHER".
	ActivityType []string `query:"activity_type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [V1AccountGetNonTradeActivitiesParams]'s query parameters as
// `url.Values`.
func (r V1AccountGetNonTradeActivitiesParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type V1AccountGetPortfolioHistoryParams struct {
	// Start date for the portfolio history range, in YYYY-MM-DD format.
	StartDate time.Time `query:"start_date" api:"required" format:"date" json:"-"`
	// Defaults to today in America/New_York when omitted.
	EndDate param.Opt[time.Time] `query:"end_date,omitzero" format:"date" json:"-"`
	paramObj
}

// URLQuery serializes [V1AccountGetPortfolioHistoryParams]'s query parameters as
// `url.Values`.
func (r V1AccountGetPortfolioHistoryParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type V1AccountPatchAccountByIDParams struct {
	// Request to update account settings
	UpdateAccountSettingsRequest UpdateAccountSettingsRequestParam
	paramObj
}

func (r V1AccountPatchAccountByIDParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.UpdateAccountSettingsRequest)
}
func (r *V1AccountPatchAccountByIDParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
