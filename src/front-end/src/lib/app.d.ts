import type { SvelteComponent } from 'svelte';
import type NodeComponent from './components/node.svelte';
import type CordComponent from './components/cord.svelte';
import type DraggedCordComponent from './components/dragged-cord.svelte';
import type { ConnectorType, EventType } from './enums';
import type Git from './components/git.svelte';
import type { Writable } from 'svelte/store';
import type { SvelteMap, SvelteSet } from 'svelte/reactivity';

export type PipelineStatus = {
	running: boolean;
	pipelineExecutionId: string;
};

export type BackendFailure = {
	count: number;
	eventType: EventType | null;
	errorMessage: string;
};

export type EventResponse = {
	eventType: EventType;
	data:
		| NodeLevelEventStarted
		| NodeLevelEventRunning
		| NodeLevelEventCompleted
		| PipelineStartedEvent
		| PipelineCompletedEvent;
};

export type RepoFieldValidationResult = {
	valid: boolean;
	fieldsToFillIn: string[];
};

export type DraggedCord = {
	originNodeId: string;
	coordinates: CordCoordinates;
};

export type Cord = {
	inputNodeId: string;
	outputNodeId: string;
	coordinates: CordCoordinates;
	Component: typeof CordComponent;
};

export type NewCord = {
	inputNodeId: string;
	outputNodeId: string;
	animationCount: number;
};

export type HistoryManager = {
	record: (command: Command) => void;
	execute: (command: Command) => void;
	undo: () => void;
	redo: () => void;
};

export type Command = {
	call: () => void;
	undo: () => void;
};

export type CordMap = Map<string, NewCord>;

export type CyclicParams = {
	source: string;
	target: string;
	nodes: NodesMap;
};

export type CyclicResult = {
	isCycle: boolean;
	nodesVisited: Map<string, boolean>;
};

export type Connectors = {
	input: {
		id: string;
		connectedNodeIds: SvelteSet<string>;
	};
	output: {
		id: string;
		connectedNodeIds: SvelteSet<string>;
	};
};

export type GraphNode = {
	id: string;
	name: string;
	failed: boolean;
	running: boolean;
	gitSettings: GitSettings;
	markedForDeletion: boolean;
	connectors: Connectors;
	command: string | null;
	builds: BuildsHashMap;
	coordinates: Vector2D;
};

export type BuildsHashMap = SvelteMap<string, Build>;
export type BuildGraphHashMap = Map<string, NodeToBuildHashMap>; // graphId -> NodeToBuildHashMap

export type Build = {
	id: string;
	nodeId: string;
	pipelineExecutionId: string;
	logs: BuildLog[];
	status: EventType;
	dateStarted: number;
	dateCompleted: number?;
	commitInfo: CommitInfo;
	failedDirectParentNodeIds: Set;
};

export type BuildLog = {
	timestamp: Date;
	message: string;
};

export type BuildLogNode = {
	data: BuildLog;
	next: BuildLogNode;
};

export type CordCoordinates = {
	x1: number;
	y1: number;
	x2: number;
	y2: number;
};

export type Connector = {
	id: string;
	type: ConnectorType;
	coordinates: {
		x: number;
		y: number;
	};
	connections: Set<string>;
};

export type GraphNodeHashMap = Map<string, GraphNode>;

export type Vector2D = {
	x: number;
	y: number;
};

export type ActionMotionConfig = {
	startScale: number;
	tweenDuration: number;
	easing: (t: number) => number;
};

export type MouseGraph = {
	coordinates: Vector2D;
	isHoldingMouseDown: boolean;
};

export type currentlySelectedNode = HTMLElement | null;

export type BaseBuildMetadata = {
	id: string;
	nodeId: string;
	pipelineExecutionId: string;
	status: EventType;
};

export type NodeLevelEventStarted = BaseBuildMetadata & {
	dateStarted: number;
	message: string;
	commitInfo: CommitInfo;
	isDeletedNode: boolean;
};

export type PipelineLevelEventStarted = BaseBuildMetadata & {
	pipelineExecutionId: string;
};

export type PipelineLevelEventCompleted = BaseBuildMetadata & {
	pipelineExecutionId: string;
	message: string;
};

export type PipelineLevelEventCompleted = BaseBuildMetadata & {
	pipelineExecutionId: string;
};

export type NodeLevelEventRunning = BaseBuildMetadata & {
	log: Log;
	commitInfo: CommitInfo;
	isDeletedNode: boolean;
};

export type CommitInfo = {
	id: string;
	sha: string;
	repository: string;
	author: string;
	message: string;
	dateCreated: string;
};

