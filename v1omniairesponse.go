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

	"github.com/clear-street/clear-street-go/internal/apijson"
	"github.com/clear-street/clear-street-go/internal/apiquery"
	"github.com/clear-street/clear-street-go/internal/requestconfig"
	"github.com/clear-street/clear-street-go/option"
	"github.com/clear-street/clear-street-go/packages/param"
	"github.com/clear-street/clear-street-go/packages/respjson"
	"github.com/clear-street/clear-street-go/shared"
)

// Thread-centric AI assistant for conversational trading. Create threads to start
// conversations, poll response objects for in-progress output, and read finalized
// messages from thread history. Thread/message/response endpoints require an
// explicit account_id. Entitlement endpoints are caller-scoped and use
// account_ids.
//
// V1OmniAIResponseService contains methods and other services that help with
// interacting with the clear-street API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewV1OmniAIResponseService] method instead.
type V1OmniAIResponseService struct {
	options []option.RequestOption
}

// NewV1OmniAIResponseService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewV1OmniAIResponseService(opts ...option.RequestOption) (r V1OmniAIResponseService) {
	r = V1OmniAIResponseService{}
	r.options = opts
	return
}

// Cancel a queued or running response. Canceling a running response (Stop) also
// cancels every queued response in the thread that answers a user message.
// Canceling a queued response (withdraw) cancels only that response; the running
// response and other queued responses continue. Cancellation is idempotent after
// the response becomes terminal. Each canceled response still produces a finalized
// assistant message with outcome `canceled` in the thread history. Canceling a
// response that ended `steered` or `merged` follows its `continued_in_response_id`
// and stops the response that continues its work, with the same effect as Stop.
//
// Authorization uses the linked account before any cancellation.
func (r *V1OmniAIResponseService) CancelResponse(ctx context.Context, responseID string, body V1OmniAIResponseCancelResponseParams, opts ...option.RequestOption) (res *V1OmniAIResponseCancelResponseResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if responseID == "" {
		err = errors.New("missing required response_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/omni-ai/responses/%s", responseID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// Poll the current snapshot of an in-progress or completed assistant response.
// While its status is `queued` or `running`, content may be partial and include
// thinking parts. Continue polling until it becomes `succeeded`, `failed`,
// `canceled`, `steered`, or `merged`. Treat an unknown status as terminal. On
// `steered` or `merged`, poll the response in `continued_in_response_id` at once:
// it continues the work.
//
// Once terminal, the finalized message is available through
// `GET /omni-ai/threads/{thread_id}/messages`; refresh messages when a response
// ends. Authorization uses the current parent thread account, including for
// responses created before the account link.
func (r *V1OmniAIResponseService) GetResponseByID(ctx context.Context, responseID string, query V1OmniAIResponseGetResponseByIDParams, opts ...option.RequestOption) (res *V1OmniAIResponseGetResponseByIDResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if responseID == "" {
		err = errors.New("missing required response_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/omni-ai/responses/%s", responseID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type CancelResponsePayload struct {
	Canceled bool `json:"canceled" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Canceled    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CancelResponsePayload) RawJSON() string { return r.JSON.raw }
func (r *CancelResponsePayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Shared sanitized error payload.
type ErrorStatus struct {
	// `FAILED`, or `execution_interrupted` when Omni lost the worker running the
	// response; partial content is kept; send the message again.
	Code    string `json:"code" api:"required"`
	Message string `json:"message" api:"required"`
	// When a null/undefined value is observed, it indicates it does not apply.
	Details any `json:"details" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		Details     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ErrorStatus) RawJSON() string { return r.JSON.raw }
func (r *ErrorStatus) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Dynamic pollable response.
type Response struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// Dynamic lifecycle status for a pollable response.
	//
	// `succeeded`, `failed`, `canceled`, `steered` and `merged` are terminal.
	// `steered`: the response ended as written because the user sent a newer message,
	// and a later response in the thread continues the work. `merged`: the response
	// ended without text, and a later response answers its message. Treat an unknown
	// status as terminal.
	//
	// Any of "queued", "running", "succeeded", "failed", "canceled", "steered",
	// "merged".
	Status   ResponseStatus `json:"status" api:"required"`
	ThreadID string         `json:"thread_id" api:"required" format:"uuid"`
	// When a null/undefined value is observed, it indicates that there is no available
	// data.
	Content ResponseContent `json:"content" api:"nullable"`
	// The response that continues the work of this response. Present only when
	// `status` is `steered` or `merged`. Follow it to keep showing the answer. To stop
	// that work, cancel it, or cancel this response: the server follows the link. When
	// a null/undefined value is observed, it indicates it does not apply.
	ContinuedInResponseID string `json:"continued_in_response_id" api:"nullable" format:"uuid"`
	// When a null/undefined value is observed, it indicates it does not apply.
	Error ErrorStatus `json:"error" api:"nullable"`
	// When a null/undefined value is observed, it indicates it does not apply.
	OutputMessageID string `json:"output_message_id" api:"nullable" format:"uuid"`
	// The `seq` the output message has in the thread's message list. Present once the
	// output message exists. Omitted while the response is `queued`. Use it to place a
	// response that is still in progress among the listed messages. When a
	// null/undefined value is observed, it indicates it does not apply.
	OutputMessageSeq int64 `json:"output_message_seq" api:"nullable"`
	// The user message this response answers. Omitted when the response presents a
	// background result, such as a subagent's report, and answers no user message; its
	// output message then appears in the thread without a preceding request. When a
	// null/undefined value is observed, it indicates it does not apply.
	UserMessageID string `json:"user_message_id" api:"nullable" format:"uuid"`
	// The `seq` the user message has in the thread's message list. Present exactly
	// when `user_message_id` is present. Use it to place the sent prompt among the
	// listed messages before a list refresh includes it. When a null/undefined value
	// is observed, it indicates it does not apply.
	UserMessageSeq int64 `json:"user_message_seq" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		Status                respjson.Field
		ThreadID              respjson.Field
		Content               respjson.Field
		ContinuedInResponseID respjson.Field
		Error                 respjson.Field
		OutputMessageID       respjson.Field
		OutputMessageSeq      respjson.Field
		UserMessageID         respjson.Field
		UserMessageSeq        respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Response) RawJSON() string { return r.JSON.raw }
func (r *Response) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Dynamic response content container. May include thinking parts.
type ResponseContent struct {
	Parts []ResponseContentPartUnion `json:"parts" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Parts       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ResponseContent) RawJSON() string { return r.JSON.raw }
func (r *ResponseContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ResponseContentPartUnion contains all possible properties and values from
// [ResponseContentPartContentPartText], [ResponseContentPartContentPartThinking],
// [ResponseContentPartContentPartStructuredAction],
// [ResponseContentPartContentPartChart], [ResponseContentPartContentPartUi],
// [ResponseContentPartContentPartSuggestedActions],
// [ResponseContentPartContentPartCustom].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ResponseContentPartUnion struct {
	// This field is from variant [ResponseContentPartContentPartText].
	Text string `json:"text"`
	Type string `json:"type"`
	// This field is from variant [ResponseContentPartContentPartThinking].
	Thoughts []string `json:"thoughts"`
	// This field is from variant [ResponseContentPartContentPartStructuredAction].
	Action StructuredActionUnion `json:"action"`
	// This field is from variant [ResponseContentPartContentPartStructuredAction].
	ActionID string `json:"action_id"`
	// This field is from variant [ResponseContentPartContentPartStructuredAction].
	Clicked bool `json:"clicked"`
	// This field is from variant [ResponseContentPartContentPartStructuredAction].
	ClickedItemIDs []string `json:"clicked_item_ids"`
	// This field is from variant [ResponseContentPartContentPartStructuredAction].
	ItemID string `json:"item_id"`
	// This field is a union of [ChartPayload], [UiPayload], [SuggestedActionsPayload],
	// [any]
	Payload ResponseContentPartUnionPayload `json:"payload"`
	JSON    struct {
		Text           respjson.Field
		Type           respjson.Field
		Thoughts       respjson.Field
		Action         respjson.Field
		ActionID       respjson.Field
		Clicked        respjson.Field
		ClickedItemIDs respjson.Field
		ItemID         respjson.Field
		Payload        respjson.Field
		raw            string
	} `json:"-"`
}

func (u ResponseContentPartUnion) AsContentPartText() (v ResponseContentPartContentPartText) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ResponseContentPartUnion) AsContentPartThinking() (v ResponseContentPartContentPartThinking) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ResponseContentPartUnion) AsContentPartStructuredAction() (v ResponseContentPartContentPartStructuredAction) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ResponseContentPartUnion) AsContentPartChart() (v ResponseContentPartContentPartChart) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ResponseContentPartUnion) AsContentPartUi() (v ResponseContentPartContentPartUi) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ResponseContentPartUnion) AsContentPartSuggestedActions() (v ResponseContentPartContentPartSuggestedActions) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ResponseContentPartUnion) AsContentPartCustom() (v ResponseContentPartContentPartCustom) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ResponseContentPartUnion) RawJSON() string { return u.JSON.raw }

