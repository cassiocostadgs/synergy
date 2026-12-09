package domain

// MotivatorInfo é o nome e a descrição de um motivador, para a exportação.
//
// O mesmo texto existe no frontend (features/motivators/motivators.ts), que é
// quem o exibe nas telas. Aqui ele existe porque a exportação é lida por uma
// IA, que não tem a tela para traduzir "PROPOSITO" — e a descrição é o que dá
// sentido ao identificador. Alterar um exige alterar o outro.
type MotivatorInfo struct {
	Nome      string
	Descricao string
}

var InfoDosMotivadores = map[Motivator]MotivatorInfo{
	MotivatorCuriosidade: {"Curiosidade", "espaço para aprender e testar novas ideias"},
	MotivatorLiberdade:   {"Liberdade", "autonomia para definir como e quando fazer"},
	MotivatorProposito:   {"Propósito", "conexão com uma causa ou objetivo maior"},
	MotivatorMaestria:    {"Maestria", "desafios práticos para evoluir na área"},
	MotivatorRelacoes:    {"Relações", "boas conexões e espírito de equipe"},
	MotivatorHonra:       {"Honra", "valores pessoais alinhados à empresa"},
	MotivatorAceitacao:   {"Aceitação", "aprovação e sentimento de pertencimento"},
	MotivatorOrdem:       {"Ordem", "processos claros, regras e estabilidade"},
	MotivatorPoder:       {"Poder", "voz ativa para influenciar decisões"},
	MotivatorStatus:      {"Status", "reconhecimento formal e prestígio"},
}
