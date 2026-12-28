# Changelog

## Unreleased

- feat(chart): optional NetworkPolicy that only admits the Steadybit agent to the extension port (`networkPolicy.create` or `global.networkPolicy.create`, off by default)

## v1.0.44

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.18 → v1.4.19

## v1.0.43

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.17 → v1.4.18
- github.com/steadybit/discovery-kit/go/discovery_kit_api v1.8.0 → v1.9.0
- golang.org/x/net v0.63.0 → v0.64.0
- k8s.io/api v0.37.2 → v0.37.3
- k8s.io/apimachinery v0.37.2 → v0.37.3
- k8s.io/client-go v0.37.2 → v0.37.3
- k8s.io/streaming v0.37.2 → v0.37.3

## v1.0.42

- fix: error titles of the service status check no longer contain the StackState response body or the last API error of failed polls, the detail shows them
- fix: texts quote values and labels with double quotes instead of single quotes
- fix: the check mode parameter is called "Check mode", like in the other checks
- fix: wording of the service status check description
- fix: sentence case for all user-visible labels, following the [wording guide](https://github.com/steadybit/extension-kit/blob/main/docs/wording.md)

### Dependency updates

- alpine 3.24 → 3.25
- github.com/cenkalti/backoff/v7 v7.0.3 (added)
- github.com/ebitengine/purego v0.11.2 (added)
- github.com/elastic/go-sysinfo v1.15.5 → v1.16.0
- github.com/getkin/kin-openapi v0.153.0 → v0.154.0
- github.com/grpc-ecosystem/grpc-gateway/v2 v2.31.0 → v2.34.0
- github.com/steadybit/action-kit/go/action_kit_sdk v1.4.3 → v1.4.4
- github.com/steadybit/discovery-kit/go/discovery_kit_sdk v1.6.0 → v1.6.1
- github.com/steadybit/extension-kit v1.13.2 → v1.13.4
- go.opentelemetry.io/auto/sdk v1.2.1 → v1.2.2
- go.opentelemetry.io/otel/* v1.47.0 → v1.48.0 (7 modules)
- go.yaml.in/yaml/v3 v3.0.5 → v3.0.6
- golang.org/x/exp v0.0.0-20260908205506-85c1c2202aba → v0.0.0-20261113113407-e3970619a1a4
- golang.org/x/net v0.62.0 → v0.63.0
- golang.org/x/term v0.47.0 → v0.48.0
- google.golang.org/genproto/* v0.0.0-20260928230214-8a89bd6388cc → v0.0.0-20261202194610-22e8acf14972 (2 modules)
- google.golang.org/grpc v1.84.0 → v1.85.0

## v1.0.41

- chore(deps): bump extension-kit to v1.13.1 and discovery-kit SDK to v1.5.1
- chore(deps): update action_kit_sdk to v1.4.3 and discovery_kit_sdk to v1.5.2
- chore(deps): update discovery_kit_sdk to v1.5.3
- chore(deps): update discovery_kit_sdk to v1.6.0
- chore: expect an API error for a 500 in the e2e service check
- chore: fail the service status check on API errors
- chore: log failed StackState API calls at error level
- chore: report tolerated StackState errors and fail when it never answered
- chore: stop passing the unused token to ghcr-cleanup (#175)
- chore: tolerate transient StackState errors in at least once mode
- fix: an authentication error is reported as an error instead of the status UNKNOWN
- fix: targets no longer disappear while the extension runs its first discovery after a restart. Until that discovery has finished, the extension tells the agent that it is not ready yet instead of reporting no targets, and the agent keeps the targets it already had. Needs [agent 2.5.1](https://changelog.steadybit.com/#agent-2.5.1) or later.

## v1.0.40

- chore(deps): bump github.com/KimMachineGun/automemlimit
- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump github.com/steadybit/extension-kit
- chore: remove invalid artifacthub.io/images annotation
- ci: CLA check with a GitHub App token (#168)
- ci: restart test environments without the deployer token (#173)
- ci: stop passing unused secrets to the shared workflow (#170)

## v1.0.39

- chore(deps): bump the steadybit group with 2 updates

## v1.0.38

- chore(deps): bump golang.org/x/net to v0.62.0
- feat: show Fail early with the other check settings
- feat: the StackState Service check shows Fail early with the other check settings

## v1.0.37

- chore(deps): bump action_kit_test to v1.4.13 (#163)
- chore(deps): bump github.com/KimMachineGun/automemlimit
- feat: support StackState with self-signed certificates (#162)

## v1.0.36

- chore(deps): bump golang.org/x/net to v0.61.0

## v1.0.35

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test

## v1.0.34

- Add OpenTelemetry tracing support
- Refuse to start when a required parameter is set but empty
- Update dependencies

## v1.0.33

- chore(deps): bump github.com/KimMachineGun/automemlimit from 0.7.5 to 1.0.0

## v1.0.32

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test

## v1.0.31

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_test
- chore(deps): bump github.com/stretchr/testify from 1.11.1 to 1.12.1
- chore(deps): bump golang from 1.26-alpine to 1.27-alpine

## v1.0.30

- chore(deps): bump steadybit kits and drop Go patch pin (#153)

## v1.0.29

- Add a "Fail early" option to the service status check. When enabled (the default, matching the previous behavior), the "All the time" mode fails as soon as a deviating status is observed. When disabled, the check keeps collecting events for the whole duration and only fails at the end of the step (with a past-tense message, since the status may have recovered by then). Only affects the "All the time" mode.
- chore(deps): bump go to 1.26.5 (#150)
- chore(deps): update dependencies
- feat(service check): add fail early option (#149)
- feat: support filtering targets out of discovery
- fix(e2e): return the error as the last argument in runServiceCheck (ST1008)
- fix: emit the service status metric immediately on Start (#152)
- refactor: register extension index via exthttp.RegisterRevisionedHandler (#151)
- test(service check): cover the fail early option in unit and e2e tests

## v1.0.28

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_sdk
- chore(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- chore(deps): bump github.com/steadybit/extension-kit
- chore: add Claude Code workflows (#144)
- chore: silence SonarQube finding on secrets: inherit in Claude workflows
- fix: escape the service id used in the StackState snapshot query and build the request body with a JSON encoder, preventing STQL/JSON query injection
- fix: guard the service check and discovery against missing components, identifiers, short base URLs and unexpected identifier formats instead of panicking, and avoid a possible nil-dereference when a StackState request fails before a response is received
- fix: prevent STQL injection and reachable panics in service check/discovery (#145)

## v1.0.27

- chore(deps): bump github.com/steadybit/extension-kit

## v1.0.26

- chore(deps): bump golang.org/x/net to v0.55.0 (CVE-2026-39821) (#140)

## v1.0.25

- chore(deps): bump alpine from 3.23 to 3.24

## v1.0.24

- chore: update to go 1.26.4
- feat: add weekly auto patch-release workflow

## v1.0.23

- Support discovery group attribute via `STEADYBIT_EXTENSION_DISCOVERY_GROUP` env var (or `discovery.group` Helm value) — when set, the extension adds `steadybit.group=<value>` to every discovered target
- Update dependencies

## v1.0.22

- Bump Go to 1.26.3
- Update dependencies

## v1.0.21

- Bump Go to 1.25.9
- Support if-none-match for the extension list endpoint
- Update dependencies

## v1.0.20

- feat(chart): split image.name into image.registry + image.name
- Support global.priorityClassName
- Update alpine packages in Docker image to address CVEs
- Update dependencies

## v1.0.19

- Update dependencies

## v1.0.18

- Update dependencies

## v1.0.17

- Update dependencies

## v1.0.16

- Updated dependencies

## v1.0.15

- Update dependencies

## v1.0.14

- Provide service status check mode to verify if the given state was observed at least once or all the time.

## v1.0.13

- Fix missing property in StackState API request issue.
- Update dependencies

## v1.0.12

- Use uid instead of name for user statement in Dockerfile
- Update dependencies

## v1.0.11

- Set new `Technology` property in extension description
- Update dependencies (go 1.23)

## v1.0.10

- Update dependencies (go 1.22)

## v1.0.9

- Update dependencies

## v1.0.8

- Update dependencies

## v1.0.7

- Update dependencies

## v1.0.6

- Update dependencies

## v1.0.5

- Added `pprof` endpoints for debugging purposes
- Update dependencies

## v1.0.4

- Possibility to exclude attributes from discovery

## v1.0.3

- algin the attribute names for kubernetes objects

## v1.0.2

- update dependencies

## v1.0.1

 - migration to new unified steadybit actionIds and targetTypes

## v1.0.0

 - Initial release
