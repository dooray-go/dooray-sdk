package messenger

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	model "github.com/dooray-go/dooray-sdk/openapi/model/messenger"
)

// MaxChannelLogsSize is the most messages GET /messenger/v1/channels/{channelId}/logs returns.
// The SDK rejects larger sizes.
const MaxChannelLogsSize = 1000

// GetChannelLogs returns the most recent size messages of a channel or thread channel,
// newest first. The endpoint is not in the public API docs. A size of 0 or less omits the
// parameter and the server returns 50. The response's HasMore reports whether older
// messages exist; the endpoint has no paging, so they cannot be fetched.
func (m Messenger) GetChannelLogs(apikey, channelID string, size int) (*model.ListChannelLogsResponse, error) {
	return m.GetChannelLogsCustomHTTPContext(context.Background(), apikey, m.httpClient, channelID, size)
}
func (m Messenger) GetChannelLogsContext(ctx context.Context, apikey, channelID string, size int) (*model.ListChannelLogsResponse, error) {
	return m.GetChannelLogsCustomHTTPContext(ctx, apikey, m.httpClient, channelID, size)
}
func (m Messenger) GetChannelLogsCustomHTTP(apikey string, httpClient *http.Client, channelID string, size int) (*model.ListChannelLogsResponse, error) {
	return m.GetChannelLogsCustomHTTPContext(context.Background(), apikey, httpClient, channelID, size)
}
func (m Messenger) GetChannelLogsCustomHTTPContext(ctx context.Context, apikey string, httpClient *http.Client, channelID string, size int) (*model.ListChannelLogsResponse, error) {
	if size > MaxChannelLogsSize {
		return nil, fmt.Errorf("size must be at most %d", MaxChannelLogsSize)
	}
	var q url.Values
	if size > 0 {
		q = url.Values{"size": {strconv.Itoa(size)}}
	}
	var out model.ListChannelLogsResponse
	body, err := m.doJSON(ctx, httpClient, apikey, http.MethodGet, fmt.Sprintf("/messenger/v1/channels/%s/logs", channelID), q, nil, &out)
	if err != nil {
		return nil, err
	}
	out.RawJSON = string(body)
	return &out, nil
}
