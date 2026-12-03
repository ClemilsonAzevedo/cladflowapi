<p align="center">
  <img src="https://img.shields.io/badge/Go-1.27.4-00ADD8?logo=go&logoColor=white" alt="Go 1.27.4">
  <img src="https://img.shields.io/badge/Fiber-v3-00ACD7?logo=go&logoColor=white" alt="Fiber v3">
  <img src="https://img.shields.io/badge/PostgreSQL-17-4169E1?logo=postgresql&logoColor=white" alt="PostgreSQL 17">
  <img src="https://img.shields.io/badge/Redis-7-DC382D?logo=redis&logoColor=white" alt="Redis 7">
  <img src="https://img.shields.io/badge/Asynq-background%20jobs-6B4FBB?logo=go&logoColor=white" alt="Asynq">
  <img src="https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white" alt="Docker Compose">
  <img src="https://img.shields.io/badge/API-Swagger-85EA2D?logo=swagger&logoColor=black" alt="Swagger">
</p>

# 🥋 CladFlow API

API REST para gestão de academias de Jiu-Jitsu brasileiro. O CladFlow reúne academias e unidades, atletas e professores, agenda de treinos, presença com validação geográfica, convites, mensalidades e operações administrativas.

Este projeto de portfólio demonstra um **monólito modular em Go**: as capacidades de negócio têm responsabilidades delimitadas, mas são compiladas e implantadas como uma aplicação. A API e o worker são processos separados, com acesso compartilhado ao PostgreSQL e Redis.

> ⚠️ O repositório é uma demonstração. Antes de usá-lo em produção, configure segredos e SMTP, TLS, armazenamento de arquivos, backup e monitoramento adequados.

## 📚 Conteúdo

