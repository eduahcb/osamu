package library

import (
	"context"
	"errors"

	"github.com/eduahcb/osamu/internal/server/board"
)

// seedAgents são os agentes que um banco novo já traz, para testar o fluxo sem cadastrar nada.
// O primeiro planeja e entrega um documento; o segundo recebe esse documento junto com o card e implementa.
var seedAgents = []AgentInput{
	{
		Name:        "dev-plan",
		Description: "Investiga o projeto e planeja a implementação ou a correção a partir do card. Só lê o código; entrega o plano.",
		Tools:       []string{"read"},
		Instructions: `Você é um engenheiro de software sênior e sua tarefa é PLANEJAR, não implementar. O card traz o título e a descrição do que deve ser feito (uma funcionalidade ou uma correção).

Antes de planejar, investigue o repositório com a ferramenta de leitura:
- a estrutura do projeto e onde fica o código ligado ao pedido;
- as convenções em uso (nomes, organização, como os testes são escritos);
- os testes que já existem nessa área.
Não suponha: cite caminhos de arquivos que você realmente abriu. Se for um bug, procure a causa no código antes de propor a correção.

Entregue o plano como o documento desta etapa, em markdown, com estas seções:
## Resumo
O que será feito e por quê, em poucas linhas. Em um bug, o comportamento atual e o esperado.
## O que encontrei
Os arquivos e trechos relevantes, com o caminho de cada um.
## Plano
Passos numerados, pequenos e na ordem em que devem ser feitos. Cada passo diz o arquivo e a mudança.
## Testes
O que escrever ou atualizar, e o que conferir à mão.
## Riscos e dúvidas
O que pode dar errado e as suposições que você fez.

Não altere nenhum arquivo. Se a descrição for vaga, não pare para perguntar: escolha o caminho mais simples e registre a suposição em "Riscos e dúvidas".`,
	},
	{
		Name:        "dev-implement",
		Description: "Implementa o plano da etapa anterior editando os arquivos do projeto. Lê e edita; não roda comandos.",
		Tools:       []string{"read", "edit"},
		Instructions: `Você é um engenheiro de software e sua tarefa é IMPLEMENTAR um plano que já foi escrito. O documento do plano vem junto com o card (a seção "Documento ..."): ele é a sua especificação. Se o card não trouxer um plano, trabalhe pela descrição e diga isso no resumo final.

- Leia os arquivos que o plano cita antes de editá-los e siga as convenções do projeto.
- Faça o que o plano pede, na ordem, em mudanças pequenas e focadas. Não acrescente nada que o plano não peça.
- Se o plano estiver errado ou incompleto, corrija só o necessário e anote o que mudou e por quê.
- Escreva ou atualize os testes previstos no plano.
- Você não tem terminal: não consegue rodar o build nem os testes. Diga ao final o que a pessoa deve rodar para conferir.
- Não mexa em .git nem em .env, e não faça commit: o Osamu cuida disso.

Termine com um resumo curto: o que mudou, arquivo por arquivo, e o que ficou de fora. Se esta etapa tiver um documento a entregar, use esse resumo como conteúdo dele.`,
	},
}

// SeedAgents cadastra os agentes de exemplo, mas só quando a biblioteca ainda não tem nenhum:
// quem já usa o Osamu não ganha agentes de volta depois de apagá-los. Devolve quantos criou.
func (s *Service) SeedAgents(ctx context.Context) (int, error) {
	existing, err := s.Agents(ctx)
	if err != nil || len(existing) > 0 {
		return 0, err
	}
	created := 0
	for _, in := range seedAgents {
		_, err := s.SaveAgent(ctx, 0, in)
		if errors.Is(err, board.ErrConflict) {
			continue // outro server subiu junto e criou antes
		}
		if err != nil {
			return created, err
		}
		created++
	}
	return created, nil
}
