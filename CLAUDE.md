# Laravel Go Todo

Laravel for Go (`go.laravel.com`, beta) backend + Inertia/Vue 3/TypeScript/Tailwind frontend, SQLite storage.

- Never guess Laravel Go APIs from Laravel PHP: read the docs shipped with the module, at
  `$(go env GOMODCACHE)/go.laravel.com@<version>/docs/` (version in `go.mod`).
- Tests: `go test ./...` · vet: `go vet ./...` · format: `gofmt -w .`
- Frontend: `npm run build` · `npm run types:check`
- Inertia pages live in `resources/js/pages/` and are rendered with `inertia.Render("Todos/Index", ...)`.
- Naming: handlers are named after their HTTP method (`Get`, `Post`, `Put`, `Patch`, `Delete`), and validated input
  structs use a method suffix: `todoPostDto`, `todoPatchDto` (in the handler package's `dtos.go`).
