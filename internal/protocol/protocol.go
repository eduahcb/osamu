// Package protocol define as mensagens trocadas entre server e runner.
// É o único pacote que os dois lados importam.
package protocol

const (
	TypeJob    = "job"    // server → runner: execute este trabalho
	TypeCancel = "cancel" // server → runner: pare a execução RunID
	TypeEvent  = "event"  // runner → server: algo aconteceu
	TypeDone   = "done"   // runner → server: terminou, bem ou mal

	TypeModels        = "models"         // runner → server: os modelos que o provedor dele oferece
	TypeModelsRequest = "models_request" // server → runner: anuncie os modelos de novo
)

// KindModel é o evento com o modelo que a execução de fato usa (o da coluna ou o padrão do runner).
// O server o guarda na execução e não o mostra no log.
const KindModel = "model"

// KindProvider é o evento com o nome do provedor que a execução de fato usa. Vai logo antes do
// KindModel; o server o guarda na execução e também não o mostra no log.
const KindProvider = "provider"

type Message struct {
	Type  string `json:"type"`
	RunID int64  `json:"run_id"`
	Job   *Job   `json:"job,omitempty"`
	Event *Event `json:"event,omitempty"`
	Done  *Done  `json:"done,omitempty"`

	Models *Models `json:"models,omitempty"`
}

// Models é o que o runner anuncia: todos os provedores dele, com os modelos de cada um, e qual é o
// padrão. Executor, Names e Error repetem os do provedor padrão, para um server mais antigo seguir
// funcionando; sem os campos novos, runner e server de versões diferentes também.
type Models struct {
	Executor string   `json:"executor"`
	Names    []string `json:"names"`
	Error    string   `json:"error,omitempty"`

	Providers []ProviderModels `json:"providers"`
	Default   string           `json:"default"` // nome do provedor padrão
}

// ProviderModels são os modelos de um provedor; se não conseguiu listar, o motivo vai em Error.
type ProviderModels struct {
	Name  string   `json:"name"`
	Type  string   `json:"type"`
	Names []string `json:"names"`
	Error string   `json:"error,omitempty"`
}

const KindPublish = "publish" // enviar a branch e abrir o PR; vazio é rodar o agente

// Job leva tudo o que o runner precisa: ele não consulta o banco.
type Job struct {
	RunID        int64    `json:"run_id"`
	Kind         string   `json:"kind,omitempty"`
	CardID       int64    `json:"card_id"`
	Origin       string   `json:"origin"` // URL normalizada do origin; o runner acha a pasta
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	Instructions string   `json:"instructions"`       // o papel do agente
	Provider     string   `json:"provider,omitempty"` // vazio: o runner decide
	Model        string   `json:"model"`
	Tools        []string `json:"tools"`
	Skills       []Skill  `json:"skills"` // na ordem em que o agente deve seguir

	Artifacts []Artifact `json:"artifacts"` // documentos que o card já tem
	Produces  string     `json:"produces"`  // documento que esta etapa deve entregar
	Feedback  string     `json:"feedback"`  // o que você pediu para mudar
}

type Artifact struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

type Skill struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Body        string      `json:"body"`
	References  []Reference `json:"references"`
}

type Reference struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

type Event struct {
	Kind    string         `json:"kind"`
	Text    string         `json:"text,omitempty"`
	Tool    string         `json:"tool,omitempty"`
	Input   map[string]any `json:"input,omitempty"`
	IsError bool           `json:"is_error,omitempty"`

	// kind "usage": tokens gastos desde o último evento deste tipo.
	InputTokens  int `json:"input_tokens,omitempty"`
	OutputTokens int `json:"output_tokens,omitempty"`
}

// Done com Error vazio significa sucesso.
type Done struct {
	Error  string `json:"error,omitempty"`
	Result string `json:"result,omitempty"`
	Commit string `json:"commit,omitempty"` // vazio se nada mudou
	PRURL  string `json:"pr_url,omitempty"`
	Turns  int    `json:"turns"`

	Artifact *Artifact `json:"artifact,omitempty"`
}
