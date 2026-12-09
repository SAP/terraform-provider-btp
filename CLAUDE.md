# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is the official Terraform Provider for SAP Business Technology Platform (SAP BTP). It uses the HashiCorp Terraform Plugin Framework to expose SAP BTP resources, data sources, list resources, ephemeral resources, provider functions, and actions.

## Essential Commands

Build and development:
- `make fmt` - Format code with gofmt
- `make fix` - Run go fix to update code to newer Go versions
- `make lint` - Run golangci-lint (must pass before commits)
- `make build` - Compile the provider
- `make install` - Build and install to `$GOBIN` for local Terraform dev override
- `make generate` - Generate documentation from code annotations and templates

**CRITICAL: After every code change, always run in order:**
1. `make lint` - Check for linting issues
2. `make fix` - Apply automatic fixes
3. `make build` - Verify compilation

Testing:
- `make test` - Run unit tests with coverage (tagged tests included)
- `make testacc` - Run acceptance tests (requires `TF_ACC=1`, long-running, needs live BTP credentials)
- `go test -v -run TestResourceSubaccountServiceInstance ./btp/provider/resources/` - Run specific test

Development setup:
- Configure Terraform CLI dev override in `~/.terraformrc` (Mac/Linux) or `%APPDATA%/terraform.rc` (Windows):
  ```hcl
  provider_installation {
    dev_overrides {
      "sap/btp" = "/path/to/go/bin"
    }
    direct {}
  }
  ```
- Do NOT run `terraform init` when using dev overrides
- Verify setup: `cd examples/provider/ && terraform validate`

Pre-commit hooks (via Lefthook):
- `make lefthook` - Install Lefthook and register the pre-commit hooks
- Hooks run automatically on commit: `go fmt`, `golangci-lint --fix`, `terraform fmt`
- Install once after cloning: `make lefthook`

## Architecture

### Code Organization

```
├── main.go                                    # Provider server entrypoint
├── btp/provider/                              # Core provider package
│   ├── provider.go                            # Provider schema and configuration
│   ├── resources/                             # package resources - CRUD resource implementations
│   │   ├── registry.go                        # Registers all resources via All()
│   │   ├── resource_<scope>_<entity>.go       # Resource implementations
│   │   ├── *_test.go                          # Paired tests
│   │   └── fixtures/                          # VCR cassette recordings
│   ├── datasources/                           # package datasources - read-only data sources
│   │   ├── registry.go                        # Registers all data sources via All()
│   │   ├── datasource_<scope>_<entity>.go
│   │   ├── *_test.go
│   │   └── fixtures/
│   ├── listresources/                         # package listresources - Terraform 1.14+ list resources
│   │   ├── registry.go
│   │   ├── list_resource_<scope>_<entity>.go
│   │   ├── *_test.go
│   │   └── fixtures/
│   ├── functions/                             # package functions - pure transformation helpers
│   │   ├── registry.go
│   │   └── function_<name>.go
│   ├── actions/                               # package actions - imperative operations
│   │   ├── registry.go
│   │   ├── action_<name>.go
│   │   ├── *_test.go
│   │   └── fixtures/
│   ├── ephemeral/                             # package ephemeral - ephemeral resources
│   │   ├── registry.go
│   │   ├── ephemeral_<scope>_<entity>.go
│   │   ├── *_test.go
│   │   └── fixtures/
│   ├── model/                                 # package model - type models for schema translation
│   │   └── type_<scope>_<entity>.go
│   ├── helpers/                               # package helpers - shared utilities
│   │   └── helper*.go
│   └── testhelpers/                           # package testhelpers - shared test infrastructure
│       └── testhelpers.go
├── internal/
│   ├── btpcli/                                # SAP BTP API client facade (HTTP abstraction)
│   ├── btpclisession/                         # BTP CLI session management
│   ├── tfutils/                               # Terraform + Go helper utilities
│   ├── validation/                            # Centralized schema validators
│   └── version/                              # Provider version utilities
├── docs/                                      # Generated documentation (DO NOT EDIT MANUALLY)
├── templates/                                 # Doc generation templates
├── examples/                                  # Terraform configuration examples
└── tests/
    ├── integration-test/                      # Integration test scenarios
    └── regression-test/                       # Regression test scenarios
```

### Naming Conventions

Files:
- Resources: `resource_<scope>_<entity>.go` (e.g., `resource_subaccount_service_instance.go`)
- Data sources: `datasource_<scope>_<entity>.go` (e.g., `datasource_globalaccount_entitlements.go`)
- List resources: `list_resource_<scope>_<entity>.go` (e.g., `list_resource_subaccount.go`)
- Ephemeral resources: `ephemeral_<scope>_<entity>.go` (e.g., `ephemeral_subaccount_service_binding_credentials.go`)
- Provider functions: `function_<name>.go` (e.g., `function_extract_cf_api_url.go`)
- Actions: `action_<name>.go` (e.g., `action_restore_subaccount.go`)
- Types (in `model/`): `type_<scope>_<entity>.go` or camelCase for hierarchical types (e.g., `type_directoryHierarchy.go`)
- Tests: Add `_test.go` suffix to match implementation file

Scopes: `globalaccount`, `directory`, `subaccount`

### Key Architectural Patterns

**Sub-package Registration:**
- Each sub-package (`resources`, `datasources`, `listresources`, `functions`, `actions`, `ephemeral`) exposes an `All()` function in its `registry.go`
- `provider.go` calls these `All()` functions to register all components with the Terraform framework

