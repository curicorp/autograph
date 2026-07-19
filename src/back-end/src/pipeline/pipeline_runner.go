package pipeline

import (
	"backend/container"
	"backend/database"
	"backend/git"
	"backend/graph"
	sse "backend/server_sent_events"
	"backend/types"
	"backend/utils"
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

const SIXTY_FOUR_BYTES int = 64

func CreatePipelineStateObjectAndEnqueue(execRequest *types.ExecutionRequest) (uuid.UUID, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "CreatePipelineStateObjectAndEnqueue", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()

	pipelineExecutionID, err := utils.GenerateUUIDV7()

	if err != nil {
		sse.SSEManager.SendEventToAllListeners(&types.PipelineLevelCompletedEvent{
			BasePipelineMetadata: types.BasePipelineMetadata{
				GraphID:             execRequest.GraphID,
				PipelineExecutionID: uuid.Nil,
				Status:              types.ExecutionStatusNodeCompletedInternalServerError,
			},
		})
		return uuid.Nil, err
	}

	pipelineState, err := PipelineManager.Create(execRequest, pipelineExecutionID)

	if err != nil {
		sse.SSEManager.SendEventToAllListeners(&types.PipelineLevelCompletedEvent{
			BasePipelineMetadata: types.BasePipelineMetadata{
				GraphID:             execRequest.GraphID,
				PipelineExecutionID: pipelineExecutionID,
				Status:              types.ExecutionStatusPipelineCompletedInternalServerError,
			},
		})
		return pipelineExecutionID, err
	}

	pipeline := &types.Pipeline{
		PipelineState: pipelineState,
	}

	// TODO, I think we need a goroutine here, if graph 1 has 10 runs queued it will block any other graph.
	err = PipelineQueueing.Enqueue(pipeline)

	if err != nil {
		// Roll back the active-pipeline registration so the graph isn't permanently
		// stuck in a phantom "running" state (which would cause Synchronise to skip it forever).
		pipelineState.Cancel()
		PipelineManager.Delete(execRequest.GraphID, pipelineExecutionID)

		sse.SSEManager.SendEventToAllListeners(&types.PipelineLevelCompletedEvent{
			BasePipelineMetadata: types.BasePipelineMetadata{
				GraphID:             execRequest.GraphID,
				PipelineExecutionID: pipelineExecutionID,
				Status:              types.ExecutionStatusPipelineCompletedInternalServerError,
			},
		})
	}

	return pipelineExecutionID, err
}

func readShellCommandBytes(shellIo io.ReadCloser) chan (string) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "readShellCommandBytes", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()
	channel := make(chan string)
	scanner := bufio.NewScanner(shellIo)

	go func() {
		defer close(channel)

		// read line by line
		for scanner.Scan() {
			str := scanner.Text()
			// fmt.Println("LINE:", str)
			if str != "" { // TODO: Maybe we should send the blank lines as is?
				channel <- str
			}
		}

		err := scanner.Err()
		if err != nil {
			fmt.Println("ERROR: ", err)
			if err == io.EOF || strings.Contains(err.Error(), "file already closed") {
				return
			}
			// TODO We'll need to extend our channel to send a struct with an error field
			panic(err)
		}
	}()

	return channel
}

