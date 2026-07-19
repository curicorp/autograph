package pipeline

import (
	"backend/types"
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"
)

type PipelineQueue struct {
	sync.RWMutex
	Pipelines map[int64]chan *types.Pipeline
}

var PipelineQueueing = &PipelineQueue{
	Pipelines: make(map[int64]chan *types.Pipeline),
}

func (pipelineQueue *PipelineQueue) Enqueue(pipeline *types.Pipeline) error {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "Enqueue", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()

	slog.Info("Enqueueing pipeline", slog.Int64("graph_id", pipeline.PipelineState.ExecutionRequest.GraphID), slog.String("execution_id", string(pipeline.PipelineState.ID.String())), "debug.stack", string(debug.Stack()))
	pipelineQueue.RLock()
	ch, exists := pipelineQueue.Pipelines[pipeline.PipelineState.ExecutionRequest.GraphID]
	pipelineQueue.RUnlock()

	if !exists || ch == nil {
		return fmt.Errorf("enqueue attempted for graph %v but no pipeline queue exists", pipeline.PipelineState.ExecutionRequest.GraphID)
	}

	select {
	case ch <- pipeline:
		slog.Debug("Pipeline run sent to queue", slog.Int64("graph_id", pipeline.PipelineState.ExecutionRequest.GraphID), slog.String("execution_id", string(pipeline.PipelineState.ID.String())), "debug.stack", string(debug.Stack()))
		return nil
	case <-time.After(10 * time.Second):
		return fmt.Errorf("Queueing build timed out after 10s for graph %s. The queue is likely full", pipeline.PipelineState.ExecutionRequest.GraphID)
	}

}

func (pipelineQueue *PipelineQueue) Create(graphId int64) bool {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "Create", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()
	defer pipelineQueue.Unlock()
	pipelineQueue.Lock()
	if pipelineQueue.Pipelines[graphId] == nil {
		pipelineQueue.Pipelines[graphId] = make(chan *types.Pipeline, 50)
		return true
	} else {

		return false
	}
}

func (pipelineQueue *PipelineQueue) Listen(context context.Context, graphId int64) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "Listen", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()

	pipelineQueue.RLock()
	ch := pipelineQueue.Pipelines[graphId]
	pipelineQueue.RUnlock()

	if ch == nil {
		slog.ErrorContext(context, "listen attempted for graph %s but no pipeline queue exists", "graph_id", graphId, "pipeline_map", pipelineQueue.Pipelines, "debug.stack", string(debug.Stack()))
		return
	}

	slog.Info("Listening on graph", "graph_id", graphId, "debug.stack", string(debug.Stack()))

	for {
		select {
		case <-context.Done():
			return
		case pipeline, ok := <-ch:
			if !ok {
				panic("How did this happen? TODO")
			}

			slog.DebugContext(context, "Consumed a pipeline from the queue to run", "pipeline id", pipeline.PipelineState.ID, "debug.stack", string(debug.Stack()))
			RunPipeline(context, pipeline.PipelineState)
			slog.DebugContext(context, "Finished the queue pipeline run", "pipeline id", pipeline.PipelineState.ID, "debug.stack", string(debug.Stack()))
		}
	}

}
