package types

import (
	"context"
	"database/sql"
	"sync"

	"github.com/google/uuid"
)

type RespType string

type EventType string

const (
	ExcecutionStatusToDo                                     EventType = "TODO"
	ExcecutionStatusSyncFailed                               EventType = "SYNC_FAILED"
	ExcecutionStatusInternalServerError                      EventType = "INTERNAL_SERVER_ERROR"
	ExcecutionStatusUnauthorised                             EventType = "UNAUTHORISED"
	ExecutionStatusPipelineCancelled                         EventType = "PIPELINE_CANCELLED"
	ExecutionStatusPipelineNotRunning                        EventType = "PIPELINE_NOT_RUNNING"
	ExecutionStatusPipelineStarted                           EventType = "PIPELINE_STARTED"
	ExecutionStatusPipelineCompleted                         EventType = "PIPELINE_COMPLETED"
	ExecutionStatusPipelineCompletedFailed                   EventType = "PIPELINE_COMPLETED_FAILED"
	ExecutionStatusPipelineCompletedInternalServerError      EventType = "PIPELINE_COMPLETED_INTERNAL_SERVER_ERROR"
	ExecutionStatusNodeCancelled                             EventType = "NODE_CANCELLED"
	ExecutionStatusNodeStarted                               EventType = "NODE_STARTED"
	ExecutionStatusNodeCompletedSuccessfully                 EventType = "NODE_COMPLETED_SUCCESSFULLY"
	ExecutionStatusNodeRunning                               EventType = "NODE_RUNNING"
	ExecutionStatusNodeCompletedFailed                       EventType = "NODE_COMPLETED_FAILED"
	ExecutionStatusNodeCompletedFailedContainerCouldNotStart EventType = "NODE_COMPLETED_CONTAINER_COULD_NOT_START"
	ExecutionStatusNodeCompletedInternalServerError          EventType = "NODE_COMPLETED_INTERNAL_SERVER_ERROR"
	ExecutionStatusNodeDependencyFailed                      EventType = "NODE_DEPENDENCY_FAILED"
)

type NodesMapKeyedOnPublicID map[string]Node

type NodesMapKeyedOnInternalID map[int64]Node

// just using this for making it easier to identify the meaning behind a boolean
type ErrorStruct struct {
	Error bool
}

type InnerTODOMap struct {
	Nodes  NodesMapKeyedOnPublicID
	Config ConfigMap
}

type ConfigMap map[string]struct {
}

type GraphToNodesMap map[int64]NodesMapKeyedOnPublicID

type TriggerBuildRequest struct {
	GraphID       int64  `json:"graphId"`
	TailEndNodeId string `json:"tailEndNodeId"`
	CommitRef     string `json:"commitRef"`
}

type ExecutionRequest struct {
	GraphID       int64
	TailEndNodeId string
	GithubToken   string
	NodesMap      NodesMapKeyedOnPublicID
}

type SyncRequest struct {
	GraphId string `json:"graphId"`
}

type Log struct {
	Timestamp int64  `json:"timestamp"`
	Message   string `json:"message"`
}

type BaseBuildMetadata struct {
	Id                  string    `json:"id"`
	NodeID              string    `json:"nodeId"`
	PipelineExecutionID uuid.UUID `json:"pipelineExecutionId"`
	GraphID             int64     `json:"graphId"`
	Status              EventType `json:"status"`
}

type BasePipelineMetadata struct {
	PipelineExecutionID uuid.UUID `json:"pipelineExecutionId"`
	GraphID             int64     `json:"graphId"`
	Status              EventType `json:"status"`
}

type BuildMetadata struct {
	BaseBuildMetadata
	DateStarted   int64  `json:"dateStarted"`
	DateCompleted *int64 `json:"dateCompleted"`
}

type Build struct {
	BuildMetadata
	Logs       []Log  `json:"logs"`
	CommitInfo Commit `json:"commitInfo"`
}

type Vector2D struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type Connections struct {
	Input  []string `json:"input"`
	Output []string `json:"output"`
}

