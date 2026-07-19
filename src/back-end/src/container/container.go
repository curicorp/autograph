package container

import (
	"backend/utils"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"time"

	_ "embed"
)

const DIND_IMAGE = "docker:29-dind@sha256:7bb861a04bb42bda1d237fc2cb539f9823c9b666ecfbfdbd3e534ab74c8cb976"
const MOBY_IMAGE = "moby/buildkit:v0.30.0@sha256:0168606be2315b7c807a03b3d8aa79beefdb31c98740cebdffdfeebf31190c9f"
const BUILDKIT_NAME = "autograph-buildkit"
const CONTAINERD_NAME = "autograph-containerd"

// Each DinD gets an isolated data-root and exec-root under these shared parents.
// Both paths must be visible to the standalone containerd (where runc runs) AND
// to each DinD (where dockerd runs). rshared propagation is required because
// dockerd creates overlay mounts under these paths that runc must resolve.
const DIND_DATA_DIR = "/var/lib/dind/data"
const DIND_RUN_DIR = "/var/lib/dind/run"

//go:embed current
var current []byte

//go:embed shared
var shared []byte

func InitConfigAndContainerState() {

	baseDir, err := utils.GetBaseDir()

	if err != nil {
		panic(err)
	}

	err = os.WriteFile(baseDir+"/current", current, 0o644)

	if err != nil {
		panic(err)
	}

	err = os.WriteFile(baseDir+"/shared", shared, 0o644)

	if err != nil {
		panic(err)
	}

	for _, dir := range []string{
		baseDir + "/dind/data",
		baseDir + "/dind/run",
		baseDir + "/containerd/data",
		baseDir + "/containerd/state",
		baseDir + "/builds",
		baseDir + "/buildkit",
	} {
		if err := os.MkdirAll(dir, 0o711); err != nil {
			panic(err)
		}
	}

}

/*
 * TODO: I think we should just skip docker and go straight down in the use of linux namespaces.
 * Docker container provisiong has way more overhead than using linux namespaces directly in my local testing.
 */

func PullBaseImages(ctx context.Context) error {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "PullBaseImage", "duration_ms", time.Since(start).Milliseconds())
	}()

	for _, image := range []string{DIND_IMAGE, MOBY_IMAGE} {

		// Check if the image already exists locally, docker pull does HEAD requests that take over a second to complete! We can skip that altogether this way
		inspectCmd := exec.Command("docker", "image", "inspect", image)
		if err := inspectCmd.Run(); err == nil {
			slog.DebugContext(ctx, "Base image already exists locally, skipping pull", slog.String("image", image))
			continue
		}

		slog.DebugContext(ctx, "Pulling base image to avoid cold start", slog.String("image", image))

		cmd := exec.Command("docker", "pull", image)

		output, err := cmd.CombinedOutput()

		if err != nil {
			slog.ErrorContext(ctx, "Base image pull failed", slog.String("error", err.Error()), slog.String("output", string(output)))
			return err
		}

		slog.DebugContext(ctx, "Base image pull completed")
	}
	return nil
}

func InitBuildkit(ctx context.Context) error {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "InitBuildkit", "duration_ms", time.Since(start).Milliseconds())
	}()

	baseDir, err := utils.GetBaseDir()
	if err != nil {
		return err
	}

	ShutdownBuildkit(context.TODO())

	command := []string{
		"run",
		"--rm",
		"--privileged",
		"--net=host",
		"--health-cmd", "buildctl --addr tcp://localhost:1234 debug workers",
		"--health-interval", "1s",
		"--health-timeout", "2s",
		"--health-retries", "3",
		"-v",
		baseDir + "/buildkit:/var/lib/buildkit",
		"-d",
		"--name", BUILDKIT_NAME,
		MOBY_IMAGE,
		"--addr", "tcp://0.0.0.0:1234",
	}

	cmd := exec.Command("docker", command...)

	output, err := cmd.CombinedOutput()

	slog.DebugContext(ctx, string(output))

	if err != nil {
		return fmt.Errorf("could not init buildkit container: %v", string(output))
	}

	if err := WaitForHealthy(ctx, BUILDKIT_NAME); err != nil {
		return fmt.Errorf("buildkit container did not become healthy: %w", err)
	}

	return nil
}

