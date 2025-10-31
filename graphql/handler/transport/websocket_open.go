package transport

import "context"

const (
	openPayload key = "ws_open_payload_context"
)

// OpenPayload is a structure that is send to the client once the websocket is
// upgraded. It can contain information for the client to initialize the
// connection.
type OpenPayload map[string]any

func withOpenPayload(ctx context.Context, payload OpenPayload) context.Context {
	return context.WithValue(ctx, openPayload, payload)
}

// GetOpenPayload gets a map of the data sent with the connection_open message,
// which is used by graphql clients as a stand-in for HTTP headers.
func GetOpenPayload(ctx context.Context) OpenPayload {
	payload, ok := ctx.Value(openPayload).(OpenPayload)
	if !ok {
		return nil
	}

	return payload
}