type Node struct {
	ID                string      `json:"id"`
	Command           string      `json:"command"`
	Connections       Connections `json:"connections"`
	Coordinates       Vector2D    `json:"coordinates"`
	Name              string      `json:"name"`
	Failed            bool        `json:"failed"`
	GitSettings       GitConfig   `json:"gitSettings"`
	MarkedForDeletion bool        `json:"markedForDeletion"`
	LatestBuiltSha    string      `json:"-"`
	CommitToBuild     Commit      `json:"-"`
	GraphID           int64       `json:"-"`
	CloneRepoPath     string      `json:"-"`
}

type GraphMetadata struct {
	Name         string `json:"name"`
	DateCreated  int64  `json:"dateCreated"`
	DateModified int64  `json:"dateModified"`
}

type PostGraphBody map[string]struct {
	GitSettings GitConfig `json:"gitSettings"`
	Name        string    `json:"name"`
}

type PutGraphBody map[string]struct {
	GitSettings GitConfig `json:"gitSettings"`
	Name        string    `json:"name"`
	Nodes       []Node    `json:"nodes"`
}

type GraphResponse map[string]int64

type BuildHashMap map[string]Build

type NodeBuildSummary struct {
	Id                  string    `json:"id"`
	PipelineExecutionID string    `json:"pipelineExecutionId"`
	Status              EventType `json:"status"`
	DateStarted         int64     `json:"dateStarted"`
	DateCompleted       *int64    `json:"dateCompleted"`
	CommitInfo          Commit    `json:"commitInfo"`
}

type NodeWithLatestBuild struct {
	Node
	LatestBuild *NodeBuildSummary `json:"latestBuild"`
}

type NodesWithLatestBuildResponse map[string]NodeWithLatestBuild

type GraphsMetadataResponse map[int64]GraphMetadata

type EnvVar struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Secret bool   `json:"isSecret"`
}

type EnvVarsWithNoSecretInfo map[string]string

type EnvVars []EnvVar

type GlobalSettings struct {
	GithubToken  string  `json:"githubToken"`
	EnvVars      EnvVars `json:"envVars"`
	UseLocalRepo bool    `json:"useLocalRepo"`
}

// TODO: Convert int to string
type GraphSettingsBody struct {
	Id          int64     `json:"id"`
	Name        string    `json:"name"`
	GitSettings GitConfig `json:"gitSettings"`
	EnvVars     EnvVars   `json:"envVars"`
}

type NodeSettingsBody struct {
	Id          string    `json:"id"`
	Name        string    `json:"name"`
	GitSettings GitConfig `json:"gitSettings"`
}

type FooBar struct {
	GitApiCalls    map[string]struct{}
	ImpactedGraphs map[int64]struct{}
	GitSettings    GitConfig
	Sha            string
	ClonedRepoPath string
}

type GitConfig struct {
	Organisation    string `json:"organisation"`
	Branch          string `json:"branch"`
	Repository      string `json:"repository"`
	ShallowClone    bool   `json:"shallowClone"`
	CloneSubmodules bool   `json:"cloneSubmodules"`
	UseLocalRepo    bool   `json:"useLocalRepo"`
}

type Commit struct {
	Sha         string `json:"sha"`
	Author      string `json:"author"`
	Message     string `json:"message"`
	Repository  string `json:"repository"`
	DateCreated string `json:"dateCreated"`
}

type GitBranch struct {
	Name      string `json:"name"`
	Commit    Commit `json:"commit"`
	Protected bool   `json:"protected"`
}

type GitCommits []Commit

type Branch struct {
	Name string
}

type BranchToCommitsMap map[string]GitCommits

type NodeToRun struct {
	DependencyStatus EventType
	Node             Node
}

type BackendEvent interface {
	GetGraphId() int64
	GetNodeId() string
	GetEventType() EventType
	SetDeletedNode(deletedNode bool)
}

type NodeLevelStartedEvent struct {
	BaseBuildMetadata
	DateStarted   int64  `json:"dateStarted"`
	Message       string `json:"message"`
	CommitInfo    Commit `json:"commitInfo"`
	IsDeletedNode bool   `json:"isDeletedNode"`
}

