package shared

import (
	"net"

	"github.com/tinylib/msgp/msgp"
)

const (
	FrameTypeRequest      = 0
	FrameTypeResponse     = 1
	FrameTypeEvent        = 2
	FrameTypeStreamChunk  = 3
	FrameTypeStreamClose  = 4
	FrameTypeStreamWindow = 5
)

// FrameWriter writes one complete frame atomically and must finish consuming bufs before returning (or copy internally if async).
type FrameWriter interface {
	WriteFrame(bufs net.Buffers) error
}

// EncodeRequest encodes [0, id, route, data] into vectored buffers without copying data.
func EncodeRequest(id int, route string, data []byte) net.Buffers {
	hdr := make([]byte, 0, 21+len(route))
	hdr = append(hdr, 0x94)
	hdr = msgp.AppendInt(hdr, FrameTypeRequest)
	hdr = msgp.AppendInt(hdr, id)
	hdr = msgp.AppendString(hdr, route)
	hdr = msgp.AppendBytesHeader(hdr, uint32(len(data)))
	return frameBuffers(hdr, data)
}

// EncodeResponse encodes [1, id, hasData, isError, data] into vectored buffers without copying data.
func EncodeResponse(id int, hasData, isError bool, data []byte) net.Buffers {
	hdr := make([]byte, 0, 18)
	hdr = append(hdr, 0x95)
	hdr = msgp.AppendInt(hdr, FrameTypeResponse)
	hdr = msgp.AppendInt(hdr, id)
	hdr = msgp.AppendBool(hdr, hasData)
	hdr = msgp.AppendBool(hdr, isError)
	hdr = msgp.AppendBytesHeader(hdr, uint32(len(data)))
	return frameBuffers(hdr, data)
}

// EncodeEvent encodes [2, name, data] into vectored buffers without copying data.
func EncodeEvent(name string, data []byte) net.Buffers {
	hdr := make([]byte, 0, 12+len(name))
	hdr = append(hdr, 0x93)
	hdr = msgp.AppendInt(hdr, FrameTypeEvent)
	hdr = msgp.AppendString(hdr, name)
	hdr = msgp.AppendBytesHeader(hdr, uint32(len(data)))
	return frameBuffers(hdr, data)
}

// EncodeStreamChunk encodes [3, streamId, data] into vectored buffers without copying data.
func EncodeStreamChunk(streamId int, data []byte) net.Buffers {
	hdr := make([]byte, 0, 16)
	hdr = append(hdr, 0x93)
	hdr = msgp.AppendInt(hdr, FrameTypeStreamChunk)
	hdr = msgp.AppendInt(hdr, streamId)
	hdr = msgp.AppendBytesHeader(hdr, uint32(len(data)))
	return frameBuffers(hdr, data)
}

// EncodeStreamClose encodes [4, streamId, isError, errMsg] into a single-buffer frame.
func EncodeStreamClose(streamId int, isError bool, errMsg string) net.Buffers {
	hdr := make([]byte, 0, 17+len(errMsg))
	hdr = append(hdr, 0x94)
	hdr = msgp.AppendInt(hdr, FrameTypeStreamClose)
	hdr = msgp.AppendInt(hdr, streamId)
	hdr = msgp.AppendBool(hdr, isError)
	hdr = msgp.AppendString(hdr, errMsg)
	return net.Buffers{hdr}
}

// EncodeStreamWindow encodes [5, streamId, delta] into a single-buffer frame.
func EncodeStreamWindow(streamId int, delta int) net.Buffers {
	hdr := make([]byte, 0, 20)
	hdr = append(hdr, 0x93)
	hdr = msgp.AppendInt(hdr, FrameTypeStreamWindow)
	hdr = msgp.AppendInt(hdr, streamId)
	hdr = msgp.AppendInt(hdr, delta)
	return net.Buffers{hdr}
}

func frameBuffers(hdr, data []byte) net.Buffers {
	if len(data) == 0 {
		return net.Buffers{hdr}
	}
	return net.Buffers{hdr, data}
}
