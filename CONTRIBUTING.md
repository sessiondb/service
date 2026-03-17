# Contributing Guidelines

Thank you for your interest in contributing to SessionDB! We greatly value feedback and contributions from our community. This document will guide you through the contribution process.

## How can I contribute?

### Finding Issues to Work On

- Check our existing [open issues](https://github.com/sessiondb/sessiondb/issues)
- Look for **good first issue** labels to start with
- Review recently closed issues to avoid duplicates

### Types of Contributions

- **Report Bugs:** Use our Bug Report template (or open an issue with clear reproduction steps)
- **Request Features:** Submit using a Feature Request template or issue with use case and requirements
- **Improve Documentation:** Create an issue with a documentation label; we use `docs/` for tech docs and `docs/features/` for feature docs
- **Report Performance Issues:** Describe the scenario, environment, and impact
- **Report Security Issues:** Follow our [Security Policy](SECURITY.md)
- **Join Discussions:** Participate in project discussions and issue threads

### Creating Helpful Issues

When creating issues, include:

**For Feature Requests:**

- Clear use case and requirements
- Proposed solution or improvement
- Any open questions or considerations

**For Bug Reports:**

- Step-by-step reproduction steps
- Version information (SessionDB, Go, Node if relevant)
- Relevant environment details (OS, DB type, etc.)
- Any modifications you've made
- Expected vs actual behavior

## Submitting Pull Requests

### Development

- Set up your development environment (see [README](README.md) and backend/frontend setup)
- Work against the latest `main` branch
- Focus on specific changes; avoid unrelated edits
- Ensure all tests pass locally (`go test ./...` for backend; run frontend tests if applicable)
- Follow our [commit convention](#commit-convention)

### Submit PR

- Ensure your branch can be auto-merged (rebase on `main` if needed)
- Address any CI failures
- Respond to review comments promptly

For substantial changes, please split your contribution into multiple PRs when possible:

1. **First PR:** Overall structure (README, configurations, interfaces)
2. **Second PR:** Core implementation (split further if needed)
3. **Final PR:** Documentation updates and end-to-end tests

## Commit Convention

We follow **Conventional Commits**. All commits and PRs should include type specifiers:

- `feat:` new feature
- `fix:` bug fix
- `docs:` documentation only
- `chore:` maintenance (deps, tooling, etc.)
- `refactor:` code change that neither fixes a bug nor adds a feature
- `test:` adding or updating tests

Example: `feat(api): add instance health check endpoint`

## Project-Specific Notes

- **Backend:** Go; tests in `*_test.go`; see `.cursor/rules` and `internal/` layout. Premium code lives under `internal/premium/` with `//go:build pro`.
- **Frontend:** React in `src/`; premium UI under `src/features/Premium/`; use axios (no `request`); maintain JSDoc.
- **Documentation:** Tech docs in `docs/`, feature docs in `docs/features/`. Update API and feature docs when changing behavior.

## How can I get help?

- Open a [Discussion](https://github.com/sessiondb/sessiondb/discussions) or comment on relevant issues
- Tag maintainers in issues when you need guidance

## Where do I go from here?

- Set up your [development environment](README.md#-quick-start) and run the stack (e.g. `docker compose up -d`)
- Run the test suite: `go test ./...`
- Read [Architecture & Security Model](README.md#-architecture--security-model) when contributing to API or access control