export type NodeLevelEventCompleted = BaseBuildMetadata & {
	status: EventType;
	dateCompleted: number;
	message: string;
	commitInfo: CommitInfo;
	isDeletedNode: boolean;
};

export type Log = {
	timestamp: Date;
	message: string;
};

export type TriggerSyncRequest = {
	graphId: string;
};

export type TriggerProgressRequest = {
	graphId: string;
};

export type TriggerBuildRequest = {
	commitRef: string?;
	// TODO: We can just reconstruct this on the backend, no need to upload the whole graph on a trigger build
	// nodes: {
	// 	[key: string]: {
	// 		id: string;
	// 		command: string?;
	// 		connections: {
	// 			input: string[];
	// 			output: string[];
	// 		};
	// 	};
	// };
	tailEndNodeId: string?;
	graphId: number;
};

export type Connections = {
	input: string[];
	output: string[];
};

export type BaseNode = {
	id: string;
	command: string?;
	connections: Connections;
	coordinates: Vector2D;
	name: string;
	gitSettings: GitSettings;
	markedForDeletion: boolean;
	latestBuild: Build;
};

export type BaseNodeHashMap = {
	[key: string]: BaseNode;
};

export type GitSettings = {
	organisation: string;
	branch: string;
	repository: string;
	shallowClone: boolean;
	cloneSubmodules: boolean;
};

export type CreateGraphRequest = {
	[key: string]: {
		nodes: BaseNode[];
		name: string;
		gitSettings?: GitSettings;
	};
};

export type UpdateGraphRequest = {
	[key: string]: {
		name: string;
		gitSettings?: GitSettings;
	};
};

export type SaveNodes = BaseNode[];

export type GraphRequestResponseBody = {
	metadata: GraphMetadata;
	nodes: BaseNodeHashMap;
};

export type GraphMetadataRequestResponse = {
	[key: string]: GraphMetadata;
};

export type GraphMap = SvelteMap<string, GraphRequestResponseBody>;

export type NodesRequestResponse = {
	[key: string]: BaseNode;
};

export type BuildsPageData = {
	graph: GraphMetadataRequestResponse;
	builds: BuildGraphHashMap;
	projectSettings: ProjectSettings;
};

export type GraphPageData = {
	graph: GraphMetadata;
	nodes: NodesRequestResponse;
	builds: BuildGraphHashMap;
	commits: GitCommits;
	globalSettings: GlobalSettings;
	projectSettings: ProjectSettings;
};

export type Settings = {
	[key: string]: any;
};

// TODO ProjectSettings and NdoeSettings very similar, at the least can we update our graphs table to use an uuid as the primary key?
export type ProjectSettings = {
	id: number;
	name: string;
	gitSettings: GitSettings;
	envVars: EnvVars;
};

export type NodeSettings = {
	id: string;
	name: string;
	gitSettings: GitSettings;
};

export type GlobalSettings = {
	githubToken: string;
	envVars: EnvVars;
	useLocalRepo: boolean;
};

export type GitUser = {
	name: string;
	date: string;
};

export type CommitDetails = {
	author: GitUser;
	message: string;
};

export type GitCommits = CommitInf[];

export type BranchToGitCommitsMap = Map<string, GitCommits>;

export type TriggerBuildOptions = {
	tailEndNodeId: string?;
	commitRef: string?;
	graphId;
	graphName;
	nodes: NodesMap;
};

export type NodesMap = SvelteMap<string, GraphNode>;

export type EnvVar = { key: string; value: string; isSecret: boolean };

export type EnvVars = Array<EnvVar>;

export type Settings = {
	global: GlobalSettings;
	project: ProjectSettings;
};

export type NodeState = {
	status: EventType;
};

export type PanZoom = {
	displacementVector: Vector2D;
	screenSpaceDisplacementVector: Vector2D;
	motionVector: Vector2D;
	zoom: number;
	targetZoom: number;
	zoomAnchor: Vector2D;
	zoomAnimating: boolean;
	wheelZoomAccumulator: number;
};

export type GraphMetadata = {
	name: string;
	dateCreated: number;
	dateModified: number;
};

export type DialogState = {
	selectedNodeId: string;
	forceCaret: boolean;
};

export type SSEHandlerParams = {
	nodesMap: NodesMap;
	cordsMap: CordMap;
	graphName: string;
	event: MessageEvent;
};

export type BuildState = {
	isRunning: boolean;
	completed: boolean;
};

export type Option = {
	value: string;
	label: string;
};
