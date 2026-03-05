package agent

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// EnhancedTranslatorAgent 增强版翻译助手Agent
type EnhancedTranslatorAgent struct {
	llm         model.ChatModel
	intentAgent *IntentAgent
}

// GetLLM 获取底层的 LLM 模型
func (a *EnhancedTranslatorAgent) GetLLM() model.ChatModel {
	return a.llm
}

// NewEnhancedTranslatorAgent 创建增强版翻译助手Agent
func NewEnhancedTranslatorAgent(llm model.ChatModel) *EnhancedTranslatorAgent {
	return &EnhancedTranslatorAgent{
		llm:         llm,
		intentAgent: NewIntentAgent(llm),
	}
}

// TranslateWithIntent 带意图识别的翻译
func (a *EnhancedTranslatorAgent) TranslateWithIntent(ctx context.Context, text string) (*TranslateResult, *IntentResult, error) {
	// 1. 先进行意图识别
	intentResult, err := a.intentAgent.RecognizeScene(ctx, text)
	if err != nil {
		return nil, nil, err
	}

	// 2. 根据意图自动确定方向
	var direction TranslateDirection
	switch intentResult.Scene {
	case SceneRequirement:
		direction = ProductToDev
	case SceneTechnical:
		direction = DevToProduct
	default:
		// 如果无法判断，默认产品→开发
		direction = ProductToDev
	}

	// 3. 执行翻译（包含缺失信息补充）
	result, err := a.TranslateWithMissingInfo(ctx, text, direction, intentResult)
	if err != nil {
		return nil, nil, err
	}

	return result, intentResult, nil
}