func (r *ResponseContentPartUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ResponseContentPartUnionPayload is an implicit subunion of
// [ResponseContentPartUnion]. ResponseContentPartUnionPayload provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [ResponseContentPartUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfContentPartCustomPayloadPayload]
type ResponseContentPartUnionPayload struct {
	// This field will be present if the value is a [any] instead of an object.
	OfContentPartCustomPayloadPayload any `json:",inline"`
	// This field is from variant [ChartPayload].
	ChartID string `json:"chartId"`
	// This field is from variant [ChartPayload].
	Clicked       bool           `json:"clicked"`
	ActionButtons []ActionButton `json:"actionButtons"`
	// This field is from variant [ChartPayload].
	DataChart DataChart `json:"dataChart"`
	// This field is from variant [ChartPayload].
	ItemID string `json:"itemId"`
	// This field is from variant [UiPayload].
	Status UiStatus `json:"status"`
	// This field is from variant [UiPayload].
	UiID string `json:"ui_id"`
	// This field is from variant [UiPayload].
	Root UiNode `json:"root"`
	// This field is from variant [SuggestedActionsPayload].
	ClickedItemIDs []string `json:"clickedItemIds"`
	JSON           struct {
		OfContentPartCustomPayloadPayload respjson.Field
		ChartID                           respjson.Field
		Clicked                           respjson.Field
		ActionButtons                     respjson.Field
		DataChart                         respjson.Field
		ItemID                            respjson.Field
		Status                            respjson.Field
		UiID                              respjson.Field
		Root                              respjson.Field
		ClickedItemIDs                    respjson.Field
		raw                               string
	} `json:"-"`
}

func (r *ResponseContentPartUnionPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Text content part.
type ResponseContentPartContentPartText struct {
	// Any of "text".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	ContentPartTextPayload
}

// Returns the unmodified JSON received from the API
func (r ResponseContentPartContentPartText) RawJSON() string { return r.JSON.raw }
func (r *ResponseContentPartContentPartText) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Thinking content part shown on dynamic response polling.
type ResponseContentPartContentPartThinking struct {
	// Any of "thinking".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	ContentPartThinkingPayload
}

// Returns the unmodified JSON received from the API
func (r ResponseContentPartContentPartThinking) RawJSON() string { return r.JSON.raw }
func (r *ResponseContentPartContentPartThinking) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Structured action content part.
type ResponseContentPartContentPartStructuredAction struct {
	// Any of "structured_action".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	ContentPartStructuredActionPayload
}

// Returns the unmodified JSON received from the API
func (r ResponseContentPartContentPartStructuredAction) RawJSON() string { return r.JSON.raw }
func (r *ResponseContentPartContentPartStructuredAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Chart payload content part.
type ResponseContentPartContentPartChart struct {
	// Any of "chart".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	ContentPartChartPayload
}

// Returns the unmodified JSON received from the API
func (r ResponseContentPartContentPartChart) RawJSON() string { return r.JSON.raw }
func (r *ResponseContentPartContentPartChart) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// > **Alpha** — this variant is experimental and may change or be removed at any
// > time.
type ResponseContentPartContentPartUi struct {
	// Any of "ui".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	ContentPartUiPayload
}

// Returns the unmodified JSON received from the API
func (r ResponseContentPartContentPartUi) RawJSON() string { return r.JSON.raw }
func (r *ResponseContentPartContentPartUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Suggested actions payload content part.
type ResponseContentPartContentPartSuggestedActions struct {
	// Any of "suggested_actions".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	ContentPartSuggestedActionsPayload
}

// Returns the unmodified JSON received from the API
func (r ResponseContentPartContentPartSuggestedActions) RawJSON() string { return r.JSON.raw }
func (r *ResponseContentPartContentPartSuggestedActions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Escape-hatch custom payload content part.
type ResponseContentPartContentPartCustom struct {
	// Any of "custom".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	ContentPartCustomPayload
}

// Returns the unmodified JSON received from the API
func (r ResponseContentPartContentPartCustom) RawJSON() string { return r.JSON.raw }
func (r *ResponseContentPartContentPartCustom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Dynamic lifecycle status for a pollable response.
//
// `succeeded`, `failed`, `canceled`, `steered` and `merged` are terminal.
// `steered`: the response ended as written because the user sent a newer message,
// and a later response in the thread continues the work. `merged`: the response
// ended without text, and a later response answers its message. Treat an unknown
// status as terminal.
type ResponseStatus string

const (
	ResponseStatusQueued    ResponseStatus = "queued"
	ResponseStatusRunning   ResponseStatus = "running"
	ResponseStatusSucceeded ResponseStatus = "succeeded"
	ResponseStatusFailed    ResponseStatus = "failed"
	ResponseStatusCanceled  ResponseStatus = "canceled"
	ResponseStatusSteered   ResponseStatus = "steered"
	ResponseStatusMerged    ResponseStatus = "merged"
)

type V1OmniAIResponseCancelResponseResponse struct {
	Data CancelResponsePayload `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1OmniAIResponseCancelResponseResponse) RawJSON() string { return r.JSON.raw }
func (r *V1OmniAIResponseCancelResponseResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1OmniAIResponseGetResponseByIDResponse struct {
	// Dynamic pollable response.
	Data Response `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1OmniAIResponseGetResponseByIDResponse) RawJSON() string { return r.JSON.raw }
func (r *V1OmniAIResponseGetResponseByIDResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1OmniAIResponseCancelResponseParams struct {
	// Lists only conversations for this account, or unlinked conversations when
	// omitted. Other reads authorize the resource's linked account. Omit when no
	// account is selected; empty values and the string null are invalid.
	AccountID param.Opt[int64] `query:"account_id,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [V1OmniAIResponseCancelResponseParams]'s query parameters as
// `url.Values`.
func (r V1OmniAIResponseCancelResponseParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type V1OmniAIResponseGetResponseByIDParams struct {
	// Lists only conversations for this account, or unlinked conversations when
	// omitted. Other reads authorize the resource's linked account. Omit when no
	// account is selected; empty values and the string null are invalid.
	AccountID param.Opt[int64] `query:"account_id,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [V1OmniAIResponseGetResponseByIDParams]'s query parameters
// as `url.Values`.
func (r V1OmniAIResponseGetResponseByIDParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
