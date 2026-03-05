package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// SceneType 场景类型
type SceneType string

const (
	// SceneRequirement 需求讨论场景
	SceneRequirement SceneType = "requirement"
	// SceneTechnical 技术方案场景
	SceneTechnical SceneType = "technical"
	// SceneUnknown 未知场景
	SceneUnknown SceneType = "unknown"
)

// IntentResult 意图识别结果
type IntentResult struct {
	Scene       SceneType `json:"scene"`
	Confidence  float64   `json:"confidence"`
	KeyPoints   []string  `json:"key_points"`
	MissingInfo []string  `json:"missing_info"`
}

// IntentAgent 意图识别Agent
type IntentAgent struct {
	llm model.ChatModel
}

// NewIntentAgent 创建意图识别Agent
func NewIntentAgent(llm model.ChatModel) *IntentAgent {
	return &IntentAgent{
		llm: llm,
	}
}

// RecognizeScene 识别输入内容的场景类型
func (a *IntentAgent) RecognizeScene(ctx context.Context, text string) (*IntentResult, error) {
	prompt := fmt.Sprintf(`你是一位专业的需求分析专家，擅长识别沟通内容的类型。

请分析以下输入内容，判断它属于"需求讨论"还是"技术方案"场景。

**输入内容：**
%s

**分析要求：**
1. 判断场景类型（requirement/technical/unknown）
2. 给出置信度（0-1之间）
3. 提取关键信息点
4. 识别缺失的重要信息（对方角色会关心的信息）

**场景定义：**
- requirement（需求讨论）：描述功能需求、用户价值、商业目标、产品规划等
- technical（技术方案）：描述技术实现、架构设计、性能优化、代码重构等
- unknown（未知）：无法明确判断

**输出格式（JSON）：**
{
  "scene": "requirement|technical|unknown",
  "confidence": 0.95,
  "key_points": ["关键信息1", "关键信息2"],
  "missing_info": ["缺失信息1", "缺失信息2"]
}

请只输出JSON格式，不要其他解释。`, text)

	messages := []*schema.Message{
		{
			Role:    schema.System,
			Content: "你是一位专业的需求分析专家，擅长识别沟通内容的类型和提取关键信息。",
		},
		{
			Role:    schema.User,
			Content: prompt,
		},
	}

	// 调用模型
	resp, err := a.llm.Generate(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("意图识别失败: %w", err)
	}

	// 解析JSON响应
	content := resp.Content
	// 提取JSON部分
	startIdx := strings.Index(content, "{")
	endIdx := strings.LastIndex(content, "}")
	if startIdx == -1 || endIdx == -1 || startIdx >= endIdx {
		return &IntentResult{
			Scene:      SceneUnknown,
			Confidence: 0.5,
		}, nil
	}

	jsonStr := content[startIdx : endIdx+1]
	var result IntentResult
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return &IntentResult{
			Scene:      SceneUnknown,
			Confidence: 0.5,
		}, nil
	}

	return &result, nil
}

// AutoDetectDirection 自动检测翻译方向
func (a *IntentAgent) AutoDetectDirection(ctx context.Context, text string) (TranslateDirection, *IntentResult, error) {
	result, err := a.RecognizeScene(ctx, text)
	if err != nil {
		return ProductToDev, nil, err
	}

	// 根据场景自动判断方向
	var direction TranslateDirection
	switch result.Scene {
	case SceneRequirement:
		// 需求讨论 → 产品→开发
		direction = ProductToDev
	case SceneTechnical:
		// 技术方案 → 开发→产品
		direction = DevToProduct
	default:
		// 默认产品→开发
		direction = ProductToDev
	}

	return direction, result, nil
}
