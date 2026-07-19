package git

import (
	"backend/database"
	"backend/types"
	"backend/utils"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	// TODO: Replace git-go with my own solution. I am only using this library
	// as native git log does not support a JSON format.
	// Generally I have found this library to be slower than calling git from exec.Command
	// but in this instance git log does not do a JSON structured output

	gitgo "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/google/uuid"
)

const baseGithubUrl = "https://api.github.com"

func GetLatestCommitInfo(ctx context.Context, gitSettings types.GitConfig) (*types.Commit, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "GetLatestCommitInfo", "duration_ms", time.Since(start).Milliseconds())
	}()

	if gitSettings.UseLocalRepo {
		outputDir, err := utils.GetRepoDir()
		if err != nil {
			return nil, err
		}
		repoPath := fmt.Sprintf("%s/%s-%s", outputDir, gitSettings.Organisation, gitSettings.Repository)
		r, repoErr := gitgo.PlainOpen(repoPath)
		if repoErr != nil {
			return nil, fmt.Errorf("failed to open local repo named %v at directory %v: %v", gitSettings.Repository, repoPath, repoErr)
		}
		logOpts := &gitgo.LogOptions{Order: gitgo.LogOrderCommitterTime}
		iter, logErr := r.Log(logOpts)
		if logErr != nil {
			return nil, fmt.Errorf("failed to get git logs from local bare repo, make sure that you have pushed your changes to this remote or is this command won't work! %w", logErr)
		}
		defer iter.Close()

		c, nextErr := iter.Next()

		if nextErr != nil {
			return nil, fmt.Errorf("no commits found in local repo named %v at directory %v: %w", gitSettings.Repository, repoPath, nextErr)
		}

		return &types.Commit{
			Sha:         c.Hash.String(),
			Author:      c.Author.Name,
			Message:     strings.TrimSpace(c.Message),
			DateCreated: c.Author.When.Format(time.RFC3339),
		}, nil
	}

	// TODO: Don't do this DB call on every api call?
	githubToken, err := database.GetGithubToken()

	if err != nil {
		return nil, err
	}

	if githubToken == "" {
		return nil, utils.ErrorNotGithubToken
	}

	path := fmt.Sprintf("/repos/%s/%s/commits?sha=%s&per_page=1", gitSettings.Organisation, gitSettings.Repository, gitSettings.Branch)

	slog.InfoContext(ctx, "Fetching latest commit", "path", path)

	resp, err := doGithubRequest(ctx, githubToken, path)

	if err != nil {
		return nil, fmt.Errorf("failed to get latest commit: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Failed to get latest commit, does this github token have access to this repo? %s", resp.Status)
	}

	var data []map[string]any

	err = json.NewDecoder(resp.Body).Decode(&data)

	if err != nil {
		return nil, fmt.Errorf("failed to decode commit: %w", err)
	}

	lastCommit := data[0]

	sha, ok := lastCommit["sha"].(string)

	if !ok {
		return nil, fmt.Errorf("sha was not a string")
	}

	commitObj, ok := lastCommit["commit"].(map[string]any)

	if !ok {
		return nil, fmt.Errorf("commit was not an object %v", commitObj)
	}

	authorObj, ok := commitObj["author"].(map[string]any)

	if !ok {
		return nil, fmt.Errorf("author was not an object %v", authorObj)
	}

	message, ok := commitObj["message"].(string)

	if !ok {
		return nil, fmt.Errorf("message was not a string")
	}

	commit := types.Commit{
		Sha:         sha,
		Author:      authorObj["name"].(string),
		Message:     message,
		DateCreated: authorObj["date"].(string),
	}

	// first git commit is the latest one
	return &commit, nil
}