func ShutdownBuildkit(ctx context.Context) {
	// to do, an actual graceful shutdown
	output, err := exec.Command("docker", "rm", "-f", BUILDKIT_NAME).CombinedOutput()
	if err != nil {
		slog.WarnContext(ctx, "Failed to shutdown buildkit", slog.String("error", err.Error()), slog.String("output", string(output)))
	}
}

/*
 *
 * Why this exists: a shared buildkitd gives us a shared build cache, but
 * `docker buildx build --load` exports the image into the local docker
 * daemon's image store — which is per-DinD and ephemeral. A shared containerd
 * image store makes loaded images visible across DinD instances. A fudge for the time being until I just strip out docker
 *
 * The coupling gotchas (all addressed in InitContainer):
 *   1. dockerd needs containerd's /var/lib/containerd to mount overlay snapshots
 *   2. runc, needs dockerd's data-root (config.json root.path)
 *   3. runc needs dockerd's exec-root (netns paths)
 *   4. dockerd needs containerd's PID namespace (/proc/<pid>/ns/net) so they have to operate with the same PID
 *
 * 	This is all so very complex.....
 */
func InitContainerd(ctx context.Context) error {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "InitContainerd", "duration_ms", time.Since(start).Milliseconds())
	}()

	baseDir, err := utils.GetBaseDir()
	if err != nil {
		return err
	}

	ShutdownContainerd(context.TODO())

	command := []string{
		"run",
		"--rm",
		"--privileged",
		"--health-cmd", "ctr --address /run/containerd/containerd.sock version",
		"--health-interval", "1s",
		"--health-timeout", "2s",
		"--health-retries", "3",
		// containerd must see each DinD's data-root and exec-root paths as containerd, runc and dockerd are all
		// quite tightly coupled together. SAD!
		"-v", baseDir + "/dind/data:" + DIND_DATA_DIR + ":rshared",
		"-v", baseDir + "/dind/run:" + DIND_RUN_DIR + ":rshared",
		// containerd's own persistent data and runtime state.
		"-v", baseDir + "/containerd/data:/var/lib/containerd",
		"-v", baseDir + "/containerd/state:/run/containerd",
		// Build worktrees must be visible at the SAME absolute path in this
		// container's mount namespace. Nested containers created inside a DinD
		// are actually spawned throught the containerd container and
		// runc resolves bind-mount sources in THIS namespace, not the DinD's.
		// Without this, mounting a worktree file/dir into a nested container
		// fails with "no such file or directory" even though the path exists
		// inside the DinD. Same reason the docker socket lives under DIND_RUN_DIR.
		// I'm dizzy from all this....
		"-v", baseDir + "/builds:" + baseDir + "/builds",
		"-d",
		"--name", CONTAINERD_NAME,
		DIND_IMAGE,
		"containerd",
		"--address=/run/containerd/containerd.sock",
		"--root=/var/lib/containerd",
		"--state=/run/containerd",
	}

	cmd := exec.Command("docker", command...)

	output, err := cmd.CombinedOutput()

	if err != nil {
		return fmt.Errorf("could not init containerd container: %v", string(output))
	}

	if err := WaitForHealthy(ctx, CONTAINERD_NAME); err != nil {
		return fmt.Errorf("containerd container did not become healthy: %w", err)
	}

	return nil
}

func ShutdownContainerd(ctx context.Context) {
	output, err := exec.Command("docker", "rm", "-f", CONTAINERD_NAME).CombinedOutput()
	if err != nil {
		slog.WarnContext(ctx, "Failed to shutdown containerd", slog.String("error", err.Error()), slog.String("output", string(output)))
	}
}

// DockerSocketPath returns the in-container path of a DinD's dockerd unix socket.
// It lives under the rshared run dir so the path also resolves in the standalone
// containerd's mount namespace (runc resolves bind-mount sources there).
func DockerSocketPath(id string) string {
	return fmt.Sprintf("%v/%v/docker.sock", DIND_RUN_DIR, id)
}

