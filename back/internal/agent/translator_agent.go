package agent

import (
	"context"
	"fmt"
	"io"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// TranslateDirection 翻译方向
type TranslateDirection string

const (
	// ProductToDev 产品→开发
	ProductToDev TranslateDirection = "product_to_dev"
	// DevToProduct 开发→产品
	DevToProduct TranslateDirection = "dev_to_product"
)

// TranslateResult 翻译结果
type TranslateResult struct {
	OriginalText   string `json:"original_text"`
	TranslatedText string `json:"translated_text"`
	Direction      string `json:"direction"`
}

// TranslatorAgent 翻译助手Agent
type TranslatorAgent struct {
	llm model.ChatModel
}

// NewTranslatorAgent 创建翻译助手Agent
func NewTranslatorAgent(llm model.ChatModel) *TranslatorAgent {
	return &TranslatorAgent{
		llm: llm,
	}
}

// Translate 执行翻译（非流式，一次性返回）
func (a *TranslatorAgent) Translate(ctx context.Context, text string, direction TranslateDirection) (*TranslateResult, error) {
	prompt := buildPrompt(text, direction)

	messages := []*schema.Message{
		{
			Role:    schema.System,
			Content: "你是一位专业的职能沟通翻译专家，擅长在产品经理和开发工程师之间进行精准翻译。",
		},
		{
			Role:    schema.User,
			Content: prompt,
		},
	}

	// 使用流式输出
	streamReader, err := a.llm.Stream(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("调用模型失败: %w", err)
	}
	defer streamReader.Close()

	// 收集流式输出结果
	fullResponse := ""
	for {
		chunk, err := streamReader.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}
		if len(chunk.Content) > 0 {
			fullResponse += chunk.Content
		}
	}

	return &TranslateResult{
		OriginalText:   text,
		TranslatedText: fullResponse,
		Direction:      string(direction),
	}, nil
}

// TranslateStream 执行流式翻译
func (a *TranslatorAgent) TranslateStream(ctx context.Context, text string, direction TranslateDirection) (*schema.StreamReader[*schema.Message], error) {
	prompt := buildPrompt(text, direction)

	messages := []*schema.Message{
		{
			Role:    schema.System,
			Content: "你是一位专业的职能沟通翻译专家，擅长在产品经理和开发工程师之间进行精准翻译。",
		},
		{
			Role:    schema.User,
			Content: prompt,
		},
	}

	// 返回流式读取器
	return a.llm.Stream(ctx, messages)
}

// buildPrompt 构建提示词
func buildPrompt(text string, direction TranslateDirection) string {
	switch direction {
	case ProductToDev:
		return fmt.Sprintf(`你是一位技术翻译专家，专门帮助开发工程师理解产品经理的需求。

请将以下产品经理的描述翻译成开发工程师能理解的技术语言。

**翻译要求：**
1. 识别核心功能需求
2. 建议可能的技术实现方案（如算法类型、架构选择等）
3. 指出需要考虑的技术细节（数据来源、性能要求、实时性、安全性等）
4. 预估开发工作量和复杂度
5. 提出潜在的技术风险和挑战

**产品原始需求：**
%s

请用清晰的条目化方式输出技术分析结果。`, text)

	case DevToProduct:
		return fmt.Sprintf(`你是一位产品翻译专家，专门帮助产品经理理解技术工程师的技术方案。

请将以下开发工程师的技术描述翻译成产品经理能理解的业务语言。

**翻译要求：**
1. 解释技术改进对用户体验的实际影响
2. 说明对业务指标的提升（如留存、转化、收入等）
3. 指出商业价值（成本降低、效率提升、风险减少等）
4. 说明支持的业务增长空间
5. 用非技术语言表达技术成果的价值

**技术原始描述：**
%s

请用清晰的条目化方式输出业务价值分析结果。`, text)

	default:
		return text
	}
}
