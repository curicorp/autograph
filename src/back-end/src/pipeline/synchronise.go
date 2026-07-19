package pipeline

import (
	"backend/container"
	"backend/database"
	"backend/git"
	sse "backend/server_sent_events"
	"backend/types"
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"time"

	"github.com/google/uuid"
)

func Synchronise(ctx context.Context) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "Synchronise", "duration_ms", time.Since(start).Milliseconds(), "debug.stack", string(debug.Stack()))
	}()

	// pull image in case base image does not exist to avoid a fanout of a cold start to every node
	err := container.PullBaseImages(ctx)

	if err != nil {
		event := types.PipelineLevelCompletedEvent{
			BasePipelineMetadata: types.BasePipelineMetadata{
				PipelineExecutionID: uuid.Nil,
				GraphID:             0,
				Status:              types.ExcecutionStatusSyncFailed,
			},
		}
		sse.SSEManager.SendMessageToEveryListenerEveryGraph(&event)
		return
	}

	globalSettings, err := database.GetGlobalSettings()

	if err != nil {
		// TODO: We need a brand new event type here instead of nilling these two fields out
		event := types.PipelineLevelCompletedEvent{
			BasePipelineMetadata: types.BasePipelineMetadata{
				PipelineExecutionID: uuid.Nil,
				GraphID:             0,
				Status:              types.ExcecutionStatusSyncFailed,
			},
		}
		slog.Error("Failed to get github token", "error", err, "debug.stack", string(debug.Stack()))
		sse.SSEManager.SendMessageToEveryListenerEveryGraph(&event)
		return
	}

	graphsToNodesMap, graphError := database.GetAllGraphSettingsPerNode(globalSettings.UseLocalRepo)

	if graphError != nil {
		// TODO: We need a brand new event type here instead of nilling these two fields out
		event := types.PipelineLevelCompletedEvent{
			BasePipelineMetadata: types.BasePipelineMetadata{
				PipelineExecutionID: uuid.Nil,
				GraphID:             0,
				Status:              types.ExcecutionStatusSyncFailed,
			},
		}
		slog.Error("Failed to get graph settings per node", "error", graphError, "debug.stack", string(debug.Stack()))
		sse.SSEManager.SendMessageToEveryListenerEveryGraph(&event)
		return
	}

	activeGraphs := PipelineManager.GetActivelyRunningGraphs()

	for _, graphId := range activeGraphs {
		/*
			this is a crap way of dealing with overlapping synchronise calls
			i.e. don't repeatedly queue the same graph if the last sync call didn't complete
			we should be way more intelligent about this
		*/
		delete(graphsToNodesMap, graphId)
	}

	deduplicatedCallMap := make(map[string]types.FooBar)

	deduplicatedRepoMap := make(map[string]types.FooBar)

	repoToGraphErrorsMap := make(map[int64]string)

	commitMap := make(map[string]types.Commit)

	repoMap := make(map[string]string)

	// First step: optimisation.
	// Deduplicate all api calls; multiple nodes across multiple graphs could all point at the same grain of repo/org/branch
	for _, nodesMap := range graphsToNodesMap {
		for _, data := range nodesMap {

			// TODO: Flawed, what if they stuffed in myorgrepo + "" + "main" is the same "myorg" + "repo" + "main". Returns the same string
			// Fix to avoid collisions
			compositeKey := data.GitSettings.Organisation + data.GitSettings.Repository + data.GitSettings.Branch
			if _, ok := deduplicatedCallMap[compositeKey]; !ok {
				deduplicatedCallMap[compositeKey] = types.FooBar{
					GitSettings:    data.GitSettings,
					ImpactedGraphs: make(map[int64]struct{}),
				}
				deduplicatedCallMap[compositeKey].ImpactedGraphs[data.GraphID] = struct{}{}
			} else {
				deduplicatedCallMap[compositeKey].ImpactedGraphs[data.GraphID] = struct{}{}
			}

			// the data grain is different here
			// we bare clone entire repos, not selective branches
			// TODO: Test our performance when we use the per branch grain?
			// My initial tests showed there is tradeoff here; git is very efficient
			// and will deduplicate data when two branches reference the same file.
			// So whilst it might seem better to just selectively retrieve branches i.e. git count-objects -v returns a smaller number,
			// if CI is retrieving multiple branches on the same repo and we store the bare repos in different folders, then
			// assuming 90% of the content of each repo's .git folders was identical we'd waste a bunch of disk space.
			deduplicatedRepoKey := data.GitSettings.Organisation + data.GitSettings.Repository
			if _, ok := deduplicatedRepoMap[deduplicatedRepoKey]; !ok {
				deduplicatedRepoMap[deduplicatedRepoKey] = types.FooBar{
					GitSettings:    data.GitSettings,
					ImpactedGraphs: make(map[int64]struct{}),
				}
			} else {
				deduplicatedRepoMap[deduplicatedRepoKey].ImpactedGraphs[data.GraphID] = struct{}{}
			}
		}
	}

	for compositeKey, gitConfigForRepoRetrieval := range deduplicatedRepoMap {

		doesRepoExist, err := git.DoesRepoExist(ctx, gitConfigForRepoRetrieval.GitSettings)

		if err != nil {
			if ctx.Err() != nil {
				slog.Warn("Synchronise cancelled mid-request, bailing out", "debug.stack", string(debug.Stack()))
				return
			}

			slog.ErrorContext(ctx, "failed to check if repo exists", slog.String("error", err.Error()), slog.String("organisation", gitConfigForRepoRetrieval.GitSettings.Organisation), slog.String("repository", gitConfigForRepoRetrieval.GitSettings.Repository), "debug.stack", string(debug.Stack()))

			for graphID := range gitConfigForRepoRetrieval.ImpactedGraphs {
				// TODO: We should supply the error messages
				repoToGraphErrorsMap[graphID] = err.Error()
				// can't even try to execute this graph, bin it
				delete(graphsToNodesMap, graphID)
			}
			continue
		}

		var repoDirectory string
		var repoErr error

		if doesRepoExist {
			repoDirectory, repoErr = git.FetchLatest(ctx, gitConfigForRepoRetrieval.GitSettings, globalSettings.GithubToken)
		} else {
			if !gitConfigForRepoRetrieval.GitSettings.UseLocalRepo {
				repoDirectory, repoErr = git.MirrorRepo(ctx, gitConfigForRepoRetrieval.GitSettings, globalSettings.GithubToken)
			} else {
				// we do not need to do a mirror we already have the repo on our server, and it's being pushed to as a remote by end users
				// but if we land in here that's a problem as it means the user hasn't configured the repo on the build server
				for graphID := range gitConfigForRepoRetrieval.ImpactedGraphs {
					// TODO: We should supply the error messages
					repoToGraphErrorsMap[graphID] = fmt.Errorf("Use local repo flag has been set, but the repo %v-%v is not available on the build server!", gitConfigForRepoRetrieval.GitSettings.Organisation, gitConfigForRepoRetrieval.GitSettings.Repository).Error()
					// can't even try to execute this graph, bin it
					delete(graphsToNodesMap, graphID)
				}
			}
		}

		if repoErr != nil {
			if ctx.Err() != nil {
				slog.Warn("Synchronise cancelled mid-request, bailing out", "debug.stack", string(debug.Stack()))
				return
			}

			slog.ErrorContext(ctx, "failed to clone repo or fetch latest I dunno TODO rewrite this msg", slog.String("error", repoErr.Error()), slog.String("organisation", gitConfigForRepoRetrieval.GitSettings.Organisation), slog.String("repository", gitConfigForRepoRetrieval.GitSettings.Repository), "debug.stack", string(debug.Stack()))

			for graphID := range gitConfigForRepoRetrieval.ImpactedGraphs {
				repoToGraphErrorsMap[graphID] = repoErr.Error()
				// can't even try to execute this graph, bin it
				delete(graphsToNodesMap, graphID)
			}

			continue
		}

		repoMap[compositeKey] = repoDirectory
	}

	// Step two: make the calls to get the commit data
	// TODO: Batching calls to speed this up
	// TODO: I think we can just do this in the same loop above? In fact we might just be able to merge all three loops hmm...
	for compositeKey, config := range deduplicatedCallMap {
		commit, err := git.GetLatestCommitInfo(ctx, config.GitSettings)

		if err != nil {
			if ctx.Err() != nil {
				slog.Warn("Synchronise cancelled mid-request, bailing out", "debug.stack", string(debug.Stack()))
				return
			}

			slog.ErrorContext(ctx, "failed to get latest commit for repository", slog.String("error", err.Error()), slog.String("organisation", config.GitSettings.Organisation), slog.String("repository", config.GitSettings.Repository), "debug.stack", string(debug.Stack()))

			for graphID := range config.ImpactedGraphs {
				repoToGraphErrorsMap[graphID] = err.Error()
				// can't even try to execute this graph, bin it
				delete(graphsToNodesMap, graphID)
			}

			continue

		}

		commitMap[compositeKey] = *commit
	}

	// Step 3: after waiting for all calls to do their thing,
	// did any of the calls fail? Send an event for each graph that failed
	// Why not fail faster? A given graph could have multiple repos in it, so we just wait for all calls to complete
	// so we can fire a single server sent event error
	for graphId, errorMsg := range repoToGraphErrorsMap {
		event := types.PipelineLevelCompletedEvent{
			BasePipelineMetadata: types.BasePipelineMetadata{
				PipelineExecutionID: uuid.Nil,
				GraphID:             graphId,
				Status:              types.ExcecutionStatusSyncFailed,
			},
			Message: errorMsg,
		}
		slog.Error("Failed to get graph settings per node", "graphId", graphId, "debug.stack", string(debug.Stack()))
		sse.SSEManager.SendEventToAllListeners(&event)
	}

	graphsToExecute := make(map[int64]struct{})

	// Step 4: For any remaining graphs, identify if anything changed
	// TODO: We can probably just merge again with the other loops
	for graphId, nodesMap := range graphsToNodesMap {
		// Find out if any node has changed since the last build.
		// We're keeping this pretty dumb at this stage and a single node change will trigger a full rebuild
		// of the graph.
		// TODO: We should be more intelligent here and find the subset of the graph that changed now.
		for nodeId, node := range nodesMap {
			compositeKey := node.GitSettings.Organisation + node.GitSettings.Repository + node.GitSettings.Branch

			// if the node hasn't been built yet we don't want to just auto trigger a new build that would be confusing to the end user
			hasNodeBeenBuiltYet := node.LatestBuiltSha != ""

			if hasNodeBeenBuiltYet && commitMap[compositeKey].Sha != node.LatestBuiltSha {
				// if the fetched commit is different from the last built sha then something has changed in the graph and we must execute that graph
				graphsToExecute[graphId] = struct{}{}
			}

			// even if something hasn't changed on this node, we still mark the latest commit to build just in case another node HAS changed or a full rebuild happens
			node.CommitToBuild = commitMap[compositeKey]
			node.CloneRepoPath = repoMap[node.GitSettings.Organisation+node.GitSettings.Repository]

			graphsToNodesMap[graphId][nodeId] = node
		}
	}

	if len(graphsToExecute) == 0 {
		slog.InfoContext(ctx, "No graphs were executed at this time", "debug.stack", string(debug.Stack()))
		return
	}

	// step 5: execute the remaining graphs
	for graphId := range graphsToExecute {
		slog.InfoContext(ctx, "Triggering a build", "commit_ref", "HEAD", "graph_id", graphId, "debug.stack", string(debug.Stack()))

		execRequest := &types.ExecutionRequest{
			GraphID:       graphId,
			TailEndNodeId: "", // walk every node
			NodesMap:      graphsToNodesMap[graphId],
			GithubToken:   globalSettings.GithubToken,
		}

		start := time.Now()
		_, err := CreatePipelineStateObjectAndEnqueue(execRequest)
		end := time.Now()
		fmt.Printf("This took %v milliseconds\n", end.Sub(start).Milliseconds())

		if err != nil {
			slog.ErrorContext(ctx, "Failed to create pipeline state object and enqueue", "error", err.Error(), "debug.stack", string(debug.Stack()))
		}
	}

}
