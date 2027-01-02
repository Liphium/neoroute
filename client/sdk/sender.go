package client

import (
	"fmt"
	"sync"

	"github.com/Liphium/neoroute/pkg/shared"
)

type Client struct {
	mutex     sync.Mutex
	config    Config
	sendFunc  func(data []byte) error
	requestId int
	waiters   map[int]chan shared.Response
	receiver  map[string]func(*Ctx) // Only used with receiver
}

// NewClient returns an initialized client.
//
// Make sure to use a different client for every transporter.
func NewClient(config Config) *Client {
	if config.RequestTimeout == 0 {
		config.RequestTimeout = defaultRequestOptions().RequestTimeout
	}
	return &Client{
		config:    config,
		requestId: 0,
		waiters:   make(map[int]chan shared.Response),
		receiver:  make(map[string]func(*Ctx)),
	}
}

func (s *Client) getRequestId() int {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.requestId++
	return s.requestId
}

// SetSendFunc sets the send function for the client.
//
// ONLY USE THIS WHEN IMPLEMENTING A TRANSPORTER.
func (s *Client) SetSendFunc(sendFunc func(data []byte) error) {
	s.mutex.Lock()
	s.sendFunc = sendFunc
	s.mutex.Unlock()
}

// Handle should be called by a transporter method when it receives a message.
// Make sure to call handle in a new go routine to avoid blocking.
//
// ONLY USE THIS WHEN IMPLEMENTING A TRANSPORTER.
func (s *Client) Handle(reqData []byte) {

	// Unmarshal request data to message
	var message shared.Message
	_, err := message.UnmarshalMsg(reqData)
	if err != nil {
		Logger.Info("failed to unmarshal message", "err", err)
		return
	}

	// Check how to handle message
	switch message.Type {
	case MessageTypeEvent:
		s.handleEvent(message.Data)
	case MessageTypeResponse:
		s.handleResponse(message.Data)
	default:
		Logger.Info("received unsupported message type", "type", message.Type)
		return
	}
}

func (s *Client) handleResponse(respBytes []byte) {
	var resp shared.Response
	_, err := resp.UnmarshalMsg(respBytes)
	if err != nil {
		Logger.Info("failed to unmarshal response", "err", err)
		return
	}

	if resp.Id == -1 && resp.IsError {
		s.config.RunErrorHandler(fmt.Errorf("%s", string(resp.Data)))
		return
	}

	s.mutex.Lock()
	waiter, ok := s.waiters[resp.Id]
	s.mutex.Unlock()
	if !ok {
		Logger.Info("received response for non existing waiter", "response id", resp.Id)
		return
	}

	waiter <- resp
}

func (s *Client) handleEvent(eventBytes []byte) {
	var ev shared.Event
	_, err := ev.UnmarshalMsg(eventBytes)
	if err != nil {
		Logger.Info("failed to unmarshal event", "err", err)
		return
	}

	// Check if receiver exists
	s.mutex.Lock()
	receiver, ok := s.receiver[ev.Name]
	s.mutex.Unlock()
	if !ok {
		Logger.Info("event receiver doesn't exist", "receiver", ev.Name)
		return
	}

	c := &Ctx{
		data: ev.Data,
		name: ev.Name,
	}

	receiver(c)
}

func (s *Client) removeResponseWaiter(reqId int) {
	s.mutex.Lock()
	delete(s.waiters, reqId)
	s.mutex.Unlock()
}

func (s *Client) sendRequest(route string, reqData []byte, wantResponse bool) (chan shared.Response, int, error) {
	reqId := s.getRequestId()
	s.mutex.Lock()
	sendFunc := s.sendFunc
	s.mutex.Unlock()

	req := shared.Request{
		Id:    reqId,
		Route: route,
		Data:  reqData,
	}

	reqBytes, err := req.MarshalMsg(nil)
	if err != nil {
		panic(fmt.Sprintf("failed to marshal request data for route %v: %v", route, err))
	}

	// Set response channel
	var respChan chan shared.Response
	if wantResponse {
		respChan = make(chan shared.Response)
		s.mutex.Lock()
		s.waiters[reqId] = respChan
		s.mutex.Unlock()
	}

	return respChan, reqId, sendFunc(reqBytes)
}

func (s *Client) getConfig() Config {
	return s.config
}

func (s *Client) setReceiver(eventName string, receiveFunc func(c *Ctx)) {
	s.mutex.Lock()
	s.receiver[eventName] = receiveFunc
	s.mutex.Unlock()
}
