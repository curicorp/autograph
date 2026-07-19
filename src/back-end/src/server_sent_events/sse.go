package sse

import (
	"backend/types"
	"backend/utils"
	"log/slog"
	"sync"

	"github.com/google/uuid"
)

type ServerSentEventConnection struct {
	// one channel per websocket WebsocketConnection
	// each graph will have potentially have multiple builds running so we then attach
	// every build that is running to this channel
	Channel *utils.UnboundedChan
	GraphID int64
	UUID    uuid.UUID
	Closed  bool
	sync.RWMutex
}

type ServerSentEvents struct {
	Connections map[int64]map[uuid.UUID]*ServerSentEventConnection
	sync.RWMutex
}

var SSEManager = &ServerSentEvents{
	Connections: make(map[int64]map[uuid.UUID]*ServerSentEventConnection),
}

func (sse *ServerSentEvents) IsClosed(sseUUID uuid.UUID, graphId int64) bool {
	sse.RLock()
	defer sse.RUnlock()

	connections := sse.MustReadByGraphId(graphId)

	connection := connections[sseUUID]

	return connection.Closed

}

func (sse *ServerSentEvents) InitServerSentEventConnection(sseUUID uuid.UUID, graphId int64) *ServerSentEventConnection {

	channel := utils.NewUnboundedChan()

	sseConn := &ServerSentEventConnection{
		Channel: channel,
		GraphID: graphId,
		UUID:    sseUUID,
		Closed:  false,
	}

	sse.Lock()
	if sse.Connections[graphId] == nil {
		sse.Connections[graphId] = make(map[uuid.UUID]*ServerSentEventConnection)
	}
	sse.Connections[graphId][sseUUID] = sseConn
	sse.Unlock()

	return sseConn
}

func (sse *ServerSentEvents) DeleteClosedConnections(graphId int64) {
	sse.Lock()
	connections := sse.Connections[graphId]
	for _, connection := range connections {
		if connection.Closed {
			delete(connections, connection.UUID)
		}
	}
	sse.Unlock()
}

func (sse *ServerSentEvents) MarkConnectionAsClosed(sseUUID uuid.UUID, graphId int64) {
	sse.Lock()
	connection, exists := sse.Connections[graphId][sseUUID]
	if exists {
		connection.Closed = true
	}
	sse.Unlock()
}

func (sse *ServerSentEvents) MustReadByGraphId(graphId int64) map[uuid.UUID]*ServerSentEventConnection {
	sse.RLock()
	connections, exists := sse.Connections[graphId]
	sse.RUnlock()

	if !exists {
		panic("Could not find any data for this graph id")
	}

	return connections
}

func (sse *ServerSentEvents) ReadByGraphId(graphId int64) (map[uuid.UUID]*ServerSentEventConnection, bool) {
	sse.RLock()
	connections, exists := sse.Connections[graphId]
	sse.RUnlock()

	return connections, exists
}

func (sse *ServerSentEvents) ReadAll() map[int64]map[uuid.UUID]*ServerSentEventConnection {
	sse.RLock()
	connections := sse.Connections
	sse.RUnlock()

	return connections
}

func (sse *ServerSentEvents) MustReadByGraphIdAndSSEUUID(graphId int64, sseUUID uuid.UUID) *ServerSentEventConnection {
	sse.RLock()
	connection, exists := sse.Connections[graphId][sseUUID]
	sse.RUnlock()

	if !exists {
		panic("No server sent event connection under this graph id")
	}

	return connection
}

func (sse *ServerSentEvents) CleanupClosedConnections(graphId int64) {

	defer sse.Unlock()
	sse.Lock()

	for graphIdInMap, connectionMap := range sse.Connections {
		if graphIdInMap == graphId {
			for _, connection := range connectionMap {
				if connection.Closed {
					connection.Channel.Close()
					delete(sse.Connections[graphId], connection.UUID)
				}
			}
		}
	}

}

func (sse *ServerSentEvents) SendEventToAllListeners(event types.BackendEvent) {
	graphId := event.GetGraphId()
	sseConnections, exists := sse.ReadByGraphId(graphId)

	if !exists {
		slog.Debug("Nobody is listening for this build so we can skip attempting a message send", slog.Int64("graphId", graphId))
		return
	}

	for _, connection := range sseConnections {
		defer connection.RUnlock()
		connection.RLock()
		if connection.Closed {
			continue
		}
		connection.Channel.Input <- event
	}
}

func (sse *ServerSentEvents) SendMessageToEveryListenerEveryGraph(event types.BackendEvent) {
	sseConnections := sse.ReadAll()

	for _, graphIdConnectionMap := range sseConnections {
		for _, connectionInGraphId := range graphIdConnectionMap {
			defer connectionInGraphId.RUnlock()
			connectionInGraphId.RLock()
			if connectionInGraphId.Closed {
				continue
			}
			connectionInGraphId.Channel.Input <- event
		}

	}
}
