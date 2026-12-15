# BeanQ UI Routing Architecture and Review Guide

This refactoring moves the centrally registered HTTP routes and manually constructed handlers in `internal/routers` into separate Go packages. Callers still start the admin UI through [`Client.ServeHTTP(ctx)`](../../ui.go). The changes cover UI startup, HTTP handling, administrative use cases, and their storage adapters.

## 1. Where to start your review

| Focus | Suggested reading order | What to verify |
| --- | --- | --- |
| Startup and shutdown | [UI entry point](../../ui.go) → [Dependency wiring](bootstrap/module.go) → [Lifecycle](bootstrap/lifecycle.go) | Startup returns an error if the port is in use. Shutting down the UI leaves the shared Redis client open. |
| API and permissions | [Route registration](adapter/http/router/router.go) → [Authorization middleware](adapter/http/middleware/authorization.go) → [Permission definitions](domain/identity/permission.go) | Paths, HTTP methods, permission IDs, and SSE event names remain compatible. |
| Queries and performance | [Queue module](bootstrap/queue_module.go) → [Queue handler](adapter/http/queue/handler.go) → [Redis gateway](infrastructure/persistence/redis/queue_gateway.go) | Lists group queues by channel. Messages are sorted across partitions. Scans and batch reads have explicit limits. |
| Administrative writes | [Identity module](bootstrap/identity_module.go) → [User handler](adapter/http/identity/user.go) → [User gateway](infrastructure/persistence/mongo/user_gateway.go) | Storage implementations can be replaced independently. Partial updates preserve explicit zero values. |
| Retry consistency | [Event module](bootstrap/event_module.go) → [Retry use case](app/event/retry_cmd.go) → [Atomic updates](../../helper/bmongo/event_access.go) | Only one concurrent request can claim a record for publication. The claim persists if the outcome is uncertain. |

### Key changes

| Previous implementation | Current implementation |
| --- | --- |
| `RouterList` constructed `Handles` centrally and called each group's registration function. | Fx builds a dependency graph from constructor parameters and collects each module's `RouteGroup`. |
| Handlers, database operations, and business rules shared a package. | HTTP adapters handle the protocol, application services coordinate workflows, domain packages define business rules, and gateways isolate storage operations. |
| Files in a single directory relied on unexported package functions. | Go packages group code by feature and responsibility. Explicit interfaces and constructors connect packages. |
| The UI startup function managed the reporter and listener manually. | Fx lifecycle hooks manage startup and shutdown. The entry point retains ownership of external resources. |

## 2. Technical architecture

The UI uses **COLA-style domain-driven design (DDD)** and **dependency injection with Uber Fx**. DDD defines the boundaries between business rules and data access. Fx selects implementations and connects objects at startup. All layers run in one Go process.

