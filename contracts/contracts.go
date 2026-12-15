package contracts

import "ergo.services/ergo/gen"

// PRODUCERS
const (
	ProducerWeb    gen.Atom = "webproducer"
	ProducerConfig gen.Atom = "configproducer"
	ProducerLlm    gen.Atom = "llmproducer"
)

// EVENT_NAMES
const (
	EventReceived  gen.Atom = "event_received"
	EventPrepared  gen.Atom = "event_prepared"
	EventProcessed gen.Atom = "event_processed"
)

// TARGETS
const (
	TargetPrepare  gen.Atom = "configmanager"
	TargetProcess  gen.Atom = "llmgateway"
	TargetComplete gen.Atom = "webfeed"
)

// MODELS
type GenerationRequest struct {
	Stage     string
	Performed bool

	Input  RequestInput
	Config ModelConfig
	Output GenerationResult
}

type RequestInput struct {
	ID        string
	Dialog    []string
	Comment   string
	Assistant string
}

type ModelConfig struct {
	Router       string
	APIKey       string
	Model        string
	Prompt       string
	SystemPrompt string
	Temperature  float32
	MaxTokens    int
	TopP         float32
}

type GenerationResult struct {
	Text  string
	Usage int
}
