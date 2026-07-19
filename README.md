# Autograph

Continously integrate & deliver with ease. :chart_with_upwards_trend:

Autograph generates deployment pipelines via the use of a visual programming canvas. Pipelines are in the form of directed acyclic graphs ([DAGs](https://en.wikipedia.org/wiki/Directed_acyclic_graph)).

![trigger-build](trigger-build.webp)

Pipelines are constructed by composing a chain of interconnected nodes. :link:

![create-nodes](create-nodes.webp)

Autograph is designed for simplicity and fast feedback loops. It provides a birdseye view of the entire pipeline without needing to navigate through multiple pages.

![graph](graph.jpg)

## Requirements

- SQLite3
- Docker for running containers
- Linux
  - Mac OS and Windows are untested at the moment, but probably work with (Co)lima and WSL2.

## Install

This project is still early on in development and as such we don't have a dedicated release version yet.

If you do want to try it out, the pre-requisites are:

- Have [node](https://nodejs.org/en/download) installed.
  - I am using `v24` to develop this project.
- Have [caddy](https://github.com/caddyserver/caddy) installed.
  - This is for the proxying front-end requests to the backend Go API. This project is using [2.11.4](https://github.com/caddyserver/caddy/releases/tag/v2.11.4).
- Make a desired installation folder to put all of the autograph installation in e.g. ~/.local/share/autograph`
- git clone the project
  - in `src/back-end/src/`: `go build -v -gcflags='-N -l' -o autograph`
  - in `src/front-end/src`: `npm run build`
- In your chosen directory run three separate processes (if you specify a custom directory use `OUTPUT_DIR`):
  - `ENVIRONMENT=production./autograph`
  - `./caddy run --config Caddyfile`
  - `node ./index.js`

Generally I would not recommend running the Autograph Go binary inside of docker as you'll end up with Docker inception i.e Docker in Docker in Docker etc.

## :question: Why is it being made? :question:

The existing CI landscape has a range of problems:

- Reliability (or lack of)
  - My ability to run CI was coupled to GitHub's own [uptime](https://www.theregister.com/software/2026/02/10/github-seems-to-be-struggling-with-three-nines-availability/4881718). GitHub is no longer a suitable platform for deploying software.
- Feedback Loops:
  - Most CI platforms cannot be executed with ease for local development. This leads to a cycle of pushing changes and then hoping a pipeline would pass.
- Clunky UX:
  - Configuration as code practices shouldn't come at the expense of a great UI.

## Guiding Development Principles

- Fast
  - There's still lots to do in this area. See notes further down about Docker.
- Easy to use.
  - Autograph is being designed with as few steps as possible to do something in mind.
- The uptime of Autograph should not be coupled to the uptime of a third party service.

## :pencil: Things to be aware of

Autograph is still early in development. It's usable for personal work (I am dogfooding with this), but do **not** use it yet for production setups. There are a bunch of breaking changes that will happen in the short term and bugs to squash.

Over time these issues will be resolved. Keep in mind the following if you want to use it:

- Autograph has not been tested yet on Windows/Mac.
- At present there is no support for distributing builds across drives or other servers.
- Secrets in logs are **not** obfuscated
- There is no support for any sort of authentication/authorisation flows
  - Currently I'm using [cloudflare access](https://www.cloudflare.com/sase/products/access/) to provide secure access to my own instance.
- Configuration as code is not supported.
  - This will also require an autograph CLI. The eventual plan is to allow production CI to be ran in a headless mode.
- Only browser based notifications are currently supported.
  - Note: if you have the same graph opened N times it will currently cause N desktop notifcations to be returned
- Graph validation is currently only client side.
  - Please don't create graphs directly with the API just yet :see_no_evil:
- AI usage:
  - llms.txt for API interaction is not yet available.
  - Currently I don't support any LLM based tooling within the UI.
- The backend API will change. Do not rely on it staying the same.
- There is no support yet for reusable nodes or project templates i.e sub-graphs.
- We currently only support DAGs:
  - If there is enough interest, we can extend this to support cyclical graphs
- Multiple users cannot edit the same graph at the same time:
  - If you start doing this the last write wins. I'll be iterating on this later.
- Docker
  - Every node uses `docker:29-dind` as its base image. I eventually plan to allow some sort of support to specify a custom base image.
  - Eventually I will stop relying on Docker as a hard dependency and offer a range of options to run builds. This is because Docker has significant container startup overhead: dockerd -> containerd -> runc is expensive!
  - All containers currently run as root. Once I move off of docker as an orchestration layer I'll lock this down to rootless by default.
- Disk cleanup
  - Currently the database does not delete nodes, we just mark them as deleted with a column.
    - The only exception is if you delete an entire graph. That will delete every node associated with it.
  - There is no periodic cleanup of old/unused data just yet. So docker and buildkit image cache needs manually pruned
- A maximum of 50 builds can be queued before requests to trigger a build fail.
  - If the process is restarted, then the queue state is lost.
- For queuing in general I currently only allow one build to run through the pipeline at any given time. This was purely done for simplicity and will be addressed.
- Build logs do not have a display cap on the front-end just yet. This means that if you spit out a ton of logs you'll eventually freeze your browser tab.
- You can't rerun a specific node just yet. A trigger will always start from the beginning of the DAG
- There's no built in backup functionality yet. In the short term I'd recommend doing this sort of thing periodically:
  - `sqlite3 database.db ".backup backup.db"`
- Dates are still fixed to en-GB.

## Contributing

- [CONTRIBUTING.md](CONTRIBUTING.md)
- [AGENTS.md](AGENTS.md)

## Manual Cleanup Of Old Build Data

Since Autograph does not have this option just yet, you can periodically do the following:

- Buildkit should be doing this automatically, but to trigger a manual cleanup use:

```bash
docker exec autograph-buildkit buildctl --addr tcp://localhost:1234 prune
```

To cleanup DinD data use:

```bash
find /path/to/autograph/install/autograph/dind/* -maxdepth 1  -type d -ctime +1 -exec rm -rf {} \;
```

For a root user install this would be:

```bash
find /root/.local/share/autograph/dind/* -maxdepth 1  -type d -ctime +1 -exec rm -rf {} \;
```
