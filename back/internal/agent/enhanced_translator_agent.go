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
			Content: getSystemPrompt(),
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
			Content: getSystemPrompt(),
		},
		{
			Role:    schema.User,
			Content: prompt,
		},
	}

	return a.llm.Stream(ctx, messages)
}

// buildEnhancedPrompt 构建增强版提示词（复用基础版提示词 + 添加意图识别信息）
func buildEnhancedPrompt(text string, direction TranslateDirection, intent *IntentResult) string {
	// 直接复用基础版的提示词构建函数
	var basePrompt string
	switch direction {
	case ProductToDev:
		basePrompt = buildProductToDevPrompt(text)
	case DevToProduct:
		basePrompt = buildDevToProductPrompt(text)
	default:
		basePrompt = text
	}

	// 构建意图识别补充信息
	var intentInfo strings.Builder
	intentInfo.WriteString(fmt.Sprintf("\n\n---\n**智能分析信息：**\n- 场景识别：%s场景（置信度: %.0f%%）\n",
		getSceneNameCN(intent.Scene), intent.Confidence*100))

	// 添加关键信息
	if len(intent.KeyPoints) > 0 {
		intentInfo.WriteString("\n**关键信息：**\n")
		for i, point := range intent.KeyPoints {
			intentInfo.WriteString(fmt.Sprintf("%d. %s\n", i+1, point))
		}
	}

	// 添加缺失信息提示
	if len(intent.MissingInfo) > 0 {
		intentInfo.WriteString("\n**缺失信息（请在翻译中补充）：**\n")
		for i, info := range intent.MissingInfo {
			intentInfo.WriteString(fmt.Sprintf("%d. %s\n", i+1, info))
		}
	}

	return basePrompt + intentInfo.String()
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
