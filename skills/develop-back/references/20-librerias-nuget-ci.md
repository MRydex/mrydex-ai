## 20. NuGet libraries, CI/CD and Docker

Own NuGet packages, Azure DevOps pipelines, an API Dockerfile and changing the update URL of a desktop app. Read when creating or touching a publishable package, a pipeline YAML, a `Dockerfile` or the updates feed.

Index: [20.1](#201-own-nuget-package) Own NuGet package ·
[20.2](#202-private-feed) Private feed ·
[20.3](#203-azure-devops-pipeline-yaml) Azure DevOps pipeline (YAML) ·
[20.4](#204-publishing-the-nuget-package) Publishing the NuGet package ·
[20.5](#205-environments-approvals-and-secrets) Environments, approvals and secrets ·
[20.6](#206-api-dockerfile) API Dockerfile ·
[20.7](#207-changing-the-update-url-of-a-desktop-app) Changing the update URL of a desktop app ·
[20.8](#208-checklist) Checklist ·
[20.9](#209-containers-and-kubernetes-hardening) Containers and Kubernetes: hardening ·
[20.10](#2010-the-pipeline-as-an-attack-surface) The pipeline as an attack surface.

**When it applies**: the repo publishes a NuGet package, or already has CI/CD pipelines or a `Dockerfile`; or the user asks for one. If the project does not use it, do not add it. If the repo already has its own form (for example one YAML per environment, or a single YAML with stages), **follow that one** (§13.5); what follows is the criterion when there is no precedent. For dependency analysis and SonarCloud as a security rule, see §11.2 and §11.4. It is high risk if it touches the deployment pipeline (§13.3).

### 20.1 Own NuGet package

```xml
<Project Sdk="Microsoft.NET.Sdk">
  <PropertyGroup>
    <TargetFramework>net10.0</TargetFramework>
    <PackageId>Corp.Extensions.Http</PackageId>
    <Description>Helpers de HttpClient para APIs de Corp.</Description>
    <Authors>Corp</Authors>
    <PackageReadmeFile>README.md</PackageReadmeFile>
    <!-- license: the one the repo already uses (PackageLicenseExpression / PackageLicenseFile) -->
    <RepositoryUrl>https://example.com/acme/extensions-http</RepositoryUrl>
    <GenerateDocumentationFile>true</GenerateDocumentationFile>
    <PublishRepositoryUrl>true</PublishRepositoryUrl>
    <EmbedUntrackedSources>true</EmbedUntrackedSources>
    <IncludeSymbols>true</IncludeSymbols>
    <SymbolPackageFormat>snupkg</SymbolPackageFormat>
    <ContinuousIntegrationBuild Condition="'$(TF_BUILD)' == 'true'">true</ContinuousIntegrationBuild>
  </PropertyGroup>

  <ItemGroup>
    <None Include="README.md" Pack="true" PackagePath="\" />
  </ItemGroup>
</Project>
```

- Unique `PackageId` with the company prefix (`Corp` is the placeholder from §0; in the repo, the real prefix). Complete `Description`, `Authors`, license and `README.md`.
- **Version from CI**, not written by hand in the `.csproj`: `dotnet pack -p:Version=$(Build.BuildNumber)` or `-p:PackageVersion=...`. SemVer (`MAJOR.MINOR.PATCH`); prerelease with a suffix (`1.4.0-beta.3`) outside the main branch.
- **Breaking change = major version** (§17.8 also applies to the public API of a library): removing or renaming a public type or member, changing a signature, raising the minimum TFM. An additive change is minor; a fix is a patch.
- `GenerateDocumentationFile` so the XML comments travel in the package and show in the IDE of whoever consumes it. Without that file, the IDE does not show the documentation.
- **SourceLink and deterministic build**: `PublishRepositoryUrl`, `EmbedUntrackedSources`, symbols (`snupkg`) and `ContinuousIntegrationBuild` in CI. They allow debugging the package by downloading the source code. With Azure Repos / GitHub repos SourceLink comes included in the SDK; do not add SourceLink packages by hand.
- Dependencies **of a published library** (not of an API or app, which pin versions, §11.1 point 8): the minimum ones, with a minimum version (lower bound), no closed ranges or wildcards; do not drag in `Microsoft.*` of a different major than the one the consumer already uses (§0, §12). A library does not reference the whole `Microsoft.AspNetCore.App` unless needed.
- Pack: `dotnet pack -c Release --no-build -o $(Build.ArtifactStagingDirectory)`. Test the package locally (folder feed) before publishing it.
- Secrets, connection strings or internal URLs **never** inside the package or the README (`.nupkg` files can be unzipped).

### 20.2 Private feed

```xml
<!-- nuget.config at the repo root -->
<?xml version="1.0" encoding="utf-8"?>
<configuration>
  <packageSources>
    <clear />
    <add key="nuget.org" value="https://api.nuget.org/v3/index.json" />
    <add key="corp" value="https://pkgs.example.com/corp/_packaging/corp/nuget/v3/index.json" />
  </packageSources>
</configuration>
```

- `nuget.config` **without credentials**: no user, no token, no `ClearTextPassword`. Only feed URLs.
- Local: the Azure Artifacts credential provider (`dotnet restore --interactive`) asks for the login. In CI: `NuGetAuthenticate@1` before the restore (§20.3).
- `<clear />` and explicit sources; with **`packageSourceMapping`** if there are several feeds, so that `Corp.*` packages only come from the private feed (mitigates dependency confusion, §11.4).
- **Build SDK: 10.0.405 or higher (10.0.116 in the 1xx band)**, in `global.json`, in the CI agent and in the `sdk` image (CVE-2026-136567, 08/12/2026, CVSS 7.5). With an earlier SDK (10.0.100 to 10.0.115, 10.0.2xx, 10.0.3xx, 10.0.400 to 10.0.404) the pattern comparison of `packageSourceMapping` depended on the culture and a package could be restored from a feed that the mapping does not allow. The 2xx and 3xx bands have no patch of their own: they move to 10.0.405. After upgrading: `dotnet nuget locals all --clear`, clear the CI package cache, restore and rebuild. If the SDK came with Visual Studio, update Visual Studio. It is a fix for the build machine: the production runtime is separate (§11.8).
- Lock file (versioned `packages.lock.json`) and `RestoreLockedMode` in CI, plus NuGet Audit with high and critical severity advisories as an error: `Directory.Build.props` block in §11.4.
- The agent does not read the user's `nuget.config` or tokens (§11.2): ask for the value if needed.

### 20.3 Azure DevOps pipeline (YAML)

```yaml
name: 1.0.$(Rev:r)   # build number SemVer X.Y.Z; used by pack (§20.1)

trigger:
  branches:
    include: [main]

pool:
  vmImage: ubuntu-latest

variables:
  buildConfiguration: Release

stages:
  - stage: Build
    jobs:
      - job: BuildAndTest
        steps:
          - task: UseDotNet@2
            inputs:
              packageType: sdk
              version: 10.0.x

          - task: NuGetAuthenticate@1

          - task: DotNetCoreCLI@2
            displayName: Restore
            inputs:
              command: restore
              projects: '**/*.sln*'
              feedsToUse: config
              nugetConfigPath: nuget.config

          - task: DotNetCoreCLI@2
            displayName: Build
            inputs:
              command: build
              projects: '**/*.sln*'
              arguments: '-c $(buildConfiguration) --no-restore'

          - task: DotNetCoreCLI@2
            displayName: Test
            inputs:
              command: test
              projects: '**/*UnitTest*.csproj'
              arguments: '-c $(buildConfiguration) --no-build --collect:"XPlat Code Coverage"'

          - task: DotNetCoreCLI@2
            displayName: Publish
            inputs:
              command: publish
              publishWebProjects: true
              arguments: '-c $(buildConfiguration) --no-build -o $(Build.ArtifactStagingDirectory)'
              zipAfterPublish: true

          - task: PublishPipelineArtifact@1
            inputs:
              targetPath: $(Build.ArtifactStagingDirectory)
              artifact: drop
```

- `UseDotNet@2` with the same major version as the `TargetFramework` (and as `global.json`, if it exists); no `latest` without a version.
- Order: restore → build `--no-restore` → test `--no-build` → publish `--no-build`. Each step reuses the previous one; nothing is compiled twice.
- **Coverage**: `--collect:"XPlat Code Coverage"` and publish the result with `PublishCodeCoverageResults@2` if the repo already shows it. No invented threshold; the one that exists in the repo is respected.
- **SonarCloud**: if the repo already has it, `SonarCloudPrepare` before the build, `SonarCloudAnalyze` after the test and `SonarCloudPublish`; with the quality gate as a merge condition (§11.2). Added only if the project already uses it.
  The SonarCloud tasks `@1` and `@2` no longer exist; since 07/12/2026 (extension 5.0.0) `@3` and `@4` are
  deprecated and are removed on 07/06/2027: a pipeline that uses them fails from that day. A new pipeline uses `@5` in
  the three tasks (`SonarCloudPrepare@5`, `SonarCloudAnalyze@5`, `SonarCloudPublish@5`, same major in all three), which
  bring SonarScanner for .NET 12.1 and require Azure Pipelines agent 3.232.1 or higher. Java: the one the task asks for
  (`@4` required `jdkversion: JAVA_HOME_21_X64`). A repo on `@3` or `@4` is reported with the removal date; upgrading it is another change.
- **A pipeline job that fails stops the deployment**: never `continueOnError: true` on build, test or analysis to "make it pass" (§13.7).
- Version of each task (`@2`, `@3`...): the one the repo already uses. Upgrading it is another change.

### 20.4 Publishing the NuGet package

```yaml
          - task: DotNetCoreCLI@2
            displayName: Pack
            inputs:
              command: pack
              packagesToPack: src/Corp.Extensions.Http/*.csproj
              configuration: $(buildConfiguration)
              nobuild: true
              versioningScheme: byBuildNumber   # requires a build number X.Y.Z (see `name:` above)

          # Push: in the job of the publish stage, not in BuildAndTest (§20.10)
          - task: DotNetCoreCLI@2
            displayName: Push
            condition: and(succeeded(), eq(variables['Build.SourceBranch'], 'refs/heads/main'))
            inputs:
              command: push
              packagesToPush: '$(Build.ArtifactStagingDirectory)/*.nupkg'
              nuGetFeedType: internal
              publishVstsFeed: 'corp/corp'
```

- Push only from the main branch (or from a release tag), never from feature branches.
- The example shows the two steps one after the other for brevity. `Pack` can stay in the job that compiles (it uses no
  credentials) and leave the `.nupkg` as an artifact. `Push` and `dotnet package stage push` go in the job of the
  publish stage, not in `BuildAndTest`: that job downloads the artifact and points `packagesToPush` at the path where it ended up.
  The job that tests must not have permission to publish to the feed or the nuget.org key (§20.10).
- A published version is **not overwritten or deleted**: it is corrected with a new version.
- **Public package on nuget.org: staged publishing** (since 17/11/2026; the private Azure Artifacts feed does not use
  it). The pipeline uploads to staging with a *staging-only* API key or Trusted Publishing (short-lived credentials), and
  the promotion is done by hand on the nuget.org website (2FA): there is no CLI command to promote, do not plan it in the
  pipeline. Staging expires if it is not promoted and the promotion of a group is not atomic. Staging is not a private
  feed: the package is tested with a local feed (§20.1). Requires .NET 11 RC2 SDK or higher:

  ```bash
  dotnet package stage push ./artifacts/Corp.Extensions.Http.1.4.0.nupkg \
    --source https://api.nuget.org/v3/index.json --api-key "$NUGET_STAGING_KEY" --group release-1-4
  ```

  `--api-key` passes the key as an argument: it contradicts §20.10. With Trusted Publishing that key is short-lived, and it is
  the preferred option. The key comes from a secret variable of the publish stage, never literal in the YAML.

### 20.5 Environments, approvals and secrets

- Stages per environment (`Dev` → `Test` → `Prod`) over the **same artifact**; it is promoted, not rebuilt.
- Each environment as an Azure DevOps `environment` with **approvals and checks** (Prod always with manual approval).

```yaml
  - stage: DeployProd
    dependsOn: DeployTest
    jobs:
      - deployment: Deploy
        environment: corp-prod       # with approval configured in the environment
        strategy:
          runOnce:
            deploy:
              steps:
                - download: current
                  artifact: drop
```

- If the repo already has **one YAML per environment**, follow it: do not unify without a request.
- **Secrets**: in *variable groups* (marked as secrets) or linked to Azure Key Vault; the service connection with minimum permissions. **Never** in the YAML, in `appsettings*.json` or in `nuget.config` (§8, §11.2). A secret is not printed in pipeline logs (`echo`, `--verbosity diagnostic`).
- Per-environment values (URLs, secret names) go in variables or in `appsettings.{Env}.json`; the sensitive value, in Key Vault (§8).
- Pipeline changes are high risk (§13.3): manual review before merging.
- Deploy to Prod of a high-risk change: the rollback is written down before approving. Which artifact is
  redeployed (the one from the previous run, with a retention that keeps it) and, if there was a database script,
  that the previous version works with the new schema ([15](./15-data-access-ef-core.md) §15.7: expand /
  contract) or which is the rollback script. Without that answer it is not approved.

### 20.6 API Dockerfile

```dockerfile
# syntax=docker/dockerfile:1
FROM mcr.microsoft.com/dotnet/sdk:10.0 AS build
WORKDIR /src
COPY nuget.config ./
COPY src/Corp.Api/Corp.Api.csproj src/Corp.Api/
COPY src/Corp.Application/Corp.Application.csproj src/Corp.Application/
RUN dotnet restore src/Corp.Api/Corp.Api.csproj
COPY . .
RUN dotnet publish src/Corp.Api/Corp.Api.csproj -c Release -o /app --no-restore

FROM mcr.microsoft.com/dotnet/aspnet:10.0 AS final
WORKDIR /app
COPY --from=build /app .
USER $APP_UID
ENV ASPNETCORE_HTTP_PORTS=8080
EXPOSE 8080
ENTRYPOINT ["dotnet", "Corp.Api.dll"]
```

- **Multi-stage**: `sdk` image to compile, `aspnet` to run. The final image carries neither the SDK nor the source code.
- Copy the `.csproj` files and run `restore` **before** copying the rest: it takes advantage of the layer cache.
- **Not root**: `USER $APP_UID` (.NET 8+ images ship the `app` user). No `USER root` or `--privileged`.
- Port: `ASPNETCORE_HTTP_PORTS=8080` (non-privileged port; 80 requires root). TLS is terminated by the proxy / ingress, not the image.
- No secrets in `ENV`, `ARG` or `COPY`: they are injected at run time (orchestrator variables, Key Vault). The copied `nuget.config` carries no credentials (§20.2); for a private feed, a build secret with `--mount=type=secret`.
- Image tag with a fixed major version (`10.0`), not `latest`; in Production, also by digest (§20.9).
- `ENTRYPOINT` in exec form (`["dotnet", "Corp.Api.dll"]`), with no shell or startup script that builds the command with variables: the shell form does not pass signals to the process and lets whatever comes in a variable be interpreted.
- **`.dockerignore`**: `bin/`, `obj/`, `.git/`, `.vs/`, `*.user`, `**/appsettings.Development.json`, `.env*`, `tests/`, agent files (`.claude/`, `graphify-out/`, `tasks/`, §13.9). It avoids leaking secrets and speeds up the build.
- Health check through `HEALTHCHECK` or the orchestrator against `Echo/HealthCheck` (§11.3).

### 20.7 Changing the update URL of a desktop app

**When it applies**: a desktop app with automatic updates (Velopack, Squirrel, ClickOnce, Sparkle or its own updater) reads the feed URL from its own configuration, and that URL changes: new server, another domain, another path or the current feed is being retired. It does not apply to a web API or a NuGet package. Before proposing it, confirm in the code where the URL comes from: a config file installed with the app, an environment variable, an argument, the registry.

Installed apps only know the old URL: if the old feed disappears first, they are left without updates and have to be reinstalled by hand. To avoid that, a **bridge version**:

1. Publish a new version **on the old feed**, with the **new URL** in its configuration. It works only if the config travels with the app and every update replaces it; if the URL lives outside the app folder (registry, user file), the bridge version has to migrate it at startup.
2. Each machine updates from the old feed and, from that version on, looks at the new one. The new feed must already have that version or a higher one, so that it does not offer it as "new" or perform a downgrade.
3. Keep the old feed for weeks, not days: machines that are off, on leave or without network only update when they come back.
4. Retire it only then. If the updater records which version each client requests, use that data to decide.

Alternatives, if it is not possible to publish on the old feed or some machines are left behind:

- **Make the old URL point to the new one**: DNS (CNAME) or HTTP 301/302 redirect on the old server. It does not touch the app; verify that the updater follows redirects (they are not followed from `https` to `http`).
- **Per-machine override**, if the app supports it (environment variable, argument, GPO): rescues machines without reinstalling. If it does not exist, it is worth adding it in the bridge version.
- **Prevent it**: use a name of your own that is stable from the start (`actualizaciones.<domain>`), even if the server behind it changes.

It is high risk (§13.3): a mistake leaves all machines without updates. Test the bridge version on a machine with the previous version installed before publishing it.

### 20.8 Checklist

- [ ] Package: `PackageId`, version from CI (SemVer), README, XML docs, SourceLink; breaking change ⇒ major.
- [ ] `nuget.config` without credentials; `NuGetAuthenticate@1` in CI; `packageSourceMapping` if there are several feeds; SDK at 10.0.405 (10.0.116 in the 1xx band) or higher.
- [ ] Versioned lock file and locked mode in CI; NuGet Audit not turned off or suppressed without justification (§11.4).
- [ ] Package on nuget.org: *staging-only* key in the pipeline and manual promotion (§20.4).
- [ ] Pipeline: `UseDotNet@2` with the TFM version, restore → build → test → publish with `--no-restore` / `--no-build`.
- [ ] Coverage and SonarCloud only if the repo already uses them; no `continueOnError` to cover up failures.
- [ ] Same artifact per environment, approvals in Prod, secrets in a variable group or Key Vault.
- [ ] An existing one-YAML-per-environment layout is respected.
- [ ] Multi-stage Dockerfile, `USER $APP_UID`, `ASPNETCORE_HTTP_PORTS`, `.dockerignore`, no secrets in the image.
- [ ] Container: supported base image, by digest, scanned; no `--privileged`, capabilities, host network or `docker.sock`; with memory limits (§20.9).
- [ ] Kubernetes: `runAsNonRoot`, no privilege escalation, read-only filesystem, capabilities in `drop: ALL`, no service account token mounted except in the pod that uses the Kubernetes API (with a minimal `Role`), secrets from a store, deny-by-default `NetworkPolicy` (§20.9).
- [ ] Pipeline: branches protected with PR and reviewer, fork builds without secrets, tasks pinned to a version, one service connection per environment with minimum permissions, agents with no state between jobs, scanning of dependencies, secrets and image (§20.10).
- [ ] Desktop app that changes the update URL: bridge version published on the old feed with the new URL, and old feed kept alive until the stragglers update (§20.7).

### 20.9 Containers and Kubernetes: hardening

**Applies only if the repo deploys with containers.** In a repo that deploys to IIS, a `Dockerfile` or a manifest is not
added. A compromise in one layer (app, container, node, container runtime, host) is used to escalate to
the next: each rule cuts one of those jumps.

**Image** (adds to §20.6):

- Base with current support and by digest in Production (`mcr.microsoft.com/dotnet/aspnet:10.0@sha256:...`): a tag can
  be moved. It is rebuilt and redeployed with every runtime or base image patch (§11.8).
- The minimum inside: no SDK, extra shell, `curl`, database clients or diagnostic tools in the final image.
- Layers are not erased: a secret copied in one step and deleted in the next is still in the image
  (`docker history`). Use `--mount=type=secret` (§20.6) and, if it was already published, rotate the secret.
- Scan the built image before publishing it (`trivy image <image>` or the registry scanner). Critical or
  high with a fix available blocks, just like the package audit (§11.4). With no scanner available, say so.
  If the pipeline already uses Trivy, it is pinned by commit SHA or by digest (§11.6).
- Only from your own registry or the vendor's official one. An image from an unknown user is untrusted code
  (§11.4).

**How it runs** (`docker run`, `docker-compose`, manifest):

- Never `--privileged`, `--cap-add`, `--network host`, `--pid host` or mounting `/var/run/docker.sock`: the Docker
  socket is root on the host.
- No host volumes except the data the app persists, and that one without extra permissions.
- With CPU and memory limits: without them, a request that exhausts memory takes down the host and not just the container.

**Kubernetes manifest** (Deployment, Helm chart):

```yaml
spec:
  automountServiceAccountToken: false      # the app does not talk to the Kubernetes API
  containers:
    - name: api
      image: registry.example.com/corp-api@sha256:...
      securityContext:
        runAsNonRoot: true
        allowPrivilegeEscalation: false
        readOnlyRootFilesystem: true
        capabilities: { drop: ["ALL"] }
        seccompProfile: { type: RuntimeDefault }
      resources:
        requests: { cpu: 100m, memory: 256Mi }
        limits: { memory: 512Mi }
      volumeMounts:
        - { name: tmp, mountPath: /tmp }     # the only writable one
  volumes:
    - { name: tmp, emptyDir: {} }
```

- `readOnlyRootFilesystem: true` with `/tmp` in an `emptyDir`. If the app does not start, mount the folder it needs
  to write to; the option is not removed.
- No `privileged: true`, `hostNetwork`, `hostPID`, `hostIPC` or `hostPath`.
- A service account of its own per app, with no permissions. If the app needs the Kubernetes API, a namespace `Role` with
  the exact verbs and resources: never `cluster-admin` or wildcards (`*`). Only in that case is the token mounted
  (`automountServiceAccountToken: true` in that pod, not in the service account or in the whole namespace).
- Secrets: from a store (Key Vault with the CSI driver, or the operator the cluster already uses), mounted as a
  file. Not in the manifest, in a `ConfigMap`, in the versioned `values.yaml` or in the image. A base64 `Secret`
  inside the repo is a plain-text secret.
- `NetworkPolicy` that denies by default and opens only the ingress entry and the egress to what the app uses
  (database, services): it is what stops lateral movement between pods.
- Separate liveness and readiness probes (§10.1).
- Namespace per app or per environment; never `default`.
- Version of Kubernetes and its components: it belongs to whoever administers the cluster. If the repo declares it, it goes into the
  live CVE lookup (§11.4, §11.9); if not, "not verifiable from the repo".
- The agent does not run `kubectl apply`, `helm upgrade` or anything against a cluster without an explicit request, and never against
  Production (§13.3).
### 20.10 The pipeline as an attack surface

The pipeline runs code on its own, with permissions and secrets: a PR or a push is an entry point. A change to the pipeline
YAML is reviewed like Production code (§20.5, high risk).

- **Protected branches**: `main` and the release branches with no direct push or force-push, with a mandatory PR and at least one
  reviewer other than the author (§11.4). The PR build is a required check.
- **Untrusted PR** (fork, external contributor): its build runs without secrets and without service connections.
  In Azure DevOps the option to give secrets to fork builds stays off. In GitHub Actions, no
  `pull_request_target` that checks out the PR code, and with minimal `permissions:` per workflow. The build of
  a fork PR does not publish artifacts.
- **The approval is valid for the last push**: a force-push after approval asks for review again (GitHub:
  "Require approval of the most recent reviewable push"; Azure DevOps: in the reviewers policy, "When new
  changes are pushed" with "Reset all approval votes"). When reviewing, look at the PR timeline (`force-pushed`),
  not just the final diff, and open an added line that looks empty (PolinRider campaign in PRs, Nov 2026).
- **AI agent in the pipeline** (issue triage, PR review, any job that is passed outside text): every
  trigger that an outsider can activate (issue opened or reopened, comment, fork PR) goes through the same
  author filter. The job that analyzes is read-only: no secrets, no shell tools, no mode without
  approval (`--yolo`, `bypassPermissions`), no `id-token: write` and with the checkout without stored credentials
  (`persist-credentials: false` in GitHub Actions; in Azure DevOps, without `persistCredentials: true`). The write
  (labeling, commenting) goes in another job, which accepts only values from a closed list (CVE-2026-85259: a public
  issue executed code in the Gemini CLI triage workflow).

  ```yaml
  # DON'T: the issue of a stranger reaches an agent with a shell and with the token in .git/config
  on: { issues: { types: [opened, reopened] } }
  jobs:
    triage:
      permissions: { issues: write, id-token: write }
      steps:
        - uses: actions/checkout@v5

  # DO: analyze without permissions; write in another job, with the output validated
  jobs:
    analyze:
      permissions: { contents: read }
      steps:
        - uses: actions/checkout@<commit-sha>
          with: { persist-credentials: false }
        # agent without shell or secrets; its output is left as an artifact
    label:
      needs: analyze
      permissions: { issues: write }
      # reads the artifact and accepts only labels from a fixed list
  ```

- **What it can run**: tasks and actions pinned to a version (in GitHub Actions, to the commit SHA, not to a tag).
  No `curl ... | bash` or scripts downloaded on the spot; a pipeline script lives in the repo and goes through a PR.
- **Least privilege**: one service connection per environment, limited to the resource it deploys and authorized for that
  pipeline, not "for all pipelines". The job token only with what it uses. Production, with approval (§20.5).
- **Agents**: hosted by the provider (ephemeral, one per job) or self-hosted ones that keep no state between jobs
  (`workspace: clean: all`), with no administrator permissions, with no access to networks the build does not need and without
  being shared with projects of a different trust level. A persistent self-hosted agent that builds someone else's PR is compromised
  for the next job.
- **Secrets** (adds to §20.5): only in the stage that uses them; never as a command-line argument, in an `echo`
  or in an artifact. A secret that showed up in a log is rotated; deleting the log is not enough.
- **Release secrets** (signing key, publishing token): the job that builds and tests does not see them. Any code
  that runs in that job inherits its secrets without touching the YAML (a `[ModuleInitializer]` in a test file, an MSBuild
  target). That code can exfiltrate them through a commit to a new branch, an artifact or the log, so
  blocking egress does not stop it (Fivetran, 08 and 09/12/2026, StepSecurity analysis: a Go `init()` in a test
  file). Release secrets go in the publish stage, which runs only from a tag or a protected branch
  and with the approval of §20.5. A machine account with a long-lived token is replaced by an
  identity with a short-lived token. In a pipeline that already exists, what does not comply is reported and proposed: it is not
  restructured without a request.
- **Scanning in the pipeline**: dependencies (`dotnet list package --vulnerable --include-transitive`, NuGet Audit with
  `NU1903` / `NU1904` as an error, §11.4), static analysis (the one the repo already uses, §20.3), secrets
  (`implementing-secret-scanning-with-gitleaks`) and the image (§20.9). Dynamic analysis against your own environment, on
  request. No `continueOnError` to cover them up.
- **Artifacts**: build once and promote the same one (§20.5). Signed NuGet package if the feed requires it
  (`dotnet nuget sign`); signed image deployed by digest; SBOM (§11.9) published as a build artifact. What
  is deployed comes out of the pipeline, never from a development machine.
- New tools (scanner, signing) are proposed: they are not added to the pipeline without a request.
