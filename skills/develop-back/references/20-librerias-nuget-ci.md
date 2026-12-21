## 20. Librerías NuGet, CI/CD y Docker

Paquetes NuGet propios, pipelines de Azure DevOps, Dockerfile de una API y cambio de la URL de actualizaciones de una app de escritorio. Leer al crear o tocar un paquete publicable, un YAML de pipeline, un `Dockerfile` o el feed de actualizaciones.

Índice: [20.1](#201-paquete-nuget-propio) Paquete NuGet propio ·
[20.2](#202-feed-privado) Feed privado ·
[20.3](#203-pipeline-de-azure-devops-yaml) Pipeline de Azure DevOps (YAML) ·
[20.4](#204-publicar-el-paquete-nuget) Publicar el paquete NuGet ·
[20.5](#205-ambientes-aprobaciones-y-secretos) Ambientes, aprobaciones y secretos ·
[20.6](#206-dockerfile-de-una-api) Dockerfile de una API ·
[20.7](#207-cambiar-la-url-de-actualizaciones-de-una-app-de-escritorio) Cambiar la URL de actualizaciones de una app de escritorio ·
[20.8](#208-checklist) Checklist ·
[20.9](#209-contenedores-y-kubernetes-endurecimiento) Contenedores y Kubernetes: endurecimiento ·
[20.10](#2010-el-pipeline-como-superficie-de-ataque) El pipeline como superficie de ataque.

**Cuándo aplica**: el repo publica un paquete NuGet, o ya tiene pipelines de CI/CD o un `Dockerfile`; o el usuario pide alguno. Si el proyecto no lo usa, no lo agregues. Si el repo ya tiene su forma (por ejemplo un YAML por ambiente, o un solo YAML con stages), **se sigue esa** (§13.5); lo de abajo es el criterio cuando no hay precedente. Para el análisis de dependencias y SonarCloud como regla de seguridad, ver §11.2 y §11.4. Es riesgo alto si toca el pipeline de despliegue (§13.3).

### 20.1 Paquete NuGet propio

```xml
<Project Sdk="Microsoft.NET.Sdk">
  <PropertyGroup>
    <TargetFramework>net10.0</TargetFramework>
    <PackageId>Corp.Extensions.Http</PackageId>
    <Description>Helpers de HttpClient para APIs de Corp.</Description>
    <Authors>Corp</Authors>
    <PackageReadmeFile>README.md</PackageReadmeFile>
    <!-- licencia: la que ya use el repo (PackageLicenseExpression / PackageLicenseFile) -->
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

- `PackageId` único y con el prefijo de la empresa (`Corp` es el placeholder de §0; en el repo, el prefijo real). `Description`, `Authors`, licencia y `README.md` completos.
- **Versión desde CI**, no escrita a mano en el `.csproj`: `dotnet pack -p:Version=$(Build.BuildNumber)` o `-p:PackageVersion=...`. SemVer (`MAJOR.MINOR.PATCH`); prerelease con sufijo (`1.4.0-beta.3`) fuera de la rama principal.
- **Breaking change = versión mayor** (§17.8 vale también para la API pública de una librería): quitar o renombrar un tipo o miembro público, cambiar una firma, subir el TFM mínimo. Un cambio aditivo es menor; un fix es parche.
- `GenerateDocumentationFile` para que los comentarios XML viajen en el paquete y se vean en el IDE de quien lo consume. Sin ese archivo, el IDE no muestra la documentación.
- **SourceLink y build determinístico**: `PublishRepositoryUrl`, `EmbedUntrackedSources`, símbolos (`snupkg`) y `ContinuousIntegrationBuild` en CI. Permiten depurar el paquete bajando el código fuente. Con repos Azure Repos / GitHub el SourceLink viene incluido en el SDK; no agregues paquetes de SourceLink a mano.
- Dependencias **de una librería publicada** (no de una API o app, que fijan versión, §11.1 punto 8): las mínimas, con versión mínima (límite inferior), sin rangos cerrados ni comodines; no arrastrar `Microsoft.*` de un mayor distinto al que el consumidor ya usa (§0, §12). Una librería no referencia `Microsoft.AspNetCore.App` completo si no hace falta.
- Empaquetar: `dotnet pack -c Release --no-build -o $(Build.ArtifactStagingDirectory)`. Probar el paquete localmente (feed de carpeta) antes de publicarlo.
- Secretos, connection strings o URLs internas **nunca** dentro del paquete ni del README (los `.nupkg` se pueden descomprimir).

### 20.2 Feed privado

```xml
<!-- nuget.config en la raíz del repo -->
<?xml version="1.0" encoding="utf-8"?>
<configuration>
  <packageSources>
    <clear />
    <add key="nuget.org" value="https://api.nuget.org/v3/index.json" />
    <add key="corp" value="https://pkgs.example.com/corp/_packaging/corp/nuget/v3/index.json" />
  </packageSources>
</configuration>
```

- `nuget.config` **sin credenciales**: ni usuario, ni token, ni `ClearTextPassword`. Solo URLs de feeds.
- Local: el credential provider de Azure Artifacts (`dotnet restore --interactive`) pide el login. En CI: `NuGetAuthenticate@1` antes del restore (§20.3).
- `<clear />` y fuentes explícitas; con **`packageSourceMapping`** si hay varios feeds, para que los paquetes `Corp.*` solo salgan del feed privado (mitiga dependency confusion, §11.4).
- **SDK del build: 10.0.405 o superior (10.0.116 en la banda 1xx)**, en `global.json`, en el agente de CI y en la imagen `sdk` (CVE-2026-136567, 08/12/2026, CVSS 7.5). Con un SDK anterior (10.0.100 a 10.0.115, 10.0.2xx, 10.0.3xx, 10.0.400 a 10.0.404) la comparación de patrones de `packageSourceMapping` dependía de la cultura y un paquete podía restaurarse desde un feed que el mapeo no permite. Las bandas 2xx y 3xx no tienen parche propio: pasan a 10.0.405. Después de subir: `dotnet nuget locals all --clear`, limpiar la cache de paquetes del CI, restore y rebuild. Si el SDK vino con Visual Studio, se actualiza Visual Studio. Es un arreglo de la máquina de build: el runtime de producción es aparte (§11.8).
- Lock file (`packages.lock.json` versionado) y `RestoreLockedMode` en CI, más NuGet Audit con los avisos de severidad alta y crítica como error: bloque de `Directory.Build.props` en §11.4.
- El agente no lee `nuget.config` de usuario ni tokens (§11.2): pedí el valor si hace falta.

### 20.3 Pipeline de Azure DevOps (YAML)

```yaml
name: 1.0.$(Rev:r)   # build number SemVer X.Y.Z; lo usa el pack (§20.1)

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

- `UseDotNet@2` con la misma versión mayor que el `TargetFramework` (y que `global.json`, si existe); sin `latest` sin versión.
- Orden: restore → build `--no-restore` → test `--no-build` → publish `--no-build`. Cada paso reutiliza el anterior; no se compila dos veces.
- **Cobertura**: `--collect:"XPlat Code Coverage"` y publicar el resultado con `PublishCodeCoverageResults@2` si el repo ya lo muestra. Sin umbral inventado; el que exista en el repo se respeta.
- **SonarCloud**: si el repo ya lo tiene, `SonarCloudPrepare` antes del build, `SonarCloudAnalyze` después del test y `SonarCloudPublish`; con el quality gate como condición de merge (§11.2). Se agrega solo si el proyecto ya lo usa.
  Las tareas de SonarCloud `@1` y `@2` ya no existen; desde el 07/12/2026 (extensión 5.0.0) `@3` y `@4` están
  deprecadas y se quitan el 07/06/2027: un pipeline que las use falla desde ese día. Un pipeline nuevo usa `@5` en las
  tres tareas (`SonarCloudPrepare@5`, `SonarCloudAnalyze@5`, `SonarCloudPublish@5`, misma mayor en las tres), que traen
  SonarScanner for .NET 12.1 y piden agente de Azure Pipelines 3.232.1 o superior. Java: el que pida la tarea (`@4`
  exigía `jdkversion: JAVA_HOME_21_X64`). Un repo en `@3` o `@4` se reporta con la fecha de baja; subirla es otro cambio.
- **Un job de pipeline que falla corta el despliegue**: nunca `continueOnError: true` en build, test o análisis para "que pase" (§13.7).
- Versión de cada tarea (`@2`, `@3`...): la que el repo ya usa. Subirla es otro cambio.

### 20.4 Publicar el paquete NuGet

```yaml
          - task: DotNetCoreCLI@2
            displayName: Pack
            inputs:
              command: pack
              packagesToPack: src/Corp.Extensions.Http/*.csproj
              configuration: $(buildConfiguration)
              nobuild: true
              versioningScheme: byBuildNumber   # exige un build number X.Y.Z (ver `name:` arriba)

          # Push: en el job del stage de publicación, no en BuildAndTest (§20.10)
          - task: DotNetCoreCLI@2
            displayName: Push
            condition: and(succeeded(), eq(variables['Build.SourceBranch'], 'refs/heads/main'))
            inputs:
              command: push
              packagesToPush: '$(Build.ArtifactStagingDirectory)/*.nupkg'
              nuGetFeedType: internal
              publishVstsFeed: 'corp/corp'
```

- El push solo desde la rama principal (o desde un tag de release), nunca desde ramas de feature.
- El ejemplo muestra los dos pasos seguidos para abreviar. `Pack` puede quedar en el job que compila (no usa
  credenciales) y dejar el `.nupkg` como artefacto. `Push` y `dotnet package stage push` van en el job del stage
  de publicación, no en `BuildAndTest`: ese job baja el artefacto y apunta `packagesToPush` a la ruta donde quedó.
  El job que prueba no debe tener permiso de publicar en el feed ni la clave de nuget.org (§20.10).
- Una versión publicada **no se sobrescribe ni se borra**: se corrige con una versión nueva.
- **Paquete público en nuget.org: staged publishing** (desde el 17/11/2026; el feed privado de Azure Artifacts no lo
  usa). El pipeline sube a staging con una clave API *staging-only* o Trusted Publishing (credenciales cortas), y la
  promoción se hace a mano en la web de nuget.org (2FA): no existe comando CLI para promover, no planearlo en el
  pipeline. El staging expira si no se promueve y la promoción de un grupo no es atómica. Staging no es un feed
  privado: el paquete se prueba con un feed local (§20.1). Requiere SDK .NET 11 RC2 o superior:

  ```bash
  dotnet package stage push ./artifacts/Corp.Extensions.Http.1.4.0.nupkg \
    --source https://api.nuget.org/v3/index.json --api-key "$NUGET_STAGING_KEY" --group release-1-4
  ```

  `--api-key` pasa la clave como argumento: contradice §20.10. Con Trusted Publishing esa clave es de vida corta, y es
  la opción preferida. La clave sale de una variable secreta del stage de publicación, nunca literal en el YAML.

### 20.5 Ambientes, aprobaciones y secretos

- Stages por ambiente (`Dev` → `Test` → `Prod`) sobre el **mismo artefacto**; se promueve, no se reconstruye.
- Cada ambiente como `environment` de Azure DevOps con **aprobaciones y checks** (Prod siempre con aprobación manual).

```yaml
  - stage: DeployProd
    dependsOn: DeployTest
    jobs:
      - deployment: Deploy
        environment: corp-prod       # con aprobación configurada en el environment
        strategy:
          runOnce:
            deploy:
              steps:
                - download: current
                  artifact: drop
```

- Si el repo ya tiene **un YAML por ambiente**, seguilo: no unifiques sin pedido.
- **Secretos**: en *variable groups* (marcados como secretos) o enlazados a Azure Key Vault; la service connection con permisos mínimos. **Nunca** en el YAML, en `appsettings*.json` ni en `nuget.config` (§8, §11.2). Un secreto no se imprime en logs del pipeline (`echo`, `--verbosity diagnostic`).
- Los valores por ambiente (URLs, nombres de secretos) van en variables o en `appsettings.{Env}.json`; el valor sensible, en Key Vault (§8).
- Cambios de pipeline son de riesgo alto (§13.3): revisión manual antes de mergear.
- Deploy a Prod de un cambio de riesgo alto: la vuelta atrás está escrita antes de aprobar. Qué artefacto se
  vuelve a desplegar (el de la corrida anterior, con una retención que lo conserve) y, si hubo script de base,
  que la versión anterior funciona con el esquema nuevo ([15](./15-data-access-ef-core.md) §15.7: expandir /
  contraer) o cuál es el script de vuelta. Sin esa respuesta no se aprueba.

### 20.6 Dockerfile de una API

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

- **Multi-stage**: imagen `sdk` para compilar, `aspnet` para correr. La imagen final no lleva el SDK ni el código fuente.
- Copiar los `.csproj` y hacer `restore` **antes** de copiar el resto: aprovecha la caché de capas.
- **No root**: `USER $APP_UID` (las imágenes de .NET 8+ traen el usuario `app`). Sin `USER root` ni `--privileged`.
- Puerto: `ASPNETCORE_HTTP_PORTS=8080` (puerto no privilegiado; el 80 requiere root). TLS lo termina el proxy / ingress, no la imagen.
- Sin secretos en `ENV`, `ARG` ni en `COPY`: se inyectan al correr (variables del orquestador, Key Vault). El `nuget.config` copiado no lleva credenciales (§20.2); para un feed privado, secreto de build con `--mount=type=secret`.
- Tag de imagen con versión mayor fija (`10.0`), no `latest`; en Producción, además, por digest (§20.9).
- `ENTRYPOINT` en forma exec (`["dotnet", "Corp.Api.dll"]`), sin shell ni script de arranque que arme el comando con variables: la forma shell no pasa las señales al proceso y deja interpretar lo que venga en una variable.
- **`.dockerignore`**: `bin/`, `obj/`, `.git/`, `.vs/`, `*.user`, `**/appsettings.Development.json`, `.env*`, `tests/`, archivos de agentes (`.claude/`, `graphify-out/`, `tasks/`, §13.9). Evita filtrar secretos y acelera el build.
- Health check por `HEALTHCHECK` o del orquestador contra `Echo/HealthCheck` (§11.3).

### 20.7 Cambiar la URL de actualizaciones de una app de escritorio

**Cuándo aplica**: una app de escritorio con actualización automática (Velopack, Squirrel, ClickOnce, Sparkle o un updater propio) lee la URL del feed de su propia configuración, y esa URL cambia: servidor nuevo, otro dominio, otra ruta o se da de baja el feed actual. No aplica a una API web ni a un paquete NuGet. Antes de proponerlo, confirmar en el código de dónde sale la URL: archivo de config instalado con la app, variable de entorno, argumento, registro.

Las apps instaladas solo conocen la URL vieja: si el feed viejo desaparece primero, quedan sin actualizaciones y hay que reinstalarlas a mano. Para evitarlo, una **versión puente**:

1. Publicar una versión nueva **en el feed viejo**, con la **URL nueva** en su configuración. Sirve solo si la config viaja con la app y la reemplaza cada actualización; si la URL vive fuera de la carpeta de la app (registro, archivo de usuario), la versión puente tiene que migrarla al arrancar.
2. Cada equipo se actualiza desde el feed viejo y, desde esa versión, busca en el nuevo. El feed nuevo ya tiene que tener esa versión o una mayor, para que no la ofrezca como "nueva" ni haga un downgrade.
3. Mantener el feed viejo semanas, no días: los equipos apagados, de licencia o sin red se actualizan recién cuando vuelven.
4. Darlo de baja recién entonces. Si el updater registra qué versión pide cada cliente, usar ese dato para decidir.

Alternativas, si no se puede publicar en el feed viejo o quedan equipos rezagados:

- **Que la URL vieja apunte a la nueva**: DNS (CNAME) o redirección HTTP 301/302 en el servidor viejo. No toca la app; verificar que el updater siga redirecciones (de `https` a `http` no se siguen).
- **Override por equipo**, si la app lo soporta (variable de entorno, argumento, GPO): rescata equipos sin reinstalar. Si no existe, conviene agregarlo en la versión puente.
- **Prevenirlo**: usar desde el principio un nombre propio y estable (`actualizaciones.<dominio>`), aunque cambie el servidor de atrás.

Es riesgo alto (§13.3): un error deja a todos los equipos sin actualizaciones. Probar la versión puente en un equipo con la versión anterior instalada antes de publicarla.

### 20.8 Checklist

- [ ] Paquete: `PackageId`, versión desde CI (SemVer), README, XML docs, SourceLink; breaking change ⇒ mayor.
- [ ] `nuget.config` sin credenciales; `NuGetAuthenticate@1` en CI; `packageSourceMapping` si hay varios feeds; SDK en 10.0.405 (10.0.116 en la banda 1xx) o superior.
- [ ] Lock file versionado y modo bloqueado en CI; NuGet Audit sin apagar ni suprimir sin justificar (§11.4).
- [ ] Paquete en nuget.org: clave *staging-only* en el pipeline y promoción manual (§20.4).
- [ ] Pipeline: `UseDotNet@2` con la versión del TFM, restore → build → test → publish con `--no-restore` / `--no-build`.
- [ ] Cobertura y SonarCloud solo si el repo ya los usa; sin `continueOnError` para tapar fallas.
- [ ] Mismo artefacto por ambiente, aprobaciones en Prod, secretos en variable group o Key Vault.
- [ ] Un YAML por ambiente existente se respeta.
- [ ] Dockerfile multi-stage, `USER $APP_UID`, `ASPNETCORE_HTTP_PORTS`, `.dockerignore`, sin secretos en la imagen.
- [ ] Contenedor: imagen base con soporte y por digest, escaneada; sin `--privileged`, capabilities, red del host ni `docker.sock`; con límites de memoria (§20.9).
- [ ] Kubernetes: `runAsNonRoot`, sin escalada de privilegios, filesystem de solo lectura, capabilities en `drop: ALL`, sin token de service account montado salvo en el pod que usa la API de Kubernetes (con un `Role` mínimo), secretos desde un almacén, `NetworkPolicy` que niega por defecto (§20.9).
- [ ] Pipeline: ramas protegidas con PR y revisor, builds de forks sin secretos, tareas fijadas a versión, service connection por ambiente con permisos mínimos, agentes sin estado entre jobs, escaneo de dependencias, secretos e imagen (§20.10).
- [ ] App de escritorio que cambia la URL de actualizaciones: versión puente publicada en el feed viejo con la URL nueva, y feed viejo vivo hasta que se actualicen los rezagados (§20.7).

### 20.9 Contenedores y Kubernetes: endurecimiento

**Aplica solo si el repo despliega con contenedores.** En un repo que despliega en IIS no se agrega un `Dockerfile` ni
un manifiesto. Un compromiso en una capa (app, contenedor, nodo, runtime de contenedores, host) sirve para escalar a
la siguiente: cada regla corta uno de esos saltos.

**Imagen** (suma a §20.6):

- Base con soporte vigente y por digest en Producción (`mcr.microsoft.com/dotnet/aspnet:10.0@sha256:...`): un tag se
  puede mover. Se reconstruye y se redespliega con cada parche del runtime o de la imagen base (§11.8).
- Lo mínimo adentro: sin SDK, shell de más, `curl`, clientes de base ni herramientas de diagnóstico en la imagen final.
- Las capas no se borran: un secreto copiado en un paso y eliminado en el siguiente sigue en la imagen
  (`docker history`). Se usa `--mount=type=secret` (§20.6) y, si ya se publicó, se rota el secreto.
- Escaneo de la imagen construida antes de publicarla (`trivy image <imagen>` o el escáner del registro). Crítico o
  alto con fix disponible bloquea, igual que la auditoría de paquetes (§11.4). Sin escáner disponible, se dice.
  Si el pipeline ya usa Trivy, va fijado por commit SHA o por digest (§11.6).
- Solo del registro propio o del oficial del fabricante. Una imagen de un usuario desconocido es código no confiable
  (§11.4).

**Cómo corre** (`docker run`, `docker-compose`, manifiesto):

- Nunca `--privileged`, `--cap-add`, `--network host`, `--pid host` ni montar `/var/run/docker.sock`: el socket de
  Docker es root en el host.
- Sin volúmenes del host salvo el dato que la app persiste, y ese sin permisos de más.
- Con límites de CPU y memoria: sin ellos, un pedido que agota memoria tira al host y no solo al contenedor.

**Manifiesto de Kubernetes** (Deployment, Helm chart):

```yaml
spec:
  automountServiceAccountToken: false      # la app no habla con la API de Kubernetes
  containers:
    - name: api
      image: registro.propio/corp-api@sha256:...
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
        - { name: tmp, mountPath: /tmp }     # lo único escribible
  volumes:
    - { name: tmp, emptyDir: {} }
```

- `readOnlyRootFilesystem: true` con `/tmp` en un `emptyDir`. Si la app no arranca, se monta la carpeta que necesita
  escribir; no se quita la opción.
- Sin `privileged: true`, `hostNetwork`, `hostPID`, `hostIPC` ni `hostPath`.
- Service account propia por app, sin permisos. Si la app necesita la API de Kubernetes, un `Role` del namespace con
  los verbos y recursos exactos: nunca `cluster-admin` ni comodines (`*`). Solo en ese caso el token se monta
  (`automountServiceAccountToken: true` en ese pod, no en la service account ni en todo el namespace).
- Secretos: desde un almacén (Key Vault con el driver CSI, o el operador que ya use el clúster), montados como
  archivo. No en el manifiesto, en un `ConfigMap`, en el `values.yaml` versionado ni en la imagen. Un `Secret` en
  base64 dentro del repo es un secreto en texto plano.
- `NetworkPolicy` que niega por defecto y abre solo la entrada desde el ingress y la salida hacia lo que la app usa
  (base, servicios): es lo que frena el movimiento lateral entre pods.
- Sondas separadas de vida y de disponibilidad (§10.1).
- Namespace por app o por ambiente; nunca `default`.
- Versión de Kubernetes y de sus componentes: es de quien administra el clúster. Si el repo la declara, entra en la
  consulta de CVE en vivo (§11.4, §11.9); si no, "no verificable desde el repo".
- El agente no ejecuta `kubectl apply`, `helm upgrade` ni nada contra un clúster sin pedido explícito, y nunca contra
  Producción (§13.3).

### 20.10 El pipeline como superficie de ataque

El pipeline ejecuta código solo, con permisos y secretos: un PR o un push es un punto de entrada. Un cambio al YAML del
pipeline se revisa como código de Producción (§20.5, riesgo alto).

- **Ramas protegidas**: `main` y las de release sin push directo ni force-push, con PR obligatorio y al menos un
  revisor distinto del autor (§11.4). El build del PR es un check requerido.
- **PR que no es de confianza** (fork, colaborador externo): su build corre sin secretos y sin service connections.
  En Azure DevOps la opción de dar secretos a builds de forks queda apagada. En GitHub Actions, sin
  `pull_request_target` que haga checkout del código del PR, y con `permissions:` mínimas por workflow. El build de
  un PR de fork no publica artefactos.
- **La aprobación vale para el último push**: un force-push después de aprobar vuelve a pedir revisión (GitHub:
  "Require approval of the most recent reviewable push"; Azure DevOps: en la política de revisores, "When new
  changes are pushed" con "Reset all approval votes"). Al revisar se mira la línea de tiempo del PR (`force-pushed`),
  no solo el diff final, y una línea agregada que se ve vacía se abre (campaña PolinRider en PR, nov 2026).
- **Agente de IA en el pipeline** (triage de issues, revisión de PR, todo job que le pasa texto de afuera): cada
  disparador que un externo puede activar (issue abierto o reabierto, comentario, PR de fork) pasa por el mismo
  filtro de autor. El job que analiza es de solo lectura: sin secretos, sin herramientas de shell, sin modo sin
  aprobación (`--yolo`, `bypassPermissions`), sin `id-token: write` y con el checkout sin credenciales guardadas
  (`persist-credentials: false` en GitHub Actions; en Azure DevOps, sin `persistCredentials: true`). La escritura
  (etiquetar, comentar) va en otro job, que acepta solo valores de una lista cerrada (CVE-2026-85259: un issue
  público ejecutaba código en el workflow de triage de Gemini CLI).

  ```yaml
  # DON'T: el issue de un desconocido llega a un agente con shell y con el token en .git/config
  on: { issues: { types: [opened, reopened] } }
  jobs:
    triage:
      permissions: { issues: write, id-token: write }
      steps:
        - uses: actions/checkout@v5

  # DO: analizar sin permisos; escribir en otro job, con la salida validada
  jobs:
    analizar:
      permissions: { contents: read }
      steps:
        - uses: actions/checkout@<sha-del-commit>
          with: { persist-credentials: false }
        # agente sin shell ni secretos; su salida queda como artifact
    etiquetar:
      needs: analizar
      permissions: { issues: write }
      # lee el artifact y acepta solo etiquetas de una lista fija
  ```

- **Qué puede ejecutar**: tareas y acciones fijadas a una versión (en GitHub Actions, al SHA del commit, no a un tag).
  Sin `curl ... | bash` ni scripts bajados en el momento; un script del pipeline vive en el repo y pasa por PR.
- **Mínimo privilegio**: una service connection por ambiente, limitada al recurso que despliega y autorizada para ese
  pipeline, no "para todos los pipelines". El token del job solo con lo que usa. Producción, con aprobación (§20.5).
- **Agentes**: hospedados por el proveedor (efímeros, uno por job) o propios que no guardan estado entre jobs
  (`workspace: clean: all`), sin permisos de administrador, sin acceso a redes que el build no necesita y sin
  compartir con proyectos de otra confianza. Un agente propio persistente que compila un PR ajeno queda comprometido
  para el job siguiente.
- **Secretos** (suma a §20.5): solo en el stage que los usa; nunca como argumento de línea de comandos, en un `echo`
  ni en un artefacto. Un secreto que apareció en un log se rota, no se borra el log y listo.
- **Secretos de release** (clave de firma, token de publicación): el job que compila y prueba no los ve. Todo código
  que corre en ese job hereda sus secretos sin tocar el YAML (un `[ModuleInitializer]` en un archivo de test, un
  target de MSBuild). Ese código los puede sacar por un commit a una rama nueva, un artefacto o el log, así que
  bloquear el egreso no lo frena (Fivetran, 08 y 09/12/2026, análisis de StepSecurity: un `init()` de Go en un
  archivo de test). Los secretos de release van en el stage de publicación, que corre solo desde un tag o una rama
  protegida y con la aprobación de §20.5. Una cuenta de máquina con token de larga vida se reemplaza por una
  identidad con token corto. En un pipeline que ya existe, lo que no cumple se reporta y se propone: no se
  reestructura sin pedido.
- **Escaneo en el pipeline**: dependencias (`dotnet list package --vulnerable --include-transitive`, NuGet Audit con
  `NU1903` / `NU1904` como error, §11.4), análisis estático (el que el repo ya usa, §20.3), secretos
  (`implementing-secret-scanning-with-gitleaks`) y la imagen (§20.9). Análisis dinámico contra un ambiente propio, a
  pedido. Sin `continueOnError` para taparlos.
- **Artefactos**: se construye una vez y se promueve el mismo (§20.5). Paquete NuGet firmado si el feed lo exige
  (`dotnet nuget sign`); imagen firmada y desplegada por digest; SBOM (§11.9) publicado como artefacto del build. Lo
  que se despliega sale del pipeline, nunca de una máquina de desarrollo.
- Herramientas nuevas (escáner, firma) se proponen: no se agregan al pipeline sin pedido.
