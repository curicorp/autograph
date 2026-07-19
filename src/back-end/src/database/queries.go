package database

import (
	"backend/types"
	"backend/utils"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"time"
)

/*
 * TODO: Revisit the mutex for all of the DB writes. Can probably make a utility for that one.
 */

func TestConnection() {
	err := Instance().Ping()
	if err != nil {
		slog.Error("Failed to connect to SQLITE db. Shutting Down.", "error", err.Error())
		os.Exit(1)
	}
}

func GetGithubToken() (string, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "GetGithubToken", "duration_ms", time.Since(start).Milliseconds())
	}()
	var githubToken string
	err := Instance().QueryRow(
		`
			SELECT
				github_token
			FROM
				global_settings
		`,
	).Scan(&githubToken)

	if err != nil {
		if err == sql.ErrNoRows {
			slog.Warn("No github token was found in the database", "error", err.Error())
			return "", utils.ErrorNotGithubToken
		}
		return "", err
	}

	return githubToken, nil
}

func GetGlobalSettings() (types.GlobalSettings, error) {
	var githubToken string
	var envVars sql.NullString
	var useLocalRepo int
	err := Instance().QueryRow(
		`
			SELECT
				github_token,
				env_vars,
				use_local_repo
			FROM
				global_settings
		`,
	).Scan(&githubToken, &envVars, &useLocalRepo)

	if err != nil {
		if err == sql.ErrNoRows {
			return types.GlobalSettings{}, nil
		}
		return types.GlobalSettings{}, err
	}

	envVarsDict := types.EnvVars{}

	if envVars.Valid {
		err = json.Unmarshal([]byte(envVars.String), &envVarsDict)

		if err != nil {
			return types.GlobalSettings{}, err
		}

	}

	useLocalRepoBool := useLocalRepo == 1

	return types.GlobalSettings{
		GithubToken:  githubToken,
		EnvVars:      envVarsDict,
		UseLocalRepo: useLocalRepoBool,
	}, nil
}

func UpsertGlobalSettings(settings types.GlobalSettings) error {
	envVarsJSON, err := json.Marshal(settings.EnvVars)
	if err != nil {
		return err
	}

	var useLocalRepoInt int

	if settings.UseLocalRepo {
		useLocalRepoInt = 1
	} else {
		useLocalRepoInt = 0
	}

	dbWithLock := Instance()
	dbWithLock.Mutex.Lock()
	defer dbWithLock.Mutex.Unlock()

	result, err := dbWithLock.Exec(
		`
			INSERT INTO global_settings
				(
					id,
					github_token,
					use_local_repo,
					env_vars
				)
			VALUES
				(
					:id,
					:github_token,
					:use_local_repo,
					:env_vars
				)
			ON CONFLICT (id)
			DO UPDATE SET
				github_token = excluded.github_token,
				use_local_repo = excluded.use_local_repo,
				env_vars = excluded.env_vars
		`,
		sql.Named("id", 0), // this table can only have one row and its primary key is 0
		sql.Named("use_local_repo", useLocalRepoInt),
		sql.Named("github_token", settings.GithubToken),
		sql.Named("env_vars", string(envVarsJSON)),
	)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()

	if rowsAffected == 0 {
		return fmt.Errorf("No rows affected when upserting global settings")
	}

	return nil
}

