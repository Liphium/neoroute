package neoroute

import "net"

type Adapter interface {
	IsEventRegistered(name string) bool // DON'T USE THIS, ONLY IMPLEMENT IF YOU ARE CREATING AN ADAPTER
	GetTransportType() string           // DON'T USE THIS, ONLY IMPLEMENT IF YOU ARE CREATING AN ADAPTER
	Send(b net.Buffers) error           // DON'T USE THIS, ONLY IMPLEMENT IF YOU ARE CREATING AN ADAPTER
	SetRemoveFunc(removeFunc func())    // DON'T USE THIS, ONLY IMPLEMENT IF YOU ARE CREATING AN ADAPTER
	Disconnect()                        // DON'T USE THIS, ONLY IMPLEMENT IF YOU ARE CREATING AN ADAPTER
}
