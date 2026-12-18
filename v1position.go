// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package clearstreet

import (
	"context"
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

// View positions and manage position instructions.
//
// V1PositionService contains methods and other services that help with interacting
// with the clear-street API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewV1PositionService] method instead.
type V1PositionService struct {
	options []option.RequestOption
}

// NewV1PositionService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewV1PositionService(opts ...option.RequestOption) (r V1PositionService) {
	r = V1PositionService{}
	r.options = opts
	return
}

// Cancel an outstanding position instruction by its server-assigned `id`. Returns
// the updated instruction with status `CANCEL_REQUESTED`. The terminal `CANCELLED`
// or `CANCEL_FAILED` state arrives asynchronously and is observable via subsequent
// GETs.
//
// Only an `EXERCISE` can be cancelled. `DO_NOT_EXERCISE` and `CONTRARY_EXERCISE`
// instructions go to the clearing house as soon as they are submitted and are
// final; cancelling one is rejected with reason `CANCEL_NOT_PERMITTED`.
func (r *V1PositionService) CancelPositionInstruction(ctx context.Context, instructionID string, body V1PositionCancelPositionInstructionParams, opts ...option.RequestOption) (res *V1PositionCancelPositionInstructionResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if instructionID == "" {
		err = errors.New("missing required instruction_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/accounts/%v/positions/instructions/%s", body.AccountID, instructionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Delete a position within an account for an instrument.
//
// Retrieves orders generated to close the position.
func (r *V1PositionService) ClosePosition(ctx context.Context, instrumentID InstrumentIDOrSymbol, params V1PositionClosePositionParams, opts ...option.RequestOption) (res *V1PositionClosePositionResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if instrumentID == "" {
		err = errors.New("missing required instrument_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/accounts/%v/positions/%s", params.AccountID, url.PathEscape(instrumentID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, params, &res, opts...)
	return res, err
}

// Delete all positions within an account.
//
// Closes all positions for the specified trading account.
func (r *V1PositionService) ClosePositions(ctx context.Context, accountID int64, body V1PositionClosePositionsParams, opts ...option.RequestOption) (res *V1PositionClosePositionsResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := fmt.Sprintf("v1/accounts/%v/positions", accountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// Returns the current lifecycle state of the account's position instructions.
// Optionally filter by a specific contract.
//
// Note: instructions that fail pre-acceptance validation on `POST` — duplicates,
// `DO_NOT_EXERCISE` / `CONTRARY_EXERCISE` on a non-expiry day, insufficient
// position, or an unresolvable instrument — are rejected (with `status = REJECTED`
// and a `rejection_reason`) without being persisted, so they surface only in the
// `POST` response and never appear in this list.
func (r *V1PositionService) GetPositionInstructions(ctx context.Context, accountID int64, query V1PositionGetPositionInstructionsParams, opts ...option.RequestOption) (res *V1PositionGetPositionInstructionsResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := fmt.Sprintf("v1/accounts/%v/positions/instructions", accountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Retrieves all positions for the specified trading account.
func (r *V1PositionService) GetPositions(ctx context.Context, accountID int64, query V1PositionGetPositionsParams, opts ...option.RequestOption) (res *V1PositionGetPositionsResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := fmt.Sprintf("v1/accounts/%v/positions", accountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Submit one or more position instructions (Exercise, Do-Not-Exercise, Contrary
// Exercise Advice) against the account.
//
// Batch semantics:
//
//   - **All rows accepted** → `200 OK`. Every row is in `data` with `status = SENT`.
//   - **Partial success** → `207 Multi-Status`. `data` contains every row; rejected
//     rows carry `status = REJECTED` and `rejection_reason`. The top-level `error`
//     summarizes the batch failure.
//   - **All rows rejected** → `4xx`/`5xx`. The HTTP status reflects the aggregate
//     cause: `409` when every row was a duplicate, `400` for validation failures
//     like DNE/CEA on a non-expiry day, `503` if the clearing service is
//     unavailable. `data` still contains every row carrying `status = REJECTED` and
//     `rejection_reason` so callers can attribute failures by
//     `client_instruction_id`; the top-level `error` summarizes the batch.
func (r *V1PositionService) SubmitPositionInstructions(ctx context.Context, accountID int64, body V1PositionSubmitPositionInstructionsParams, opts ...option.RequestOption) (res *V1PositionSubmitPositionInstructionsResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := fmt.Sprintf("v1/accounts/%v/positions/instructions", accountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type ClosePositionRequestParam struct {
	// Whether to cancel existing open orders for the position before submitting
	// closing orders.
	CancelOrders param.Opt[bool] `json:"cancel_orders,omitzero"`
	paramObj
}

func (r ClosePositionRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow ClosePositionRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ClosePositionRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Represents a holding of a particular instrument in an account
type Position struct {
	// The account this position belongs to
	AccountID int64 `json:"account_id" api:"required"`
	// The quantity of a position that is free to be operated on.
	AvailableQuantity string `json:"available_quantity" api:"required"`
	// Unique instrument identifier
	InstrumentID string `json:"instrument_id" api:"required" format:"uuid"`
	// Type of security
	//
	// Any of "COMMON_STOCK", "INDEX", "OPTION", "CASH", "EVENT_CONTRACT".
	InstrumentType SecurityType `json:"instrument_type" api:"required"`
	// The current market value of the position
	MarketValue string `json:"market_value" api:"required"`
	// The type of position
	//
	// Any of "LONG", "SHORT".
	PositionType PositionType `json:"position_type" api:"required"`
	// The number of shares or contracts. Can be positive (long) or negative (short)
	Quantity string `json:"quantity" api:"required"`
	// The trading symbol for the instrument
	Symbol string `json:"symbol" api:"required"`
	// The average price paid per share or contract for this position When a
	// null/undefined value is observed, it indicates that there is no available data.
	AvgPrice string `json:"avg_price" api:"nullable"`
	// The closing price used to value the position for the last trading day When a
	// null/undefined value is observed, it indicates that there is no available data.
	ClosingPrice string `json:"closing_price" api:"nullable"`
	// The market date associated with `closing_price` When a null/undefined value is
	// observed, it indicates that there is no available data.
	ClosingPriceDate time.Time `json:"closing_price_date" api:"nullable" format:"date"`
	// The total cost basis for this position When a null/undefined value is observed,
	// it indicates that there is no available data.
	CostBasis string `json:"cost_basis" api:"nullable"`
	// The realized profit or loss for this position for the current day When a
	// null/undefined value is observed, it indicates that there is no available data.
	DailyRealizedPnl string `json:"daily_realized_pnl" api:"nullable"`
	// The unrealized profit or loss for this position relative to the previous close
	// When a null/undefined value is observed, it indicates that there is no available
	// data.
	DailyUnrealizedPnl string `json:"daily_unrealized_pnl" api:"nullable"`
	// The unrealized profit/loss for the position for the current day, expressed as a
	// percentage of the baseline value (range: 0-100). When a null/undefined value is
	// observed, it indicates that there is no available data.
	DailyUnrealizedPnlPct string `json:"daily_unrealized_pnl_pct" api:"nullable"`
	// > **Alpha** — this field is experimental and may change or be removed at any
	// > time.
	//
	// Event code of an event contract position; absent for other instrument types.
	// When a null/undefined value is observed, it indicates it does not apply.
	EventCode string `json:"event_code" api:"nullable"`
	// The current market price of the instrument When a null/undefined value is
	// observed, it indicates that there is no available data.
	InstrumentPrice string `json:"instrument_price" api:"nullable"`
	// > **Alpha** — this field is experimental and may change or be removed at any
	// > time.
	//
	// Series code of an event contract position; absent for other instrument types.
	// When a null/undefined value is observed, it indicates it does not apply.
	SeriesCode string `json:"series_code" api:"nullable"`
	// Identifier of the underlying instrument, when available When a null/undefined
	// value is observed, it indicates it does not apply.
	UnderlyingInstrumentID string `json:"underlying_instrument_id" api:"nullable" format:"uuid"`
	// Type of the underlying instrument, alongside `underlying_instrument_id` When a
	// null/undefined value is observed, it indicates it does not apply.
	//
	// Any of "COMMON_STOCK", "INDEX", "OPTION", "CASH", "EVENT_CONTRACT".
	UnderlyingInstrumentType SecurityType `json:"underlying_instrument_type" api:"nullable"`
	// The total unrealized profit or loss for this position based on current market
	// value When a null/undefined value is observed, it indicates that there is no
	// available data.
	UnrealizedPnl string `json:"unrealized_pnl" api:"nullable"`
	// The unrealized profit/loss for the position, expressed as a percentage of the
	// position's cost basis (range: 0-100). When a null/undefined value is observed,
	// it indicates that there is no available data.
	UnrealizedPnlPct string `json:"unrealized_pnl_pct" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AccountID                respjson.Field
		AvailableQuantity        respjson.Field
		InstrumentID             respjson.Field
		InstrumentType           respjson.Field
		MarketValue              respjson.Field
		PositionType             respjson.Field
		Quantity                 respjson.Field
		Symbol                   respjson.Field
		AvgPrice                 respjson.Field
		ClosingPrice             respjson.Field
		ClosingPriceDate         respjson.Field
		CostBasis                respjson.Field
		DailyRealizedPnl         respjson.Field
		DailyUnrealizedPnl       respjson.Field
		DailyUnrealizedPnlPct    respjson.Field
		EventCode                respjson.Field
		InstrumentPrice          respjson.Field
		SeriesCode               respjson.Field
		UnderlyingInstrumentID   respjson.Field
		UnderlyingInstrumentType respjson.Field
		UnrealizedPnl            respjson.Field
		UnrealizedPnlPct         respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Position) RawJSON() string { return r.JSON.raw }
func (r *Position) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A position instruction and its current lifecycle state.
type PositionInstruction struct {
	// Server-assigned id. Used as the path parameter on cancel.
	ID string `json:"id" api:"required" format:"uuid"`
	// Account the instruction belongs to.
	AccountID int64 `json:"account_id" api:"required"`
	// Caller-supplied reference echoed from the submit request; the server-assigned
	// fallback when none was supplied. Not required to be unique; address the
	// instruction by `id`.
	ClientInstructionID string `json:"client_instruction_id" api:"required"`
	// The action this instruction requests.
	//
	// Any of "EXERCISE", "DO_NOT_EXERCISE", "CONTRARY_EXERCISE".
	InstructionType PositionInstructionType `json:"instruction_type" api:"required"`
	// Identifier of the options contract this instruction acts on.
	InstrumentID string `json:"instrument_id" api:"required" format:"uuid"`
	// Number of contracts included in the instruction.
	Quantity string `json:"quantity" api:"required"`
	// Current lifecycle status.
	//
	// Any of "SENT", "ACCEPTED", "REJECTED", "CANCEL_REQUESTED", "CANCELLED",
	// "CANCEL_FAILED", "UNKNOWN".
	Status PositionInstructionStatus `json:"status" api:"required"`
	// Options symbol (OSI) for display.
	Symbol string `json:"symbol" api:"required"`
	// Number of contracts accepted by the clearing venue. Populated once the
	// instruction reaches `ACCEPTED`. When a null/undefined value is observed, it
	// indicates that there is no available data.
	AcceptedQuantity string `json:"accepted_quantity" api:"nullable"`
	// When the instruction was first accepted by the service. When a null/undefined
	// value is observed, it indicates that there is no available data.
	CreatedAt time.Time `json:"created_at" api:"nullable" format:"date-time"`
	// Machine-readable counterpart to `rejection_reason`: a stable reason code,
	// human-readable `description`, and params, present on every rejected row — on
	// submit, cancel, get, and list alike. Branch on `rejection.reason` and read
	// `rejection.description` instead of the top-level `rejection_reason`. When a
	// null/undefined value is observed, it indicates it does not apply.
	Rejection PositionInstructionRejection `json:"rejection" api:"nullable"`
	// Human-readable explanation populated on any non-success terminal status —
	// `REJECTED` or `CANCEL_FAILED`. On a `207 Multi-Status` batch submit the
	// top-level `error` field summarizes the batch; per-row detail continues to live
	// here. When a null/undefined value is observed, it indicates it does not apply.
	RejectionReason string `json:"rejection_reason" api:"nullable"`
	// Identifier of the underlying instrument, when available. When a null/undefined
	// value is observed, it indicates it does not apply.
	UnderlyingInstrumentID string `json:"underlying_instrument_id" api:"nullable" format:"uuid"`
	// When the instruction's lifecycle state last changed. When a null/undefined value
	// is observed, it indicates that there is no available data.
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                     respjson.Field
		AccountID              respjson.Field
		ClientInstructionID    respjson.Field
		InstructionType        respjson.Field
		InstrumentID           respjson.Field
		Quantity               respjson.Field
		Status                 respjson.Field
		Symbol                 respjson.Field
		AcceptedQuantity       respjson.Field
		CreatedAt              respjson.Field
		Rejection              respjson.Field
		RejectionReason        respjson.Field
		UnderlyingInstrumentID respjson.Field
		UpdatedAt              respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PositionInstruction) RawJSON() string { return r.JSON.raw }
func (r *PositionInstruction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PositionInstructionList []PositionInstruction

// Machine-readable detail for a rejected position instruction.
//
// Present on every rejected row, across the full lifecycle — submit, cancel, get,
// and list. Branch on `reason` for programmatic handling and template your own
// copy from `metadata`, or show `description` directly.
type PositionInstructionRejection struct {
	// Human-readable explanation of the rejection. Duplicates the top-level
	// `rejection_reason`; prefer this field.
	Description string `json:"description" api:"required"`
	// Namespacing domain of the `reason` code — `com.clearstreet.oems.exercise` for
	// reasons OEMS validates, `com.clearstreet.oems.clearing` for clearing-owned
	// reasons.
	Domain string `json:"domain" api:"required"`
	// Reason-specific parameters as a string→string map. Which keys are present
	// depends on `reason`:
	//
	// - `INSUFFICIENT_POSITION` → `available`, `requested`
	// - `DNE_NOT_ON_EXPIRY` / `CEA_NOT_ON_EXPIRY` → `expiry`, `business_date`
	// - `EXERCISE_PAST_CUTOFF` → `cutoff_time`
	// - `DUPLICATE_INSTRUCTION` → `existing_id`
	//
	// Empty for reasons that carry no parameters. New keys may be added over time, so
	// treat unknown keys leniently.
	Metadata map[string]string `json:"metadata" api:"required"`
	// Stable, machine-readable reason code, e.g. `DNE_NOT_ON_EXPIRY`,
	// `INSUFFICIENT_POSITION`, `OPTIONS_LEVEL_EXCEEDED`, `EXERCISE_PAST_CUTOFF`.
	Reason string `json:"reason" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Domain      respjson.Field
		Metadata    respjson.Field
		Reason      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PositionInstructionRejection) RawJSON() string { return r.JSON.raw }
func (r *PositionInstructionRejection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lifecycle status of a position instruction.
//
//   - `SENT`: accepted and submitted to the clearing venue.
//   - `ACCEPTED`: terminal — accepted by the clearing venue.
//   - `REJECTED`: terminal rejection; `rejection_reason` carries the detail. Covers
//     both venue-reported rejections and rejections raised before the instruction
//     reached the clearing venue (e.g. a duplicate of a live instruction,
//     `DO_NOT_EXERCISE` / `CONTRARY_EXERCISE` submitted on a non-expiry day,
//     insufficient position, or an instrument that does not resolve).
//   - `CANCEL_REQUESTED`: cancel accepted; final cancel state pending.
//   - `CANCELLED`: terminal — cancel completed.
//   - `CANCEL_FAILED`: cancel could not be completed; operator attention required.
//     `rejection_reason` carries the detail.
//   - `UNKNOWN`: status could not be determined.
type PositionInstructionStatus string

const (
	PositionInstructionStatusSent            PositionInstructionStatus = "SENT"
	PositionInstructionStatusAccepted        PositionInstructionStatus = "ACCEPTED"
	PositionInstructionStatusRejected        PositionInstructionStatus = "REJECTED"
	PositionInstructionStatusCancelRequested PositionInstructionStatus = "CANCEL_REQUESTED"
	PositionInstructionStatusCancelled       PositionInstructionStatus = "CANCELLED"
	PositionInstructionStatusCancelFailed    PositionInstructionStatus = "CANCEL_FAILED"
	PositionInstructionStatusUnknown         PositionInstructionStatus = "UNKNOWN"
)

// A position instruction to submit.
//
// Use `DELETE /accounts/{account_id}/positions/instructions/{instruction_id}` to
// cancel an outstanding instruction.
//
// The properties InstructionType, InstrumentID, Quantity are required.
type PositionInstructionSubmissionRequestParam struct {
	// The action to take.
	//
	// Any of "EXERCISE", "DO_NOT_EXERCISE", "CONTRARY_EXERCISE".
	InstructionType PositionInstructionType `json:"instruction_type,omitzero" api:"required"`
	// Identifier of the options contract to act on. Unknown ids return 404.
	InstrumentID string `json:"instrument_id" api:"required" format:"uuid"`
	// Number of contracts to include in the instruction.
	Quantity string `json:"quantity" api:"required"`
	// Caller-supplied reference, echoed on the response; the server generates one when
	// omitted. Not required to be unique and never used to address the instruction:
	// cancel and look it up by the server-assigned `id`. Resubmitting an instruction
	// that is still live for the same contract, instruction type and business day is
	// rejected with `DUPLICATE_INSTRUCTION`, whose `existing_id` is the live
	// instruction's `id`.
	ClientInstructionID param.Opt[string] `json:"client_instruction_id,omitzero"`
	paramObj
}

func (r PositionInstructionSubmissionRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow PositionInstructionSubmissionRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PositionInstructionSubmissionRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The action to take against an options position.
type PositionInstructionType string

const (
	PositionInstructionTypeExercise         PositionInstructionType = "EXERCISE"
	PositionInstructionTypeDoNotExercise    PositionInstructionType = "DO_NOT_EXERCISE"
	PositionInstructionTypeContraryExercise PositionInstructionType = "CONTRARY_EXERCISE"
)

type PositionList []Position

// Position type classification
type PositionType string

const (
	PositionTypeLong  PositionType = "LONG"
	PositionTypeShort PositionType = "SHORT"
)

type V1PositionCancelPositionInstructionResponse struct {
	// A position instruction and its current lifecycle state.
	Data PositionInstruction `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1PositionCancelPositionInstructionResponse) RawJSON() string { return r.JSON.raw }
func (r *V1PositionCancelPositionInstructionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1PositionClosePositionResponse struct {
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
func (r V1PositionClosePositionResponse) RawJSON() string { return r.JSON.raw }
func (r *V1PositionClosePositionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1PositionClosePositionsResponse struct {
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
func (r V1PositionClosePositionsResponse) RawJSON() string { return r.JSON.raw }
func (r *V1PositionClosePositionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1PositionGetPositionInstructionsResponse struct {
	Data PositionInstructionList `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1PositionGetPositionInstructionsResponse) RawJSON() string { return r.JSON.raw }
func (r *V1PositionGetPositionInstructionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1PositionGetPositionsResponse struct {
	Data PositionList `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1PositionGetPositionsResponse) RawJSON() string { return r.JSON.raw }
func (r *V1PositionGetPositionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1PositionSubmitPositionInstructionsResponse struct {
	Data PositionInstructionList `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1PositionSubmitPositionInstructionsResponse) RawJSON() string { return r.JSON.raw }
func (r *V1PositionSubmitPositionInstructionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1PositionCancelPositionInstructionParams struct {
	AccountID int64 `path:"account_id" api:"required" json:"-"`
	paramObj
}

type V1PositionClosePositionParams struct {
	AccountID            int64 `path:"account_id" api:"required" json:"-"`
	ClosePositionRequest ClosePositionRequestParam
	paramObj
}

func (r V1PositionClosePositionParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.ClosePositionRequest)
}
func (r *V1PositionClosePositionParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1PositionClosePositionsParams struct {
	ClosePositionRequest ClosePositionRequestParam
	paramObj
}

func (r V1PositionClosePositionsParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.ClosePositionRequest)
}
func (r *V1PositionClosePositionsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1PositionGetPositionInstructionsParams struct {
	// Limit results to a single contract. Instrument ID (UUID) or symbol (equity
	// ticker or OSI option symbol).
	InstrumentID param.Opt[InstrumentIDOrSymbol] `query:"instrument_id,omitzero" json:"-"`
	// Limit results to instructions whose contract has this underlier. Instrument ID
	// (UUID) or symbol (equity ticker or OSI option symbol). Combined with
	// `instrument_id` as a logical AND when both are supplied.
	UnderlyingInstrumentID param.Opt[InstrumentIDOrSymbol] `query:"underlying_instrument_id,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [V1PositionGetPositionInstructionsParams]'s query parameters
// as `url.Values`.
func (r V1PositionGetPositionInstructionsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type V1PositionGetPositionsParams struct {
	// The number of items to return per page. Only used when page_token is not
	// provided. A value of 0 is rejected; a value above the maximum is treated as the
	// maximum.
	PageSize param.Opt[int64] `query:"page_size,omitzero" json:"-"`
	// Token for retrieving the next or previous page of results. Contains encoded
	// pagination state; when provided, page_size is ignored.
	PageToken param.Opt[string] `query:"page_token,omitzero" format:"byte" json:"-"`
	// > **Alpha** — this parameter is experimental and may change or be removed at any
	// > time.
	//
	// Comma-separated event codes. Returns only event contract positions in these
	// events, or in the series in `series_codes`. Matched case-insensitively; unknown
	// codes match nothing.
	EventCodes []string `query:"event_codes,omitzero" json:"-"`
	// Comma-separated instrument identifiers
	InstrumentIDs []string `query:"instrument_ids,omitzero" format:"uuid" json:"-"`
	// Instrument type filter (e.g., COMMON_STOCK, OPTION)
	//
	// Any of "COMMON_STOCK", "INDEX", "OPTION", "CASH", "EVENT_CONTRACT".
	InstrumentType V1PositionGetPositionsParamsInstrumentType `query:"instrument_type,omitzero" json:"-"`
	// > **Alpha** — this parameter is experimental and may change or be removed at any
	// > time.
	//
	// Comma-separated series codes. Returns only event contract positions in these
	// series, or in the events in `event_codes`. Matched case-insensitively; unknown
	// codes match nothing.
	SeriesCodes []string `query:"series_codes,omitzero" json:"-"`
	// Field to sort by
	//
	// Any of "SYMBOL", "INSTRUMENT_TYPE", "QUANTITY", "MARKET_VALUE", "POSITION_TYPE",
	// "UNREALIZED_PNL", "DAILY_UNREALIZED_PNL", "DAILY_REALIZED_PNL".
	SortBy V1PositionGetPositionsParamsSortBy `query:"sort_by,omitzero" json:"-"`
	// Sort direction
	//
	// Any of "ASC", "DESC".
	SortDirection V1PositionGetPositionsParamsSortDirection `query:"sort_direction,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [V1PositionGetPositionsParams]'s query parameters as
// `url.Values`.
func (r V1PositionGetPositionsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Instrument type filter (e.g., COMMON_STOCK, OPTION)
type V1PositionGetPositionsParamsInstrumentType string

const (
	V1PositionGetPositionsParamsInstrumentTypeCommonStock   V1PositionGetPositionsParamsInstrumentType = "COMMON_STOCK"
	V1PositionGetPositionsParamsInstrumentTypeIndex         V1PositionGetPositionsParamsInstrumentType = "INDEX"
	V1PositionGetPositionsParamsInstrumentTypeOption        V1PositionGetPositionsParamsInstrumentType = "OPTION"
	V1PositionGetPositionsParamsInstrumentTypeCash          V1PositionGetPositionsParamsInstrumentType = "CASH"
	V1PositionGetPositionsParamsInstrumentTypeEventContract V1PositionGetPositionsParamsInstrumentType = "EVENT_CONTRACT"
)

// Field to sort by
type V1PositionGetPositionsParamsSortBy string

const (
	V1PositionGetPositionsParamsSortBySymbol             V1PositionGetPositionsParamsSortBy = "SYMBOL"
	V1PositionGetPositionsParamsSortByInstrumentType     V1PositionGetPositionsParamsSortBy = "INSTRUMENT_TYPE"
	V1PositionGetPositionsParamsSortByQuantity           V1PositionGetPositionsParamsSortBy = "QUANTITY"
	V1PositionGetPositionsParamsSortByMarketValue        V1PositionGetPositionsParamsSortBy = "MARKET_VALUE"
	V1PositionGetPositionsParamsSortByPositionType       V1PositionGetPositionsParamsSortBy = "POSITION_TYPE"
	V1PositionGetPositionsParamsSortByUnrealizedPnl      V1PositionGetPositionsParamsSortBy = "UNREALIZED_PNL"
	V1PositionGetPositionsParamsSortByDailyUnrealizedPnl V1PositionGetPositionsParamsSortBy = "DAILY_UNREALIZED_PNL"
	V1PositionGetPositionsParamsSortByDailyRealizedPnl   V1PositionGetPositionsParamsSortBy = "DAILY_REALIZED_PNL"
)

// Sort direction
type V1PositionGetPositionsParamsSortDirection string

const (
	V1PositionGetPositionsParamsSortDirectionAsc  V1PositionGetPositionsParamsSortDirection = "ASC"
	V1PositionGetPositionsParamsSortDirectionDesc V1PositionGetPositionsParamsSortDirection = "DESC"
)

type V1PositionSubmitPositionInstructionsParams struct {
	Instructions []PositionInstructionSubmissionRequestParam
	paramObj
}

func (r V1PositionSubmitPositionInstructionsParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Instructions)
}
func (r *V1PositionSubmitPositionInstructionsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
