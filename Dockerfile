# syntax=docker/dockerfile:1

# Stage 1: Build the agent binary
FROM golang:1.22-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git

WORKDIR /app

# Download Go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the agent
ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG VERSION=dev

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -ldflags="-w -s -X 'github.com/deeperlabs-tech/flowtest-agent/internal/agent.Version=${VERSION}'" \
    -o /out/flowtest-agent ./cmd/flowtest-agent

# Stage 2: Create the minimal runtime image
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

# Copy the binary from the builder
COPY --from=builder /out/flowtest-agent /app/flowtest-agent

# We will run as nonroot user provided by distroless
USER nonroot:nonroot

# Expose local mock and health ports
EXPOSE 9080 9081

ENTRYPOINT ["/app/flowtest-agent"]
CMD ["start"]
