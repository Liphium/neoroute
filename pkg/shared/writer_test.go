package shared

import (
	"bytes"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tinylib/msgp/msgp"
)

func flattenBuffers(t *testing.T, bufs net.Buffers) []byte {
	t.Helper()
	var out bytes.Buffer
	_, err := bufs.WriteTo(&out)
	require.NoError(t, err)
	return out.Bytes()
}

func TestEncodeRequest(t *testing.T) {
	payload := []byte("hello world")
	bufs := EncodeRequest(42, "users/get", payload)

	// Payload slice should be shared without copying.
	require.Len(t, bufs, 2)
	assert.Equal(t, &payload[0], &bufs[1][0])

	raw := flattenBuffers(t, bufs)
	r := msgp.NewReader(bytes.NewReader(raw))

	n, err := r.ReadArrayHeader()
	require.NoError(t, err)
	assert.Equal(t, uint32(4), n)

	frameType, err := r.ReadInt()
	require.NoError(t, err)
	assert.Equal(t, FrameTypeRequest, frameType)

	id, err := r.ReadInt()
	require.NoError(t, err)
	assert.Equal(t, 42, id)

	route, err := r.ReadString()
	require.NoError(t, err)
	assert.Equal(t, "users/get", route)

	data, err := r.ReadBytes(nil)
	require.NoError(t, err)
	assert.Equal(t, payload, data)
	assert.Equal(t, 0, r.Buffered())
}

func TestEncodeRequestEmptyPayload(t *testing.T) {
	bufs := EncodeRequest(1, "ping", nil)
	require.Len(t, bufs, 1)

	raw := flattenBuffers(t, bufs)
	r := msgp.NewReader(bytes.NewReader(raw))

	n, err := r.ReadArrayHeader()
	require.NoError(t, err)
	assert.Equal(t, uint32(4), n)

	frameType, err := r.ReadInt()
	require.NoError(t, err)
	assert.Equal(t, FrameTypeRequest, frameType)

	id, err := r.ReadInt()
	require.NoError(t, err)
	assert.Equal(t, 1, id)

	route, err := r.ReadString()
	require.NoError(t, err)
	assert.Equal(t, "ping", route)

	data, err := r.ReadBytes(nil)
	require.NoError(t, err)
	assert.Empty(t, data)
}

func TestEncodeResponse(t *testing.T) {
	payload := []byte{0x01, 0x02, 0x03}
	bufs := EncodeResponse(7, true, false, payload)

	require.Len(t, bufs, 2)
	assert.Equal(t, &payload[0], &bufs[1][0])

	raw := flattenBuffers(t, bufs)
	r := msgp.NewReader(bytes.NewReader(raw))

	n, err := r.ReadArrayHeader()
	require.NoError(t, err)
	assert.Equal(t, uint32(5), n)

	frameType, err := r.ReadInt()
	require.NoError(t, err)
	assert.Equal(t, FrameTypeResponse, frameType)

	id, err := r.ReadInt()
	require.NoError(t, err)
	assert.Equal(t, 7, id)

	hasData, err := r.ReadBool()
	require.NoError(t, err)
	assert.True(t, hasData)

	isError, err := r.ReadBool()
	require.NoError(t, err)
	assert.False(t, isError)

	data, err := r.ReadBytes(nil)
	require.NoError(t, err)
	assert.Equal(t, payload, data)
}

func TestEncodeEvent(t *testing.T) {
	payload := []byte("event-body")
	bufs := EncodeEvent("chat/message", payload)

	require.Len(t, bufs, 2)
	assert.Equal(t, &payload[0], &bufs[1][0])

	raw := flattenBuffers(t, bufs)
	r := msgp.NewReader(bytes.NewReader(raw))

	n, err := r.ReadArrayHeader()
	require.NoError(t, err)
	assert.Equal(t, uint32(3), n)

	frameType, err := r.ReadInt()
	require.NoError(t, err)
	assert.Equal(t, FrameTypeEvent, frameType)

	name, err := r.ReadString()
	require.NoError(t, err)
	assert.Equal(t, "chat/message", name)

	data, err := r.ReadBytes(nil)
	require.NoError(t, err)
	assert.Equal(t, payload, data)
}

func TestEncodeStreamChunk(t *testing.T) {
	chunk := bytes.Repeat([]byte{0xab}, 32*1024)
	bufs := EncodeStreamChunk(99, chunk)

	require.Len(t, bufs, 2)
	assert.Equal(t, &chunk[0], &bufs[1][0])

	raw := flattenBuffers(t, bufs)
	r := msgp.NewReader(bytes.NewReader(raw))

	n, err := r.ReadArrayHeader()
	require.NoError(t, err)
	assert.Equal(t, uint32(3), n)

	frameType, err := r.ReadInt()
	require.NoError(t, err)
	assert.Equal(t, FrameTypeStreamChunk, frameType)

	streamId, err := r.ReadInt()
	require.NoError(t, err)
	assert.Equal(t, 99, streamId)

	data, err := r.ReadBytes(nil)
	require.NoError(t, err)
	assert.Equal(t, chunk, data)
}

func TestEncodeStreamClose(t *testing.T) {
	bufs := EncodeStreamClose(12, true, "upload cancelled")
	require.Len(t, bufs, 1)

	raw := flattenBuffers(t, bufs)
	r := msgp.NewReader(bytes.NewReader(raw))

	n, err := r.ReadArrayHeader()
	require.NoError(t, err)
	assert.Equal(t, uint32(4), n)

	frameType, err := r.ReadInt()
	require.NoError(t, err)
	assert.Equal(t, FrameTypeStreamClose, frameType)

	streamId, err := r.ReadInt()
	require.NoError(t, err)
	assert.Equal(t, 12, streamId)

	isError, err := r.ReadBool()
	require.NoError(t, err)
	assert.True(t, isError)

	errMsg, err := r.ReadString()
	require.NoError(t, err)
	assert.Equal(t, "upload cancelled", errMsg)
}

func TestEncodeStreamWindow(t *testing.T) {
	bufs := EncodeStreamWindow(12, 262144)
	require.Len(t, bufs, 1)

	raw := flattenBuffers(t, bufs)
	r := msgp.NewReader(bytes.NewReader(raw))

	n, err := r.ReadArrayHeader()
	require.NoError(t, err)
	assert.Equal(t, uint32(3), n)

	frameType, err := r.ReadInt()
	require.NoError(t, err)
	assert.Equal(t, FrameTypeStreamWindow, frameType)

	streamId, err := r.ReadInt()
	require.NoError(t, err)
	assert.Equal(t, 12, streamId)

	delta, err := r.ReadInt()
	require.NoError(t, err)
	assert.Equal(t, 262144, delta)
}
