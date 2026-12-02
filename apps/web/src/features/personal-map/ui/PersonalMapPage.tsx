import { useCallback, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'

import {
  Avatar,
  Badge,
  Card,
  EmptyState,
  ErrorBanner,
  Icon,
  PageHeader,
  Select,
  Spinner,
} from '@/components/ui'
import { useAuth } from '@/features/auth/hooks/useAuth'
import {
  personalMapApi,
  type PersonalMap,
  type PersonalMapPerson,
} from '@/features/personal-map/api/personalMapApi'
import { useTeams } from '@/features/teams/hooks/useTeams'
import { useResource } from '@/hooks/useResource'

/**
 * Valor do seletor que representa "todos os meus times". Não é um id de time,
 * por isso é um valor que nenhum UUID assume.
 */
const TODOS_OS_TIMES = 'consolidado'

/**
 * Conheça o Time — Personal Map (PRD seção 3.2.6).
 *
 * Um card por pessoa com hobby, música e banda preferidos. Diferente do Radar,
 * é aberto a qualquer papel: quem decide o que cada um vê é o vínculo com o
 * time, verificado na API. Por isso o seletor lista os times de que a pessoa
 * participa, com qualquer papel.
 */
export function PersonalMapPage() {
  const { me } = useAuth()
  const { teams, loading: carregandoTimes, error: erroTimes } = useTeams()
  // '' = ainda não escolheu; vale o padrão calculado abaixo.
  const [escolhido, setTeamId] = useState('')

  // A listagem de times já vem recortada pela API: todos para o Admin, os do
  // próprio usuário para os demais. Aqui só sobram os ativos.
  const ativos = useMemo(() => teams.filter((team) => team.status === 'ACTIVE'), [teams])

  /*
   * Com mais de um time, abre no conjunto: a pergunta "quem é essa pessoa?"
   * raramente depende do recorte. Com um só, abre direto nele. Derivado na
   * renderização, sem efeito, para não custar um render extra.
   */
  const padrao = ativos.length > 1 ? TODOS_OS_TIMES : (ativos[0]?.id ?? '')
  const teamId = escolhido || padrao

  const consolidado = teamId === TODOS_OS_TIMES

  const buscar = useCallback(
    () =>
      teamId === TODOS_OS_TIMES ? personalMapApi.consolidado() : personalMapApi.team(teamId),
    [teamId],
  )
  const { data, loading, error } = useResource<PersonalMap>(buscar, teamId !== '')

  return (
    <>
      <PageHeader
        title="Conheça o Time"
        subtitle="Hobbies, músicas e bandas de quem trabalha com você"
        actions={
          ativos.length > 1 ? (
            <div className="min-w-56">
              <Select
                label="Time"
                value={teamId}
                onChange={(event) => setTeamId(event.target.value)}
              >
                <option value={TODOS_OS_TIMES}>Todos os meus times ({ativos.length})</option>
                {ativos.map((team) => (
                  <option key={team.id} value={team.id}>
                    {team.name}
                  </option>
                ))}
              </Select>
            </div>
          ) : undefined
        }
      />

      {erroTimes ? <ErrorBanner message={erroTimes} /> : null}
      {error ? <ErrorBanner message={error} /> : null}
      {(carregandoTimes || loading) && !data ? <Spinner label="Reunindo o time…" /> : null}

      {!carregandoTimes && ativos.length === 0 ? (
        <Card>
          <EmptyState
            icon="groups"
            title="Você ainda não está em nenhum time"
            description="Conheça o Time mostra as pessoas dos times de que você participa. Assim que um gestor te adicionar a um time, elas aparecem aqui."
          />
        </Card>
      ) : null}

      {data ? (
        <>
          <ConviteParaPreencher
            jaPreencheu={Boolean(
              me?.profile.hobby || me?.profile.favoriteSong || me?.profile.favoriteArtist,
            )}
          />
          <GradeDePessoas
            pessoas={data.people}
            mostrarTimes={consolidado}
            meuId={me?.user.id}
          />
        </>
      ) : null}
    </>
  )
}

/** Lembrete discreto para quem ainda não contou nada sobre si. */
function ConviteParaPreencher({ jaPreencheu }: { jaPreencheu: boolean }) {
  if (jaPreencheu) return null
  return (
    <div className="mb-4 flex flex-wrap items-center gap-2 rounded-lg border border-secondary/40 bg-secondary-soft px-3 py-2 text-sm text-content">
      <Icon name="waving_hand" className="text-[18px] text-secondary" />
      <span>Seu card ainda está vazio.</span>
      <Link to="/perfil" className="font-semibold text-secondary underline-offset-2 hover:underline">
        Conte seu hobby, sua música e sua banda no perfil
      </Link>
    </div>
  )
}

function GradeDePessoas({
  pessoas,
  mostrarTimes,
  meuId,
}: {
  pessoas: PersonalMapPerson[]
  mostrarTimes: boolean
  meuId?: string
}) {
  if (pessoas.length === 0) {
    return (
      <Card>
        <EmptyState
          icon="person_off"
          title="Ninguém por aqui ainda"
          description="Este time não tem pessoas ativas no momento."
        />
      </Card>
    )
  }

  return (
    <ul className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-4">
      {pessoas.map((pessoa) => (
        <li key={pessoa.userId}>
          <CardDaPessoa pessoa={pessoa} mostrarTimes={mostrarTimes} souEu={pessoa.userId === meuId} />
        </li>
      ))}
    </ul>
  )
}

function CardDaPessoa({
  pessoa,
  mostrarTimes,
  souEu,
}: {
  pessoa: PersonalMapPerson
  mostrarTimes: boolean
  souEu: boolean
}) {
  const contou = Boolean(pessoa.hobby || pessoa.favoriteSong || pessoa.favoriteArtist)

  return (
    <Card className="flex h-full flex-col gap-4 p-5">
      <div className="flex items-center gap-3">
        <Avatar name={pessoa.name} tone={souEu ? 'secondary' : 'primary'} />
        <div className="min-w-0 flex-1">
          <p className="truncate font-semibold text-content">
            {pessoa.name}
            {souEu ? <span className="ml-1.5 text-xs font-normal text-content-muted">(você)</span> : null}
          </p>
          {mostrarTimes ? (
            <div className="mt-1 flex flex-wrap gap-1">
              {pessoa.teams.map((team) => (
                <Badge key={team.id}>{team.name}</Badge>
              ))}
            </div>
          ) : null}
        </div>
      </div>

      {contou ? (
        <dl className="space-y-3 text-sm">
          <Item icon="interests" rotulo="Hobby" valor={pessoa.hobby} />
          <Item icon="music_note" rotulo="Música" valor={pessoa.favoriteSong} />
          <Item icon="album" rotulo="Banda / artista" valor={pessoa.favoriteArtist} />
        </dl>
      ) : (
        // Convite, não cobrança: o estado vazio não aponta o dedo para ninguém.
        <p className="flex flex-1 items-center gap-2 text-sm text-content-muted italic">
          <Icon name="hourglass_empty" className="text-[18px]" />
          Ainda não contou.
        </p>
      )}
    </Card>
  )
}

function Item({ icon, rotulo, valor }: { icon: string; rotulo: string; valor: string }) {
  return (
    <div className="flex items-start gap-2.5">
      <Icon name={icon} className="mt-0.5 text-[18px] text-content-muted" />
      <div className="min-w-0">
        <dt className="text-xs font-semibold tracking-wide text-content-muted uppercase">{rotulo}</dt>
        <dd className={valor ? 'break-words text-content' : 'text-content-muted/70'}>
          {valor || '—'}
        </dd>
      </div>
    </div>
  )
}
