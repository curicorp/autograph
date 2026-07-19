import type {
	NodeLevelEventCompleted,
	NodesMap,
	NodeLevelEventRunning,
	NodeLevelEventStarted,
	PipelineLevelEventCompleted,
	PipelineLevelEventStarted
} from './app';
import { EventType } from './enums';
import { backendFailures, getRunningPipelineState, setRunningPipelineState } from './utils.svelte';
import type { Build, SSEHandlerParams } from '$lib/app.d.ts';

function reportMissingNodeSSEError(status: EventType, nodeId: string) {
	backendFailures().count += 1;
	console.error(
		`Received ${status} SSE event for node ${nodeId}, but it is missing from nodesMap and is not marked for deletion`
	);
}

const handleNodeStarted = (params: SSEHandlerParams) => {
	const response = JSON.parse(params.event.data) as NodeLevelEventStarted;
	const node = params.nodesMap.get(response.nodeId);

	if (!node) {
		if (response.isDeletedNode) {
			return;
		}
		// reportMissingNodeSSEError(response.status, response.id);
		return;
	}

	// Wrap in $state for deep reactivity
	const newBuildMetadata = $state({
		id: response.id,
		nodeId: response.nodeId,
		pipelineExecutionId: response.pipelineExecutionId,
		status: response.status,
		dateStarted: response.dateStarted,
		dateCompleted: null,
		commitInfo: response.commitInfo,
		failedDirectParentNodeIds: new Set(),
		logs: [
			{
				timestamp: new Date(response.dateStarted),
				message: response.message
			}
		]
	}) as Build;

	node.builds.set(response.id, newBuildMetadata);
};

const handleNodeRunning = (params: SSEHandlerParams) => {
	const response = JSON.parse(params.event.data) as NodeLevelEventRunning;
	const node = params.nodesMap.get(response.nodeId);

	if (!node) {
		if (response.isDeletedNode) {
			return;
		}
		// reportMissingNodeSSEError(response.status, response.id);
		return;
	}

	const build = node.builds.get(response.id);
	if (!build) {
		return;
	}

	build.commitInfo = response.commitInfo;
	build.status = response.status;
	build.logs.push({
		timestamp: new Date(response.log.timestamp),
		message: response.log.message
	});
};

const handleNodeCompleted = (params: SSEHandlerParams) => {
	const response = JSON.parse(params.event.data) as NodeLevelEventCompleted;
	const node = params.nodesMap.get(response.nodeId);

	if (!node) {
		if (response.isDeletedNode) {
			return;
		}
		// reportMissingNodeSSEError(response.status, response.id);
		return;
	}

	const build = node.builds.get(response.id);
	if (!build) {
		return;
	}

	build.logs.push({
		timestamp: new Date(response.dateCompleted!),
		message: response.message
	});

	build.commitInfo = response.commitInfo;
	build.status = response.status;
	build.dateCompleted = response.dateCompleted;
};

const handleNodeDependencyFailed = (params: SSEHandlerParams) => {
	const response = JSON.parse(params.event.data) as NodeLevelEventCompleted;
	const node = params.nodesMap.get(response.nodeId);
	if (!node) {
		if (response.isDeletedNode) {
			return;
		}
		// reportMissingNodeSSEError(response.status, response.id);
		return;
	}
	const build = node.builds.get(response.id);
	if (!build) {
		return;
	}
	build.logs.push({
		timestamp: new Date(response.dateCompleted!),
		message: response.message
	});

	build.commitInfo = response.commitInfo;
	build.status = response.status;
	build.dateCompleted = response.dateCompleted;
};

const handlePipelineStarted = (params: SSEHandlerParams) => {
	const response = JSON.parse(params.event.data) as PipelineLevelEventStarted;
	setRunningPipelineState({
		pipelineExecutionId: response.pipelineExecutionId,
		running: true
	});

	const notificationsEnabled = localStorage.getItem('enable_notifications') === 'true';

	if (notificationsEnabled) {
		new Notification(`Graph ${params.graphName} has started running`);
	}
};

const handleUnauthorised = (_params: SSEHandlerParams) => {
	// No-op handler
};

const handlePipelineCancelled = (params: SSEHandlerParams) => {
	const response = JSON.parse(params.event.data) as PipelineLevelEventCompleted;
	setRunningPipelineState({
		pipelineExecutionId: response.pipelineExecutionId,
		running: false
	});
	const notificationsEnabled = localStorage.getItem('enable_notifications') === 'true';

	if (notificationsEnabled) {
		new Notification(`Pipeline ${params.graphName} has been cancelled`);
	}
};

