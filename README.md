# Synergy — MVP

Hub de engajamento e gestão para times remotos. Este repositório é um monorepo com o
backend em Go (`apps/api`), o frontend em React (`apps/web`) e os testes de ponta a ponta
em Playwright (`apps/e2e`).

## O que está entregue

| Módulo | PRD |
| :--- | :--- |
| Times e membros, com RBAC e as regras de liderança (RN1/RN2) | 3.1 |
| Sorteio de Temas — dinâmica sem persistência | 3.2.1 |
| Brackets — chaves gravadas por quem gere, retomada ao recarregar e painel com histórico e nuvem de assuntos | 3.2.2 e 3.2.5 |
| Moving Motivators, com revisão a cada 90 dias | 3.2.3 |
| Radar do Time — agregado e mapa de calor individual | 3.2.4 |
| Conheça o Time (Personal Map) — hobby, música e banda visíveis ao time | 3.2.6 |
| Autogestão de conta: dados próprios e troca de senha | 3.3 |
| Gestão de acessos pelo Admin: papel, senha de terceiros e inativação | 3.4.1 a 3.4.3 |
| Login com SSO da Microsoft (Entra ID), opcional | 3.4.4 |
| Exportação em JSON para IA, com tokens de API do Gestor e do Admin | 3.5 |

Fora do MVP: **Metas**, **Dashboard / Behavioral Insights**, as demais práticas do
Management 3.0 (Kudo Box e Niko-Niko), o papel **Auditor** e as regras de
**gamificação** — `xp` e `level` existem no banco, nunca são alterados e por isso não
aparecem na interface. A lista completa, com o motivo de cada descarte, está em `PRD.md`,
seção 5.

---

## Como rodar localmente

Há dois caminhos. O de Docker não exige Go, Node nem PostgreSQL instalados e é o
mais curto para só ver o produto de pé; o nativo é o que se usa para desenvolver,
porque dá hot reload no front e rebuild rápido no back.

### Caminho A — Docker (um comando)

```bash
cp .env.example .env     # preencha POSTGRES_PASSWORD, JWT_SECRET e SEED_ADMIN_PASSWORD
docker compose up --build
# http://localhost:8080
```

