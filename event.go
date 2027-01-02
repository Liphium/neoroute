package neoroute

import (
	"github.com/Liphium/neoroute/pkg/shared"
	"github.com/tinylib/msgp/msgp"
)

// event is exposed by the event registry and testing APIs. Keep its
// Neoroute type identity while using the shared wire codec.
type event struct {
	Name string `msg:"name"`
	Data []byte `msg:"data"`
}

func (e *event) DecodeMsg(reader *msgp.Reader) error {
	return (*shared.Event)(e).DecodeMsg(reader)
}

func (e *event) EncodeMsg(writer *msgp.Writer) error {
	return (*shared.Event)(e).EncodeMsg(writer)
}

func (e *event) MarshalMsg(dst []byte) ([]byte, error) {
	return (*shared.Event)(e).MarshalMsg(dst)
}

func (e *event) UnmarshalMsg(src []byte) ([]byte, error) {
	return (*shared.Event)(e).UnmarshalMsg(src)
}

func (e *event) Msgsize() int {
	return (*shared.Event)(e).Msgsize()
}
