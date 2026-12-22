// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package clearstreet

import (
	"context"
	"encoding/json"
	"errors"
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

// Place, monitor, and manage trading orders.
//
// V1OrderService contains methods and other services that help with interacting
// with the clear-street API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewV1OrderService] method instead.
type V1OrderService struct {
	options []option.RequestOption
}

// NewV1OrderService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewV1OrderService(opts ...option.RequestOption) (r V1OrderService) {
	r = V1OrderService{}
	r.options = opts
	return
}

// Cancel all orders for an account
func (r *V1OrderService) CancelAllOpenOrders(ctx context.Context, accountID int64, body V1OrderCancelAllOpenOrdersParams, opts ...option.RequestOption) (res *V1OrderCancelAllOpenOrdersResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := fmt.Sprintf("v1/accounts/%v/orders", accountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// Cancel a specific order
func (r *V1OrderService) CancelOpenOrder(ctx context.Context, orderID string, body V1OrderCancelOpenOrderParams, opts ...option.RequestOption) (res *V1OrderCancelOpenOrderResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if orderID == "" {
		err = errors.New("missing required order_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/accounts/%v/orders/%s", body.AccountID, url.PathEscape(orderID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Retrieves filled and partially-filled execution reports for the specified
// trading account, ordered by transaction time (nanosecond precision) descending.
func (r *V1OrderService) GetExecutions(ctx context.Context, accountID int64, query V1OrderGetExecutionsParams, opts ...option.RequestOption) (res *V1OrderGetExecutionsResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := fmt.Sprintf("v1/accounts/%v/executions", accountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Fetch a single order. The `{order_id}` path parameter accepts either the order's
// `id` or its `client_order_id`. A `client_order_id` can only be used while the
// order is open; after that, use the `id` returned in every order response, or
// find the order with the list-orders endpoint's `order_ids` filter, which accepts
// both identifiers at any time.
func (r *V1OrderService) GetOrderByID(ctx context.Context, orderID string, query V1OrderGetOrderByIDParams, opts ...option.RequestOption) (res *V1OrderGetOrderByIDResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if orderID == "" {
		err = errors.New("missing required order_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/accounts/%v/orders/%s", query.AccountID, url.PathEscape(orderID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List orders for an account with optional filtering
func (r *V1OrderService) GetOrders(ctx context.Context, accountID int64, query V1OrderGetOrdersParams, opts ...option.RequestOption) (res *V1OrderGetOrdersResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := fmt.Sprintf("v1/accounts/%v/orders", accountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Preview the impact of orders without submitting them. For each order the engine
// evaluates every pre-trade risk check and projects the account's balances and
// positions as if the order were fully filled — at the limit price for limit
// orders and at the current reference price for market orders. Orders are
// evaluated independently: they do not see each other's projected fills. Nothing
// is submitted and no account state changes.
//
// The response carries one result per requested order, in request order. When the
// request contains more than one order, every order must carry a unique `id`,
// which is echoed on its result. An order that cannot be previewed gets an `error`
// on its own result without affecting the rest of the batch; the response is still
// `200 OK` — per-order outcomes live only in the rows, and non-2xx statuses are
// reserved for request-level failures (invalid batch, authorization, engine
// unavailable).
func (r *V1OrderService) PreviewOrders(ctx context.Context, accountID int64, body V1OrderPreviewOrdersParams, opts ...option.RequestOption) (res *V1OrderPreviewOrdersResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := fmt.Sprintf("v1/accounts/%v/orders/preview", accountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Replace an order with new parameters
func (r *V1OrderService) ReplaceOrder(ctx context.Context, orderID string, params V1OrderReplaceOrderParams, opts ...option.RequestOption) (res *V1OrderReplaceOrderResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if orderID == "" {
		err = errors.New("missing required order_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/accounts/%v/orders/%s", params.AccountID, url.PathEscape(orderID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Submit new orders
func (r *V1OrderService) SubmitOrders(ctx context.Context, accountID int64, body V1OrderSubmitOrdersParams, opts ...option.RequestOption) (res *V1OrderSubmitOrdersResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := fmt.Sprintf("v1/accounts/%v/orders", accountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// ContingentOrderResponseUnion contains all possible properties and values from
// [Order], [OcoResponse], [OtoResponse].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ContingentOrderResponseUnion struct {
	// This field is from variant [Order].
	ID string `json:"id"`
	// This field is from variant [Order].
	AccountID int64 `json:"account_id"`
	// This field is from variant [Order].
	ClientOrderID string `json:"client_order_id"`
	// This field is from variant [Order].
	CreatedAt time.Time `json:"created_at"`
	// This field is from variant [Order].
	FilledQuantity string `json:"filled_quantity"`
	// This field is from variant [Order].
	LeavesQuantity string `json:"leaves_quantity"`
	// This field is from variant [Order].
	OrderType OrderType `json:"order_type"`
	// This field is from variant [Order].
	Quantity string `json:"quantity"`
	// This field is from variant [Order].
	Side Side `json:"side"`
	// This field is from variant [Order].
	Status OrderStatus `json:"status"`
	// This field is from variant [Order].
	TimeInForce TimeInForce `json:"time_in_force"`
	// This field is from variant [Order].
	UpdatedAt time.Time `json:"updated_at"`
	// This field is from variant [Order].
	Venue string `json:"venue"`
	// This field is from variant [Order].
	AverageFillPrice string `json:"average_fill_price"`
	// This field is from variant [Order].
	ContingentOrder *ContingentOrderResponseUnion `json:"contingent_order"`
	// This field is from variant [Order].
	Details []string `json:"details"`
	// This field is from variant [Order].
	EventContractView EventContractOrder `json:"event_contract_view"`
	// This field is from variant [Order].
	ExpiresAt time.Time `json:"expires_at"`
	// This field is from variant [Order].
	ExtendedHours bool `json:"extended_hours"`
	// This field is from variant [Order].
	Fees Fees `json:"fees"`
	// This field is from variant [Order].
	InstrumentID string `json:"instrument_id"`
	// This field is from variant [Order].
	InstrumentName string `json:"instrument_name"`
	// This field is from variant [Order].
	InstrumentType SecurityType `json:"instrument_type"`
	// This field is from variant [Order].
	Legs []OrderLeg `json:"legs"`
	// This field is from variant [Order].
	LimitOffset string `json:"limit_offset"`
	// This field is from variant [Order].
	LimitPrice string `json:"limit_price"`
	// This field is from variant [Order].
	PositionEffect RequestPositionEffect `json:"position_effect"`
	// This field is from variant [Order].
	ReleasesAt time.Time `json:"releases_at"`
	// This field is from variant [Order].
	StopPrice string `json:"stop_price"`
	// This field is from variant [Order].
	Strategy OrderStrategy `json:"strategy"`
	// This field is from variant [Order].
	Symbol string `json:"symbol"`
	// This field is from variant [Order].
	TrailingLimitPx string `json:"trailing_limit_px"`
	// This field is from variant [Order].
	TrailingOffset string `json:"trailing_offset"`
	// This field is from variant [Order].
	TrailingOffsetType TrailingOffsetType `json:"trailing_offset_type"`
	// This field is from variant [Order].
	TrailingStopPx string `json:"trailing_stop_px"`
	// This field is from variant [Order].
	TrailingWatermarkPx string `json:"trailing_watermark_px"`
	// This field is from variant [Order].
	TrailingWatermarkTs time.Time `json:"trailing_watermark_ts"`
	// This field is from variant [Order].
	UnderlyingInstrumentID string `json:"underlying_instrument_id"`
	// This field is from variant [Order].
	UnderlyingInstrumentType SecurityType `json:"underlying_instrument_type"`
	// This field is from variant [OcoResponse].
	Oco []ContingentOrderResponseUnion `json:"oco"`
	// This field is from variant [OtoResponse].
	Triggered *ContingentOrderResponseUnion `json:"triggered"`
	// This field is from variant [OtoResponse].
	Triggering *ContingentOrderResponseUnion `json:"triggering"`
	JSON       struct {
		ID                       respjson.Field
		AccountID                respjson.Field
		ClientOrderID            respjson.Field
		CreatedAt                respjson.Field
		FilledQuantity           respjson.Field
		LeavesQuantity           respjson.Field
		OrderType                respjson.Field
		Quantity                 respjson.Field
		Side                     respjson.Field
		Status                   respjson.Field
		TimeInForce              respjson.Field
		UpdatedAt                respjson.Field
		Venue                    respjson.Field
		AverageFillPrice         respjson.Field
		ContingentOrder          respjson.Field
		Details                  respjson.Field
		EventContractView        respjson.Field
		ExpiresAt                respjson.Field
		ExtendedHours            respjson.Field
		Fees                     respjson.Field
		InstrumentID             respjson.Field
		InstrumentName           respjson.Field
		InstrumentType           respjson.Field
		Legs                     respjson.Field
		LimitOffset              respjson.Field
		LimitPrice               respjson.Field
		PositionEffect           respjson.Field
		ReleasesAt               respjson.Field
		StopPrice                respjson.Field
		Strategy                 respjson.Field
		Symbol                   respjson.Field
		TrailingLimitPx          respjson.Field
		TrailingOffset           respjson.Field
		TrailingOffsetType       respjson.Field
		TrailingStopPx           respjson.Field
		TrailingWatermarkPx      respjson.Field
		TrailingWatermarkTs      respjson.Field
		UnderlyingInstrumentID   respjson.Field
		UnderlyingInstrumentType respjson.Field
		Oco                      respjson.Field
		Triggered                respjson.Field
		Triggering               respjson.Field
		raw                      string
	} `json:"-"`
}

func (u ContingentOrderResponseUnion) AsOrder() (v Order) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContingentOrderResponseUnion) AsOcoResponse() (v OcoResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContingentOrderResponseUnion) AsOtoResponse() (v OtoResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ContingentOrderResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *ContingentOrderResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Effective action inherited from the parent order, with a fill price for the
// displayed outcome. The NO fill price is the cached payout minus the YES fill
// price. The payout defaults to $1 when unavailable from the instrument cache.
// This is the order's classification, not a per-fill open/close accounting
// attribution.
type EventContractExecution struct {
	// BUY or SELL of `outcome_side`, inherited from the parent classification.
	//
	// Any of "BUY", "SELL".
	Action Side `json:"action" api:"required"`
	// Contract the parent order's effective action buys or sells.
	//
	// Any of "YES", "NO".
	OutcomeSide EventContractSide `json:"outcome_side" api:"required"`
	// Fill price for `outcome_side`. When a null/undefined value is observed, it
	// indicates that there is no available data.
	Price string `json:"price" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action      respjson.Field
		OutcomeSide respjson.Field
		Price       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EventContractExecution) RawJSON() string { return r.JSON.raw }
func (r *EventContractExecution) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Effective action from the recorded order classification, with prices for the
// displayed outcome. NO prices are the cached payout minus the corresponding YES
// price. The payout defaults to $1 when unavailable from the instrument cache.
// Existing top-level side and prices retain their YES-based meaning.
type EventContractOrder struct {
	// BUY or SELL of `outcome_side` based on the order's recorded classification. The
	// label can change if the engine reclassifies a queued order at release.
	//
	// Any of "BUY", "SELL".
	Action Side `json:"action" api:"required"`
	// Contract the effective action buys or sells.
	//
	// Any of "YES", "NO".
	OutcomeSide EventContractSide `json:"outcome_side" api:"required"`
	// Average fill price for `outcome_side`. Omitted before the first fill. When a
	// null/undefined value is observed, it indicates that there is no available data.
	AverageFillPrice string `json:"average_fill_price" api:"nullable"`
	// Limit price for `outcome_side`. Omitted if there is no limit price. When a
	// null/undefined value is observed, it indicates that there is no available data.
	LimitPrice string `json:"limit_price" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action           respjson.Field
		OutcomeSide      respjson.Field
		AverageFillPrice respjson.Field
		LimitPrice       respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EventContractOrder) RawJSON() string { return r.JSON.raw }
func (r *EventContractOrder) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Contract represented by the recorded order action.
type EventContractSide string

const (
	EventContractSideYes EventContractSide = "YES"
	EventContractSideNo  EventContractSide = "NO"
)

// Represents a single fill of an order for an account.
type Execution struct {
	// Unique identifier for this execution report.
	ID string `json:"id" api:"required" format:"uuid"`
	// Identifier of the order this execution belongs to.
	OrderID string `json:"order_id" api:"required" format:"uuid"`
	// Filled quantity. For a strategy-level multileg fill this is the net strategy
	// quantity, not a per-leg quantity.
	Quantity string `json:"quantity" api:"required"`
	// Side of the fill.
	//
	// Any of "BUY", "SELL".
	Side Side `json:"side" api:"required"`
	// Transaction timestamp in nanosecond precision (UTC).
	TransactionTime time.Time `json:"transaction_time" api:"required" format:"date-time"`
	// Effective action inherited from the parent order, with a fill price for the
	// displayed outcome. The NO fill price is the cached payout minus the YES fill
	// price. The payout defaults to $1 when unavailable from the instrument cache.
	// This is the order's classification, not a per-fill open/close accounting
	// attribution.
	EventContractView EventContractExecution `json:"event_contract_view"`
	// Fees charged to the account, broken out by kind.
	//
	// Amounts are in the instrument's currency, at the full precision the venue
	// reports. Statements round each fill's fee to the cent, so they can differ by a
	// fraction of a cent. A positive amount is charged to the account; a negative
	// amount is a rebate. New kinds of fee are added as new optional fields, and
	// `total` always includes them.
	Fees Fees `json:"fees"`
	// Unique instrument identifier. `null` when this is a strategy-level multileg fill
	// whose legs are reported individually in `legs[]`. When a null/undefined value is
	// observed, it indicates it does not apply.
	InstrumentID string `json:"instrument_id" api:"nullable" format:"uuid"`
	// Individual legs of a strategy-level multileg fill. Omitted for single-security
	// and individual-leg fills.
	Legs []ExecutionLeg `json:"legs"`
	// Fill price. `null` for multileg fills, whose price lives only at the leg level.
	// When a null/undefined value is observed, it indicates it does not apply.
	Price string `json:"price" api:"nullable"`
	// Trading symbol. `null` when this is a strategy-level multileg fill whose legs
	// are reported individually in `legs[]`. When a null/undefined value is observed,
	// it indicates it does not apply.
	Symbol string `json:"symbol" api:"nullable"`
	// Underlying instrument identifier for an option fill. Omitted for a
	// non-derivative fill, when the underlier could not be resolved, or for a multileg
	// fill (per-leg underliers live in `legs[]`). When a null/undefined value is
	// observed, it indicates it does not apply.
	UnderlyingInstrumentID string `json:"underlying_instrument_id" api:"nullable" format:"uuid"`
	// Type of the underlying instrument, alongside `underlying_instrument_id`. When a
	// null/undefined value is observed, it indicates it does not apply.
	//
	// Any of "COMMON_STOCK", "INDEX", "OPTION", "CASH", "EVENT_CONTRACT".
	UnderlyingInstrumentType SecurityType `json:"underlying_instrument_type" api:"nullable"`
	// Venue where this fill occurred, as reported by that venue. Distinct from an
	// order's `venue`, which is the routing destination. Codes are not normalized, so
	// the format varies by venue. When a null/undefined value is observed, it
	// indicates that there is no available data.
	Venue string `json:"venue" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                       respjson.Field
		OrderID                  respjson.Field
		Quantity                 respjson.Field
		Side                     respjson.Field
		TransactionTime          respjson.Field
		EventContractView        respjson.Field
		Fees                     respjson.Field
		InstrumentID             respjson.Field
		Legs                     respjson.Field
		Price                    respjson.Field
		Symbol                   respjson.Field
		UnderlyingInstrumentID   respjson.Field
		UnderlyingInstrumentType respjson.Field
		Venue                    respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Execution) RawJSON() string { return r.JSON.raw }
func (r *Execution) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One leg of a strategy-level multileg execution.
type ExecutionLeg struct {
	// Fill price for this leg.
	Price string `json:"price" api:"required"`
	// This leg's ratio quantity within the strategy.
	Ratio string `json:"ratio" api:"required"`
	// Side of this leg's fill.
	//
	// Any of "BUY", "SELL".
	Side Side `json:"side" api:"required"`
	// Trading symbol for this leg.
	Symbol string `json:"symbol" api:"required"`
	// Instrument identifier for this leg. `null` when the leg's instrument could not
	// be resolved from its reported symbol. When a null/undefined value is observed,
	// it indicates it does not apply.
	InstrumentID string `json:"instrument_id" api:"nullable" format:"uuid"`
	// Type of security for this leg. `null` when the leg's instrument could not be
	// resolved from its reported symbol. When a null/undefined value is observed, it
	// indicates it does not apply.
	//
	// Any of "COMMON_STOCK", "INDEX", "OPTION", "CASH", "EVENT_CONTRACT".
	InstrumentType SecurityType `json:"instrument_type" api:"nullable"`
	// Underlying instrument identifier for this leg. `null` when the leg is not an
	// option, or its underlier could not be resolved. When a null/undefined value is
	// observed, it indicates it does not apply.
	UnderlyingInstrumentID string `json:"underlying_instrument_id" api:"nullable" format:"uuid"`
	// Type of this leg's underlying instrument, alongside `underlying_instrument_id`.
	// When a null/undefined value is observed, it indicates it does not apply.
	//
	// Any of "COMMON_STOCK", "INDEX", "OPTION", "CASH", "EVENT_CONTRACT".
	UnderlyingInstrumentType SecurityType `json:"underlying_instrument_type" api:"nullable"`
	// Venue where this leg's fill occurred, as reported by that venue. Lives per-leg
	// rather than only at the top level (see [`Execution::venue`]) because a
	// strategy's legs can each fill on a different venue. When a null/undefined value
	// is observed, it indicates that there is no available data.
	Venue string `json:"venue" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Price                    respjson.Field
		Ratio                    respjson.Field
		Side                     respjson.Field
		Symbol                   respjson.Field
		InstrumentID             respjson.Field
		InstrumentType           respjson.Field
		UnderlyingInstrumentID   respjson.Field
		UnderlyingInstrumentType respjson.Field
		Venue                    respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ExecutionLeg) RawJSON() string { return r.JSON.raw }
func (r *ExecutionLeg) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ExecutionList []Execution

// Fees charged to the account, broken out by kind.
//
// Amounts are in the instrument's currency, at the full precision the venue
// reports. Statements round each fill's fee to the cent, so they can differ by a
// fraction of a cent. A positive amount is charged to the account; a negative
// amount is a rebate. New kinds of fee are added as new optional fields, and
// `total` always includes them.
type Fees struct {
	// Sum of every fee component, including kinds this API version does not break out.
	Total string `json:"total" api:"required"`
	// Fee charged by the execution venue. When a null/undefined value is observed, it
	// indicates it does not apply.
	ExchangeFee string `json:"exchange_fee" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Total       respjson.Field
		ExchangeFee respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Fees) RawJSON() string { return r.JSON.raw }
func (r *Fees) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InstrumentIDOrSymbol = string

// A single leg in a multileg strategy request.
type NewOrderMultilegLegRequest struct {
	// Trading symbol (e.g. "AAPL" or OSI symbol for options)
	InstrumentID SecurityIdentifier `json:"instrument_id" api:"required"`
	// Open or close intent for this leg. Use `OPEN` or `CLOSE`.
	//
	// Any of "OPEN", "CLOSE".
	PositionIntent RequestPositionEffect `json:"position_intent" api:"required"`
	// Positive whole number of contracts this leg trades per strategy unit. The ratios
	// across all legs must be in lowest terms: send 1 and 1, not 2 and 2.
	Ratio string `json:"ratio" api:"required"`
	// Leg side (BUY or SELL).
	//
	// Any of "BUY", "SELL".
	Side Side `json:"side" api:"required"`
	// Optional client reference for the leg. The order response does not return it.
	ID string `json:"id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InstrumentID   respjson.Field
		PositionIntent respjson.Field
		Ratio          respjson.Field
		Side           respjson.Field
		ID             respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NewOrderMultilegLegRequest) RawJSON() string { return r.JSON.raw }
func (r *NewOrderMultilegLegRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this NewOrderMultilegLegRequest to a
// NewOrderMultilegLegRequestParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// NewOrderMultilegLegRequestParam.Overrides()
func (r NewOrderMultilegLegRequest) ToParam() NewOrderMultilegLegRequestParam {
	return param.Override[NewOrderMultilegLegRequestParam](json.RawMessage(r.RawJSON()))
}

// A single leg in a multileg strategy request.
//
// The properties InstrumentID, PositionIntent, Ratio, Side are required.
type NewOrderMultilegLegRequestParam struct {
	// Trading symbol (e.g. "AAPL" or OSI symbol for options)
	InstrumentID SecurityIdentifier `json:"instrument_id" api:"required"`
	// Open or close intent for this leg. Use `OPEN` or `CLOSE`.
	//
	// Any of "OPEN", "CLOSE".
	PositionIntent RequestPositionEffect `json:"position_intent,omitzero" api:"required"`
	// Positive whole number of contracts this leg trades per strategy unit. The ratios
	// across all legs must be in lowest terms: send 1 and 1, not 2 and 2.
	Ratio string `json:"ratio" api:"required"`
	// Leg side (BUY or SELL).
	//
	// Any of "BUY", "SELL".
	Side Side `json:"side,omitzero" api:"required"`
	// Optional client reference for the leg. The order response does not return it.
	ID param.Opt[string] `json:"id,omitzero"`
	paramObj
}

func (r NewOrderMultilegLegRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow NewOrderMultilegLegRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NewOrderMultilegLegRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request to submit a new multileg order strategy. Replace the example option
// symbols with contracts available to trade.
//
// The properties Legs, OrderType, TimeInForce are required.
type NewOrderMultilegRequestParam struct {
	// Legs that compose the strategy. A strategy has 2 to 4 legs on one underlier and
	// must form a supported strategy.
	Legs []NewOrderMultilegLegRequestParam `json:"legs,omitzero" api:"required"`
	// Type of order. A multileg order accepts `MARKET` or `LIMIT` only.
	//
	// Any of "MARKET", "LIMIT", "STOP", "STOP_LIMIT", "TRAILING_STOP",
	// "TRAILING_STOP_LIMIT".
	OrderType RequestOrderType `json:"order_type,omitzero" api:"required"`
	// Time in force. `MARKET` orders require `DAY`. `LIMIT` orders accept `DAY` or
	// `GOOD_TILL_CANCEL`.
	//
	// Any of "DAY", "GOOD_TILL_CANCEL", "IMMEDIATE_OR_CANCEL", "FILL_OR_KILL",
	// "GOOD_TILL_DATE", "AT_OPEN", "AT_CLOSE".
	TimeInForce RequestTimeInForce `json:"time_in_force,omitzero" api:"required"`
	// Optional client-provided unique ID (idempotency). Required to be unique per
	// account.
	ID param.Opt[string] `json:"id,omitzero"`
	// Net price per strategy unit. Required for `LIMIT` orders. A positive price is a
	// debit, a negative price is a credit, and zero is allowed.
	LimitPrice param.Opt[string] `json:"limit_price,omitzero"`
	// Number of strategy units to trade. The quantity of each leg is `quantity`
	// multiplied by the leg's `ratio`. Defaults to 1.
	Quantity param.Opt[string] `json:"quantity,omitzero"`
	paramObj
}

func (r NewOrderMultilegRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow NewOrderMultilegRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NewOrderMultilegRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One-cancels-other (OCO) order: filling any order cancels the others.
//
// The property Oco is required.
type NewOrderOcoRequestParam struct {
	// The linked orders.
	Oco []OrderSubmissionRequestUnionParam `json:"oco,omitzero" api:"required"`
	paramObj
}

func (r NewOrderOcoRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow NewOrderOcoRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NewOrderOcoRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One-triggers-other (OTO) order: the triggered order is submitted once the
// triggering order fills.
//
// The properties Triggered, Triggering are required.
type NewOrderOtoRequestParam struct {
	// The order submitted when the triggering order fills.
	Triggered OrderSubmissionRequestUnionParam `json:"triggered,omitzero" api:"required"`
	// The order that, once filled, triggers the second order.
	Triggering OrderSubmissionRequestUnionParam `json:"triggering,omitzero" api:"required"`
	paramObj
}

func (r NewOrderOtoRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow NewOrderOtoRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NewOrderOtoRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request to submit a new order
//
// The properties OrderType, Quantity, Side, TimeInForce are required.
type NewOrderRequestParam struct {
	// Type of order
	//
	// Any of "MARKET", "LIMIT", "STOP", "STOP_LIMIT", "TRAILING_STOP",
	// "TRAILING_STOP_LIMIT".
	OrderType RequestOrderType `json:"order_type,omitzero" api:"required"`
	// Quantity to trade. For COMMON_STOCK: shares (may be fractional if supported).
	// For OPTION (single-leg): contracts (must be an integer)
	Quantity string `json:"quantity" api:"required"`
	// Side of the order
	//
	// Any of "BUY", "SELL".
	Side Side `json:"side,omitzero" api:"required"`
	// Time in force
	//
	// Any of "DAY", "GOOD_TILL_CANCEL", "IMMEDIATE_OR_CANCEL", "FILL_OR_KILL",
	// "GOOD_TILL_DATE", "AT_OPEN", "AT_CLOSE".
	TimeInForce RequestTimeInForce `json:"time_in_force,omitzero" api:"required"`
	// Optional client-provided unique ID (idempotency). Required to be unique per
	// account.
	ID param.Opt[string] `json:"id,omitzero"`
	// The timestamp when the order should expire (UTC). Required when time_in_force is
	// GOOD_TILL_DATE.
	ExpiresAt param.Opt[time.Time] `json:"expires_at,omitzero" format:"date-time"`
	// Allow trading outside regular trading hours. Some brokers disallow options
	// outside RTH.
	ExtendedHours param.Opt[bool] `json:"extended_hours,omitzero"`
	// Limit offset for trailing stop-limit orders (signed)
	LimitOffset param.Opt[string] `json:"limit_offset,omitzero"`
	// Limit price (required for LIMIT and STOP_LIMIT orders)
	LimitPrice param.Opt[string] `json:"limit_price,omitzero"`
	// Stop price (required for STOP and STOP_LIMIT orders)
	StopPrice param.Opt[string] `json:"stop_price,omitzero"`
	// Trading symbol. For equities, use the ticker symbol (e.g., "TSLA"). For options,
	// use the OSI symbol (e.g., "TSLA 250117C00190000"). Either `symbol` or
	// `instrument_id` must be provided.
	Symbol param.Opt[string] `json:"symbol,omitzero"`
	// Trailing offset amount (required for trailing orders)
	TrailingOffset param.Opt[string] `json:"trailing_offset,omitzero"`
	// Instrument ID (UUID) or symbol (equity ticker or OSI option symbol). Either
	// `symbol` or `instrument_id` must be provided.
	InstrumentID param.Opt[InstrumentIDOrSymbol] `json:"instrument_id,omitzero"`
	// Optional open/close intent for this order. When omitted, the platform determines
	// the position effect.
	//
	// Any of "OPEN", "CLOSE".
	PositionIntent RequestPositionEffect `json:"position_intent,omitzero"`
	// Optional execution strategy. One of `SOR`, `VWAP`, `TWAP`, or `DMA`. Defaults to
	// `SOR`, the only strategy OTC common-stock orders support. `VWAP` and `TWAP` are
	// supported only on `MARKET` and `LIMIT` orders, and `DMA` only on `LIMIT` orders;
	// all three require `DAY` time-in-force. `VWAP`, `TWAP`, and `DMA` do not support
	// `extended_hours`.
	Strategy OrderStrategyUnionParam `json:"strategy,omitzero"`
	// Trailing offset type (PRICE or PERCENT_BPS)
	//
	// Any of "PRICE", "BPS".
	TrailingOffsetType TrailingOffsetType `json:"trailing_offset_type,omitzero"`
	paramObj
}

func (r NewOrderRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow NewOrderRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NewOrderRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One-cancels-other (OCO) order response.
type OcoResponse struct {
	// The linked orders.
	Oco []ContingentOrderResponseUnion `json:"oco" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Oco         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OcoResponse) RawJSON() string { return r.JSON.raw }
func (r *OcoResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A trading order with its current state and execution details.
//
// This is the unified API representation of an order across its lifecycle,
// combining data from execution reports, order status queries, and parent/child
// tracking.
type Order struct {
	// Engine-assigned unique identifier for this order (UUID).
	ID string `json:"id" api:"required"`
	// Account placing the order
	AccountID int64 `json:"account_id" api:"required"`
	// Client-provided identifier echoed back.
	ClientOrderID string `json:"client_order_id" api:"required"`
	// Timestamp when order was created (UTC)
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Cumulative filled quantity
	FilledQuantity string `json:"filled_quantity" api:"required"`
	// Remaining unfilled quantity
	LeavesQuantity string `json:"leaves_quantity" api:"required"`
	// Type of order (MARKET, LIMIT, etc.)
	//
	// Any of "MARKET", "LIMIT", "STOP", "STOP_LIMIT", "TRAILING_STOP",
	// "TRAILING_STOP_LIMIT", "OTHER".
	OrderType OrderType `json:"order_type" api:"required"`
	// Total order quantity. For a multileg order, the number of strategy units.
	Quantity string `json:"quantity" api:"required"`
	// Side of the order (BUY or SELL). Always `BUY` for a multileg order; each leg
	// reports its own side in `legs[]`.
	//
	// Any of "BUY", "SELL".
	Side Side `json:"side" api:"required"`
	// Current status of the order
	//
	// Any of "PENDING_NEW", "QUEUED", "PENDING_TRIGGER", "NEW", "PARTIALLY_FILLED",
	// "FILLED", "CANCELED", "REJECTED", "EXPIRED", "PENDING_CANCEL",
	// "PENDING_REPLACE", "REPLACED", "DONE_FOR_DAY", "STOPPED", "SUSPENDED",
	// "CALCULATED", "OTHER".
	Status OrderStatus `json:"status" api:"required"`
	// Time in force instruction
	//
	// Any of "DAY", "GOOD_TILL_CANCEL", "IMMEDIATE_OR_CANCEL", "FILL_OR_KILL",
	// "GOOD_TILL_DATE", "AT_OPEN", "AT_CLOSE", "OTHER".
	TimeInForce TimeInForce `json:"time_in_force" api:"required"`
	// Timestamp of the most recent update (UTC)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Where the order is routed: the `destination` MIC for a `DMA` order, or `ALGO`
	// for any other strategy, including the default `SOR`, where Clear Street chooses
	// the venue. Each execution's `venue` reports where that fill took place.
	Venue string `json:"venue" api:"required"`
	// Average fill price across all executions. For multileg orders this is the
	// venue's strategy-level average when reported, else the signed net package price
	// derived from the leg averages: net debit positive, net credit negative, zero
	// possible. When a null/undefined value is observed, it indicates that there is no
	// available data.
	AverageFillPrice string `json:"average_fill_price" api:"nullable"`
	// A submitted order, as returned in response to an order request.
	ContingentOrder ContingentOrderResponseUnion `json:"contingent_order"`
	// Contains execution, rejection or cancellation details, if any
	Details []string `json:"details"`
	// Effective action from the recorded order classification, with prices for the
	// displayed outcome. NO prices are the cached payout minus the corresponding YES
	// price. The payout defaults to $1 when unavailable from the instrument cache.
	// Existing top-level side and prices retain their YES-based meaning.
	EventContractView EventContractOrder `json:"event_contract_view"`
	// Timestamp when the order will expire (UTC). Present when time_in_force is
	// GOOD_TILL_DATE. When a null/undefined value is observed, it indicates it does
	// not apply.
	ExpiresAt time.Time `json:"expires_at" api:"nullable" format:"date-time"`
	// Whether the order is eligible for extended-hours trading.
	ExtendedHours bool `json:"extended_hours" api:"nullable"`
	// Fees charged to the account, broken out by kind.
	//
	// Amounts are in the instrument's currency, at the full precision the venue
	// reports. Statements round each fill's fee to the cent, so they can differ by a
	// fraction of a cent. A positive amount is charged to the account; a negative
	// amount is a rebate. New kinds of fee are added as new optional fields, and
	// `total` always includes them.
	Fees Fees `json:"fees"`
	// Instrument identifier for the traded instrument. `null` when the order is a
	// multileg strategy whose legs are reported individually in `legs[]`. When a
	// null/undefined value is observed, it indicates it does not apply.
	InstrumentID string `json:"instrument_id" api:"nullable" format:"uuid"`
	// Full name of the instrument. `null` for options, for a multileg strategy whose
	// legs are reported individually in `legs[]`, or when the name is unavailable.
	// When a null/undefined value is observed, it indicates it does not apply.
	InstrumentName string `json:"instrument_name" api:"nullable"`
	// Type of security. `null` when the order is a multileg strategy whose legs are
	// reported individually in `legs[]`. When a null/undefined value is observed, it
	// indicates it does not apply.
	//
	// Any of "COMMON_STOCK", "INDEX", "OPTION", "CASH", "EVENT_CONTRACT".
	InstrumentType SecurityType `json:"instrument_type" api:"nullable"`
	// Individual legs of a multileg strategy order. Omitted for single-leg orders.
	Legs []OrderLeg `json:"legs"`
	// Limit offset for trailing stop-limit orders (signed) When a null/undefined value
	// is observed, it indicates it does not apply.
	LimitOffset string `json:"limit_offset" api:"nullable"`
	// Limit price (for LIMIT and STOP_LIMIT orders) When a null/undefined value is
	// observed, it indicates it does not apply.
	LimitPrice string `json:"limit_price" api:"nullable"`
	// Whether the order opens or closes a position, as determined when the order was
	// accepted. A `SELL` that opens a position is a short sale; a `BUY` that closes
	// one covers a short. `null` for a multileg order, whose legs report their own
	// `position_effect`. When a null/undefined value is observed, it indicates it does
	// not apply.
	//
	// Any of "OPEN", "CLOSE".
	PositionEffect RequestPositionEffect `json:"position_effect" api:"nullable"`
	// Scheduled release time for orders awaiting release. When a null/undefined value
	// is observed, it indicates it does not apply.
	ReleasesAt time.Time `json:"releases_at" api:"nullable" format:"date-time"`
	// Stop price (for STOP and STOP_LIMIT orders) When a null/undefined value is
	// observed, it indicates it does not apply.
	StopPrice string `json:"stop_price" api:"nullable"`
	// The execution strategy the order was submitted with, if any.
	Strategy OrderStrategy `json:"strategy"`
	// Trading symbol. `null` when the order is a multileg strategy whose legs are
	// reported individually in `legs[]`. When a null/undefined value is observed, it
	// indicates it does not apply.
	Symbol string `json:"symbol" api:"nullable"`
	// Current trailing limit price computed by the trailing strategy When a
	// null/undefined value is observed, it indicates it does not apply.
	TrailingLimitPx string `json:"trailing_limit_px" api:"nullable"`
	// Trailing offset amount for trailing orders When a null/undefined value is
	// observed, it indicates it does not apply.
	TrailingOffset string `json:"trailing_offset" api:"nullable"`
	// Trailing offset type for trailing orders When a null/undefined value is
	// observed, it indicates it does not apply.
	//
	// Any of "PRICE", "BPS".
	TrailingOffsetType TrailingOffsetType `json:"trailing_offset_type" api:"nullable"`
	// Current trailing stop price computed by the trailing strategy When a
	// null/undefined value is observed, it indicates it does not apply.
	TrailingStopPx string `json:"trailing_stop_px" api:"nullable"`
	// Trailing watermark price for trailing orders. Strategy-computed, so it is absent
	// on the order-submission acknowledgement and only appears once fetched via the
	// order fetch or list endpoints. When a null/undefined value is observed, it
	// indicates it does not apply.
	TrailingWatermarkPx string `json:"trailing_watermark_px" api:"nullable"`
	// Trailing watermark timestamp for trailing orders. Strategy-computed, so it is
	// absent on the order-submission acknowledgement and only appears once fetched via
	// the order fetch or list endpoints. When a null/undefined value is observed, it
	// indicates it does not apply.
	TrailingWatermarkTs time.Time `json:"trailing_watermark_ts" api:"nullable" format:"date-time"`
	// Instrument ID of the option's underlying instrument. Populated only for options
	// orders. A `null` means one of three things: the order is not an option, so the
	// field does not apply; the order is an option whose underlier has not yet been
	// resolved; or the order is a multileg strategy, whose legs report their own
	// underliers in `legs[]`. When a null/undefined value is observed, it indicates it
	// does not apply.
	UnderlyingInstrumentID string `json:"underlying_instrument_id" api:"nullable" format:"uuid"`
	// Type of the underlying instrument, alongside `underlying_instrument_id`. When a
	// null/undefined value is observed, it indicates it does not apply.
	//
	// Any of "COMMON_STOCK", "INDEX", "OPTION", "CASH", "EVENT_CONTRACT".
	UnderlyingInstrumentType SecurityType `json:"underlying_instrument_type" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                       respjson.Field
		AccountID                respjson.Field
		ClientOrderID            respjson.Field
		CreatedAt                respjson.Field
		FilledQuantity           respjson.Field
		LeavesQuantity           respjson.Field
		OrderType                respjson.Field
		Quantity                 respjson.Field
		Side                     respjson.Field
		Status                   respjson.Field
		TimeInForce              respjson.Field
		UpdatedAt                respjson.Field
		Venue                    respjson.Field
		AverageFillPrice         respjson.Field
		ContingentOrder          respjson.Field
		Details                  respjson.Field
		EventContractView        respjson.Field
		ExpiresAt                respjson.Field
		ExtendedHours            respjson.Field
		Fees                     respjson.Field
		InstrumentID             respjson.Field
		InstrumentName           respjson.Field
		InstrumentType           respjson.Field
		Legs                     respjson.Field
		LimitOffset              respjson.Field
		LimitPrice               respjson.Field
		PositionEffect           respjson.Field
		ReleasesAt               respjson.Field
		StopPrice                respjson.Field
		Strategy                 respjson.Field
		Symbol                   respjson.Field
		TrailingLimitPx          respjson.Field
		TrailingOffset           respjson.Field
		TrailingOffsetType       respjson.Field
		TrailingStopPx           respjson.Field
		TrailingWatermarkPx      respjson.Field
		TrailingWatermarkTs      respjson.Field
		UnderlyingInstrumentID   respjson.Field
		UnderlyingInstrumentType respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Order) RawJSON() string { return r.JSON.raw }
func (r *Order) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The execution strategy the order was submitted with, if any.
type OrderStrategy struct {
	// Execution strategy type.
	//
	// Any of "SOR", "VWAP", "TWAP", "DMA".
	Type string `json:"type" api:"required"`
	// Venue code the order is routed to. DMA only.
	Destination string `json:"destination"`
	// UTC timestamp (RFC 3339) at which execution ends.
	EndAt time.Time `json:"end_at" format:"date-time"`
	// UTC timestamp (RFC 3339) at which execution begins.
	StartAt     time.Time      `json:"start_at" format:"date-time"`
	ExtraFields map[string]any `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		Destination respjson.Field
		EndAt       respjson.Field
		StartAt     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrderStrategy) RawJSON() string { return r.JSON.raw }
func (r *OrderStrategy) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One leg of a multileg strategy order.
type OrderLeg struct {
	// This leg's ratio quantity within the strategy.
	Ratio string `json:"ratio" api:"required"`
	// Side of this leg (BUY or SELL).
	//
	// Any of "BUY", "SELL".
	Side Side `json:"side" api:"required"`
	// Average fill price for this leg across its executions, as reported by the venue.
	// `null` when the leg has no fills (no data), not `0`. When a null/undefined value
	// is observed, it indicates that there is no available data.
	AverageFillPrice string `json:"average_fill_price" api:"nullable"`
	// Instrument identifier for this leg. `null` when the leg's instrument could not
	// be resolved. When a null/undefined value is observed, it indicates it does not
	// apply.
	InstrumentID string `json:"instrument_id" api:"nullable" format:"uuid"`
	// Full name of this leg's instrument. `null` for option legs or when unavailable.
	// When a null/undefined value is observed, it indicates it does not apply.
	InstrumentName string `json:"instrument_name" api:"nullable"`
	// Type of security for this leg. `null` when the leg's instrument could not be
	// resolved. When a null/undefined value is observed, it indicates it does not
	// apply.
	//
	// Any of "COMMON_STOCK", "INDEX", "OPTION", "CASH", "EVENT_CONTRACT".
	InstrumentType SecurityType `json:"instrument_type" api:"nullable"`
	// Client-attested open/close intent for this leg. When a null/undefined value is
	// observed, it indicates it does not apply.
	//
	// Any of "OPEN", "CLOSE".
	PositionEffect RequestPositionEffect `json:"position_effect" api:"nullable"`
	// Trading symbol for this leg. `null` when the leg's instrument could not be
	// resolved. When a null/undefined value is observed, it indicates it does not
	// apply.
	Symbol string `json:"symbol" api:"nullable"`
	// Instrument ID of this leg's underlying instrument. Populated only for option
	// legs. When a null/undefined value is observed, it indicates it does not apply.
	UnderlyingInstrumentID string `json:"underlying_instrument_id" api:"nullable" format:"uuid"`
	// Type of this leg's underlying instrument, alongside `underlying_instrument_id`.
	// When a null/undefined value is observed, it indicates it does not apply.
	//
	// Any of "COMMON_STOCK", "INDEX", "OPTION", "CASH", "EVENT_CONTRACT".
	UnderlyingInstrumentType SecurityType `json:"underlying_instrument_type" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Ratio                    respjson.Field
		Side                     respjson.Field
		AverageFillPrice         respjson.Field
		InstrumentID             respjson.Field
		InstrumentName           respjson.Field
		InstrumentType           respjson.Field
		PositionEffect           respjson.Field
		Symbol                   respjson.Field
		UnderlyingInstrumentID   respjson.Field
		UnderlyingInstrumentType respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrderLeg) RawJSON() string { return r.JSON.raw }
func (r *OrderLeg) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrderList []Order

// The projected impact of an order, as if it were submitted and fully filled.
type OrderPreview struct {
	// The account the order was previewed for.
	AccountID int64 `json:"account_id" api:"required"`
	// Monetary size of the previewed order.
	Amount OrderPreviewAmount `json:"amount" api:"required"`
	// Buying power before and after the order.
	BuyingPower OrderPreviewDelta `json:"buying_power" api:"required"`
	// Currency for all monetary values.
	Currency string `json:"currency" api:"required"`
	// Account equity before and after the order.
	Equity OrderPreviewDelta `json:"equity" api:"required"`
	// Risk-check errors that would prevent the order from being accepted. Empty when
	// the order would pass every pre-trade risk check.
	Errors []OrderPreviewError `json:"errors" api:"required"`
	// Margin requirements and excess before and after the order.
	MarginDetails OrderPreviewMarginDetails `json:"margin_details" api:"required"`
	// Positions in the traded instruments before and after the order.
	Positions []OrderPreviewPosition `json:"positions" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AccountID     respjson.Field
		Amount        respjson.Field
		BuyingPower   respjson.Field
		Currency      respjson.Field
		Equity        respjson.Field
		Errors        respjson.Field
		MarginDetails respjson.Field
		Positions     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrderPreview) RawJSON() string { return r.JSON.raw }
func (r *OrderPreview) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Monetary size of the previewed order.
type OrderPreviewAmount struct {
	// Total cash impact of the order before estimated fees and commissions. For a
	// sale, what its fills receive.
	GrossAmount string `json:"gross_amount" api:"required"`
	// Total cash impact of the order after estimated fees and commissions:
	// `gross_amount` with `fees.total` applied. For an order that receives cash, a
	// negative value means its estimated fees exceed what it receives.
	NetAmount string `json:"net_amount" api:"required"`
	// Fees charged to the account, broken out by kind.
	//
	// Amounts are in the instrument's currency, at the full precision the venue
	// reports. Statements round each fill's fee to the cent, so they can differ by a
	// fraction of a cent. A positive amount is charged to the account; a negative
	// amount is a rebate. New kinds of fee are added as new optional fields, and
	// `total` always includes them.
	Fees Fees `json:"fees"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		GrossAmount respjson.Field
		NetAmount   respjson.Field
		Fees        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrderPreviewAmount) RawJSON() string { return r.JSON.raw }
func (r *OrderPreviewAmount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Before/after values for one metric, as if the previewed order fully filled.
type OrderPreviewDelta struct {
	// The value with the previewed order also fully filled.
	After string `json:"after" api:"required"`
	// The value before the order, as the risk engine evaluates it: the account's open
	// orders are projected as filled.
	Before string `json:"before" api:"required"`
	// The previewed order's isolated impact: `after - before`.
	Change string `json:"change" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		After       respjson.Field
		Before      respjson.Field
		Change      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrderPreviewDelta) RawJSON() string { return r.JSON.raw }
func (r *OrderPreviewDelta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OrderPreviewEntryUnion contains all possible properties and values from
// [OrderPreviewEntryObject], [OrderPreviewEntryObject2].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type OrderPreviewEntryUnion struct {
	// This field is from variant [OrderPreviewEntryObject].
	Preview OrderPreview `json:"preview"`
	ID      string       `json:"id"`
	// This field is from variant [OrderPreviewEntryObject2].
	Error shared.APIError `json:"error"`
	JSON  struct {
		Preview respjson.Field
		ID      respjson.Field
		Error   respjson.Field
		raw     string
	} `json:"-"`
}

func (u OrderPreviewEntryUnion) AsOrderPreviewEntryObject() (v OrderPreviewEntryObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OrderPreviewEntryUnion) AsOrderPreviewEntryObject2() (v OrderPreviewEntryObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u OrderPreviewEntryUnion) RawJSON() string { return u.JSON.raw }

func (r *OrderPreviewEntryUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The order was previewed successfully.
type OrderPreviewEntryObject struct {
	// The projected impact of the order.
	Preview OrderPreview `json:"preview" api:"required"`
	// The client-provided `id` of the order this entry belongs to, echoed from the
	// request. Always present when the request contains more than one order, since ids
	// are required there.
	ID string `json:"id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Preview     respjson.Field
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrderPreviewEntryObject) RawJSON() string { return r.JSON.raw }
func (r *OrderPreviewEntryObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The order could not be previewed. Shaped exactly like the top-level `error`
// object on rejected submissions.
type OrderPreviewEntryObject2 struct {
	// Why this order's preview failed.
	Error shared.APIError `json:"error" api:"required"`
	// The client-provided `id` of the order this entry belongs to, echoed from the
	// request. Always present when the request contains more than one order, since ids
	// are required there.
	ID string `json:"id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Error       respjson.Field
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrderPreviewEntryObject2) RawJSON() string { return r.JSON.raw }
func (r *OrderPreviewEntryObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrderPreviewEntryList []OrderPreviewEntryUnion

// One pre-trade risk-check error the order would trigger, shaped like the
// violation entries in `ApiError.details[]` on rejected submissions.
type OrderPreviewError struct {
	// Human-readable description of the error.
	Description string `json:"description" api:"required"`
	// Structured details for the error (stringified values), e.g. required and
	// available amounts, and `leg_index`/`leg_symbol` for multileg leg errors.
	Metadata map[string]string `json:"metadata" api:"required"`
	// Stable error code.
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Metadata    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrderPreviewError) RawJSON() string { return r.JSON.raw }
func (r *OrderPreviewError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Margin requirements and excess before and after the previewed order.
type OrderPreviewMarginDetails struct {
	// Initial margin excess.
	InitialMarginExcess OrderPreviewDelta `json:"initial_margin_excess" api:"required"`
	// Initial margin requirement.
	InitialMarginRequirement OrderPreviewDelta `json:"initial_margin_requirement" api:"required"`
	// Maintenance margin excess.
	MaintenanceMarginExcess OrderPreviewDelta `json:"maintenance_margin_excess" api:"required"`
	// Maintenance margin requirement.
	MaintenanceMarginRequirement OrderPreviewDelta `json:"maintenance_margin_requirement" api:"required"`
	// Overnight margin excess.
	OvernightMarginExcess OrderPreviewDelta `json:"overnight_margin_excess" api:"required"`
	// Overnight margin requirement.
	OvernightMarginRequirement OrderPreviewDelta `json:"overnight_margin_requirement" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InitialMarginExcess          respjson.Field
		InitialMarginRequirement     respjson.Field
		MaintenanceMarginExcess      respjson.Field
		MaintenanceMarginRequirement respjson.Field
		OvernightMarginExcess        respjson.Field
		OvernightMarginRequirement   respjson.Field
		ExtraFields                  map[string]respjson.Field
		raw                          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrderPreviewMarginDetails) RawJSON() string { return r.JSON.raw }
func (r *OrderPreviewMarginDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One instrument's position before and after the previewed order. Only the traded
// instruments appear; cash effects are carried by the monetary fields.
type OrderPreviewPosition struct {
	// The instrument's identifier.
	InstrumentID string `json:"instrument_id" api:"required" format:"uuid"`
	// Net position quantity before and after the order.
	Quantity OrderPreviewDelta `json:"quantity" api:"required"`
	// The instrument's symbol.
	Symbol string `json:"symbol" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InstrumentID respjson.Field
		Quantity     respjson.Field
		Symbol       respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrderPreviewPosition) RawJSON() string { return r.JSON.raw }
func (r *OrderPreviewPosition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Order status
type OrderStatus string

const (
	OrderStatusPendingNew      OrderStatus = "PENDING_NEW"
	OrderStatusQueued          OrderStatus = "QUEUED"
	OrderStatusPendingTrigger  OrderStatus = "PENDING_TRIGGER"
	OrderStatusNew             OrderStatus = "NEW"
	OrderStatusPartiallyFilled OrderStatus = "PARTIALLY_FILLED"
	OrderStatusFilled          OrderStatus = "FILLED"
	OrderStatusCanceled        OrderStatus = "CANCELED"
	OrderStatusRejected        OrderStatus = "REJECTED"
	OrderStatusExpired         OrderStatus = "EXPIRED"
	OrderStatusPendingCancel   OrderStatus = "PENDING_CANCEL"
	OrderStatusPendingReplace  OrderStatus = "PENDING_REPLACE"
	OrderStatusReplaced        OrderStatus = "REPLACED"
	OrderStatusDoneForDay      OrderStatus = "DONE_FOR_DAY"
	OrderStatusStopped         OrderStatus = "STOPPED"
	OrderStatusSuspended       OrderStatus = "SUSPENDED"
	OrderStatusCalculated      OrderStatus = "CALCULATED"
	OrderStatusOther           OrderStatus = "OTHER"
)

// OrderStrategyUnion contains all possible properties and values from
// [OrderStrategyType], [OrderStrategyObject], [OrderStrategyObject2],
// [OrderStrategyObject3].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type OrderStrategyUnion struct {
	Type    string    `json:"type"`
	EndAt   time.Time `json:"end_at"`
	StartAt time.Time `json:"start_at"`
	// This field is from variant [OrderStrategyObject3].
	Destination string `json:"destination"`
	JSON        struct {
		Type        respjson.Field
		EndAt       respjson.Field
		StartAt     respjson.Field
		Destination respjson.Field
		raw         string
	} `json:"-"`
}

func (u OrderStrategyUnion) AsOrderStrategyType() (v OrderStrategyType) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OrderStrategyUnion) AsOrderStrategyObject() (v OrderStrategyObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OrderStrategyUnion) AsOrderStrategyObject2() (v OrderStrategyObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OrderStrategyUnion) AsOrderStrategyObject3() (v OrderStrategyObject3) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u OrderStrategyUnion) RawJSON() string { return u.JSON.raw }

func (r *OrderStrategyUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this OrderStrategyUnion to a OrderStrategyUnionParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// OrderStrategyUnionParam.Overrides()
func (r OrderStrategyUnion) ToParam() OrderStrategyUnionParam {
	return param.Override[OrderStrategyUnionParam](json.RawMessage(r.RawJSON()))
}

// Smart Order Router. Routes the order to the best available venue(s).
type OrderStrategyType struct {
	// Execution strategy type.
	//
	// Any of "SOR".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrderStrategyType) RawJSON() string { return r.JSON.raw }
func (r *OrderStrategyType) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Volume-Weighted Average Price. Works the order to track the volume-weighted
// average price over the execution window.
type OrderStrategyObject struct {
	// Execution strategy type.
	//
	// Any of "VWAP".
	Type string `json:"type" api:"required"`
	// UTC timestamp (RFC 3339) by which to finish working the order. Defaults to
	// market close.
	EndAt time.Time `json:"end_at" format:"date-time"`
	// UTC timestamp (RFC 3339) at which to begin working the order. Defaults to the
	// time the order is received.
	StartAt time.Time `json:"start_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		EndAt       respjson.Field
		StartAt     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrderStrategyObject) RawJSON() string { return r.JSON.raw }
func (r *OrderStrategyObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Time-Weighted Average Price. Spreads execution evenly across the execution
// window.
type OrderStrategyObject2 struct {
	// Execution strategy type.
	//
	// Any of "TWAP".
	Type string `json:"type" api:"required"`
	// UTC timestamp (RFC 3339) by which to finish working the order. Defaults to
	// market close.
	EndAt time.Time `json:"end_at" format:"date-time"`
	// UTC timestamp (RFC 3339) at which to begin working the order. Defaults to the
	// time the order is received.
	StartAt time.Time `json:"start_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		EndAt       respjson.Field
		StartAt     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrderStrategyObject2) RawJSON() string { return r.JSON.raw }
func (r *OrderStrategyObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Direct Market Access. Routes the order straight to the named venue.
type OrderStrategyObject3 struct {
	// Venue code the order is routed to.
	Destination string `json:"destination" api:"required"`
	// Execution strategy type.
	//
	// Any of "DMA".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Destination respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrderStrategyObject3) RawJSON() string { return r.JSON.raw }
func (r *OrderStrategyObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func OrderStrategyParamOfOrderStrategyType(type_ string) OrderStrategyUnionParam {
	var variant OrderStrategyTypeParam
	variant.Type = type_
	return OrderStrategyUnionParam{OfOrderStrategyType: &variant}
}

func OrderStrategyParamOfOrderStrategyObject(type_ string) OrderStrategyUnionParam {
	var variant OrderStrategyObjectParam
	variant.Type = type_
	return OrderStrategyUnionParam{OfOrderStrategyObject: &variant}
}

func OrderStrategyParamOfOrderStrategyObject2(type_ string) OrderStrategyUnionParam {
	var variant OrderStrategyObject2Param
	variant.Type = type_
	return OrderStrategyUnionParam{OfOrderStrategyObject2: &variant}
}

func OrderStrategyParamOfOrderStrategyObject3(destination string, type_ string) OrderStrategyUnionParam {
	var variant OrderStrategyObject3Param
	variant.Destination = destination
	variant.Type = type_
	return OrderStrategyUnionParam{OfOrderStrategyObject3: &variant}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type OrderStrategyUnionParam struct {
	OfOrderStrategyType    *OrderStrategyTypeParam    `json:",omitzero,inline"`
	OfOrderStrategyObject  *OrderStrategyObjectParam  `json:",omitzero,inline"`
	OfOrderStrategyObject2 *OrderStrategyObject2Param `json:",omitzero,inline"`
	OfOrderStrategyObject3 *OrderStrategyObject3Param `json:",omitzero,inline"`
	paramUnion
}

func (u OrderStrategyUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfOrderStrategyType, u.OfOrderStrategyObject, u.OfOrderStrategyObject2, u.OfOrderStrategyObject3)
}
func (u *OrderStrategyUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Smart Order Router. Routes the order to the best available venue(s).
//
// The property Type is required.
type OrderStrategyTypeParam struct {
	// Execution strategy type.
	//
	// Any of "SOR".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r OrderStrategyTypeParam) MarshalJSON() (data []byte, err error) {
	type shadow OrderStrategyTypeParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OrderStrategyTypeParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[OrderStrategyTypeParam](
		"type", "SOR",
	)
}

// Volume-Weighted Average Price. Works the order to track the volume-weighted
// average price over the execution window.
//
// The property Type is required.
type OrderStrategyObjectParam struct {
	// Execution strategy type.
	//
	// Any of "VWAP".
	Type string `json:"type,omitzero" api:"required"`
	// UTC timestamp (RFC 3339) by which to finish working the order. Defaults to
	// market close.
	EndAt param.Opt[time.Time] `json:"end_at,omitzero" format:"date-time"`
	// UTC timestamp (RFC 3339) at which to begin working the order. Defaults to the
	// time the order is received.
	StartAt param.Opt[time.Time] `json:"start_at,omitzero" format:"date-time"`
	paramObj
}

func (r OrderStrategyObjectParam) MarshalJSON() (data []byte, err error) {
	type shadow OrderStrategyObjectParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OrderStrategyObjectParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[OrderStrategyObjectParam](
		"type", "VWAP",
	)
}

// Time-Weighted Average Price. Spreads execution evenly across the execution
// window.
//
// The property Type is required.
type OrderStrategyObject2Param struct {
	// Execution strategy type.
	//
	// Any of "TWAP".
	Type string `json:"type,omitzero" api:"required"`
	// UTC timestamp (RFC 3339) by which to finish working the order. Defaults to
	// market close.
	EndAt param.Opt[time.Time] `json:"end_at,omitzero" format:"date-time"`
	// UTC timestamp (RFC 3339) at which to begin working the order. Defaults to the
	// time the order is received.
	StartAt param.Opt[time.Time] `json:"start_at,omitzero" format:"date-time"`
	paramObj
}

func (r OrderStrategyObject2Param) MarshalJSON() (data []byte, err error) {
	type shadow OrderStrategyObject2Param
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OrderStrategyObject2Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[OrderStrategyObject2Param](
		"type", "TWAP",
	)
}

// Direct Market Access. Routes the order straight to the named venue.
//
// The properties Destination, Type are required.
type OrderStrategyObject3Param struct {
	// Venue code the order is routed to.
	Destination string `json:"destination" api:"required"`
	// Execution strategy type.
	//
	// Any of "DMA".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r OrderStrategyObject3Param) MarshalJSON() (data []byte, err error) {
	type shadow OrderStrategyObject3Param
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OrderStrategyObject3Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[OrderStrategyObject3Param](
		"type", "DMA",
	)
}

func OrderSubmissionRequestParamOfNewOrderMultilegRequest(legs []NewOrderMultilegLegRequestParam, orderType RequestOrderType, timeInForce RequestTimeInForce) OrderSubmissionRequestUnionParam {
	var variant NewOrderMultilegRequestParam
	variant.Legs = legs
	variant.OrderType = orderType
	variant.TimeInForce = timeInForce
	return OrderSubmissionRequestUnionParam{OfNewOrderMultilegRequest: &variant}
}

func OrderSubmissionRequestParamOfNewOrderOtoRequest[
	T NewOrderMultilegRequestParam | NewOrderRequestParam | NewOrderOtoRequestParam | NewOrderOcoRequestParam, T1 NewOrderMultilegRequestParam | NewOrderRequestParam | NewOrderOtoRequestParam | NewOrderOcoRequestParam,
](triggered T, triggering T1) OrderSubmissionRequestUnionParam {
	var variant NewOrderOtoRequestParam
	switch v := any(triggered).(type) {
	case NewOrderMultilegRequestParam:
		variant.Triggered.OfNewOrderMultilegRequest = &v
	case NewOrderRequestParam:
		variant.Triggered.OfNewOrderRequest = &v
	case NewOrderOtoRequestParam:
		variant.Triggered.OfNewOrderOtoRequest = &v
	case NewOrderOcoRequestParam:
		variant.Triggered.OfNewOrderOcoRequest = &v
	}
	switch v := any(triggering).(type) {
	case NewOrderMultilegRequestParam:
		variant.Triggering.OfNewOrderMultilegRequest = &v
	case NewOrderRequestParam:
		variant.Triggering.OfNewOrderRequest = &v
	case NewOrderOtoRequestParam:
		variant.Triggering.OfNewOrderOtoRequest = &v
	case NewOrderOcoRequestParam:
		variant.Triggering.OfNewOrderOcoRequest = &v
	}
	return OrderSubmissionRequestUnionParam{OfNewOrderOtoRequest: &variant}
}

func OrderSubmissionRequestParamOfNewOrderOcoRequest(oco []OrderSubmissionRequestUnionParam) OrderSubmissionRequestUnionParam {
	var variant NewOrderOcoRequestParam
	variant.Oco = oco
	return OrderSubmissionRequestUnionParam{OfNewOrderOcoRequest: &variant}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type OrderSubmissionRequestUnionParam struct {
	OfNewOrderMultilegRequest *NewOrderMultilegRequestParam `json:",omitzero,inline"`
	OfNewOrderRequest         *NewOrderRequestParam         `json:",omitzero,inline"`
	OfNewOrderOtoRequest      *NewOrderOtoRequestParam      `json:",omitzero,inline"`
	OfNewOrderOcoRequest      *NewOrderOcoRequestParam      `json:",omitzero,inline"`
	paramUnion
}

func (u OrderSubmissionRequestUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfNewOrderMultilegRequest, u.OfNewOrderRequest, u.OfNewOrderOtoRequest, u.OfNewOrderOcoRequest)
}
func (u *OrderSubmissionRequestUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Order type
type OrderType string

const (
	OrderTypeMarket            OrderType = "MARKET"
	OrderTypeLimit             OrderType = "LIMIT"
	OrderTypeStop              OrderType = "STOP"
	OrderTypeStopLimit         OrderType = "STOP_LIMIT"
	OrderTypeTrailingStop      OrderType = "TRAILING_STOP"
	OrderTypeTrailingStopLimit OrderType = "TRAILING_STOP_LIMIT"
	OrderTypeOther             OrderType = "OTHER"
)

// One-triggers-other (OTO) order response.
type OtoResponse struct {
	// The order submitted when the triggering order fills.
	Triggered ContingentOrderResponseUnion `json:"triggered" api:"required"`
	// The order that, once filled, triggers the second order.
	Triggering ContingentOrderResponseUnion `json:"triggering" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Triggered   respjson.Field
		Triggering  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OtoResponse) RawJSON() string { return r.JSON.raw }
func (r *OtoResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request to replace (modify) an existing order
//
// At least one field must be provided.
//
// A multileg replacement accepts only `quantity` and `limit_price`. Setting any
// other replace field returns HTTP 400. The engine rejects a multileg replacement
// until the leg fills match the strategy ratios.
type ReplaceOrderRequestParam struct {
	// New limit offset for trailing stop-limit orders (signed)
	LimitOffset param.Opt[string] `json:"limit_offset,omitzero"`
	// New limit price for the order
	LimitPrice param.Opt[string] `json:"limit_price,omitzero"`
	// New quantity for the order
	Quantity param.Opt[string] `json:"quantity,omitzero"`
	// New stop price for the order
	StopPrice param.Opt[string] `json:"stop_price,omitzero"`
	// New trailing offset for trailing orders
	TrailingOffset param.Opt[string] `json:"trailing_offset,omitzero"`
	// New trailing offset type (PRICE or BPS)
	//
	// Any of "PRICE", "BPS".
	TrailingOffsetType TrailingOffsetType `json:"trailing_offset_type,omitzero"`
	paramObj
}

func (r ReplaceOrderRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow ReplaceOrderRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ReplaceOrderRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Strict order-type enum for order submission/replacement requests.
type RequestOrderType string

const (
	RequestOrderTypeMarket            RequestOrderType = "MARKET"
	RequestOrderTypeLimit             RequestOrderType = "LIMIT"
	RequestOrderTypeStop              RequestOrderType = "STOP"
	RequestOrderTypeStopLimit         RequestOrderType = "STOP_LIMIT"
	RequestOrderTypeTrailingStop      RequestOrderType = "TRAILING_STOP"
	RequestOrderTypeTrailingStopLimit RequestOrderType = "TRAILING_STOP_LIMIT"
)

// Client-attested open/close intent for an order.
type RequestPositionEffect string

const (
	RequestPositionEffectOpen  RequestPositionEffect = "OPEN"
	RequestPositionEffectClose RequestPositionEffect = "CLOSE"
)

// Strict time-in-force enum for order submission requests.
type RequestTimeInForce string

const (
	RequestTimeInForceDay               RequestTimeInForce = "DAY"
	RequestTimeInForceGoodTillCancel    RequestTimeInForce = "GOOD_TILL_CANCEL"
	RequestTimeInForceImmediateOrCancel RequestTimeInForce = "IMMEDIATE_OR_CANCEL"
	RequestTimeInForceFillOrKill        RequestTimeInForce = "FILL_OR_KILL"
	RequestTimeInForceGoodTillDate      RequestTimeInForce = "GOOD_TILL_DATE"
	RequestTimeInForceAtOpen            RequestTimeInForce = "AT_OPEN"
	RequestTimeInForceAtClose           RequestTimeInForce = "AT_CLOSE"
)

type SecurityIdentifier = string

// Side of the order (BUY or SELL).
type Side string

const (
	SideBuy  Side = "BUY"
	SideSell Side = "SELL"
)

// Time in force
type TimeInForce string

const (
	TimeInForceDay               TimeInForce = "DAY"
	TimeInForceGoodTillCancel    TimeInForce = "GOOD_TILL_CANCEL"
	TimeInForceImmediateOrCancel TimeInForce = "IMMEDIATE_OR_CANCEL"
	TimeInForceFillOrKill        TimeInForce = "FILL_OR_KILL"
	TimeInForceGoodTillDate      TimeInForce = "GOOD_TILL_DATE"
	TimeInForceAtOpen            TimeInForce = "AT_OPEN"
	TimeInForceAtClose           TimeInForce = "AT_CLOSE"
	TimeInForceOther             TimeInForce = "OTHER"
)

// Trailing offset type for trailing stop orders.
type TrailingOffsetType string

const (
	TrailingOffsetTypePrice TrailingOffsetType = "PRICE"
	TrailingOffsetTypeBps   TrailingOffsetType = "BPS"
)

type V1OrderCancelAllOpenOrdersResponse struct {
	Data OrderList `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1OrderCancelAllOpenOrdersResponse) RawJSON() string { return r.JSON.raw }
func (r *V1OrderCancelAllOpenOrdersResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1OrderCancelOpenOrderResponse struct {
	// A trading order with its current state and execution details.
	//
	// This is the unified API representation of an order across its lifecycle,
	// combining data from execution reports, order status queries, and parent/child
	// tracking.
	Data Order `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1OrderCancelOpenOrderResponse) RawJSON() string { return r.JSON.raw }
func (r *V1OrderCancelOpenOrderResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1OrderGetExecutionsResponse struct {
	Data ExecutionList `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1OrderGetExecutionsResponse) RawJSON() string { return r.JSON.raw }
func (r *V1OrderGetExecutionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1OrderGetOrderByIDResponse struct {
	// A trading order with its current state and execution details.
	//
	// This is the unified API representation of an order across its lifecycle,
	// combining data from execution reports, order status queries, and parent/child
	// tracking.
	Data Order `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1OrderGetOrderByIDResponse) RawJSON() string { return r.JSON.raw }
func (r *V1OrderGetOrderByIDResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1OrderGetOrdersResponse struct {
	Data OrderList `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1OrderGetOrdersResponse) RawJSON() string { return r.JSON.raw }
func (r *V1OrderGetOrdersResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1OrderPreviewOrdersResponse struct {
	Data OrderPreviewEntryList `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1OrderPreviewOrdersResponse) RawJSON() string { return r.JSON.raw }
func (r *V1OrderPreviewOrdersResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1OrderReplaceOrderResponse struct {
	// A trading order with its current state and execution details.
	//
	// This is the unified API representation of an order across its lifecycle,
	// combining data from execution reports, order status queries, and parent/child
	// tracking.
	Data Order `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1OrderReplaceOrderResponse) RawJSON() string { return r.JSON.raw }
func (r *V1OrderReplaceOrderResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1OrderSubmitOrdersResponse struct {
	Data OrderList `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1OrderSubmitOrdersResponse) RawJSON() string { return r.JSON.raw }
func (r *V1OrderSubmitOrdersResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1OrderCancelAllOpenOrdersParams struct {
	// Comma-separated instrument IDs (UUID) or symbols (equity tickers or OSI option
	// symbols).
	InstrumentIDs []InstrumentIDOrSymbol `query:"instrument_ids,omitzero" json:"-"`
	// Filter by instrument type (e.g., COMMON_STOCK, OPTION)
	//
	// Any of "COMMON_STOCK", "INDEX", "OPTION", "CASH", "EVENT_CONTRACT".
	InstrumentType V1OrderCancelAllOpenOrdersParamsInstrumentType `query:"instrument_type,omitzero" json:"-"`
	// Filter by order side (BUY or SELL)
	//
	// Any of "BUY", "SELL".
	Side V1OrderCancelAllOpenOrdersParamsSide `query:"side,omitzero" json:"-"`
	// Filter by order type (e.g., MARKET, LIMIT)
	//
	// Any of "MARKET", "LIMIT", "STOP", "STOP_LIMIT", "TRAILING_STOP",
	// "TRAILING_STOP_LIMIT", "OTHER".
	Type V1OrderCancelAllOpenOrdersParamsType `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [V1OrderCancelAllOpenOrdersParams]'s query parameters as
// `url.Values`.
func (r V1OrderCancelAllOpenOrdersParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter by instrument type (e.g., COMMON_STOCK, OPTION)
type V1OrderCancelAllOpenOrdersParamsInstrumentType string

const (
	V1OrderCancelAllOpenOrdersParamsInstrumentTypeCommonStock   V1OrderCancelAllOpenOrdersParamsInstrumentType = "COMMON_STOCK"
	V1OrderCancelAllOpenOrdersParamsInstrumentTypeIndex         V1OrderCancelAllOpenOrdersParamsInstrumentType = "INDEX"
	V1OrderCancelAllOpenOrdersParamsInstrumentTypeOption        V1OrderCancelAllOpenOrdersParamsInstrumentType = "OPTION"
	V1OrderCancelAllOpenOrdersParamsInstrumentTypeCash          V1OrderCancelAllOpenOrdersParamsInstrumentType = "CASH"
	V1OrderCancelAllOpenOrdersParamsInstrumentTypeEventContract V1OrderCancelAllOpenOrdersParamsInstrumentType = "EVENT_CONTRACT"
)

// Filter by order side (BUY or SELL)
type V1OrderCancelAllOpenOrdersParamsSide string

const (
	V1OrderCancelAllOpenOrdersParamsSideBuy  V1OrderCancelAllOpenOrdersParamsSide = "BUY"
	V1OrderCancelAllOpenOrdersParamsSideSell V1OrderCancelAllOpenOrdersParamsSide = "SELL"
)

// Filter by order type (e.g., MARKET, LIMIT)
type V1OrderCancelAllOpenOrdersParamsType string

const (
	V1OrderCancelAllOpenOrdersParamsTypeMarket            V1OrderCancelAllOpenOrdersParamsType = "MARKET"
	V1OrderCancelAllOpenOrdersParamsTypeLimit             V1OrderCancelAllOpenOrdersParamsType = "LIMIT"
	V1OrderCancelAllOpenOrdersParamsTypeStop              V1OrderCancelAllOpenOrdersParamsType = "STOP"
	V1OrderCancelAllOpenOrdersParamsTypeStopLimit         V1OrderCancelAllOpenOrdersParamsType = "STOP_LIMIT"
	V1OrderCancelAllOpenOrdersParamsTypeTrailingStop      V1OrderCancelAllOpenOrdersParamsType = "TRAILING_STOP"
	V1OrderCancelAllOpenOrdersParamsTypeTrailingStopLimit V1OrderCancelAllOpenOrdersParamsType = "TRAILING_STOP_LIMIT"
	V1OrderCancelAllOpenOrdersParamsTypeOther             V1OrderCancelAllOpenOrdersParamsType = "OTHER"
)

type V1OrderCancelOpenOrderParams struct {
	AccountID int64 `path:"account_id" api:"required" json:"-"`
	paramObj
}

type V1OrderGetExecutionsParams struct {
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
	// Comma-separated instrument identifiers (UUIDs) or symbols (e.g. `AAPL`) to
	// filter by. When provided, only executions for any of the listed instruments are
	// returned.
	InstrumentIDs []string `query:"instrument_ids,omitzero" json:"-"`
	// Comma-separated order IDs to filter by. When provided, only executions belonging
	// to an order in this set are returned.
	OrderIDs []string `query:"order_ids,omitzero" json:"-"`
	// Comma-separated instrument IDs (UUID) or symbols (equity tickers or OSI option
	// symbols). Matches option fills whose resolved underlier is any of the given
	// instruments.
	UnderlyingInstrumentIDs []string `query:"underlying_instrument_ids,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [V1OrderGetExecutionsParams]'s query parameters as
// `url.Values`.
func (r V1OrderGetExecutionsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type V1OrderGetOrderByIDParams struct {
	AccountID int64 `path:"account_id" api:"required" json:"-"`
	paramObj
}

type V1OrderGetOrdersParams struct {
	// The start date and time for the query range, inclusive (ISO 8601 format)
	From param.Opt[time.Time] `query:"from,omitzero" format:"date-time" json:"-"`
	// Filter by whether the order is a multileg strategy. Omitted returns all orders;
	// true returns only multileg orders; false excludes them.
	IsMultiLeg param.Opt[bool] `query:"is_multi_leg,omitzero" json:"-"`
	// The number of items to return per page. Only used when page_token is not
	// provided. A value of 0 is rejected; a value above the maximum is treated as the
	// maximum.
	PageSize param.Opt[int64] `query:"page_size,omitzero" json:"-"`
	// Token for retrieving the next or previous page of results. Contains encoded
	// pagination state; when provided, page_size is ignored.
	PageToken param.Opt[string] `query:"page_token,omitzero" format:"byte" json:"-"`
	// Filter by symbol
	Symbol param.Opt[string] `query:"symbol,omitzero" json:"-"`
	// The end date and time for the query range, inclusive (ISO 8601 format)
	To param.Opt[time.Time] `query:"to,omitzero" format:"date-time" json:"-"`
	// Comma-separated instrument IDs (UUID) or symbols (equity tickers or OSI option
	// symbols).
	InstrumentIDs []InstrumentIDOrSymbol `query:"instrument_ids,omitzero" json:"-"`
	// Instrument type filter (e.g., COMMON_STOCK, OPTION)
	//
	// Any of "COMMON_STOCK", "INDEX", "OPTION", "CASH", "EVENT_CONTRACT".
	InstrumentType V1OrderGetOrdersParamsInstrumentType `query:"instrument_type,omitzero" json:"-"`
	// Comma-separated list of order identifiers. Each value may be an order's `id` or
	// its `client_order_id`; only orders matching one of the given identifiers are
	// returned.
	OrderIDs []string `query:"order_ids,omitzero" json:"-"`
	// Comma-separated order statuses to filter by
	//
	// Any of "PENDING_NEW", "QUEUED", "PENDING_TRIGGER", "NEW", "PARTIALLY_FILLED",
	// "FILLED", "CANCELED", "REJECTED", "EXPIRED", "PENDING_CANCEL",
	// "PENDING_REPLACE", "REPLACED", "DONE_FOR_DAY", "STOPPED", "SUSPENDED",
	// "CALCULATED", "OTHER".
	Status []string `query:"status,omitzero" json:"-"`
	// Comma-separated instrument IDs (UUID) or symbols (equity tickers or OSI option
	// symbols). Matches options orders whose resolved underlier is any of the given
	// instruments.
	UnderlyingInstrumentIDs []InstrumentIDOrSymbol          `query:"underlying_instrument_ids,omitzero" json:"-"`
	UpdatedAt               V1OrderGetOrdersParamsUpdatedAt `query:"updated_at,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [V1OrderGetOrdersParams]'s query parameters as `url.Values`.
func (r V1OrderGetOrdersParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Instrument type filter (e.g., COMMON_STOCK, OPTION)
type V1OrderGetOrdersParamsInstrumentType string

const (
	V1OrderGetOrdersParamsInstrumentTypeCommonStock   V1OrderGetOrdersParamsInstrumentType = "COMMON_STOCK"
	V1OrderGetOrdersParamsInstrumentTypeIndex         V1OrderGetOrdersParamsInstrumentType = "INDEX"
	V1OrderGetOrdersParamsInstrumentTypeOption        V1OrderGetOrdersParamsInstrumentType = "OPTION"
	V1OrderGetOrdersParamsInstrumentTypeCash          V1OrderGetOrdersParamsInstrumentType = "CASH"
	V1OrderGetOrdersParamsInstrumentTypeEventContract V1OrderGetOrdersParamsInstrumentType = "EVENT_CONTRACT"
)

type V1OrderGetOrdersParamsUpdatedAt struct {
	// Return only rows where `updated_at` is strictly after the given value. A bare
	// `YYYY-MM-DD` date expands to the end of that day (UTC), so this matches from the
	// start of the following day. See
	// [Range filters](https://docs.clearstreet.com/guides/api-fundamentals#range-filters)
	// for accepted formats, bare-date expansion, and combining bounds. Returns 400 if
	// the resulting range is inverted.
	Gt param.Opt[string] `query:"gt,omitzero" json:"-"`
	// Return only rows where `updated_at` is on or after the given value. A bare
	// `YYYY-MM-DD` date expands to the start of that day (UTC). See
	// [Range filters](https://docs.clearstreet.com/guides/api-fundamentals#range-filters)
	// for accepted formats, bare-date expansion, and combining bounds. Returns 400 if
	// the resulting range is inverted.
	Gte param.Opt[string] `query:"gte,omitzero" json:"-"`
	// Return only rows where `updated_at` is strictly before the given value. A bare
	// `YYYY-MM-DD` date expands to the start of that day (UTC). See
	// [Range filters](https://docs.clearstreet.com/guides/api-fundamentals#range-filters)
	// for accepted formats, bare-date expansion, and combining bounds. Returns 400 if
	// the resulting range is inverted.
	Lt param.Opt[string] `query:"lt,omitzero" json:"-"`
	// Return only rows where `updated_at` is on or before the given value. A bare
	// `YYYY-MM-DD` date expands to the end of that day (UTC), so this matches through
	// the end of that day. See
	// [Range filters](https://docs.clearstreet.com/guides/api-fundamentals#range-filters)
	// for accepted formats, bare-date expansion, and combining bounds. Returns 400 if
	// the resulting range is inverted.
	Lte param.Opt[string] `query:"lte,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [V1OrderGetOrdersParamsUpdatedAt]'s query parameters as
// `url.Values`.
func (r V1OrderGetOrdersParamsUpdatedAt) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type V1OrderPreviewOrdersParams struct {
	Preview []OrderSubmissionRequestUnionParam
	paramObj
}

func (r V1OrderPreviewOrdersParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Preview)
}
func (r *V1OrderPreviewOrdersParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1OrderReplaceOrderParams struct {
	AccountID int64 `path:"account_id" api:"required" json:"-"`
	// Request to replace (modify) an existing order
	//
	// At least one field must be provided.
	//
	// A multileg replacement accepts only `quantity` and `limit_price`. Setting any
	// other replace field returns HTTP 400. The engine rejects a multileg replacement
	// until the leg fills match the strategy ratios.
	ReplaceOrderRequest ReplaceOrderRequestParam
	paramObj
}

func (r V1OrderReplaceOrderParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.ReplaceOrderRequest)
}
func (r *V1OrderReplaceOrderParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1OrderSubmitOrdersParams struct {
	Orders []OrderSubmissionRequestUnionParam
	paramObj
}

func (r V1OrderSubmitOrdersParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Orders)
}
func (r *V1OrderSubmitOrdersParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
