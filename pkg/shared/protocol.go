package shared

//go:generate msgp -tests=false

const (
	MessageTypeResponse = 0
	MessageTypeEvent    = 1
)

//msgp:tuple Message
type Message struct {
	Type int    `msg:"type"` // Response or event
	Data []byte `msg:"data"`
}

//msgp:tuple Event
type Event struct {
	Name string `msg:"name"`
	Data []byte `msg:"data"`
}

//msgp:tuple Response
type Response struct {
	Id      int    `msg:"id"`
	HasData bool   `msg:"has_data"`
	IsError bool   `msg:"error"`
	Data    []byte `msg:"data"`
}

//msgp:tuple Request
type Request struct {
	Id    int    `msg:"id"`
	Route string `msg:"route"`
	Data  []byte `msg:"data"`
}