func GetAllCommits(ctx context.Context, gitSettings types.GitConfig, globalSettings types.GlobalSettings) (*[]types.Commit, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "GetAllCommits", "duration_ms", time.Since(start).Milliseconds())
	}()

	if globalSettings.UseLocalRepo {
		outputDir, err := utils.GetRepoDir()
		if err != nil {
			return nil, err
		}
		repoPath := fmt.Sprintf("%s/%s-%s", outputDir, gitSettings.Organisation, gitSettings.Repository)
		r, repoErr := gitgo.PlainOpen(repoPath)
		if repoErr != nil {
			return nil, fmt.Errorf("failed to open local repo: %w", repoErr)
		}
		logOpts := &gitgo.LogOptions{Order: gitgo.LogOrderCommitterTime}
		iter, logErr := r.Log(logOpts)
		if logErr != nil {
			return nil, fmt.Errorf("failed to get log from local repo: %w", logErr)
		}
		defer iter.Close()

		commits := []types.Commit{}
		count := 0
		forEachErr := iter.ForEach(func(c *object.Commit) error {
			if count >= 50 {
				return fmt.Errorf("limit reached")
			}
			commits = append(commits, types.Commit{
				Sha:         c.Hash.String(),
				Author:      c.Author.Name,
				Message:     strings.TrimSpace(c.Message),
				DateCreated: c.Author.When.Format(time.RFC3339),
			})
			count++
			return nil
		})
		if forEachErr != nil && forEachErr.Error() != "limit reached" {
			return nil, fmt.Errorf("failed to iterate commits: %w", forEachErr)
		}
		return &commits, nil
	}

	// TODO actually get all the commits
	//
	// TODO: Don't do this DB call on every api call?
	githubToken, err := database.GetGithubToken()

	if err != nil {
		return nil, err
	}

	if githubToken == "" {
		return nil, utils.ErrorNotGithubToken
	}

	path := fmt.Sprintf("/repos/%s/%s/commits?sha=%s&per_page=50", gitSettings.Organisation, gitSettings.Repository, gitSettings.Branch)

	slog.InfoContext(ctx, "Fetching all commits", "path", path)

	resp, err := doGithubRequest(ctx, githubToken, path)

	if err != nil {
		return nil, fmt.Errorf("Failed to communicate with GitHub to get the latest commit: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Failed to get all commits, does this github token have access to this repo? %v", resp.Status)
	}

	var data []map[string]any

	err = json.NewDecoder(resp.Body).Decode(&data)

	if err != nil {
		return nil, fmt.Errorf("failed to decode commit: %w", err)
	}

	commits := []types.Commit{}

	for _, commitData := range data {
		sha, ok := commitData["sha"].(string)
		if !ok {

			return nil, fmt.Errorf("sha was not a string")
		}

		commitObj, ok := commitData["commit"].(map[string]any)

		if !ok {
			return nil, fmt.Errorf("commit was not an object %v", commitObj)
		}

		authorObj, ok := commitObj["author"].(map[string]any)

		if !ok {
			return nil, fmt.Errorf("author was not an object %v", authorObj)
		}

		message, ok := commitObj["message"].(string)

		if !ok {
			return nil, fmt.Errorf("message was not a string")
		}

		commits = append(commits, types.Commit{
			Sha:         sha,
			Author:      authorObj["name"].(string),
			Message:     message,
			DateCreated: authorObj["date"].(string),
		})

	}

	return &commits, nil
}

func CopyRepo(ctx context.Context, buildId string, nodeToExecute types.Node) (string, error) {

	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "CopyMirror", "duration_ms", time.Since(start).Milliseconds())
	}()

	// TODO does it work if I use a relative path?
	outputDir, err := utils.GetBaseDir()

	if err != nil {
		return "", err
	}

	outputPath := fmt.Sprintf("%v/builds/%v", outputDir, buildId)

	// shared will clone the repo but just refer back to the original objects in the .git folder
	// i.e. git count-objects -v will return 0 for the copy.
	command := []string{"git", "clone", "--shared", nodeToExecute.CloneRepoPath, outputPath}

	cmd := exec.CommandContext(ctx, command[0], command[1:]...)

	output, err := cmd.CombinedOutput()

	if err != nil {
		return "", fmt.Errorf("failed to generate copy of mirror: %w output: %s", err, string(output))
	}

	return outputPath, nil

}

