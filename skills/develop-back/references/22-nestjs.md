## 22. APIs NestJS (TypeScript)

Reglas para un backend NestJS (`nest-cli.json`, `@nestjs/core` en `package.json`). Leer en todo pedido sobre
un repo Nest. Las referencias 01 a 10 y 15 a 20 son de .NET y no aplican acá; sí aplican seguridad
([11](./11-security.md)), flujo de trabajo ([13](./13-workflow-orchestration.md), [14](./14-agent-efficiency.md)),
PR e issues ([21](./21-pull-requests-issues.md)) y el principio de simplicidad de `SKILL.md`.
Fuente: docs.nestjs.com (validation, serialization, configuration, TypeORM, authentication, guards,
rate limiting, migration guide) y los errores vistos en un repo Nest real (§22.14). En un repo existente
que no cumple estas reglas, leer primero §22.13.

Índice: [22.0](#220-versión-y-alcance) Versión y alcance ·
[22.1](#221-estructura-y-módulos) Estructura y módulos ·
[22.2](#222-maints) `main.ts` ·
[22.3](#223-controllers) Controllers ·
[22.4](#224-dtos-y-validación) DTOs y validación ·
[22.5](#225-respuestas-y-errores) Respuestas y errores ·
[22.6](#226-services-y-typeorm) Services y TypeORM ·
[22.7](#227-configuración-y-secretos) Configuración y secretos ·
[22.8](#228-autenticación-y-autorización) Autenticación y autorización ·
[22.9](#229-seguridad-de-la-api) Seguridad de la API ·
[22.10](#2210-logging) Logging ·
[22.11](#2211-tests) Tests ·
[22.12](#2212-typescript-y-lint) TypeScript y lint ·
[22.13](#2213-feature-nuevo-en-un-repo-que-no-cumple) Feature nuevo en un repo que no cumple ·
[22.14](#2214-errores-vistos-en-un-repo-real) Errores vistos en un repo real ·
[22.15](#2215-auditoría-de-seguridad-de-una-api-nest) Auditoría de seguridad de una API Nest.

### 22.0 Versión y alcance

- **El repo manda.** Se sigue la mayor de Nest, el ORM, el test runner y el formato de módulos (CommonJS o ESM)
  que el repo ya tiene. Los ejemplos de la doc actual son de Nest 12 (ESM, imports con `.js`, Vitest,
  `@nestjs/platform-node`): no se copian tal cual a un repo en 11 con Express y Jest.
- `latest` de `@nestjs/core` es 12.x (12.6.3 al 02/12/2026); 11.x quedó en la etiqueta `legacy`. Subir de mayor es
  un cambio de proyecto: solo con pedido, con `nest upgrade` (pide Node 20.19+ o 22.12+, sube TypeScript a 6 y
  Jest a 30, y lista lo que no migra solo). Una app CommonJS corre en 12 sin pasar a ESM.
- **El adaptador HTTP tampoco se cambia de paso.** Pasar de `@nestjs/platform-express` a `NodeAdapter`
  (`@nestjs/platform-node`, desde 12.3.0) es una migración: solo con pedido. Compila igual y cambia el
  comportamiento (doc de Nest, "Express compatibility"):
  - Rutas por especificidad, no por orden de declaración, y paths sensibles a mayúsculas (rutas, middleware y
    `exclude()`).
  - Sin `ETag` automático: un pedido condicional recibe la respuesta entera, no `304` (salvo `res.sendFile()` y
    `useStaticAssets()`).
  - Un `string` devuelto por un handler sale como `text/plain`, no `text/html`.
  - No existen `res.render()` (va `@Render()`), `res.download()`, `res.attachment()`, `res.location()`, `req.host`,
    `req.accepts()` ni los settings de Express: `app.set('trust proxy', ...)` pasa a la opción `trustProxy` del
    adaptador (§22.2).
  - Un parámetro de ruta de más de 100 caracteres no matchea; un JSON con `__proto__` se rechaza.

  Middleware de Express (`helmet`, `cookie-parser`, `express-session`, `passport`) sigue andando (cabeceras:
  §22.2). Después del cambio, regresión de cada ruta (§13.3): las que dependían del orden, de mayúsculas o de
  `ETag` cambian de comportamiento sin dar error.
- `typeorm` 1.x es otra mayor respecto de 0.3.x: no se sube junto con un feature. Qué rompe: §22.6.
- **Qué leer según el pedido**, además de esta sección:

| Pedido | Secciones |
| :--- | :--- |
| Feature o endpoint en un repo existente | §22.13 primero; después §22.3 a §22.6 y §22.8 según lo que toque, §22.11 |
| Arreglo puntual (bug, hallazgo de seguridad) | §22.13 y la sección del tema; tests solo del comportamiento arreglado |
| Auditoría o pregunta de seguridad | §22.15, §22.14, §22.8 |
| Repo nuevo | Todo, en orden |
| Subir Nest o TypeORM | §22.0, §22.6 |

- Cómo se traducen las reglas de `SKILL.md`:

| Regla .NET | En Nest |
| :--- | :--- |
| Controller delgado + handler del mediator | Controller delgado + service. Sin `@nestjs/cqrs` si el repo no lo usa. |
| `CancellationToken` | No tiene equivalente directo: no se inventa. |
| SQL parametrizado | Repositorio / `QueryBuilder` con parámetros `:nombre` (§22.6). |
| FluentValidation + `Guard` | DTO con `class-validator` + `ValidationPipe` global (§22.4). |
| Excepciones tipadas + `ProblemDetails` | `HttpException` y sus subclases (§22.5). |
| `IUnitOfWork` | `dataSource.transaction(...)` (§22.6). |
| Options + Key Vault | `@nestjs/config` validado al arrancar; secretos por variables de entorno (§22.7). |
| Una clase por archivo, límites de tamaño | Igual: controller 150 líneas, service 300 (el límite de clase), método 40. |
| Listados paginados con orden estable | Igual: `take` con máximo y `order` estable (§22.6). |
| xUnit + Moq | Jest o Vitest, el que traiga el repo, + `@nestjs/testing` (§22.11). |

### 22.1 Estructura y módulos

```text
src/
  main.ts
  app.module.ts
  config/            env.validation.ts, <nombre>.config.ts
  common/            guards, decorators, filters, interceptors que usa más de un feature
  users/
    users.module.ts
    users.controller.ts
    users.service.ts
    dto/             create-user.dto.ts, user-response.dto.ts
    entities/        user.entity.ts
```

- Un módulo por feature. Lo compartido vive dentro de `src/` (`common/`), no en una carpeta hermana de `src/`:
  queda fuera de `rootDir`, del lint y de `collectCoverageFrom`.
- **Un módulo que `AppModule` no importa (directo o por otro módulo) no existe**: sus controllers no responden.
  Al crear un módulo, importarlo en el mismo commit. Un service o módulo vacío "para después" no se crea.
- Un módulo exporta solo los providers que otro módulo usa. `@Global()` solo para infraestructura (config).
- Imports relativos, o un alias declarado en `paths` de `tsconfig.json` **y** en `moduleNameMapper` de Jest.
  `import ... from 'src/users/...'` resuelve solo por `baseUrl`: Jest no lo encuentra.
- Nombres: `kebab-case` en archivos con sufijo de rol (`.controller.ts`, `.service.ts`, `.dto.ts`, `.entity.ts`,
  `.guard.ts`); clases `PascalCase`; campos y parámetros `camelCase` (`private readonly jwtService`). Un solo
  idioma para identificadores en todo el repo; los mensajes al usuario, en el idioma del producto.
- Providers son singleton: nunca estado de un request en un campo del service. `Scope.REQUEST` se propaga a todo
  el que lo inyecta y crea instancias por request: solo con motivo.
- Dependencia circular entre módulos: se corrige el diseño (extraer lo común a un tercero). `forwardRef` es el
  último recurso.

### 22.2 `main.ts`

```typescript
async function bootstrap(): Promise<void> {
  const app = await NestFactory.create<NestExpressApplication>(AppModule);
  const config = app.get(ConfigService);

  app.use(helmet());
  app.enableCors({ origin: config.getOrThrow<string>('CORS_ORIGINS').split(',') });
  app.setGlobalPrefix('api/v1');
  app.useGlobalPipes(new ValidationPipe({ whitelist: true, forbidNonWhitelisted: true, transform: true }));
  app.enableShutdownHooks();

  await app.listen(config.getOrThrow<number>('PORT'));
}
void bootstrap();
```

- **`ValidationPipe` global siempre.** Sin él, los decoradores del DTO no corren y entra cualquier cuerpo.
  `whitelist` descarta lo que el DTO no declara; `forbidNonWhitelisted` lo rechaza con `400`; `transform`
  convierte el cuerpo en instancia del DTO y los tipos primitivos de params y query.
- **CORS con orígenes explícitos desde la configuración.** `app.enableCors()` sin opciones acepta cualquier origen.
  Nunca `origin: true` ni `'*'` junto con `credentials: true`.
- Cabeceras de seguridad: `helmet` con Express, antes de las rutas. En una app Nest 12 sobre
  `@nestjs/platform-node`, la doc usa `app.useSecurityHeaders()`.
- `enableShutdownHooks()` para que un deploy cierre conexiones (`onModuleDestroy`, `onApplicationShutdown`).
- Prefijo y versión: `setGlobalPrefix` con la versión fija sirve mientras haya una sola. Con dos versiones
  conviviendo, `app.enableVersioning({ type: VersioningType.URI })` y `@Version('2')`.
- Detrás de un proxy: `app.set('trust proxy', <proxies conocidos>)` (con `NodeAdapter`, su opción
  `trustProxy`), nunca `true`; sin eso el rate limiting ve una sola IP. Nunca leer `X-Forwarded-For` a mano.
- Swagger (`@nestjs/swagger`) solo fuera de producción o con auth, y solo si el repo ya lo usa o se pide.

### 22.3 Controllers

```typescript
@Controller('users')
export class UsersController {
  constructor(private readonly usersService: UsersService) {}

  @Get(':id')
  findOne(@Param('id', ParseIntPipe) id: number): Promise<UserResponseDto> {
    return this.usersService.findOne(id);
  }

  @Post()
  @Roles(Role.Admin)
  create(@Body() dto: CreateUserDto): Promise<UserResponseDto> {
    return this.usersService.create(dto);
  }
}
```

- Action = recibir, llamar al service, devolver. Sin lógica de negocio, sin repositorios, sin `try/catch`.
- **Nunca `@Body() body: any`** ni un tipo inline: siempre una clase DTO (una `interface` desaparece al compilar
  y el pipe no valida nada). Params con `ParseIntPipe` / `ParseUUIDPipe`; query con su DTO.
- **Nunca devolver `req`, la entidad ni el payload crudo del token.** Tipo de retorno explícito con un DTO de
  respuesta. El usuario autenticado se lee con un decorador de parámetro (`@CurrentUser()` con
  `createParamDecorator`), no con `@Req() req: any`.
- Rutas en plural y minúscula (`users`, `roles`); el verbo HTTP dice la acción (`POST /users`, no
  `POST /users/create`). En un repo con rutas en singular, se sigue lo que hay.
- Código de estado por defecto: `201` en `POST`, `200` en el resto. Se cambia con `@HttpCode()` (`login` es
  `200`; borrar sin cuerpo, `204`). `@Res()` saca la respuesta del ciclo de Nest (interceptors, serialización):
  solo con `{ passthrough: true }` y con motivo (cookies, streams).
- Todo endpoint nuevo queda detrás del guard global (§22.8); el público lleva `@Public()` a la vista. En un
  repo sin guard global, lleva el guard de sus rutas vecinas (§22.13).

### 22.4 DTOs y validación

```typescript
export class CreateUserDto {
  @IsString() @IsNotEmpty() @MaxLength(80)
  name!: string;

  @IsEmail() @MaxLength(254)
  email!: string;

  @IsString() @MinLength(12) @MaxLength(72)
  password!: string;
}

export class UpdateUserDto extends PartialType(OmitType(CreateUserDto, ['password'] as const)) {}
```

- `class-validator` y `class-transformer` son dependencias directas: sin ellas `ValidationPipe` falla al arrancar.
- Un DTO por operación (`Create`, `Update`, `Login`, respuesta). No reusar la entidad ni un "DTO" único con
  `id` y `password` para todo.
- Cada propiedad lleva al menos un decorador: con `whitelist`, una propiedad sin decorador se descarta.
  Todo texto con `@MaxLength`. Anidados con `@ValidateNested()` + `@Type(() => Hijo)`; arrays con
  `@ArrayMaxSize`.
- `PartialType` / `PickType` / `OmitType` salen de `@nestjs/mapped-types` (o de `@nestjs/swagger` si el repo
  expone OpenAPI), nunca copiando campos.
- **Asignación masiva**: rol, id, flags de estado y dueño nunca llegan en el cuerpo de un alta pública. El rol
  lo asigna el service o un endpoint de admin.
- bcrypt ignora lo que pasa de 72 **bytes**, y `@MaxLength` cuenta caracteres: con tildes o emojis, 72
  caracteres ya se pasan. Si el hash es bcrypt, el tope se valida en bytes (`Buffer.byteLength(valor, 'utf8')`
  en un validador propio) o con un máximo de caracteres más bajo.
- Query numérica o booleana: `@Type(() => Number)` con `@IsInt() @Min(1) @Max(100)`; el tope de `pageSize` va
  en el DTO.

### 22.5 Respuestas y errores

```typescript
const user = await this.usersRepository.findOneBy({ id });
if (!user) throw new NotFoundException('Usuario no encontrado');
```

- **El código HTTP dice el resultado.** Nunca un sobre `{ httpCode, message, data }` devuelto con `200` para un
  error: el front, los proxies, los reintentos y el monitoreo leen el estado, no el cuerpo. Un error es una
  excepción: `BadRequestException`, `UnauthorizedException`, `ForbiddenException`, `NotFoundException`,
  `ConflictException`.
- El service lanza, no devuelve objetos de error. Sin `try/catch` que convierta todo en "500 con
  `error.message`": lo no previsto sube, Nest responde `500` genérico y lo loguea. `error.message` de la base o
  de una librería nunca llega al cliente.
- Cuerpo de error: el de Nest (`{ statusCode, message, error }`) salvo que el repo ya tenga un filtro global.
  Un filtro (`@Catch()` + `APP_FILTER`) se agrega una sola vez y solo si hace falta otro formato (por ejemplo
  `ProblemDetails`, para compartir contrato con las APIs .NET del equipo).
- **La respuesta nunca lleva el hash de la contraseña.** Devolver el resultado de `repository.save()` lo
  filtra. Se mapea a un DTO de respuesta; como segunda barrera, `@Column({ select: false })` en la entidad
  (el login lo pide con `select` explícito) o `@Exclude()` + `ClassSerializerInterceptor` global, que solo
  actúa si se devuelve una instancia de la clase.
- Cambiar un sobre de respuesta que el front ya consume es un cambio de contrato: se pregunta antes y se
  coordina con el front, no se corrige de paso.
- Listado vacío: en una API nueva se pregunta si sigue la convención del equipo (`204`) o `200` con lista
  vacía; en una existente, lo que el front ya espera.

### 22.6 Services y TypeORM

- `@InjectRepository(User) private readonly usersRepository: Repository<User>`, con `TypeOrmModule.forFeature`
  en el módulo del feature. Parámetros y retornos tipados: nunca `create(user)` sin tipo.
- **Nunca SQL armado con input.** `QueryBuilder` con parámetros (`.where('u.email = :email', { email })`), nunca
  un template string con el valor adentro, ni en `.where()` ni en `query()`. Columnas de `orderBy` dinámico
  solo desde una whitelist.
- Conexión con `TypeOrmModule.forRootAsync({ inject: [ConfigService], useFactory })`. `process.env` leído dentro
  del decorador `@Module` depende del orden del array de imports y no pasa por la validación.
- **`synchronize: false` siempre fuera de la máquina local, y el esquema sale de migraciones.** Con
  `synchronize: false` y sin carpeta de migraciones, el esquema no tiene fuente: un ambiente nuevo no se puede
  crear. `autoLoadEntities: true` o un glob de `entities`, no los dos.
- Entidades: tipo y longitud explícitos (`@Column({ type: 'varchar', length: 254 })`); `unique: true` en lo que
  el negocio trata como único (email); claves foráneas como relación o al menos con el tipo de la clave que
  referencian (un `idRol` `string` contra un id numérico no). Sin `eager: true` ni `cascade` por defecto: las
  relaciones se cargan donde se usan.
- **Unicidad: la garantiza el índice, no un `findOne` previo.** Dos altas a la vez pasan el chequeo juntas.
  Se inserta y se traduce el error de duplicado (`QueryFailedError`; en MySQL `driverError.code ===
  'ER_DUP_ENTRY'`) a `ConflictException`.
- Transacción: `this.dataSource.transaction(async (manager) => { ... })`, y adentro **solo `manager`**: un
  repositorio inyectado usa otra conexión y queda fuera. Con `QueryRunner` manual, `release()` en `finally` y el
  `catch` relanza después del rollback (el ejemplo de la doc lo traga).
- Listados: `take` con máximo, `skip`, `order` estable (con la clave como desempate) y `select` de las columnas
  que la respuesta usa. Sin consultas dentro de un `for` (N+1): `relations` o un `IN`.
- Toda promesa se espera o se devuelve. Una promesa suelta pierde el error y, en una transacción, corre fuera
  de ella.
- **Nunca `null` ni `undefined` en un `where`.** En TypeORM 0.3, `findOneBy({ id: undefined })` ignora el filtro
  y devuelve la primera fila de la tabla: con un id que sale del token o de un param sin validar, es el usuario
  equivocado. El valor se valida antes (`ParseIntPipe`, DTO, chequeo explícito) y el nulo se busca con
  `IsNull()`. En 1.x eso lanza por defecto (`invalidWhereValuesBehavior`).
- **Subir a TypeORM 1.x** (solo con pedido; guía `typeorm.io/docs/releases/1.0/upgrading-from-0.3`): pide
  Node 20+ y `@nestjs/typeorm` 11.0.1 o superior. Se van `Connection`, `getRepository` / `getConnection`
  globales, `findByIds`, `findOneById`, `@EntityRepository`, `select` y `relations` como array de strings (van
  como objeto), el driver `mysql` (queda `mysql2`) y la carga automática de `.env` y `TYPEORM_*`. Cambia el
  comportamiento: `null` / `undefined` en `where` lanza; una relación `ManyToOne` con `nullable: false` pasa a
  `INNER JOIN` (las filas huérfanas dejan de salir). `npx @typeorm/codemod v1 src/ --dry` muestra lo que migra
  solo.

### 22.7 Configuración y secretos

```typescript
ConfigModule.forRoot({ isGlobal: true, validate })   // validate lanza si falta una variable o es inválida
```

- `isGlobal: true` y validación al arrancar (`validate` con `class-validator`, o `validationSchema` con Joi o un
  esquema Standard Schema en Nest 12): una variable que falta frena el arranque, no el primer request. En un
  repo sin `class-validator`, `validate` es una función a mano que lanza: no se suma una dependencia para un
  arreglo puntual.
- Se lee con `ConfigService.getOrThrow()` o un namespace tipado (`registerAs` + `ConfigType`). `process.env`
  suelto solo dentro de los archivos de `config/`.
- **Nunca un secreto en el código, ni como constante "de desarrollo" ni como valor por defecto**
  (`process.env.JWT_SECRET ?? 'secreto'`): ese valor llega a producción el día que falta la variable, y quien
  lee el repo puede firmar tokens. El secreto de JWT, la contraseña de la base y las claves de terceros salen
  de variables de entorno (o del gestor de secretos del ambiente) y se validan al arrancar.
- `.env` en `.gitignore`; `.env.example` versionado con las claves y sin valores. Puerto, host y nombre de la
  base también por configuración, no literales.
- Un secreto que estuvo en un commit se rota: borrarlo del código no alcanza. Se reporta aunque esté fuera de
  alcance (§11).

### 22.8 Autenticación y autorización

```typescript
// app.module.ts
providers: [
  { provide: APP_GUARD, useClass: JwtAuthGuard },
  { provide: APP_GUARD, useClass: RolesGuard },
]

// roles.guard.ts
const roles = this.reflector.getAllAndOverride<Role[]>(ROLES_KEY, [context.getHandler(), context.getClass()]);
if (!roles) return true;
const user = context.switchToHttp().getRequest().user; // undefined en una ruta @Public()
return !!user && roles.includes(user.role);
```

- **Seguro por defecto**: guard de autenticación global (`APP_GUARD`) y `@Public()` en lo que es público (login,
  alta, health). Con `@UseGuards` ruta por ruta, el endpoint que se olvida queda abierto.
- **Un solo mecanismo.** Guard propio con `JwtService` **o** Passport (`PassportStrategy` + `AuthGuard('jwt')`),
  no los dos. `AuthGuard` de `@nestjs/passport` es una función que se llama con el nombre de la estrategia y
  necesita esa estrategia registrada; el guard propio se llama distinto (`JwtAuthGuard`) para no importar el
  equivocado. Paquetes de auth que no se usan (`passport`, `passport-jwt`, wrappers de terceros) se quitan de
  `package.json`.
- `JwtModule.registerAsync` con el secreto desde `ConfigService`. El guard verifica con el mismo módulo
  (`jwtService.verifyAsync(token)`), sin repetir el secreto, y con `algorithms` explícito.
- Payload: `sub` con el id del usuario y lo mínimo para autorizar (rol). Nunca solo el email (cambia), nunca
  datos personales ni el hash. Token de acceso corto (minutos); si hace falta sesión larga, refresh token
  rotado y revocable, no un acceso de un día.
- Roles: decorador `@Roles()` + guard con `Reflector.getAllAndOverride`. El rol sale del token o de la base,
  nunca del cuerpo ni de un header. Además del rol, el service verifica que el recurso sea del usuario (BOLA).
- Login: `UnauthorizedException` con el mismo mensaje para email inexistente y contraseña incorrecta; rate
  limit propio (§22.9). El alta que responde "ya existe" revela qué emails están registrados: se decide a
  conciencia (respuesta genérica + mail) o se acepta dicho en el PR.
- Hash: el que el repo ya usa, sin cambiar de algoritmo de paso. `bcrypt` / `bcryptjs` con costo 10 o más;
  en un repo nuevo, Argon2id (`argon2`).
- Un endpoint que crea usuarios fuera del flujo de alta (`POST /users`) pasa por el mismo service que hashea
  y va con rol de admin: si guarda el cuerpo tal cual, guarda la contraseña en texto plano y deja elegir el rol.

### 22.9 Seguridad de la API

- OWASP API Top 10 aplica igual. Los ejemplos de [11](./11-security.md) están en C#: en un repo Nest se leen
  de ahí solo el método (§11.1, y §11.6 si se pide una auditoría), con los controles y barridos de §22.15.
- Rate limiting: `@nestjs/throttler` con `ThrottlerGuard` global (`ttl` en milisegundos) y un límite más
  estricto en login, alta y recupero, por cuenta además de por IP. Con más de una instancia, storage
  compartido (Redis): el de memoria cuenta por proceso.
- Dependencias: `npm audit` al empezar y tras cada cambio de paquetes; `npm ci` con lockfile en CI; sin paquetes
  sin mantenimiento en la ruta de auth (mirar la fecha del último publish antes de sumar uno). Campañas de
  supply chain de npm: skill `develop-front` §15.10.
- Subida de archivos (`FileInterceptor`): `limits.fileSize`, tipo validado por contenido, nombre generado por el
  servidor.
- Tamaño de cuerpo: el límite de Express por defecto (100 kb en JSON) se sube solo en la ruta que lo necesita.

### 22.10 Logging

- `private readonly logger = new Logger(UsersService.name)`; nunca `console.log`. En producción, JSON
  (`new ConsoleLogger({ json: true })`, Nest 11+).
- Nunca se loguea contraseña, token, cabecera `Authorization`, cuerpo completo de login ni PII.
- Un `catch` existe solo para manejar el error: traducirlo a una `HttpException`, compensar o reintentar. No
  loguea y relanza la misma excepción: Nest ya la loguea al responder `500` (§22.5), y cada capa que la loguea
  la duplica en el log.

### 22.11 Tests

- En backend los tests son parte del trabajo. Runner: el del repo (Jest en proyectos hasta 11; Vitest en los
  generados con Nest 12).
- Unitarios del service con `Test.createTestingModule` y el repositorio reemplazado
  (`{ provide: getRepositoryToken(User), useValue: mock }`). E2E con `supertest` sobre la app real y
  `overrideProvider` para lo externo; el e2e arma la app con los mismos pipes y guards globales que `main.ts`.
- Se cubren los casos de error con su código (`400` por DTO inválido, `401`, `403`, `404`, `409`) y que la
  respuesta no traiga `password`.
- Los specs de la plantilla (`app.controller.spec.ts`, `app.e2e-spec.ts` con "Hello World!") se borran junto con
  `AppController` / `AppService` de ejemplo al crear el repo: un e2e de plantilla que necesita la base falla y
  nadie lo mira. En un repo existente se borran solo si el pedido los toca; si no, se reportan (§22.13).

### 22.12 TypeScript y lint

- Repo nuevo: `"strict": true`. Repo existente con `noImplicitAny: false`: no se endurece de paso (cambio de
  proyecto), pero el código nuevo no usa `any`: DTO, tipo propio o `unknown` con chequeo.
- `@typescript-eslint/no-floating-promises` como `error`; `no-explicit-any` no se apaga en un repo nuevo.
- Propiedades de DTO y entidad con `!` (las llena el framework), no con `strictPropertyInitialization: false`.
- `nest build` y lint sin errores nuevos, y tests en verde, antes de dar por terminado.

### 22.13 Feature nuevo en un repo que no cumple

Lo habitual: el pedido es un feature y el repo no tiene pipe global, guard global, migraciones ni lint limpio.
El feature nuevo cumple las reglas sin romper lo que hay, y lo demás se reporta en una línea, no se arregla de paso.

- **Sin `ValidationPipe` global y con DTOs sin decoradores**: activar el pipe global con `whitelist` les borra
  todos los campos (y con `forbidNonWhitelisted` responde `400`): rompe login y alta. El feature nuevo valida
  con el pipe en su controller (`@UsePipes(new ValidationPipe({ whitelist: true, forbidNonWhitelisted: true,
  transform: true }))`) y se reporta como pendiente pasarlo a global junto con decorar los DTOs viejos.
- **Guards ruta por ruta**: la ruta nueva usa el guard de sus vecinas, como mínimo igual de protegida, y un
  solo mecanismo (si hay dos guards de autenticación, el que de verdad valida el token). El guard global se
  propone, no se monta de paso.
- **Token sin rol**: el guard de rol busca al usuario en la base con la identidad del token. No se cambia el
  payload ni la vida del token dentro de un feature: invalida sesiones y es contrato con el front.
- **Roles en una tabla**, no en un enum: el guard compara contra una constante con el nombre del rol, definida
  en un solo lugar; quién crea ese rol inicial se dice en el reporte.
- **Sin migraciones y `synchronize: false`**: no se monta la infraestructura de migraciones de paso. Se entrega
  el SQL de la tabla o columna nueva en el reporte o el PR, y se reporta que el esquema no tiene fuente.
- **Lint con errores previos**: se juzga por fallas nuevas contra la línea base, y solo se corre `--fix` sobre
  archivos propios. Fin de línea: el que guarda git, no el del disco (`git ls-files --eol`; con
  `core.autocrlf=true` el índice tiene LF y la copia de trabajo CRLF, y Prettier ya fallaba en todo el repo).
  Archivo nuevo: el que pide `endOfLine` de Prettier (LF por defecto). Archivo existente: el que ya tiene en
  disco, sin mezclar.
- **Quitar de una respuesta un dato que se filtraba** (hash, token, `req`) es un arreglo de seguridad, no un
  cambio de contrato que se pregunta: se hace y se avisa. Cambiar la forma del resto de la respuesta sí se
  pregunta (§22.5).
- **Alcance de un arreglo**: se arregla lo pedido en todas sus entradas (si el hash sale por dos endpoints, los
  dos) y nada más; el resto de lo que se ve se reporta.
- **Listado vacío sin usuario que responda**: `200` con `[]`, dicho como supuesto.
- **Restos de la plantilla** (`AppController`, specs de "Hello World!"): se borran al crear el repo o cuando el
  pedido los toca; si no, se reportan.

### 22.14 Errores vistos en un repo real

| Lo que había | Regla |
| :--- | :--- |
| Sin `ValidationPipe`, sin `class-validator`, `@Body() x: any` | §22.2, §22.3, §22.4 |
| Secreto de JWT como constante en el código | §22.7 |
| Alta y `POST` de usuarios que devuelven la entidad con el hash | §22.5 |
| `POST` de usuarios sin guard que guarda el cuerpo tal cual (contraseña sin hashear, rol elegido por el cliente) | §22.4, §22.8 |
| Errores como objeto `{ httpCode, message }` con HTTP `200` / `201` | §22.5 |
| `app.enableCors()` sin opciones | §22.2 |
| Dos `AuthGuard` distintos (propio y de Passport sin estrategia), `passport-jwt` y un wrapper de auth instalados sin uso | §22.8 |
| Controller que devuelve `req` entero | §22.3 |
| Módulo creado y nunca importado en `AppModule`; service vacío | §22.1 |
| `synchronize: false` sin migraciones; email sin índice único y chequeo previo con `findOne` | §22.6 |
| `ConfigModule.forRoot()` sin validar y `process.env` en el decorador | §22.6, §22.7 |
| Token con solo el email y un día de vida | §22.8 |
| Imports `'src/...'` por `baseUrl`; carpeta compartida fuera de `src/` | §22.1 |
| Solo los tests de la plantilla | §22.11 |

### 22.15 Auditoría de seguridad de una API Nest

Método y formato del reporte: §11.6 (cobertura por área, `archivo:línea`, severidad). Acá, qué mirar en Nest.
En una auditoría todo lo que se encuentra es hallazgo, aunque sea anterior al pedido.

**Revisión de un cambio (Red Team, traducción de §11.1)**: por cada endpoint tocado,
¿quién puede llamarlo (guard, `@Public()`)? ¿puede tocar un recurso de otro usuario (BOLA)? ¿qué campos del
cuerpo llegan a la base (DTO con `whitelist`)? ¿qué devuelve de más (entidad, hash, `req`)? ¿qué pasa con dos
pedidos a la vez? ¿qué dice el error?

**Barridos** (con `rg`, sobre `src/`):

| Qué | Patrón |
| :--- | :--- |
| Entrada sin validar | `@Body\(\) \w+: any`, `@Query\(\) \w+: any`, `@Req\(\)`, `@Request\(\)` |
| Rutas sin guard | cada `@Controller` contra `APP_GUARD`, `@UseGuards` y `@Public` |
| SQL armado | `\.query\(`, `createQueryBuilder`, `\.where\(\x60` (`\x60` es el backtick), `orderBy\(` con una variable |
| Secretos | `secret`, `password`, `apiKey`, `process\.env\.\w+ \?\?` (y lo mismo con el operador OR); y en el historial, `git log -S'<texto>' --all` |
| CORS y cabeceras | `enableCors`, `helmet`, `trust proxy` |
| Token | `JwtModule.register`, `expiresIn`, `verifyAsync`, `signAsync` (payload) |
| Respuestas | `return .*\.save\(`, `return req`, `error\.message` |
| Esquema | `synchronize`, `select: false`, `unique` |
| Módulos muertos | cada `*.module.ts` contra los `imports` de `AppModule` |
| Rutas con un nombre externo | `path\.join\(` y `path\.resolve\(` con un dato del request, `\.startsWith\(` sobre una ruta, `unzipper`, `tar\.x\(`, `\.extract\(` |

- Áreas de la tabla de §11.6 que aplican: autorización, asignación masiva, JWT, SQL, CORS, secretos, errores,
  rate limiting, dependencias, logging, subida de archivos. Las que el repo no tiene (SignalR, LDAP, XML,
  Key Vault, IIS) van como `N/A` con el motivo en una línea.
- Código vulnerable en un módulo que `AppModule` no importa: hallazgo latente, una severidad menos, dicho así.
  El día que alguien lo importa queda expuesto.
- Dependencias: `npm audit --omit=dev` (con `--package-lock-only` si no hay `node_modules`). Lo que marca en
  dependencias de desarrollo se lista aparte. Paquetes de auth instalados y sin uso: hallazgo.
- Node y motor de base: consulta de CVE en vivo de §11.4 (obligatoria en todo pedido de seguridad). Si `npm audit`
  no se puede correr, OSV con `"ecosystem":"npm"`. Piso de Node al 17/12/2026: 22.24.0, 24.24.0 o 26.15.1 (release
  de seguridad del 09/12 con 17 CVE, 4 altos, de HTTP/2 y TLS; trae el `undici` embebido en 6.29.2, 7.30.4 y 8.14.1, el piso de la tabla). En la línea 26 el piso es 26.15.1 y no 26.15.0:
  CVE-2026-143945, use-after-free crítico (9.8) de `JSON.parse` en Node 26.0.0 a 26.15.0, alcanzable por un body parser JSON (detalle en `develop-front` §15.10).
- Ruta armada con un nombre externo (entrada de un ZIP o TAR, nombre de archivo, clave de storage): la regla de §11.2.
  En Node, `destino.startsWith(raiz)` deja pasar la carpeta hermana (`/srv/out` acepta `/srv/out-evil/x`, el defecto
  de CVE-2026-59972 en `unzipper`); se compara con `path.relative`:

  ```ts
  const destino = path.resolve(raiz, nombre);
  const rel = path.relative(raiz, destino);
  if (rel === '' || rel === '..' || rel.startsWith('..' + path.sep) || path.isAbsolute(rel)) {
    throw new BadRequestException('Ruta inválida');
  }
  ```

**Versiones mínimas con parche** (avisos de GitHub leídos el 02/12/2026; gana lo que diga `npm audit` hoy):

| Paquete | Mínimo | Motivo |
| :--- | :--- | :--- |
| `@nestjs/core` | 11.1.18 | CVE-2026-35515, inyección en la salida |
| `@nestjs/common` | 11.0.16 (10.4.16 en la línea 10) | CVE-2024-29409, ejecución de código por `Content-Type` |
| `typeorm` | 0.3.31 (1.1.0 en la línea 1) | SQL injection en `save` / `update` (CVE-2025-60542, hasta 0.3.25) y en `orderBy` de update / soft delete con MySQL (hasta 0.3.28); inyección de código en `migration:generate` (CVE-2026-73651) |
| `mysql2` | 3.26.5 | SQL injection por `query()` con `?` y por `escape()` cuando el servidor tiene `NO_BACKSLASH_ESCAPES` en `sql_mode` (no es el default): la comilla se escapa como `\'` y cierra el literal (CVE-2026-139877, GHSA-f763-mv98-7rv9, 21/12/2026, alto, hasta 3.24.6; `execute()` no está afectado; con ese modo, además `noBackslashEscapes: true` en la conexión). Baja del plugin de auth que filtra la contraseña en claro (hasta 3.21.x); bomba de descompresión (hasta 3.23.0); 3.26.2 a 3.26.5 (09 y 10/12/2026) suman arreglos de seguridad sin CVE: charset del cliente releído antes de escapar, valores que pasan el fin del paquete y tope de `maxAllowedPacket` |
| `tedious` (viene con `mssql`, el driver de SQL Server de TypeORM; `npm ls tedious`) | 20.6.0 | Solo con SQL Server: un valor `sql_variant` mal formado deja el proceso en un bucle que bloquea el event loop (GHSA-wwm4-gmj2-446j, 16/12/2026, alto, CVSS 7.5, sin CVE; `npm audit` no lo marcaba el 26/12/2026). Por debajo de 20.3.7, `encrypt: true` manda las credenciales en claro si quien está en el medio le saca el cifrado al PRELOGIN, aun con `trustServerCertificate: false` (GHSA-wj7m-ffj3-574h, 11/10/2026, alto). Además, un servidor malicioso, o quien pueda suplantarlo, manda un `PACKET_SIZE` inválido en el login y deja el proceso en un bucle sincrónico que bloquea el event loop (CVE-2026-150442, GHSA-2mw9-3rwf-qwcg, 14/12/2026, alto). Suplantar el servidor pide cifrado apagado o `trustServerCertificate: true`: van `encrypt: true` y `trustServerCertificate: false`. `tedious` 20 pide Node 22. `mssql` 12.x pide `^19.2.2 \|\| ^20.0.0` y la línea 19 no tiene arreglo: `npm update tedious`, o `overrides` si quedó en 19.x |
| `ws` (directo, o por `@nestjs/platform-ws` y `engine.io`; `npm ls ws`) | 8.23.4 (7.5.16, 6.2.9 o 5.2.10 en sus líneas) | Gateways WebSocket: DoS sin autenticación. Un par que manda pings sin leer agota la memoria con los pong encolados (CVE-2026-140009, 8.23.0); buffers retenidos y un `TypeError` sin atrapar al parsear frames (8.23.2, 09/12/2026); event loop bloqueado al parsear frames y descompresión que sigue después de pasar `maxPayload`, esta con `perMessageDeflate` activo (8.23.4, 18/12/2026). Los de diciembre son GHSA-w7p6-25gg-jppr, GHSA-rx28-c24h-x234, GHSA-8862-65x6-997w y GHSA-25qv-j4h4-x525, altos, sin CVE: `npm audit` no los marcaba el 26/12/2026. `@nestjs/platform-ws` fija la versión exacta: 12.7.6 y 11.2.15 (22/12/2026) ya traen 8.23.4, así que se sube el padre (12.7.4 fija 8.23.0, 12.7.5 8.23.2 y 11.2.14 8.21.2; solo si no se puede subir, `"overrides": { "@nestjs/platform-ws": { "ws": "8.23.4" } }`); `engine.io` 6.6.13 pide `^8.23.0`: `npm update ws` |
| `multer` (viene con `@nestjs/platform-express` y con `@nestjs/platform-node`) | 2.5.0 | Serie de denegaciones de servicio en subida de archivos |
| `jsonwebtoken` / `jws` (vienen con `@nestjs/jwt`) | 9.0.0 / 3.2.3 o 4.0.1 | Verificación de firma (CVE-2022-23540, CVE-2025-65945) |
| `class-validator` | 0.14.0 | CVE-2019-18413 |
| `engine.io` (viene con `socket.io`, de `@nestjs/platform-socket.io`) | 6.6.13 | Solo con gateways de Socket.IO: DoS sin autenticación por memoria en el POST de polling y por un upgrade cortado (CVE-2026-144306, CVE-2026-137200). Entra en el rango `~6.6.0`: `npm update engine.io`, sin `overrides`. Si el cliente no usa long-polling, `@WebSocketGateway({ transports: ['websocket'] })` |
| `undici` (directo, o lo trae otro paquete; `npm ls undici`) | 6.29.2, 7.30.4 u 8.14.1 | 14 CVE del 04/12/2026. Casi todos piden un interceptor (`cache`, `retry`, `redirect`, `dump`) o `ProxyAgent`; CVE-2026-141997 alcanza a `request()` y a `fetch()`: una respuesta HTTP/1.1 armada tira el proceso. Entra casi siempre en el rango del padre: `npm update undici`. El `fetch` global usa el `undici` que trae Node adentro (`node -p process.versions.undici`): ese sube con el parche de Node, no con npm |

Un paquete transitivo se sube actualizando el que lo trae o con `overrides` en `package.json`, y se dice cuál.