| Technology | Use in BeanQ |
| --- | --- |
| Go 1.26, `net/http`, `embed.FS` | Register method-specific routes with `ServeMux` and embed static UI assets. |
| [Uber Fx](https://pkg.go.dev/go.uber.org/fx) v1.24.0 | Inject constructor dependencies, bind interfaces, group routes, and register lifecycle hooks. |
| `go-playground/validator/v10`, `golang-jwt/jwt/v5` | Validate requests, issue tokens, and verify them. The application checks account status and permissions separately. |
| Server-Sent Events (SSE) | Stream queue, event, dashboard, and Redis monitoring data. |
| `go-redis/v9`, MongoDB Go Driver v2 | Query Redis, publish messages, and persist history, identity data, workflows, and retry state. |

See [go.mod](../../go.mod) for the exact dependency versions. Solid lines show runtime calls. Dashed lines show startup wiring or interface implementation.

```mermaid
flowchart LR
    UI["Browser"] --> HTTP["HTTP routing and middleware"]
    HTTP --> H["Feature handler"]
    H -->|Query or command| A["Application service"]
    A --> D["Domain rules"]
    A --> G["Gateway interface"]
    H -->|Simple CRUD| G
    I["Storage adapter"] -. implements .-> G
    I --> DB[("Redis / MongoDB")]
    A -->|Publish retry| P["Publisher"]
    P --> DB
    FX["bootstrap / Fx"] -. wires .-> H
    FX -. wires .-> A
    FX -. binds .-> I
```

### How responsibilities are divided

- **Contracts** define the operations and data structures available to callers. The `client` directory holds UI application contracts. The repository's root package defines `beanq.Client` at a separate layer.
- **Application services** coordinate the steps of a use case. For example, an event retry reads the record, validates it, claims it, publishes the message, and confirms publication in that order. Queries and commands are organized separately and can share a data store.
- **Domain rules** determine which messages qualify for retry and which permission IDs are valid. Go unit tests can verify these rules directly.
- **Gateways** describe the storage capabilities a use case needs. Handlers depend directly on small interfaces for simple user, role, and tenant CRUD operations. Application services handle operations across stores, state transitions, and multi-step validation. The domain package or the package consuming an interface can define it.
- **Infrastructure** handles Redis key formats, BSON conversion, driver errors, and publishing details. The existing `BMongo` type implements some interfaces directly. Dedicated adapters handle the remaining conversions. Shared HTTP utilities reuse existing pagination, ObjectID validation, and storage error mapping logic.

## 3. Directory guide

### Bootstrap and contracts

| Directory | Responsibilities |
| --- | --- |
| [bootstrap/](bootstrap/) | Composition root, feature modules, lifecycle hooks, and integration and compatibility tests that need the complete routing graph |
| [client/](client/) | Interfaces, query parameters, commands, and data transfer objects (DTOs) exposed by the UI application |
| [client/queue/](client/queue/) | Queue service interface, detail queries, lists, and message types. Some types reuse domain definitions. |
| [client/event/](client/event/) | Event and dead-letter queries, edit commands, paginated results, and service interfaces |
| [client/identity/](client/identity/) | Interfaces for sign-in, Google account verification, and retrieving login settings |

### HTTP adapters

Within [adapter/](adapter/), the [http/](adapter/http/) directory contains shared protocol handling and feature-specific handlers. Each feature's `routes.go` declares paths, HTTP methods, permissions, and middleware.

| Directory | Responsibilities |
| --- | --- |
| [router/](adapter/http/router/) | Wrap `ServeMux`, record access policies, define `RouteGroup`, register static assets, and return session information. |
| [middleware/](adapter/http/middleware/) | Set security headers, recover from panics, authenticate and authorize requests, log operations, check storage availability, and recheck SSE permissions. |
| [request/](adapter/http/request/) | Decode JSON, limit body size, validate DTOs, parse pagination, and check that path and body IDs agree. |
| [response/](adapter/http/response/) | Format success and error responses, preserve legacy pagination structures, and escape HTML error pages. |
| [sse/](adapter/http/sse/) | Manage polling intervals, initial delays, write timeouts, flushing, cancellation, and error events. |
| [queue/](adapter/http/queue/) | List queues and schedules and stream queue details. |
| [event/](adapter/http/event/) | Handle queries, edits, deletions, and retries for events and dead letters. |
| [identity/](adapter/http/identity/) | Handle sign-in, sign-out, Google callbacks, public login settings, password checks, and user, role, and tenant management. |
| [workflow/](adapter/http/workflow/) | List and delete workflows, paginate results, and independently check whether workflow storage is configured. |
| [dashboard/](adapter/http/dashboard/) | Serve statistics, metrics, nodes, pods, and trend data. |
| [monitoring/](adapter/http/monitoring/) | Handle Redis message logs, operation logs, and workflow logs. |
| [administration/](adapter/http/administration/) | Register routes for Redis information, monitoring, key management, clients, MongoDB status, configuration, and notification tests. |

Fx module names and directory names differ in two places. The `administration` Fx module registers user, role, and tenant routes through `identity.AdministrationRoutes`. The `infrastructure` Fx module registers database administration routes through `administration.InfrastructureRoutes`.

### Application and domain

[app/](app/) organizes use cases. [domain/](domain/) defines business objects, rules, and gateways. Matching feature names make it easy to trace each use case to its rules.

| Application directory | Domain directory | Division of responsibilities |
| --- | --- | --- |
| [app/queue/](app/queue/) | [domain/queue/](domain/queue/) | The application parses queue routes and limits the number of messages returned. The domain defines queues, messages, and interfaces for querying partitions. |
| [app/event/](app/event/) | [domain/event/](domain/event/) | The application distinguishes regular events from dead letters and coordinates queries, edits, deletions, and retries. The domain defines filters, retry rules, errors, and storage interfaces. |
| [app/identity/](app/identity/) | [domain/identity/](domain/identity/) | The application checks account status and access permissions. The domain defines permission IDs, user and role update fields, tenant settings, and the corresponding gateways. |
| [app/workflow/](app/workflow/) | [domain/workflow/](domain/workflow/) | The application converts the record count to the total page count expected by the legacy API. The domain defines query parameters and the storage interface. |

### Infrastructure

[infrastructure/](infrastructure/) manages external dependencies. [persistence/](infrastructure/persistence/) groups adapters by storage technology. The other directories group code by function.

| Directory | Responsibilities |
| --- | --- |
| [persistence/redis/](infrastructure/persistence/redis/) | The `redisstore` Go package handles queue key parsing, prefix isolation, SCAN, pipelining, log reads, schedule queries, runtime metrics, and node operations. |
| [persistence/mongo/](infrastructure/persistence/mongo/) | The `mongostore` Go package provides storage adapters for users, roles, tenants, login, account permissions, workflows, events, and monitoring. |
| [publisher/](infrastructure/publisher/) | Selects the existing normal or delayed queue publisher by message type and makes it available to the retry use case. |
| [cache/](infrastructure/cache/) | Coalesces identical sampling requests within an instance, reuses successful snapshots, and lets each caller cancel its wait independently. |
| [auth/](infrastructure/auth/) | Issues and verifies JWTs. HTTP middleware parses cookies and request headers. |

## 4. How Fx wires and starts the UI

### From the entry point to the routing table

1. [ui.go](../../ui.go) checks the client, Redis driver, and port. It packages static assets, the history store, workflow collection, Redis prefix, and UI settings into [`bootstrap.Dependencies`](bootstrap/config.go).
2. [`bootstrap.Module`](bootstrap/app.go) supplies existing objects with `fx.Supply`. [module.go](bootstrap/module.go) registers constructors with `fx.Provide`. Fx resolves dependencies by type, constructs objects on demand, and reuses them within the same application.
3. Feature modules group constructors with `fx.Module`. The combination of `fx.Annotate` and `fx.As` binds a concrete implementation to an interface. Constructors that already return the target interface can be registered directly.
4. `module()` tags the route constructor's result with `group:"routes"`. The [`groups`](bootstrap/app.go) struct embeds `fx.In` and collects the results into `[]routing.RouteGroup`. Each [RouteGroup](adapter/http/router/registry.go) is a function that takes a router.
5. `assemble` sets the authorization store and UI configuration before registering static assets and feature routes. Fx does not guarantee ordering within a group. The router applies shared middleware centrally, so modules must work regardless of which group runs first.
6. `fx.Invoke` registers lifecycle hooks for the reporter and HTTP server. The server constructor requires a router, which prompts Fx to build the routing graph. Fx only runs a registered provider when a consumer needs its result.

The following excerpt from [queue_module.go](bootstrap/queue_module.go) shows the wiring with line breaks added for readability.

```go
module("queues", queuehttp.QueuesRoutes,
    fx.Annotate(redisstore.NewQueues, fx.As(new(queue.Gateway))),
    queueapp.New,
    queuehttp.NewQueue,
)
```

The domain package defines `queue.Gateway`. [queueapp.New](app/queue/service.go) accepts that interface and returns [client/queue.Service](client/queue/api.go). [queuehttp.NewQueue](adapter/http/queue/handler.go) accepts the service interface. Finally, [QueuesRoutes](adapter/http/queue/routes.go) binds the handler to URLs. Unit tests can pass test doubles directly without starting Fx.

### Resource ownership and failure handling

| Resource | Owner | What to verify |
| --- | --- | --- |
| Broker and shared Redis client | The enclosing `beanq.Client` | The UI borrows existing instances. Stopping it should leave producers and consumers running. |
| History store (`History`) | The UI entry point supplies it, and each module adapts it. | When unavailable, the relevant providers return nil interfaces. Authorization checks and administrative operations reject requests according to their own rules. |
| Workflow collection (`Workflow`) | The UI entry point opens a dedicated connection and immediately registers `defer disconnect()`. | The connection is independent of the history store. Cleanup runs even if dependency graph construction fails. |
| Queue reporter | [registerUIReporter](../../ui.go) | Starts only if the broker supports reporting. It runs immediately and then every 10 seconds. Shutdown cancels the task and waits for it to exit. |
| HTTP listener | [bootstrap.Run](bootstrap/lifecycle.go) | `OnStart` binds the port synchronously and returns any bind error directly. The server runs in the background. Shutdown first attempts a graceful stop and forces the server to close on timeout. |

The entry point calls `app.Start` and `app.Stop` so callers can cancel the service through its context. Shutdown begins when the process receives an interrupt, the context is canceled, or the HTTP server exits. With the current hook registration order, HTTP shuts down first, followed by the reporter. The entry point returns both serving and shutdown errors through `errors.Join`.

## 5. Three key request flows

### 5.1 Queue queries and SSE

After authorization, `GET /api/v1/queues` calls [Queue.List](adapter/http/queue/handler.go). Queue and schedule lists use separate snapshot keys, each with a two-second lifetime. The Redis adapter recognizes both legacy and partitioned keys, combines partition data, and groups the results by channel.

`GET /api/v1/queues/{id}/stream` uses the event name `queue_detail` and polls every 10 seconds. The [detail query](app/queue/detail_query.go) splits the channel and topic at the first colon. The [Redis implementation](infrastructure/persistence/redis/queue_gateway.go) reads messages from each partition, adds the partition field, sorts by stream ID, and returns at most 50 messages.

By default, [ScanKeys](infrastructure/persistence/redis/scan.go) collects up to 10,000 distinct keys, makes at most 2,000 SCAN calls, and times out after five seconds. Each batch read contains at most 128 operations. Exceeding the scan budget returns an error so callers can distinguish incomplete statistics from complete results. The key browser uses its own cursor-based pagination and has different completion criteria from a full scan.

### 5.2 User edits and independent gateways

`PATCH /api/v1/users/{id}` → [Identity routes](adapter/http/identity/routes.go) → [User.Edit](adapter/http/identity/user.go) → [UserGateway](domain/identity/user.go) → [MongoDB implementation](infrastructure/persistence/mongo/user_gateway.go)

- User edits use pointer fields to distinguish omitted values from an explicit `0` or empty string. The storage layer escapes regular expression metacharacters in user searches.
- Fx injects the [role gateway](infrastructure/persistence/mongo/role_gateway.go) and [tenant gateway](infrastructure/persistence/mongo/tenant_gateway.go) independently. Tenant IDs can be plain strings. The path identifies the tenant to update.
- The [login gateway](infrastructure/persistence/mongo/login_gateway.go) reads accounts and configuration. The [account adapter](infrastructure/persistence/mongo/accounts.go) supplies account status and role permissions for request authorization. Each request still requires a permission check after sign-in.

### 5.3 Event and dead-letter retries

Both `POST /api/v1/events/{id}/retry` and `POST /api/v1/dead-letters/{id}/retry` call [Retry.Execute](app/event/retry_cmd.go). The [HTTP handler](adapter/http/event/retry.go) accepts legacy request bodies. It builds the message to publish from the stored record selected by the path ID and the corresponding log type.

```mermaid
sequenceDiagram
    participant H as HTTP Handler
    participant A as Retry.Execute
    participant M as MongoDB
    participant R as Redis
    H->>A: Record ID and log type
    A->>M: Read and check the failed record
    A->>M: Atomically claim the record for publication
    alt Already claimed or status changed
        A-->>H: Return a conflict
    else Claim acquired
        M-->>A: Return the claimed record
        A->>A: Revalidate the record and build the message
        alt Validation fails before publication
            A->>M: Release the claim using its token
        else Validation succeeds
            A->>R: Publish a normal or delayed message
            alt Publication outcome uncertain
                A-->>H: Retain the claim and return a conflict
            else Publication succeeds
                A->>M: Mark as published, then remove the dead letter if applicable
            end
        end
    end
```

The [domain rules](domain/event/retry_policy.go) allow retries only for failed normal or delayed messages and copy only the fields on the allowlist. For regular events, the application also checks for a prior success record. The [atomic MongoDB update](../../helper/bmongo/event_access.go) requires the record to still have failed status and no `uiRetry` field. Both confirmation and release verify the token for the current claim.

**No transaction spans MongoDB and Redis.** A publish operation can time out after Redis has accepted the message. The API returns HTTP 409 if the publication outcome is uncertain, confirmation fails, or dead-letter cleanup fails. Claims never expire automatically. A timeout alone does not justify republishing. Regular events retain the publication marker. The application deletes a dead letter only after persisting that marker. This flow applies only to the two endpoints above. Redis log retries follow a separate path.

## 6. Compatibility and security checks

The current implementation registers 61 routes, including 57 application routes and four static asset routes. The counts below include static assets.

| Registration method | Count | Access requirements |
| --- | ---: | --- |
| `Public` | 10 | Explicitly permits anonymous access, including health checks, sign-in, and selected static assets. |
| `Account` | 3 | Requires authentication. Regular accounts must be active. No specific role permission is required. |
| `Protected` | 42 | Requires authentication and the declared permission. Configuration identifies the root account. |
| `Stream` | 6 | Checks authorization on connection, monitors token expiration, and periodically rechecks permissions. |

- **Route authorization.** The [router](adapter/http/router/router.go) rejects unclassified routes and unknown permissions. Even root must pass the policy check. Preserve the numbering of persisted permission IDs. SSE rechecks permissions every 30 seconds by default and stops sending application data when access is revoked.
- **Unavailable storage.** Without a history store, root can still use permitted features that do not require a database. Operations that require an unavailable database should return HTTP 503. The workflow collection is configured separately. Enabling workflows does not guarantee that the account and permission store is available.
- **Requests and responses.** The [JSON decoder](adapter/http/request/json.go) limits request bodies to 1 MiB and rejects unknown fields and multiple JSON values by default. Some legacy configuration endpoints explicitly allow unknown fields. Pagination defaults to page 1 with 20 items per page and a maximum of 100. Preserve `data`, `rows`, `cursor`, and the endpoint-specific meaning of `total`. In particular, workflows use the total page count.
- **Redis administration scope.** [Prefix rules](infrastructure/persistence/redis/namespace.go) constrain key browsing and deletion. A nonempty prefix is treated literally, with a colon marking the namespace boundary. An empty prefix retains database-wide administration access. Verify the configured value during deployment.
- **Sensitive information.** Public login settings expose only [allowlisted fields](adapter/http/identity/public_login_config.go). When adding error mappings, inspect response bodies to ensure they do not expose driver errors, credentials, or internal retry markers.

## 7. Adding endpoints and testing for regressions

For a new queue query, use the following implementation and review order.

1. Define the query and response contract in [client/queue](client/queue/). Add the required read operations to [domain/queue](domain/queue/).
2. Set query limits in [app/queue](app/queue/) and implement reads in the [Redis adapter](infrastructure/persistence/redis/). Start with test doubles to verify parameters and result limits.
3. Parse the request, choose the response format, and declare the route and permissions in the [HTTP adapter](adapter/http/queue/). Update [queue_module.go](bootstrap/queue_module.go) when adding constructors.
4. Verify access policies in the [authorization tests](bootstrap/authorization_test.go). Cover successful requests, unauthorized access, unavailable storage, and cancellation. Update the counts above when routes change.

### Choosing tests by risk

| What to check | Where to start |
| --- | --- |
| Fx dependency graph and optional stores | [bootstrap_test.go](bootstrap/bootstrap_test.go) checks the graph with `fx.ValidateApp`, then uses `fxtest` to start the application, request `/ping`, and stop it. It covers all four combinations of history store and workflow collection availability. |
| HTTP lifecycle | [ui_test.go](../../ui_test.go) covers listener failures, cancellation, and shutdown after a successful start. |
| Permissions and long-lived connections | [authorization_test.go](bootstrap/authorization_test.go), [sse_authorization_test.go](bootstrap/sse_authorization_test.go), [sse_test.go](bootstrap/sse_test.go) |
| Independent identity stores | [Gateway tests with test doubles](adapter/http/identity/gateway_test.go), [MongoDB field conversion tests](infrastructure/persistence/mongo/identity_test.go) |
| Retries and request limits | [request_safety_test.go](bootstrap/request_safety_test.go), [retry_test.go](domain/event/retry_test.go), [body_limit_test.go](bootstrap/body_limit_test.go) |
| Queries and legacy responses | [redis_inspection_test.go](bootstrap/redis_inspection_test.go), [handler_contract_test.go](bootstrap/handler_contract_test.go), [Workflow storage tests](infrastructure/persistence/mongo/workflow_gateway_test.go) |

Run these commands from the repository root. The routing directory contains only documentation at its top level, so use `/...` to include its subpackages.

```bash
# Quickly check the dependency graph, route policies, and retries
go test ./internal/routers/bootstrap -run 'TestModuleLifecycle|TestProductionRoutesHaveExplicitPolicies|TestRetry'

# Test the routing subpackages and the full repository, then run static checks
go test ./internal/routers/...
go test ./...
go vet ./...

# Race detection requires a Go environment with cgo support and a C compiler
go test -race . ./internal/routers/...
```

Dependency graph validation cannot verify live database connections, Redis topology, or browser behavior. For changes to deployment settings, SSE, or retries, use an isolated test environment to check sign-in, permission revocation, queue detail refreshes, repeated retries, and shutdown. Never use production messages to test retries.