func GetAllGraphSettingsPerNode(useLocalRepo bool) (types.GraphToNodesMap, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "GetAllGraphSettingsPerNode", "duration_ms", time.Since(start).Milliseconds())
	}()

	graphToNodesMap := make(types.GraphToNodesMap)

	// TODO: Defo write automated test the NULLIF fix
	rows, err := Instance().Query(`
		WITH latest_build_per_node AS (
	       SELECT
	           b.id,
	           b.node_id,
	           b.commit_info_id,
	           ROW_NUMBER() OVER (
	               PARTITION BY b.node_id
	               ORDER BY b.date_completed DESC
	           ) AS rn
	       FROM builds b
	    )
		SELECT
		    g.id AS graph_id,
		    n.id AS node_id,
		    n.command,
		    n.connections,
		    n.name,
		    COALESCE(n.shallow_clone, g.shallow_clone) AS shallow_clone,
		    COALESCE(n.clone_submodules, g.clone_submodules) AS clone_submodules,
		    COALESCE(NULLIF(n.organisation, ''), g.organisation) AS organisation,
		    COALESCE(NULLIF(n.repository, ''), g.repository) AS repository,
		    COALESCE(NULLIF(n.branch, ''), g.branch) AS branch,
		    c.sha
		FROM nodes n
		INNER JOIN graphs g
			ON g.id = n.graph_id
		LEFT JOIN latest_build_per_node lb
			ON lb.node_id = n.id
			AND lb.rn = 1
		LEFT JOIN commits c
			ON c.id = lb.commit_info_id
		WHERE n.deleted = 0
	`)

	if err != nil {
		return nil, err
	}

	for rows.Next() {

		nodeConfig := types.Node{}

		var shallowClone int
		var cloneSubmodules int
		var connectionsJSON string
		var sha sql.NullString

		err := rows.Scan(
			&nodeConfig.GraphID,
			&nodeConfig.ID,
			&nodeConfig.Command,
			&connectionsJSON,
			&nodeConfig.Name,
			&shallowClone,
			&cloneSubmodules,
			&nodeConfig.GitSettings.Organisation,
			&nodeConfig.GitSettings.Repository,
			&nodeConfig.GitSettings.Branch,
			&sha,
		)

		if err != nil {
			return nil, err
		}

		nodeConfig.LatestBuiltSha = sha.String

		err = json.Unmarshal([]byte(connectionsJSON), &nodeConfig.Connections)

		if err != nil {
			return nil, err
		}

		nodeConfig.GitSettings.ShallowClone = shallowClone == 1
		nodeConfig.GitSettings.CloneSubmodules = cloneSubmodules == 1
		// TODO: Feels hacky
		nodeConfig.GitSettings.UseLocalRepo = useLocalRepo

		if graphToNodesMap[nodeConfig.GraphID] == nil {
			graphToNodesMap[nodeConfig.GraphID] = make(types.NodesMapKeyedOnPublicID)
		}

		graphToNodesMap[nodeConfig.GraphID][nodeConfig.ID] = nodeConfig

	}

	return graphToNodesMap, nil
}

func GetAllGraphSettingsPerNodeForOneGraph(graphId int64, useLocalRepo bool) (types.NodesMapKeyedOnPublicID, error) {

	nodesMap := make(types.NodesMapKeyedOnPublicID)

	// TODO: Defo auto test the COALESCE NULLIF
	rows, err := Instance().Query(`
		WITH latest_build_per_node AS (
	       SELECT
	           b.id,
	           b.node_id,
	           b.commit_info_id,
	           ROW_NUMBER() OVER (
	               PARTITION BY b.node_id
	               ORDER BY b.date_completed DESC
	           ) AS rn
	       FROM builds b
	    )
		SELECT
		    g.id AS graph_id,
		    n.id AS node_id,
		    n.command,
		    n.connections,
		    n.name,
		    COALESCE(n.shallow_clone, g.shallow_clone) AS shallow_clone,
		    COALESCE(n.clone_submodules, g.clone_submodules) AS clone_submodules,
		    COALESCE(NULLIF(n.organisation, ''), g.organisation) AS organisation,
		    COALESCE(NULLIF(n.repository, ''), g.repository) AS repository,
		    COALESCE(NULLIF(n.branch, ''), g.branch) AS branch,
		    c.sha
		FROM nodes n
		INNER JOIN graphs g
			ON g.id = n.graph_id
		LEFT JOIN latest_build_per_node lb
			ON lb.node_id = n.id
			AND lb.rn = 1
		LEFT JOIN commits c
			ON c.id = lb.commit_info_id
		WHERE g.id = :graph_id
		AND n.deleted = 0
	`, sql.Named("graph_id", graphId))

	if err != nil {
		return nil, err

	}

	for rows.Next() {

		nodeConfig := types.Node{}

		var shallowClone int
		var cloneSubmodules int
		var connectionsJSON string
		var sha sql.NullString

		err := rows.Scan(
			&nodeConfig.GraphID,
			&nodeConfig.ID,
			&nodeConfig.Command,
			&connectionsJSON,
			&nodeConfig.Name,
			&shallowClone,
			&cloneSubmodules,
			&nodeConfig.GitSettings.Organisation,
			&nodeConfig.GitSettings.Repository,
			&nodeConfig.GitSettings.Branch,
			&sha,
		)

		if err != nil {
			return nil, err
		}

		nodeConfig.LatestBuiltSha = sha.String

		err = json.Unmarshal([]byte(connectionsJSON), &nodeConfig.Connections)

		if err != nil {
			return nil, err
		}

		if nodeConfig.ID == "" {
			return nil, fmt.Errorf("node id is the nil value for node %s", nodeConfig.ID)
		}

		nodeConfig.GitSettings.ShallowClone = shallowClone == 1
		nodeConfig.GitSettings.CloneSubmodules = cloneSubmodules == 1
		// TODO: Hacky but w/e will do for now
		nodeConfig.GitSettings.UseLocalRepo = useLocalRepo

		nodesMap[nodeConfig.ID] = nodeConfig
	}

	if len(nodesMap) == 0 {
		return nil, fmt.Errorf("could not construct graph map config for graph id %s", graphId)
	}

	return nodesMap, nil
}

