import { useState } from 'react'

/**
 * Chaves por semana: colunas de uma série só (PRD seção 3.2.5).
 *
 * Uma série → uma cor (a `primary`, validada contra a superfície escura do
 * cartão) e nenhuma legenda: o título do cartão nomeia o que se mede. Semana
 * sem chave aparece como vão, de propósito — "o time parou de usar" é
 * informação.
 *
 * Especificação de marca seguida: coluna de até 24px, ponta superior com raio
 * de 4px e base reta, grade recessiva e contínua, dica no hover E no foco do
 * teclado, e a mesma informação numa tabela, para o valor nunca depender só da
 * dica.
 */

export interface SemanaDoGrafico {
  start: string
  brackets: number
  finished: number
}

const LARGURA = 640
const ALTURA = 200
const MARGEM = { topo: 12, direita: 8, base: 26, esquerda: 28 }
const LARGURA_MAXIMA_DA_BARRA = 24
const RAIO = 4

const dataCurta = new Intl.DateTimeFormat('pt-BR', { day: '2-digit', month: '2-digit', timeZone: 'UTC' })

/** Coluna com o topo arredondado e a base reta, crescendo da linha de base. */
function caminhoDaBarra(x: number, y: number, largura: number, base: number): string {
  const altura = base - y
  const r = Math.min(RAIO, altura, largura / 2)
  return [
    `M${x},${base}`,
    `V${y + r}`,
    `A${r},${r} 0 0 1 ${x + r},${y}`,
    `H${x + largura - r}`,
    `A${r},${r} 0 0 1 ${x + largura},${y + r}`,
    `V${base}`,
    'Z',
  ].join(' ')
}

/** Teto do eixo: um número redondo, para a grade cair em valores legíveis. */
function tetoDoEixo(maximo: number): number {
  if (maximo <= 4) return 4
  const passo = maximo <= 10 ? 2 : maximo <= 25 ? 5 : 10
  return Math.ceil(maximo / passo) * passo
}

export function GraficoSemanal({ semanas }: { semanas: SemanaDoGrafico[] }) {
  const [ativa, setAtiva] = useState<number | null>(null)

  const larguraUtil = LARGURA - MARGEM.esquerda - MARGEM.direita
  const base = ALTURA - MARGEM.base
  const alturaUtil = base - MARGEM.topo
  const teto = tetoDoEixo(Math.max(0, ...semanas.map((s) => s.brackets)))
  const grade = [0, teto / 2, teto]

  const faixa = larguraUtil / Math.max(semanas.length, 1)
  // Fina e com ar entre as colunas — nunca preenche a faixa inteira.
  const larguraDaBarra = Math.max(2, Math.min(LARGURA_MAXIMA_DA_BARRA, faixa * 0.6))
  // Rótulos do eixo x espaçados para não colidir quando há muitas semanas.
  const passoDoRotulo = Math.max(1, Math.ceil(semanas.length / 8))

  const y = (valor: number) => base - (valor / teto) * alturaUtil
  const centro = (indice: number) => MARGEM.esquerda + faixa * indice + faixa / 2

  const semanaAtiva = ativa !== null ? semanas[ativa] : null

  return (
    <div>
      <div className="relative">
        <svg
          viewBox={`0 0 ${LARGURA} ${ALTURA}`}
          className="w-full"
          role="group"
          aria-label="Chaves por semana"
          onMouseLeave={() => setAtiva(null)}
        >
          {grade.map((valor) => (
            <g key={valor}>
              <line
                x1={MARGEM.esquerda}
                x2={LARGURA - MARGEM.direita}
                y1={y(valor)}
                y2={y(valor)}
                className={valor === 0 ? 'stroke-outline-strong' : 'stroke-outline'}
                strokeWidth={1}
              />
              <text
                x={MARGEM.esquerda - 6}
                y={y(valor)}
                textAnchor="end"
                dominantBaseline="middle"
                className="fill-content-muted text-[11px]"
              >
                {valor}
              </text>
            </g>
          ))}

          {semanas.map((semana, indice) => {
            const x = centro(indice) - larguraDaBarra / 2
            const rotulo = `Semana de ${dataCurta.format(new Date(semana.start))}: ${semana.brackets} ${
              semana.brackets === 1 ? 'chave' : 'chaves'
            }, ${semana.finished} ${semana.finished === 1 ? 'concluída' : 'concluídas'}`
            return (
              <g key={semana.start}>
                {/* Alvo do hover é a faixa inteira, maior que a coluna. */}
                <rect
                  x={MARGEM.esquerda + faixa * indice}
                  y={MARGEM.topo}
                  width={faixa}
                  height={alturaUtil}
                  fill="transparent"
                  tabIndex={0}
                  role="img"
                  aria-label={rotulo}
                  onMouseEnter={() => setAtiva(indice)}
                  onFocus={() => setAtiva(indice)}
                  onBlur={() => setAtiva(null)}
                  className="cursor-default focus:outline-none"
                />
                {ativa === indice ? (
                  <rect
                    x={MARGEM.esquerda + faixa * indice}
                    y={MARGEM.topo}
                    width={faixa}
                    height={alturaUtil}
                    className="pointer-events-none fill-surface-container-high"
                    opacity={0.6}
                  />
                ) : null}
                {semana.brackets > 0 ? (
                  <path
                    d={caminhoDaBarra(x, y(semana.brackets), larguraDaBarra, base)}
                    className="pointer-events-none fill-primary"
                  />
                ) : null}
                {indice % passoDoRotulo === 0 ? (
                  <text
                    x={centro(indice)}
                    y={ALTURA - 8}
                    textAnchor="middle"
                    className="pointer-events-none fill-content-muted text-[11px]"
                  >
                    {dataCurta.format(new Date(semana.start))}
                  </text>
                ) : null}
              </g>
            )
          })}
        </svg>

        {semanaAtiva && ativa !== null ? (
          <div
            className="pointer-events-none absolute top-0 z-10 -translate-x-1/2 rounded-lg border border-outline bg-surface-container-high px-3 py-2 text-xs shadow-lg"
            style={{ left: `${(centro(ativa) / LARGURA) * 100}%` }}
          >
            <p className="font-semibold text-content">
              Semana de {dataCurta.format(new Date(semanaAtiva.start))}
            </p>
            <p className="text-content-muted">
              {semanaAtiva.brackets} {semanaAtiva.brackets === 1 ? 'chave' : 'chaves'} ·{' '}
              {semanaAtiva.finished} {semanaAtiva.finished === 1 ? 'concluída' : 'concluídas'}
            </p>
          </div>
        ) : null}
      </div>

      <details className="mt-2 text-xs text-content-muted">
        <summary className="cursor-pointer select-none hover:text-content">Ver como tabela</summary>
        <table className="mt-2 w-full text-left">
          <thead>
            <tr className="border-b border-outline">
              <th className="py-1 font-semibold">Semana de</th>
              <th className="py-1 text-right font-semibold">Chaves</th>
              <th className="py-1 text-right font-semibold">Concluídas</th>
            </tr>
          </thead>
          <tbody>
            {semanas.map((semana) => (
              <tr key={semana.start} className="border-b border-outline/50">
                <td className="py-1">{dataCurta.format(new Date(semana.start))}</td>
                <td className="py-1 text-right text-content">{semana.brackets}</td>
                <td className="py-1 text-right text-content">{semana.finished}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </details>
    </div>
  )
}
