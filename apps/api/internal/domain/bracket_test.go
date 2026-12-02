package domain

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Os casos seguem o script de verificação do front (tasks.md, Brackets): as
// duas implementações precisam dar o mesmo resultado.

func opcoesDeTeste(n int) []string {
	opcoes := make([]string, n)
	for i := range opcoes {
		opcoes[i] = fmt.Sprintf("Opção %d", i+1)
	}
	return opcoes
}

func TestTamanhoDaChave(t *testing.T) {
	casos := map[int]int{2: 2, 3: 4, 4: 4, 5: 8, 8: 8, 9: 16, 16: 16}
	for opcoes, esperado := range casos {
		if got := TamanhoDaChave(opcoes); got != esperado {
			t.Errorf("TamanhoDaChave(%d) = %d, esperava %d", opcoes, got, esperado)
		}
	}
}

func TestMontarSlots_ByesNasPrimeirasPosicoes(t *testing.T) {
	slots := MontarSlots(opcoesDeTeste(5))
	// 5 opções → chave de 8, 3 byes: as três primeiras partidas têm um lado vazio.
	if len(slots) != 8 {
		t.Fatalf("len(slots) = %d, esperava 8", len(slots))
	}
	vazios := 0
	for _, slot := range slots {
		if slot == "" {
			vazios++
		}
	}
	if vazios != 3 {
		t.Fatalf("byes = %d, esperava 3 (%q)", vazios, slots)
	}
	for partida := 0; partida < 3; partida++ {
		if slots[partida*2+1] != "" {
			t.Fatalf("partida %d deveria ser bye: %q", partida, slots)
		}
	}
}

// Para todo tamanho de 2 a 16, decidir sempre o lado A leva ao campeão com
// exatamente nº de opções − 1 cliques — a propriedade central da chave.
func TestChaveCompleta_NumeroDeCliques(t *testing.T) {
	for n := MinOpcoesBracket; n <= MaxOpcoesBracket; n++ {
		opcoes := opcoesDeTeste(n)
		slots := MontarSlots(opcoes)
		escolhas := map[string]string{}
		cliques := 0

		for {
			pendente := false
			for _, rodada := range DerivarRodadas(slots, escolhas) {
				for _, partida := range rodada {
					if partida.Vencedor == "" && partida.A != "" && partida.B != "" {
						escolhas[partida.ID] = partida.A
						cliques++
						pendente = true
					}
				}
			}
			if !pendente {
				break
			}
		}

		campeao, vice, _ := ResultadoDaChave(opcoes, escolhas)
		if campeao == "" {
			t.Fatalf("n=%d: chave não chegou ao campeão", n)
		}
		if vice == "" || vice == campeao {
			t.Fatalf("n=%d: vice inválido %q (campeão %q)", n, vice, campeao)
		}
		if cliques != n-1 {
			t.Fatalf("n=%d: %d cliques, esperava %d", n, cliques, n-1)
		}
	}
}

func TestByeNaoDecideRodadaSeguinte(t *testing.T) {
	// 3 opções: A passa direto; B×C precisa de clique. A final não pode ser
	// decidida só porque um lado já está definido.
	opcoes := []string{"A", "B", "C"}
	campeao, _, _ := ResultadoDaChave(opcoes, map[string]string{})
	if campeao != "" {
		t.Fatalf("campeão sem clique: %q", campeao)
	}
}

func TestTrocarVencedorInvalidaEmCascata(t *testing.T) {
	opcoes := []string{"A", "B", "C", "D"}
	escolhas := map[string]string{"r0-p0": "A", "r0-p1": "C", "r1-p0": "A"}

	campeao, vice, efetivas := ResultadoDaChave(opcoes, escolhas)
	if campeao != "A" || vice != "C" {
		t.Fatalf("campeão/vice = %q/%q, esperava A/C", campeao, vice)
	}

	// Trocar a semifinal: A sai, a final que o escolhia deixa de valer.
	escolhas["r0-p0"] = "B"
	campeao, _, efetivas = ResultadoDaChave(opcoes, escolhas)
	if campeao != "" {
		t.Fatalf("a final deveria ter sido invalidada, campeão = %q", campeao)
	}
	if _, ok := efetivas["r1-p0"]; ok {
		t.Fatalf("escolha invalidada não deveria ser gravada: %v", efetivas)
	}
}

