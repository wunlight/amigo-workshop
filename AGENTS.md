## Patterns

- **Module per domain** - Single `module.go` orchestrates all entities, implements `httpserver.RouteRegistrar`
- **Entity = self-contained** - Each has `model.go`, `errors.go`, `repository.go`, `service.go`, `handler.go`
- **Handlers implement `ServeHTTP`** - Allows middleware wrapping via `mux.Handle(path, middleware(handler))`
- **Auth middleware** - In `platform/httpserver/middleware.go`, validates cookie, injects `user_id` into context
- **No generic layer dirs** - No `domain/`, `application/`, `infrastructure/`, `interfaces/`
- **Interfaces only for repositories/services** - Concrete impls unexported, returned via constructors
- **Payload types reused** - Handlers decode directly into service payload types (no separate DTOs)
- **Error handling** - Domain errors as sentinel values, mapped to HTTP status in handler `handleError`

## Applied Learnings

- **No comments** in generated code
- **Wire in module.go** - App only calls `domain.NewModule(db, logger, tokenSvc)`
- **Shared json package** - All decode/response via `shared/json`
- **Token service in iam/token** - Single source for JWT, used by auth middleware and login handler
- **RouteRegistrar interface** - In `platform/httpserver`, all modules/handlers implement `RegisterRoutes(*http.ServeMux)`