func executeNode(ctx context.Context, nodeBuildId string, nodeToExecute types.Node, pipelineState *types.PipelineState) (nodeLevelCompletedEvent types.NodeLevelCompletedEvent) {

	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "executeNode", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()

	defer func() {
		if err := recover(); err != nil {
			nodeLevelCompletedEvent = types.NodeLevelCompletedEvent{
				BaseBuildMetadata: types.BaseBuildMetadata{
					Id:                  nodeBuildId,
					NodeID:              nodeToExecute.ID,
					PipelineExecutionID: pipelineState.ID,
					GraphID:             pipelineState.ExecutionRequest.GraphID,
					Status:              types.ExecutionStatusNodeCompletedInternalServerError,
				},
				DateCompleted: time.Now().UnixMilli(),
				Message:       string(types.ExecutionStatusNodeCompletedInternalServerError) + " - " + fmt.Sprintf("%v", err),
				CommitInfo:    nodeToExecute.CommitToBuild,
			}

			PersistAndEmitEvent(ctx, &nodeLevelCompletedEvent, pipelineState)

			return
		}
	}()

	nodeEnvVarsSlice := make([]string, len(pipelineState.EnvVarsSlice), len(pipelineState.EnvVarsSlice)+2)
	copy(nodeEnvVarsSlice, pipelineState.EnvVarsSlice)

	nodeCounter, err := database.GetNextNodeSequence(nodeToExecute.ID)
	if err != nil {
		event := types.NodeLevelCompletedEvent{
			BaseBuildMetadata: types.BaseBuildMetadata{
				Id:                  nodeBuildId,
				NodeID:              nodeToExecute.ID,
				PipelineExecutionID: pipelineState.ID,
				GraphID:             pipelineState.ExecutionRequest.GraphID,
				Status:              types.ExecutionStatusNodeCompletedFailed,
			},
			DateCompleted: time.Now().UnixMilli(),
			Message:       string(types.ExecutionStatusNodeCompletedFailed) + " - " + err.Error(),
			CommitInfo:    nodeToExecute.CommitToBuild,
		}

		PersistAndEmitEvent(ctx, &event, pipelineState)

		return event
	}

	// The container id is generated here (rather than inside InitContainer) so the
	// docker socket path can referenced in env vars before the container exists.
	containerId := uuid.New().String()

	nodeEnvVarsSlice = append(nodeEnvVarsSlice,
		"-e", fmt.Sprintf("AG_NODE_BUILD_ID=%v", nodeBuildId),
		"-e", fmt.Sprintf("AG_NODE_BUILD_COUNTER=%v", nodeCounter),
		"-e", fmt.Sprintf("AG_DOCKER_SOCKET=%v", container.DockerSocketPath(containerId)),
	)

	// Templating (${{ .VAR }}) is disabled for now — env vars are injected via
	// -e flags and expanded by the shell ($VAR) at runtime. Restore the dict +
	// TemplateCommand re-enable.

	workingDirectory, err := git.CopyRepo(ctx, nodeBuildId, nodeToExecute)

	if err != nil {
		event := types.NodeLevelCompletedEvent{
			BaseBuildMetadata: types.BaseBuildMetadata{
				Id:                  nodeBuildId,
				NodeID:              nodeToExecute.ID,
				PipelineExecutionID: pipelineState.ID,
				GraphID:             pipelineState.ExecutionRequest.GraphID,
				Status:              types.ExecutionStatusNodeCompletedFailed,
			},
			DateCompleted: time.Now().UnixMilli(),
			Message:       string(types.ExecutionStatusNodeCompletedFailed) + " - " + err.Error(),
			CommitInfo:    nodeToExecute.CommitToBuild,
		}

		PersistAndEmitEvent(ctx, &event, pipelineState)

		// halt execution without a repo we can't do anything
		return event
	}

	err = container.InitContainer(pipelineState.Context, workingDirectory, nodeToExecute.CommitToBuild.Sha, nodeEnvVarsSlice, containerId)

	if err != nil {
		event := types.NodeLevelCompletedEvent{
			BaseBuildMetadata: types.BaseBuildMetadata{
				Id:                  nodeBuildId,
				NodeID:              nodeToExecute.ID,
				PipelineExecutionID: pipelineState.ID,
				GraphID:             pipelineState.ExecutionRequest.GraphID,
				Status:              types.ExecutionStatusNodeCompletedFailedContainerCouldNotStart,
			},
			DateCompleted: time.Now().UnixMilli(),
			Message:       string(types.ExecutionStatusNodeCompletedFailedContainerCouldNotStart) + " - " + err.Error(),
			CommitInfo:    nodeToExecute.CommitToBuild,
		}

		PersistAndEmitEvent(ctx, &event, pipelineState)

		// halt execution without a container we can't do anything
		return event
	}

	stopContainer := sync.OnceFunc(func() {
		container.StopContainer(ctx, containerId)
	})

	defer func() {
		stopContainer()
	}()

	cmd := container.ExecuteShellCommand(pipelineState.Context, workingDirectory, containerId, nodeToExecute.Command)

	cmd.Cancel = func() error {
		stopContainer()
		return nil
	}

	select {
	case <-pipelineState.Context.Done():
		slog.Info("Build cancelled", "build_id", nodeBuildId, "node_id", nodeToExecute.ID, "pipeline_execution_id", pipelineState.ID, "debug.stack", string(debug.Stack()))

		nodeLevelCompletedEvent := types.NodeLevelCompletedEvent{
			BaseBuildMetadata: types.BaseBuildMetadata{
				Id:                  nodeBuildId,
				NodeID:              nodeToExecute.ID,
				PipelineExecutionID: pipelineState.ID,
				GraphID:             pipelineState.ExecutionRequest.GraphID,
				Status:              types.ExecutionStatusNodeCancelled,
			},
			DateCompleted: time.Now().UnixMilli(),
			Message:       string(types.ExecutionStatusNodeCancelled),
			CommitInfo:    nodeToExecute.CommitToBuild,
		}

		PersistAndEmitEvent(ctx, &nodeLevelCompletedEvent, pipelineState)

		// TODO: Rather than return and channel this can't we just update pipeline manager
		// to use a fanout pattern? We're just using this return to figure out if the node failed
		return nodeLevelCompletedEvent
	default:

		stdout, err := cmd.StdoutPipe()

		if err != nil {
			nodeLevelCompletedEvent = types.NodeLevelCompletedEvent{
				BaseBuildMetadata: types.BaseBuildMetadata{
					Id:                  nodeBuildId,
					NodeID:              nodeToExecute.ID,
					PipelineExecutionID: pipelineState.ID,
					GraphID:             pipelineState.ExecutionRequest.GraphID,
					Status:              types.ExecutionStatusNodeCompletedInternalServerError,
				},
				DateCompleted: time.Now().UnixMilli(),
				Message:       string(types.ExecutionStatusNodeCompletedInternalServerError) + " - " + err.Error(),
				CommitInfo:    nodeToExecute.CommitToBuild,
			}

			PersistAndEmitEvent(ctx, &nodeLevelCompletedEvent, pipelineState)

			return nodeLevelCompletedEvent
		}

		stderr, err := cmd.StderrPipe()

		if err != nil {
			nodeLevelCompletedEvent = types.NodeLevelCompletedEvent{
				BaseBuildMetadata: types.BaseBuildMetadata{
					Id:                  nodeBuildId,
					NodeID:              nodeToExecute.ID,
					PipelineExecutionID: pipelineState.ID,
					GraphID:             pipelineState.ExecutionRequest.GraphID,
					Status:              types.ExecutionStatusNodeCompletedInternalServerError,
				},
				DateCompleted: time.Now().UnixMilli(),
				Message:       string(types.ExecutionStatusNodeCompletedInternalServerError) + " - " + err.Error(),
				CommitInfo:    nodeToExecute.CommitToBuild,
			}

			PersistAndEmitEvent(ctx, &nodeLevelCompletedEvent, pipelineState)

			return nodeLevelCompletedEvent
		}

		err = cmd.Start()

		if err != nil {
			nodeLevelCompletedEvent = types.NodeLevelCompletedEvent{
				BaseBuildMetadata: types.BaseBuildMetadata{
					Id:                  nodeBuildId,
					NodeID:              nodeToExecute.ID,
					PipelineExecutionID: pipelineState.ID,
					GraphID:             pipelineState.ExecutionRequest.GraphID,
					Status:              types.ExecutionStatusNodeCompletedInternalServerError,
				},
				DateCompleted: time.Now().UnixMilli(),
				Message:       string(types.ExecutionStatusNodeCompletedInternalServerError) + " - " + err.Error(),
				CommitInfo:    nodeToExecute.CommitToBuild,
			}

			slog.ErrorContext(ctx, "Node failed as the command start failed", "debug.stack", string(debug.Stack()), "error", err.Error())

			PersistAndEmitEvent(ctx, &nodeLevelCompletedEvent, pipelineState)

			return nodeLevelCompletedEvent
		}

		slog.Info("Executing command", "build_id", nodeBuildId, "node_id", nodeToExecute.ID, "pipeline_execution_id", pipelineState.ID, "command", nodeToExecute.Command, "debug.stack", string(debug.Stack()))

		runningEvent := types.NodeLevelRunningEvent{
			BaseBuildMetadata: types.BaseBuildMetadata{
				Id:                  nodeBuildId,
				NodeID:              nodeToExecute.ID,
				PipelineExecutionID: pipelineState.ID,
				GraphID:             pipelineState.ExecutionRequest.GraphID,
				Status:              types.ExecutionStatusNodeRunning,
			},
			Log: types.Log{
				Timestamp: time.Now().UnixMilli(),
				Message:   string(types.ExecutionStatusNodeRunning),
			},
			CommitInfo: nodeToExecute.CommitToBuild,
		}

		PersistAndEmitEvent(ctx, &runningEvent, pipelineState)

		cmdDone := make(chan types.EventType)

		stderrChan := readShellCommandBytes(stderr)
		stdoutChan := readShellCommandBytes(stdout)

		var cmdLoggingWaitGroup sync.WaitGroup
		cmdLoggingWaitGroup.Add(2)

		go func() {
			defer cmdLoggingWaitGroup.Done()

			for line := range stdoutChan {
				slog.Info(fmt.Sprintf("STDOUT: %s", line), "debug.stack", string(debug.Stack()))
				event := types.NodeLevelRunningEvent{
					BaseBuildMetadata: types.BaseBuildMetadata{
						Id:                  nodeBuildId,
						NodeID:              nodeToExecute.ID,
						PipelineExecutionID: pipelineState.ID,
						GraphID:             pipelineState.ExecutionRequest.GraphID,
						Status:              types.ExecutionStatusNodeRunning,
					},
					Log: types.Log{
						Timestamp: time.Now().UnixMilli(),
						Message:   line,
					},
					CommitInfo: nodeToExecute.CommitToBuild,
				}

				PersistAndEmitEvent(ctx, &event, pipelineState)
			}

		}()

		go func() {

			defer cmdLoggingWaitGroup.Done()

			for line := range stderrChan {
				slog.Info(fmt.Sprintf("STDERR: %s", line), "debug.stack", string(debug.Stack()))

				event := types.NodeLevelRunningEvent{
					BaseBuildMetadata: types.BaseBuildMetadata{
						Id:                  nodeBuildId,
						NodeID:              nodeToExecute.ID,
						PipelineExecutionID: pipelineState.ID,
						GraphID:             pipelineState.ExecutionRequest.GraphID,
						Status:              types.ExecutionStatusNodeRunning,
					},
					Log: types.Log{
						Timestamp: time.Now().UnixMilli(),
						Message:   line,
					},
					CommitInfo: nodeToExecute.CommitToBuild,
				}

				PersistAndEmitEvent(ctx, &event, pipelineState)
			}
		}()

		var cmdErr error

		go func() {
			// wait for any logging to finish
			cmdLoggingWaitGroup.Wait()
			cmdErr = cmd.Wait()
			if pipelineState.Context.Err() != nil {
				slog.WarnContext(ctx, "Node cancelled", "error", pipelineState.Context.Err(), "debug.stack", string(debug.Stack()))
				cmdDone <- types.ExecutionStatusNodeCancelled
				return
			}
			if cmdErr != nil {
				slog.ErrorContext(ctx, "Command failed", "error", cmdErr.Error(), "command", nodeToExecute.Command, "exit_code", cmd.ProcessState.ExitCode(), "debug.stack", string(debug.Stack()))
				cmdDone <- types.ExecutionStatusNodeCompletedFailed
			} else {
				slog.InfoContext(ctx, "Node succeeded", "debug.stack", string(debug.Stack()))
				cmdDone <- types.ExecutionStatusNodeCompletedSuccessfully

			}
		}()

		status := <-cmdDone

		slog.Info("Status looks like this", "status", status, "debug.stack", string(debug.Stack()))

		now := time.Now().UnixMilli()

		// once both channels have been closed that means we're done
		message := string(status)
		if cmdErr != nil {
			message = string(status) + " - " + cmdErr.Error()
		}

		nodeLevelCompletedEvent := types.NodeLevelCompletedEvent{
			BaseBuildMetadata: types.BaseBuildMetadata{
				Id:                  nodeBuildId,
				NodeID:              nodeToExecute.ID,
				PipelineExecutionID: pipelineState.ID,
				GraphID:             pipelineState.ExecutionRequest.GraphID,
				Status:              status,
			},
			DateCompleted: now,
			Message:       message,
			CommitInfo:    nodeToExecute.CommitToBuild,
		}

		PersistAndEmitEvent(ctx, &nodeLevelCompletedEvent, pipelineState)

		return nodeLevelCompletedEvent
	}
}