func DoesRepoExist(ctx context.Context, gitConfig types.GitConfig) (bool, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "DoesRepoExist", "duration_ms", time.Since(start).Milliseconds())
	}()

	outputDir, err := utils.GetRepoDir()

	if err != nil {
		return false, err
	}

	path := fmt.Sprintf("%v/%s-%s", outputDir, gitConfig.Organisation, gitConfig.Repository)

	// If the directory doesn't exist, it's definitely not a repo.
	if _, err := os.Stat(path); os.IsNotExist(err) {
		slog.DebugContext(ctx, "No repo exists at this directory", "path", path, "error", err)
		return false, nil
	}

	command := []string{"git", "-C", path, "rev-parse", "--is-bare-repository"}
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)

	bytes, err := cmd.CombinedOutput()
	if err != nil {
		return false, fmt.Errorf("failed to check if repo is bare: %v %w", path, err)
	}

	isBare, err := strconv.ParseBool(strings.TrimSpace(string(bytes)))
	if err != nil {
		return false, fmt.Errorf("failed to parse repo is bare: %v %w", path, err)
	}

	return isBare, nil
}

func MirrorRepo(ctx context.Context, gitConfig types.GitConfig, githubToken string) (string, error) {
	/*
	 * TODO: This needs a mutex lock; if synchronise and trigger build try and do the same op at the same time the git clone will error
	 */
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "MirrorRepo", "duration_ms", time.Since(start).Milliseconds())
	}()
	url := fmt.Sprintf("https://%s@github.com/%s/%s.git", githubToken, gitConfig.Organisation, gitConfig.Repository)

	// TODO Worth Testing both variants
	outputDir, err := utils.GetRepoDir()

	if err != nil {
		return "", err
	}

	directory := fmt.Sprintf("%v/%s-%s", outputDir, gitConfig.Organisation, gitConfig.Repository)

	argString := []string{"--mirror", "--recurse-submodules"}

	argString = append(argString, []string{url, directory}...)

	finalisedArguments := []string{"-c", "advice.detachedHead=false", "clone"}

	finalisedArguments = append(finalisedArguments, argString...)

	// TODO: Logs will log secrets!!!! Same goes for the user with the logs they see. We must obfuscate
	// slog.InfoContext(ctx, fmt.Sprintf("Final arg set to execute %v", finalisedArguments))

	cmd := exec.Command("git", finalisedArguments...)

	output, err := cmd.CombinedOutput()
	slog.DebugContext(ctx, "Bare repo clone", "output", string(output))

	if err != nil {
		return "", fmt.Errorf("bare git clone failed: %w %s", err, output)
	}

	return directory, nil
}

func FetchLatest(ctx context.Context, gitConfig types.GitConfig, githubToken string) (string, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "FetchLatest", "duration_ms", time.Since(start).Milliseconds())
	}()

	// TODO does it work if I use a relative path?
	outputDir, err := utils.GetRepoDir()

	if err != nil {
		return "", err
	}

	dir := fmt.Sprintf("%v/%v-%v", outputDir, gitConfig.Organisation, gitConfig.Repository)

	// TODO: Why is this trying to talk to github???
	if gitConfig.UseLocalRepo {
		// this probably isn't required tbh as the the repo is being pushed into.
		cmd := exec.CommandContext(ctx, "git", "fetch")
		cmd.Dir = dir
		output, err := cmd.CombinedOutput()
		slog.DebugContext(ctx, "Fetched latest locally", "output", string(output), "dir", cmd.Dir)
		if err != nil {
			return cmd.Dir, fmt.Errorf("local git fetch failed: %w output: %s", err, string(output))
		}
		return cmd.Dir, nil
	}

	url := fmt.Sprintf("https://%s@github.com/%s/%s.git", githubToken, gitConfig.Organisation, gitConfig.Repository)
	cmd := exec.Command("git", "fetch", url)
	cmd.Dir = dir

	output, err := cmd.CombinedOutput()
	slog.DebugContext(ctx, "Fetched latest", "output", string(output))
	if err != nil {
		return cmd.Dir, fmt.Errorf("git fetch failed: %w output: %s", err, string(output))
	}

	return cmd.Dir, nil
}

