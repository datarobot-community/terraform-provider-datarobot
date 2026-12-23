## [Unreleased]

## [0.15.0] - 2026-12-23

### Added

- `datarobot_app_oauth` has an optional `scopes` set. It replaces the default OAuth scopes of the provider type, and removing it resets the provider to those defaults. Scopes are updated in place, and adding one requires users to authorize again. Some DataRobot environments don't support editing the scopes of an existing OAuth provider yet, and older DataRobot versions don't support custom scopes at all; the apply then fails with an error that says so. Existing configurations without `scopes` are unaffected, even if scopes were set outside Terraform. Import does read custom scopes, so copy them into the configuration, or the next apply resets them.

## [0.14.4] - 2026-12-17

### Added

- A runtime parameter `value` that looks like a DataRobot API key or an authorization header (for example `Bearer <token>`) now gives a plan warning. The check applies to `runtime_parameter_values` on `datarobot_custom_model`, `datarobot_deployment`, `datarobot_custom_job`, `datarobot_custom_metric_job`, `datarobot_application_source` and `datarobot_application_source_from_template`, and to `parameter_overrides` on `datarobot_custom_metric_from_job`. A runtime parameter value is stored in plain text and anyone who can view the object can read it. Store the secret in a `datarobot_api_token_credential` and pass its ID in a runtime parameter of type `credential`. The warning does not block the apply, but DataRobot can be configured to reject such values.

### Changed

- Built with Go 1.27.5 and `golang.org/x/net` v0.64.0, fixing `govulncheck` advisories in `net/http` and `encoding/json`: GO-2026-7052 (CPU use when a reverse proxy forwards many trailers), GO-2026-7051 (CPU use in IDNA processing), GO-2026-7049 (an HTTP/2 connection through an HTTPS proxy pooled under the target authority) and GO-2026-7038 (memory use from unused JSON decode errors).

### Fixed

- `datarobot_memory_space` create no longer fails on servers that do not serve `/entitlements/evaluate/`, such as the Agent Runtime Grid. The feature flag check is skipped there, and the API enforces the flags.

## [0.14.3] - 2026-11-16

### Fixed

- `datarobot_custom_model` regenerates `moderation_config.yaml` after a `folder_path` or `files` update when guards are configured. Previously, file sync deleted the generated configuration and unchanged guard inputs skipped regeneration, leaving guard records visible while runtime moderation was disabled.

## [0.14.2] - 2026-11-12

### Changed

- Built with Go 1.27.4, fixing `govulncheck` advisory GO-2026-6859 in Go 1.27.3's `net/http`: a race between `MaxBytesReader` and header handling could crash an HTTP/1 server.

### Fixed

- `datarobot_custom_application` and `datarobot_custom_application_from_environment` no longer leave an application on the platform when a create fails while setting the name or other details, for example when the name is already in use. The create made the application first and set its details afterwards, and a failure in that second step returned with no state, so every retry added one more application under a name the platform chose. The application is now deleted when that step fails. If the delete fails too, a warning names the application to delete manually.

## [0.14.1] - 2026-11-09

### Fixed