// TranslateWithMissingInfo 翻译并补充缺失信息
func (a *EnhancedTranslatorAgent) TranslateWithMissingInfo(ctx context.Context, text string, direction TranslateDirection, intent *IntentResult) (*TranslateResult, error) {
	prompt := buildEnhancedPrompt(text, direction, intent)

	messages := []*schema.Message{
		{
			Role:    schema.System,
			Content: "你是一位专业的职能沟通翻译专家，擅长在产品经理和开发工程师之间进行精准翻译，并能主动识别和补充缺失的关键信息。",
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

// TranslateStreamWithIntent 带意图识别的流式翻译
func (a *EnhancedTranslatorAgent) TranslateStreamWithIntent(ctx context.Context, text string) (*schema.StreamReader[*schema.Message], *IntentResult, TranslateDirection, error) {
	// 1. 先进行意图识别
	intentResult, err := a.intentAgent.RecognizeScene(ctx, text)
	if err != nil {
		return nil, nil, ProductToDev, err
	}

	// 2. 根据意图自动确定方向
	var direction TranslateDirection
	switch intentResult.Scene {
	case SceneRequirement:
		direction = ProductToDev
	case SceneTechnical:
		direction = DevToProduct
	default:
		direction = ProductToDev
	}

	// 3. 执行流式翻译
	streamReader, err := a.translateStreamWithMissingInfo(ctx, text, direction, intentResult)
	if err != nil {
		return nil, nil, direction, err
	}

	return streamReader, intentResult, direction, nil
}

// translateStreamWithMissingInfo 流式翻译并补充缺失信息
func (a *EnhancedTranslatorAgent) translateStreamWithMissingInfo(ctx context.Context, text string, direction TranslateDirection, intent *IntentResult) (*schema.StreamReader[*schema.Message], error) {
	prompt := buildEnhancedPrompt(text, direction, intent)

	messages := []*schema.Message{
		{
			Role:    schema.System,
			Content: "你是一位专业的职能沟通翻译专家，擅长在产品经理和开发工程师之间进行精准翻译，并能主动识别和补充缺失的关键信息。",
		},
		{
			Role:    schema.User,
			Content: prompt,
		},
	}

	return a.llm.Stream(ctx, messages)
}

// buildEnhancedPrompt 构建增强版提示词（包含缺失信息补充）
func buildEnhancedPrompt(text string, direction TranslateDirection, intent *IntentResult) string {
	// 构建缺失信息提示
	var missingInfoPrompt string
	if len(intent.MissingInfo) > 0 {
		missingInfoPrompt = "\n\n**识别到的缺失信息（请在翻译中补充）：**\n"
		for i, info := range intent.MissingInfo {
			missingInfoPrompt += fmt.Sprintf("%d. %s\n", i+1, info)
		}
	}

	// 构建关键信息提示
	var keyPointsPrompt string
	if len(intent.KeyPoints) > 0 {
		keyPointsPrompt = "\n\n**输入内容的关键信息：**\n"
		for i, point := range intent.KeyPoints {
			keyPointsPrompt += fmt.Sprintf("%d. %s\n", i+1, point)
		}
	}

	switch direction {
	case ProductToDev:
		return fmt.Sprintf(`你是一位技术翻译专家，专门帮助开发工程师理解产品经理的需求。

请将以下产品经理的描述翻译成开发工程师能理解的技术语言。

**场景识别：** 这是一个%s场景（置信度: %.2f）
%s%s

**产品原始需求：**
%s

**翻译要求：**
1. 识别核心功能需求
2. 建议可能的技术实现方案（如算法类型、架构选择等）
3. 指出需要考虑的技术细节（数据来源、性能要求、实时性、安全性等）
4. 预估开发工作量和复杂度
5. 提出潜在的技术风险和挑战
6. **主动补充缺失的技术关注点**（如数据存储、接口设计、异常处理等）

**输出格式：**
请用清晰的条目化方式输出，包含：
- 核心需求理解
- 技术实现建议
- 需要关注的技术细节
- 工作量预估
- 潜在风险
- 补充的技术关注点

请确保翻译结果对开发工程师实用且完整。`,
			getSceneNameCN(intent.Scene),
			intent.Confidence,
			keyPointsPrompt,
			missingInfoPrompt,
			text)

	case DevToProduct:
		return fmt.Sprintf(`你是一位产品翻译专家，专门帮助产品经理理解技术工程师的技术方案。

请将以下开发工程师的技术描述翻译成产品经理能理解的业务语言。

**场景识别：** 这是一个%s场景（置信度: %.2f）
%s%s

**技术原始描述：**
%s

**翻译要求：**
1. 解释技术改进对用户体验的实际影响
2. 说明对业务指标的提升（如留存、转化、收入等）
3. 指出商业价值（成本降低、效率提升、风险减少等）
4. 说明支持的业务增长空间
5. 用非技术语言表达技术成果的价值
6. **主动补充缺失的业务价值点**（如市场竞争力、用户满意度、运营效率等）

**输出格式：**
请用清晰的条目化方式输出，包含：
- 技术改进概述
- 对用户体验的影响
- 业务价值分析
- 成本效益评估
- 增长空间
- 补充的业务价值点

请确保翻译结果对产品经理易懂且有商业价值。`,
			getSceneNameCN(intent.Scene),
			intent.Confidence,
			keyPointsPrompt,
			missingInfoPrompt,
			text)

	default:
		return text
	}
}

// getSceneNameCN 获取场景中文名
func getSceneNameCN(scene SceneType) string {
	switch scene {
	case SceneRequirement:
		return "需求讨论"
	case SceneTechnical:
		return "技术方案"
	default:
		return "未知"
	}
}

// FormatIntentResult 格式化意图识别结果用于显示
func FormatIntentResult(intent *IntentResult) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📊 **场景识别：** %s (置信度: %.0f%%)\n", getSceneNameCN(intent.Scene), intent.Confidence*100))

	if len(intent.KeyPoints) > 0 {
		sb.WriteString("\n🔑 **关键信息：**\n")
		for i, point := range intent.KeyPoints {
			sb.WriteString(fmt.Sprintf("  %d. %s\n", i+1, point))
		}
	}

	if len(intent.MissingInfo) > 0 {
		sb.WriteString("\n⚠️ **缺失信息（已补充）：**\n")
		for i, info := range intent.MissingInfo {
			sb.WriteString(fmt.Sprintf("  %d. %s\n", i+1, info))
		}
	}

	return sb.String()
}
