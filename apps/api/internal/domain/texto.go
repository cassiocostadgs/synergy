package domain

import (
	"strings"
	"unicode"
)

// Normalização de texto livre do painel do Brackets (PRD seção 3.2.5).
//
// Temas e opções são digitados na hora, cada um do seu jeito. Sem normalizar,
// "Melhor filme" e "melhor  filme!" seriam dois assuntos, e "melhor" — que
// aparece em quase qualquer tema — dominaria a nuvem de palavras.

// semAcento troca as letras acentuadas do português pela base. Uma tabela
// explícita em vez de normalização Unicode para não puxar dependência por
// causa de um punhado de letras.
var semAcento = map[rune]rune{
	'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a',
	'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
	'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i',
	'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o',
	'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u',
	'ç': 'c', 'ñ': 'n',
}

// palavrasVazias são as que não dizem nada sobre o assunto: artigos,
// preposições e o vocabulário típico de tema de chave ("melhor", "todos os
// tempos"). Já vêm normalizadas.
var palavrasVazias = map[string]bool{
	"a": true, "o": true, "as": true, "os": true, "um": true, "uma": true, "uns": true, "umas": true,
	"de": true, "do": true, "da": true, "dos": true, "das": true, "em": true, "no": true, "na": true,
	"nos": true, "nas": true, "por": true, "para": true, "pra": true, "com": true, "sem": true,
	"e": true, "ou": true, "que": true, "qual": true, "quais": true, "ao": true, "aos": true,
	"se": true, "mais": true, "menos": true, "muito": true, "seu": true, "sua": true, "meu": true,
	"minha": true, "nosso": true, "nossa": true, "the": true, "of": true, "and": true,
	"melhor": true, "melhores": true, "pior": true, "piores": true, "todos": true, "todas": true,
	"tempo": true, "tempos": true, "favorito": true, "favorita": true, "favoritos": true,
	"favoritas": true, "preferido": true, "preferida": true,
}

// NormalizarTexto põe em minúsculas, tira acentos e pontuação e junta espaços.
// É a chave usada para agrupar temas e campeões iguais escritos de jeitos
// diferentes.
func NormalizarTexto(texto string) string {
	var construtor strings.Builder
	espaco := true // evita espaço no início e espaços repetidos
	for _, letra := range strings.ToLower(texto) {
		if base, ok := semAcento[letra]; ok {
			letra = base
		}
		if unicode.IsLetter(letra) || unicode.IsDigit(letra) {
			construtor.WriteRune(letra)
			espaco = false
			continue
		}
		if !espaco {
			construtor.WriteRune(' ')
			espaco = true
		}
	}
	return strings.TrimSpace(construtor.String())
}

// Palavra é um termo do texto em duas formas: Chave agrupa ("acao") e Forma é
// como foi escrito, em minúsculas ("ação"), para exibir.
type Palavra struct {
	Chave string
	Forma string
}

// PalavrasRelevantes quebra o texto em palavras, sem as vazias e sem as de
// uma ou duas letras, que raramente são assunto.
func PalavrasRelevantes(texto string) []Palavra {
	separador := func(letra rune) bool { return !unicode.IsLetter(letra) && !unicode.IsDigit(letra) }

	palavras := []Palavra{}
	for _, forma := range strings.FieldsFunc(strings.ToLower(texto), separador) {
		chave := NormalizarTexto(forma)
		if palavrasVazias[chave] || len([]rune(chave)) < 3 {
			continue
		}
		palavras = append(palavras, Palavra{Chave: chave, Forma: forma})
	}
	return palavras
}