func CloneRepo(ctx context.Context, buildId uuid.UUID, nodeToExecute types.Node, githubToken string) (string, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "CloneRepo", "duration_ms", time.Since(start).Milliseconds())
	}()
	/*
	* TODO
	* - We should leverage reference on the initial git clone. This means we should pivot at some point
	* to never deleting cloned repos, but instead store them and leverage --reference to reduce I/O
	 */

	argString := []string{"--revision", nodeToExecute.CommitToBuild.Sha}

	if nodeToExecute.GitSettings.CloneSubmodules {
		argString = append(argString, "--recurse-submodules")
		if nodeToExecute.GitSettings.ShallowClone {
			argString = append(argString, "--shallow-submodules")
		}
	}

	url := fmt.Sprintf("https://%s@github.com/%s/%s.git", githubToken, nodeToExecute.GitSettings.Organisation, nodeToExecute.GitSettings.Repository)

	// TODO does it work if I use a relative path?
	outputDir, err := utils.GetRepoDir()

	if err != nil {
		return "", err
	}

	directory := fmt.Sprintf("%v/%s_%s", outputDir, buildId.String(), time.Now().Format("2006-01-02_15-04-05"))

	argString = append(argString, []string{url, directory}...)

	finalisedArguments := []string{"-c", "advice.detachedHead=false", "clone"}

	finalisedArguments = append(finalisedArguments, argString...)

	// TODO: Logs will log secrets!!!! Same goes for the user with the logs they see. We must obfuscate
	// slog.InfoContext(ctx, fmt.Sprintf("Final arg set to execute %v", finalisedArguments))

	cmd := exec.Command("git", finalisedArguments...)

	output, err := cmd.CombinedOutput()
	slog.DebugContext(ctx, "Cloned repo", "output", string(output))
	if err != nil {
		return "", fmt.Errorf("git clone failed: %w output: %s", err, string(output))
	}

	return directory, nil
}

func doGithubRequest(ctx context.Context, githubToken string, path string) (*http.Response, error) {
	client := &http.Client{}

	// check token is valid
	req, err := http.NewRequestWithContext(ctx, "GET", baseGithubUrl+path, nil)

	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "token "+githubToken)
	req.Header.Set("Accept", "application/vnd.github+json")

	return client.Do(req)
}

func ValidateToken(ctx context.Context, githubToken string) (int, string, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "ValidateToken", "duration_ms", time.Since(start).Milliseconds())
	}()
	resp, err := doGithubRequest(ctx, githubToken, "")
	if err != nil {
		if resp != nil {
			return resp.StatusCode, resp.Status, err
		}
	}

	defer resp.Body.Close()

	return resp.StatusCode, resp.Status, nil
}

func GetBranches(ctx context.Context, organisation string, repository string, globalSettings types.GlobalSettings) ([]types.GitBranch, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "GetBranches", "duration_ms", time.Since(start).Milliseconds())
	}()

	if globalSettings.UseLocalRepo {
		outputDir, err := utils.GetRepoDir()
		if err != nil {
			return nil, err
		}
		repoPath := fmt.Sprintf("%s/%s-%s", outputDir, organisation, repository)
		r, repoErr := gitgo.PlainOpen(repoPath)
		if repoErr != nil {
			return nil, fmt.Errorf("failed to open local repo: %w", repoErr)
		}

		branchIter, iterErr := r.Branches()
		if iterErr != nil {
			return nil, fmt.Errorf("failed to list branches from local repo: %w", iterErr)
		}
		defer branchIter.Close()

		var branches []types.GitBranch
		forEachErr := branchIter.ForEach(func(ref *plumbing.Reference) error {
			if !ref.Name().IsBranch() {
				return nil
			}
			c, commitErr := r.CommitObject(ref.Hash())
			if commitErr != nil {
				return nil
			}
			branches = append(branches, types.GitBranch{
				Name: ref.Name().Short(),
				Commit: types.Commit{
					Sha:         c.Hash.String(),
					Author:      c.Author.Name,
					Message:     strings.TrimSpace(c.Message),
					DateCreated: c.Author.When.Format(time.RFC3339),
				},
				Protected: false,
			})
			return nil
		})
		if forEachErr != nil {
			return nil, fmt.Errorf("failed to iterate branches: %w", forEachErr)
		}

		return branches, nil
	}

	resp, err := doGithubRequest(ctx, globalSettings.GithubToken, fmt.Sprintf("/repos/%s/%s/branches", organisation, repository))

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		slog.ErrorContext(ctx, "Failed to get git branch info %s %s", slog.Int("status_code", resp.StatusCode))
		return nil, utils.ErrorGithubTokenCannotAccessProject
	}

	var branches []types.GitBranch

	err = json.NewDecoder(resp.Body).Decode(&branches)

	if err != nil {
		slog.ErrorContext(ctx, "Failed to decode git branch info %s", slog.String("error", err.Error()))
		return nil, utils.ErrorGithubTokenCannotAccessProject
	}

	return branches, nil

}