func TestEscolhaDeQuemNaoEstaNaPartidaEDescartada(t *testing.T) {
	_, _, efetivas := ResultadoDaChave([]string{"A", "B"}, map[string]string{"r0-p0": "Z", "r9-p9": "A"})
	if len(efetivas) != 0 {
		t.Fatalf("esperava nenhuma escolha válida, veio %v", efetivas)
	}
}

func TestValidarChave(t *testing.T) {
	if _, _, err := ValidarChave("  ", []string{"A", "B"}); err == nil {
		t.Error("tema vazio deveria falhar")
	}
	if _, _, err := ValidarChave(strings.Repeat("a", 61), []string{"A", "B"}); err == nil {
		t.Error("tema com 61 caracteres deveria falhar")
	}
	if _, _, err := ValidarChave("Filmes", []string{"A", " ", "\t"}); err == nil {
		t.Error("uma opção só (linhas vazias ignoradas) deveria falhar")
	}
	if _, _, err := ValidarChave("Filmes", opcoesDeTeste(17)); err == nil {
		t.Error("17 opções deveria falhar")
	}
	if _, _, err := ValidarChave("Filmes", []string{"A", "A"}); err == nil {
		t.Error("opção repetida deveria falhar")
	}
	if _, _, err := ValidarChave("Filmes", []string{"A", strings.Repeat("é", 41)}); err == nil {
		t.Error("opção com 41 caracteres deveria falhar")
	}

	tema, opcoes, err := ValidarChave("  Filmes ", []string{" A ", "", strings.Repeat("é", 40)})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if tema != "Filmes" || len(opcoes) != 2 || opcoes[0] != "A" {
		t.Fatalf("valores aparados errados: %q %q", tema, opcoes)
	}
}

func TestNormalizarTexto(t *testing.T) {
	casos := map[string]string{
		"Melhor filme":         "melhor filme",
		"  melhor   FILME!!  ": "melhor filme",
		"Ação & Reação":        "acao reacao",
		"Pão-de-queijo":        "pao de queijo",
		"":                     "",
	}
	for entrada, esperado := range casos {
		if got := NormalizarTexto(entrada); got != esperado {
			t.Errorf("NormalizarTexto(%q) = %q, esperava %q", entrada, got, esperado)
		}
	}
}

func TestPalavrasRelevantes(t *testing.T) {
	palavras := PalavrasRelevantes("Melhor filme de ação de todos os tempos")
	chaves := []string{}
	for _, palavra := range palavras {
		chaves = append(chaves, palavra.Chave+"/"+palavra.Forma)
	}
	if got := strings.Join(chaves, ","); got != "filme/filme,acao/ação" {
		t.Fatalf("palavras = %s", got)
	}
}

// --- Painel ---

var base = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC) // segunda-feira

func chave(tema, campeao string, criada time.Time, duracao time.Duration) BracketSession {
	sessao := BracketSession{Tema: tema, CreatedAt: criada}
	if campeao != "" {
		fim := criada.Add(duracao)
		sessao.Campeao = campeao
		sessao.FinishedAt = &fim
	}
	return sessao
}

