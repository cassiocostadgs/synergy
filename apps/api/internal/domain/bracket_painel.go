package domain

import (
	"sort"
	"time"
)

// Painel do Brackets (PRD seção 3.2.5): o que o time tem colocado em votação.
//
// Função pura sobre a lista de chaves já recortada (times e período), para a
// conta ser testada sem banco.

// PeriodoDoPainel é a janela de tempo do painel.
type PeriodoDoPainel string

const (
	Periodo30Dias PeriodoDoPainel = "30"
	Periodo90Dias PeriodoDoPainel = "90"
	PeriodoTudo   PeriodoDoPainel = "all"
)

// Valid informa se o período é conhecido.
func (p PeriodoDoPainel) Valid() bool {
	return p == Periodo30Dias || p == Periodo90Dias || p == PeriodoTudo
}

// Inicio devolve o primeiro instante da janela; zero para "todo o histórico".
func (p PeriodoDoPainel) Inicio(agora time.Time) time.Time {
	switch p {
	case Periodo30Dias:
		return agora.AddDate(0, 0, -30)
	case Periodo90Dias:
		return agora.AddDate(0, 0, -90)
	default:
		return time.Time{}
	}
}

const (
	// MinConcluidasParaNuvem: abaixo disso a nuvem retrataria uma conversa só.
	MinConcluidasParaNuvem = 3
	maxPalavrasNaNuvem     = 40
	maxRecorrencias        = 10
	MaxHistoricoNoPainel   = 50
)

// SemanaDeUso é uma barra do gráfico semanal.
type SemanaDeUso struct {
	// Inicio é a segunda-feira da semana, à meia-noite UTC.
	Inicio     time.Time
	Chaves     int
	Concluidas int
}

// PalavraFrequente é um termo da nuvem.
type PalavraFrequente struct {
	Palavra     string
	Ocorrencias int
}

// Recorrencia é um campeão ou tema que apareceu mais de uma vez.
type Recorrencia struct {
	// Texto como foi escrito na ocorrência mais recente.
	Texto       string
	Ocorrencias int
	UltimaVez   time.Time
}

// PainelBrackets é o resultado consolidado das chaves de um recorte.
type PainelBrackets struct {
	Total      int
	Concluidas int
	// TaxaConclusao vai de 0 a 1; zero quando não há chave.
	TaxaConclusao float64
	// DuracaoMedia considera só as concluídas; zero quando não há nenhuma.
	DuracaoMedia time.Duration
	// UltimaConcluida é a chave concluída mais recente, ou nil.
	UltimaConcluida *BracketSession
	Semanas         []SemanaDeUso
	// NuvemDisponivel é falso com menos de MinConcluidasParaNuvem concluídas.
	NuvemDisponivel     bool
	Nuvem               []PalavraFrequente
	CampeoesRecorrentes []Recorrencia
	TemasRecorrentes    []Recorrencia
	// Historico traz as chaves mais recentes, de qualquer situação.
	Historico []BracketSession
}

// MontarPainel calcula o painel a partir das chaves do recorte, que chegam da
// mais recente para a mais antiga. `inicio` zero significa "todo o histórico".
func MontarPainel(chaves []BracketSession, inicio, agora time.Time) PainelBrackets {
	painel := PainelBrackets{
		Semanas:             []SemanaDeUso{},
		Nuvem:               []PalavraFrequente{},
		CampeoesRecorrentes: []Recorrencia{},
		TemasRecorrentes:    []Recorrencia{},
		Historico:           []BracketSession{},
	}

	concluidas := make([]BracketSession, 0, len(chaves))
	var duracaoTotal time.Duration
	for _, chave := range chaves {
		if !chave.Concluida() {
			continue
		}
		concluidas = append(concluidas, chave)
		duracaoTotal += chave.FinishedAt.Sub(chave.CreatedAt)
	}

	painel.Total = len(chaves)
	painel.Concluidas = len(concluidas)
	if painel.Total > 0 {
		painel.TaxaConclusao = float64(painel.Concluidas) / float64(painel.Total)
	}
	if len(concluidas) > 0 {
		painel.DuracaoMedia = duracaoTotal / time.Duration(len(concluidas))
		// Concluída mais recente pela conclusão, não pela criação: uma chave
		// antiga retomada e fechada hoje é a "última" para quem lê o painel.
		ultima := concluidas[0]
		for _, chave := range concluidas[1:] {
			if chave.FinishedAt.After(*ultima.FinishedAt) {
				ultima = chave
			}
		}
		painel.UltimaConcluida = &ultima
	}

	painel.Semanas = semanasDeUso(chaves, inicio, agora)
	painel.CampeoesRecorrentes = recorrencias(concluidas, func(c BracketSession) string { return c.Campeao })
	painel.TemasRecorrentes = recorrencias(concluidas, func(c BracketSession) string { return c.Tema })

	if len(concluidas) >= MinConcluidasParaNuvem {
		painel.NuvemDisponivel = true
		painel.Nuvem = nuvem(concluidas)
	}

	limite := min(len(chaves), MaxHistoricoNoPainel)
	painel.Historico = append(painel.Historico, chaves[:limite]...)
	return painel
}