func GetAllEnvVars(graphId int64) (types.EnvVarsWithNoSecretInfo, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "GetAllEnvVars", "duration_ms", time.Since(start).Milliseconds())
	}()

	// order by forces global settings to come first
	// allowing project level settings to take priority when we merge the settings into a final map[string]string
	// TODO: If we ever support per node env vars this will need a rework
	settingsData, err := Instance().Query(`
			select 'global', env_vars from global_settings
			union
			select 'project', env_vars from graphs
			where id = :graph_id
			order by 1 asc
	`, sql.Named("graph_id", graphId))

	if err != nil {
		return nil, err
	}

	allEnvVars := make(types.EnvVarsWithNoSecretInfo)

	for settingsData.Next() {
		var variant string
		var envVarsString sql.NullString
		var envVarsArray types.EnvVars

		err := settingsData.Scan(&variant, &envVarsString)

		if err != nil {
			return nil, err
		}

		if envVarsString.Valid {
			json.Unmarshal([]byte(envVarsString.String), &envVarsArray)
		}

		for _, envVar := range envVarsArray {
			allEnvVars[envVar.Key] = envVar.Value
		}

	}

	return allEnvVars, nil

}

func GetNextGraphSequence(graphId int64) (int64, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "GetNextGraphSequence", "duration_ms", time.Since(start).Milliseconds())
	}()

	dbWithLock := Instance()
	dbWithLock.Mutex.Lock()
	defer dbWithLock.Mutex.Unlock()

	var count int64
	err := dbWithLock.QueryRow(`
		INSERT INTO graph_sequences (graph_id, count)
		VALUES (:graph_id, 1)
		ON CONFLICT(graph_id) DO UPDATE SET count = count + 1
		RETURNING count
	`, sql.Named("graph_id", graphId)).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("failed to get next graph sequence for graph %d: %w", graphId, err)
	}

	return count, nil
}

func GetNextNodeSequence(nodeId string) (int64, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "GetNextNodeSequence", "duration_ms", time.Since(start).Milliseconds())
	}()

	dbWithLock := Instance()
	dbWithLock.Mutex.Lock()
	defer dbWithLock.Mutex.Unlock()

	var count int64
	err := dbWithLock.QueryRow(`
		INSERT INTO node_sequences (node_id, count)
		VALUES (:node_id, 1)
		ON CONFLICT(node_id) DO UPDATE SET count = count + 1
		RETURNING count
	`, sql.Named("node_id", nodeId)).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("failed to get next node sequence for node %s: %w", nodeId, err)
	}

	return count, nil
}