**API Interaction:**
- All BTP API calls go through `internal/btpcli` - avoid raw HTTP in resource/datasource files
- Keep resource files declarative - business logic belongs in btpcli client layer

**Schema Design:**
- Use framework types explicitly: `types.String`, `types.Int64`, etc.
- Validate early with framework validators and `internal/validation`
- Mark sensitive fields with `Sensitive: true`
- Use nested attributes for structured data (avoid JSON strings)
- Type models live in `btp/provider/model/` and are shared across sub-packages

**Resource Implementation:**
- **Resources** (CRUD): Copy an analogous file in `btp/provider/resources/`, implement Create/Read/Update/Delete
- **Data Sources** (read-only): Copy an analogous file in `btp/provider/datasources/`
- **List Resources** (Terraform 1.14+): Copy an analogous file in `btp/provider/listresources/`, implement `list.ListResource` interface
  - Read-only, optimized for listing/filtering entities
  - Must match managed resource TypeName (e.g., `btp_subaccount`)
  - Implement `ListResourceConfigSchema()` and `List()` methods
- **Ephemeral Resources**: Copy an analogous file in `btp/provider/ephemeral/`, implement `ephemeral.EphemeralResource` interface
  - Short-lived credentials or values not stored in state
- **Provider Functions**: Copy an analogous file in `btp/provider/functions/`, implement `function.Function` interface
  - Pure transformation helpers (e.g., parse Cloud Foundry or Kyma environment labels)
  - No side effects; implement `Metadata()`, `Definition()`, and `Run()` methods
- **Actions**: Copy an analogous file in `btp/provider/actions/`, implement `action.Action` interface
  - Imperative operations that don't map to standard CRUD (e.g., restore a subaccount)
  - Implement `Metadata()`, `Schema()`, `Run()`, and `ConfigValidators()` methods
- After adding any new component, register it in the sub-package's `registry.go`
- Include comprehensive schema with validators, plan modifiers, and timeouts
- Add corresponding `_test.go` with happy path + error cases + import test

**Testing:**
- Uses `terraform-plugin-testing` framework
- VCR (go-vcr) recordings in each sub-package's `fixtures/` directory reduce live API dependency
- Shared test infrastructure is in `btp/provider/testhelpers/` (package `testhelpers`)
- Test naming: `TestResource<Name>`, `TestDataSource<Name>`, etc.
- Include import state verification in resource tests

## Documentation Generation

- **NEVER** manually edit files in `docs/` - they are generated
- Modify code comments (especially schema MarkdownDescription fields) and `templates/` instead
- Run `make generate` to regenerate docs
- Generated docs power the Terraform Registry documentation

## Development Workflow

1. Identify the right sub-package (`resources/`, `datasources/`, `listresources/`, `functions/`, `actions/`, `ephemeral/`)
2. Copy a similar existing file in that sub-package as a template
3. Implement schema with proper types, validators, descriptions; type models go in `model/`
4. Register the new component in the sub-package's `registry.go`
5. Add CRUD/List logic delegating to `internal/btpcli`
6. Write tests in `*_test.go` using `testhelpers.SetupVCR` with fixtures in the sub-package's `fixtures/` dir
7. **MANDATORY after every change:**
   - `make lint` - Fix any linting issues
   - `make fix` - Apply automatic fixes
   - `make build` - Verify compilation succeeds
8. Test: `make test`
9. Generate docs: `make generate`
10. Install locally: `make install`
11. Verify with example: `cd examples/provider/ && terraform validate`

## Commit Conventions

Follow [Conventional Commits](https://www.conventionalcommits.org/):
- `feat: add resource for subaccount subscription`
- `fix: handle nil pointer in service instance read`
- `docs: update examples for trust configuration`
- `refactor!: breaking change to schema`
- `feat(btp_subaccount): scoped feature addition`

## Common Pitfalls

1. **Package declarations**: Each Go file belongs to its sub-package (e.g., `package resources`, `package datasources`). Never duplicate the package line and never use `package provider` in sub-package files.

2. **Registry registration**: After adding a new resource/datasource/etc., always add its constructor to the sub-package's `registry.go` `All()` function or it won't be registered with the provider.

3. **Dev overrides**: When using local dev overrides, do NOT run `terraform init` - it's unnecessary and will error.

4. **Test failures**: If acceptance tests fail, ensure:
   - `BTP_USERNAME` and `BTP_PASSWORD` env vars are set
   - VCR fixtures exist in the sub-package's `fixtures/` dir or test is marked for live API calls
   - Timeout is sufficient for long-running operations

5. **Generated docs**: Changes to `docs/*.md` will be overwritten. Update code comments and run `make generate`.

6. **Error handling**: Always return diagnostics via `resp.Diagnostics.Append()` - never panic in provider code.

7. **Schema stability**: Keep attribute names stable across versions. Use deprecation warnings for schema changes.

## Testing Strategy

- Unit tests: Fast, use VCR recordings in each sub-package's `fixtures/` dir
- Acceptance tests: Slower, may require live BTP account
- Integration tests: In `tests/integration-test/` folder, full Terraform scenarios
- Regression tests: In `tests/regression-test/` folder

VCR setup in tests:
```go
rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_service_instance.wo_parameters")
defer testhelpers.StopQuietly(rec)
```

## Security Considerations

- No hardcoded credentials - use environment variables
- Mark sensitive attributes with `Sensitive: true` in schema
- Redact sensitive data in logs and VCR recordings
- Keep dependencies updated for security patches
