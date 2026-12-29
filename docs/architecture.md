# Architecture

SandboxRunner API is a Go HTTP API with a clean architecture split into
domain, application and infrastructure layers.

## Components

```mermaid
flowchart LR
    Client[HTTP Client] --> Router[Gin router and middleware]
    Router --> Handler[HTTP handlers]
    Handler --> UseCase[Application use cases]
    UseCase --> RunnerPort[Runner port]
    RunnerPort --> Local[LocalRunner]
    RunnerPort --> Docker[DockerRunner]
    UseCase --> RepoPort[Execution repository port]
    RepoPort --> MySQL[(MySQL)]
    UseCase --> Metrics[Metrics port]
```

The HTTP layer validates requests and applies API key auth, rate limiting,
concurrency limits and request IDs. The application layer coordinates the
execution use case. The infrastructure layer provides the local and Docker
runners, MySQL persistence, configuration, logging and metrics.

## Execution flow

```mermaid
sequenceDiagram
    autonumber
    participant Client
    participant API as HTTP API
    participant UseCase as ExecuteSnippet
    participant Runner
    participant DB as MySQL

    Client->>API: POST /api/v1/executions
    API->>API: Validate API key, rate limit and request
    API->>UseCase: Execute request
    UseCase->>UseCase: Validate language and limits
    UseCase->>Runner: Run snippet with timeout and memory limit
    Runner-->>UseCase: Result with status, output and usage
    UseCase->>DB: Save execution metadata
    UseCase-->>API: Result
    API-->>Client: JSON response
```

Execution metadata is saved when the runner returns a result. A persistence
error is logged and counted in metrics without hiding the execution response.

## Execution states

```mermaid
stateDiagram-v2
    [*] --> completed: exit code 0
    [*] --> failed: non-zero exit code
    [*] --> timeout: time limit reached
    completed --> [*]
    failed --> [*]
    timeout --> [*]
```

The persisted execution status is one of `completed`, `failed` or `timeout`.
Runner errors return an error response and are not stored as an execution.
