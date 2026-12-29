package neoroute

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMessageEventMatchesMsgp(t *testing.T) {
	cases := []event{
		{Name: "", Data: nil},
		{Name: "chat/message", Data: []byte("hello")},
		{Name: strings.Repeat("a", 128), Data: bytes.Repeat([]byte{0x42}, 70000)},
	}

	for _, ev := range cases {
		inner, err := ev.MarshalMsg(nil)
		require.NoError(t, err)
		expected, err := (&message{Type: messageTypeEvent, Data: inner}).MarshalMsg(nil)
		require.NoError(t, err)

		var got bytes.Buffer
		bufs := messageEvent(ev)
		_, err = bufs.WriteTo(&got)
		require.NoError(t, err)
		require.Equal(t, expected, got.Bytes())
	}
}

func TestMessageResponseMatchesMsgp(t *testing.T) {
	cases := []response{
		{Id: 0, HasData: false, IsError: false, Data: nil},
		{Id: 42, HasData: true, IsError: false, Data: []byte("ok")},
		{Id: -1, HasData: true, IsError: true, Data: []byte("boom")},
		{Id: 1234567, HasData: true, IsError: false, Data: bytes.Repeat([]byte{0x7f}, 70000)},
	}

	for _, resp := range cases {
		inner, err := resp.MarshalMsg(nil)
		require.NoError(t, err)
		expected, err := (&message{Type: messageTypeResponse, Data: inner}).MarshalMsg(nil)
		require.NoError(t, err)

		var got bytes.Buffer
		bufs := messageResponse(resp)
		_, err = bufs.WriteTo(&got)
		require.NoError(t, err)
		require.Equal(t, expected, got.Bytes())
	}
}
