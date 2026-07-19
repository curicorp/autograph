export enum ConnectorType {
	Input = 'input',
	Output = 'output'
}

export enum InteractionType {
	Node = 'node',
	Connector = 'connector',
	Cord = 'cord'
}

export enum EventType {
	Unauthorised = 'UNAUTHORISED',
	PipelineNotRunning = 'PIPELINE_NOT_RUNNING',
	PipelineStarted = 'PIPELINE_STARTED',
	PipelineCompleted = 'PIPELINE_COMPLETED',
	PipelineCompletedFailed = 'PIPELINE_COMPLETED_FAILED',
	PipelineCancelled = 'PIPELINE_CANCELLED',
	PipelineCompletedInternalServerError = 'PIPELINE_COMPLETED_INTERNAL_SERVER_ERROR',
	PipelineSyncFailed = 'SYNC_FAILED',
	NodeCancelled = 'NODE_CANCELLED',
	NodeStarted = 'NODE_STARTED',
	NodeRunning = 'NODE_RUNNING',
	NodeCompletedSuccessfully = 'NODE_COMPLETED_SUCCESSFULLY',
	NodeCompletedFailed = 'NODE_COMPLETED_FAILED',
	NodeCompletedInternalServerError = 'NODE_COMPLETED_INTERNAL_SERVER_ERROR',
	NodeCompletedFailedContainerCouldNotStart = 'NODE_COMPLETED_CONTAINER_COULD_NOT_START',
	NodeDependencyFailed = 'NODE_DEPENDENCY_FAILED'
}

export enum NodeVisualState {
	Completed = 'COMPLETED',
	LastKnownBuild = 'LAST_KNOWN_BUILD',
	NoHistory = 'NO_HISTORY',
	BrokenUpstream = 'BROKEN_UPSTREAM',
	DependencyFailed = 'DEPENDENCY_FAILED',
	Cancelled = 'CANCELLED',
	Failed = 'FAILED',
	Running = 'RUNNING'
}

export enum ActionContext {
	Canvas = 'canvas',
	Connector = 'connector'
}