func GetCommitHistoryAcrossAllBranches(ctx context.Context, organisation string, repository string, globalSettings types.GlobalSettings) (types.BranchToCommitsMap, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "GetCommitHistoryAcrossAllBranches", "duration_ms", time.Since(start).Milliseconds())
	}()

	gitBranches, err := GetBranches(ctx, organisation, repository, globalSettings)

	if err != nil {
		return nil, err
	}

	branchesAndCommits := types.BranchToCommitsMap{}

	// TODO: batching if we have loads of branches this would be slow
	for _, branchData := range gitBranches {

		gitCommits, err := GetAllCommits(ctx, types.GitConfig{
			Organisation: organisation,
			Branch:       branchData.Name,
			Repository:   repository,
		}, globalSettings)

		if err != nil {
			return nil, fmt.Errorf("failed to get git commit history for branch %s: %v", branchData.Name, err)
		}

		if len(*gitCommits) == 0 {
			return nil, fmt.Errorf("no git commits found")
		}

		branchesAndCommits[branchData.Name] = *gitCommits
	}

	return branchesAndCommits, nil
}

func GetCommitInfoBySha(ctx context.Context, settings types.GitConfig, sha string) (*types.Commit, error) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "GetCommitInfoBySha", "duration_ms", time.Since(start).Milliseconds())
	}()

	if settings.UseLocalRepo {

		outputDir, err := utils.GetRepoDir()
		if err != nil {
			return nil, err
		}

		repoPath := fmt.Sprintf("%s/%s-%s", outputDir, settings.Organisation, settings.Repository)
		r, repoErr := gitgo.PlainOpen(repoPath)
		if repoErr != nil {
			return nil, fmt.Errorf("failed to open local repo: %w", repoErr)
		}
		h, success := plumbing.FromHex(sha)
		if !success {
			return nil, fmt.Errorf("invalid sha %s", sha)
		}
		c, commitErr := r.CommitObject(h)
		if commitErr != nil {
			return nil, fmt.Errorf("commit %s not found in local repo: %w", sha, commitErr)
		}
		return &types.Commit{
			Sha:         c.Hash.String(),
			Author:      c.Author.Name,
			Message:     strings.TrimSpace(c.Message),
			DateCreated: c.Author.When.Format(time.RFC3339),
		}, nil
	}

	// TODO: Don't do this DB call on every api call?
	githubToken, err := database.GetGithubToken()

	if err != nil {
		return nil, err
	}

	if githubToken == "" {
		return nil, utils.ErrorNotGithubToken
	}

	// confusingly the sha query param is also suitable for the branch name
	resp, err := doGithubRequest(ctx, githubToken, fmt.Sprintf("/repos/%s/%s/commits/%s?sha=%s", settings.Organisation, settings.Repository, sha, settings.Branch))

	if err != nil {
		if resp != nil {
			return nil, fmt.Errorf("failed to get commit by sha %d %s: %w", resp.StatusCode, resp.Status, err)
		}
		return nil, fmt.Errorf("failed to get commit by sha: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		slog.InfoContext(ctx, fmt.Sprintf("Failed to get commit by sha %v %v", resp.StatusCode, resp.Status))
		return nil, fmt.Errorf("failed to get commit by sha: status %d %s", resp.StatusCode, resp.Status)
	}

	var gitCommit types.Commit

	err = json.NewDecoder(resp.Body).Decode(&gitCommit)

	if err != nil {
		return nil, fmt.Errorf("failed to decode commit: %w", err)
	}

	return &gitCommit, nil
}
