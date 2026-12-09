import { Link } from 'react-router-dom'

import { Card, Icon, PageHeader } from '@/components/ui'

interface Painel {
  to: string
  titulo: string
  descricao: string
  icone: string
}

/**
 * Painéis disponíveis. Painel novo entra aqui — esta tela é o lugar único onde
 * o gestor encontra as visões de acompanhamento dos times.
 */
const PAINEIS: Painel[] = [
  {
    to: '/brackets/painel',
    titulo: 'Painel do Brackets',
    descricao:
      'Quantas chaves cada time jogou, por semana, os assuntos mais falados, campeões e temas que se repetem, e o histórico.',
    icone: 'insights',
  },
  {
    to: '/radar',
    titulo: 'Radar do Time',
    descricao: 'O que move cada time no trabalho, pelo Moving Motivators de quem respondeu.',
    icone: 'radar',
  },
]

/**
 * Dashboard: ponto de entrada dos painéis de acompanhamento, para Gestor e
 * Admin. Cada painel aplica sua própria regra de acesso por time.
 */
export function DashboardPage() {
  return (
    <>
      <PageHeader title="Dashboard" subtitle="Os painéis de acompanhamento dos times que você gere" />

      <ul className="grid max-w-[84rem] gap-4 md:grid-cols-2 xl:grid-cols-3">
        {PAINEIS.map((painel) => (
          <li key={painel.to}>
            <Link
              to={painel.to}
              className="group block h-full rounded-2xl focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-secondary"
            >
              <Card className="flex h-full flex-col gap-3 p-6 transition-colors group-hover:border-primary/60">
                <span className="flex size-11 items-center justify-center rounded-lg border border-primary/40 bg-primary-soft text-primary">
                  <Icon name={painel.icone} className="text-[24px]" />
                </span>
                <h2 className="font-display text-lg font-bold text-content">{painel.titulo}</h2>
                <p className="flex-1 text-sm text-content-muted">{painel.descricao}</p>
                <span className="flex items-center gap-1 text-sm font-semibold text-primary">
                  Abrir
                  <Icon name="arrow_forward" className="text-[18px] transition-transform group-hover:translate-x-0.5" />
                </span>
              </Card>
            </Link>
          </li>
        ))}
      </ul>
    </>
  )
}
