# Architecture

This template uses a modular monolith with hexagonal architecture. Each feature lives under `internal/modules/<module>` and owns its domain, application, and adapters.

## Dependency Direction

Dependencies flow inward:

```txt
adapter -> application -> domain
```

The domain package contains entities and repository ports. It does not import Echo, Bun, SQL, HTTP packages, or framework-specific code.

The application package contains use cases and business rules. It depends on domain ports and simple shared helpers, but it does not import Echo or HTTP-specific packages.

Adapters implement delivery and infrastructure concerns. HTTP handlers live in `adapter/http` and may import Echo. PostgreSQL repositories live in `adapter/postgres` and may import Bun and database packages.

## Module Layout

```txt
internal/modules/example/
  domain/
  application/
  adapter/
    http/
    postgres/
```

Use the `example` module as the starting point for new modules. Keep module code feature-first and avoid adding cross-module abstractions until there is a real shared behavior to extract.
