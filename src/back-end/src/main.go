package main

import (
	"backend/container"
	"backend/database"
	"backend/git"
	"backend/pipeline"
	sse "backend/server_sent_events"
	"backend/slogger"
	"backend/types"
	"backend/utils"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/google/uuid"
)

func main() {

	slogger.InitLogger()

	utils.ValidateMandatoryEnvVars()

	utils.CheckForNodeVersion()

	container.TestBinary(context.Background())

	err := container.PullBaseImages(context.Background())

	if err != nil {
		slog.Error("Failed to pull base images required for this application to operate", slog.String("error", err.Error()))
		os.Exit(1)
	}

	container.InitConfigAndContainerState()

	err = container.InitContainerd(context.Background())

	if err != nil {
		panic(err)
	}

	err = container.InitBuildkit(context.Background())

	if err != nil {
		panic(err)
	}

	database.TestConnection()

	port := utils.GetPort()

	if port == "" {
		port = "8080"
		slog.Warn("Defaulting to standard port number: " + port)
	}

	http.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	http.HandleFunc("PUT /api/settings/global", func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		var settings types.GlobalSettings

		err := json.NewDecoder(r.Body).Decode(&settings)

		if err != nil {
			var syntaxError *json.SyntaxError

			var unmarshalTypeError *json.UnmarshalTypeError

			errAttr := slog.String("error", err.Error())

			switch {
			case errors.As(err, &syntaxError):
				slog.ErrorContext(r.Context(), "Request body has a syntax error, invalid json", errAttr)
				http.Error(w, "Request body has a syntax error, invalid json", http.StatusBadRequest)
				return
			case errors.Is(err, io.EOF):
				slog.ErrorContext(r.Context(), "Request body is empty", errAttr)
				http.Error(w, "Request body is empty", http.StatusBadRequest)
				return
			case errors.As(err, &unmarshalTypeError):
				msg := fmt.Sprintf("Request body field %v has an invalid value of %v", unmarshalTypeError.Field, unmarshalTypeError.Value)
				slog.ErrorContext(r.Context(), msg, errAttr)
				http.Error(w, fmt.Sprintf(msg, unmarshalTypeError.Field), http.StatusBadRequest)
				return
			default:
				slog.ErrorContext(r.Context(), "Failed to decode request body", errAttr)
				http.Error(w, "Failed to decode the request body", http.StatusInternalServerError)
				return
			}
		}

		if !utils.ValidateEnvVarKeys(w, settings.EnvVars) {
			return
		}

		if settings.GithubToken != "" {

			statusCode, _, _ := git.ValidateToken(context.Background(), settings.GithubToken)

			if statusCode == http.StatusUnauthorized {
				http.Error(w, "Invalid PAT", http.StatusUnauthorized)
				return
			}
		}

		// note: we also let the user blank the github token if settings.GithubToken is an empty string
		err = database.UpsertGlobalSettings(settings)

		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to write global settings to disk", slog.String("error", err.Error()))
			http.Error(w, "Failed to write global settings to disk", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte("Settings Saved"))
	})

	http.HandleFunc("PUT /api/settings/project", func(w http.ResponseWriter, r *http.Request) {

		defer r.Body.Close()

		var settings types.GraphSettingsBody

		err := json.NewDecoder(r.Body).Decode(&settings)

		if err != nil {
			var syntaxError *json.SyntaxError

			var unmarshalTypeError *json.UnmarshalTypeError

			errAttr := slog.String("error", err.Error())

			switch {
			case errors.As(err, &syntaxError):
				slog.ErrorContext(r.Context(), "Request body has a syntax error, invalid json", errAttr)
				http.Error(w, "Request body has a syntax error, invalid json", http.StatusBadRequest)
			case errors.Is(err, io.EOF):
				slog.ErrorContext(r.Context(), "Request body is empty", errAttr)
				http.Error(w, "Request body is empty", http.StatusBadRequest)
			case errors.As(err, &unmarshalTypeError):
				msg := fmt.Sprintf("Request body field %v has an invalid value of %v", unmarshalTypeError.Field, unmarshalTypeError.Value)
				slog.ErrorContext(r.Context(), msg, errAttr)
				http.Error(w, fmt.Sprintf(msg, unmarshalTypeError.Field), http.StatusBadRequest)
			default:
				slog.ErrorContext(r.Context(), "Failed to decode request body", errAttr)
				http.Error(w, "Failed to decode the request body", http.StatusInternalServerError)
			}
			return
		}

		if settings.Id == 0 {
			slog.DebugContext(r.Context(), "An attempt was made to use a nil value in the ID for Graph Settings")
			http.Error(w, "We disallow the use of the nil value of 0 for a Graph Settings. This is to avoid bugs caused by nil values.", http.StatusBadRequest)
			return
		}

		if settings.GitSettings == (types.GitConfig{}) {
			msg := "Git settings upload body is blank"
			slog.DebugContext(r.Context(), msg)
			http.Error(w, msg, http.StatusBadRequest)
			return
		}

		// TODO These error messages are crap
		if len(settings.GitSettings.Organisation) > 0 && strings.TrimSpace(settings.GitSettings.Organisation) == "" {
			msg := "Organisation is required"
			slog.DebugContext(r.Context(), msg)
			http.Error(w, msg, http.StatusBadRequest)
			return
		}

		if len(settings.GitSettings.Repository) > 0 && strings.TrimSpace(settings.GitSettings.Repository) == "" {
			msg := "Repository is required"
			slog.DebugContext(r.Context(), msg)
			http.Error(w, msg, http.StatusBadRequest)
			return
		}

		if len(settings.GitSettings.Branch) > 0 && strings.TrimSpace(settings.Name) == "" {
			msg := "Branch is required"
			slog.DebugContext(r.Context(), msg)
			http.Error(w, msg, http.StatusBadRequest)
			return
		}

		if !utils.ValidateEnvVarKeys(w, settings.EnvVars) {
			return
		}

		var shallowCloneInt int

		var shallowCloneSubmodulesInt int

		if settings.GitSettings.ShallowClone {
			shallowCloneInt = 1
		}

		if settings.GitSettings.CloneSubmodules {
			shallowCloneSubmodulesInt = 1
		}

		envVarsJSON, err := json.Marshal(settings.EnvVars)

		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to encode environment variables", slog.String("error", err.Error()))
			http.Error(w, "Failed to encode environment variables", http.StatusInternalServerError)
			return
		}

		result, execErr := database.Instance().Exec(`
				UPDATE graphs
				SET
					name = :name,
					organisation = :organisation,
					branch = :branch,
					repository = :repository,
					shallow_clone = :shallow_clone,
					clone_submodules = :clone_submodules,
					env_vars = :env_vars
				WHERE id = :id
			`,
			sql.Named("id", settings.Id),
			sql.Named("name", settings.Name),
			sql.Named("organisation", settings.GitSettings.Organisation),
			sql.Named("branch", settings.GitSettings.Branch),
			sql.Named("repository", settings.GitSettings.Repository),
			sql.Named("shallow_clone", shallowCloneInt),
			sql.Named("clone_submodules", shallowCloneSubmodulesInt),
			sql.Named("env_vars", string(envVarsJSON)),
		)

		if execErr != nil {
			slog.ErrorContext(r.Context(), "Unable to save Graph Settings", slog.String("error", execErr.Error()))
			http.Error(w, "Unable to save Graph Settings as a database update has failed", http.StatusInternalServerError)
			return
		}

		rowCount, rowErr := result.RowsAffected()
		if rowErr != nil {
			slog.ErrorContext(r.Context(), "Failed to get rows affected", slog.String("error", rowErr.Error()))
			http.Error(w, "Unable to save Graph Settings as a database update failed to check the number of rows processed", http.StatusInternalServerError)
			return
		}

		slog.DebugContext(r.Context(), "Graph Settings saved",
			slog.Int64("rows_affected", rowCount),
			slog.Int64("project_id", settings.Id),
			slog.String("project_name", settings.Name),
			slog.String("git_org", settings.GitSettings.Organisation),
			slog.String("git_repo", settings.GitSettings.Repository),
			slog.String("git_branch", settings.GitSettings.Branch),
			slog.Bool("git_shallow_clone", settings.GitSettings.ShallowClone),
			slog.Bool("git_clone_submodules", settings.GitSettings.CloneSubmodules),
		)

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Settings Saved"))
	})

	http.HandleFunc("GET /api/settings/global", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "max-age=60")

		globalSettings, err := database.GetGlobalSettings()

		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to get global settings", slog.String("error", err.Error()))
			http.Error(w, "Unable to retrieve global settings", http.StatusInternalServerError)
			return
		}

		err = json.NewEncoder(w).Encode(globalSettings)

		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to encode global settings", slog.String("error", err.Error()))
			http.Error(w, "Unable to retrieve global settintgs", http.StatusInternalServerError)
			return
		}
	})

	http.HandleFunc("GET /api/settings/project", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "max-age=60")

		settings := types.GraphSettingsBody{}

		graphId := r.URL.Query().Get("graphId")

		if graphId == "" {
			slog.DebugContext(r.Context(), "An empty value was supplied for the graph id")
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("graphId query parameter is required"))
			return
		}

		graphIdInteger, err := strconv.ParseInt(graphId, 10, 64)

		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to parse graphId", slog.String("error", err.Error()))
			http.Error(w, "Invalid graphId, supply a valid integer", http.StatusBadRequest)
			return
		}

		// get graph settings
		sqlRow := database.Instance().QueryRow(
			`
				SELECT
					id,
					name,
					organisation,
					branch,
					repository,
					shallow_clone,
					clone_submodules,
					env_vars
				FROM graphs
				WHERE id = :id
			`,
			sql.Named("id", graphIdInteger),
		)

		if sqlRow == nil {
			slog.ErrorContext(r.Context(), "No row found for this graph id", slog.Int64("graphId", graphIdInteger))
			http.Error(w, "No row found for this graph id", http.StatusNotFound)
			return
		}

		var id int64
		var organisation string
		var name string
		var branch string
		var repository string
		var shallowClone string
		var cloneSubmodules string
		var envVars sql.NullString

		err = sqlRow.Scan(&id, &name, &organisation, &branch, &repository, &shallowClone, &cloneSubmodules, &envVars)

		if err != nil {
			errAttrs := slog.String("error", err.Error())
			if err == sql.ErrNoRows {
				slog.ErrorContext(r.Context(), "No row found for this graph id", slog.Int64("graphId", graphIdInteger), errAttrs)
				http.Error(w, "No row found for this graph id", http.StatusNotFound)
				return
			}
			slog.ErrorContext(r.Context(), "Failed to scan row", errAttrs)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		shallowCloneValue, err := strconv.ParseBool(shallowClone)

		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to parse shallowClone", slog.String("error", err.Error()))
			http.Error(w, "Invalid boolean supplied for shallowClone", http.StatusBadRequest)
			return
		}

		cloneSubmodulesValue, err := strconv.ParseBool(cloneSubmodules)
		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to parse cloneSubmodules", slog.String("error", err.Error()))
			http.Error(w, "Invalid boolean supplied for cloneSubmodules", http.StatusBadRequest)
			return
		}

		envVarsArray := types.EnvVars{}

		if envVars.Valid {
			err = json.Unmarshal([]byte(envVars.String), &envVarsArray)

			if err != nil {
				slog.ErrorContext(r.Context(), "Failed to unmarshal envVars", slog.String("error", err.Error()))
				http.Error(w, "Invalid JSON supplied for envVars", http.StatusBadRequest)
				return
			}

		}

		settings.Id = id
		settings.Name = name
		settings.GitSettings.Repository = repository
		settings.GitSettings.ShallowClone = shallowCloneValue
		settings.GitSettings.CloneSubmodules = cloneSubmodulesValue
		settings.GitSettings.Branch = branch
		settings.GitSettings.Organisation = organisation
		settings.EnvVars = envVarsArray

		err = json.NewEncoder(w).Encode(settings)

		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to encode settings", slog.String("error", err.Error()))
			http.Error(w, "Failed to encode the response as a valid JSON object", http.StatusInternalServerError)
			return
		}
	})

	http.HandleFunc("GET /api/settings/project/{graphId}/node/{nodeId}", func(w http.ResponseWriter, r *http.Request) {
		// TODO: Keep hierarchy? I don't actually use the graphId
		// TODO: We have to validate the front-end, they can actually provide invalid data if they just bypass the web app
		// For the time being it's a don't do that
		settings := types.NodeSettingsBody{}

		nodeId := r.PathValue("nodeId")

		if nodeId == "" {
			slog.DebugContext(r.Context(), "Empty node id has been supplied")
			http.Error(w, "Empty node id has been supplied", http.StatusBadRequest)
			return
		}

		// Query node settings AND verify it belongs to the graph
		sqlRow := database.Instance().QueryRow(
			`
				SELECT id, name, organisation, branch, repository, shallow_clone, clone_submodules
				FROM nodes
				WHERE id = :nodeId
			`,
			sql.Named("nodeId", nodeId),
		)

		if sqlRow == nil {
			slog.ErrorContext(r.Context(), "Could not find this node in the database", slog.String("node_id", nodeId))
			http.Error(w, "Could not find this node in the database", http.StatusNotFound)
			return
		}

		var id string
		var name sql.NullString
		var organisation sql.NullString
		var branch sql.NullString
		var repository sql.NullString
		var shallowClone sql.NullString
		var cloneSubmodules sql.NullString

		err := sqlRow.Scan(&id, &name, &organisation, &branch, &repository, &shallowClone, &cloneSubmodules)

		if err != nil {
			msg := "Internal Error: We could not take the returned sql row and construct a valid settings object"
			slog.ErrorContext(r.Context(), msg, slog.String("node_id", nodeId), slog.String("error", err.Error()))
			http.Error(w, msg, http.StatusInternalServerError)
			return
		}

		var shallowCloneValue bool
		var cloneSubmodulesValue bool

		if shallowClone.Valid {
			shallowCloneValue, err = strconv.ParseBool(shallowClone.String)
			if err != nil {
				slog.ErrorContext(r.Context(), "Could not parse shallow clone setting value", slog.String("node_id", nodeId), slog.String("value", shallowClone.String), slog.String("error", err.Error()))
				http.Error(w, "Could not parse shallow clone setting value", http.StatusInternalServerError)
				return
			}
		}

		if cloneSubmodules.Valid {
			cloneSubmodulesValue, err = strconv.ParseBool(cloneSubmodules.String)

			if err != nil {
				slog.ErrorContext(r.Context(), "Could not parse clone submodules setting value", slog.String("node_id", nodeId), slog.String("value", cloneSubmodules.String), slog.String("error", err.Error()))
				http.Error(w, "Could not parse clone submodules setting value", http.StatusInternalServerError)
				return
			}
		}

		settings.Id = id
		settings.Name = name.String
		settings.GitSettings.Repository = repository.String
		settings.GitSettings.ShallowClone = shallowCloneValue
		settings.GitSettings.CloneSubmodules = cloneSubmodulesValue
		settings.GitSettings.Branch = branch.String
		settings.GitSettings.Organisation = organisation.String

		err = json.NewEncoder(w).Encode(settings)

		if err != nil {
			slog.ErrorContext(r.Context(), "Could not encode settings", slog.String("error", err.Error()))
			http.Error(w, "Could not encode settings", http.StatusInternalServerError)
			return
		}
	})

	http.HandleFunc("POST /api/graph", func(w http.ResponseWriter, r *http.Request) {

		var postGraphRequestBody *types.PostGraphBody

		jsonEncodingErr := json.NewDecoder(r.Body).Decode(&postGraphRequestBody)

		if jsonEncodingErr != nil {
			slog.ErrorContext(r.Context(), "Could not decode graph", slog.String("error", jsonEncodingErr.Error()))
			http.Error(w, "Could not decode graph", http.StatusInternalServerError)
			return
		}

		if postGraphRequestBody == nil || len(*postGraphRequestBody) == 0 {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("You haven't supplied a project payload"))
			return
		}

		/*
			TODO: Avoid looping twice??
			TODO: Should we actually call it a graph or is it a project?
			A given project could consist of multiple graphs that are not connected
		*/

		for graphName, _ := range *postGraphRequestBody {

			if graphName == "" {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("You must provide a project name for all created graphs"))
				return
			}

		}

		/*
			TODO We need to revisit this to perform a bulk upsert as at the moment I'm writing
			things one row at a time
		*/

		tx, txErr := database.Instance().Begin()

		defer tx.Rollback()

		if txErr != nil {
			slog.ErrorContext(r.Context(), "Failed to start a transaction against the db", slog.String("error", txErr.Error()))
			http.Error(w, "Could not communicate with the db", http.StatusInternalServerError)
			return
		}

		var postGraphResponse = make(types.GraphResponse)

		graphIds := []int64{}

		for graphName, graphDetails := range *postGraphRequestBody {

			var graphId int64

			gitSettings := graphDetails.GitSettings

			now := time.Now().UnixMilli()

			database.Instance().Mutex.Lock()

			result, graphErr := tx.Exec(`
					INSERT INTO graphs (name, date_created, date_modified, organisation, branch, repository, shallow_clone, clone_submodules)
					VALUES (:name, :date_created, :date_modified, :organisation, :branch, :repository, :shallow_clone, :clone_submodules)
				`,
				sql.Named("name", graphName),
				sql.Named("date_created", now),
				sql.Named("date_modified", now),
				sql.Named("organisation", gitSettings.Organisation),
				sql.Named("branch", gitSettings.Branch),
				sql.Named("repository", gitSettings.Repository),
				sql.Named("shallow_clone", gitSettings.ShallowClone),
				sql.Named("clone_submodules", gitSettings.CloneSubmodules),
			)
			database.Instance().Mutex.Unlock()

			rowsAffected, _ := result.RowsAffected()

			if rowsAffected == 0 {
				msg := "Failed to insert graph into the db, no rows were inserted"
				slog.ErrorContext(r.Context(), msg, slog.String("error", graphErr.Error()), slog.Int64("graph_id", graphId), slog.String("graph_name", graphName), slog.String("organisation", gitSettings.Organisation))
				http.Error(w, msg, http.StatusInternalServerError)
				return
			}

			graphId, _ = result.LastInsertId()

			if graphErr != nil {
				msg := "Failed to insert graph into the db, does this graph already exist?"
				slog.ErrorContext(r.Context(), msg, slog.String("error", graphErr.Error()), slog.Int64("graph_id", graphId), slog.String("graph_name", graphName), slog.String("organisation", gitSettings.Organisation))
				http.Error(w, msg, http.StatusInternalServerError)
				return
			}

			postGraphResponse[graphName] = graphId

			graphIds = append(graphIds, graphId)
		}

		bytes, err := json.Marshal(postGraphResponse)

		// before commiting the transaction, check that we can marshal the response
		if err != nil {
			msg := "failed to generate JSON for the saved graph response"
			slog.ErrorContext(r.Context(), msg, slog.Any("error", err))
			http.Error(w, msg, http.StatusInternalServerError)
			return
		}

		if commitErr := tx.Commit(); commitErr != nil {
			msg := "Failed to commit transaction to database"
			slog.ErrorContext(r.Context(), msg, slog.Any("error", commitErr))
			http.Error(w, msg, http.StatusInternalServerError)
			return
		}

		for _, graphId := range graphIds {
			created := pipeline.PipelineQueueing.Create(graphId)
			if created {
				// TODO: Something about this Context
				go pipeline.PipelineQueueing.Listen(context.TODO(), graphId)
			}
		}

		w.WriteHeader(http.StatusOK)

		w.Write([]byte(bytes))
	})

	http.HandleFunc("PUT /api/graph/{id}", func(w http.ResponseWriter, r *http.Request) {
		// TODO: We should add one for this, don't use it at the mo but could be useful.
	})

	http.HandleFunc("PUT /api/graph/{id}/nodes", func(w http.ResponseWriter, r *http.Request) {

		/**
		 * TODO: We must validate the DAG for total correctness:
			* - no circular deps
			* - no connections pointing to nodes that do not exist
			*
			* We must also deal with the orphaned data problem
			* If a user deleted a node, the build logs are not binned. BUT, we don't just want to bin the logs immediately.
			* We still want undo and redo to work.
		*/

		graphId := r.PathValue("id")

		if graphId == "" {
			http.Error(w, "Missing graph id", http.StatusBadRequest)
			return
		}

		graphIdInt, err := strconv.ParseInt(graphId, 10, 64)

		if err != nil {
			http.Error(w, "Unable to parse graph id", http.StatusBadRequest)
			return
		}

		var nodes []types.Node

		if err := json.NewDecoder(r.Body).Decode(&nodes); err != nil {
			slog.ErrorContext(r.Context(), "Could not decode nodes payload", slog.String("error", err.Error()))
			http.Error(w, "Could not decode nodes payload", http.StatusBadRequest)
			return
		}

		if len(nodes) == 0 {
			http.Error(w, "No nodes supplied", http.StatusBadRequest)
			return
		}

		tx, txErr := database.Instance().Begin()
		defer tx.Rollback()

		if txErr != nil {
			slog.ErrorContext(r.Context(), "Failed to start a transaction", slog.String("error", txErr.Error()))
			http.Error(w, "Could not communicate with the db", http.StatusInternalServerError)
			return
		}

		for _, node := range nodes {
			if node.ID == "" {
				http.Error(w, "Each node must have an UUID", http.StatusBadRequest)
				return
			}

			connectionsJSON, err := json.Marshal(node.Connections)
			if err != nil {
				slog.ErrorContext(r.Context(), "Failed to marshal connections", slog.String("error", err.Error()), slog.String("node_id", node.ID))
				http.Error(w, "Failed to marshal connections", http.StatusInternalServerError)
				return
			}

			coordinatesJSON, err := json.Marshal(node.Coordinates)
			if err != nil {
				slog.ErrorContext(r.Context(), "Failed to marshal coordinates", slog.String("error", err.Error()), slog.String("node_id", node.ID))
				http.Error(w, "Failed to marshal coordinates", http.StatusInternalServerError)
				return
			}

			var deletedInt int
			if node.MarkedForDeletion {
				deletedInt = 1
			}

			database.Instance().Mutex.Lock()
			_, nodeErr := tx.Exec(`
					INSERT INTO nodes (id, name, command, connections, graph_id, coordinates, deleted)
					VALUES (:id, :name, :command, :connections, :graph_id, :coordinates, :deleted)
					ON CONFLICT(id)
					DO UPDATE SET
						name = excluded.name,
						command = excluded.command,
						connections = excluded.connections,
						coordinates = excluded.coordinates,
						deleted = excluded.deleted
				`,
				sql.Named("id", node.ID),
				sql.Named("name", node.Name),
				sql.Named("command", node.Command),
				sql.Named("connections", string(connectionsJSON)),
				sql.Named("graph_id", graphIdInt),
				sql.Named("coordinates", string(coordinatesJSON)),
				sql.Named("deleted", deletedInt),
			)
			database.Instance().Mutex.Unlock()

			if nodeErr != nil {
				slog.ErrorContext(r.Context(), "Failed to upsert node",
					slog.String("error", nodeErr.Error()),
					slog.String("node_id", node.ID),
					slog.String("graph_id", graphId),
				)
				http.Error(w, "Failed to upsert node into the database", http.StatusInternalServerError)
				return
			}
		}

		if commitErr := tx.Commit(); commitErr != nil {
			slog.ErrorContext(r.Context(), "Failed to commit transaction", slog.Any("error", commitErr))
			http.Error(w, "Failed to commit nodes to the database", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Nodes upserted successfully"))
	})

	http.HandleFunc("DELETE /api/graph", func(w http.ResponseWriter, r *http.Request) {

		/*
			TODO: Some sort of Authorisation flow
			r.Header.Get("x-request-id")

			TODO: Soft deletion?
		*/

		graphId := r.URL.Query().Get("id")

		if graphId == "" {
			slog.DebugContext(r.Context(), "Missing graph id for deletion")
			http.Error(w, "Missing graph id for deletion", http.StatusBadRequest)
			return
		}

		statement := `
			DELETE FROM graphs
			where id = ?;
		`

		database.Instance().Mutex.Lock()
		rows, deleteQueryErr := database.Instance().Exec(statement, graphId)
		database.Instance().Mutex.Unlock()

		if deleteQueryErr != nil {

			msg := "Failed to execute delete query"
			slog.ErrorContext(r.Context(), msg, slog.Any("error", deleteQueryErr), slog.String("graph_id", graphId))
			http.Error(w, msg, http.StatusInternalServerError)
			return
		}

		changedRowsCount, rowsAffectedErr := rows.RowsAffected()

		if rowsAffectedErr != nil {
			msg := "Could not determine the number of rows affected by the delete statement"
			// Not going to fail for this one, shouldn't happen anyways as we don't use this Go code to run DDL statements e.g. CREATE TABLE etc.
			slog.DebugContext(r.Context(), msg, slog.Any("error", rowsAffectedErr))
		}

		msg := fmt.Sprintf("Graph with id %s has been deleted. %d rows were affected", graphId, changedRowsCount)

		w.WriteHeader(http.StatusOK)

		w.Write([]byte(msg))

	})

	http.HandleFunc("DELETE /api/node", func(w http.ResponseWriter, r *http.Request) {
		/*
			TODO: Soft deletion?
		*/
		graphId := r.URL.Query().Get("graphId")

		graphIdInt64, err := strconv.ParseInt(graphId, 10, 64)

		if err != nil {
			slog.ErrorContext(r.Context(), "Could not parse graph id", slog.Any("error", err))
			http.Error(w, "Invalid graph id", http.StatusBadRequest)
			return
		}

		if graphId == "" {
			slog.ErrorContext(r.Context(), "Need a graph id to delete nodes for")
			http.Error(w, "Need a graph id to delete nodes for", http.StatusBadRequest)
			return
		}

		activePipelines, exists := pipeline.PipelineManager.ReadAllByGraphId(graphIdInt64)

		if exists {

			for key, value := range activePipelines {
				slog.DebugContext(r.Context(), "Cancelling pipeline", slog.String("pipeline_id", key.String()))
				value.Cancel()
			}
		}

		statement := `
		   UPDATE nodes
		   SET deleted = 1
		   WHERE graph_id = ?
		`

		rows, deleteQueryErr := database.Instance().Exec(statement, graphId)

		if deleteQueryErr != nil {
			msg := "Failed to delete nodes from the database"
			slog.ErrorContext(r.Context(), msg, slog.String("graph_id", graphId), slog.Any("error", deleteQueryErr))
			http.Error(w, msg, http.StatusInternalServerError)
			return
		}

		changedRowsCount, rowsAffectedErr := rows.RowsAffected()

		if rowsAffectedErr != nil {
			msg := "Could not determine the number of rows affected by the delete statement"
			// Not going to fail for this one, shouldn't happen anyways as we don't use this Go code to run DDL statements e.g. CREATE TABLE etc.
			slog.DebugContext(r.Context(), msg, slog.Any("error", rowsAffectedErr))
		}

		msg := fmt.Sprintf("Graph with id %s has been deleted. %d rows were affected", graphId, changedRowsCount)

		w.WriteHeader(http.StatusOK)

		w.Write([]byte(msg))

	})

	http.HandleFunc("DELETE /api/graphs", func(w http.ResponseWriter, r *http.Request) {
		rawIDs := r.URL.Query().Get("ids")

		if rawIDs == "" {
			http.Error(w, "Need at least one graph id to delete", http.StatusBadRequest)
			return
		}

		graphIDs := make([]int64, 0)

		for _, rawID := range strings.Split(rawIDs, ",") {
			trimmedID := strings.TrimSpace(rawID)
			if trimmedID == "" {
				http.Error(w, "Graph ids must not be empty", http.StatusBadRequest)
				return
			}

			id, err := strconv.ParseInt(trimmedID, 10, 64)
			if err != nil {
				slog.ErrorContext(r.Context(), "Could not parse graph id for bulk delete", slog.String("graph_id", trimmedID), slog.Any("error", err))
				http.Error(w, fmt.Sprintf("Could not parse graph id %q", trimmedID), http.StatusBadRequest)
				return
			}

			graphIDs = append(graphIDs, id)
		}

		placeholders := make([]string, len(graphIDs))

		args := make([]any, len(graphIDs))

		for i, id := range graphIDs {
			if id <= 0 {
				http.Error(w, "All graph ids must be positive integers", http.StatusBadRequest)
				return
			}

			placeholders[i] = "?"
			args[i] = id
		}

		statement := fmt.Sprintf("DELETE FROM graphs WHERE id IN (%s)", strings.Join(placeholders, ","))

		sqlResult, err := database.Instance().Exec(statement, args...)

		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to bulk delete graphs", slog.Any("error", err))
			http.Error(w, "Failed to delete graphs", http.StatusInternalServerError)
			return
		}

		count, err := sqlResult.RowsAffected()

		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to read rows affected for bulk graph delete", slog.Any("error", err))
			http.Error(w, "Failed to determine how many graphs were deleted", http.StatusInternalServerError)
			return
		}

		if count == 0 {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("No graphs found for the supplied ids"))
			return
		}

		msg := fmt.Sprintf("Deleted %d graph(s)", count)
		slog.Info(msg, slog.Any("graph_ids", graphIDs))
		w.Write([]byte(msg))
	})

	// TODO: Do not mix and match resource and query params for DELETE, pick one
	http.HandleFunc("DELETE /api/graph/{id}", func(w http.ResponseWriter, r *http.Request) {

		id := r.PathValue("id")

		if id == "" {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("Need a graph id to delete nodes for"))
			return
		}

		idInt, err := strconv.ParseInt(id, 10, 64)

		if err != nil {
			slog.ErrorContext(r.Context(), "Could not parse graph id", slog.Any("error", err))
			http.Error(w, "Could not parse graph id", http.StatusBadRequest)
			return
		}

		sqlResult, err := database.Instance().Exec("DELETE FROM graphs WHERE id = :id", sql.Named("id", idInt))

		count, err := sqlResult.RowsAffected()

		if count == 0 {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(fmt.Sprintf("No nodes found for graph id %s", id)))
			return
		}

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(fmt.Sprintf("Error deleting nodes for graph id %s: %s", id, err.Error())))
			return
		}

		msg := fmt.Sprintf("Nodes for graph id %s have been deleted. %d rows were affected", id, count)

		slog.Info(msg)

		w.Write([]byte(msg))

	})

	http.HandleFunc("GET /api/graphs", func(w http.ResponseWriter, r *http.Request) {
		graphs, err := database.GetAllGraphsMetadata()
		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to query graphs", slog.String("error", err.Error()))
			http.Error(w, "Failed to query graphs", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(graphs); err != nil {
			slog.ErrorContext(r.Context(), "Failed to encode graphs", slog.String("error", err.Error()))
			http.Error(w, "Failed to encode graphs", http.StatusInternalServerError)
			return
		}
	})

	http.HandleFunc("GET /api/graph/{graphId}", func(w http.ResponseWriter, r *http.Request) {
		graphId := r.PathValue("graphId")
		if graphId == "" {
			http.Error(w, "Missing graphId", http.StatusBadRequest)
			return
		}

		graphIdInt, err := strconv.ParseInt(graphId, 10, 64)
		if err != nil {
			http.Error(w, "Invalid graphId", http.StatusBadRequest)
			return
		}

		metadata, err := database.GetGraphMetadataById(graphIdInt)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "Graph not found", http.StatusNotFound)
				return
			}
			slog.ErrorContext(r.Context(), "Failed to query graph metadata", slog.String("error", err.Error()))
			http.Error(w, "Failed to query graph metadata", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(metadata); err != nil {
			slog.ErrorContext(r.Context(), "Failed to encode graph metadata", slog.String("error", err.Error()))
			http.Error(w, "Failed to encode graph metadata", http.StatusInternalServerError)
			return
		}
	})

	http.HandleFunc("GET /api/graph/{graphId}/nodes", func(w http.ResponseWriter, r *http.Request) {
		graphId := r.PathValue("graphId")
		if graphId == "" {
			http.Error(w, "Missing graphId", http.StatusBadRequest)
			return
		}

		graphIdInt, err := strconv.ParseInt(graphId, 10, 64)
		if err != nil {
			http.Error(w, "Invalid graphId", http.StatusBadRequest)
			return
		}

		nodes, err := database.GetNodesWithLatestBuildByGraphId(graphIdInt)
		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to query nodes for graph", slog.String("error", err.Error()))
			http.Error(w, "Failed to query nodes for graph", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(nodes); err != nil {
			slog.ErrorContext(r.Context(), "Failed to encode nodes", slog.String("error", err.Error()))
			http.Error(w, "Failed to encode nodes", http.StatusInternalServerError)
			return
		}
	})

	http.HandleFunc("GET /api/graph/{graphId}/node/{nodeId}/builds", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		nodeId := r.PathValue("nodeId")
		if nodeId == "" {
			http.Error(w, "Missing nodeId", http.StatusBadRequest)
			return
		}
		ctx = slogger.AppendContextFields(ctx, slog.String("nodeId", nodeId))

		var limit int
		limitQueryParam := r.URL.Query().Get("limit")
		if limitQueryParam != "" {
			var limitErr error
			limit, limitErr = strconv.Atoi(limitQueryParam)
			if limitErr != nil || limit < 0 {
				http.Error(w, "Invalid limit, must be a non-negative integer", http.StatusBadRequest)
				return
			}
		}

		builds, err := database.GetBuildsForNode(nodeId, limit)
		if err != nil {
			slog.ErrorContext(ctx, "Failed to query builds for node", slog.String("error", err.Error()))
			http.Error(w, "Failed to query builds", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(builds); err != nil {
			slog.ErrorContext(ctx, "Failed to encode builds", slog.String("error", err.Error()))
			http.Error(w, "Failed to encode builds", http.StatusInternalServerError)
			return
		}
	})

	http.HandleFunc("GET /api/graph/{graphId}/node/{nodeId}/build/{buildId}", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		buildId := r.PathValue("buildId")
		if buildId == "" {
			http.Error(w, "Missing buildId", http.StatusBadRequest)
			return
		}
		ctx = slogger.AppendContextFields(ctx, slog.String("buildId", buildId))

		build, err := database.GetBuildByBuildId(buildId)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "Build not found", http.StatusNotFound)
				return
			}
			slog.ErrorContext(ctx, "Failed to query build", slog.String("error", err.Error()))
			http.Error(w, "Failed to query build", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(build); err != nil {
			slog.ErrorContext(ctx, "Failed to encode build", slog.String("error", err.Error()))
			http.Error(w, "Failed to encode build", http.StatusInternalServerError)
			return
		}
	})

	http.HandleFunc("GET /api/graph/{graphId}/repo/{nodeId}", func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Cache-Control", "max-age=10")

		// TODO: Use resource params over query string params
		graphId := r.PathValue("graphId")
		if graphId == "" {
			msg := "Missing graph id"
			slog.DebugContext(r.Context(), msg)
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(msg))
			return
		}
		nodeId := r.PathValue("nodeId")

		if nodeId == "" {
			msg := "Missing node id"
			slog.DebugContext(r.Context(), msg)
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(msg))
			return
		}

		// TODO Loads of these need a final check of the err after rows.Next
		rows, err := database.Instance().Query(
			`
				SELECT 'project' AS variant, organisation, repository FROM graphs
				WHERE id = :graph_id
				UNION ALL
				SELECT 'node' AS variant, organisation, repository FROM nodes
				WHERE id = :node_id
				AND deleted = 0
			`,
			sql.Named("graph_id", graphId),
			sql.Named("node_id", nodeId),
		)

		if err != nil {
			graphIdField := slog.String("graph_id", graphId)
			errField := slog.Any("error", err)
			slog.ErrorContext(r.Context(), "Could not fetch git info for graph", graphIdField, errField)
			http.Error(w, "Could not fetch git info for graph", http.StatusInternalServerError)
			return
		}

		gitInfoByVariant := make(map[string]map[string]string)
		gitInfoByVariant["project"] = make(map[string]string)
		gitInfoByVariant["node"] = make(map[string]string)

		for rows.Next() {

			var variant string
			var org sql.NullString
			var repo sql.NullString

			err := rows.Scan(&variant, &org, &repo)

			if err != nil {
				graphIdField := slog.String("graph_id", graphId)
				errField := slog.Any("error", err)
				if err == sql.ErrNoRows {
					msg := "Could not find repo and organisation information for fetching commits"
					slog.ErrorContext(r.Context(), msg, errField, graphIdField)
					http.Error(w, msg, http.StatusNotFound)
					return
				} else {
					msg := "Could not find rep and organisation information for fetching commits. "
					slog.ErrorContext(r.Context(), msg, errField, graphIdField)
					http.Error(w, msg, http.StatusInternalServerError)
					return
				}
			}

			// TODO, what if they are both invalid all the time??
			if org.Valid && repo.Valid {
				gitInfoByVariant[variant]["organisation"] = org.String
				gitInfoByVariant[variant]["repository"] = repo.String
			}

		}

		var chosenOrg string
		var chosenRepo string

		// node level settings take precedence over project level settings
		if gitInfoByVariant["node"]["repository"] != "" && gitInfoByVariant["node"]["organisation"] != "" {
			chosenOrg = gitInfoByVariant["node"]["organisation"]
			chosenRepo = gitInfoByVariant["node"]["repository"]
		} else {
			chosenOrg = gitInfoByVariant["project"]["organisation"]
			chosenRepo = gitInfoByVariant["project"]["repository"]
		}

		globalSettings, err := database.GetGlobalSettings()

		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to get global settings", slog.String("error", err.Error()))
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		gitBranchToCommitsMap, err := git.GetCommitHistoryAcrossAllBranches(r.Context(), chosenOrg, chosenRepo, globalSettings)

		if err != nil {
			// TODO: Unauthorized is not always true, could be github is just broken
			if errors.Is(err, utils.ErrorNotGithubToken) || errors.Is(err, utils.ErrorGithubTokenCannotAccessProject) {
				http.Error(w, err.Error(), http.StatusUnauthorized)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		err = json.NewEncoder(w).Encode(gitBranchToCommitsMap)

		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to serialise git repo info as JSON", slog.String("error", err.Error()))
			http.Error(w, "Failed to serialise git repo info as JSON", http.StatusInternalServerError)
			return
		}

	})

	http.HandleFunc("PUT /api/node", func(w http.ResponseWriter, r *http.Request) {

		nodeSettings := types.NodeSettingsBody{}

		err := json.NewDecoder(r.Body).Decode(&nodeSettings)

		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to decode node settings", slog.String("error", err.Error()))
			http.Error(w, "Failed to decode node settings", http.StatusBadRequest)
			return
		}

		if nodeSettings.Id == "" {
			slog.DebugContext(r.Context(), "Missing node id in request")
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("need a node id"))
			return
		}

		ctx := slogger.AppendContextFields(r.Context(), slog.String("nodeId", nodeSettings.Id))

		var shallowCloneInt int
		var cloneSubmodulesInt int

		if nodeSettings.GitSettings.ShallowClone {
			shallowCloneInt = 1
		}

		if nodeSettings.GitSettings.CloneSubmodules {
			cloneSubmodulesInt = 1
		}

		// TODO These error messages are crap
		if len(nodeSettings.GitSettings.Organisation) > 0 && strings.TrimSpace(nodeSettings.GitSettings.Organisation) == "" {
			msg := "Organisation is required"
			slog.DebugContext(r.Context(), msg)
			http.Error(w, msg, http.StatusBadRequest)
			return
		}

		if len(nodeSettings.GitSettings.Repository) > 0 && strings.TrimSpace(nodeSettings.GitSettings.Repository) == "" {
			msg := "Repository is required"
			slog.DebugContext(r.Context(), msg)
			http.Error(w, msg, http.StatusBadRequest)
			return
		}

		if len(nodeSettings.GitSettings.Branch) > 0 && strings.TrimSpace(nodeSettings.GitSettings.Branch) == "" {
			msg := "Branch is required"
			slog.DebugContext(r.Context(), msg)
			http.Error(w, msg, http.StatusBadRequest)
			return
		}

		result, err := database.Instance().Exec(`
			UPDATE nodes SET
				name = :name,
				organisation = :organisation,
				branch = :branch,
				repository = :repository,
				shallow_clone = :shallow_clone,
				clone_submodules = :clone_submodules
			WHERE id = :id
		`,
			sql.Named("name", nodeSettings.Name),
			sql.Named("organisation", nodeSettings.GitSettings.Organisation),
			sql.Named("branch", nodeSettings.GitSettings.Branch),
			sql.Named("repository", nodeSettings.GitSettings.Repository),
			sql.Named("shallow_clone", shallowCloneInt),
			sql.Named("clone_submodules", cloneSubmodulesInt),
			sql.Named("id", nodeSettings.Id),
		)

		if err != nil {
			slog.ErrorContext(ctx, "Failed to update node settings in database", slog.String("error", err.Error()))
			http.Error(w, "Failed to update node settings", http.StatusInternalServerError)
			return
		}

		affectedRows, err := result.RowsAffected()

		if err != nil {
			slog.ErrorContext(ctx, "Failed to get rows affected", slog.String("error", err.Error()))
			http.Error(w, "Failed to update retrieve affected rows from db", http.StatusInternalServerError)
			return
		}

		if affectedRows == 0 {
			http.Error(w, "Node not found, could not update this node", http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Node settings updated"))
	})

	http.HandleFunc("POST /api/builds/cancel", func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		var cancelBuildRequest types.CancelBuildRequest

		err := json.NewDecoder(r.Body).Decode(&cancelBuildRequest)

		ctx := slogger.AppendContextFields(r.Context(), slog.String("execution_id", cancelBuildRequest.ExecutionId), slog.Int64("graph_id", cancelBuildRequest.GraphId))

		if err != nil {
			slog.ErrorContext(ctx, "Failed to decode cancel build request", slog.String("error", err.Error()))
			http.Error(w, "Failed to decode request body", http.StatusBadRequest)
			return
		}

		if cancelBuildRequest.ExecutionId == "" {
			slog.DebugContext(ctx, "Missing execution ID in request")
			http.Error(w, "Missing execution ID", http.StatusBadRequest)
			return
		}

		if cancelBuildRequest.GraphId == 0 {
			slog.DebugContext(ctx, "Graph ID of 0 is the nil value")
			http.Error(w, "Graph ID is required. It cannot be the nil value of 0", http.StatusBadRequest)
			return
		}

		uuid, err := uuid.Parse(cancelBuildRequest.ExecutionId)

		if err != nil {
			slog.ErrorContext(ctx, "Invalid execution ID format", slog.String("error", err.Error()))
			http.Error(w, "Invalid execution ID format", http.StatusBadRequest)
			return
		}

		pipelineState, exists := pipeline.PipelineManager.Read(cancelBuildRequest.GraphId, uuid)

		if !exists {
			slog.DebugContext(ctx, "Execution not found for cancellation")
			http.Error(w, "Execution not found", http.StatusNotFound)
			return
		}

		// TODO what if we spam the cancel request over and over? Will the page break?
		pipelineState.Cancel()

		slog.DebugContext(ctx, "Execution cancelled")

		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(fmt.Sprintf("Cancellation for %s has been accepted and will be processed", cancelBuildRequest.ExecutionId)))
	})

	http.HandleFunc("POST /api/builds/trigger", func(w http.ResponseWriter, r *http.Request) {

		defer r.Body.Close()
		var triggerRequest types.TriggerBuildRequest

		err := json.NewDecoder(r.Body).Decode(&triggerRequest)

		ctx := slogger.AppendContextFields(r.Context(), slog.Int64("graph_id", triggerRequest.GraphID))

		if err != nil {
			slog.ErrorContext(ctx, "Failed to decode trigger request", slog.String("error", err.Error()))
			http.Error(w, "Failed to decode request body", http.StatusBadRequest)
			return
		}

		if triggerRequest.CommitRef == "" {
			slog.ErrorContext(ctx, "Trigger failed: Missing commit ref")
			w.WriteHeader(http.StatusBadRequest)
			http.Error(w, "Bad request: a commit ref is required", http.StatusBadRequest)
			return
		}

		globalSettings, err := database.GetGlobalSettings()

		if err != nil {
			if errors.Is(err, utils.ErrorNotGithubToken) {
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(types.TriggerOrSyncThingStatus{
					Status:  types.ExcecutionStatusUnauthorised,
					Message: "Without a github token we cannot authenticate with github",
				})
				return
			} else {
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(types.TriggerOrSyncThingStatus{
					Status: types.ExcecutionStatusInternalServerError,
					// TODO: Don't just log the error as is
					Message: err.Error(),
				})
				return
			}
		}

		if globalSettings.GithubToken == "" && !globalSettings.UseLocalRepo {
			slog.WarnContext(ctx, "Trigger failed: Missing GitHub token")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(types.TriggerOrSyncThingStatus{
				Status:  types.ExcecutionStatusUnauthorised,
				Message: "Without a github token we cannot authenticate with github",
			})
			return
		} else {

			// TODO: Do not slow down trigger build by waiting for all of this to run, just put it in a thread and return the build id
			// quickly?

			nodesMap, err := database.GetAllGraphSettingsPerNodeForOneGraph(triggerRequest.GraphID, globalSettings.UseLocalRepo)

			if err != nil {
				slog.ErrorContext(ctx, "Failed to get per node graph settings", "error", err)
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if triggerRequest.TailEndNodeId != "" {
				// validate it actually exists in the db
				_, hasTailEndNodeId := nodesMap[triggerRequest.TailEndNodeId]

				if !hasTailEndNodeId {
					slog.ErrorContext(ctx, "Tail end node not found", "tail_end_node_id", triggerRequest.TailEndNodeId, "graph_id", triggerRequest.GraphID)
					http.Error(w, "The requested node id was not found in the db", http.StatusNotFound)
					return
				}
			}

			// TODO: deduplicate all of this with the synchronise.go file???
			deduplicatedCallMap := make(map[string]types.FooBar)
			deduplicatedRepoMap := make(map[string]types.FooBar)
			latestCommitMap := make(map[string]*types.Commit)
			repoMap := make(map[string]string)

			// First step: optimisation.
			// Deduplicate all calls; multiple nodes across could all point at the same grain of org/repo/branch
			for _, data := range nodesMap {

				compositeKey := data.GitSettings.Organisation + data.GitSettings.Repository + data.GitSettings.Branch

				if _, ok := deduplicatedCallMap[compositeKey]; !ok {

					// more complex, we can't just supply the commit ref to every single node. Some may point to different repos/branches.
					nodeTheRequestOriginatedFrom := nodesMap[triggerRequest.TailEndNodeId]
					// TODO: If we move the repository, branch and org stuff into a separate table we could foreign key onto it and avoid this checking???
					// We could also fix the edge case flaw of having a collision in org repo branch grain
					identical := nodeTheRequestOriginatedFrom.GitSettings.Organisation == data.GitSettings.Organisation && nodeTheRequestOriginatedFrom.GitSettings.Repository == data.GitSettings.Repository && nodeTheRequestOriginatedFrom.GitSettings.Branch == data.GitSettings.Branch

					if !identical {
						// we default to the head for this node that's not pointed at the "default" repo of this graph
						deduplicatedCallMap[compositeKey] = types.FooBar{
							GitSettings:    data.GitSettings,
							Sha:            "HEAD",
							ImpactedGraphs: make(map[int64]struct{}),
						}
					} else {
						deduplicatedCallMap[compositeKey] = types.FooBar{
							GitSettings:    data.GitSettings,
							Sha:            triggerRequest.CommitRef,
							ImpactedGraphs: make(map[int64]struct{}),
						}
					}

					deduplicatedCallMap[compositeKey].ImpactedGraphs[data.GraphID] = struct{}{}
				} else {
					deduplicatedCallMap[compositeKey].ImpactedGraphs[data.GraphID] = struct{}{}
				}

				// again, like sychronise.go comment, different grain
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

			// step three, load all of the git repos
			for compositeKey, gitConfigForRepoRetrieval := range deduplicatedRepoMap {

				doesRepoExist, err := git.DoesRepoExist(ctx, gitConfigForRepoRetrieval.GitSettings)

				if err != nil {

					slog.ErrorContext(ctx, "failed to check if repo exists", slog.String("error", err.Error()), slog.String("organisation", gitConfigForRepoRetrieval.GitSettings.Organisation), slog.String("repository", gitConfigForRepoRetrieval.GitSettings.Repository), "debug.stack", string(debug.Stack()))
					http.Error(w, "failed to check if repo exists", http.StatusInternalServerError)
					return
				}

				var repoDirectory string
				var repoErr error

				if doesRepoExist {
					repoDirectory, repoErr = git.FetchLatest(ctx, gitConfigForRepoRetrieval.GitSettings, globalSettings.GithubToken)
				} else {
					if !gitConfigForRepoRetrieval.GitSettings.UseLocalRepo {
						repoDirectory, repoErr = git.MirrorRepo(ctx, gitConfigForRepoRetrieval.GitSettings, globalSettings.GithubToken)
					} else {
						// same as synchronise we don't need to clone it it's already the mirror
						slog.ErrorContext(ctx, "Attempted to use local repo when no such repo has been configured", slog.String("organisation", gitConfigForRepoRetrieval.GitSettings.Organisation), slog.String("repository", gitConfigForRepoRetrieval.GitSettings.Repository), "debug.stack", string(debug.Stack()))
						outputDir, _ := utils.GetRepoDir()

						msg := fmt.Sprintf("Use local repo flag has been set to true, but you have not setup the build server with access to this repo at this location: %v/repos/%v-%v", outputDir, gitConfigForRepoRetrieval.GitSettings.Organisation, gitConfigForRepoRetrieval.GitSettings.Repository)
						http.Error(w, msg, http.StatusInternalServerError)
						return
					}
				}

				if repoErr != nil {
					slog.ErrorContext(ctx, "failed to clone repo or fetch latest I dunno TODO rewrite this msg", slog.String("error", repoErr.Error()), slog.String("organisation", gitConfigForRepoRetrieval.GitSettings.Organisation), slog.String("repository", gitConfigForRepoRetrieval.GitSettings.Repository), "debug.stack", string(debug.Stack()))
					http.Error(w, "failed to clone repo or fetch latest I dunno TODO rewrite this msg", http.StatusInternalServerError)
					return
				}

				repoMap[compositeKey] = repoDirectory
			}

			// Step two: make the api calls
			// TODO: Batching calls to speed this up
			// This will do for now since we'll have to see what rate limiting looks like anyways
			for compositeKey, config := range deduplicatedCallMap {
				var commit *types.Commit

				if config.Sha == "HEAD" {
					// trigger a full rebuild of all of the nodes, we just fetch the latest commit on every single node
					commit, err = git.GetLatestCommitInfo(ctx, config.GitSettings)
				} else {
					commit, err = git.GetCommitInfoBySha(ctx, config.GitSettings, triggerRequest.CommitRef)
				}
				if err != nil {
					slog.ErrorContext(ctx, "failed to get latest commit for repository", slog.String("error", err.Error()), slog.String("organisation", config.GitSettings.Organisation), slog.String("repository", config.GitSettings.Repository), slog.String("branch", config.GitSettings.Branch))
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}

				latestCommitMap[compositeKey] = commit

			}

			// Step 3: insert the git commit info into each node
			for nodeId, node := range nodesMap {
				node.CommitToBuild = *latestCommitMap[node.GitSettings.Organisation+node.GitSettings.Repository+node.GitSettings.Branch]
				node.CloneRepoPath = repoMap[node.GitSettings.Organisation+node.GitSettings.Repository]
				nodesMap[nodeId] = node
			}

			executionRequest := types.ExecutionRequest{
				GithubToken:   globalSettings.GithubToken,
				NodesMap:      nodesMap,
				GraphID:       triggerRequest.GraphID,
				TailEndNodeId: triggerRequest.TailEndNodeId,
			}

			pipelineExecutionId, err := pipeline.CreatePipelineStateObjectAndEnqueue(&executionRequest)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			} else {
				w.WriteHeader(http.StatusAccepted)
			}

			slog.InfoContext(ctx, "Build triggered", slog.String("executionId", pipelineExecutionId.String()))

			json.NewEncoder(w).Encode(types.TriggerOrSyncThingStatus{
				Status:  types.ExecutionStatusNodeStarted,
				Message: pipelineExecutionId.String(),
			})
			return
		}
	})

	http.HandleFunc("GET /api/database/export", func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", `attachment; filename="database.db"`)

		err := database.Export(r.Context(), w)

		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to export database", slog.String("error", err.Error()))
			http.Error(w, "Failed to export database", http.StatusInternalServerError)
			return
		}

	})

	http.HandleFunc("GET /api/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		graphId := r.URL.Query().Get("graphId")

		if graphId == "" {
			slog.DebugContext(r.Context(), "Missing graph id in events request")
			http.Error(w, "graph id is required", http.StatusBadRequest)
			return
		}

		graphIdInt, err := strconv.ParseInt(graphId, 10, 64)

		if err != nil {
			slog.ErrorContext(r.Context(), "Invalid graph id", "error", err.Error())
			http.Error(w, "Invalid graph id", http.StatusBadRequest)
			return
		}

		rc := http.NewResponseController(w)

		sseUUID, err := utils.GenerateUUIDV7()

		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to generate sse uuid", "error", err.Error())
			http.Error(w, "Unable to generate an UUID to track this SSE connection with", http.StatusInternalServerError)
			return
		}

		ctx := slogger.AppendContextFields(r.Context(), slog.String("graphId", graphId))

		start := time.Now()
		slog.DebugContext(ctx, "sse connection initialising")
		sseConn := sse.SSEManager.InitServerSentEventConnection(sseUUID, graphIdInt)
		slog.DebugContext(ctx, "sse connection initialised", slog.Duration("duration", time.Since(start)))

		// Send retry interval to client (in milliseconds)
		fmt.Fprintf(w, "retry: 3000\n\n")
		rc.Flush()

		// just in case we connect late and a pipeline is already running we replay old messages first
		allMessages := pipeline.PipelineManager.GetAllMessagesForGraph(graphIdInt)

		for _, val := range allMessages {
			// dump it into our channel for in processing
			sseConn.Channel.Input <- val
		}

		ticker := time.NewTicker(5 * time.Second)

		defer ticker.Stop()

		for {
			select {
			case <-r.Context().Done():
				slog.DebugContext(ctx, "connection closed by client")
				sse.SSEManager.MarkConnectionAsClosed(sseUUID, graphIdInt)
				return
			case event, ok := <-sseConn.Channel.Output:
				if !ok {
					slog.ErrorContext(ctx, "SSE output channel closed unexpectedly. This should be reviewed as is unexpected behaviour")
					return
				}
				bytes, err := json.Marshal(event)
				if err != nil {
					slog.ErrorContext(ctx, "Failed to marshal SSE event", slog.Any("error", err))
					return
				}

				eventType := event.GetEventType()

				slog.DebugContext(ctx, "sending this event to the client", slog.String("event_type", string(eventType)), slog.Any("event_object", event))

				fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event.GetEventType(), string(bytes))

				err = rc.Flush()
				if err != nil {
					slog.WarnContext(ctx, "unable to flush response", slog.Any("error", err))
				}
			case <-ticker.C:
				fmt.Fprintf(w, "event: heartbeat\ndata: %s\n\n", time.Now().Format(time.RFC3339))
				err := rc.Flush()
				if err != nil {
					slog.WarnContext(ctx, "unable to flush response", slog.Any("error", err))
				}
			}

		}
	})

	server := &http.Server{
		Addr: ":" + port,
		Handler: utils.Chain(
			http.DefaultServeMux,
			utils.TraceMiddleware,
			utils.CorsMiddleware,
		),
	}

	serverStopped := make(chan bool, 1)

	go func() {
		slog.Info("Starting App on port ")
		err := server.ListenAndServe()

		if err != http.ErrServerClosed {
			slog.Error("Unable to start the server: " + err.Error())
			os.Exit(1)
		}

		slog.Info("SHUTDOWN SEQUENCE - Stopped serving new connections")

		serverStopped <- true
	}()

	graphIds, err := database.GetAllGraphsIds()

	if err != nil {
		panic(err)
	}

	var wg sync.WaitGroup

	wg.Add(len(graphIds))

	// this will create a consumer per graph id for all events
	for _, graphId := range graphIds {
		pipeline.PipelineQueueing.Create(graphId)
		go pipeline.PipelineQueueing.Listen(context.TODO(), graphId)
		wg.Done()
	}

	wg.Wait()

	// Create a channel to listen for OS signals
	stop := make(chan os.Signal, 1)

	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	syncCtx, syncCancel := context.WithCancel(context.Background())

	notifySynchronisePipeline := make(chan struct{})
	syncStopped := make(chan struct{}, 1)

	go func() {

		ticker := time.NewTicker(time.Second * 10)

		for {
			select {
			case <-ticker.C:
				// Run Synchronise in its own goroutine so we can abandon it on shutdown.
				// If shutdown fires while Synchronise is stuck in an uncancellable call
				// (e.g. a DB lock), we leak this goroutine — the process is about to exit anyway.
				// TODO: Actually don't use this hack and propogate the context all the way through
				syncDone := make(chan struct{})
				go func() {
					defer close(syncDone)
					defer func() {
						if err := recover(); err != nil {
							slog.Error("Synchronise failed", "error", err)
						}
					}()
					slog.Info("Synchronising")
					pipeline.Synchronise(syncCtx)
				}()

				select {
				case <-syncDone:
					// completed normally
				case <-notifySynchronisePipeline:
					slog.Warn("Shutdown signalled while Synchronise was running, abandoning it")
					syncStopped <- struct{}{}
					return
				}
			case <-notifySynchronisePipeline:
				slog.Info("Shutting down ticker")
				syncStopped <- struct{}{}
				return
			}
		}

	}()

	<-stop
	syncCancel()
	close(notifySynchronisePipeline)
	<-syncStopped

	slog.Info("SHUTDOWN SEQUENCE - Begin shutdown")

	pipeline.PipelineManager.CancelAllThePipelines()

	slog.Info("All pipelines cancelled")

	// Bounded grace period: long-lived handlers (e.g. SSE streams) will never
	// return on their own, so don't wait forever for them.
	// TODO: Close all of the server sent event connections
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("Server shutdown failed (likely long-lived connections still open - TODO close the connections!)", "error", err)
	}

	<-serverStopped

	container.ShutdownBuildkit(context.TODO())
	container.ShutdownContainerd(context.TODO())

	slog.Info("Grace period of 10 seconds before exit")

	// TODO: This is rubbish, we should just wait for the active pipelines to be empty
	timer := time.NewTimer(time.Second * 1)

	<-timer.C

	os.Exit(0)
}
