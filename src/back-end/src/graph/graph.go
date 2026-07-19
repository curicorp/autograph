package graph

import (
	"backend/types"
	"sync"
)

type GraphChannels struct {
	rw          sync.RWMutex
	channelsMap map[string]chan types.EventType
}

func IdentifyHeadNodes(nodesMap *types.NodesMapKeyedOnPublicID, tailEndNodeId string) *types.NodesMapKeyedOnPublicID {
	headNodesMap := make(types.NodesMapKeyedOnPublicID)

	// If a specific node is requested, check if it's a head node first
	if tailEndNodeId != "" {
		if node, exists := (*nodesMap)[tailEndNodeId]; exists {
			if len(node.Connections.Input) == 0 {
				// It's a head node, return only this one
				headNodesMap[node.ID] = node
				return &headNodesMap
			}
		}
	}

	// otherwise, just search for all head nodes
	for _, node := range *nodesMap {
		if len(node.Connections.Input) == 0 {
			headNodesMap[node.ID] = node
		}
	}

	if len(headNodesMap) == 0 {
		panic("Hold up, something isn't right here why are there no head nodes?")
	}

	return &headNodesMap
}

func NewGraphChannelsForTrackingExecutionOrder(nodesToExecute *types.NodesMapKeyedOnPublicID) *GraphChannels {
	graphChannels := GraphChannels{}
	graphChannels.channelsMap = make(map[string]chan types.EventType)

	for _, node := range *nodesToExecute {
		graphChannels.channelsMap[node.ID] = make(chan types.EventType)
	}

	return &graphChannels

}

func (graphChannels *GraphChannels) NotifyThatMyNodeHasCompleted(nodeId string) {
	if nodeId == "" {
		panic("Nil value on node id!")
	}
	graphChannels.rw.Lock()
	defer graphChannels.rw.Unlock()
	close(graphChannels.channelsMap[nodeId])
}

func (graphChannels *GraphChannels) ListenForMyParentNodesToHaveCompleted(parentNodeIds []string) {

	var wg sync.WaitGroup

	for _, nodeId := range parentNodeIds {

		if nodeId == "" {
			panic("Something has gone wrong here we should not have nil values for node ids!")
		}

		wg.Add(1)

		go func(nodeId string) {
			defer wg.Done()
			graphChannels.rw.Lock()
			defer graphChannels.rw.Unlock()
			<-graphChannels.channelsMap[nodeId]
		}(nodeId)
	}

	wg.Wait()
}
