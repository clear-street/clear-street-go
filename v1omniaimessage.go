// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package clearstreet

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/clear-street/clear-street-go/internal/apijson"
	"github.com/clear-street/clear-street-go/internal/apiquery"
	shimjson "github.com/clear-street/clear-street-go/internal/encoding/json"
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
// V1OmniAIMessageService contains methods and other services that help with
// interacting with the clear-street API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewV1OmniAIMessageService] method instead.
type V1OmniAIMessageService struct {
	options []option.RequestOption
}

// NewV1OmniAIMessageService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewV1OmniAIMessageService(opts ...option.RequestOption) (r V1OmniAIMessageService) {
	r = V1OmniAIMessageService{}
	r.options = opts
	return
}

// Read a finalized message using its parent thread for ownership and
// linked-account authorization. In-progress assistant messages are not available
// here; use the response polling endpoint instead.
func (r *V1OmniAIMessageService) GetMessageByID(ctx context.Context, messageID string, query V1OmniAIMessageGetMessageByIDParams, opts ...option.RequestOption) (res *V1OmniAIMessageGetMessageByIDResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if messageID == "" {
		err = errors.New("missing required message_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/omni-ai/messages/%s", messageID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Attach a score and optional comment to a finalized assistant message. Feedback
// is only valid for messages with role `ASSISTANT` that have reached a terminal
// outcome.
//
// The current thread account governs access even when the message predates its
// account link.
func (r *V1OmniAIMessageService) SubmitFeedback(ctx context.Context, messageID string, body V1OmniAIMessageSubmitFeedbackParams, opts ...option.RequestOption) (res *V1OmniAIMessageSubmitFeedbackResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if messageID == "" {
		err = errors.New("missing required message_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/omni-ai/messages/%s/feedback", messageID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// The property Score is required.
type CreateFeedbackRequestParam struct {
	// Feedback score (-1, 0, +1 or 1-5).
	Score int64 `json:"score" api:"required"`
	// Optional selection. Feedback always uses the thread's linked account.
	AccountID param.Opt[int64] `json:"account_id,omitzero"`
	// Optional feedback comment
	Comment param.Opt[string] `json:"comment,omitzero"`
	// Optional metadata
	Metadata any `json:"metadata,omitzero"`
	paramObj
}

func (r CreateFeedbackRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow CreateFeedbackRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CreateFeedbackRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreateFeedbackResponse struct {
	CreatedAt string `json:"created_at" api:"required"`
	// When a null/undefined value is observed, it indicates that there is no available
	// data.
	FeedbackID string `json:"feedback_id" api:"nullable" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt   respjson.Field
		FeedbackID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreateFeedbackResponse) RawJSON() string { return r.JSON.raw }
func (r *CreateFeedbackResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1OmniAIMessageGetMessageByIDResponse struct {
	// Final immutable message.
	Data Message `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1OmniAIMessageGetMessageByIDResponse) RawJSON() string { return r.JSON.raw }
func (r *V1OmniAIMessageGetMessageByIDResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1OmniAIMessageSubmitFeedbackResponse struct {
	Data CreateFeedbackResponse `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	shared.BaseResponse
}

// Returns the unmodified JSON received from the API
func (r V1OmniAIMessageSubmitFeedbackResponse) RawJSON() string { return r.JSON.raw }
func (r *V1OmniAIMessageSubmitFeedbackResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V1OmniAIMessageGetMessageByIDParams struct {
	// Lists only conversations for this account, or unlinked conversations when
	// omitted. Other reads authorize the resource's linked account. Omit when no
	// account is selected; empty values and the string null are invalid.
	AccountID param.Opt[int64] `query:"account_id,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [V1OmniAIMessageGetMessageByIDParams]'s query parameters as
// `url.Values`.
func (r V1OmniAIMessageGetMessageByIDParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type V1OmniAIMessageSubmitFeedbackParams struct {
	CreateFeedbackRequest CreateFeedbackRequestParam
	paramObj
}

func (r V1OmniAIMessageSubmitFeedbackParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.CreateFeedbackRequest)
}
func (r *V1OmniAIMessageSubmitFeedbackParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