/*
TODO: Support users being able to supply the base images
*/
func InitContainer(ctx context.Context, workingDirectory string, commitRef string, envVars []string, id string) error {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "InitContainer", "duration_ms", time.Since(start).Milliseconds())
	}()
	slog.DebugContext(ctx, "Env vars", "env_vars", slog.AnyValue(envVars))

	slog.InfoContext(ctx, fmt.Sprintf("Working directory is this: %s", workingDirectory))
	// fudge, mount the project at the exact same working directory as the root.
	// we're not using DinD here so the filesystem paths must exactly match otherwise things like docker compose won't work with relative paths
	directoryMount := workingDirectory + ":" + workingDirectory

	baseDir, err := utils.GetBaseDir()

	if err != nil {
		return err
	}

	command := []string{"run", "--rm"}
	// add user env vars first, our special ones always take precedence by being added afterwards
	command = append(command, envVars...)

	// TODO: dont use privileged
	command = append(command,
		// TODO: Either we make this secure or move off of docker dind
		"--privileged",
		"--add-host", "host.docker.internal:host-gateway",
		// Share PID namespace with the standalone containerd. dockerd gets a PID
		// back from containerd (which spawns the task) and then bind-mounts
		// /proc/<pid>/ns/net for network setup. Without a shared PID namespace,
		// /proc/<pid> doesn't exist in dockerd's view.
		"--pid", "container:"+CONTAINERD_NAME,
		"--health-cmd", "docker ps",
		"--health-interval", "1s",
		"--health-timeout", "2s",
		"--health-retries", "3",
		"-e",
		// disable TLS
		"DOCKER_TLS_CERTDIR=",
		"-e",
		// The dockerd unix socket must live under the rshared run dir so its path
		// also resolves in the standalone containerd's mount namespace (runc
		// resolves bind-mount sources there, not in this container). The dind
		// entrypoint binds dockerd's unix socket at $DOCKER_HOST. TODO Just use runc this is getting complex....
		fmt.Sprintf("DOCKER_HOST=unix://%v", DockerSocketPath(id)),
		"-e",
		// For job payloads that want to bind-mount the API socket into a sibling
		// container, e.g.: docker run -v $DOCKER_SOCKET:/var/run/docker.sock ...
		// The literal /var/run/docker.sock can't work as a mount source here:
		// runc resolves sources in the shared containerd's mount namespace,
		// where a single fixed path can't point at N concurrent DinD daemons.
		fmt.Sprintf("DOCKER_SOCKET=%v", DockerSocketPath(id)),
		"-e",
		// default to the remote buildkit instance so `docker buildx build` (and the
		// `docker build` buildx-plugin shim) route to the shared remote builder
		// instead of the dind daemon's embedded buildkit.
		"BUILDX_BUILDER=shared",
		"-e",
		// For speed, we are using git clone --shared which doesn't copy git objects into the target directory.
		// buildkit starts complaining about this as it can't inspect the git history to calculate certain image metadata.
		// for now I am disabling the generation of this metadata
		"BUILDX_GIT_INFO=false",
		"-e",
		fmt.Sprintf("COMMIT_SHA=%v", commitRef),
		"-v",
		directoryMount,
		"-v",
		baseDir+"/current"+":"+"/root/.docker/buildx/current:ro",
		"-v",
		baseDir+"/shared"+":"+"/root/.docker/buildx/instances/shared:ro",
		// Shared containerd: dockerd connects to the standalone containerd as its
		// image store, so images loaded in one DinD are visible to others.
		"-v", baseDir+"/containerd/state:/run/containerd",
		"-v", baseDir+"/containerd/data:/var/lib/containerd",
		// Shared data-root and exec-root parents (rshared). Each DinD gets an
		// isolated subdir so concurrent daemons don't corrupt each other, but
		// containerd/runc can still resolve the paths from config.json.
		"-v", baseDir+"/dind/data:"+DIND_DATA_DIR+":rshared",
		"-v", baseDir+"/dind/run:"+DIND_RUN_DIR+":rshared",
		"-d",
		"--name",
		id,
		DIND_IMAGE,
		"--host=tcp://0.0.0.0:2375",
		"--tls=false",
		// Use the shared containerd as the image store.
		"--containerd=/run/containerd/containerd.sock",
		"--feature=containerd-snapshotter=true",
		// Isolated data-root/exec-root under the shared parents. containerd/runc
		// (in the standalone containerd's namespace) can resolve these paths
		// because the parents are bind-mounted with rshared propagation.
		"--data-root="+DIND_DATA_DIR+"/"+id,
		"--exec-root="+DIND_RUN_DIR+"/"+id,
	)

	cmd := exec.Command(
		"docker",
		command...,
	)

	slog.Info("Full command is this", slog.String("cmd", "docker"), slog.Any("args", command))

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmdErr := cmd.Run()
	if cmdErr != nil {
		return fmt.Errorf("Could not init container: %v", cmdErr)
	}
	if err := WaitForHealthy(ctx, id); err != nil {
		return fmt.Errorf("container did not become healthy: %w", err)
	}
	return nil
}

