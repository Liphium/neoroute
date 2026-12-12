package websocket

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	client "github.com/Liphium/neoroute/client/sdk/v2"
	ws "github.com/coder/websocket"
	"github.com/stretchr/testify/require"
)

func TestWebSocketTransporter_ReadLimit(t *testing.T) {
	payload := make([]byte, 64<<10) // 64 KiB (> coder/websocket's 32 KiB default)
	for i := range payload {
		payload[i] = byte(i)
	}

	received := make(chan []byte, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := ws.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		_ = conn.Write(r.Context(), ws.MessageBinary, payload)
		_, _, _ = conn.Read(r.Context())
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	u.Scheme = "ws"

	c := client.NewClient(client.Config{
		ErrorHandler: func(err error) {},
	})
	tr := NewWebSocketTransporter(c, Config{
		ReadLimit: 128 << 10,
	})

	done, err := tr.Connect(u)
	require.NoError(t, err)
	require.NotNil(t, done)

	// Verify connection stayed open after receiving the 64 KiB frame (not closed with 1009 Message Too Big)
	select {
	case <-done:
		t.Fatal("connection closed unexpectedly; ReadLimit was not applied")
	default:
	}

	require.NoError(t, tr.Close())
	<-done
	_ = received
}