func TestMontarPainel_Indicadores(t *testing.T) {
	// Da mais recente para a mais antiga, como o repositório entrega.
	chaves := []BracketSession{
		chave("Melhor filme", "Matrix", base.Add(-1*time.Hour), 10*time.Minute),
		chave("Melhor série", "", base.Add(-2*time.Hour), 0), // abandonada
		chave("melhor  FILME!", "matrix", base.Add(-48*time.Hour), 20*time.Minute),
		chave("Melhor jogo", "Zelda", base.Add(-72*time.Hour), 30*time.Minute),
	}

	painel := MontarPainel(chaves, base.AddDate(0, 0, -30), base)

	if painel.Total != 4 || painel.Concluidas != 3 {
		t.Fatalf("total/concluídas = %d/%d", painel.Total, painel.Concluidas)
	}
	if painel.TaxaConclusao != 0.75 {
		t.Fatalf("taxa = %v", painel.TaxaConclusao)
	}
	if painel.DuracaoMedia != 20*time.Minute {
		t.Fatalf("duração média = %v", painel.DuracaoMedia)
	}
	if painel.UltimaConcluida == nil || painel.UltimaConcluida.Campeao != "Matrix" {
		t.Fatalf("última concluída = %+v", painel.UltimaConcluida)
	}

	// Mesmo campeão e mesmo tema escritos de jeitos diferentes viram um só.
	if len(painel.CampeoesRecorrentes) != 1 || painel.CampeoesRecorrentes[0].Ocorrencias != 2 ||
		painel.CampeoesRecorrentes[0].Texto != "Matrix" {
		t.Fatalf("campeões recorrentes = %+v", painel.CampeoesRecorrentes)
	}
	if len(painel.TemasRecorrentes) != 1 || painel.TemasRecorrentes[0].Texto != "Melhor filme" {
		t.Fatalf("temas recorrentes = %+v", painel.TemasRecorrentes)
	}

	// Três concluídas: a nuvem aparece, sem "melhor" e sem a série abandonada.
	if !painel.NuvemDisponivel {
		t.Fatal("nuvem deveria estar disponível com 3 concluídas")
	}
	contagem := map[string]int{}
	for _, palavra := range painel.Nuvem {
		contagem[palavra.Palavra] = palavra.Ocorrencias
	}
	if contagem["melhor"] != 0 || contagem["serie"] != 0 || contagem["série"] != 0 {
		t.Fatalf("nuvem com palavra que não deveria estar: %v", contagem)
	}
	if contagem["filme"] != 2 || contagem["matrix"] != 2 || contagem["zelda"] != 1 {
		t.Fatalf("nuvem = %v", contagem)
	}
}

func TestMontarPainel_NuvemExigeTresConcluidas(t *testing.T) {
	chaves := []BracketSession{
		chave("Filme", "Matrix", base.Add(-time.Hour), time.Minute),
		chave("Jogo", "Zelda", base.Add(-2*time.Hour), time.Minute),
	}
	painel := MontarPainel(chaves, base.AddDate(0, 0, -30), base)
	if painel.NuvemDisponivel || len(painel.Nuvem) != 0 {
		t.Fatalf("nuvem não deveria aparecer com 2 concluídas: %+v", painel.Nuvem)
	}
}

func TestMontarPainel_SemanasIncluemAsVazias(t *testing.T) {
	chaves := []BracketSession{
		chave("Filme", "Matrix", base, time.Minute),   // semana de 30/11
		chave("Jogo", "", base.AddDate(0, 0, -14), 0), // semana de 16/11
		chave("Série", "Dark", base.AddDate(0, 0, -14).Add(time.Hour), time.Minute),
	}
	painel := MontarPainel(chaves, base.AddDate(0, 0, -20), base)

	// O início (terça, 10/11) cai na semana de 09/11: 09, 16, 23 e 30/11.
	if len(painel.Semanas) != 4 {
		t.Fatalf("semanas = %d, esperava 4: %+v", len(painel.Semanas), painel.Semanas)
	}
	for _, semana := range painel.Semanas {
		if semana.Inicio.Weekday() != time.Monday {
			t.Fatalf("semana não começa na segunda: %v", semana.Inicio)
		}
	}
	if painel.Semanas[1].Chaves != 2 || painel.Semanas[1].Concluidas != 1 {
		t.Fatalf("semana de 16/11 = %+v", painel.Semanas[1])
	}
	if painel.Semanas[2].Chaves != 0 {
		t.Fatalf("semana vazia deveria existir com zero: %+v", painel.Semanas[2])
	}
	if painel.Semanas[3].Chaves != 1 {
		t.Fatalf("semana atual = %+v", painel.Semanas[3])
	}
}

func TestMontarPainel_Vazio(t *testing.T) {
	painel := MontarPainel(nil, time.Time{}, base)
	if painel.Total != 0 || painel.TaxaConclusao != 0 || painel.UltimaConcluida != nil {
		t.Fatalf("painel vazio = %+v", painel)
	}
	if painel.Semanas == nil || painel.Historico == nil || painel.Nuvem == nil {
		t.Fatal("listas devem vir vazias, não nulas (o JSON viraria null)")
	}
}
