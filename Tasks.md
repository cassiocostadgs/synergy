# ✅ tasks.md — Synergy MVP

> Gerado a partir de `PRD.md`, `CLAUDE.md` e `DESIGN-SYSTEM.md` (2026-09-08).
> Escopo inicial: RBAC + Épico 3.1 (Gestão de Times e Membros) + App Shell. As fases 4.1 a
> 4.5 foram acrescentadas depois, conforme cada demanda apareceu — Dinâmicas, Autogestão,
> Gestão de Acessos e SSO da Microsoft. O escopo atual, consolidado, está no `README.md`.
>
> **Decisões confirmadas (2026-09-08):**
> - Banco de dados = **PostgreSQL** (via `pgx`, conforme `CLAUDE.md`).
> - Modelo `Team`/`TeamMember` formalizado no `PRD.md` (seção 4).
> - Papel **Auditor** fora do MVP (reservado no enum, sem regras de permissão).
> - Épico **Dashboard/Behavioral Insights** pós-MVP (só o componente visual de KPI Card entra agora).
>
> **Revisão de escopo (2026-09-09):** o épico de **Dinâmicas** deixou de estar integralmente
> fora do MVP. O **Sorteio de Temas** entrou como *feature em avaliação* — se não tiver
> aderência, será removida; foi entregue sem persistência de propósito, o que mantém a
> remoção barata. Ver Fase 4.1 e `PRD.md` seção 3.2. As quatro práticas nomeadas (Kudo Box,
> Niko-Niko, Personal Map e Moving Motivators) e o módulo de **Metas** continuam fora de escopo.
>
> **Status da implementação (2026-09-09):** Fases 0–4.1 concluídas e verificadas; Fase 5 parcial.
> Ver [Estado da verificação](#-estado-da-verificação) ao final.

---

## Fase 0 — Fundamento do Monorepo

### Backend (`apps/api`)
- [x] Inicializar módulo Go (`go mod init`) e estrutura `cmd/api/main.go`
- [x] Criar esqueleto de camadas em `internal/`: `domain/`, `usecase/`, `repository/`, `handler/`
- [x] Configurar servidor HTTP (router chi, middlewares de log e recovery)
- [x] Configurar conexão com **PostgreSQL** (pgxpool) via variáveis de ambiente
- [x] Configurar sistema de migrations — runner próprio com `embed` + tabela `schema_migrations`
- [x] Middleware de autenticação (JWT) e middleware de autorização por `Role`
- [x] Padronizar formato de erro/response HTTP (envelope `{data}` / `{error}`)
- [x] Configurar CORS para consumo pelo `apps/web`

### Frontend (`apps/web`)
- [x] Inicializar projeto Vite + React 19 + TypeScript
- [x] Configurar Tailwind 4 com tokens do tema **Neon Tokyo** (`@theme` em `src/index.css`)
- [ ] ~~Instalar/configurar Shadcn~~ → **substituído**: os componentes de `components/ui.tsx` foram
      escritos à mão sobre Tailwind, já no visual Neon Tokyo (o CLI do Shadcn é interativo e
      seus defaults não batem com a paleta custom). Revisitar se o time preferir a base do Shadcn.
- [x] Configurar fonte `Sora` (Google Fonts) + Material Symbols
- [x] Estrutura de pastas: `components/`, `features/`, `services/`, `types/`
- [x] Cliente HTTP global em `services/httpClient.ts` com token e tradução de erros
- [x] Roteamento (React Router 7) com rotas protegidas por `Role`

### DevOps / Qualidade
- [x] Lint + format — `oxlint` no front, `go vet` no back
- [ ] `golangci-lint` (não instalado no ambiente; `go vet` cobre o básico)
- [ ] Pipeline de CI básico (build + testes) para os dois apps
- [x] `.env.example` para API e Web

---

## Fase 1 — Modelo de Dados e Autenticação

- [x] Modelar entidade `User` (id, name, email, password_hash, role, created_at)
- [x] Modelar entidade `Profile` (userId, hobby, xp, level) — 1:1 com `User`
- [x] Modelar entidades `Team` e `TeamMember` (formalizadas no `PRD.md`, seção 4)
  - `Team`: id, nome, `status` (`TeamStatus`: ACTIVE/ARCHIVED), created_at
  - `TeamMember`: teamId, userId, `role` (`TeamRole`: GESTOR_PRINCIPAL/GESTOR_APOIO/COLABORADOR)
- [x] Migrations correspondentes (`0001_init`), com índices únicos parciais reforçando a RN1
- [x] Endpoint de login/autenticação (emissão de JWT + bcrypt)
- [x] Seed inicial (usuário Admin) — `cmd/seed`

---

## Fase 2 — RBAC (Admin / Gestor / Colaborador)

- [x] Enum `Role` no domínio com os 4 valores do PRD; autorização implementada apenas para
      `ADMIN`, `GESTOR` e `COLABORADOR` — `AUDITOR` é barrado no login e no middleware
- [x] Usecase de checagem de permissão por papel e por escopo (Gestor só age no próprio time)
- [x] Handler + middleware para proteger rotas por papel (`RequireAuth` / `RequireRole`)
- [x] Frontend: guard de rotas (`RequireAuth`/`RequireRole`) e ocultação condicional de ações na UI

---

## Fase 3 — Épico: Gestão de Times e Membros

### Regras de negócio
- [x] **RN1:** exatamente 1 Gestor Principal e no máximo 1 Gestor de Apoio
  - [x] Time criado junto com o seu Gestor Principal (mesma transação)
  - [x] Bloqueio de 2º Gestor Principal e de 2º Gestor de Apoio
  - [x] Gestor Principal não pode ser removido nem rebaixado — só sai por transferência
  - [x] `TransferPrincipal` atômico (rebaixa o atual, promove o novo)
- [x] **RN2:** apenas Gestores do próprio time (ou Admin) administram membros

### Backend
- [x] `domain`: interfaces de repositório de `Team`/`TeamMember`
- [x] `usecase`: criar, editar, arquivar time
- [x] `usecase`: adicionar membro, alterar papel, remover, transferir liderança
- [x] `repository`: implementação PostgreSQL das interfaces
- [x] `handler`: endpoints REST + DTOs
- [x] Testes de unidade das regras RN1/RN2 — **32 testes, todos passando**

### Frontend (`features/teams`)
- [x] `api/teamsApi.ts`: chamadas HTTP de time e de membros
- [x] `hooks/`: `useTeams`, `useTeamMembers` (loading, erro e recarga)
- [x] `ui/TeamsPage`: listagem de times + KPIs + criação
- [x] `ui/`: formulário de criação e de renomeação de time
- [x] `ui/TeamMembersPage`: painel de membros (tabela do padrão 4.4 do Design System)
  - [x] Ações: adicionar, alterar papel, transferir liderança, remover
  - [x] Badges de papel e status do time
- [x] Feedback de erro da API refletindo as violações de RN1/RN2 na tela

---

## Fase 4 — App Shell (Design System "Neon Tokyo")

- [x] `SideNavBar` (w-64 fixa, logo + subtítulo, Material Symbols, item ativo com glow)
- [x] Rodapé da sidebar com ação rápida (Sair)
- [x] `TopNavBar` (sticky, `justify-between`, navegação central, avatar e papel do usuário)
- [x] `BottomNavBar` flutuante no mobile
- [x] Componente `KPI Card` genérico (glassmorphism + glow) reutilizável
- [x] Tema dark aplicado globalmente com a paleta e a malha futurista de fundo
- [x] ~~Tela de perfil exibindo XP/Level~~ → **revertido em 2026-09-09.** Os widgets de nível,
      experiência e barra de progresso foram removidos do perfil (e o "Nível N" do cabeçalho):
      nenhum caminho de código altera XP ou nível, então todo usuário exibiria "nível 1 / 0 XP"
      para sempre, e a régua de progresso era um valor arbitrário meu, não regra de produto.
      O dado continua no banco e em `GET /me`; a tela volta quando a Gamificação for especificada.

---

## Fase 4.1 — Épico: Dinâmicas e Facilitação (PRD seção 3.2)

Escopo entrou depois do planejamento inicial, como **feature em avaliação**: se não houver
aderência, é removida. Por isso nasceu sem persistência — a remoção não deixa dado órfão.

### Sorteio de Temas — concluído
- [x] Rota `/sorteio` e item "Sorteio" no menu lateral (visível a todos os papéis)
- [x] Roleta em SVG com a paleta neon, ponteiro fixo e resultado destacado
- [x] Vencedor sorteado **antes** da animação; a roda gira até ele
  - [x] Verificado por cálculo independente: 897 casos (2–24 temas, 3 rodadas), zero divergência entre o sorteado e o setor sob o ponteiro
  - [x] Rotação sempre progride para frente entre sorteios
  - [x] Distribuição uniforme conferida (300 mil sorteios, desvio máximo 0,32%)
- [x] Validações: até 20 caracteres por tema, de 2 a 24 temas, sem repetidos, linhas vazias ignoradas
- [x] Rótulos invertidos na metade esquerda da roda e fonte proporcional à quantidade de setores
- [x] Roda congelada durante o giro (editar o texto no meio da animação não faz o resultado divergir do desenho)
- [x] Acessibilidade: resultado anunciado via `aria-live`; `prefers-reduced-motion` entrega o resultado sem animação, com aviso na tela

### Pendências, caso o módulo prove aderência
- [ ] Decidir quem pode sortear (hoje é qualquer usuário autenticado, sem restrição de papel)
- [ ] Temas cadastrados por time, para não redigitar a cada ritual
- [ ] Histórico de sorteios (evitar repetir tema toda semana)
- [ ] Testes automatizados da fórmula de rotação e das validações (hoje verificados por script pontual, fora da suíte)

### Brackets — concluído
- [x] Rota `/brackets` e item "Brackets" no menu lateral
- [x] Lógica pura em `features/brackets/bracket.ts`, sem React nem dependências — testável isoladamente
- [x] **Byes:** chave cresce até a próxima potência de 2 e a diferença vira passagem direta (5 opções → chave de 8 com 3 byes); a tela avisa quantos byes haverá antes de criar
- [x] Chave **derivada** das escolhas, não mutada — trocar um vencedor anterior invalida automaticamente as escolhas seguintes que dependiam dele
- [x] Tema (60 caracteres), de 2 a 16 opções, até 40 caracteres cada, sem repetidas
- [x] Embaralhamento opcional da primeira rodada (ligado por padrão), que é também o sorteio de quem recebe bye
- [x] Rodadas nomeadas (Oitavas, Quartas, Semifinal, Final); campeão destacado e anunciado por `aria-live`
- [x] Ações "Recomeçar" (mantém a chave, limpa as escolhas) e "Nova chave"
- [x] Verificado por script independente sobre o módulo real: 11 tamanhos de chave (2 a 16), torneio completo para 8 tamanhos com a propriedade **nº de opções − 1 cliques**, o caso de invalidação em cascata e 8 casos de borda da validação

### Pendências, caso o módulo prove aderência
- [x] Persistência da chave: gravada a cada clique e retomada ao recarregar, para Gestor e Admin (Fase 4.10)
- [ ] Testes automatizados da lógica de chaveamento (hoje verificados por script pontual, fora de suíte)

### Moving Motivators — concluído (PRD seção 3.2.3)

Primeira prática nomeada do Management 3.0. **Diferente dos dois jogos anteriores: é dado
pessoal e é persistido** — perder ao recarregar não faria sentido num perfil.

- [x] Migration `0003_motivators`: enum `motivator` com os 10 valores e tabela `user_motivators`
- [x] Modelo **normalizado** (uma linha por motivador) em vez de JSON — o banco garante as invariantes e habilita agregação por time em SQL
- [x] `domain`: `Motivator`, lista canônica, `MotivatorRanking`, `MotivatorRepository`
- [x] `repository`: `Replace` apaga e regrava em transação única (um UPDATE posição a posição violaria a unicidade no meio do caminho)
- [x] `usecase`: exige **permutação completa dos 10**; recusa lista parcial, repetida ou desconhecida
- [x] `GET /api/v1/me/motivators` e `PUT /api/v1/me/motivators` (PUT porque substitui, não mescla)
- [x] Frontend: bloco no perfil com arraste **e** setas — só o arraste deixaria a dinâmica inacessível por teclado e falharia em toque
- [x] Top 3 destacado, data do último preenchimento, botão Desfazer, aviso para quem nunca respondeu
- [x] Cliente HTTP e CORS passaram a aceitar `PUT`
- [x] **9 testes unitários** novos (total do backend: **70**)
- [x] Verificado de ponta a ponta: validações (400 para parcial/vazia/repetida/inválida), persistência, regravação sem acumular, isolamento entre usuários, e as restrições do banco recusando posição duplicada e fora de 1..10

### Revisão a cada 90 dias — concluído
- [x] `PeriodoRevisaoDias = 90` e os cálculos no **domínio**, não no frontend — a regra tem uma fonte da verdade só
- [x] `DiasDesdeResposta`, `PrecisaRevisar` e `DiasParaRevisar`, com corte **inclusivo** no 90º dia
- [x] Contagem por períodos completos de 24h (não por virada de calendário) e proteção contra relógio para trás
- [x] API expõe `daysSinceAnswer`, `daysUntilReview`, `reviewPeriodDays` e `needsReview`
- [x] Tela mostra "respondido há N dias · próxima revisão em M dias"; ao vencer, faixa de alerta com os dias de atraso
- [x] Salvar zera o contador
- [x] **5 testes unitários** no pacote `domain`, um deles cobrindo 7 faixas de tempo (total do backend: **75**, em 2 pacotes)
- [x] Verificado contra o banco com respostas retrodatadas: 0, 45, 89, 90 e 120 dias

### Decisões registradas (2026-09-10)
- **Gestor verá os motivadores do time, pelo Dashboard** — não pela tela de perfil. Entra junto com o Dashboard, que segue não especificado (PRD seção 5).
- **Sem histórico de respostas.** Guarda-se apenas a data da última. Se a evolução no tempo passar a interessar, vira épico próprio.

### Radar do Time — concluído (PRD seção 3.2.4)

- [x] `GET /api/v1/teams/{teamId}/motivators` — placar agregado do time
- [x] `domain.AgregarMotivators`: contagem de Borda (1º = 10 pontos, 10º = 1), lógica pura e testável
- [x] `repository.FindByUsers`: uma consulta só para todos os membros, em vez de uma por pessoa
- [x] Reaproveita `requireTeamManager` do `TeamUseCase` em vez de duplicar a regra de acesso
- [x] ~~Somente agregado~~ → **revertido em 2026-09-10 por decisão de produto:** a resposta passou a incluir o ranking individual de cada membro, para alimentar o **mapa de calor**. O controle de acesso (Admin e Gestor do próprio time) é o que sustenta a exposição
- [x] Mapa de calor individual: matriz pessoa × motivador, células coloridas por faixa (1–3 alta, 4–7 média, 8–10 baixa), substituindo a tabela de placar
- [x] Colunas ordenadas pela força no time, para as células de alta prioridade se agruparem à esquerda
- [x] Todos os colaboradores aparecem, inclusive quem não respondeu (linha tracejada) e quem tem revisão vencida (ícone ao lado do nome)
- [x] **Gestores ficam fora do Radar** (decisão de 2026-09-10): fora da matriz, do gráfico, dos destaques e da cobertura — os números refletem exatamente o que está na tela. Estado vazio próprio para time só com gestores
- [x] Gráfico ocupa metade do espaço (duas colunas iguais)
- [x] **Filtro por colaborador** em lista de seleção (`Select`) com os colaboradores do time, validado contra o time corrente — trocar de time descarta uma seleção que não existe mais
- [x] **Gráfico reage ao filtro sobrepondo** a série da pessoa (polígono tracejado em ciano) ao do time, que fica atenuado; legenda aparece só quando há duas séries. Sem chamada nova ao backend: a conversão de colocação em força (`11 - posição`) é a mesma contagem de Borda, e com um respondente não há média a fazer
- [x] Filtro não recalcula o que é do time (polígono, destaques, cobertura) — a comparação pessoa × time é o objetivo da tela. Pessoa sem resposta não gera linha e a tela avisa
- [x] Verificado contra os dados reais do Squad Neon: a média das forças individuais calculadas no cliente coincide com o score agregado do backend em todos os 10 motivadores (diferença 0,000000)
- [x] **Corrigido: seletor de time listava times sem acesso.** `GET /teams` devolve todos os times que a pessoa integra, então um Gestor que fosse simples colaborador em outro time via aquele time no seletor e recebia 403 ao escolhê-lo. A listagem passou a informar `myRole` por time, e o seletor filtra pelos que a pessoa gere (Admin vê todos). Estado vazio próprio para Gestor que não gere nenhum time
- [x] Resposta com revisão vencida continua contando no placar, mas a pessoa entra em pendentes
- [x] Rota `/radar` e item "Radar" no menu, restritos a Admin e Gestor
- [x] Frontend: gráfico de radar em SVG puro (sem biblioteca), placar com barras, KPIs de cobertura e lista de pendentes
- [x] **11 testes unitários** novos (total do backend: **100**, em 2 pacotes)
- [x] Verificado por HTTP: Colaborador **403**, Admin e Gestor do time **200**, e a soma dos scores igual a 55 — propriedade da contagem de Borda que valida a fórmula

### Dados de demonstração
Semeadas respostas aleatórias para os 4 membros do Squad Neon, com datas distribuídas de
propósito (5, 40, 75 e 105 dias) para a tela exibir tanto "em dia" quanto revisão vencida.

### Pendências
- [x] ~~Decidir se o Gestor pode ver o ranking individual~~ → **decidido: pode**, via mapa de calor (PRD seção 3.2.4)
- [x] Layout calibrado com o exemplo enviado (mapa de calor) e compactado para caber sem rolagem em 1080p
- [x] ~~Avisar o colaborador que o gestor vê a resposta dele~~ → **decisão de 2026-09-10: não é necessário.** O acesso do gestor ao ranking individual é intencional e não requer aviso na tela do colaborador. Reabrir se a equipe de gente/RH pedir transparência explícita.

### Demais práticas Management 3.0 — fora de escopo
- [ ] Kudo Box e Niko-Niko seguem sem regra de negócio, modelo de dados ou tela (PRD seção 5). O Personal Map foi especificado (Fase 4.9)

---

## Fase 4.2 — Autogestão de Conta (PRD seção 3.3)

- [x] `PATCH /api/v1/me` — usuário edita nome e hobby próprios
- [x] `PATCH /api/v1/me/password` — troca da própria senha exigindo a atual
- [x] `domain`: `UpdateName`, `UpdatePassword` e `UpdateHobby` nas interfaces de repositório
- [x] `repository`: implementação PostgreSQL dos três métodos
- [x] `usecase`: `UpdateMe` e `ChangePassword`, com as validações (nome obrigatório, 120 caracteres, senha mínima de 8, nova diferente da atual)
- [x] E-mail, papel global e XP fora do que o próprio usuário pode alterar (`UpdateMeInput` não expõe esses campos)
- [x] Frontend: formulários de dados e de senha na tela de perfil
- [x] Frontend: "Manter sessão neste dispositivo" no login — `localStorage` quando marcado, `sessionStorage` quando não
- [x] Frontend: Credential Management API para o navegador oferecer salvar a senha (Chrome/Edge; degrada silenciosamente onde não há suporte)
- [x] **19 testes unitários** novos de autenticação, perfil e cadastro (total do backend: **51**)

### Pendências relacionadas
- [ ] Recuperação de senha por e-mail ("esqueci minha senha") — o reset pelo Admin cobre o caso comum, mas se o único Admin perder a senha ainda depende do banco
- [ ] Revogação de sessão ao trocar ou redefinir a senha (hoje os tokens emitidos seguem válidos até expirar)
- [ ] Troca de e-mail com fluxo de confirmação

---

## Fase 4.3 — Inativação de Acessos (PRD seção 3.4)

- [x] Migration `0002_user_status`: enum `user_status`, coluna `status` com default `ACTIVE` e índice
- [x] `domain`: `UserStatus`, `User.Status`, `User.IsActive()`, `UpdateStatus` e `LeadsActiveTeam`
- [x] `repository`: implementação PostgreSQL, com listagem ordenando ativos primeiro
- [x] `usecase.SetUserStatus` — restrito ao Admin, com as guardas:
  - [x] Admin não inativa o próprio acesso
  - [x] não inativa Gestor Principal de time **ativo** (líder de time arquivado pode)
  - [x] usuário inativo não entra em time nem lidera (contrapartida em `AddMember` e `assertCanBePrincipal`)
  - [x] vínculos com times preservados na inativação
- [x] **Revogação imediata:** `EnsureActive` é consultado pelo middleware em cada requisição autenticada — o token já emitido para de valer na hora, sem esperar expirar
- [x] `PATCH /api/v1/users/{userId}/status` (Admin) e `status` no DTO de usuário
- [x] Frontend: coluna de situação, linhas de inativos esmaecidas, botões Inativar/Reativar com confirmação, contagem de inativos no subtítulo
- [x] Frontend: usuários inativos filtrados dos seletores de membro e de Gestor Principal
- [x] **10 testes unitários** novos (total do backend: **61**)

### Decisão registrada
O middleware passou a consultar o banco por requisição (leitura por chave primária). Era a
alternativa a uma inativação que só surtiria efeito quando o token expirasse — para uma ação
de segurança, atraso de horas equivale a não funcionar.

---

## Fase 4.4 — Papel e senha de terceiros pelo Admin (PRD seção 3.4.1 e 3.4.2)

Motivação concreta: em três ocasiões a falta desses recursos obrigou a alterar o banco
direto para tarefas triviais de administração.

- [x] `PATCH /api/v1/users/{userId}/role` — Admin altera o papel global
- [x] `POST /api/v1/users/{userId}/reset-password` — Admin define nova senha sem informar a antiga
- [x] `domain`: `UpdateRole` e `ManagesActiveTeam` (papel de gestão em time ativo, Principal **ou** Apoio)
- [x] Guardas de papel: Admin não altera o próprio; não rebaixa a Colaborador quem gere time ativo (time arquivado pode); `AUDITOR` recusado
- [x] Guardas de senha: mínimo de 8 caracteres; **Admin não redefine a própria por aqui** — usa o perfil, que exige a senha atual, para que sessão roubada não tranque o dono fora
- [x] Resposta 204 sem corpo no reset: a senha nunca é ecoada de volta
- [x] Frontend: botões "Papel" e "Senha" por linha na tela de Usuários, com diálogos e confirmação de senha
- [x] **13 testes unitários** novos (total do backend: **88**)
- [x] Verificado por HTTP: as 6 guardas retornando 409/400/403, promoção e rebaixamento reais, e o fluxo completo de reset (204 → nova senha entra, antiga é recusada)

---

## Fase 4.5 — Login com SSO da Microsoft (PRD seção 3.4.4)

Decisões tomadas antes de codar: **MSAL no front** (em vez de a dança do OAuth acontecer no
backend), **login por senha mantido para todos** como rede de segurança, e **vínculo pelo
`oid` do Entra** gravado no primeiro login.

- [x] `POST /api/v1/auth/microsoft` — rota pública, recebe o ID token e devolve a **mesma**
      resposta do login por senha
- [x] `internal/auth/microsoft.go`: validação do ID token com JWKS do tenant — assinatura
      (só RS256), `iss`, `aud` igual ao client ID, `tid` igual ao tenant, `exp` obrigatório
      e folga de 1 min para desvio de relógio
- [x] Cache de chaves públicas com recarga na rotação e **intervalo mínimo de 5 min**, para
      token com `kid` inventado não virar enxurrada de requisições à Microsoft
- [x] JWKS indisponível devolve **500, não 401**: "credencial inválida" quando o problema é
      nosso manda o usuário procurar defeito no lugar errado
- [x] `usecase.permitirSessao` compartilhada pelos dois caminhos de login (inativo e papel
      fora do MVP) — com as checagens copiadas, a próxima regra entraria só em um deles
- [x] Vínculo por `oid`: primeiro login casa por e-mail e grava; dali em diante o `oid` tem
      precedência (e-mail renomeado no Entra continua entrando)
- [x] E-mail reaproveitado por outra conta do Entra é **recusado** — passar entregaria o
      histórico de uma pessoa a outra
- [x] Código de erro próprio `SSO_SEM_CADASTRO` (403) com o **e-mail usado** na mensagem;
      diferente do login por senha, aqui citar o endereço não vaza nada, porque quem chegou
      lá já provou ser dono da caixa postal
- [x] `microsoft_oid` (migration 0004) com `UNIQUE` — no PostgreSQL vários NULL não
      conflitam, então não precisou de índice parcial
- [x] Nome do Synergy **não** é sobrescrito pelo do token: o usuário edita o próprio nome
- [x] `MS_TENANT_ID`/`MS_CLIENT_ID` validadas na subida — as duas juntas, e em GUID (nome de
      domínio no lugar do Directory ID falharia só em produção, como "token inválido")
- [x] Frontend: botão com a marca da Microsoft, MSAL inicializado ao montar a tela (para o
      navegador não bloquear o popup), cache do MSAL limpo após cada tentativa, cancelamento
      tratado como desistência e não como erro
- [x] MSAL carregado por `import()` dinâmico: bundle principal segue em ~308 kB e os ~284 kB
      da biblioteca só baixam na tela de login
- [x] **28 testes unitários** novos (16 do validador, com chave RSA real e JWKS local; 12 do
      caso de uso) — total do backend: **132**
- [x] Tokens recusados nos testes: assinado com outra chave, algoritmo trocado para HMAC,
      audience de outro app, emissor de outro tenant, `tid` divergente, expirado, sem `exp`,
      sem `oid` e sem e-mail utilizável

**Revisão (10/12/2026) — troca do código na API.** O app registration da DB1 é do tipo
*Web*, com client secret. Nesse tipo a Microsoft não entrega token ao navegador, e o login
pelo MSAL nunca concluía em produção. O MSAL saiu:

- [x] Front leva a página ao login da Microsoft (Authorization Code + PKCE, sem popup) e,
      na volta, confere o `state` e entrega código + `code_verifier` à API
- [x] `POST /api/v1/auth/microsoft` passa a receber `{code, codeVerifier, redirectUri}`; a
      API troca o código no endpoint de token com `MS_CLIENT_SECRET` e aplica ao ID token as
      mesmas cinco checagens de antes
- [x] Recusa da Microsoft chega à tela com o código AADSTS (secret expirado, redirect URI não
      cadastrado…); Microsoft fora do ar continua 500
- [x] `MS_CLIENT_SECRET` obrigatória junto com os dois IDs; o bundle perdeu os ~284 kB do MSAL

**Revisão (10/12/2026) — troca do código na API.** O app registration da DB1 é do tipo
*Web*, com client secret. Nesse tipo a Microsoft não entrega token ao navegador, e o login
pelo MSAL nunca concluía em produção. O MSAL saiu:

- [x] Front leva a página ao login da Microsoft (Authorization Code + PKCE, sem popup) e,
      na volta, confere o `state` e entrega código + `code_verifier` à API
- [x] `POST /api/v1/auth/microsoft` passa a receber `{code, codeVerifier, redirectUri}`; a
      API troca o código no endpoint de token com `MS_CLIENT_SECRET` e aplica ao ID token as
      mesmas cinco checagens de antes
- [x] Recusa da Microsoft chega à tela com o código AADSTS (secret expirado, redirect URI não
      cadastrado…); Microsoft fora do ar continua 500
- [x] `MS_CLIENT_SECRET` obrigatória junto com os dois IDs; o bundle perdeu os ~284 kB do MSAL

### Pendências

- [ ] **Teste ponta a ponta com a Microsoft** — depende do app registration no Entra da DB1.
      Até lá, o SSO fica desligado por ausência das variáveis e a tela de login não muda
- [ ] Cadastro "somente SSO" (usuário sem senha utilizável), se o SSO virar o caminho padrão
- [ ] Papel e time a partir de grupos do Entra — hoje quem define é o Admin, dentro do Synergy

---

## Fase 4.6 — Testes de ponta a ponta (`apps/e2e`)

Camada em **Playwright**, em pasta própria no mesmo nível de `api` e `web`: ela não pertence
a nenhum dos dois, e sim à integração entre eles. Roda contra API, front e PostgreSQL de
verdade.

- [x] `apps/e2e/` com três projetos: `api` (contrato/RBAC sem navegador), `web` (interface) e
      `web-com-residuo` (opt-in)
- [x] **60 testes** na suíte padrão (27 de API + 33 de interface) + 3 na opt-in
- [x] **A suíte padrão não altera o banco** — dá para rodar com o app aberto sem sujar dado de
      demonstração. Só a opt-in cria registro, porque a API não tem DELETE de time
- [x] Cenário preparado pela API, não pela tela: um teste de Radar não quebra porque o
      formulário de criar time mudou
- [x] Nada de nome de time ou membro fixo no código — os testes descobrem pela API quem gere
      o quê e quem respondeu
- [x] Sobe API e front sozinho quando não estão no ar (`webServer` com `reuseExistingServer`)
- [x] Usa o **Chrome instalado** em vez do Chromium do Playwright: o download do CDN não
      completa na rede da DB1 (timeout no ZIP)
- [x] Cobertura: login e sessão (incluindo "manter sessão" em sessionStorage), RBAC por
      papel, Radar (seletor de times geridos, gestor fora da matriz, filtro + sobreposição),
      Sorteio, Brackets (regressão do campeão prematuro), perfil e Moving Motivators
- [x] Invariantes do Radar pela API: soma de Borda = 55, cobertura consistente, 10 posições
      sem repetição, e a série individual do cliente reproduzindo o score do servidor

### O que a suíte pegou

- **Nada de errado no produto.** As 4 rodadas de falha foram todas defeito de teste meu:
  nome acessível do bloco de perfil, ícone entrando no `innerText` do menu, `addInitScript`
  reinjetando o token depois do logout, e um teste que promovia a Gestor de Apoio alguém com
  papel global de Colaborador — a API recusou corretamente, com a mensagem certa
- [x] Essa recusa virou teste: promover Colaborador global a Gestor de Apoio mostra o motivo
      na tela

### Pendências

- [ ] Rodar na CI (hoje é local; a CI precisaria de PostgreSQL e de um banco só dela)
- [ ] Banco de teste isolado — exigiria `ALTER ROLE synergy CREATEDB`, que hoje o usuário da
      aplicação não tem. Com ele, a suíte opt-in deixaria de ter resíduo

---

## Fase 4.7 — Radar consolidado e tela sem rolagem (PRD seção 3.2.4)

### Todos os meus times, somados

- [x] `GET /api/v1/teams/motivators` — Radar consolidado dos times que a pessoa gere
      (todos os ativos, para o Admin); primeira opção do seletor de time
- [x] **A soma é do servidor**, não do cliente: a contagem de Borda já vive no domínio, e
      refazê-la no front criaria duas fórmulas para divergirem na primeira mudança
- [x] **Cada pessoa conta uma vez** mesmo estando em dois times somados — senão a resposta
      dela pesaria o dobro da de um colega
- [x] **Quem gere qualquer um dos times fica de fora**, mesmo sendo colaborador em outro:
      no conjunto, a separação entre quem observa e quem é observado precisa valer no conjunto
- [x] Cada linha da matriz passa a mostrar o time da pessoa no lugar do papel
- [x] `radarDeMembros` extraído: as duas visões divergem só em quem entra na conta; daí para
      frente é o mesmo código
- [x] **10 testes unitários** novos (total do backend: **141**) + **6 de API** e **3 de
      interface** no `apps/e2e` (total: **69**)

### Tela sem rolagem

- [x] O conteúdo do Radar é uma coluna de altura de viewport; o mapa de calor rola por dentro
- [x] **Só `8rem` é subtraído** — cabeçalho do app e respiros do `main`, as únicas partes
      de altura fixa. O título NÃO entra na conta: com os filtros ao lado ele ocupa uma linha
      em tela larga e duas em tela estreita, e um valor fixo erraria em uma das duas
- [x] O gráfico tem teto de altura em `svh`: sendo SVG com proporção intrínseca, ele encolhe
      inteiro e continua centrado, sem cortar rótulo
- [x] Faixa de pendências com teto e rolagem própria, para uma lista grande não empurrar o resto
- [x] Medido em 6 resoluções (1024×700 a 1920×1040): **zero rolagem** em todas, com o gráfico
      indo de 155px a 511px de altura
- [x] Teste de interface que falha se a página voltar a rolar

### Ajustes depois de ver a tela rodando

- [x] **Célula do nome enxuta:** saíram o "(Colaborador)" — que se repetia em toda linha,
      porque gestor não entra no Radar — e o ícone de revisão vencida, que dizia o mesmo que
      o KPI "Revisões vencidas" e a faixa de atenção. Na visão consolidada fica o nome do time
- [x] **Gráfico com piso de altura (`shrink-0` + 12rem):** era item de um flex e cedia espaço
      para o botão e os destaques, chegando a **75px** numa janela de 620px. O gráfico é o
      assunto da tela — quando não couber, quem rola é a página
- [x] Coluna passou de `h` para `min-h`: ocupa a tela inteira, mas cresce quando o gráfico
      exige, em vez de espremê-lo
- [x] Subtítulo encurtado: com os filtros ao lado, o texto longo quebrava o cabeçalho em duas
      linhas a partir de 1280px e comia 76px — exatamente o que faltava para caber
- [x] Dois testes de regressão: gráfico com no mínimo 180px em janela de 620px, e a célula do
      nome sem papel nem ícone

### Segunda rodada: a tela do notebook

O relato de "o mapa de calor ainda rola" veio de um **1280x800 com escala de 150%**, que dá
ao navegador uma viewport de ~**853x440 px de CSS** — menor que a de um tablet. Nessa
largura o layout nem entrava no breakpoint `lg`: empilhava tudo e a página rolava **846px**.

- [x] Layout de duas colunas e orçamento de altura passaram de `lg` para **`md`** (768px)
- [x] Desconto por breakpoint: `11rem` em md (a barra flutuante reserva 6rem embaixo) e
      `8rem` em lg (a lateral dispensa essa reserva). Um valor só errava em um dos dois
- [x] **Gráfico dimensionado pelo container, não por viewport:** `flex-1` com piso de 10rem
      dentro do cartão. A conta por `svh` era frágil justamente porque o respiro do `main`
      muda com o breakpoint
- [x] Em janela baixa (≤760px) os três cartões de KPI viram **uma linha de texto** com os
      mesmos números, os destaques e a nota do mapa somem, e o respiro do `main` encolhe
- [x] `PageHeader` ganhou `subtitleOptional`: no Radar o subtítulo some em janela baixa, o
      que faz os filtros voltarem para a linha do título (vale ~104px). **É opt-in porque em
      Brackets o subtítulo carrega estado** ("Disputa encerrada") — a suíte pegou isso
- [x] `min-h-fit` na coluna e `min-h-0` só no cartão que rola por dentro: sem isso o SVG
      vazava para fora do cartão e os cartões passavam por cima da faixa de pendências

**Rolagem medida depois desta rodada:** zero em 853x500, 1024x587, 1066x550, 1280x620,
1280x720, 1366x768, 1440x900 e 1920x1040. No caso extremo do notebook (853x440) sobram
18px na visão de um time e ~90px na consolidada, que tem a faixa de pendências a mais.

> **Para quem usa 1280x800 com escala de 150%:** reduzir o zoom do navegador para 80% (ou a
> escala do Windows para 125%) leva a viewport a ~1066x550, onde a tela cabe inteira com
> folga. Não é contorno de bug — é que 440px de altura útil é menos do que um dashboard com
> gráfico e matriz consegue ocupar.

### Terceira rodada: guia de ajuda e a regressão da tela grande

- [x] **Guia "Os 10 motivadores"** em `features/motivators/ui/AjudaDeMotivadores.tsx`: botão de
      ajuda ao lado dos filtros, com sigla, nome, descrição e a explicação da escala. Vive em
      `motivators` e não em `radar` porque descreve a prática — o perfil pode reusar
- [x] `Dialog` ganhou **Esc** e clique no fundo para fechar, que faltavam em todos os diálogos
- [x] **Corrigida regressão:** a visão consolidada voltou a rolar em 1920. O cartão do gráfico
      tinha perdido o `min-h-0` (para parar um vazamento anterior), e **um SVG reivindica como
      altura mínima a que a própria proporção pede** — isso travava a linha inteira, que não
      conseguia devolver espaço quando a faixa de pendências aparecia
- [x] Modelo final: a linha e o cartão do gráfico podem encolher (`min-h-0`); quem garante que
      o gráfico não some é o **wrapper com piso de altura**, que cede em degraus conforme a
      janela encurta (10rem → 6rem abaixo de 560px → 5rem abaixo de 480px)
- [x] Os degraus usam faixas que **não se sobrepõem** (`min-height` + `max-height`): com dois
      media queries casando ao mesmo tempo, quem vence depende da ordem que o Tailwind gera —
      e o piso menor nunca aplicava
- [x] Medido nas **duas visões** (um time e consolidada) em 10 resoluções, de 853x440 a
      1920x1040: **rolagem zero em todas**, e o gráfico dentro do cartão em todas
- [x] Dois testes novos: a consolidada não rola em 1920x945, e a ajuda lista os dez e fecha
      com Esc

> **Lição para a próxima tela densa:** `min-h-0` não é detalhe de ajuste fino. Ele decide
> quem pode ceder espaço, e um elemento com proporção intrínseca (SVG, imagem, vídeo) sem ele
> trava a cadeia inteira de flex acima dele.

> **Menu não foi estreitado.** Chegou a ser oferecido, mas a largura da barra lateral não
> compra altura — e era altura que faltava. O que resolveu foi o orçamento vertical acima.

---

## Fase 4.8 — Empacotamento em Docker

- [x] `apps/api/Dockerfile` — dois estágios; binário estático (`CGO_ENABLED=0`), imagem
      final Alpine com usuário não-root e healthcheck em `/health`
- [x] `ca-certificates` na imagem da API **não é opcional**: a validação do token do Entra
      baixa as chaves públicas por HTTPS, e sem os certificados o SSO falharia com 500
- [x] `apps/web/Dockerfile` — build com Node, entrega com nginx; a imagem final não tem
      Node, node_modules nem código-fonte
- [x] `apps/web/nginx.conf` — fallback de SPA, cache longo nos assets com hash e
      `no-cache` no `index.html`, e proxy de `/api` para a API
- [x] Proxy com `resolver 127.0.0.11` e `proxy_pass $variavel$request_uri`: sem o resolver
      o nginx fixaria o IP da API na subida; com variável, ele não repassa a URI sozinho
- [x] `docker-compose.yml` — PostgreSQL com volume nomeado, seed idempotente, API e front
- [x] **Só o front expõe porta.** Banco e API ficam na rede interna do compose
- [x] Ordem na primeira subida: o seed roda as migrations e sai; a API só parte depois
      (`service_completed_successfully`), evitando duas migrations concorrentes
- [x] O compose **aborta** sem `POSTGRES_PASSWORD`, `JWT_SECRET` e `SEED_ADMIN_PASSWORD`
      (sintaxe `${VAR:?mensagem}`) — endereça a preocupação com senha padrão registrada
      na conversa sobre credenciais
- [x] `.dockerignore` nos dois apps, barrando `.env` e `node_modules` do contexto

### Publicação no portal interno (2026-09-14)

- [x] `Dockerfile` **na raiz**: o portal recebe um `.zip`, constrói um Dockerfile na raiz e
      roda **um container** — os Dockerfiles por app servem ao compose, não a ele
- [x] Imagem única: o front é compilado com Node e a **própria API o entrega**, na mesma porta
      em que atende `/api`. Um processo, sem nginx dentro do container
- [x] `STATIC_DIR` liga essa entrega e fica **desligada por padrão** — em desenvolvimento quem
      serve o front é o Vite, e a API não deve saber que existe um `dist` em algum lugar
- [x] A API passou a aceitar `PORT`, convenção das plataformas que escolhem a porta
- [x] **6 testes de unidade** do handler de estáticos (total do backend: **147**): fallback do
      BrowserRouter, envelope JSON em `/api/` inexistente, cache dos assets e do index,
      travessia de diretório e método inválido
- [x] Verificado em execução sem Docker, com o binário e `STATIC_DIR` apontando para o `dist`
- [x] `prisma/schema.prisma` na raiz — **não usado pela aplicação**. A detecção do portal só
      reconhece projetos Node com Prisma; sem ele o banco não é provisionado, `DATABASE_URL`
      não é injetada e o container morre na subida. Orientação do time da plataforma

### Pendências

- [ ] **Build nunca executado:** não há Docker instalado na máquina de desenvolvimento. O
      YAML foi validado por parser e os caminhos conferidos, mas `docker compose up` ainda
      não rodou nenhuma vez
- [ ] Imagem da API não tem `HEALTHCHECK` alternativo para bases sem shell — hoje depende
      do `wget` do BusyBox
- [ ] Publicação das imagens num registry e pipeline de CI

---

## Fase 4.9 — Personal Map: Conheça o Time (PRD seção 3.2.6)

> Especificado e implementado em 2026-12-02. Hobby, música e banda ficam em texto livre
> e são visíveis para quem divide um time com a pessoa. **Falta executar** os testes Go
> e a suíte E2E (ver "Pendências" abaixo).

### Backend
- [x] Migration `0005_personal_map`: colunas `favorite_song` e `favorite_artist` em `profiles` (nulas; o limite de 120 caracteres fica no caso de uso, como o do hobby)
- [x] `domain`: campos no `Profile`, tipos `PersonalInfo` e `PersonalMapEntry`; `UpdateHobby` deu lugar a `UpdatePersonalInfo`, e entrou `ListPersonalMap` no `ProfileRepository`
- [x] `PATCH /api/v1/me` aceita `favoriteSong` e `favoriteArtist`, com trim, limite de 120 caracteres e string vazia gravada como nulo. **Campo ausente mantém o valor gravado**, para um cliente antigo não apagar o que a pessoa preencheu
- [x] `GET /api/v1/teams/{teamId}/personal-map`: pessoas ativas do time, com nome, hobby, música e banda
- [x] `GET /api/v1/teams/personal-map`: consolidado dos times ativos da pessoa (Admin: todos os ativos), com cada pessoa uma vez e a lista dos times dela
- [x] Autorização no caso de uso (`PersonalMapUseCase`): **qualquer membro** do time ou Admin; os demais recebem 403. Time arquivado → 409, checado **depois** do vínculo, para quem é de fora não descobrir nada
- [x] Uma consulta só (`team_members` + `users` ativos + `LEFT JOIN profiles`), sem uma ida ao banco por time
- [x] A resposta **não inclui** e-mail, papel nem motivadores
- [x] 10 testes de unidade em `personal_map_test.go`: membro vê (gestor incluído), não membro recebe 403, Admin vê qualquer time, time inexistente, inativo de fora, arquivado de fora, consolidado sem duplicatas e sem vazar time alheio, sem time, campos ausentes mantidos e limite em caracteres (não em bytes)

### Frontend (`features/personal-map`)
- [x] Perfil: campos de música e banda/artista ao lado do hobby, com o aviso "visíveis para as pessoas dos seus times"
- [x] Rota `/conheca-o-time` e item "Conheça o Time" no menu para **todos os papéis**
- [x] Seletor de time com "Todos os meus times", que é o padrão quando a pessoa está em mais de um time; o badge dos times aparece no card só na visão consolidada
- [x] Grade de cards por pessoa, com "(você)" no próprio card; estado "ainda não contou"; estado vazio para quem não tem time; convite para preencher quando o próprio card está vazio

### E2E
- [x] API (`tests/api/personal-map.spec.ts`): membro vê o time com gestores incluídos e sem gente de fora, payload sem e-mail nem papel, 403 para não membro, Admin vê qualquer time, consolidado sem duplicatas e só com times ativos
- [x] Web (`tests/web/conheca-o-time.spec.ts`): abrir pelo menu e achar o próprio card; aviso de visibilidade no perfil. Menu do Colaborador passou a conferir o item novo
- [x] Gravação pelo perfil **não** entrou no E2E web: mudaria o que os colegas de demonstração veem. A gravação está coberta pelos testes de unidade

### Pendências
- [ ] **Executar `go test ./...`**: compila (`go vet` limpo), mas a política da máquina de desenvolvimento bloqueia a execução dos binários de teste ("Acesso negado"), o que vale para todos os pacotes, não só para os novos
- [ ] **Executar a suíte E2E** com a pilha de pé (typecheck passa)
- [ ] Dados de demonstração com música e banda, para a tela não estrear vazia

---

## Fase 4.10 — Brackets com registro e painel (PRD seções 3.2.2 e 3.2.5)

> Especificado e implementado em 2026-12-02. Muda a decisão de 2026-09-09 (sem
> persistência): o Brackets passa a gravar, e o Sorteio de Temas continua sem gravar.
> **Falta executar** os testes Go e a suíte E2E (ver "Pendências").

### Backend: registro
- [x] Migration `0006_brackets`: tabelas `bracket_sessions` e `bracket_session_teams`. Índice parcial `(created_by, updated_at DESC) WHERE finished_at IS NULL` para a retomada e índice em `team_id`. `CHECK` garante que campeão e conclusão andam juntos
- [x] `domain/bracket.go`: **lógica de chaveamento portada** de `features/brackets/bracket.ts` (slots, byes, derivação com invalidação em cascata), com os mesmos ids de partida (`r0-p0`), que são o contrato entre as duas
- [x] Testes de unidade com **os mesmos casos** do script do front: tamanhos de 2 a 16, propriedade de nº de opções − 1 cliques para os 15 tamanhos, bye que não decide a rodada seguinte, invalidação em cascata e validações
- [x] `POST /api/v1/brackets`: exige Gestor ou Admin, ao menos um time, e que cada time seja **ativo e gerido** pela pessoa (inexistente, arquivado e alheio dão o mesmo 403)
- [x] `GET /api/v1/brackets/open`: última chave aberta de quem conduz; 204 quando não há
- [x] `GET /api/v1/brackets/{id}`: leitura para quem conduziu, Admin e Gestores dos times da chave
- [x] `PUT /api/v1/brackets/{id}/choices`: substitui as escolhas; só quem conduziu altera; **o servidor calcula campeão e vice** e grava só as escolhas que ainda valem
- [x] Escolhas em chave concluída: **reabrem** a chave quando a final deixa de estar decidida; campeão diferente registra nova conclusão

### Backend: painel
- [x] `GET /api/v1/teams/{teamId}/brackets/dashboard?period=30|90|all` (padrão 90) e o consolidado `GET /api/v1/teams/brackets/dashboard`. Regra de acesso do Radar, agora em `timesAtivosGeridos`, função **compartilhada** pelos dois
- [x] Cálculo puro em `domain/bracket_painel.go` (`MontarPainel`), testável sem banco: KPIs, semanas (com as vazias), nuvem, campeões e temas recorrentes, histórico
- [x] Normalização em `domain/texto.go`: minúsculas, sem acento nem pontuação, palavras vazias em PT. A nuvem agrupa pela forma normalizada e **exibe a grafia mais usada** ("ação", não "acao")
- [x] Nuvem só a partir de 3 concluídas; abandonadas não entram na nuvem nem nos campeões
- [x] Histórico: as 50 mais recentes (não paginado — a tela avisa quando há mais). Nomes de time restritos ao recorte
- [x] No consolidado, cada chave conta uma vez (`EXISTS` em vez de `JOIN` no repositório)
- [x] 12 testes de caso de uso e 13 de domínio (lógica da chave, normalização e painel)

### Frontend
- [x] Brackets: seleção de times (um, alguns ou "Todos os meus times") **só para Gestor e Admin**; com um time só ele já vem marcado. O Colaborador segue sem gravar e nem busca a lista de times
- [x] Gravação a cada clique com indicador "Gravando… / Chave gravada"; falha mostra aviso com "Tentar de novo" sem bloquear o jogo. Só a resposta da gravação mais recente mexe no indicador
- [x] Retomada da chave aberta ao entrar na tela
- [x] Rota `/brackets/painel` (Gestor e Admin) e atalho na tela do Brackets: seletor de time, período, 4 KPI Cards, gráfico semanal, nuvem, recorrências, histórico e chave em modo leitura (diálogo largo)
- [x] Skill `dataviz` aplicada: série única na `primary` (validada contra a superfície; o ciano `secondary` reprovou na faixa de luminosidade), coluna ≤ 24px com topo arredondado, grade contínua e recessiva, dica no hover **e** no foco, versão em tabela. Nuvem só em tinta de texto (tamanho e peso carregam a frequência)
- [x] `Chave` ganhou modo leitura (sem `onEscolher`); `Dialog` ganhou `size="wide"`

### E2E
- [x] API (`tests/api/brackets.spec.ts`, sem resíduo — todo POST é recusado antes de gravar): Colaborador 403 ao criar e no painel, sem time 400, time só integrado 403, opção repetida 400, 204 em `/open`, período inválido 400, coerência dos números do painel e consolidado sem duplicata
- [x] Web (`dinamicas.spec.ts`): Colaborador sem seleção de time e sem painel (rota protegida); Gestora vê a seleção e chega ao painel
- [x] Web com resíduo (`com-residuo/brackets.spec.ts`): criar, decidir, **recarregar no meio e retomar**, concluir e conferir no painel o campeão calculado pelo servidor
- [ ] "Campeão vindo do cliente é ignorado": a API nem aceita campeão no corpo, então não há o que testar pela API; o cálculo no servidor está coberto pelo teste com resíduo e pelos testes de unidade

### Pendências
- [ ] **Executar `go test ./...`** (bloqueio de execução na máquina de desenvolvimento, como na Fase 4.9) e a **suíte E2E**, incluindo `npm run test:residuo`
- [ ] Semanas do gráfico em UTC: uma chave de domingo à noite (horário de Brasília) cai na semana seguinte. Aceitável por ora; corrigir exige fuso no servidor (e `tzdata` na imagem Alpine)

### Pontos em aberto
- [ ] Colaborador registrando chaves para os próprios times (hoje: não registra)
- [ ] Retenção: as chaves abandonadas ficam para sempre? Proposta: apagar as abertas sem atividade há mais de 30 dias

---

## Fase 4.11 — Exportação para IA com tokens de API (PRD seção 3.5)

> Especificado e implementado em 2026-12-03. **Falta executar** os testes Go e a suíte
> E2E (ver "Pendências").

### Backend
- [x] Migration `0007_api_tokens`: tabela `api_tokens` com hash `UNIQUE`, validade, último uso e revogação; índice por `(user_id, created_at DESC)`
- [x] `auth/api_token.go`: token `syn_` + 32 bytes aleatórios (base64url); guarda só o SHA-256
- [x] `usecase/api_token.go`: gerar (nome 1–60, validade 30/90/180, máx. 5 ativos), listar, revogar (só os próprios) e `Authenticate`, que **relê papel e situação no banco** a cada chamada
- [x] `usecase/export.go`: times geridos (`timesAtivosGeridos`, a mesma regra do Radar) e pessoas do time com Personal Map e os 3 motivadores principais com nome e descrição (`domain/motivator_info.go`, mesmo texto do front). Senha e `oid` zerados no caso de uso
- [x] Middleware `RequireAuthOrAPIToken`, usado **só** em `/api/v1/export`; gestão de tokens em `/api/v1/me/api-tokens`, só com a sessão
- [x] 11 testes de token e 8 de exportação

### Frontend
- [x] Cartão "Tokens de API" no Meu Perfil (Gestor e Admin): endereços para copiar, gerar com aviso de "copie agora", lista com prefixo, validade e último uso, revogação com confirmação

### E2E
- [x] API (`tests/api/export.spec.ts`, sem resíduo): exportação por sessão, só times geridos, Colaborador 403, sem autenticação e token falso 401, campos da pessoa fechados (sem credencial), listagem de tokens sem segredo
- [x] Web com resíduo (`com-residuo/tokens-de-api.spec.ts`): gerar pela tela, exportar com o token, token recusado fora de `/export` (inclusive para gerar outro), revogar e conferir o 401

### Pendências
- [ ] **Executar `go test ./...`** e a **suíte E2E** (mesmo bloqueio das Fases 4.9 e 4.10)
- [ ] Liberar **acesso externo** no portal apps.db1group.com se a IA estiver fora da rede da DB1

### Pontos em aberto
- [ ] Registrar cada chamada de exportação (quem, qual time, quando) para auditoria — hoje só o "último uso" do token
- [ ] Limite de requisições por token

---

## Fase 5 — QA e Fechamento do MVP

- [x] Verificação de ponta a ponta da API contra PostgreSQL real (login, RBAC, CRUD de time,
      RN1/RN2 e transferência de liderança) — executada manualmente via HTTP
- [x] Automatizar esses testes de integração → entregue como `apps/e2e` (Fase 4.6)
- [ ] Testes de componente das telas de `features/teams`
- [ ] Revisão de acessibilidade e contraste
- [x] Revisão de RBAC via API direta (403 para colaborador, 409 para violações de RN1)
- [ ] Deploy de ambiente de homologação

---

## 🔍 Estado da verificação

| Item | Como foi verificado |
| :--- | :--- |
| Regras RN1/RN2 | 32 testes unitários, todos passando |
| Autenticação, perfil e cadastro | 19 testes unitários (login, `UpdateMe`, `ChangePassword`, `CreateUser`) — **51 no total**, todos passando |
| Autogestão ponta a ponta | fluxo real por HTTP com um Colaborador: edição de nome/hobby com trim, validações (400/401), troca de senha e confirmação de que a nova autentica e a antiga não |
| Compilação do backend | `go build ./...` e `go vet ./...` sem erros |
| Migrations + persistência | aplicadas em PostgreSQL 17 real; tabelas conferidas |
| API ponta a ponta | fluxo completo por HTTP: login → cria usuários → cria time → adiciona membros → violações barradas (403/409) → transferência de liderança |
| Build do frontend | `tsc -b && vite build` sem erros; `oxlint` só com warnings |
| Integração front↔API | preflight CORS e login a partir da origem `http://localhost:5173` |
| Sorteio de Temas — rotação | script independente: 897 casos (2–24 temas, 3 rodadas), zero divergência entre o vencedor sorteado e o setor sob o ponteiro; rotação sempre progressiva |
| Sorteio de Temas — distribuição | 300 mil sorteios com 5 temas, desvio máximo de 0,32% |
| Sorteio de Temas — validações | 9 casos de borda conferidos (limite exato de 20 caracteres, mínimo, máximo, duplicados, linhas vazias) |
| Vínculo de time no cadastro | fluxo real por HTTP, incluindo a falha parcial (usuário criado com `201` e vínculo recusado com `409`) |
| **Renderização da UI** | **não verificada em navegador** — sem browser headless no ambiente. Abrir `http://localhost:5173` para conferir visualmente. |

---

## 🛠️ Nota de infraestrutura (fora do escopo de produto)

1. Foram detectados **2 commits no repositório que não foram feitos por mim** (`096dc94`,
   `1556935`), sugerindo algum auto-commit (extensão do VS Code, hook) no ambiente. Vale revisar.
2. Go 1.27 e PostgreSQL 17 foram instalados de forma **portátil** em `%LOCALAPPDATA%\Programs`
   (`go` e `pgsql`), porque os instaladores do winget exigem elevação (UAC) que o terminal
   não-interativo não consegue conceder. Nada foi instalado no sistema.
3. O antivírus bloqueia executar binários recém-escritos no `%TEMP%`, o que faz `go test ./...`
   falhar com "Acesso negado". Contorno: `go test -c -o <caminho> ./...` e executar o binário
   em seguida — ou rodar em um terminal comum, onde o comportamento pode não ocorrer.
