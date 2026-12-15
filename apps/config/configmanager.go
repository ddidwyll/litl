package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ergo.services/ergo/act"
	"ergo.services/ergo/gen"
	"gopkg.in/yaml.v3"
)

type Assistant struct {
	Model        string  `yaml:"model"`
	SystemPrompt string  `yaml:"system_prompt"`
	Temperature  float32 `yaml:"temperature,omitempty"`
	MaxTokens    int     `yaml:"max_tokens,omitempty"`
	TopP         float32 `yaml:"top_p,omitempty"`
}

type ConfigData struct {
	Router     string               `yaml:"router"`
	APIKey     string               `yaml:"api_key"`
	Assistants map[string]Assistant `yaml:"assistants"`
}

type ConfigManager struct {
	act.Actor
	config *ConfigData
}

func (cm *ConfigManager) Init(_ ...any) error {
	if err := cm.load(); err != nil {
		return err
	}
	cm.Log().Info("[ConfigManager] started")
	return nil
}

func (cm *ConfigManager) HandleMessage(_ gen.PID, message any) error {
	r, ok := message.(genReq)
	if !ok {
		return fmt.Errorf("[ConfigManager] unexpected message: %v", message)
	}

	assistantType := r.Input.Assistant
	assistant, has := cm.config.Assistants[assistantType]
	if !has {
		return fmt.Errorf("[ConfigManager] unexpected assistant: %s", assistantType)
	}

	req := cm.buildRequest(r, assistant)
	return cm.Send(producer, req)
}

func (cm *ConfigManager) buildRequest(r genReq, a Assistant) genReq {
	config := modelCfg{
		Router:       cm.config.Router,
		APIKey:       cm.config.APIKey,
		Prompt:       cm.buildPrompt(r.Input),
		SystemPrompt: cm.buildSystemPrompt(r.Input, a),
		Model:        a.Model,
		Temperature:  a.Temperature,
		MaxTokens:    a.MaxTokens,
		TopP:         a.TopP,
	}

	r.Config = config

	return r
}

func (cm *ConfigManager) buildPrompt(r reqInput) (prompt string) {
	prompt = "This is the current dialogue between the user and his interlocutor:"
	for _, msg := range r.Dialog {
		prompt = prompt + "\n" + msg
	}
	return
}

func (cm *ConfigManager) buildSystemPrompt(r reqInput, a Assistant) (prompt string) {
	prompt = `
	[INSTRUCTIONS - STRICT RULES]
	You are an AI drafting assistant. Your task is to generate a reply ON BEHALF OF the User, addressed to the Interlocutor.
  1. Output ONLY the raw text of the reply. Do NOT use markdown, do NOT add phrases like "Вот ваш ответ:" or "Конечно!".
  2. The text will be directly inserted into an active input field by a browser extension. Any extra characters will ruin the user experience.
  3. Follow the style and guidelines provided in Russian below.\n`

	prompt = prompt + a.SystemPrompt

	if c := strings.TrimSpace(r.Comment); c != "" {
		comment := `
		This is a comment from the user, it may contain tips and wishes about reply or example:`
		prompt = fmt.Sprintf("%s\n%s\n%s", prompt, comment, c)
	}

	return
}

func (cm *ConfigManager) HandleCall(_ gen.PID, _ gen.Ref, _ any) (any, error) {
	return nil, cm.load()
}

func (cm *ConfigManager) load() error {
	// TODO: move config file
	// configDir, _ := os.UserConfigDir()
	// path := filepath.Join(configDir, "titl", "config.yaml")

	configDir, _ := os.Getwd()
	path := filepath.Join(configDir, "config.yaml")

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("[ConfigManager] failed to load: config.yaml")
	}

	if err := yaml.Unmarshal(data, &cm.config); err != nil {
		return err
	}

	if cm.config.APIKey == "" {
		cm.config.APIKey = os.Getenv("LITL_API_KEY")
	}

	if cm.config.Router == "" {
		cm.config.Router = os.Getenv("LITL_ROUTER_URL")
	}

	return nil
}