- `datarobot_artifact` no longer fails every apply with `410 Gone ... was previously deleted` (or, for an unchanged directory, with an error updating the artifact's code reference) when the catalog `source.dir` last synced to has since been deleted, for example a resource re-created after its catalog was cleaned up. The sync now starts over as for a directory with no sync state, which used to require removing `.datarobot/workload/` by hand: into the catalog Terraform state points at when that one still exists, otherwise into a new catalog with every file uploaded. Only a catalog the platform reports as deleted is dropped. A catalog this user cannot read still fails the apply as before, and destroying the resource does not delete its catalog, so a re-created resource keeps syncing into a catalog that still exists. An artifact whose own code reference names the deleted catalog cannot be updated, because every update sends that reference and the platform refuses it; replace the resource (`terraform apply -replace=<address>`, or `pulumi up --replace <urn>`), and the new artifact starts a new catalog.
- `golang.org/x/net` bumped from v0.60.0 to v0.62.0, resolving `govulncheck` advisories GO-2026-6866 and GO-2026-6860 in its `html` package. The provider does not use that package, so its behavior is unchanged; the bump clears module-level CVE scanners. `golang.org/x/crypto` moved from v0.57.0 to v0.58.0 along with it.

## [0.14.0] - 2026-10-28

### Added

- `datarobot_registered_model_from_external`: a Registered Model for a model that runs outside of DataRobot, created through `POST /modelPackages/fromJSON/` from `target`, `model_description`, `datasets`, `timeseries`, `text_generation` and `geospatial_monitoring`, with optional `model_id`, `tags` and `use_case_ids`. How a change is applied depends on what changes:
  - `name`, `description`, `version_name` and `model_description.description` are updated in place on the Registered Model or its latest version. Removing `model_description.description` creates a new version, because the API cannot clear it in place.
  - `target.type`, `target.name`, `target.class_names`, adding or removing `timeseries`, setting or removing `timeseries.series_column_name`, and changing `timeseries.datetime_column_name`, `datetime_column_format`, `forecast_distances_time_unit` or `forecast_distances` replace the Registered Model, because DataRobot rejects a new version that differs from the previous one in these.
  - Any other change creates a new version of the Registered Model.
  - Checked at plan time, as DataRobot checks them on create: `target.name` is required unless `target.type` is `AgenticWorkflow` or `MCP`, and is required for every target type when `datasets` has training or holdout data, by catalog or version ID; an `AgenticWorkflow` target refuses dataset IDs, `timeseries` and `geospatial_monitoring`.
  - Import reads the model package fields from the latest version, so the first plan after an import does not replace the Registered Model. Values DataRobot uses by default when they are left out are imported as unset, and `use_case_ids` is not imported.
- `datarobot_workload` has a computed `placements` attribute: the Enclaves the Workload runs on, with `enclave_id`, `enclave` and `region`, as the platform reports them. With `enclave_selection_policy = "availability"`, it names the Enclave the scheduler chose. It is empty for a Workload outside any Enclave and is known only after apply when `artifact_id` or `runtime` changes, since the rollout that follows can move the Workload.
- `datarobot_custom_metric` accepts `geospatial_segment_attribute`, the name of the column that contains geospatial values, serialized as `geospatialSegmentAttribute` on `POST /deployments/{deploymentId}/customMetrics/`. It must be a segment attribute of the Deployment, segment analysis must be enabled on the Deployment, and the corresponding feature must be of geospatial type. The API accepts it on create only, so changing it replaces the Custom Metric.
- The attribute is required when `is_geospatial` is `true` and rejected when it is `false`, checked at plan time. The API does not enforce this on create: a geospatial Custom Metric with no attribute is accepted, but it has no column to read geospatial values from and, because the attribute cannot be changed in place, can only be fixed by replacing it. A configuration that already sets `is_geospatial = true` without the attribute now fails to plan until the attribute is set.

### Changed

- Built with Go 1.27.3, fixing a `govulncheck` advisory in Go 1.27.2's `crypto/x509`: certificate verification now refuses intermediate certificates that are known to be compromised, also on systems whose trust store has not been updated.

### Fixed

- `datarobot_registered_model` and `datarobot_registered_model_from_leaderboard` clear the Registered Model's description when `description` is removed or set to `""`. Formerly, the update left the description out of the request, so DataRobot kept the old value, the next refresh read it back, and every plan showed the same update again. The same applied when the description was set outside Terraform on a Registered Model whose configuration has none.
- `datarobot_registered_model_from_leaderboard` no longer crashes the provider on an update that neither creates a new version nor sets `version_name`, such as changing `name` or `description` with `version_name` left out of the configuration. The update now keeps the latest version's name.
- `datarobot_artifact` refuses an `image_uri` on a container built from `source` before anything is created. Such a configuration failed apply with `Provider produced inconsistent result after apply` once the artifact existed, and under Pulumi showed a diff on every preview. **After upgrading, remove `image_uri` from such containers:** plan and destroy refuse the configuration until then, and the built value stays in state.
- A locked artifact with `source.wait_for_build = false` is refused at plan time, with or without `image_uri`. The platform locks an artifact only once its build has completed, so the apply failed after creating the artifact. When `status` comes from a variable, this check now waits for it instead of assuming locked.
- A sidecar's `image_uri` no longer keeps the primary container's `image_uri` at its previous build in the plan, which failed the apply after a source change. A change that creates a new version of such an artifact now rebuilds the primary image, as it already did without a sidecar.
- A `datarobot_artifact` destroy that the platform refuses with `409 Conflict` because workloads still use its version or repository now names those workloads, with their ID, name and status. A workload that an earlier version left out of state after it failed to start could block every destroy, and the platform's error did not say which workload to delete.
- The deployment unit tests no longer hang or fail when the whole `pkg/provider` suite runs. Fixes made to tests: `TestUnitDeploymentModelReplacementSuccess`, `TestUnitDeploymentModelReplacementMismatch`, `TestWaitForDeploymentStatusErroredIncludesLogsAndUIURL` and `TestWaitForDeploymentStatusErroredLogRetrievalFailure`. This changes tests only; the provider's behavior is unchanged.
- Docs: the `datarobot_workload` page has a "Failed applies" section, and the `datarobot_artifact` page says what a create that fails partway leaves behind, under Terraform and under Pulumi. Neither engine rolls completed resources back: an artifact created before a `datarobot_workload` the platform refuses stays in state, the retry reuses it without another upload or build, and `terraform destroy` removes it.
- `datarobot_artifact` removes a file deleted from `source.dir` from the catalog when the directory has no sync state yet, as in a fresh clone or a CI checkout (`.datarobot/workload/` is git-ignored); the file used to stay in the catalog and reach the image build, or was downloaded back when the catalog had moved on. **After upgrading, the first apply that syncs such a checkout removes every catalog file that is not in `source.dir`, including files `.drignore` excludes, and names them in a warning, so the checkout must hold every file the image needs.**
- An apply retried after a failed image build builds again when the sync finds the catalog already matching `source.dir`, instead of recording the source over the failed build.

## [0.13.0] - 2026-10-15

### Added

- `datarobot_workload` has a `tags` attribute: a set of `name`/`value` pairs, written once the Workload exists and changed in place without a rollout. Names and values the platform refuses are refused at plan; a tag refused while the Workload is created, for example over its per-installation tag limit, deletes the Workload again together with the tags already written and its Use Case link, and destroying a Workload removes its tags.
- Tags are managed only when `tags` is set: they are then refreshed, so tags changed outside Terraform show as a change on the next plan (with Pulumi, with `--refresh`), and `tags = []` removes them all. A configuration without `tags` leaves the Workload's tags alone and never reads them.

### Changed

- Built with Go 1.27.2 and `golang.org/x/net` v0.60.0 (which brings `golang.org/x/crypto` v0.57.0), fixing nine `govulncheck` advisories in the HTTP/2, HTTP/1, TLS and MIME header handling of Go 1.27.1 and `golang.org/x/net` v0.58.0. Local linting needs golangci-lint v2.14.0 or newer, since older releases cannot read Go 1.27.2's export data.

### Fixed

- `datarobot_custom_application_from_environment` can be created again. Every create failed with `Struct defines fields not found in object: required_key_scope_level`, because the resource model had the field and the schema did not. The resource now accepts `required_key_scope_level` and sends it on create, as `datarobot_custom_application` does. Changing it replaces the resource.
- `datarobot_custom_application` no longer fails an apply that changes `source_version_id` with `Provider produced inconsistent result after apply ... .resources: was null`. The API fills an application's `resources` from its source version and returns none until a source version sets them, so a change of the source version, such as a new `replicas` on the `datarobot_application_source`, changed `resources` while the plan kept the old value or null. The plan now shows `resources` as `(known after apply)` when the source version changes and `resources` is not set in the configuration.
- `datarobot_execution_environment` with `docker_context_path` no longer plans an update on every run from a fresh checkout. The hash that detects a changed context was computed from an archive that carried each file's modification time, and a checkout writes new times every run, so a CI job rebuilt the environment and everything built on it with no change to the context. The archive now uses a fixed time. **After upgrading, the first plan shows one update of `docker_context_hash`.** Apply it once, and later plans stay empty until the context changes.
- A failed `datarobot_artifact` image build now reports the platform's failure reason and the last lines of the build log, instead of an error naming a build log endpoint the Workload API has removed. The provider searched the log stream by a field the platform does not index, which also left the build log lines printed under `TF_LOG` empty.
- Build log lines reach the log stream with a delay, so an apply that fails after starting an image build now waits up to a minute for them; `DATAROBOT_ARTIFACT_BUILD_LOGS_SETTLE_TIMEOUT` changes the wait, and `0` reads the log once. On clusters whose log stream does not index builds this way (Workload API before v11.12.0), the error has no log lines and the wait stops after three empty reads.
- `datarobot_workload` no longer leaves a Workload that does not start on the platform outside state, where the next apply created a second one. One that errors on start is deleted again, and the error quotes the platform's reason and the last lines of its log; one whose wait times out or is interrupted is recorded in state with a warning, since it may still come up.
- An update no longer fails with `Provider produced inconsistent result after apply` when the Workload's status changed after the plan: `status` is planned as known after apply and records what the update reads.

## [0.12.6] - 2026-10-07

### Fixed

- `datarobot_workload` now waits, after a rollout to a new `artifact_id` is promoted, until requests through the prediction gateway reach the new version. The gateway kept sending requests to the previous version for up to five minutes after `Apply complete!`, so a smoke test run right after `terraform apply` or `pulumi up` reached the old version. Such an apply takes up to five minutes longer; Enclave-placed workloads and changes that keep the artifact are not affected, and `DATAROBOT_WORKLOAD_GATEWAY_ROUTE_TTL` changes the wait (`0` skips it).
- A new version that stops after it was promoted now fails the apply and is still recorded in state, and an apply interrupted during that wait records the rollout with a warning. Neither leaves a later apply asking for a rollout to the artifact the workload already runs.
- `datarobot_workload` import now reads `use_case_id` from the Workload's Use Case link when it is linked to exactly one Use Case, so its real `use_case_id` no longer plans a change after import. A configuration that leaves `use_case_id` out now plans removing the link, which for a Workload on an Enclave is a replacement; `use_case_id` is still not refreshed.
- A Workload linked to several Use Cases is imported with `use_case_id` empty and a warning that names them, like any Workload imported by an earlier version. Setting it records the link in place, even together with a placement change, and warns if the Workload was not linked to that Use Case; removing such a Workload's placement is refused until it is set.
- Changing `use_case_id` to a Use Case the Workload is already linked to now only unlinks the old one. Linking it again made the platform store a second link record, so a later change left the Workload linked to that Use Case while state said otherwise.

## [0.12.5] - 2026-10-02

### Fixed

- `datarobot_workload` refuses at plan time to remove the Enclave placement while `use_case_id` stays the same, instead of sending a change the platform ignores or refuses (`422 ENCLAVE_POLICY_REQUIRED`). Set `enclave_selection_policy = "availability"`, name another Enclave, or also remove `use_case_id`, which replaces the Workload. A Workload whose policy 0.12.4 already removed keeps running on its Enclave; set the policy again.
- `datarobot_workload` changes `use_case_id` in place instead of destroying the Workload first: it is linked to the new Use Case and unlinked from the old one, keeping its ID and endpoint. A Workload on an Enclave stays there, and its next rollout is refused until the new Use Case grants that Enclave. Changing `use_case_id` together with the placement still replaces the Workload.
- Changing `use_case_ids` on deployments, datasets, custom applications and registered models no longer unlinks Use Cases that stay in the list.
- Docs: adding a policy or a pin to a Workload that runs outside any Enclave does not reliably move it onto one in place; replace the Workload instead.
- `datarobot_artifact` destroy deletes the artifact's repository only when the resource created it. Destroy always deleted the whole repository, which deletes every version in it, locked ones included, so a resource whose `artifact_repository_id` named a repository created by the DataRobot CLI deleted the CLI's locked versions, which `dr artifact delete` refuses to delete (`409 Cannot delete locked artifact`), and reported success. Replacing the resource did the same: a Terraform replacement (`type` change, `terraform taint`, `-replace`) then tried to create the new version in the repository it had just deleted, and Pulumi, which creates first by default, deleted the new version along with the repository.
- **After upgrading, run `terraform apply` (or `pulumi up`) once.** Ownership is recorded in a new computed attribute, `created_artifact_repository_id`. State written by earlier versions has none, and that first plan fills it in from the configuration, shown as an update of that attribute only: a repository named in `artifact_repository_id` counts as created elsewhere, any other as created by the resource. Until then, destroy and replace treat the repository as created elsewhere, so they never delete it: a repository the resource did create is left behind, and the destroy warning says so. An artifact imported under an earlier version without `artifact_repository_id` in its configuration counts as created by the resource after that apply; to keep its repository, add `artifact_repository_id` to the configuration first, or run `terraform state rm` followed by `terraform import`, which records no ownership.
- In a repository the resource did not create (one named in `artifact_repository_id`, or any imported artifact), destroy deletes only the current version, and only if it is a draft. The Workload API does not delete a locked artifact on its own, so a locked version stays in the repository, and so does every earlier version the resource created there; destroy warns and lists the versions left in the repository. Two cases still remove the repository: the Workload API deletes a repository together with its last artifact, so deleting a draft that was its only version removes it too, and destroy says so; and setting `artifact_repository_id` to the repository the resource created does not change its ownership.
- A resource moved to another repository by changing `artifact_repository_id` still deletes the repository it created when destroyed, instead of leaving it behind.
- Destroying a locked version that has to stay releases its `source.dir` from it, so a resource re-created over the same directory is not refused with `directory already backs another artifact repository`.
- A draft locked outside Terraform since the last refresh (`-refresh=false`, a saved destroy plan) now takes the locked path with a warning instead of failing on `409`. A `404` to the delete of a version or of a repository the resource created, while it still exists or cannot be read back, is now an error instead of a silent success: it is how the Workload API refuses a principal without the owner role on the repository.
- A create that fails partway in a repository named in `artifact_repository_id` deletes the draft it created there instead of leaving it behind; one in a repository it created still deletes that repository. A create whose image build outlives `wait_for_build` is now saved to state (Terraform marks it tainted, so the next apply replaces it) instead of being lost together with the repository it created.
- The Workload API's `DELETE /artifactRepositories/{id}/` still removes locked versions; that is a platform decision this change does not touch.

## [0.12.4] - 2026-09-23

### Fixed

- `datarobot_workload` no longer destroys and recreates the Workload when `runtime.enclave_selection_policy` or `runtime.enclaves` changes. Both carried `RequiresReplace` since 0.12.2, so moving a Workload onto an Enclave, off it, or from the scheduler's choice to a pin planned a destroy of the running Workload and a create of a new one with a new ID and a new endpoint. The platform never required that: `PATCH /workloads/{id}/settings` and `POST /workloads/{id}/replacement` both accept a placement change and roll it out like any other runtime change, keeping the ID. The change now goes through the same in-place path as `runtime.container_groups`, on its own through the settings endpoint or together with an `artifact_id` change through the replacement endpoint. Whenever the placement changes, both `enclaveSelectionPolicy` and `enclaves` are written explicitly (a removed policy as `null`, a removed pin as `[]`), because on those endpoints omitting both fields means "keep the stored placement", which is the behaviour that lets a replica-only update leave an Enclave Workload where it is. The provider records the new intent; applying it is the platform's job, and one gap is known there: removing the policy from a Workload that already runs on an Enclave records no placement but does not move the Workload off its Enclave, it keeps serving from where it runs ([RAPTOR-20492](https://datarobot.atlassian.net/browse/RAPTOR-20492)). Plan and state then read as unplaced while the Workload is not. The endpoint is planned as `(known after apply)` when placement changes, since it is served from the Enclave the Workload runs on.
- The destroy-first order made the old behaviour worse than a new ID. Terraform destroys before it creates, and the create can be refused: on an organization with Enclaves the platform rejects a Use Case-linked Workload that names no placement policy, and a Use Case with no Enclave granted has no eligible Enclave. Reproduced on the HADR development cluster: removing `enclave_selection_policy` deleted the running Workload and the re-create failed with `422 USE_CASE_NOT_APPLICABLE`, leaving no Workload at all and the apply failed. The agent application template recomputes the policy from the organization's Enclave entitlement on every deploy, so there an entitlement toggle alone planned that destroy with no change to the program.
- `use_case_id` still replaces the Workload, because the platform fixes the Use Case link at creation and offers no way to move it. Since the create after the destroy can be refused for the reasons above, set `lifecycle { create_before_destroy = true }` on a Workload whose Use Case may change; workload names are not unique, so the two briefly coexist. Related asymmetry, on the platform side: removing `enclave_selection_policy` while keeping `use_case_id` now applies in place, but on an organization with Enclaves that configuration cannot be created from scratch (`ENCLAVE_TARGETING_REQUIRED`), so a destroy followed by an apply of the same configuration fails until the create and update paths agree.

## [0.12.3] - 2026-09-21

### Fixed

- `datarobot_workload` no longer derives `runtime.enclave_selection_policy = "availability"` from `use_case_id`. That inference, added in 0.12.2, made every Use Case link a request for Enclave placement, which a cluster or organization without Enclaves answers with `422 ENCLAVES_UNAVAILABLE` — so a Workload could not be linked to a Use Case at all outside the Enclave feature, US/EU/JP Prod on MTS included. It existed only because the Workload API rejected `useCaseId` on a Workload that targeted no Enclave; that rule has been removed, and a Use Case is now an organizational link like it is on every other DataRobot asset. `use_case_id` on its own links the Workload and leaves placement to the platform. Naming an Enclave in `runtime.enclaves` still derives `manual`, which the API does require, and an explicit `enclave_selection_policy` is still honoured.
- Requires a Workload API that accepts `useCaseId` without an Enclave selection policy. Against an older one, a Use Case link now fails with `422 USE_CASE_NOT_APPLICABLE` where the derived policy previously satisfied it — on clusters with Enclaves enabled, where that combination was the one that worked.
- Existing Enclave-placed Workloads keep their placement across the upgrade: `enclaveSelectionPolicy` and `enclaves` are both omitted when unset, and the API carries the stored placement forward rather than reading an omission as a move. A configuration that relied on the derived `availability` and is recreated — changing `use_case_id` replaces the Workload — lands outside an Enclave unless it now sets the policy explicitly.

## [0.12.2] - 2026-09-17

### Fixed

- `datarobot_artifact` no longer rejects a value that comes from a variable, a data source, or another resource. Terraform runs its validate walk before any of those resolve, so every non-literal value reaches `ValidateConfig` as *unknown*, and the resource's rules read unknown as "not set". A configuration that was in fact complete failed at plan time with `Missing image source` (`image_uri`), `Missing execution environment ID` / `Missing execution environment version ID` (`image_build_config.dockerfile`), `Missing source directory` (`source.dir`), `Invalid wait_for_build on locked artifact`, `Incomplete build configuration for locked artifact`, or `Unsupported on non-primary container` (`primary`). Unknown now means "set, not resolved yet"; only a null value counts as absent. This unblocks `examples/workflows/workload_replacement` (`image_uri = var.container_image`), which the workload docs link to as a runnable walkthrough, and lets the `datarobot_execution_environment` data source feed `execution_environment_id` and `execution_environment_version_id` instead of them being hardcoded. `pulumi preview` failed the same way, since the bridge validates the configuration with unresolved outputs; only `pulumi up --skip-preview` got through.
- No check is lost by deferring. Terraform validates the configuration a second time during the plan walk, where variables and data sources have resolved, so `image_uri = var.image` with an empty `var.image` is still refused at plan. A reference to a resource created in the same apply is still unknown then, so `Create` and `Update` re-run the container rules against the resolved configuration and refuse it there, before the artifact is created. Acceptance tests could not catch any of this because their HCL is assembled with `fmt.Sprintf`, which yields a literal for every value; the new cases are written as configurations with real `variable` blocks.

### Added

- `datarobot_workload` can place a Workload on an Enclave. A new top-level `use_case_id`, plus `runtime.enclave_selection_policy` and `runtime.enclaves`, serialized as `useCaseId`, `runtime.enclaveSelectionPolicy` and `runtime.enclaves`. Until now no released version of the provider exposed these at all, so a Workload that had to be Enclave-placed could not be created through infrastructure-as-code: create failed with `422 useCaseId is required: this workload will be placed on an Enclave, and Enclave placement is governed by a use case. (MISSING_USE_CASE)` and there was no upgrade path. The `enclaves-finance-agent-demo` project worked around it with a Pulumi dynamic resource calling `POST /workloads/` directly, which that project can now retire.
- The selection policy is derived from the rest of the configuration, because both of the obvious ways to write it out are ones the platform refuses. It rejects `enclaves` under any policy but `manual`, so naming an Enclave means `manual`; and it rejects `useCaseId` on a Workload that targets no Enclave, so referencing a Use Case without naming an Enclave means `availability`. Setting `enclave_selection_policy` explicitly overrides both. The derived value is not written to state, so the configuration and the state agree; every request that carries a runtime sends it, including `PATCH /workloads/{id}/settings`, which replaces the runtime wholesale and would otherwise read an omission as "move this Workload out of its Enclave".
- The combinations the Workload API refuses are refused at plan time instead of as a 422 partway through an apply: `enclaves` or a policy without `use_case_id`, `enclaves` with a policy other than `manual`, `manual` without `enclaves`, more than one Enclave, and a policy that is not `availability` or `manual`. A value that is unknown during the validate walk counts as set rather than absent, so a placement assembled from variables or another resource is deferred to the plan walk rather than rejected — the same rule the `datarobot_artifact` fix above establishes.
- All three attributes replace the Workload when changed, which means a new ID and a new endpoint. This is not the in-place replacement the rest of `datarobot_workload` does: the Use Case link is fixed at creation, so repointing it cannot be an update. None of the three is read back from the platform. `use_case_id` is write-only — the link is recorded outside the Workload entity and no response carries it, so it cannot be refreshed and an imported Workload has it empty regardless of the Use Case it is linked to. `enclave_selection_policy` and `enclaves` are stripped from responses on clusters without the Enclave entitlement, so the provider keeps the configured values in state rather than blanking a placement the user did write; the cost is that a placement changed outside Terraform is not detected, which for `enclaves` — desired state the platform never rewrites — only happens if someone edits the Workload by hand.

- `datarobot_group` data source, which resolves a directory group name to its ID via `GET /api/v2/directoryEntities/`. Pipelines know a group by the name it carries in the identity provider, but every sharing API takes the internal group ID, so until now that ID had to be hardcoded into the stack and updated by hand whenever a group was rebuilt or re-provisioned. Names are matched in full and case sensitively, and results are scoped to the caller's organization. The endpoint returns every match with a total count rather than erroring when a name is ambiguous, so the data source asserts on that count and fails instead of silently resolving to whichever match sorted first: a name matching nothing fails pointing at capitalisation, which is the usual cause, and a name matching more than one fails naming how many. Any authenticated user with an organization can call it, so no administrator credentials are required.
- `datarobot_deployment_shared_role` resource, which grants a directory group a role on a deployment by group name. `role` defaults to `CONSUMER`, the read-only tier; note that consumers can make predictions but cannot see the deployment, so `USER` is the right choice when the group needs it visible. Destroying the resource revokes the grant. Changing `group_name` or `deployment_id` replaces the resource, so repointing it revokes the previous grant before creating the new one rather than leaving the old grant behind. The underlying `updateRoles` operation has set rather than append semantics, so a re-applied unchanged role is a no-op and repeated applies are safe. A grant revoked outside Terraform is removed from state on the next read rather than failing the plan, and importing takes an ID of the form `<deployment_id>:<group_id>`.

## [0.11.3] - 2026-09-09

### Fixed

- `datarobot_workload` no longer reports a rollout the platform never promoted as a successful update. Two things made a failed replacement look like a finished one. The Workload API's documented terminal failure status, `failed`, was not in the provider's vocabulary, so a record that reached it was read as still in flight; the wait then kept polling until the platform cleared the record and took that as completion. And the platform clears the record the same way when it abandons a rollout whose new version never becomes ready (it stops the new replica and keeps the old one serving), which is indistinguishable from a completed rollout unless you check which artifact the workload ended up on. Apply now fails in both cases, naming the status and the platform's own message, or the requested and the still-served artifact, plus a link to the workload logs. Status matching is case-insensitive, since the platform is not consistent about casing across resources. Before this, `terraform apply` failed with Terraform core's `Provider produced inconsistent result after apply ... .artifact_id`, which reads as a provider bug rather than a failed rollout, and `pulumi up` exited 0 with `~ N updated` while the container kept serving the old artifact.
- The `Workload replacement failed` diagnostic now carries why. The platform deletes the replacement record when it abandons a rollout, so the reason only survives in the workload's activity log (`GET /workloads/{id}/events/`); the provider reads the newest failure recorded there for the artifact it asked to promote and quotes the platform's own message plus the state of the container that would not start, for example `Container lrs-…-agent is not ready: CrashLoopBackOff (last run exited with code 1, 2 restarts).` Events for other artifacts and successful replacements are never quoted, and a feed that cannot be read leaves the rest of the diagnostic intact.

## [0.11.2] - 2026-09-08

### Added

- `datarobot_artifact` `source.dir` is now synchronized with the catalog using the same three-way algorithm as the DataRobot CLI (last-synced state vs. local files vs. catalog) instead of a one-way upload. **Apply can now write to `source.dir`**: it keeps sync bookkeeping in `source.dir/.datarobot/workload/` (the same state directory the CLI uses: last-synced manifest, catalog pointers, lock file, with its own `.gitignore`), downloads files that exist in the catalog but not locally, and removes local files that were deleted from the catalog; every file it writes or removes is listed in a warning on apply. A file changed on both sides since the last sync (edited or deleted locally, and edited or deleted in the catalog) fails the apply before anything is uploaded or written, the way `dr artifact code sync --yes` refuses it, and unlike the CLI this includes a file deleted locally that the catalog edited, which is not restored: resolve it in that directory with `dr artifact code sync` (interactive) or `dr artifact code sync --yes --accept-remote` and apply again. Only changed files are uploaded, files deleted locally are removed from the catalog (500 paths per request), and an unchanged tree whose catalog version has not moved makes no Files API calls at all. Directories already uploaded by an earlier provider version keep their existing catalog: the first sync seeds the state directory from Terraform state instead of creating a second catalog. A destroyed and re-created resource, or a locked artifact that clones to a new draft on a source change, keeps using the directory's catalog too. Matching the CLI, a single sync that would rewrite more than 1000 local files (downloads, local removals) is refused rather than run without a usable rollback; uploads do not count towards that limit. A rollback left by an apply that was interrupted mid-sync is applied before the next sync plans, and reported as a warning on `source.dir`.
- `datarobot_artifact` plans now notice when the artifact's catalog version moved since `source.dir` last synced (the DataRobot CLI synced the artifact from another checkout, or the resource was last applied from one): `source.dir_hash` plans as known after apply, a warning names the version, and apply brings the catalog's changes down (on a locked artifact, through a new version that includes them). Before, an unchanged local tree planned as "no changes" whatever the catalog held.
- `source.dir_hash` on `datarobot_artifact` plans as known after apply whenever the directory differs from state or the catalog moved, since the sync can add or remove files; the value recorded is the digest of the directory once the sync is done.

### Changed

- **`datarobot_artifact` apply now needs write access to `source.dir`.** The sync keeps its last-synced manifest there (`source.dir/.datarobot/workload/`), so a directory the provider cannot write to, such as a read-only checkout mounted into CI or a `0555` tree, fails the apply with `create sync state directory (source.dir must be writable ...)`. The push-only upload in earlier releases never wrote into the directory, so this can break an existing pipeline on upgrade with no configuration change: make the directory writable, or point `source.dir` at a writable copy.
- **One `source.dir` per `datarobot_artifact` resource.** The sync state under a directory is bound to one catalog, so a second resource over a directory that already backs a live artifact from another artifact repository is refused with the cause (checked under the directory's sync lock, so a parallel apply cannot slip past it), and two resources racing for the same directory fail on its lock the same way. Give each resource its own directory. A destroyed and re-created resource, a locked artifact cloning to a new version, and a checkout whose directory last synced an older version of the same resource are not affected; two resources deliberately sharing one `artifact_repository_id` and one directory are not told apart from one resource's versions, so do not do that.
- `datarobot_artifact`: a catalog that moved backwards since the directory last synced (the artifact re-pointed at an older catalog version, a rollback) is refused at apply with the way out, instead of being merged. Merging against it would have read every file added since as deleted and removed it from `source.dir`.
- `datarobot_artifact`: a locked artifact whose catalog moved but whose directory then matches it (identical bytes re-uploaded, or a directory behind on paper only) keeps its version: the sync records the directory as up to date instead of cloning, building and locking a new version with the same code. Only a plan with work clones.
- `datarobot_artifact`: `<path>.LOCAL.<timestamp>` copies, the backups the DataRobot CLI's sync keeps when the catalog wins over a local file, are now a system exclude under `source.dir`, so they are never uploaded and never change `source.dir_hash`, whatever `.drignore` says. The starter `.drignore` still lists the pattern for readers and for older CLIs.
- `datarobot_artifact`: a nested `.datarobot/workload/` directory anywhere under `source.dir` (a subproject the CLI or another resource syncs) is now a system exclude like the one at the root, so its manifest, rewritten on every deploy, no longer changes `source.dir_hash` or gets uploaded. Other tool state under `.datarobot/`, such as `.datarobot/cli/`, still syncs.
- `datarobot_artifact`: the provider's writes to `source.dir/.datarobot/workload/config.json` and `manifest.json` now carry through every key they do not know, so a newer DataRobot CLI can add keys to those files without the next apply dropping them.
- Bumped the Go toolchain in `go.mod` from `1.26.6` to `1.27.1`. Not security-motivated — `govulncheck` reports no vulnerabilities on either version; this moves the provider onto the current Go release line so future patch fixes land there. Toolchain-only change; no dependency or provider behavior change. All CI jobs resolve Go via `go-version-file: go.mod`, so this also raises the version used to build releases. Note that linting requires golangci-lint `v2.13.2` or newer (the first release built with go1.27); the `build-and-test` workflow pins `version: latest`, so it picks this up automatically, but local installs older than `v2.13.2` will fail with "the Go language version (go1.26) used to build golangci-lint is lower than the targeted Go version (1.27.1)".

### Fixed

- `datarobot_artifact` `source.dir` uploads that took the zip path (more than 20 files or 50 MB in one upload) never replaced files already in the catalog: the Files API reads the overwrite mode from the multipart form, and the provider sent it only as a query parameter, which the server accepts and ignores. Every re-upload of an existing path was renamed (`app (2).py`) instead of replaced, so the image kept building from the old file. The mode is now sent in the form. The DataRobot CLI has the same bug.
- `datarobot_artifact`: updating a locked artifact with a change that touches nothing on the server (`source.wait_for_build`, `source.generate_ignore`, or a `source.dir` path whose content matches state) no longer creates another locked version and then fails the apply against it. The existing version is kept.
- `datarobot_artifact`: an apply that could not fingerprint `source.dir` after a successful sync, or that failed after cloning a locked artifact whose state had no `source` block yet, no longer hands Terraform an unknown `source.dir_hash`, which Terraform rejects together with the rest of the new state (leaking the artifact just created). The hash is left unset with a warning, and the next plan syncs the directory again.
- `datarobot_artifact`: a source upload or remote delete whose Files API response carries no catalog version is now an error that restores `source.dir`, instead of a sync that records the change as done while the artifact keeps building from the previous version.
- `datarobot_artifact`: when the sync's final bookkeeping write fails after the catalog has advanced, the files it wrote into `source.dir` are still listed in a warning next to the error.

## [0.11.1] - 2026-09-01

### Fixed

- `datarobot_execution_environment`'s build logs link in the DataRobot UI now uses the correct query param (`environmentVersionId`) instead of `executionEnvironmentVersion`, which the UI didn't recognize. The "build started" live signal (via `tflog.Warn`, visible with `TF_LOG` set) is also now emitted once from the shared wait-for-ready path instead of being duplicated at each of the create/update call sites.

## [0.11.0] - 2026-09-01

### Fixed

- `datarobot_artifact` `source.dir_hash` is no longer recomputed from the local tree during Read/refresh. Refresh runs before plan, so overwriting the last-applied hash with the current disk contents made `terraform plan` report no changes after editing source files. The hash is still computed at plan time and stored after a successful apply.
- `datarobot_workload` replacement wait no longer fails when `GET /workloads/{id}/replacement` returns 404. The Workload API detaches a finished replacement from the workload, so that 404 means the replacement completed. Apply now treats it as success.

### Added

- `source.generate_ignore` on `datarobot_artifact` (default `true`): when `source.dir` has neither `.drignore` nor `.wapiignore`, write a default `.drignore` at apply (never overwrite). Uploads and `source.dir_hash` honor `.drignore` (gitignore syntax) plus system excludes (`.datarobot.yaml` is never uploaded).
- Plan-time warnings on `datarobot_artifact` when `source.dir` uses the deprecated `.wapiignore` name, or holds both `.drignore` and `.wapiignore` (in which case `.drignore` wins and the other file's patterns are not applied).
- `source` block on `datarobot_artifact`: upload a local directory (`source.dir`) to the DataRobot catalog on create and update, auto-populate the primary container's `image_build_config.code_ref`, and track changes via computed `source.dir_hash`. After a successful upload on a draft artifact with `image_build_config`, the provider triggers an image build and, by default (`source.wait_for_build`, default `true`), polls until completion and populates the primary container's computed `image_uri`. Set `wait_for_build = false` to trigger a build without blocking apply. Requires a primary container with `image_build_config`. On draft artifacts, uploads are applied in-place; on locked artifacts, source changes clone to a new draft version, upload, build, patch `code_ref`, and lock the new version. Manual `code_ref` and `source` are mutually exclusive.
- Automatic artifact image build trigger after source upload on `datarobot_artifact`: when `source` is configured on a draft artifact with `image_build_config`, the provider triggers an image build and polls until completion by default (`source.wait_for_build`, default `true`), populating the primary container's computed `image_uri`. Set `wait_for_build = false` to trigger a build without blocking apply.
- Computed `build` block on `datarobot_artifact` container specs (`artifact_image_build_id`, `status`, `created_at`) exposing server-set image build metadata in resource state after a source-triggered build.
- `DATAROBOT_ARTIFACT_BUILD_POLL_INTERVAL` and `DATAROBOT_ARTIFACT_BUILD_POLL_TIMEOUT` environment variables to tune artifact image build polling (defaults: `10s` and `10m`; Go duration syntax). Set `DATAROBOT_SKIP_ARTIFACT_BUILD_ACC=1` to skip acceptance tests that require the Image Build Service.
- `datarobot_artifact` now streams artifact image build OTEL logs to the provider's stderr while waiting for a source-triggered image build to complete (`source.wait_for_build = true`, the default). Terraform routes provider stderr through its own logging pipeline, so this progress output is visible when `TF_LOG` is set (e.g. `TF_LOG=DEBUG`), not on a plain `terraform apply`. On failure, the apply error always includes a tailed excerpt of build logs (WAPI build logs with OTEL fallback) and a link to the full build log page in the DataRobot UI, regardless of `TF_LOG`. Default tail length is 30 lines; override with `DATAROBOT_ARTIFACT_BUILD_LOGS_TAIL_LINES`.
- `DATAROBOT_DEBUG` environment variable to opt into verbose HTTP request/response dumps and curl reproductions in error messages.
- `examples/resources/datarobot_workload` example: end-to-end code-to-workload flow (`datarobot_artifact` with `source` + build wait → `datarobot_workload`).
- `routes` attribute on `datarobot_artifact` container specs (primary containers only, at most 50): a list of `{ path, auth }` objects exposing additional paths from the workload's public endpoint with per-route authentication (`required`, `optional`, or `disabled`). Paths must start with `/`, be at most 1024 characters, and be unique within a container; all of this is checked at plan time. Route configuration is a cluster-level capability that is disabled by default — on a cluster without it, an artifact declaring `routes` fails with `Route configuration is disabled on this cluster`.
- `datarobot_execution_environment` now surfaces the execution environment version's build logs (via the OTel logs API, falling back to the legacy per-version build log file when OTel has nothing recorded yet, tailed to the last 30 lines by default and overridable via `DATAROBOT_EXECUTION_ENVIRONMENT_BUILD_LOG_TAIL_LINES`) and a link to the build logs in the DataRobot UI in the error message when a version fails to build.
- `datarobot_artifact` `type = "mcp"` for Workload API MCP server artifacts (same spec shape as `service`; scheduled and built like `service`). The computed `type` on `datarobot_workload` mirrors it, so a workload deploying an MCP artifact reports `type = "mcp"`.

### Changed

- `datarobot_artifact`: `source.dir_hash` is computed by a different algorithm. 0.10.46 walked the whole directory, hashed each file's contents, concatenated those hashes in path order and hashed the result, so the file names never entered the digest. The hash now folds each file's path in beside its content hash and skips whatever `.drignore` and the system excludes cover. Both changes move the value, so every configuration already on 0.10.46 sees a one-time `source.dir_hash` diff on the first plan after upgrading, and that diff re-uploads the source. On a locked artifact the upload clones to a new draft version, rebuilds the image and locks again, so plan the upgrade for a window where that is acceptable. Subsequent plans are stable.
- `datarobot_artifact`: `*.tfvars` and `*.tfvars.json` under `source.dir` are never uploaded. They are system excludes alongside `terraform.tfstate` and `.terraform`, for the same reason: they hold the credentials the configuration was given, and they are input to Terraform rather than to the image being built. Unlike the entries in the generated `.drignore`, a system exclude cannot be re-enabled with a negation pattern, and it applies to projects that already have an ignore file and so never receive the generated template.
- Verbose HTTP request/response logging is no longer enabled implicitly by `TF_LOG=DEBUG`/`TRACE`; it now requires `DATAROBOT_DEBUG`. This keeps `TF_LOG=DEBUG` usable for provider progress output (such as artifact image build log tailing) without also dumping every API payload.
- Provider diagnostic output (HTTP dumps, `TRACE_API_CALLS` traces) now goes to stderr instead of stdout. Terraform reserves a plugin's stdout for the go-plugin handshake and reported anything written there as `[WARN] unexpected data`; these lines now appear as ordinary provider log entries.
- `datarobot_artifact`: `spec.container_groups.*.containers.*.image_uri` is now `Computed` in addition to `Optional`, allowing the provider to populate the image URI after a source-driven build.

### Fixed

- `datarobot_custom_model` updates no longer send the metadata `PATCH /api/v2/customModels/{id}/` when none of the metadata fields (name, description, language, prediction threshold, target options) changed. The API rewrites the model name into every registered model version whenever the request contains a name, which on models with a long registration history takes longer than the gateway timeout, so files-only updates (the common CI/CD path) failed every apply with `504 Gateway Timeout`. A genuine metadata change still sends the PATCH and is applied as before.

## [0.10.46] - 2026-08-20

### Added

- `source` block on `datarobot_artifact`: upload a local directory (`source.dir`) to the DataRobot catalog on create and update, auto-populate the primary container's `image_build_config.code_ref`, and track changes via computed `source.dir_hash`. Requires a primary container with `image_build_config`. On draft artifacts, uploads are applied in-place; on locked artifacts, source changes clone to a new draft version, upload, patch `code_ref`, and lock the new version. Manual `code_ref` and `source` are mutually exclusive.
- Documentation and examples for in-place `datarobot_workload` replacement: operator guide in `docs/resources/workload.md` (WAPI rolling replacement vs legacy destroy/create, artifact dual-ID wiring, update-trigger table, apply duration), registry example at `examples/resources/datarobot_workload/`, and runnable workflow at `examples/workflows/workload_replacement/`.
- Plan-time handling for provider-managed `image_build_config.code_ref` when `source` is set: unknown values are decoded as null on create and restored from the primary container's state on update (including container reorder), so Terraform plan/apply stays consistent with computed catalog references.
- `datarobot_artifact` `type = "agent"` and optional `spec.a2a_enabled` for Workload API agent artifacts (A2A card management). `a2a_enabled` is valid only when `type` is `agent`.
- Computed `type` on `datarobot_workload`, mirroring the deployed artifact type (`service`, `nim`, or `agent`).

### Fixed

- `datarobot_memory_space` updates no longer fail with `422 Unprocessable Entity` on `llmBaseUrl`. The provider sent an empty string for every attribute the config does not set, and the API parses `llmBaseUrl` as a URL, so any update to a memory space without `llm_base_url` was rejected. Unset attributes are now sent as null, which is also what the API requires to clear a stored value: it applies only the keys present in the request body, so an omitted key would leave the old value in place.
- `datarobot_memory_space` no longer requires `ENABLE_AGENTIC_MEMORY_API`. Either `ENABLE_AGENTIC_MEMORY_API` or `ENABLE_GENAI_EXPERIMENTATION` is now enough, which is what the memory service and the DataRobot API gateway already allow for the chat history surface (memory spaces and their sessions). The persistent memory (mem0) API stays gated on `ENABLE_AGENTIC_MEMORY_API`, so a memory space created with only `ENABLE_GENAI_EXPERIMENTATION` holds chat history but no persistent memories.
- Feature flag checks now evaluate the effective flag value via `POST /api/v2/entitlements/evaluate/` instead of reading the `permissions` map from `GET /api/v2/account/info/`, which only contains flags set directly on the user record. Flags inherited from the user's organization or groups (e.g. `ENABLE_AGENTIC_MEMORY_API` for `datarobot_memory_space`) no longer fail with a false "Feature not enabled" error. A flag missing from the evaluation response is now an explicit error instead of silently reading as disabled.
- Bumped `google.golang.org/grpc` from `1.79.3` to `1.82.1` to resolve `GO-2026-6061` (xDS RBAC authorization engine and HTTP/2 server transport) detected by `govulncheck`. The advisory is reachable from the provider's plugin gRPC server (`providerserver.Serve` → `transport.NewServerTransport`), not merely imported. Dependency-only change; no provider behavior change.
- Bumped the Go toolchain in `go.mod` from `1.26.5` to `1.26.6` to resolve eight standard library advisories detected by `govulncheck`, all fixed in `go1.26.6`. Four are reachable from provider code: `GO-2026-6218` (`net/url` quadratic `resolvePath`), `GO-2026-6090` (`crypto/tls` post-handshake message limit), `GO-2026-5972` (`encoding/asn1` recursion depth), and `GO-2026-5026` (`net/http` Punycode label rejection via `golang.org/x/net/idna`), traced through `providerserver.Serve` and the Files API client's `PollStatus`/`DownloadFile`. The remaining four are imported or required but not called: `GO-2026-6091` (`html/template`), `GO-2026-6089` (`net/http` `ReadHeaderTimeout`), `GO-2026-5942` (`net` DNS SVCB/HTTPS RR parsing), and `GO-2026-6088` (`encoding/xml` decode recursion). Toolchain-only change; no dependency or provider behavior change. All CI jobs resolve Go via `go-version-file: go.mod`, so this also raises the version used to build releases.

## [0.10.45] - 2026-07-27

### Added

- updated autoscaling object scheme on workload resources according to the new API version
- new `api-key` source for artifact container `environment_vars`, injecting a platform-managed DataRobot API token (`name` is optional and defaults to `DATAROBOT_API_TOKEN`)
- plan-time validation aligned with the Workload API OpenAPI schema: `cpuAverageUtilization` scaling requires `min_replica_count > 0`, and policy `target` must be non-negative
- `success_threshold` on `datarobot_artifact` container probes (`startup_probe`, `readiness_probe`, `liveness_probe`): minimum consecutive successes for the probe to be considered successful after a failure (matches `ProbeConfig.successThreshold`)

### Fixed

- `datarobot_deployment`: updating `registered_model_version_id` is no longer silently missed when the referenced value changes in the same apply (e.g. a new `datarobot_registered_model` version created upstream). The attribute's `UseStateForUnknown` plan modifier was substituting the prior state value whenever the config value was still unknown at plan time, suppressing the diff so `Update()` never ran and the deployment kept serving the previous model version. `Update()` already applied the model replacement correctly once triggered; only the missed diff detection needed fixing.
- `datarobot_deployment` updates no longer hangs when the new model version fails to start.
- `datarobot_workload` updates (artifact or runtime changes) no longer intermittently fail with `Error replacing Workload ... not found`. The provider now waits for the replacement by polling the workload record (`workload.replacement`) instead of the `/replacement` endpoint. The Workload API cleans up a `completed` replacement record almost immediately (~1s), so a `GET /replacement` between polls could 404 and was treated as a failure; the workload record makes completion (`replacement` cleared while `running`) and failure (`replacement.status == errored`, which persists) unambiguous and race-free.
- `datarobot_deployment`: the "deployment is not ready" timeout error now includes the deployment id and a console activity-log URL, so a failed activation/deactivation can be traced to the specific deployment and its logs.
- `datarobot_workload`: a container group that sets neither `replica_count` nor `autoscaling` no longer shows perpetual plan drift. The Workload API fills in a cluster-dependent scaling default (a scale-to-zero `autoscaling` block where `KEDA_DEFAULT_SCALE_TO_ZERO_ENABLED` is on, otherwise `replica_count`); that backend-owned `autoscaling` is now kept out of state so it matches the empty config, mirroring how `resource_bundles` and `bundle_selection_policy` are handled.

## [0.10.43] - 2026-07-15

### Added

- `internal/client/filesapi` package: context-aware Files API client (catalog create, staged upload, zip upload, async status polling, manifest listing) ported from the DR CLI as foundation for `datarobot_artifact` `source { dir }` support
- `internal/artifactsource` package: push-only directory upload orchestration (`PushDirectory`) over the Files API client (walk, hash, stage/zip routing, async poll) as foundation for `datarobot_artifact` `source { dir }` support
- `image_build_config` block on `datarobot_artifact` containers: configure code-to-workload image builds with optional `code_ref` and a `dockerfile` (`provided` or `generated`). Use with `status = "draft"` for pre-build artifacts; locking requires a completed build so workload-api has populated `image_uri`.
- `status` attribute on `datarobot_artifact`: `draft` (the current artifact version is mutable; spec changes are applied in-place and `artifact_id` stays the same) or `locked` (artifact versions are immutable; spec changes create a new version with a new `artifact_id` in the same `artifact_repository_id`). Defaults to `locked`. Locking a draft artifact is one-way. Changing `status` from `locked` to `draft` creates a new draft artifact (the Workload API cannot unlock in place).
- `datarobot_artifact` data source for looking up an existing Workload API artifact by ID
- `datarobot_artifacts` data source for listing Workload API artifacts with optional `status` and `limit` filters
- `datarobot_deployment` now surfaces deployment logs in the error message when a deployment fails to create
- `datarobot_workload`: in-place updates for `artifact_id` and `runtime` changes via the Workload API (`POST /workloads/{id}/replacement`, `PATCH /workloads/{id}/settings`) with polling until rollout completes
- `datarobot_workload`: optional `runtime.replacement_policy` block (`warmup_minutes`, `keep_old_version_minutes`) for rolling replacement when `artifact_id` or replacement policy changes

### Changed

- **Breaking:** `datarobot_workload` changes to `artifact_id` or `runtime` no longer destroy and recreate the workload. Updates run in place through the Workload API; the workload `id` and `endpoint` remain stable across artifact and runtime updates. This replaces the previous `RequiresReplace` (delete + create) behavior.

  **Migration from destroy/create:**

  | Before (pre-in-place replacement) | After (this release) |
  |-----------------------------------|----------------------|
  | `artifact_id` change → new workload ID | `artifact_id` change → same workload ID |
  | `endpoint` URL changed | `endpoint` URL stays the same |
  | `lifecycle { create_before_destroy = true }` required | Remove that `lifecycle` block: it existed only to preserve the endpoint during artifact updates |

  - Wire `artifact_id` to `datarobot_artifact.<name>.artifact_id` (artifact version ID), not `.id` (Terraform resource ID).
  - No Terraform state migration is required for typical configs; run `terraform plan` after upgrading to confirm the workload is updated in place rather than replaced.
  - If downstream automation assumed a **new** workload ID after each deploy, update it to rely on the stable ID instead.
  - Replacement is asynchronous and can block `terraform apply` for several minutes; if apply is interrupted or times out, wait for the workload replacement to finish on the platform, then run terraform apply again to sync state. See [`docs/resources/workload.md`](docs/resources/workload.md) and [`examples/workflows/workload_replacement`](examples/workflows/workload_replacement).
- `DATAROBOT_WORKLOAD_REPLACEMENT_POLL_INTERVAL` and `DATAROBOT_WORKLOAD_REPLACEMENT_POLL_TIMEOUT` environment variables to tune workload replacement polling (defaults: `5s` and `30m`; Go duration syntax)

### Fixed

- `datarobot_deployment` creation no longer hangs for the full timeout when the creation task reports a definitive `ERROR` status (e.g. custom model failed to start). The provider now fails fast with the task's error message instead of blind-polling deployment status, which never resolves in that case.
- `datarobot_deployment` activation and deactivation (e.g. around runtime parameter updates) now track the async status-change task and fail fast with the task's error message when it reports `ERROR`, instead of blind-polling deployment status until the timeout.
- Deployment model replacement updates now wait for backend `modelPackageId` propagation after the deployment returns to `active`, reducing false positives from short consistency delays. The update now fails only after a bounded wait if the deployment still serves the previous model package, and reports a clear mismatch error instead of writing incorrect planned state.
- Added integration-style mock tests for deployment model replacement success and mismatch scenarios to validate backend `modelPackageId` verification behavior.
- Bumped the Go toolchain target from `1.26.4` to `1.26.5` to pick up the standard-library `crypto/tls` fix for `GO-2026-5856` detected by `govulncheck`.
- when custom model is created with `source_llm_blueprint_id` and user defines `runtime_parameter_values` on the resource, default LLM blueprint runtime parameters are not removed overwritten anymore

## [0.10.42] - 2026-06-30

### Added

- `MemorySpace` resource now supports `llm_model_name`, `llm_base_url`, and `custom_instructions` fields

## [0.10.41] - 2026-06-29

### Fixed

- Example configurations for `datarobot_custom_application_from_environment`, `datarobot_datasource`, `datarobot_custom_metric`, `datarobot_batch_prediction_job_definition`, and `datarobot_deployment_retraining_policy` are now self-contained: they declare every resource they reference, so the examples can be applied as-is and downstream SDK/doc generation can convert them.

## [0.10.40] - 2026-06-26

### Added

- `custom_chunking` field on the `datarobot_vector_database` resource: when enabled, DataRobot treats each row of the source dataset as a finished chunk instead of running the built-in chunker (use for pre-chunked datasets).
- `datarobot_custom_model_from_vector_database` resource: packages a vector database into a deployable RAG custom model via the GenAI workshop endpoint, with optional compute settings (replicas, memory, resource bundle, network egress).
- `datarobot_quota` resource: manage per-resource usage quotas (e.g. on a deployment) via `/api/v2/quotas/`, with order-insensitive `default_rules` of `{rule, limit, window}`.

## [0.10.39] - 2026-05-28

### Fixed
- changed credential_id into dr_credential_id to correspond to the Workload API vocab

### Added
- added support of human-readable memory definitions in resource allocations in workload resource

## [0.10.38] - 2026-05-22

### Fixed

- added credential type for environment variables on the `datarobot_artifact` resource

## [0.10.37] - 2026-05-20

### Fixed

- dropped resource_request attribute from `datarobot_artifact` resource and added container groups to the `datarobot_workload`. Now resources are managed via resource_allocation for each container in the container_group in workload resources

## [0.10.36] - 2026-05-12

### Fixed

- `datarobot_memory_space` now checks the correct feature flag name `ENABLE_AGENTIC_MEMORY_API` (previously checked `AGENTIC_MEMORY_API`, which always evaluated to disabled even on accounts where Memory Spaces were enabled)

## [0.10.35] - 2026-05-11

### Added

- `datarobot_artifact` & `datarobot_workload` resources are added. It creates Artifact objects in Workload API.

### Fixed

- Fixed external sharing settings being stripped on `CustomApplicationSource`/`CustomApplication` updates even better

## [0.10.34] - 2026-04-20

### Fixed

- Fixed external sharing settings being stripped on `CustomApplicationSource`/`CustomApplication` updates

## [0.10.33] - 2026-04-14

### Added

- `runtime_parameters` added in `0.10.29` was removed in a favour of `runtime_parameter_values`. Now this parameter handles API changes internally in the provider code. This will make no need in updating existing terraform declarations.

## [0.10.32] - 2026-04-03

### Added

- Added `datarobot_memory_space` resource for managing Memory Spaces (requires enabled feature flag `AGENTIC_MEMORY_API`)

## [0.10.31] - 2026-03-24

### Added

- Added `health_endpoint_path` field to Application Source, Application Source From Template, Custom Application, and Custom Application From Environment resources. When set, this path is used for Kubernetes liveness and readiness probes instead of the path derived from `service_web_requests_on_root_path`.

### Fixed

- Fixed deployment creation task status polling getting stuck when the status API returns `INITIALIZED` indefinitely. After 2 minutes of `INITIALIZED` with no progress, the provider now skips the status check and verifies the deployment readiness directly
- Added detailed logging to task status polling — each poll now logs the task ID, current status, and elapsed time via `tflog.Info` for easier debugging
- Fixed `waitForDeploymentStatus` race condition where the fail-fast check on `inactive` status could race with `activateDeployment`, causing spurious permanent errors. Removed the fail-fast and added status/elapsed info to timeout errors instead
- Fixed deployment creation/model replacement to proceed to deployment readiness check even if task status polling fails, preventing unnecessary resource deletion on transient status API issues
- Deduplicated registered model version creation logic in Update — extracted `createNewRegisteredModelVersion` helper to eliminate near-identical code blocks for custom model version changes and tag-only changes
- Fixed QA Application acceptance test to set `GUARD_CONFIG_PLACEHOLDER` runtime parameter on the deployment, required by the updated `POST /customApplications/qanda/` API
- Fixed deployment runtime parameter updates failing with 500 after model replacement by reordering Update operations to apply runtime parameters before triggering model replacement
- Fixed deployment updates hanging indefinitely when the deployment is inactive. The provider now detects inactive deployments and automatically activates them before proceeding with updates or model replacements
- Fixed custom metric job runtime parameter values not being cleared when removed from configuration. The Update path was skipping empty lists instead of sending `"[]"` to the API

## [0.10.30] - 2026-03-10

### Added

- Add Terraform support of saving user MCP tool metadata: pkg/provider/user_mcp_tool_metadata_resource.go
- Add Terraform support of saving user MCP prompt metadata: pkg/provider/user_mcp_prompt_metadata_resource.go
- Add Terraform support of saving user MCP resource metadata: pkg/provider/user_mcp_resource_metadata_resource.go

## [0.10.29] - 2026-03-04

### Fixed

- Fixed 409 "Cannot delete custom model with existing deployments" error when DataRobot API returns from DELETE operations before async backend deletion completes. Added retry logic with exponential backoff (up to 5 minutes) to Custom Model and Registered Model deletion to wait for in-flight deployment deletions to complete. This handles race conditions caused by the API's async deletion behavior during resource replacement workflows.
- Fixed file upload issue. When uploading files (Application Sources, Custom Models, etc.), file paths with whitespace (especially Windows CRLF \r\n) were being sent directly to the API without normalization, causing the error: "Can not store file ..."
- Fixed Terraform plan drift issues in Custom Application, Custom Model, and Registered Model resources:
  - Nested attributes in `resources` block now properly marked as Computed to prevent unexpected plan changes
  - Removed incorrect `UseStateForUnknown()` plan modifiers from `version_id` fields that can change when new versions are created
  - Fixed `memory_mb` handling to properly transition between null and computed values when switching to/from `resource_bundle_id`
  - Fixed runtime parameter values filtering to skip nil values, preventing `<nil>` strings in state
- Fixed test isolation issues by adding timestamp-based unique identifiers to prevent name collisions in parallel test runs
- Fixed `required_key_scope_level` field to trigger resource replacement instead of in-place update when changed, since the DataRobot API does not support PATCH operations on this field (affects Application Source and Custom Application resources). Also fixed Update functions to skip sending this field in PATCH requests when the value has not changed, preventing spurious API errors during updates to other fields.
- Fixed runtime parameter removal for custom models - parameters removed from config are now properly reset to default values
- Fix the two-step create-then-rename race: POST /customApplicationSources/ always gets the default name "CustomApplicationSource", and the rename happens in a separate PATCH call. When two tests run in parallel, both POSTs land before either PATCH, causing the 409.
- added support of `runtime_parameters` attribute on custom model, application source & job resources. Now this field allows runtime parameters creation without providing runtime parameters definitions in the model-metadata.yaml file;
- `runtime_parameter_values` attribute on custom model, application source & job resources is marked as deprecated.

## [0.10.28] - 2026-01-15

### Fixed

- Fixing flaky tests in CI
- Fixed PROMPT_COLUMN_NAME runtime parameter propagation for AgenticWorkflow custom models in Registered Model Versions

## [0.10.27] - 2025-12-05

- Added support for creating tags for custom model

## [0.10.26] - 2025-12-04

- Fixed `required_key_scope_level` field not being populated in Custom Application - now supports scoped API key levels (viewer, user, admin)

## [0.10.24] - 2025-11-13
- fixes the problem of keeping Terraform state in sync during custom model creation

## [0.10.23] - 2025-11-10

- Fixed `resources` field not being populated in Application Source and Custom Application resources - now properly exposed as computed fields for Terraform state and Pulumi outputs
- Added ability to provide version ID for Execution Environment Read operation;
- Added ability to lookup Execution Environment entity by environment ID & version ID, alongside the name attribute;
- Fixed the problem of creating custom model with execution environment version ID set but still ending up with the latest version ID instead of provided one.

## [0.10.21] - 2025-10-15

- Added support for creating tags for registered model version
- Added MCP custom model target type

## [0.10.20] - 2025-09-22

### Fixed

- Fixed Windows zip file portability issue for making execution environments

## [0.10.19] - 2025-09-18

### Fixed

- Fixed maximumMemory field in custom models that is occassionally a float


## [0.10.18] - 2025-09-18

### Fixed

- Fixed version label auto-increment for Application Source (no wrap after v10)

## [0.10.17] - 2025-09-01

- Added a new key `llm_settings.custom_model_id` to `datarobot_llm_blueprint` resource

## [0.10.16] - 2025-08-27

- Added a new `playground_type` key to `datarobot_playground` resource
- Added documentation for the DATAROBOT_TIMEOUT_MINUTES environment variable for deployments and other long-running operations

## [0.10.15] - 2025-08-26

### Changed

- Dropped validators for model names on LLM Blueprints

## [0.10.14] - 2025-08-13

### Added

- Added a new `additional_guard_config` field for GuardConfiguration structure.

## [0.10.13] - 2025-07-24

### Fixed

- Relaxes basic auth password length to 1 character

## [0.10.12] - 2025-07-18

### Added

- Added a parameter `docker_image_uri` for ExecutionEnvironmentResource to allow environment version creation from image URI

## [0.10.11] - 2025-07-15

### Fixed

- Moved OAuth provider resources to `api/v2`

## [0.10.10] - 2025-07-01

### Fixed

- Fixed OAuth resource such that if a Client ID changes, the resource should be replaced

## [0.10.9] - 2025-06-23

### Fixed

- Fixed test name conflicts in batch file tests and LLM blueprint tests that could cause CI failures due to duplicate resource names

## [0.10.8] - 2025-06-19

### Fixed

- Ensure PROMPT_COLUMN_NAME is correctly propagated to newly created Registered Model Versions

## [0.10.7] - 2025-06-16

### Added

- Added support for specifying the `resources` field when creating a Custom Application from another Custom Application.

## [0.10.6] - 2025-06-12

### Added

- Added ability to create Custom Applications consisting of 100+ files.

## [0.10.5] - 2025-06-10

### Added

- Added new resource for managing OAuth providers in DataRobot (11.1+). This resource allows you to create, read, update, and delete OAuth provider configurations.

## [0.10.4] - 2025-06-03

### Added

- Added AgenticWorkflow custom model target type

## [0.10.3] - 2025-06-02

### Removed

- Added back symlink support from revert

## [0.10.2] - 2025-06-02

### Removed

- Reverted a fix to allow uploading 100+ files due to issues with Pulumi bridge provider

## [0.10.1] - 2025-05-29

### Fixed

- Windows build does not have inodes, dropped cycle detection for symlinks

## [0.10.0] - 2025-05-29

### Added

- Added support for following symlinks for folders in custom models

## [v0.9.5] - 2025-05-20

### Fixed

- Fixed batch file uploads and deletions to avoid API limits by processing them in groups of 100.
- Fixed the DynamicPseudoType error happening w/ the pulumi client.

## [v0.9.4] - 2025-05-14

### Added

- Schedule support for the `CustomJob` resource.
- DeploymentRetrainingPolicy now supports `use_case_id` attribute setting.
- Password length validation in `basic_credential` resource.

### Fixed

- Fixed batch file uploads and deletions to avoid API limits by processing them in groups of 100.
- Fixed test naming convention to avoid conflicts with other test files.

## [v0.9.3] - 2025-04-23

### Fixed

- Fixed memory size overwrite issue in the Custom Model resource. Added a check to ensure that the memory size attribute is not set when the `resource_bundle_id` is set to a non-empty value. This prevents the memory size from being unintentionally overwritten when using resource bundles.

## v0.9.2

- Trigger new Execution Environment version on Docker Image changes

## [v0.9.1] - 2025-04-17

### Added

- Add `retraining_settings` to the Deployment resource.
- Add functionality to dynamic creation/delete folders when testing some resources, to prevent silly errors.

### Changed

- Flow of how environment variables are set in the provider.
- README.md, and DEVELOPMENT.md updated with a contributing information and some tips.
- Updated some resources to load environment variables from the provider instead of directly from the environment during resource initialization (applies only to tests, not the provider itself).

### Fixed

- Fix `notebook_resource` tests

## 0.8.19

- Fix Application Source panic

## 0.8.18

- Fix Application Source resource session affinity being set by default

## 0.8.17

- Add AzureCredentialResource

## 0.8.16

- Add requiresReplace to CustomModelLLMValidation attributes

## 0.8.15

- Update CustomModelLLMValidation resource attributes based on underlying API changes

## 0.8.14

- Fix version_name error on Registered Model From Leaderboard updates

## 0.8.13

- Trigger new Execution Environment version on Docker Context content changes

## 0.8.12

- Vector Database versioning
- Fix adding Use Case to entity idempotency issue

## 0.8.11

- Add more parameter validators for Enum parameters

## 0.8.10

- Set retraining_user_id when Retraining Policy has a schedule trigger

## 0.8.9

- Fix custom_model_llm_settings for LLM Blueprint resource

## 0.8.8

- Add allow_auto_stopping attribute to Custom Applications

## 0.8.7

- Fix bug in Custom Model guard updates, by making sure to update the Custom Model guards even if there are no new guard configs

## 0.8.6

- Fix Schedule conversion for Deployment feature cache settings

## 0.8.5

- Custom Model LLM Validation Resource

## 0.8.4

- Application Source from Template Resource

## 0.8.3

- Custom Metric resource

## 0.8.2

- Deployment feature cache settings

## 0.8.1

- Add batch_monitoring Deployment setting

## 0.8.0

- Notification Channel resource
- Notification Policy resource

## 0.7.6

- enable manual feature selection for Deployment drift tracking

## 0.7.5

- wait for Execution Environments to finish building

## 0.7.4

- add Resource Bundle for Deployments

## 0.7.3

- runtime_parameter_values for Deployments

## 0.7.0

- Custom Application from Environment resource

## 0.6.3

- Fix Application Source resource bug

## 0.6.2

- docker_image param for Execution Environment

## 0.6.0

- Application Source resources

## 0.5.4

- SAP Datasphere batch prediction type

## 0.5.3

- AWS Credential Resource

## 0.5.2

- Deployment Retraining Policy resource

## 0.5.1

- Custom Metric Job Resource
- Custom Metric From Job Resource

## 0.5.0

- Batch Prediction Job Definition Resource

## 0.4.8

- Custom Job Resource

## 0.4.7

- Dataset from Datasource Resource

## 0.4.6

- Add Datasource Resource

## 0.4.5

- Add Datastore Resource

## 0.4.4

- Add NeMo Info to Custom Model GuardrailsConfiguration

## 0.4.3

- Registered Model prompt

## 0.4.2

- Make tests more flexible

## 0.4.1

- Support DR endpoint with trailing slash

## 0.4.0

- Execution Environment Resource and Data Source

## 0.3.6

- add DATAROBOT_TRACE_CONTEXT env var for X-DataRobot-Api-Consumer-Trace header
- remove unnecessary Custom App replacements

## 0.3.5

- populate User-Agent Header for analytics tracing

## 0.3.4

- Paginate List API calls

## 0.3.3

- Block updating immutable Custom Model attributes if deployed

## 0.3.1

- Clean up integration tests

## 0.3.0

- Remove real-time from Deployment predictions settings
- Add Resource Bundles for Custom Models
- Refactor Custom Model resource settings to match Python SDK and API specs

## 0.2.7

- Make `description` Computed for Custom Model in order to fix phantom updates

## 0.2.6

- Link entities to Use Cases
- Increase test coverage

## 0.2.5

- Support other types of comparand in Custom Model Guard conditions
- Registered Model from Leaderboard resource

## 0.2.4

- Make sure `moderation-config.yaml` is preserved on Custom Model updates

## 0.2.3

- Throw error when Deployment fails instead of waiting indefinitely
- Fix runtime params not being set on Custom Model update files
- Don't hardcode base environment for Application Source

## 0.2.2

- Use API return value instead of state for Custom Model deployments count

## 0.2.1

- Fix Runtime Parameter updates for Application Source
- Require replace for Credential udpates
- Always create new version for Custom Model + App Source updates
- Fix type errors for Guard intervention comparand field

## 0.2.0

- CustomModel/App Source/Dataset/Credential -- trigger updates when file contents change

## 0.1.39

- GCP key string parameter for credentials
- Remove base_environment_name from Custom Model, use base_environment_id and base_environment_version_id instead
- Make targetType computed for Custom Model

## 0.1.38

FEATURES:

- Replace Application Source for Custom Applications
- Fix updates for deployed Custom Models
- Dataset from URL

## 0.1.37

FEATURES:

- Deployment settings
- Rename DATAROBOT_API_KEY to DATAROBOT_API_TOKEN

## 0.1.28

FEATURES:

- Support the remaining Prediction Environment settings
- Match Dataset parameter names with Python SDK
- Change Custom Model relative folder path to root

## 0.1.27

FEATURES:

- Support Dependency Builds for Custom Models

## 0.0.24

FEATURES:

- Support Faithfulness Guard with OpenAI credentials
- Add name to Registered Model version
- Support directories and relative file paths for Application Sources
- Support LLM Settings and Vector Database Settings for LLM Blueprints

## 0.0.23

FEATURES:

- Support directories and relative file paths for Custom Models

## 0.0.22

FEATURES:

- Fix Custom Model runtime parameter ordering

## 0.0.21

FEATURES:

- Add Custom Model training data and class labels

## 0.0.20

FEATURES:

- Fix phantom updates for Custom Model and API Token Credential resources
- Add `language` and `prediction_threshold` parameters to Custom Model resource
- Fix CodeQL security warning

## 0.0.19

FEATURES:

- Rename `chat_application` to `qa_application`
- Support other types of Runtime Parameters besides string (type conversion is handled internally).
- Abort Deployment create if an Error occurs
