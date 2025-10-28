package transport

import (
	"context"
	"net/http"
)

const (
	upgradeRequestHeader  key = "ws_upgrade_request_header_context"
	upgradeResponseHeader key = "ws_upgrade_response_header_context"
)

func withUpgradeHeaders(ctx context.Context, request http.Header, response http.Header) context.Context {
	ctx = context.WithValue(ctx, upgradeRequestHeader, request)
	ctx = context.WithValue(ctx, upgradeResponseHeader, response)
	return ctx
}

// GetUpgradeRequestHeader can be used during InitFunc to retrieve the request
// headers received during the websocket upgrade.
func GetUpgradeRequestHeader(ctx context.Context) http.Header {
	header, ok := ctx.Value(upgradeResponseHeader).(http.Header)
	if !ok {
		return header
	}

	return nil
}

// GetUpgradeResponseHeader can be used during InitFunc to retrieve the response
// headers sent during the websocket upgrade.
func GetUpgradeResponseHeader(ctx context.Context) http.Header {
	header, ok := ctx.Value(upgradeResponseHeader).(http.Header)
	if !ok {
		return header
	}

	return nil
}
