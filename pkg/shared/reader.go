package shared

// Frame is a decoded v3 protocol frame.
type Frame interface {
	frame()
}

// RequestFrame is a decoded [0, id, route, data] frame.
type RequestFrame struct {
	Id    int
	Route string
	Data  []byte
	Frame
}

// ResponseFrame is a decoded [1, id, hasData, isError, data] frame.
type ResponseFrame struct {
	Id      int
	HasData bool
	IsError bool
	Data    []byte
	Frame
}

// EventFrame is a decoded [2, name, data] frame.
type EventFrame struct {
	Name string
	Data []byte
	Frame
}

// StreamChunkFrame is a decoded [3, streamId, data] frame.
type StreamChunkFrame struct {
	StreamId int
	Data     []byte
	Frame
}

// StreamCloseFrame is a decoded [4, streamId, isError, errMsg] frame.
type StreamCloseFrame struct {
	StreamId int
	IsError  bool
	ErrMsg   string
	Frame
}

// StreamWindowFrame is a decoded [5, streamId, delta] frame.
type StreamWindowFrame struct {
	StreamId int
	Delta    int
	Frame
}

type FrameReader struct {
}

func (f *FrameReader) ReadFrame() (Frame, error) {
	return nil, nil
}
