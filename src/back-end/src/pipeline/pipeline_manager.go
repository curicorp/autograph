package pipeline

import (
	"backend/database"
	sse "backend/server_sent_events"
	"backend/types"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"

	"github.com/google/uuid"
)

type ActivePipelines struct {
	sync.RWMutex
	PipelineStates map[int64]map[uuid.UUID]*types.PipelineState
}

var PipelineManager = &ActivePipelines{
	PipelineStates: make(map[int64]map[uuid.UUID]*types.PipelineState),
}

func (ActivePipelines *ActivePipelines) GetActivelyRunningGraphs() []int64 {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "GetActivelyRunningGraphs", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()
	activeGraphs := []int64{}
	ActivePipelines.RLock()
	for keys := range ActivePipelines.PipelineStates {
		activeGraphs = append(activeGraphs, keys)
	}
	defer ActivePipelines.RUnlock()
	return activeGraphs
}

// TODO Move into pipeline queue ? Or name clearer? This is a consumer after all..
func (activePipelines *ActivePipelines) consumeEvents(state *types.PipelineState) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "consumeEvents", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()
	for event := range state.Input {

		eventStart := time.Now()

		state.Queue.Lock()
		state.Queue.Messages = append(state.Queue.Messages, event)
		state.Queue.Unlock()

		// Serialize event to JSON for logging
		eventJSON, err := json.Marshal(event)
		if err != nil {
			slog.ErrorContext(state.Context, "Failed to marshal event", "pipeline_id", state.ID, "error", err, "debug.stack", string(debug.Stack()))
		} else {
			slog.InfoContext(state.Context, "Event received", "pipeline_id", state.ID, "event", string(eventJSON), "debug.stack", string(debug.Stack()))
		}

		sse.SSEManager.SendEventToAllListeners(event)

		slog.InfoContext(state.Context, "Event consumed", "pipeline_id", state.ID, "event_type", event.GetEventType(), "duration_ms", time.Since(eventStart).Milliseconds(), "debug.stack", string(debug.Stack()))
	}
	// Channel closed - pipeline finished (normal completion or cancellation).
	// The sender (RunPipeline) always sends final events before closing the channel,
	// so all events including cancellation events have been processed above.
	activePipelines.Delete(state.ExecutionRequest.GraphID, state.ID)

	activePipelines.Lock()
	activePipelineCount := len(activePipelines.PipelineStates[state.ExecutionRequest.GraphID])
	activePipelines.Unlock()

	slog.InfoContext(state.Context, "Pipeline finished", "pipeline_id", state.ID, "active_pipelines", activePipelineCount, "debug.stack", string(debug.Stack()))
}

func (activePipelines *ActivePipelines) CancelAllThePipelines() {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "CancelAllThePipelines", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()
	// drain everything
	activePipelines.Lock()
	for graphId, pipeline := range activePipelines.PipelineStates {
		for executionId, obj := range pipeline {
			slog.InfoContext(context.TODO(), "Cancelling pipeline", "pipeline_id", executionId, "graph_id", graphId, "debug.stack", string(debug.Stack()))
			obj.Cancel()
			slog.InfoContext(context.TODO(), "Pipeline cancelled", "pipeline_id", executionId, "graph_id", graphId, "debug.stack", string(debug.Stack()))
		}
	}
	activePipelines.Unlock()
}

func (activePipelines *ActivePipelines) Read(graphId int64, uuid uuid.UUID) (*types.PipelineState, bool) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "Read", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()
	activePipelines.RLock()
	pipelineState, exists := activePipelines.PipelineStates[graphId][uuid]
	activePipelines.RUnlock()
	activePipelines.LogActivePipelines()
	return pipelineState, exists
}

func (activePipelines *ActivePipelines) MustRead(graphId int64, uuid uuid.UUID) *types.PipelineState {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "MustRead", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()
	activePipelines.RLock()
	pipelineState, exists := activePipelines.PipelineStates[graphId][uuid]
	if !exists {
		panic("Pipeline object does not exist")
	}
	activePipelines.RUnlock()
	activePipelines.LogActivePipelines()
	return pipelineState
}