Sobe PostgreSQL, seed, API e frontend. O compose **recusa subir** sem aquelas três
senhas — é deliberado. Detalhes, comandos do dia a dia e o que cada serviço faz
estão na [seção 7](#7-docker).

### Caminho B — nativo (desenvolvimento)

Precisa de Go 1.27, Node 24 e PostgreSQL 17 na máquina (ver *Pré-requisitos*).

**1. Banco** — uma vez só:

```sql
CREATE ROLE synergy LOGIN PASSWORD 'synergy';
CREATE DATABASE synergy OWNER synergy;
```

As migrations são embutidas no binário e aplicadas sozinhas quando a API sobe.

**2. API** (`apps/api`) — em um terminal:

```powershell
# Windows
cd apps\api
.\scripts\seed.ps1    # migrations + Admin inicial (idempotente)
.\scripts\dev.ps1     # http://localhost:8080
```

```bash
# Linux/macOS/WSL
cd apps/api
export DATABASE_URL="postgres://synergy:synergy@localhost:5432/synergy?sslmode=disable"
export JWT_SECRET="dev-secret-synergy-mvp"
export SEED_ADMIN_PASSWORD="synergy123"
go run ./cmd/seed
go run ./cmd/api
```

A API lê a configuração **direto das variáveis de ambiente** — não há loader de
`.env` no projeto; o `apps/api/.env.example` é só referência.

**3. Front** (`apps/web`) — em outro terminal:

```bash
cd apps/web
cp .env.example .env    # VITE_API_URL=http://localhost:8080
npm install
npm run dev             # http://localhost:5173
```

**4. Entrar** — `admin@synergy.dev` com a senha usada no seed (padrão `synergy123`).

### Verificando

| Checagem | Esperado |
| :--- | :--- |
| `curl http://localhost:8080/health` | `{"data":{"status":"ok"}}` |
| `http://localhost:5173` (ou `:8080` no Docker) | tela de login do Synergy |
| Login com o usuário do seed | vai para a lista de Times |

Se algo não subir, os casos comuns são: PostgreSQL parado ou credencial diferente
do `DATABASE_URL`; `JWT_SECRET` ausente (a API recusa subir sem ele); só uma das
parte das três variáveis `MS_*` definida (ver [seção 4.3](#43-quando-algo-não-funciona)); e,
no Windows corporativo, o antivírus bloqueando binários novos — o que o item
*Máquinas com antivírus corporativo restritivo*, logo abaixo, explica.

---

## Pré-requisitos

| Ferramenta | Versão usada |
| :--- | :--- |
| Go | 1.27 |
| Node.js | 24 (npm 11) |
| PostgreSQL | 17 |

---

## 1. Banco de dados

Crie o banco e o usuário da aplicação:

```sql
CREATE ROLE synergy LOGIN PASSWORD 'synergy';
CREATE DATABASE synergy OWNER synergy;
```

As migrations são embutidas no binário e aplicadas automaticamente na subida da API
(e também pelo comando de seed) — não é preciso rodar nenhuma ferramenta externa.

## 2. Backend (`apps/api`)

A API lê a configuração **direto das variáveis de ambiente** — o `.env.example` serve de
referência, mas não é carregado automaticamente (não há loader de `.env` no projeto).

### Windows (recomendado): use os scripts

Os scripts em `apps/api/scripts/` já definem as variáveis de desenvolvimento e contornam
a restrição de antivírus descrita abaixo:

```powershell
cd apps\api
.\scripts\seed.ps1    # migrations + usuário Admin inicial (idempotente)
.\scripts\dev.ps1     # sobe a API em http://localhost:8080
.\scripts\test.ps1    # testes das regras de negócio (RN1/RN2)
```

### Outros ambientes

```bash
cd apps/api
export DATABASE_URL="postgres://synergy:synergy@localhost:5432/synergy?sslmode=disable"
export JWT_SECRET="dev-secret-synergy-mvp"
export SEED_ADMIN_PASSWORD="synergy123"

go run ./cmd/seed   # migrations + admin inicial
go run ./cmd/api    # http://localhost:8080
go test ./...       # testes (não precisam de banco)
```

### ⚠️ Máquinas com antivírus corporativo restritivo

Em ambientes com política de reputação de executáveis (regra tipo *"block executable
files unless they meet a prevalence, age, or trusted list criterion"*), **`go run` e
`go test ./...` falham com "Acesso negado"**: ambos compilam e executam o binário na
hora, e executáveis novos são barrados até ganharem idade/prevalência.

Os scripts `dev.ps1` e `seed.ps1` funcionam porque compilam para um caminho fixo fora
do `%TEMP%`. Já os **binários de teste continuam sendo bloqueados** nessas máquinas —
`test.ps1` detecta a situação e explica as saídas:

1. Pedir ao TI exclusão de antivírus para a pasta de build do Go;
2. Rodar os testes na CI;
3. Rodar em WSL ou container (binário Linux, fora do alcance da política).

## 3. Frontend (`apps/web`)

```bash
cd apps/web
cp .env.example .env   # VITE_API_URL aponta para a API
npm install
npm run dev            # http://localhost:5173
```

Acesse com o usuário criado no seed (padrão: `admin@synergy.dev`).

---

## 4. SSO da Microsoft (opcional)

O login com **"Entrar com Microsoft"** (Entra ID) convive com o login por e-mail e senha.
Sem as variáveis abaixo, o botão simplesmente não aparece e nada muda.

A regra que organiza o resto: **a Microsoft diz quem a pessoa é; o Synergy diz se ela pode
entrar**. Não há provisionamento automático — sem cadastro feito pelo Admin, o acesso é
recusado com a orientação de procurar o administrador (PRD seção 3.4.4).

### 4.1. App registration no Entra

Em **entra.microsoft.com** → *Identity* → *Applications* → *App registrations* →
**New registration** (os nomes mudam entre versões do portal):

| Campo | Valor | Por quê |
| :--- | :--- | :--- |
| Name | `Synergy` | aparece na tela de consentimento |
| Supported account types | **single tenant** (só este diretório) | é o que impede conta Microsoft de fora da organização |
| Redirect URI | plataforma **Web** + a raiz do app (`https://synergy.apps.db1group.com`, `http://localhost:5173`) | a troca do código pelo token é feita pela API, com o client secret |

Depois de criar, a página *Overview* mostra os dois IDs que a aplicação usa:
**Application (client) ID** e **Directory (tenant) ID**. Em *Certificates & secrets*, gere um
**client secret** (o valor só aparece uma vez). Em *Token configuration*, vale adicionar o
claim opcional **`email`** — sem ele o Entra pode não enviar o e-mail, e a API cai no
`preferred_username` (que num tenant corporativo é o mesmo endereço).

Não marque as caixas de *implicit grant* ("Access tokens"/"ID tokens"): são de um fluxo
antigo. O aplicativo usa apenas `openid`, `profile` e `email` — **não acessa o Microsoft
Graph**, então não lê e-mail, arquivo ou calendário de ninguém.

O fluxo, de ponta a ponta:

1. o botão leva a página ao login da Microsoft (Authorization Code + PKCE);
2. a Microsoft devolve a pessoa à raiz do app com um código de uso único;
3. o front entrega o código à API (`POST /api/v1/auth/microsoft`);
4. a API troca o código pelo ID token **com o secret**, valida o token (assinatura, emissor,
   client ID, tenant e validade), confere o cadastro pelo e-mail e devolve a sessão.

### 4.2. Configuração

Tudo fica no ambiente da **API** (em produção, no `.env` da raiz que vai no pacote):

| Variável | Segredo? |
| :--- | :--- |
| `MS_TENANT_ID` | não — o front a recebe em `GET /api/v1/auth/config` |
| `MS_CLIENT_ID` | não — idem |
| `MS_CLIENT_SECRET` | **sim** — nunca sai da API e nunca vai para o git; expira, e precisa ser renovado no Entra |

As três vão juntas: com só parte delas a API recusa subir. Nada depende do build do front.

```powershell
# Backend (apps/api) — no shell, antes de .\scripts\dev.ps1
$env:MS_TENANT_ID = '<Directory (tenant) ID>'
$env:MS_CLIENT_ID = '<Application (client) ID>'
$env:MS_CLIENT_SECRET = '<valor do client secret>'
```

### 4.3. Quando algo não funciona

| Sintoma | Causa provável |
| :--- | :--- |
| A API não sobe, reclamando de `MS_TENANT_ID` | só parte das três variáveis foi definida, ou veio o nome do domínio no lugar do Directory ID (GUID) |
| O botão não aparece | variáveis `MS_*` vazias no ambiente da API — confira `GET /api/v1/auth/config`: `"microsoft": null` é SSO desligado |
| "a Microsoft recusou o login (AADSTS7000215)" | client secret errado ou expirado — gere outro no Entra e atualize `MS_CLIENT_SECRET` |
| "a Microsoft recusou o login (AADSTS50011)" | o endereço do app não está entre os redirect URIs do app registration |
| "o login com a Microsoft expirou ou foi iniciado em outra aba" | a volta da Microsoft não corresponde ao login desta aba — basta tentar de novo |
| "não há cadastro no Synergy para *e-mail*" | funcionou como esperado: falta o Admin cadastrar aquele e-mail |
| "esta conta Microsoft não pertence à organização configurada" | login com conta de outro tenant (ou conta pessoal) |
| "o login com a Microsoft não pôde ser validado" | client ID divergente entre front e API, ou app registration alterado |
| Erro 500 no login por SSO | a API não conseguiu falar com o Entra — é falha de infraestrutura, e é 500 de propósito para não parecer credencial inválida |

---

## 5. Deploy

### ⚠️ O frontend exige fallback para o `index.html`

O app usa `BrowserRouter` (URLs limpas, sem `#`), então rotas como `/perfil` e
`/times/<id>` **existem apenas no navegador** — não há arquivo com esses nomes no disco.
Se o servidor não estiver configurado, acessar `https://seudominio/perfil` direto (ou dar
F5 nessa página) devolve **404 do servidor**, embora a navegação por dentro do app
funcione. O dev server do Vite já trata isso; produção precisa da regra explícita.

A configuração é: **toda rota desconhecida devolve `index.html`**, e o React Router
resolve o resto.

### `VITE_API_URL` é resolvida no build, não em runtime

O Vite substitui a variável pelo valor literal durante `npm run build`. Portanto ela
precisa estar definida **no momento de buildar** — mudá-la depois no servidor não tem
efeito algum.

```bash
cd apps/web

# API no mesmo domínio, atrás de proxy (dispensa CORS): deixe o valor vazio
echo "VITE_API_URL=" > .env.production

# API em outro domínio:
# echo "VITE_API_URL=https://api.seudominio.com" > .env.production

npm run build          # gera apps/web/dist/
```

| Valor | Requisições vão para |
| :--- | :--- |
| vazio (ou `/`) | mesma origem do frontend — `/api/v1/…` |
| `https://api.seudominio.com` | esse domínio (exige `CORS_ALLOWED_ORIGINS` na API) |
| variável ausente | `http://localhost:8080` — o padrão de desenvolvimento |

Barras finais são removidas automaticamente, então `https://api.seudominio.com/` também
funciona. Grave o arquivo **sem BOM**: um `.env` com BOM faz o Vite ignorar a chave
silenciosamente e cair no padrão de desenvolvimento (`Set-Content -Encoding utf8` no
PowerShell 5.1 escreve BOM — use `-Encoding utf8NoBOM`, o `echo` acima, ou o VS Code).

### Exemplo com nginx (frontend + proxy da API no mesmo domínio)

```nginx
server {
    listen 80;
    server_name synergy.exemplo.com;

    root /var/www/synergy;   # conteúdo de apps/web/dist
    index index.html;

    # SPA: rota desconhecida devolve o index.html para o React Router resolver
    location / {
        try_files $uri $uri/ /index.html;
    }

    # Os assets têm hash no nome, então podem ter cache longo
    location /assets/ {
        expires 1y;
        add_header Cache-Control "public, immutable";
    }

    # API no mesmo domínio — com isso não há CORS a configurar
    location /api/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host              $host;
        proxy_set_header X-Real-IP         $remote_addr;
        proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

O equivalente em outras hospedagens: `_redirects` com `/* /index.html 200` (Netlify),
`rewrites` para `/index.html` (Vercel), *Error Document* apontando para `index.html`
(S3 + CloudFront), `navigationFallback` (Azure Static Web Apps) ou `web.config` com
regra de *rewrite* (IIS).

### Variáveis da API em produção

| Variável | Cuidado |
| :--- | :--- |
| `DATABASE_URL` | usuário sem privilégio de superusuário; TLS ativo (`sslmode=require`) |
| `JWT_SECRET` | segredo forte e exclusivo do ambiente — trocá-lo invalida as sessões ativas |
| `CORS_ALLOWED_ORIGINS` | só o domínio real do frontend; desnecessário se a API estiver atrás do mesmo domínio |
| `API_PORT` | a porta que o proxy encaminha |
| `MS_TENANT_ID` / `MS_CLIENT_ID` | opcionais e não secretas; o front as lê da API (`/auth/config`), e o redirect URI de produção tem que estar no app registration |
| `MS_CLIENT_SECRET` | **secreta**; obrigatória junto com as duas acima; tem data de expiração no Entra |

As migrations são aplicadas automaticamente na subida da API, então o deploy não tem
passo manual de banco. Rode `./cmd/seed` uma única vez, para criar o Admin inicial.

---

## 6. Testes

| Camada | Onde | Comando | O que cobre |
| :--- | :--- | :--- | :--- |
| Unitários (Go) | `apps/api` | `.\scripts\test.ps1` | regras de negócio: RN1/RN2, papéis, Borda, validação do token do Entra |
| Ponta a ponta | `apps/e2e` | `npm test` | produto montado: API + front + PostgreSQL rodando de verdade |

```bash
cd apps/e2e
npm install     # só na primeira vez
npm test        # sobe API e front se não estiverem no ar
```

A suíte padrão do `apps/e2e` **não altera o banco** — pode rodar com o app aberto na tela.
Os testes que criam registro ficam num projeto separado e opt-in (`npm run test:residuo`),
porque a API não tem `DELETE` de time. Detalhes em `apps/e2e/README.md`.

---

## 7. Docker

A pilha inteira — PostgreSQL, API e frontend — sobe com um comando. É o caminho
mais curto para rodar em outra máquina sem instalar Go, Node nem PostgreSQL, e
também contorna a restrição de antivírus do Windows: o binário é Linux e nasce
dentro do container.

```bash
cp .env.example .env     # preencha as três senhas
docker compose up --build
# http://localhost:8080
```

O compose **recusa subir** sem `POSTGRES_PASSWORD`, `JWT_SECRET` e
`SEED_ADMIN_PASSWORD`. É deliberado: valor padrão que ninguém troca é como a
maior parte dos vazamentos começa.

### Imagem única (plataformas que exigem Dockerfile na raiz)

O `Dockerfile` **na raiz do repositório** existe para plataformas que recebem um
`.zip`, constroem um Dockerfile na raiz e rodam **um container**. Ele junta as
duas metades: o front é compilado com Node e a **própria API em Go o entrega**, na
mesma porta em que atende `/api`. Sem nginx, um processo só.

```bash
docker build -t synergy .
docker run -p 8080:8080   -e DATABASE_URL="postgres://usuario:senha@host:5432/synergy?sslmode=require"   -e JWT_SECRET="..."   -e SEED_ADMIN_PASSWORD="..."   synergy
```

| Variável | Obrigatória | Observação |
| :--- | :--- | :--- |
| `DATABASE_URL` | **sim** | a imagem **não** traz PostgreSQL; o banco é externo |
| `JWT_SECRET` | **sim** | a API recusa subir sem ele |
| `SEED_ADMIN_PASSWORD` | na 1ª subida | cria o Admin inicial; sem ela o passo é pulado |
| `PORT` ou `API_PORT` | não | a plataforma costuma injetar `PORT`; o padrão é 8080 |
| `STATIC_DIR` | não | já vem apontada para `/app/web` na imagem |

#### ⚠️ `prisma/schema.prisma` não é código morto

Há um `prisma/schema.prisma` na raiz com um `datasource` de cinco linhas. **A
aplicação não o usa** — o schema real são as migrations SQL embutidas no binário
Go. Ele existe porque a detecção automática do portal interno da DB1 hoje só
reconhece projetos **Node com Prisma**: sem esse arquivo o portal não identifica
que o app precisa de banco, não provisiona o PostgreSQL e não injeta
`DATABASE_URL` — e o container sobe e morre com *"DATABASE_URL é obrigatória"*.

Não apague achando que é sobra de outro projeto. Quando a detecção do portal
passar a reconhecer monorepo Go, ele pode sair.

O `.zip` enviado à plataforma deve **excluir `node_modules`, `dist` e `.git`** — sem
eles o pacote cai de dezenas de MB para poucos, e o build não aproveitaria nada
disso de qualquer forma (a imagem reinstala e recompila tudo).

### O que sobe

| Serviço | Papel | Porta no host |
| :--- | :--- | :--- |
| `postgres` | banco, em volume nomeado (sobrevive a `down`, sai com `down -v`) | nenhuma |
| `seed` | cria o Admin inicial e sai; idempotente, roda a cada `up` | — |
| `api` | binário Go estático, usuário não-root | nenhuma |
| `web` | `dist` do Vite servido por nginx, com proxy de `/api` | `WEB_PORT` (8080) |

**Só o frontend expõe porta.** A API e o banco conversam pela rede interna do
compose — o equivalente ao `listen_addresses = localhost` do ambiente local.

### Duas decisões que explicam o resto

**Front e API na mesma origem.** O nginx da imagem `web` encaminha `/api` para a
API, então o navegador vê tudo como um site só e **não há CORS para configurar**.
É por isso que `VITE_API_URL` vai vazia no build.

**A ordem importa na primeira subida.** `seed` e `api` aplicam migrations, e
rodá-las ao mesmo tempo seria uma corrida. Por isso a API só parte depois que o
seed termina com sucesso, e o front só depois que a API responde ao healthcheck.

### SSO da Microsoft no Docker

Preencha `MS_TENANT_ID`, `MS_CLIENT_ID` e `MS_CLIENT_SECRET` no `.env`: eles
chegam à API como variáveis de ambiente, e o front lê o que precisa da API.
Acrescente `http://localhost:8080` aos redirect URIs do app registration.

### Comandos do dia a dia

```bash
docker compose logs -f api          # acompanhar a API
docker compose up --build web       # rebuildar só o front (após mudar VITE_*)
docker compose down                 # parar, preservando o banco
docker compose down -v              # parar e APAGAR o banco
docker compose exec postgres psql -U synergy -d synergy   # abrir o psql
```

---

## Arquitetura

### Backend — camadas (dependências sempre para dentro)

```text
handler  →  usecase  →  domain  ←  repository
```

* **`internal/domain`** — entidades, enums e as interfaces de repositório. Sem dependências externas.
* **`internal/usecase`** — regras de negócio (RN1 e RN2 vivem aqui) e autorização por escopo.
* **`internal/repository`** — implementação PostgreSQL (pgx) + migrations embutidas.
* **`internal/handler`** — rotas, DTOs, middlewares e tradução de erro de domínio → status HTTP.
* **`internal/auth`** / **`internal/config`** — detalhes técnicos (bcrypt, JWT, env) mantidos fora das camadas de negócio.

### Regras de negócio do épico

* **RN1** — todo time tem exatamente **1 Gestor Principal** e no máximo **1 Gestor de Apoio**.
  * O time nasce com o seu Gestor Principal na mesma transação.
  * O Gestor Principal não pode ser removido nem rebaixado: só sai por **transferência de liderança**.
  * Garantido também no banco por índices únicos parciais (defesa em profundidade).
* **RN2** — apenas os **Gestores do próprio time** (ou o Admin global) administram os membros.

### Papéis

`ADMIN`, `GESTOR` e `COLABORADOR` estão implementados. `AUDITOR` existe no enum, mas está
**fora do escopo do MVP**: não recebe sessão nem regras de permissão por enquanto.

---

## Endpoints

| Método | Rota | Acesso |
| :--- | :--- | :--- |
| GET | `/` | público — identifica o serviço |
| GET | `/health` | público |
| POST | `/api/v1/auth/login` | público |
| POST | `/api/v1/auth/microsoft` | público — troca o ID token do Entra pela sessão do Synergy (seção 4) |
| GET | `/api/v1/me` | autenticado |
| PATCH | `/api/v1/me` | autenticado — edita nome, hobby, música e banda próprios (música e banda ausentes = mantidas) |
| PATCH | `/api/v1/me/password` | autenticado — troca a própria senha (exige a atual) |
| GET | `/api/v1/me/motivators` | autenticado — Moving Motivators próprio |
| PUT | `/api/v1/me/motivators` | autenticado — substitui a ordenação dos 10 motivadores |
| GET | `/api/v1/me/api-tokens` | Admin, Gestor — tokens de API próprios, sem o segredo (só sessão do navegador) |
| POST | `/api/v1/me/api-tokens` | Admin, Gestor — gera um token; a resposta traz o token **uma única vez** |
| DELETE | `/api/v1/me/api-tokens/{tokenId}` | Admin, Gestor — revoga um token próprio |
| GET | `/api/v1/export/teams` | Admin, Gestor, por sessão **ou token de API** — times que a pessoa gere, em JSON |
| GET | `/api/v1/export/teams/{teamId}/people` | Gestores do time / Admin, por sessão **ou token de API** — pessoas do time com perfil e os 3 motivadores principais |
| GET | `/api/v1/users` | Admin, Gestor |
| POST | `/api/v1/users` | Admin |
| PATCH | `/api/v1/users/{userId}/status` | Admin — ativa ou inativa um acesso |
| PATCH | `/api/v1/users/{userId}/role` | Admin — altera o papel global |
| POST | `/api/v1/users/{userId}/reset-password` | Admin — redefine a senha de outro usuário |
| GET | `/api/v1/teams` | autenticado (Admin vê todos) — cada time traz `myRole`, o papel de quem pediu |
| POST | `/api/v1/teams` | Admin, Gestor |
| GET | `/api/v1/teams/{teamId}` | membros do time / Admin |
| PATCH | `/api/v1/teams/{teamId}` | Gestores do time / Admin |
| POST | `/api/v1/teams/{teamId}/archive` | Gestores do time / Admin |
| GET | `/api/v1/teams/motivators` | Admin, Gestor — Radar consolidado dos times que a pessoa gere |
| GET | `/api/v1/teams/{teamId}/motivators` | Gestores do time / Admin — Radar agregado |
| GET | `/api/v1/teams/personal-map` | autenticado — Conheça o Time de todos os times ativos da pessoa (Admin: todos) |
| GET | `/api/v1/teams/{teamId}/personal-map` | membros do time / Admin — Conheça o Time de um time |
| GET | `/api/v1/teams/brackets/dashboard` | Admin, Gestor — painel do Brackets dos times que a pessoa gere (cada chave conta uma vez) |
| GET | `/api/v1/teams/{teamId}/brackets/dashboard` | Gestores do time / Admin — painel do Brackets do time; `?period=` aceita `30`, `90` (padrão) ou `all` |
| POST | `/api/v1/brackets` | Admin, Gestor — registra uma chave para times que a pessoa gere |
| GET | `/api/v1/brackets/open` | autenticado — última chave aberta de quem conduz (204 se não houver) |
| GET | `/api/v1/brackets/{bracketId}` | quem conduziu, Gestores dos times da chave, Admin |
| PUT | `/api/v1/brackets/{bracketId}/choices` | quem conduziu — substitui as escolhas; campeão calculado no servidor |
| GET | `/api/v1/teams/{teamId}/members` | membros do time / Admin |
| POST | `/api/v1/teams/{teamId}/members` | Gestores do time / Admin |
| PATCH | `/api/v1/teams/{teamId}/members/{userId}` | Gestores do time / Admin |
| DELETE | `/api/v1/teams/{teamId}/members/{userId}` | Gestores do time / Admin |
| POST | `/api/v1/teams/{teamId}/transfer-principal` | Gestor Principal / Admin |

Todas as respostas usam o envelope `{ "data": … }` ou `{ "error": { "code", "message" } }`,
inclusive rota não encontrada (404) e método não permitido (405).

Abrir a raiz da API no navegador devolve a identificação do serviço — as rotas de negócio
ficam sob `/api/v1` e exigem `Authorization: Bearer <token>`.

### Exportação para IA

Gere o token em **Meu perfil → Tokens de API** (Gestor e Admin) e chame:

```bash
curl -H "Authorization: Bearer syn_..." https://<host>/api/v1/export/teams
curl -H "Authorization: Bearer syn_..." https://<host>/api/v1/export/teams/<teamId>/people
```

O token só funciona nas rotas `/export`, é só leitura e segue o acesso atual de quem o
gerou (PRD seção 3.5). Para uma IA fora da rede da DB1, o app precisa de acesso externo
liberado no portal.