// scanBuildsFlat scans rows produced by the standard 12-column builds SELECT
// (b.id, n.graph_id, n.id, b.pipeline_execution_id, b.build_status, [logs|NULL],
// b.date_started, b.date_completed, c.sha, c.author, c.message, c.date_created)
// into a flat map keyed by build id.
func scanBuildsFlat(rows *sql.Rows, err error) (types.BuildHashMap, error) {
	if err != nil {
		return nil, fmt.Errorf("failed to query builds: %w", err)
	}
	defer rows.Close()

	out := make(types.BuildHashMap)

	for rows.Next() {
		build := types.Build{}
		var logs sql.NullString

		if err := rows.Scan(&build.Id, &build.GraphID, &build.NodeID, &build.PipelineExecutionID, &build.Status, &logs, &build.DateStarted, &build.DateCompleted, &build.CommitInfo.Sha, &build.CommitInfo.Author, &build.CommitInfo.Message, &build.CommitInfo.DateCreated); err != nil {
			return nil, fmt.Errorf("failed to scan build row: %w", err)
		}

		logEntries := []types.Log{}
		if logs.Valid {
			if err := json.Unmarshal([]byte(logs.String), &logEntries); err != nil {
				return nil, fmt.Errorf("failed to unmarshal logs for build %s: %w", build.Id, err)
			}
		}
		build.Logs = logEntries

		out[build.Id] = build
	}

	return out, nil
}

// GetGraphMetadataById returns the metadata for a single graph.
func GetGraphMetadataById(graphId int64) (types.GraphMetadata, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "GetGraphMetadataById", "duration_ms", time.Since(start).Milliseconds())
	}()

	var metadata types.GraphMetadata
	err := Instance().QueryRow(`
		SELECT
			name,
			date_created,
			date_modified
		FROM graphs
		WHERE id = ?
	`, graphId).Scan(&metadata.Name, &metadata.DateCreated, &metadata.DateModified)

	if err != nil {
		if err == sql.ErrNoRows {
			return types.GraphMetadata{}, fmt.Errorf("graph %d not found: %w", graphId, err)
		}
		return types.GraphMetadata{}, fmt.Errorf("failed to query graph metadata for %d: %w", graphId, err)
	}

	return metadata, nil
}

