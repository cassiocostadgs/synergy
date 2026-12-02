package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Brackets (PRD seções 3.2.2 e 3.2.5): chaveamento de eliminação simples.
//
// Esta é a mesma lógica de apps/web/src/features/brackets/bracket.ts, portada
// para o servidor calcular campeão e vice sem confiar no cliente. As duas
// precisam continuar equivalentes: os ids das partidas ("r0-p0") são o contrato
// entre elas, porque é por eles que as escolhas são gravadas.

const (
	MinOpcoesBracket    = 2
	MaxOpcoesBracket    = 16
	MaxRunasOpcao       = 40
	MaxRunasTemaBracket = 60
)

// Partida é um confronto da chave, já derivado das escolhas.
type Partida struct {
	ID     string
	Rodada int
	// A e B vazios têm dois sentidos, conforme a rodada: na primeira, é
	// ausência de adversário (bye); nas seguintes, partida anterior indefinida.
	A, B     string
	Vencedor string
	Bye      bool
}

// TamanhoDaChave é a menor potência de 2 capaz de acomodar as opções.
func TamanhoDaChave(opcoes int) int {
	tamanho := 1
	for tamanho < opcoes {
		tamanho *= 2
	}
	return tamanho
}

// MontarSlots distribui as opções nas posições da primeira rodada. As primeiras
// da lista recebem os byes; como a ordem já vem embaralhada pelo cliente, isso
// equivale a sortear quem passa direto.
func MontarSlots(opcoes []string) []string {
	tamanho := TamanhoDaChave(len(opcoes))
	byes := tamanho - len(opcoes)
	slots := make([]string, 0, tamanho)

	proximo := 0
	for partida := 0; partida < tamanho/2; partida++ {
		if partida < byes {
			slots = append(slots, opcoes[proximo], "")
			proximo++
		} else {
			slots = append(slots, opcoes[proximo], opcoes[proximo+1])
			proximo += 2
		}
	}
	return slots
}

// IDDaPartida é o identificador estável de um confronto.
func IDDaPartida(rodada, indice int) string {
	return fmt.Sprintf("r%d-p%d", rodada, indice)
}

// DerivarRodadas recalcula a chave inteira a partir das posições e das
// escolhas. Uma escolha só vale se o escolhido ainda for um dos dois lados da
// partida: trocar um vencedor anterior invalida, sem código extra, o que
// dependia dele.
func DerivarRodadas(slots []string, escolhas map[string]string) [][]Partida {
	rodadas := [][]Partida{}
	lados := slots

	for rodada := 0; len(lados) > 1; rodada++ {
		partidas := make([]Partida, 0, len(lados)/2)
		for i := 0; i+1 < len(lados); i += 2 {
			a, b := lados[i], lados[i+1]
			partida := Partida{ID: IDDaPartida(rodada, i/2), Rodada: rodada, A: a, B: b}

			// Bye só existe na primeira rodada; depois, lado vazio é "aguardando".
			partida.Bye = rodada == 0 && (a != "") != (b != "")
			switch {
			case partida.Bye:
				partida.Vencedor = a + b
			case a != "" && b != "":
				if escolhido := escolhas[partida.ID]; escolhido == a || escolhido == b {
					partida.Vencedor = escolhido
				}
			}
			partidas = append(partidas, partida)
		}

		rodadas = append(rodadas, partidas)
		proximos := make([]string, 0, len(partidas))
		for _, partida := range partidas {
			proximos = append(proximos, partida.Vencedor)
		}
		lados = proximos
	}
	return rodadas
}

// ResultadoDaChave devolve campeão e vice ("" enquanto a final não for
// decidida) e as escolhas que de fato valem — as demais são descartadas.
func ResultadoDaChave(opcoes []string, escolhas map[string]string) (campeao, vice string, efetivas map[string]string) {
	rodadas := DerivarRodadas(MontarSlots(opcoes), escolhas)
	efetivas = map[string]string{}

	for _, rodada := range rodadas {
		for _, partida := range rodada {
			// Bye não é escolha de ninguém: não se grava.
			if !partida.Bye && partida.Vencedor != "" {
				efetivas[partida.ID] = partida.Vencedor
			}
		}
	}

	if len(rodadas) == 0 {
		return "", "", efetivas
	}
	final := rodadas[len(rodadas)-1][0]
	if final.Vencedor == "" {
		return "", "", efetivas
	}
	vice = final.A
	if vice == final.Vencedor {
		vice = final.B
	}
	return final.Vencedor, vice, efetivas
}

// ValidarChave confere tema e opções com as mesmas regras da tela, e devolve
// os valores aparados.
func ValidarChave(tema string, opcoes []string) (string, []string, error) {
	tema = strings.TrimSpace(tema)
	switch {
	case tema == "":
		return "", nil, Validation("informe o tema da disputa")
	case len([]rune(tema)) > MaxRunasTemaBracket:
		return "", nil, Validation("o tema deve ter até %d caracteres", MaxRunasTemaBracket)
	}

	limpas := make([]string, 0, len(opcoes))
	for _, opcao := range opcoes {
		if opcao = strings.TrimSpace(opcao); opcao != "" {
			limpas = append(limpas, opcao)
		}
	}

	switch {
	case len(limpas) < MinOpcoesBracket:
		return "", nil, Validation("informe ao menos %d opções", MinOpcoesBracket)
	case len(limpas) > MaxOpcoesBracket:
		return "", nil, Validation("o limite é %d opções (recebi %d)", MaxOpcoesBracket, len(limpas))
	}

	vistas := make(map[string]bool, len(limpas))
	for _, opcao := range limpas {
		if len([]rune(opcao)) > MaxRunasOpcao {
			return "", nil, Validation("cada opção deve ter até %d caracteres: %q", MaxRunasOpcao, opcao)
		}
		if vistas[opcao] {
			return "", nil, Validation("opção repetida: %q", opcao)
		}
		vistas[opcao] = true
	}
	return tema, limpas, nil
}

// BracketSession é uma chave registrada por quem a conduz (PRD seção 3.2.2).
type BracketSession struct {
	ID          uuid.UUID
	CreatedBy   uuid.UUID
	CreatorName string
	Tema        string
	// Opcoes na ordem da primeira rodada, já embaralhada.
	Opcoes   []string
	Escolhas map[string]string
	Campeao  string
	Vice     string
	TeamIDs  []uuid.UUID
	// FinishedAt nulo = aberta (ou abandonada, se ninguém voltar a ela).
	CreatedAt  time.Time
	UpdatedAt  time.Time
	FinishedAt *time.Time
}

// Concluida indica se a chave chegou ao campeão.
func (s BracketSession) Concluida() bool {
	return s.FinishedAt != nil
}