func (activePipelines *ActivePipelines) MustReadAllByGraphId(graphId int64) map[uuid.UUID]*types.PipelineState {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "MustReadAllByGraphId", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()
	activePipelines.RLock()
	pipelineState, exists := activePipelines.PipelineStates[graphId]
	if !exists {
		panic("Pipeline object does not exist")
	}
	activePipelines.RUnlock()
	activePipelines.LogActivePipelines()
	return pipelineState
}

func (activePipelines *ActivePipelines) ReadAllByGraphId(graphId int64) (map[uuid.UUID]*types.PipelineState, bool) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "ReadAllByGraphId", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()
	activePipelines.RLock()
	pipelineState, exists := activePipelines.PipelineStates[graphId]
	activePipelines.RUnlock()
	activePipelines.LogActivePipelines()
	return pipelineState, exists
}

func (activePipelines *ActivePipelines) Create(execRequest *types.ExecutionRequest, pipelineUUID uuid.UUID) (*types.PipelineState, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "Create", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()
	ctx, cancel := context.WithCancel(context.Background())

	allEnvVarsDict, err := database.GetAllEnvVars(execRequest.GraphID)

	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to get all env vars: %w", err)
	}

	allEnvVarsSlice := []string{}

	for envVarKey, envVarValue := range allEnvVarsDict {
		allEnvVarsSlice = append(allEnvVarsSlice, "-e", fmt.Sprintf("%v=%v", envVarKey, envVarValue))
	}

	counter, err := database.GetNextGraphSequence(execRequest.GraphID)

	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to get next graph sequence counter for graph %d: %w", execRequest.GraphID, err)
	}

	pipelineState := &types.PipelineState{
		ID:      pipelineUUID,
		Context: ctx,
		Cancel:  cancel,
		Input:   make(chan types.BackendEvent),
		Queue: types.MessageQueue{
			Messages: []types.BackendEvent{},
		},
		EnvVarsSlice: allEnvVarsSlice,
		// EnvVarsDict:      allEnvVarsDict,
		Counter:          counter,
		ExecutionRequest: execRequest,
	}

	activePipelines.Lock()
	if activePipelines.PipelineStates[execRequest.GraphID] == nil {
		activePipelines.PipelineStates[execRequest.GraphID] = make(map[uuid.UUID]*types.PipelineState)
	}
	activePipelines.PipelineStates[execRequest.GraphID][pipelineUUID] = pipelineState
	activePipelines.Unlock()

	go activePipelines.consumeEvents(pipelineState)

	activePipelines.LogActivePipelines()

	return pipelineState, nil
}

func (activePipelines *ActivePipelines) Delete(graphId int64, uuid uuid.UUID) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "Delete", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()
	activePipelines.Lock()
	delete(activePipelines.PipelineStates[graphId], uuid)
	pipelines := activePipelines.PipelineStates[graphId]
	if len(pipelines) == 0 {
		delete(activePipelines.PipelineStates, graphId)
	}
	activePipelines.Unlock()
	if len(pipelines) == 0 {
		sse.SSEManager.CleanupClosedConnections(graphId)
	}
	activePipelines.LogActivePipelines()
}

func (activePipelines *ActivePipelines) LogActivePipelines() {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "LogActivePipelines", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()
	activePipelines.RLock()
	keys := make([]string, 0, len(activePipelines.PipelineStates))
	for _, v := range activePipelines.PipelineStates {
		for ik := range v {
			keys = append(keys, ik.String())
		}
	}
	slog.InfoContext(context.TODO(), "Active pipeline state is currently this", "pipelines", keys, "debug.stack", string(debug.Stack()))
	activePipelines.RUnlock()
}

func (activePipelines *ActivePipelines) GetAllMessagesForGraph(graphId int64) []types.BackendEvent {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "GetAllMessagesForGraph", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()

	activePipelines.Lock()
	pipelines, exists := activePipelines.PipelineStates[graphId]
	activePipelines.Unlock()
	if !exists {
		slog.InfoContext(context.TODO(), "No pipelines are active at present. Unable to get all messages for graph", "debug.stack", string(debug.Stack()))
		return []types.BackendEvent{}
	}

	allMessages := []types.BackendEvent{}

	for _, pipeline := range pipelines {
		pipeline.Queue.RLock()
		allMessages = append(allMessages, pipeline.Queue.Messages...)
		pipeline.Queue.RUnlock()
	}

	// TODO some sort of sorting

	return allMessages
}