func RunPipeline(ctx context.Context, pipelineState *types.PipelineState) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "RunPipeline", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()

	cancelled := false

	hasFailed := false

	// pipelineState.EnvVarsDict["RUN_ID"] = pipelineState.ID.String()
	// pipelineState.EnvVarsDict["RUN_COUNTER"] = fmt.Sprintf("%d", pipelineState.Counter)
	// TODO: This is a bit of hack to get the pipeline generated IDs into the container for an end user to use. Tidy this up and maybe stop having slice and dict variants?
	pipelineState.EnvVarsSlice = append(pipelineState.EnvVarsSlice,
		"-e", fmt.Sprintf("AG_PIPELINE_RUN_ID=%v", pipelineState.ID.String()),
		"-e", fmt.Sprintf("AG_PIPELINE_RUN_COUNTER=%v", pipelineState.Counter),
	)

	defer func() {
		close(pipelineState.Input)
	}()

	defer func() {
		if err := recover(); err != nil {
			EmitUnexpectedPipelineFailure(pipelineState)
		} else {
			// TODO: Me no like this can we be a bit cleaner about this and attach cancellation to the pipeline manager struct?
			var status types.EventType
			if cancelled {
				status = types.ExecutionStatusPipelineCancelled
			} else if hasFailed {
				status = types.ExecutionStatusPipelineCompletedFailed
			} else {
				status = types.ExecutionStatusPipelineCompleted
			}
			payload := types.PipelineLevelCompletedEvent{
				BasePipelineMetadata: types.BasePipelineMetadata{
					Status:              status,
					PipelineExecutionID: pipelineState.ID,
					GraphID:             pipelineState.ExecutionRequest.GraphID,
				},
			}
			pipelineState.Input <- &payload
		}
	}()

	pipelineLevelStartedEvent := types.PipelineLevelStartedEvent{
		BasePipelineMetadata: types.BasePipelineMetadata{
			Status:              types.ExecutionStatusPipelineStarted,
			PipelineExecutionID: pipelineState.ID,
			GraphID:             pipelineState.ExecutionRequest.GraphID,
		},
	}

	pipelineState.Input <- &pipelineLevelStartedEvent

	nodes := pipelineState.ExecutionRequest.NodesMap
	nodesToExecute := make(types.NodesMapKeyedOnPublicID)

	var headNodes *types.NodesMapKeyedOnPublicID

	if pipelineState.ExecutionRequest.TailEndNodeId != "" {

		/*
		 * Work backwards: start from the tail end node and filter down the nodes until we've found the head node(s)
		 */
		stack := []types.Node{}

		visited := make(map[string]bool)
		foundHeadNodes := make(types.NodesMapKeyedOnPublicID)
		tailNode := nodes[pipelineState.ExecutionRequest.TailEndNodeId]

		stack = append(stack, tailNode)

		for len(stack) > 0 {
			node := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			visited[node.ID] = true

			nodesToExecute[node.ID] = nodes[node.ID]

			if len(node.Connections.Input) == 0 {
				foundHeadNodes[node.ID] = node
				continue
			}

			for _, parentNodeId := range node.Connections.Input {
				if !visited[parentNodeId] {
					stack = append(stack, nodes[parentNodeId])
				}
			}
		}

		headNodes = &foundHeadNodes
	} else {
		headNodes = graph.IdentifyHeadNodes(&nodes, pipelineState.ExecutionRequest.TailEndNodeId)
		nodesToExecute = nodes
	}

	slog.Info(fmt.Sprintf("DEBUG: Total nodes in request: %d, Head nodes: %v", 0, headNodes), "debug.stack", string(debug.Stack()))

	toRun := make(chan types.NodeToRun, len(nodesToExecute))

	completedNodes := make(chan types.BackendEvent, len(nodesToExecute))

	for _, node := range *headNodes {
		// by very definition of being a head node. no dependency can fail since they have none
		toRun <- types.NodeToRun{Node: node, DependencyStatus: types.ExcecutionStatusToDo}
	}

	inFlight := make(map[string]struct{})
	completedCount := 0

	completedRuns := make(types.NodesToOutcomeMap)

	for completedCount < len(nodesToExecute) {
		slog.Info("Loop state", "completedCount", completedCount, "total", len(nodesToExecute), "inFlight", len(inFlight), "debug.stack", string(debug.Stack()))
		select {
		case nodeToRun := <-toRun:
			inFlight[nodeToRun.Node.ID] = struct{}{}

			nodeBuildId, err := utils.GenerateUUIDV7()

			if err != nil {
				return
			}

			if nodeToRun.DependencyStatus == types.ExecutionStatusNodeDependencyFailed || nodeToRun.DependencyStatus == types.ExecutionStatusNodeCancelled {
				// fire the started event to allow the UI to change state
				dateStarted := time.Now().UnixMilli()

				backendStartedEvent := types.NodeLevelStartedEvent{
					BaseBuildMetadata: types.BaseBuildMetadata{
						Id:                  nodeBuildId.String(),
						NodeID:              nodeToRun.Node.ID,
						PipelineExecutionID: pipelineState.ID,
						GraphID:             pipelineState.ExecutionRequest.GraphID,
						Status:              types.ExecutionStatusNodeStarted,
					},
					DateStarted: dateStarted,
					Message:     string(types.ExecutionStatusNodeStarted),
					CommitInfo:  nodeToRun.Node.CommitToBuild,
				}

				PersistAndEmitEvent(ctx, &backendStartedEvent, pipelineState)

				backendCompletedEvent := types.NodeLevelCompletedEvent{
					BaseBuildMetadata: types.BaseBuildMetadata{
						Id:                  nodeBuildId.String(),
						NodeID:              nodeToRun.Node.ID,
						PipelineExecutionID: pipelineState.ID,
						GraphID:             pipelineState.ExecutionRequest.GraphID,
						Status:              nodeToRun.DependencyStatus,
					},
					// We'll just use the same timestamp for now...
					DateCompleted: dateStarted,
					Message:       string(nodeToRun.DependencyStatus),
					CommitInfo:    nodeToRun.Node.CommitToBuild,
				}

				PersistAndEmitEvent(ctx, &backendCompletedEvent, pipelineState)

				// TODO: Rather than walking the whole graph and sending an event each time, I wonder if we should just walk the whole graph, accumulate
				// all of the nodes to mark as failed dep and flush that once?
				completedNodes <- &backendCompletedEvent

			} else {

				// fire and forget
				go func() {
					slog.Info("Executing node", "node_id", nodeToRun.Node.ID, "pipeline_execution_id", pipelineState.ID, "debug.stack", string(debug.Stack()))

					dateStarted := time.Now().UnixMilli()

					backendStartedEvent := types.NodeLevelStartedEvent{
						BaseBuildMetadata: types.BaseBuildMetadata{
							Id:                  nodeBuildId.String(),
							NodeID:              nodeToRun.Node.ID,
							PipelineExecutionID: pipelineState.ID,
							GraphID:             pipelineState.ExecutionRequest.GraphID,
							Status:              types.ExecutionStatusNodeStarted,
						},
						DateStarted: dateStarted,
						Message:     string(types.ExecutionStatusNodeStarted),
						CommitInfo:  nodeToRun.Node.CommitToBuild,
					}

					err := PersistAndEmitEvent(ctx, &backendStartedEvent, pipelineState)

					if err != nil {
						return
					}

					completedNode := executeNode(ctx, nodeBuildId.String(), nodeToRun.Node, pipelineState)
					completedNodes <- &completedNode
					slog.Info("Finished execution node", "node_id", nodeToRun.Node.ID, "pipeline_execution_id", pipelineState.ID, "debug.stack", string(debug.Stack()))
				}()

			}

		// execute
		case backendEvent := <-completedNodes:

			// do something
			outcome := backendEvent.GetEventType()

			completedCount++

			nodeId := backendEvent.GetNodeId()

			delete(inFlight, nodeId)

			node, ok := nodesToExecute[nodeId]

			if !ok {
				panic("missing!")
			}

			completedRuns[nodeId] = outcome

			nodeHasFailed := outcome == types.ExecutionStatusNodeCompletedFailed || outcome == types.ExecutionStatusNodeCompletedFailedContainerCouldNotStart || outcome == types.ExecutionStatusNodeCompletedInternalServerError || outcome == types.ExecutionStatusNodeDependencyFailed
			nodeCancelled := outcome == types.ExecutionStatusNodeCancelled

			if nodeHasFailed {
				hasFailed = true
			}

			if nodeCancelled {
				cancelled = true
			}

			for _, childNodePublicID := range node.Connections.Output {

				// skip if already in flight or already completed, this happens in a failure scenario where we immediately enquee the failed run to notify children of a failed run
				if _, alreadyInFlight := inFlight[childNodePublicID]; alreadyInFlight {
					continue
				}
				_, alreadyDone := completedRuns[childNodePublicID]
				if alreadyDone {
					continue
				}

				childNode, ok := nodesToExecute[childNodePublicID]

				if !ok {
					panic("!!!!!")
				}

				if nodeHasFailed {
					// fire immediately, don't wait for other parents
					toRun <- types.NodeToRun{DependencyStatus: types.ExecutionStatusNodeDependencyFailed, Node: childNode}
				} else if nodeCancelled {
					toRun <- types.NodeToRun{DependencyStatus: types.ExecutionStatusNodeCancelled, Node: childNode}
				} else {
					// only schedule if ALL parents done
					allDependenciesCompleted := true
					for _, parentNodeId := range childNode.Connections.Input {
						if _, completed := completedRuns[parentNodeId]; !completed {
							allDependenciesCompleted = false
							break
						}
					}
					if allDependenciesCompleted {
						toRun <- types.NodeToRun{DependencyStatus: types.ExcecutionStatusToDo, Node: childNode}
					}
				}
			}

		}
	}

	slog.Debug("Pipeline runner has completed", "hasFailed", hasFailed, "cancelled", cancelled, "pipelineId", pipelineState.ID, "debug.stack", string(debug.Stack()))

}