func WaitForHealthy(ctx context.Context, id string) error {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "WaitForHealthy", "id", id, "duration_ms", time.Since(start).Milliseconds())

	}()
	ticker := time.NewTicker(time.Nanosecond)

	defer ticker.Stop()

	check := func() error {
		out, err := exec.CommandContext(ctx, "docker", "inspect",
			"-f", "{{.State.Status}}|{{.State.Health.Status}}",
			id,
		).CombinedOutput()
		if err != nil {
			return fmt.Errorf("could not inspect container %s: %v: %s", id, err, string(out))
		}

		// output is e.g. "running|healthy"
		status := strings.TrimRight(string(out), "\n")
		parts := strings.SplitN(status, "|", 2)
		if len(parts) != 2 {
			return fmt.Errorf("There should be 2 parts to the container output, are all containers configuring a health check? %v ", parts)
		}

		stateStatus := parts[0]
		healthStatus := parts[1]

		slog.DebugContext(ctx, "Waiting for container health", "id", id, "state", stateStatus, "health", healthStatus)

		if healthStatus == "healthy" && stateStatus == "running" {
			return nil
		}

		if stateStatus == "exited" {
			slog.ErrorContext(ctx, "Container not yet ready", "container", id, "state", stateStatus, "health", healthStatus)
			return fmt.Errorf("container %s exited with status %q before becoming healthy", id, stateStatus)
		}

		return fmt.Errorf("Container not ready yet")
	}

	var err error

	for i := 1; i < 100; i++ {

		err = check()

		if err != nil {
			slog.DebugContext(ctx, "Container not yet up", "container", id, "attempt", i, "error", err)
		}

		if err == nil {
			return nil
		}

		select {
		case <-time.After(time.Millisecond * 100):
		case <-ctx.Done():
			return nil
		}
	}

	return fmt.Errorf("Maximum retries exceeded for doing health check on container %v %v", id, err)

}

func StopContainer(ctx context.Context, id string) {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "StopContainer", "duration_ms", time.Since(start).Milliseconds())
	}()
	cmd := exec.Command("docker", "stop", "-t", "0", id)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// TODO: Shall we panic here? Accumulating containers we could not stop might be a bad idea behind the scenes
		slog.ErrorContext(ctx, fmt.Sprintf("Could not stop container: %v %v", err, output))
	}
}

func ExecuteShellCommand(ctx context.Context, workingDirectory string, id string, command string) *exec.Cmd {
	start := time.Now()
	defer func() {
		slog.Info("Timing", "function", "ExecuteShellCommand", "duration_ms", time.Since(start).Milliseconds())
	}()
	return exec.CommandContext(ctx, "docker", "exec", "-w", workingDirectory, id, "/bin/sh", "-c", fmt.Sprintf("%v", command))
}

func TestBinary(ctx context.Context) {
	start := time.Now()
	defer func() { slog.Info("Timing", "function", "TestBinary", "duration_ms", time.Since(start).Milliseconds()) }()
	cmd := exec.CommandContext(ctx, "docker", "-v")
	err := cmd.Run()
	if err != nil {
		exitCode := -9999
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}

		if exitCode != -9999 {
			slog.Error("Failed to test docker binary. Shutting Down.", "error", err.Error(), "exit_code", exitCode)
		} else {
			slog.Error("Failed to test docker binary. Shutting Down.", "error", err.Error())
		}

		os.Exit(1)
	}
}