// inicioDaSemana devolve a segunda-feira da semana do instante, em UTC.
func inicioDaSemana(instante time.Time) time.Time {
	dia := instante.UTC().Truncate(24 * time.Hour)
	// Weekday: domingo = 0. Segunda vira 0 dias para trás; domingo, 6.
	recuo := (int(dia.Weekday()) + 6) % 7
	return dia.AddDate(0, 0, -recuo)
}

// semanasDeUso monta uma barra por semana, inclusive as sem chave — buraco no
// gráfico é informação ("o time parou de usar").
func semanasDeUso(chaves []BracketSession, inicio, agora time.Time) []SemanaDeUso {
	if inicio.IsZero() {
		if len(chaves) == 0 {
			return []SemanaDeUso{}
		}
		inicio = chaves[len(chaves)-1].CreatedAt // a mais antiga
	}

	primeira := inicioDaSemana(inicio)
	ultima := inicioDaSemana(agora)

	semanas := []SemanaDeUso{}
	indice := map[time.Time]int{}
	for semana := primeira; !semana.After(ultima); semana = semana.AddDate(0, 0, 7) {
		indice[semana] = len(semanas)
		semanas = append(semanas, SemanaDeUso{Inicio: semana})
	}

	for _, chave := range chaves {
		posicao, ok := indice[inicioDaSemana(chave.CreatedAt)]
		if !ok {
			continue
		}
		semanas[posicao].Chaves++
		if chave.Concluida() {
			semanas[posicao].Concluidas++
		}
	}
	return semanas
}

// recorrencias agrupa um campo de texto pela forma normalizada e devolve o
// que apareceu mais de uma vez, do mais frequente ao menos.
func recorrencias(chaves []BracketSession, campo func(BracketSession) string) []Recorrencia {
	porChave := map[string]*Recorrencia{}
	ordem := []string{}

	// As chaves chegam da mais recente para a mais antiga: a primeira forma
	// vista de cada texto é a mais recente, e é ela que se exibe.
	for _, chave := range chaves {
		texto := campo(chave)
		normalizado := NormalizarTexto(texto)
		if normalizado == "" {
			continue
		}
		quando := chave.CreatedAt
		if chave.FinishedAt != nil {
			quando = *chave.FinishedAt
		}
		if atual, ok := porChave[normalizado]; ok {
			atual.Ocorrencias++
			if quando.After(atual.UltimaVez) {
				atual.UltimaVez = quando
			}
			continue
		}
		porChave[normalizado] = &Recorrencia{Texto: texto, Ocorrencias: 1, UltimaVez: quando}
		ordem = append(ordem, normalizado)
	}

	saida := []Recorrencia{}
	for _, normalizado := range ordem {
		if porChave[normalizado].Ocorrencias > 1 {
			saida = append(saida, *porChave[normalizado])
		}
	}
	sort.SliceStable(saida, func(i, j int) bool {
		if saida[i].Ocorrencias != saida[j].Ocorrencias {
			return saida[i].Ocorrencias > saida[j].Ocorrencias
		}
		return saida[i].UltimaVez.After(saida[j].UltimaVez)
	})
	if len(saida) > maxRecorrencias {
		saida = saida[:maxRecorrencias]
	}
	return saida
}

// nuvem conta as palavras relevantes de temas e campeões das chaves
// concluídas. Abandonadas não entram: não tiveram resultado.
func nuvem(concluidas []BracketSession) []PalavraFrequente {
	contagem := map[string]int{}
	// Forma de exibição mais usada de cada chave ("ação" vence "acao" se for
	// a mais escrita).
	formas := map[string]map[string]int{}

	for _, chave := range concluidas {
		for _, texto := range []string{chave.Tema, chave.Campeao} {
			for _, palavra := range PalavrasRelevantes(texto) {
				contagem[palavra.Chave]++
				if formas[palavra.Chave] == nil {
					formas[palavra.Chave] = map[string]int{}
				}
				formas[palavra.Chave][palavra.Forma]++
			}
		}
	}

	saida := make([]PalavraFrequente, 0, len(contagem))
	for chave, total := range contagem {
		saida = append(saida, PalavraFrequente{Palavra: formaMaisUsada(formas[chave]), Ocorrencias: total})
	}
	sort.Slice(saida, func(i, j int) bool {
		if saida[i].Ocorrencias != saida[j].Ocorrencias {
			return saida[i].Ocorrencias > saida[j].Ocorrencias
		}
		return saida[i].Palavra < saida[j].Palavra
	})
	if len(saida) > maxPalavrasNaNuvem {
		saida = saida[:maxPalavrasNaNuvem]
	}
	return saida
}

func formaMaisUsada(formas map[string]int) string {
	melhor, vezes := "", -1
	for forma, total := range formas {
		// Empate decidido pela ordem alfabética, para o resultado não variar
		// com a ordem do map.
		if total > vezes || (total == vezes && forma < melhor) {
			melhor, vezes = forma, total
		}
	}
	return melhor
}
