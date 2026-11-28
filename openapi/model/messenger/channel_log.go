package messenger

import "github.com/dooray-go/dooray-sdk/openapi/model"

// ChannelLog is one message returned by GET /messenger/v1/channels/{channelId}/logs.
// The endpoint is not in the public API docs.
// Type (e.g. "WEBHOOK") and Flags (e.g. "NORMAL") are kept as strings because the full value
// set is unknown.
type ChannelLog struct {
	ID            string                 `json:"id"`
	Seq           int64                  `json:"seq"`
	Type          string                 `json:"type"`
	Flags         string                 `json:"flags"`
	Text          string                 `json:"text"`
	SentAt        string                 `json:"sentAt"`
	Sender        MemberRef              `json:"sender"`
	CustomName    string                 `json:"customName,omitempty"`
	CustomIconURL string                 `json:"customIconUrl,omitempty"`
	Attachments   []ChannelLogAttachment `json:"attachments"`
	Reactions     []ChannelLogReaction   `json:"reactions,omitempty"`
}

type ChannelLogAttachment struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

type ChannelLogReaction struct {
	ID        string   `json:"id"`
	Value     string   `json:"value"`
	Count     int      `json:"count"`
	MemberIDs []string `json:"memberIds"`
}

// ListChannelLogsResponse holds the most recent messages, newest first.
// HasMore reports whether older messages exist beyond the returned ones.
type ListChannelLogsResponse struct {
	Header  model.ResponseHeader `json:"header"`
	Result  []ChannelLog         `json:"result"`
	HasMore bool                 `json:"hasMore"`
	RawJSON string               `json:"-"`
}
