# FlowTest Local Agent

The FlowTest Local Agent bridges FlowTest Cloud with applications running on
`localhost` or private networks. It is installed on a developer workstation,
private server, or Docker host, and initiates an **outbound-only** connection
to the FlowTest Cloud Go Ingestion Gateway — the cloud never requires inbound
access to your machine.

This repository is being built incrementally, milestone by milestone, per
`FLOWTEST-AGENT TARGET ARCHITECTURE.md`.

## Status

**Milestone 1 — Project Foundation** implemented:

- CLI skeleton (`version`, `start`, `status`, `doctor`) via Cobra.
- Configuration loading/validation via Viper (`~/.flowtest/agent.yaml`).
- Structured logging via Zap.
- Local health server (`GET /health`, `GET /ready`, `GET /metrics`).
- Graceful shutdown on SIGINT/SIGTERM.
- Dockerfile, Makefile, golangci-lint config.

Cloud enrollment, gRPC connectivity, mock runtime, test execution, and all
later milestones are not yet implemented — see
`FLOWTEST-AGENT TARGET ARCHITECTURE.md` for the full roadmap.

## Getting started

```bash
make build
./bin/flowtest-agent version
./bin/flowtest-agent doctor
./bin/flowtest-agent start
```

In another terminal:

```bash
curl http://127.0.0.1:9081/health
curl http://127.0.0.1:9081/ready
curl http://127.0.0.1:9081/metrics
./bin/flowtest-agent status
```

## Docker Installation

To run the agent in Docker using the pre-built distroless image:

	```bash
	docker run -d \
	  --name flowtest-agent \
	  --network host \
	  -v flowtest-agent-data:/var/lib/flowtest \
	  -e FLOWTEST_ENROLLMENT_TOKEN=ft_enroll_xxxxx \
	  ghcr.io/flowtest/agent:latest
	```

The agent runs as a non-root user and does not require privileged mode or eBPF permissions.

## Configuration

Default location: `~/.flowtest/agent.yaml`. See `config/agent.example.yaml`
for all documented fields and their defaults. Override the path with
`--config`.

## Development

```bash
make test        # unit tests
make test-race    # unit tests with the race detector
make lint         # golangci-lint
make fmt          # gofmt
```
