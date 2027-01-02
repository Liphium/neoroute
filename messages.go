package neoroute

import (
	"net"

	"github.com/Liphium/neoroute/pkg/shared"
	"github.com/tinylib/msgp/msgp"
)

const (
	messageTypeResponse = shared.MessageTypeResponse
	messageTypeEvent    = shared.MessageTypeEvent
)

type (
	message  = shared.Message
	request  = shared.Request
	response = shared.Response
)

// messageEvent encodes an event into vectored buffers [header, data] without copying data.
func messageEvent(ev event) net.Buffers {
	var innerBuf [64]byte
	innerHdr := append(innerBuf[:0], 0x92)
	innerHdr = msgp.AppendString(innerHdr, ev.Name)
	innerHdr = msgp.AppendBytesHeader(innerHdr, uint32(len(ev.Data)))

	return wrapMessage(messageTypeEvent, innerHdr, ev.Data)
}

// messageResponse encodes a response into vectored buffers [header, data] without copying data.
func messageResponse(resp response) net.Buffers {
	var innerBuf [32]byte
	innerHdr := append(innerBuf[:0], 0x94)
	innerHdr = msgp.AppendInt(innerHdr, resp.Id)
	innerHdr = msgp.AppendBool(innerHdr, resp.HasData)
	innerHdr = msgp.AppendBool(innerHdr, resp.IsError)
	innerHdr = msgp.AppendBytesHeader(innerHdr, uint32(len(resp.Data)))

	return wrapMessage(messageTypeResponse, innerHdr, resp.Data)
}

// wrapMessage builds the outer+inner headers and returns [hdr, data] without copying data.
func wrapMessage(msgType int, innerHdr, data []byte) net.Buffers {
	innerLen := len(innerHdr) + len(data)

	// Max outer header size: 1 (array) + 9 (int) + 5 (bin32 header) = 15 bytes.
	hdr := make([]byte, 0, 15+len(innerHdr))
	hdr = append(hdr, 0x92)
	hdr = msgp.AppendInt(hdr, msgType)
	hdr = msgp.AppendBytesHeader(hdr, uint32(innerLen))
	hdr = append(hdr, innerHdr...)

	if len(data) == 0 {
		return net.Buffers{hdr}
	}
	return net.Buffers{hdr, data}
}