func PersistAndEmitEvent(ctx context.Context, event types.BackendEvent, pipelineState *types.PipelineState) error {
	/*
		 * We always handle events in two phases
			* the first is persisting it to disk
			* once done, depending on the return value we'll either just send a pipeline completed event with an internal
			* server error to abort the whole pipeline, or alternatively mark if the node was deleted by the user
			* whilst the pipeline is running and attach the build id for the client to use
	*/

	writeToDeletedNode, err := database.PersistBackendEvent(event)

	if err != nil {
		slog.ErrorContext(ctx, "Failed to persist backend event to disk", slog.String("error", err.Error()), slog.String("event", string(event.GetEventType())))
		EmitUnexpectedPipelineFailure(pipelineState)
		// Not great, but will do for now, the db is not working so we will immediately halt everything
		os.Exit(1)
	} else {
		event.SetDeletedNode(writeToDeletedNode)
		pipelineState.Input <- event
	}

	return err
}

func EmitUnexpectedPipelineFailure(pipelineState *types.PipelineState) {
	pipelineState.Input <- &types.PipelineLevelCompletedEvent{
		BasePipelineMetadata: types.BasePipelineMetadata{
			// TODO: Probably worth making a database variant
			Status:              types.ExecutionStatusPipelineCompletedInternalServerError,
			PipelineExecutionID: pipelineState.ID,
			GraphID:             pipelineState.ExecutionRequest.GraphID,
		},
	}
}