- [Funcionalidades](#funcionalidades)
- [Arquitetura](#arquitetura)
- [Tecnologias](#tecnologias)
- [Executar localmente](#executar-localmente)
- [Configuração](#configuração)
- [Usar a API](#usar-a-api)
- [Rotas](#rotas)
- [Respostas e limites](#respostas-e-limites)
- [Comandos úteis](#comandos-úteis)
- [Estrutura do projeto](#estrutura-do-projeto)

## Funcionalidades

- Gestão de academias, unidades, membros e papéis: `athlete`, `instructor`, `staff`, `master` e `superadmin`.
- Login com senha e código de uso único (OTP), convites, recuperação de senha e gestão de sessões.
- Agenda de treinos e eventos, recorrência, participantes, publicação e processamento periódico pelo worker.
- Check-in com coordenadas GPS, validação de distância e confirmação de presença.
- Gestão de atletas, professores, planos, cobranças, comprovantes, graduações, comunicações e métricas.
- Administração global de academias e utilizadores.

## Arquitetura

API e worker são executáveis independentes; cada um tem seu ponto de entrada e sua composição de dependências. Eles não são microserviços: fazem parte do mesmo sistema, compartilham código e banco de dados e comunicam tarefas assíncronas por uma fila Redis/Asynq.

```mermaid
flowchart LR
    Client[Aplicações Web e Mobile] --> API[cmd/api<br/>Fiber v3]
    API --> Modules[Módulos de negócio<br/>internal/modules]
    Worker[cmd/worker<br/>Asynq] --> Modules
    Modules --> PG[(PostgreSQL)]
    API --> Redis[(Redis)]
    Worker --> Redis
    API --> Queue[Fila de tarefas]
    Queue --> Redis
```

### Limites dos módulos

- `academy`: academias e unidades.
- `auth`: autenticação, sessões, OTP e convites.
- `health`: verificação do serviço e dependências.
- `people`: atletas, professores, staff, cobranças, graduações e comunicações.
- `scheduling`: agenda, eventos, participantes e presenças; recorrência fica junto da agenda e geolocalização junto das presenças.
- `admin`: operações de superadmin.

Cada módulo organiza suas regras, casos de uso, portas e adaptadores. `internal/api` e `internal/worker` fazem a composição dos módulos com infraestrutura. As dependências entre módulos são explícitas e devem permanecer sem ciclos.

## Tecnologias

| Tecnologia | Uso |
| --- | --- |
| **Go 1.27.4** | Linguagem e toolchain do projeto. |
| **Fiber v3** | Servidor HTTP e roteamento. |
| **PostgreSQL 17** | Persistência transacional, com `pgx`, GORM e migrações `golang-migrate`. |
| **Redis 7** | Rate limiting, proteção contra tentativas de login e backend da fila. |
| **Asynq** | Execução e agendamento de tarefas assíncronas. |
| **JWT / OTP** | Autenticação por tokens e verificação de login por código. |
| **Zap / Viper** | Logging estruturado e configuração. |
| **Docker Compose / Air** | Execução local e reload automático durante o desenvolvimento. |
| **Swagger** | Interface interativa para explorar e testar a API. |

## Executar localmente

### Requisitos

- Docker Engine e Docker Compose v2.
- Go `1.27.4` caso queira executar ou testar os binários diretamente no host.
- `make` para usar os atalhos documentados abaixo.

### Subir o stack com Docker Compose

Na primeira execução, crie o arquivo de ambiente local:

```sh
cp .env.example .env
```

Revise os valores de `.env`. Os valores fornecidos são apenas para desenvolvimento; substitua especialmente `JWT_SECRET` e as credenciais antes de qualquer implantação não local.

Inicie API, worker, PostgreSQL e Redis:

```sh
make up
```

A API fica disponível em `http://localhost:8080` (ou na porta definida por `HTTP_PORT`). As migrações do banco são aplicadas pela inicialização da aplicação.

- Swagger UI: <http://localhost:8080/docs>
- Documento OpenAPI/Swagger: <http://localhost:8080/docs/doc.json>
- Health check: <http://localhost:8080/v1/health>
- `http://localhost:8080/` redireciona para a Swagger UI.

### Desenvolvimento com reload automático

```sh
make dev
```

O Compose de desenvolvimento monta o código no container e usa Air para recompilar e reiniciar API e worker quando os arquivos mudam. Alterações no código não exigem reconstruir a imagem a cada edição. Para parar esse stack:

```sh
make dev-down
```

### Executar os processos Go no host

Com `.env` configurado, inicie primeiro as dependências:

```sh
docker compose up -d db redis
```

Em terminais separados, execute API e worker:

```sh
go run ./cmd/api
go run ./cmd/worker
```

### Testes

```sh
go test ./...
```

Ou use `make test`.

## Configuração

`.env.example` lista as variáveis e seus valores de desenvolvimento. As principais configurações são:

| Variáveis | Finalidade |
| --- | --- |
| `APP_NAME`, `APP_ENV`, `APP_VERSION` | Identidade e ambiente da aplicação. |
| `HTTP_HOST`, `HTTP_PORT` | Endereço e porta da API. |
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE` | Conexão com PostgreSQL. No Compose, o host do banco é `db`. |
| `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD`, `REDIS_DB` | Conexão com Redis. No Compose, o host é `redis`. |
| `JWT_SECRET`, `JWT_EXPIRATION` | Assinatura JWT e validade do access token; use segredo forte fora do ambiente local. |
| `ASYNQ_QUEUE_NAME`, `ASYNQ_CONCURRENCY` | Nome da fila e concorrência do worker. |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_FROM_EMAIL`, `SMTP_FROM_NAME`, `SMTP_USE_TLS` | Envio de OTP por e-mail. Sem SMTP configurado, o desenvolvimento usa fallback em log. |
| `AUTH_LOGIN_MAX_ATTEMPTS`, `AUTH_LOGIN_BLOCK_MINUTES` | Proteção contra tentativas repetidas de login. |
| `AUTH_ALLOWED_ORIGINS` | Origens permitidas para refresh web baseado em cookie. |

Não versione `.env` nem use credenciais de exemplo em ambientes públicos. Consulte os comentários do `.env.example` para os detalhes de cada configuração.

## Usar a API

### Endereços e formatos

- Base local: `http://localhost:8080`.
- Prefixo das rotas de negócio: `/v1` (não há prefixo `/api/v1`).
- Interface interativa: `/docs`; especificação JSON: `/docs/doc.json`.
- As requisições e respostas são JSON, exceto uploads e downloads de arquivos.
- IDs são strings (ULID no modelo atual); timestamps usam RFC 3339.
- A maioria das respostas de negócio é envolvida em `{"data": ...}`. Health check, alguns fluxos de presença e erros de middleware podem ter formato próprio; `204` não tem corpo.

### Exemplo: verificar o serviço

```sh
curl -i http://localhost:8080/v1/health
```

### Exemplo: login mobile e rota autenticada

O login inicia a verificação OTP. Confirme o código recebido por e-mail para criar a sessão:

```sh
curl -X POST http://localhost:8080/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"atleta@example.ao","password":"sua-senha"}'
```

```sh
curl -X POST http://localhost:8080/v1/auth/login/verify \
  -H 'Content-Type: application/json' \
  -d '{"email":"atleta@example.ao","code":"123456","deviceName":"Android","platform":"mobile","rememberMe":false}'
```

Use o `access token` retornado na confirmação para chamar uma rota protegida:

```sh
curl http://localhost:8080/v1/me \
  -H 'Authorization: Bearer <access-token>'
```

Para clientes web, o refresh token é transportado em cookie `HttpOnly`; para mobile, o endpoint de refresh recebe `{"refreshToken":"<refresh-token>"}` no corpo. O endpoint `POST /v1/auth/refresh` faz a rotação do refresh token. Os logins e papéis são separados por canal:

| Canal | Rotas de autenticação | Papéis |
| --- | --- | --- |
| Aplicativo | `/v1/auth/...` | `athlete`, `instructor` |
| Painel web | `/v1/auth/web/...` | `staff`, `master` |
| Painel global | `/v1/auth/superadmin/...` | `superadmin` |

Rotas protegidas exigem `Authorization: Bearer <access-token>`. Além de autenticar, a API verifica o papel e, para operações de academia, o vínculo do utilizador à academia do token. A criação inicial da academia (`POST /v1/admin/academy`) é a exceção ao requisito de vínculo prévio.

## Rotas

`:` indica um parâmetro de caminho; substitua-o pelo ID real. As rotas abaixo são montadas sob `/v1`. A tabela apresenta as rotas registradas pelo servidor; a Swagger UI também permite experimentar as operações no ambiente local.

### Públicas e sessões

| Método | Rota | Acesso / finalidade |
| --- | --- | --- |
| `GET` | `/v1/health` | Público — estado do serviço e dependências. |
| `POST` | `/v1/auth/login` | Público — iniciar login mobile/app (atleta ou professor). |
| `POST` | `/v1/auth/login/resend-code` | Público — reenviar OTP do app. |
| `POST` | `/v1/auth/login/verify` | Público — validar OTP e iniciar sessão do app. |
| `POST` | `/v1/auth/invitations/accept` | Público — aceitar convite do app. |
| `POST` | `/v1/auth/web/login` | Público — iniciar login do painel web. |
| `POST` | `/v1/auth/web/login/resend-code` | Público — reenviar OTP web. |
| `POST` | `/v1/auth/web/login/verify` | Público — validar OTP web. |
| `POST` | `/v1/auth/web/invitations/accept` | Público — aceitar convite web. |
| `POST` | `/v1/auth/web/forgot-password` | Público — solicitar recuperação de senha web. |
| `POST` | `/v1/auth/web/reset-password` | Público — redefinir senha web. |
| `POST` | `/v1/auth/superadmin/login` | Público — iniciar login de superadmin. |
| `POST` | `/v1/auth/superadmin/login/resend-code` | Público — reenviar OTP de superadmin. |
| `POST` | `/v1/auth/superadmin/login/verify` | Público — validar OTP de superadmin. |
| `POST` | `/v1/auth/superadmin/forgot-password` | Público — solicitar recuperação de senha. |
| `POST` | `/v1/auth/superadmin/reset-password` | Público — redefinir senha de superadmin. |
| `POST` | `/v1/auth/refresh` | Público com refresh token — renovar tokens. |
| `POST` | `/v1/auth/logout` | Público com refresh token/cookie — encerrar a sessão. |
| `POST` | `/v1/auth/forgot-password` | Público — solicitar recuperação de senha do app. |
| `POST` | `/v1/auth/reset-password` | Público — redefinir senha do app. |
| `GET` | `/v1/auth/session` | Autenticado — consultar sessão atual. |
| `GET` | `/v1/auth/sessions` | Autenticado — listar sessões. |
| `POST` | `/v1/auth/logout-all-devices` | Autenticado — encerrar sessões em outros dispositivos. |
| `PATCH` | `/v1/auth/password` | Autenticado — alterar senha. |

### Administração da academia — `staff` e `master`

Todas as rotas abaixo exigem autenticação, papel `staff` ou `master` e vínculo à academia, exceto a rota inicial de criação de academia.

| Método | Rota | Finalidade |
| --- | --- | --- |
| `GET`, `PATCH` | `/v1/admin/academy` | Consultar ou atualizar a academia atual. |
| `POST` | `/v1/admin/academy` | Criar a academia inicial (bootstrap). |
| `GET`, `POST` | `/v1/admin/locations` | Listar ou criar unidades. |
| `GET`, `PATCH`, `DELETE` | `/v1/admin/locations/:id` | Consultar, atualizar ou remover unidade. |
| `GET`, `POST` | `/v1/admin/events` | Listar ou criar eventos. |
| `GET`, `PATCH`, `DELETE` | `/v1/admin/events/:id` | Consultar, atualizar ou remover evento. |
| `POST` | `/v1/admin/events/:id/publish` | Publicar evento. |
| `POST` | `/v1/admin/events/:id/cancel` | Cancelar evento. |
| `POST` | `/v1/admin/events/:id/finalize` | Finalizar evento. |
| `POST` | `/v1/admin/events/:id/open-check-in` | Abrir check-in manualmente. |
| `GET`, `POST` | `/v1/admin/events/:id/participants` | Listar ou adicionar participantes. |
| `PATCH`, `DELETE` | `/v1/admin/events/:id/participants/:participantID` | Atualizar ou remover participante. |
| `GET` | `/v1/admin/events/:id/attendance` | Listar presenças do evento. |
| `GET` | `/v1/admin/attendance` | Listar fila de presenças; aceita `event_id`. |
| `PATCH` | `/v1/admin/attendance/:id/confirm` | Confirmar presença. |
| `PATCH` | `/v1/admin/attendance/:id/justify` | Justificar ausência. |
| `POST`, `GET` | `/v1/admin/invitations` | Criar ou listar convites. |
| `POST` | `/v1/admin/invitations/:id/resend` | Reenviar convite. |
| `DELETE` | `/v1/admin/invitations/:id` | Revogar convite. |
| `GET` | `/v1/admin/athletes` | Listar atletas. |
| `PATCH` | `/v1/admin/athletes/:id` | Atualizar atleta. |
| `POST` | `/v1/admin/athletes/:id/documents` | Enviar documentos do atleta (`multipart/form-data`). |
| `GET` | `/v1/admin/athletes/:id/billing` | Consultar cobrança do atleta. |
| `GET` | `/v1/admin/athletes/:id/attendance` | Consultar presenças do atleta. |
| `GET` | `/v1/admin/athletes/:athleteID/attendance/summary` | Consultar resumo de frequência. |
| `GET` | `/v1/admin/instructors` | Listar professores. |
| `PATCH` | `/v1/admin/instructors/:id` | Atualizar professor. |
| `POST` | `/v1/admin/instructors/promote-athlete` | Promover atleta a professor. |
| `GET` | `/v1/admin/instructors/:id/attendance` | Consultar presenças do professor. |
| `GET` | `/v1/admin/staff` | Listar staff da academia. |
| `GET` | `/v1/admin/billing/plans` | Listar planos ativos. |
| `GET` | `/v1/admin/billing/overview` | Consultar visão geral de cobranças. |
| `POST` | `/v1/admin/billing/payments` | Registrar pagamento. |
| `GET` | `/v1/admin/billing/payments/:id/proof` | Visualizar comprovante. |
| `GET` | `/v1/admin/billing/payments/:id/proof/download` | Baixar comprovante. |
| `GET`, `POST` | `/v1/admin/graduations` | Listar ou criar graduações. |
| `GET`, `POST` | `/v1/admin/communications` | Listar ou criar comunicações. |
| `GET` | `/v1/admin/reports/metrics` | Consultar métricas. |

Uploads de documentos usam `multipart/form-data` e aceitam os campos PDF `enrollmentProof`, `paymentProof` e `nationalId`; o limite documentado é de 10 MiB por arquivo.

### Aplicativo do atleta — `athlete`

Todas exigem autenticação, papel `athlete` e vínculo a uma academia.

| Método | Rota | Finalidade |
| --- | --- | --- |
| `GET` | `/v1/me` | Consultar perfil. |
| `GET` | `/v1/me/membership` | Consultar membership e cobranças. |
| `GET` | `/v1/me/locations` | Listar unidades. |
| `GET` | `/v1/me/agenda` | Listar agenda. |
| `GET` | `/v1/me/training/:id` | Consultar treino/evento. |
| `GET` | `/v1/me/instructors` | Listar professores. |
| `GET` | `/v1/me/training/:id/attendance` | Consultar presenças. |
| `POST` | `/v1/me/training/:id/attendance/mark` | Registrar check-in com localização. |

### Aplicativo do professor — `instructor`

Todas exigem autenticação, papel `instructor` e vínculo a uma academia.

| Método | Rota | Finalidade |
| --- | --- | --- |
| `GET` | `/v1/professor/me` | Consultar perfil. |
| `GET` | `/v1/professor/locations` | Listar unidades. |
| `GET` | `/v1/professor/events` | Listar eventos. |
| `GET` | `/v1/professor/events/:id` | Consultar evento. |
| `GET` | `/v1/professor/events/:id/attendance` | Listar presenças do evento. |
| `POST` | `/v1/professor/events/:id/attendance/check-in` | Registrar check-in para participante. |
| `PATCH` | `/v1/professor/attendance/:id/confirm` | Confirmar presença. |

### Painel global — `superadmin`

Todas exigem autenticação e papel `superadmin`.

| Método | Rota | Finalidade |
| --- | --- | --- |
| `GET` | `/v1/superadmin/overview` | Consultar indicadores globais. |
| `GET`, `POST` | `/v1/superadmin/academies` | Listar ou criar academias. |
| `GET`, `PATCH` | `/v1/superadmin/academies/:id` | Consultar ou atualizar academia. |
| `POST` | `/v1/superadmin/academies/:id/staff` | Criar membro de staff. |
| `PATCH` | `/v1/superadmin/academies/:id/staff/:staffID/status` | Atualizar estado de membro. |
| `POST` | `/v1/superadmin/academies/:id/locations` | Criar unidade. |
| `PATCH` | `/v1/superadmin/academies/:id/locations/:locationID` | Atualizar unidade. |
| `POST` | `/v1/superadmin/academies/:id/plans` | Criar plano. |
| `PATCH` | `/v1/superadmin/academies/:id/plans/:planID` | Atualizar plano. |
| `GET` | `/v1/superadmin/users` | Listar utilizadores globais. |
| `PATCH` | `/v1/superadmin/users/:id/status` | Atualizar estado do utilizador. |

## Respostas e limites

- `200`: consulta ou operação concluída.
- `201`: recurso criado; check-in e upload também podem retornar esse status.
- `202`: check-in recebido fora do raio geográfico e pendente de validação.
- `204`: operação concluída sem corpo (por exemplo, algumas atualizações e remoções).
- `400`: entrada inválida ou validação de domínio rejeitada.
- `401`: token ausente, inválido ou sessão expirada.
- `403`: papel, vínculo à academia ou origem não autorizados.
- `404`: recurso não encontrado.
- `409`: conflito de estado ou regra de domínio.
- `429`: limite de requisições excedido.

O rate limiter usa Redis: até 100 requisições por minuto por utilizador (ou IP antes da autenticação) e até 500 por academia quando identificada. Ao atingir o limite, a resposta é `429` e inclui `Retry-After` e cabeçalhos `X-RateLimit-*`. Os limites e detalhes da resposta podem depender da configuração e do middleware ativo.

## Comandos úteis

| Comando | Ação |
| --- | --- |
| `make help` | Exibir os alvos disponíveis. |
| `make up` / `make down` | Iniciar ou parar o stack normal; `down` preserva volumes. |
| `make dev` / `make dev-down` | Iniciar ou parar o stack de desenvolvimento com Air. |
| `make build` | Construir a imagem da API. |
| `make ps` | Consultar estado dos containers. |
| `make logs`, `make api-logs`, `make worker-logs` | Acompanhar logs. |
| `make test` | Executar `go test ./...`. |
| `make migration name=add_feature` | Criar arquivos SQL de migração. |
| `make seed` | Carregar dados de demonstração; confira `scripts/seed_demo.sql` para os dados locais. |
| `make clean` | Remover containers **e volumes** — apaga os dados locais do PostgreSQL e Redis. |

## Estrutura do projeto

```text
cmd/
├── api/                 Entrada do processo HTTP
├── worker/              Entrada do processo de tarefas
└── config/              Configuração compartilhada pelos processos
internal/
├── api/                 Composição, servidor, rotas, middleware e Swagger UI
├── worker/              Composição e execução de tarefas
├── modules/             Domínios: academy, admin, auth, health, people, scheduling
├── postgres/            Conexão e migrações PostgreSQL
├── queue/asynq/         Integração com filas Asynq
├── redis/               Cliente Redis
└── uid/                 Geração de IDs
pkg/util/                Utilitários reutilizáveis
docs/                    Fontes Go e testes da especificação Swagger embarcada
scripts/                 Migrações e dados locais de demonstração
```

## 🔐 Considerações para implantação

- Troque todos os segredos e senhas de exemplo; nunca publique um `.env` real.
- Configure SMTP real para que OTP e convites sejam entregues por e-mail.
- Use HTTPS/TLS, restrinja CORS e `AUTH_ALLOWED_ORIGINS` às origens legítimas.
- Defina armazenamento persistente e protegido para documentos e comprovantes; não trate o filesystem efêmero do container como armazenamento de produção.
- Configure backups, monitoramento, limites de recursos e política de retenção do PostgreSQL e Redis.