const handleNodeCancelled = (params: SSEHandlerParams) => {
	const response = JSON.parse(params.event.data) as NodeLevelEventCompleted;
	const node = params.nodesMap.get(response.nodeId);
	if (!node) {
		if (response.isDeletedNode) {
			return;
		}
		// reportMissingNodeSSEError(response.status, response.id);
		return;
	}
	const build = node.builds.get(response.id);
	if (!build) {
		return;
	}

	build.status = response.status;
	build.dateCompleted = response.dateCompleted;
};

const handlePipelineNotRunning = (_params: SSEHandlerParams) => {};

const handlePipelineCompleted = (params: SSEHandlerParams) => {
	const response = JSON.parse(params.event.data) as PipelineLevelEventCompleted;

	if (response.status === EventType.PipelineSyncFailed) {
		setRunningPipelineState({
			pipelineExecutionId: response.pipelineExecutionId,
			running: false
		});
		backendFailures().count += 1;
		backendFailures().errorMessage = response.message;
		backendFailures().eventType = response.status;
	} else {
		// TODO: Check for other errors
		setRunningPipelineState({
			pipelineExecutionId: response.pipelineExecutionId,
			running: false
		});
	}

	const notificationsEnabled = localStorage.getItem('enable_notifications') === 'true';

	if (notificationsEnabled) {
		if (response.status === EventType.PipelineCompleted) {
			new Notification(`Pipeline ${params.graphName} has successfully completed`);
		} else if (response.status === EventType.PipelineSyncFailed) {
			new Notification(
				`Pipeline ${params.graphName} sync failed. Check the backend logs for more info.`
			);
		} else {
			new Notification(`Pipeline ${params.graphName} has failed`);
		}
	}
};

const handlers = {
	[EventType.Unauthorised]: handleUnauthorised,
	[EventType.PipelineCancelled]: handlePipelineCancelled,
	[EventType.NodeCancelled]: handleNodeCancelled,
	[EventType.PipelineNotRunning]: handlePipelineNotRunning,
	[EventType.PipelineStarted]: handlePipelineStarted,
	[EventType.PipelineCompleted]: handlePipelineCompleted,
	[EventType.PipelineCompletedFailed]: handlePipelineCompleted,
	[EventType.PipelineSyncFailed]: handlePipelineCompleted,
	[EventType.PipelineCompletedInternalServerError]: handlePipelineCompleted,
	[EventType.NodeStarted]: handleNodeStarted,
	[EventType.NodeRunning]: handleNodeRunning,
	[EventType.NodeCompletedSuccessfully]: handleNodeCompleted,
	[EventType.NodeCompletedFailed]: handleNodeCompleted,
	[EventType.NodeCompletedInternalServerError]: handleNodeCompleted,
	[EventType.NodeCompletedFailedContainerCouldNotStart]: handleNodeCompleted,
	[EventType.NodeDependencyFailed]: handleNodeDependencyFailed
};

function createSSE(nodesMap: NodesMap, graphId: string, graphName: string) {
	let eventSource: EventSource | null;

	const reconnectDelay = 3000;

	const boundListeners = new Map<string, (e: MessageEvent) => void>();

	let reconnectTimerId: number | null = null;

	let clientSideClosure = false;

	if (!graphId) {
		throw new Error('Graph ID is required');
	}

	function attemptReconnect() {
		cleanup();

		if (reconnectTimerId) {
			clearTimeout(reconnectTimerId);
			reconnectTimerId = null;
		}

		setTimeout(() => {
			connect();
		}, reconnectDelay);
	}

	function connect() {
		eventSource = new EventSource(`/api/events?graphId=${graphId}`);
		Object.entries(handlers).forEach(([type, handler]) => {
			const wrappedHandler = (e: MessageEvent) =>
				handler({ event: e, nodesMap, graphName } as SSEHandlerParams);
			boundListeners.set(type, wrappedHandler);
			eventSource!.addEventListener(type, wrappedHandler);
		});

		// Handle errors
		eventSource.onerror = (err) => {
			console.error('err', err);
			if (eventSource?.readyState === EventSource.CLOSED && !clientSideClosure) {
				// do a retry for the end user
				attemptReconnect();
			}
		};

		eventSource.onopen = (_event) => {};
	}

	function cleanup() {
		boundListeners.entries().forEach(([type, handler]) => {
			eventSource!.removeEventListener(type, handler);
		});
		boundListeners.clear();
		eventSource!.close();
		eventSource = null;
	}

	function disconnect() {
		if (!eventSource) {
			throw new Error('EventSource is not initialized');
		}

		clientSideClosure = true;

		cleanup();
	}

	return {
		connect,
		disconnect
	};
}

export default createSSE;