// GetAllGraphsMetadata returns metadata for every graph, keyed by graph id.
func GetAllGraphsMetadata() (types.GraphsMetadataResponse, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "GetAllGraphsMetadata", "duration_ms", time.Since(start).Milliseconds())
	}()

	rows, err := Instance().Query(`
		SELECT
			id,
			name,
			date_created,
			date_modified
		FROM graphs
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query graphs: %w", err)
	}
	defer rows.Close()

	out := make(types.GraphsMetadataResponse)

	for rows.Next() {
		var id int64
		var metadata types.GraphMetadata
		if err := rows.Scan(&id, &metadata.Name, &metadata.DateCreated, &metadata.DateModified); err != nil {
			return nil, fmt.Errorf("failed to scan graph row: %w", err)
		}
		out[id] = metadata
	}

	return out, nil
}

// GetNodesWithLatestBuildByGraphId returns every node for a graph, each carrying
// a sample of its most recent build (partitioned by node_id, ordered by date_started DESC).
func GetNodesWithLatestBuildByGraphId(graphId int64) (types.NodesWithLatestBuildResponse, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "GetNodesWithLatestBuildByGraphId", "duration_ms", time.Since(start).Milliseconds())
	}()

	rows, err := Instance().Query(`
		WITH builds_partitioned_by_node AS (
			SELECT
				*,
				ROW_NUMBER() OVER (PARTITION BY node_id ORDER BY date_started DESC) AS rn
			FROM builds
		)
		SELECT
			n.id AS node_id,
			n.name,
			n.command,
			n.connections,
			n.coordinates,
			COALESCE(n.organisation, g.organisation) AS organisation,
			COALESCE(n.repository, g.repository) AS repository,
			COALESCE(n.branch, g.branch) AS branch,
			lb.id AS latest_build_id,
			lb.pipeline_execution_id AS latest_build_pipeline_execution_id,
			lb.build_status AS latest_build_status,
			lb.date_started AS latest_build_date_started,
			lb.date_completed AS latest_build_date_completed,
			c.sha AS latest_build_commit_sha,
			c.author AS latest_build_commit_author,
			c.message AS latest_build_commit_message,
			c.date_created AS latest_build_commit_date_created
		FROM nodes n
		INNER JOIN graphs g ON g.id = n.graph_id
		LEFT JOIN builds_partitioned_by_node lb ON lb.node_id = n.id AND lb.rn = 1
		LEFT JOIN commits c ON c.id = lb.commit_info_id
		WHERE g.id = ?
		AND n.deleted = 0
	`, graphId)
	if err != nil {
		return nil, fmt.Errorf("failed to query nodes for graph %d: %w", graphId, err)
	}
	defer rows.Close()

	out := make(types.NodesWithLatestBuildResponse)

	for rows.Next() {
		var (
			node                           = types.Node{}
			connectionsJSON                string
			coordinatesJSON                string
			latestBuildId                  sql.NullString
			latestBuildPipelineExecutionId sql.NullString
			latestBuildStatus              sql.NullString
			latestBuildDateStarted         sql.NullInt64
			latestBuildDateCompleted       sql.NullInt64
			latestCommitSha                sql.NullString
			latestCommitAuthor             sql.NullString
			latestCommitMessage            sql.NullString
			latestCommitDateCreated        sql.NullString
		)

		if err := rows.Scan(
			&node.ID,
			&node.Name,
			&node.Command,
			&connectionsJSON,
			&coordinatesJSON,
			&node.GitSettings.Organisation,
			&node.GitSettings.Repository,
			&node.GitSettings.Branch,
			&latestBuildId,
			&latestBuildPipelineExecutionId,
			&latestBuildStatus,
			&latestBuildDateStarted,
			&latestBuildDateCompleted,
			&latestCommitSha,
			&latestCommitAuthor,
			&latestCommitMessage,
			&latestCommitDateCreated,
		); err != nil {
			return nil, fmt.Errorf("failed to scan node row: %w", err)
		}

		if len(connectionsJSON) > 0 {
			if err := json.Unmarshal([]byte(connectionsJSON), &node.Connections); err != nil {
				return nil, fmt.Errorf("failed to unmarshal connections for node %s: %w", node.ID, err)
			}
		}
		if len(coordinatesJSON) > 0 {
			if err := json.Unmarshal([]byte(coordinatesJSON), &node.Coordinates); err != nil {
				return nil, fmt.Errorf("failed to unmarshal coordinates for node %s: %w", node.ID, err)
			}
		}

		entry := types.NodeWithLatestBuild{Node: node}

		if latestBuildId.Valid {
			completed := latestBuildDateCompleted.Int64
			entry.LatestBuild = &types.NodeBuildSummary{
				Id:                  latestBuildId.String,
				PipelineExecutionID: latestBuildPipelineExecutionId.String,
				Status:              types.EventType(latestBuildStatus.String),
				DateStarted:         latestBuildDateStarted.Int64,
				CommitInfo: types.Commit{
					Sha:         latestCommitSha.String,
					Author:      latestCommitAuthor.String,
					Message:     latestCommitMessage.String,
					Repository:  node.GitSettings.Repository,
					DateCreated: latestCommitDateCreated.String,
				},
			}
			if latestBuildDateCompleted.Valid {
				completed = latestBuildDateCompleted.Int64
				entry.LatestBuild.DateCompleted = &completed
			}
		}

		out[node.ID] = entry
	}

	return out, nil
}

// GetBuildsForNode returns all builds for a given node, without log data.
func GetBuildsForNode(nodeId string, limit int) (types.BuildHashMap, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "GetBuildsForNode", "duration_ms", time.Since(start).Milliseconds())
	}()

	var rows *sql.Rows
	var err error

	if limit > 0 {
		rows, err = Instance().Query(`
			SELECT
				b.id,
				n.graph_id,
				n.id AS node_id,
				b.pipeline_execution_id,
				b.build_status,
				NULL,
				b.date_started,
				b.date_completed,
				c.sha,
				c.author,
				c.message,
				c.date_created
			FROM builds b
			JOIN nodes n ON b.node_id = n.id
			JOIN commits c ON c.id = b.commit_info_id
			WHERE b.node_id = ?
			AND n.deleted = 0
			LIMIT ?
		`, nodeId, limit)
	} else {
		rows, err = Instance().Query(`
			SELECT
				b.id,
				n.graph_id,
				n.id AS node_id,
				b.pipeline_execution_id,
				b.build_status,
				NULL,
				b.date_started,
				b.date_completed,
				c.sha,
				c.author,
				c.message,
				c.date_created
			FROM builds b
			JOIN nodes n ON b.node_id = n.id
			JOIN commits c ON c.id = b.commit_info_id
			WHERE b.node_id = ?
			AND n.deleted = 0
		`, nodeId)
	}

	return scanBuildsFlat(rows, err)
}

// GetBuildByBuildId returns a single build with its log data, or sql.ErrNoRows if missing.
func GetBuildByBuildId(buildId string) (types.Build, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "GetBuildByBuildId", "duration_ms", time.Since(start).Milliseconds())
	}()

	var (
		build = types.Build{}
		logs  sql.NullString
	)

	err := Instance().QueryRow(`
		SELECT
			b.id,
			n.graph_id,
			n.id AS node_id,
			b.pipeline_execution_id,
			b.build_status,
			b.logs,
			b.date_started,
			b.date_completed,
			c.sha,
			c.author,
			c.message,
			c.date_created,
			COALESCE(NULLIF(n.repository, ''), g.repository) AS repository
		FROM builds b
		JOIN nodes n ON n.id = b.node_id
		JOIN graphs g ON g.id = n.graph_id
		JOIN commits c ON c.id = b.commit_info_id
		WHERE b.id = ?
		AND n.deleted = 0
	`, buildId).Scan(
		&build.Id,
		&build.GraphID,
		&build.NodeID,
		&build.PipelineExecutionID,
		&build.Status,
		&logs,
		&build.DateStarted,
		&build.DateCompleted,
		&build.CommitInfo.Sha,
		&build.CommitInfo.Author,
		&build.CommitInfo.Message,
		&build.CommitInfo.DateCreated,
		&build.CommitInfo.Repository,
	)
	if err != nil {
		return types.Build{}, fmt.Errorf("failed to query build %s: %w", buildId, err)
	}

	logEntries := []types.Log{}
	if logs.Valid {
		if err := json.Unmarshal([]byte(logs.String), &logEntries); err != nil {
			return types.Build{}, fmt.Errorf("failed to unmarshal logs for build %s: %w", build.Id, err)
		}
	}
	build.Logs = logEntries

	return build, nil
}

func GetAllGraphsIds() ([]int64, error) {
	rows, err := Instance().Query(`SELECT id FROM graphs`)

	if err != nil {
		return nil, err
	}

	graphIds := []int64{}

	for rows.Next() {
		var graphId int64
		err := rows.Scan(&graphId)

		if err != nil {
			return nil, err
		}

		if graphId == 0 {
			return nil, fmt.Errorf("graphId is nil value")
		}
		graphIds = append(graphIds, graphId)
	}

	return graphIds, nil
}

func SetBuildStatus(buildId string, status string) error {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "SetBuildStatus", "duration_ms", time.Since(start).Milliseconds())
	}()
	dbWithLock := Instance()
	dbWithLock.Mutex.Lock()
	defer dbWithLock.Mutex.Unlock()
	result, err := dbWithLock.Exec(
		`
			UPDATE builds
			SET
				build_status = :build_status
			WHERE id = :id
		`,
		sql.Named("id", buildId),
		sql.Named("build_status", status),
	)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()

	if rowsAffected == 0 {
		return fmt.Errorf("There was no build found to update with an id of %s", buildId)
	}

	return nil
}

func WriteLog(id string, message string) (bool, error) {
	start := time.Now()
	defer func() { slog.Info("Timing", "function", "WriteLog", "duration_ms", time.Since(start).Milliseconds()) }()
	now := time.Now().UnixMilli()

	dbWithLock := Instance()
	dbWithLock.Mutex.Lock()
	defer dbWithLock.Mutex.Unlock()
	result := dbWithLock.QueryRow(
		`
			UPDATE builds
			SET logs = CASE
			    WHEN logs IS NULL THEN json_array(json_object('timestamp', @timestamp, 'message', @message))
			    ELSE json_insert(logs, '$[#]', json_object('timestamp', @timestamp, 'message', @message))
		    END
			WHERE id = :id
			RETURNING (
				SELECT n.deleted
				FROM nodes n
				WHERE n.id = builds.node_id
			) AS deleted;
		`,
		sql.Named("id", id),
		sql.Named("timestamp", now),
		sql.Named("message", message),
	)

	if result.Err() != nil {
		return false, result.Err()
	}

	var deleted bool

	err := result.Scan(&deleted)

	if err != nil {
		return false, err
	}

	return deleted, nil
}

// TODO THIS SHOULD JUST PAST THE STRUCTS IN
func SetNodeStarted(buildId string, nodeId string, pipelineExecutionId string, dateStarted int64, commitInfo types.Commit) error {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "SetNodeStarted", "duration_ms", time.Since(start).Milliseconds())
	}()

	// TODO This should be a transaction

	dbWithLock := Instance()
	dbWithLock.Mutex.Lock()
	defer dbWithLock.Mutex.Unlock()

	sqlRow := dbWithLock.QueryRow(
		`
			INSERT OR IGNORE INTO commits (
				sha,
				author,
				message,
				date_created
			)
			VALUES (:sha, :author, :message, :date_created)
			RETURNING id
		`,
		sql.Named("sha", commitInfo.Sha),
		sql.Named("author", commitInfo.Author),
		sql.Named("message", commitInfo.Message),
		sql.Named("date_created", commitInfo.DateCreated),
	)

	err = sqlRow.Err()

	if err != nil {
		return fmt.Errorf("failed to insert commit info: %w", err)
	}

	var commitId int64

	err = sqlRow.Scan(&commitId)

	if err != nil {
		return fmt.Errorf("failed to insert commit info: %w", err)
	}

	_, err := dbWithLock.Exec(
		`
			INSERT INTO builds (
				id,
				node_id,
				commit_info_id,
				pipeline_execution_id,
				build_status,
				date_started
			)
			VALUES (:id, :node_id, :commit_info_id, :pipeline_execution_id, :build_status, :date_started)
		`,
		sql.Named("id", buildId),
		sql.Named("node_id", nodeId),
		sql.Named("commit_info_id", commitId),
		sql.Named("pipeline_execution_id", pipelineExecutionId),
		sql.Named("build_status", types.ExecutionStatusNodeStarted),
		sql.Named("date_started", dateStarted),
	)

	if err != nil {
		return err
	}

	return nil

}

// TODO THIS SHOULD JUST PAST THE STRUCTS IN
func SetNodeCompleted(buildId string, status string, now int64) error {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "SetNodeCompleted", "duration_ms", time.Since(start).Milliseconds())
	}()
	dbWithLock := Instance()
	dbWithLock.Mutex.Lock()
	defer dbWithLock.Mutex.Unlock()
	result, err := dbWithLock.Exec(
		`
			UPDATE builds
			SET
				build_status = :status,
				date_completed = :date_completed
			WHERE id = :id
		`,
		sql.Named("id", buildId),
		sql.Named("status", status),
		sql.Named("date_completed", now),
	)

	if err != nil {
		return err
	}

	count, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("Could not set node completed as there was no build found to update with an id of %s", buildId)
	}

	return nil
}

func PersistBackendEvent(event types.BackendEvent) (bool, error) {

	var writeToDeletedNode bool
	var err error

	// TODO: We could just extend the interface to include all of the fields we're interested in extracting,
	// that way we do not need to have this switch statement

	switch incomingEvent := event.(type) {
	case *types.NodeLevelStartedEvent:
		// a node started event also generates the build id.
		err = SetNodeStarted(incomingEvent.Id, incomingEvent.NodeID, incomingEvent.PipelineExecutionID.String(), incomingEvent.DateStarted, incomingEvent.CommitInfo)
		if err != nil {
			break
		}

		// Merge with above query
		writeToDeletedNode, err = WriteLog(incomingEvent.Id, string(incomingEvent.Status))

	case *types.NodeLevelRunningEvent:
		err = SetBuildStatus(incomingEvent.Id, string(incomingEvent.Status))
		if err != nil {
			break
		}

		// Merge with above query
		writeToDeletedNode, err = WriteLog(incomingEvent.Id, incomingEvent.Log.Message)
	case *types.NodeLevelCompletedEvent:
		err = SetNodeCompleted(incomingEvent.Id, string(incomingEvent.Status), incomingEvent.DateCompleted)
		if err != nil {
			break
		}

		// Merge with above query
		writeToDeletedNode, err = WriteLog(incomingEvent.Id, string(incomingEvent.Status))

	default:
		panic("Not implemented")
	}

	return writeToDeletedNode, err

}