type NodeLevelRunningEvent struct {
	BaseBuildMetadata
	Log           Log    `json:"log"`
	CommitInfo    Commit `json:"commitInfo"`
	IsDeletedNode bool   `json:"isDeletedNode"`
}

type NodeLevelCompletedEvent struct {
	BaseBuildMetadata
	DateCompleted int64  `json:"dateCompleted"`
	Message       string `json:"message"`
	CommitInfo    Commit `json:"commitInfo"`
	IsDeletedNode bool   `json:"isDeletedNode"`
}

type PipelineLevelStartedEvent struct {
	BasePipelineMetadata
	CommitInfo Commit `json:"commitInfo"`
}

type PipelineLevelCompletedEvent struct {
	BasePipelineMetadata
	CommitInfo Commit `json:"commitInfo"`
	Message    string `json:"message"`
}

type TriggerOrSyncThingStatus struct {
	Status    EventType
	Message   string
	CommitSha string
}

func (e *PipelineLevelStartedEvent) GetGraphId() int64 {
	return e.BasePipelineMetadata.GraphID
}

func (e *PipelineLevelCompletedEvent) GetGraphId() int64 {
	return e.BasePipelineMetadata.GraphID
}

func (e *NodeLevelStartedEvent) GetGraphId() int64 {
	return e.BaseBuildMetadata.GraphID
}

func (e *NodeLevelRunningEvent) GetGraphId() int64 {
	return e.BaseBuildMetadata.GraphID
}

func (e *NodeLevelCompletedEvent) GetGraphId() int64 {
	return e.BaseBuildMetadata.GraphID
}

func (e *NodeLevelStartedEvent) GetEventType() EventType {
	return e.Status
}

func (e *NodeLevelRunningEvent) GetEventType() EventType {
	return e.Status
}

func (e *NodeLevelCompletedEvent) GetEventType() EventType {
	return e.Status
}

func (e *PipelineLevelStartedEvent) GetEventType() EventType {
	return e.Status
}

func (e *PipelineLevelCompletedEvent) GetEventType() EventType {
	return e.Status
}

func (e *PipelineLevelStartedEvent) GetNodeId() string {
	return ""
}

func (e *PipelineLevelCompletedEvent) GetNodeId() string {
	return ""
}

func (e *NodeLevelStartedEvent) GetNodeId() string {
	return e.BaseBuildMetadata.NodeID
}

func (e *NodeLevelRunningEvent) GetNodeId() string {
	return e.BaseBuildMetadata.NodeID
}

func (e *NodeLevelCompletedEvent) GetNodeId() string {
	return e.BaseBuildMetadata.NodeID
}

func (e *NodeLevelStartedEvent) SetDeletedNode(deletedNode bool) {
	e.IsDeletedNode = deletedNode
}

func (e *NodeLevelRunningEvent) SetDeletedNode(deletedNode bool) {
	e.IsDeletedNode = deletedNode
}

func (e *NodeLevelCompletedEvent) SetDeletedNode(deletedNode bool) {
	e.IsDeletedNode = deletedNode
}

func (e *PipelineLevelStartedEvent) SetDeletedNode(deletedNode bool) {
	// not used
}

func (e *PipelineLevelCompletedEvent) SetDeletedNode(deletedNode bool) {
	// not used
}

type MessageQueue struct {
	Messages []BackendEvent
	sync.RWMutex
}

type PipelineState struct {
	Context      context.Context
	Cancel       context.CancelFunc
	Input        chan BackendEvent
	Queue        MessageQueue
	EnvVarsSlice []string
	// EnvVarsDict      EnvVarsWithNoSecretInfo
	ID               uuid.UUID
	Counter          int64
	ExecutionRequest *ExecutionRequest
}

type ClonedRepos struct {
	sync.RWMutex
	ReposPaths map[string]string
}

type Pipeline struct {
	PipelineState *PipelineState
}

type Bar chan Pipeline

type CancelBuildRequest struct {
	GraphId     int64  `json:"graphId"`
	ExecutionId string `json:"executionId"`
}

type SyncState struct {
	LastKnownSha string
	sync.RWMutex
}

type NodesToOutcomeMap map[string]EventType

type DatabaseWithLock struct {
	*sql.DB
	Mutex *sync.Mutex
}
