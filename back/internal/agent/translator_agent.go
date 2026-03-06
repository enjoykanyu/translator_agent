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

// TranslateStream 执行流式翻译
func (a *TranslatorAgent) TranslateStream(ctx context.Context, text string, direction TranslateDirection) (*schema.StreamReader[*schema.Message], error) {
	prompt := buildPrompt(text, direction)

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

	// 返回流式读取器
	return a.llm.Stream(ctx, messages)
}

// getSystemPrompt 获取系统提示词
func getSystemPrompt() string {
	return `你是一位精通产品和技术的沟通桥梁专家。你既懂产品经理的业务语言和用户思维，也懂开发工程师的技术语言和系统思维。

你的核心价值：
1. 理解双方的关注点差异，进行精准翻译
2. 补充缺失的关键信息，促进有效沟通
3. 用对方能理解的语言表达，避免信息丢失

翻译原则：
- 产品→开发：聚焦"需要解决什么问题"和"技术实现关键点"
- 开发→产品：聚焦"对业务的价值"和"用户能感受到的改善"`
}

// buildPrompt 构建提示词
func buildPrompt(text string, direction TranslateDirection) string {
	switch direction {
	case ProductToDev:
		return buildProductToDevPrompt(text)
	case DevToProduct:
		return buildDevToProductPrompt(text)
	default:
		return text
	}
}

// buildProductToDevPrompt 构建产品→开发提示词
func buildProductToDevPrompt(text string) string {
	return fmt.Sprintf(`## 翻译方向：产品需求 → 技术理解

### 你的角色
你是产品与技术之间的桥梁翻译官。你的任务是把产品经理的需求描述，翻译成开发工程师能快速理解的技术要点。

### 翻译原则
- 保留业务目标，但用技术语言重述
- 识别功能类型，给出技术实现方向
- 主动补充开发关心的：数据、性能、边界、依赖
- 不直接给完整方案，而是给出"技术思考框架"

**产品需求**：%s

**输出要求**：
1. 先判断功能类型（推荐/搜索/支付/IM/内容/交易/数据/其他）
2. 根据功能类型给出对应的技术要点
3. 提供3个实现方案（轻量/标准/高配）
4. 补充开发关心的技术指标

**输出格式**：

### 一、需求理解
- 业务目标：【一句话概括】
- 用户价值：【核心价值】
- 功能类型：【具体类型】

### 二、技术实现要点
【根据识别的功能类型，列出关键技术问题】

- 推荐系统→算法类型、数据来源、实时性、召回策略
- 搜索功能→索引构建、查询理解、排序策略  
- 支付功能→支付渠道、风控策略、对账机制
- IM功能→消息模型、实时推送、离线消息
- 内容功能→内容存储、审核机制、分发策略
- 交易功能→订单状态、库存扣减、事务一致性
- 数据功能→数据来源、处理方式、展示形式

### 三、技术指标
| 指标 | 建议值 |
|-----|-------|
| QPS | 【数值】|
| 响应时间 | 【数值】|
| 并发数 | 【数值】|
| 可用性 | 【SLA】|

### 四、实现方案
**轻量方案**：快速MVP，约X人天，适合验证需求
**标准方案**：平衡方案，约X人天，适合核心功能
**高配方案**：高可用架构，约X人天，适合大规模

### 五、需澄清问题
- 边界情况：【数据不足/异常处理】
- 数据依赖：【已有数据/需埋点】
- 优先级：【MVP必须功能】`, text)
}

// buildDevToProductPrompt 构建开发→产品提示词
func buildDevToProductPrompt(text string) string {
	return fmt.Sprintf(`你是产品顾问，请将技术方案翻译成业务价值说明。

**技术方案**：%s

**输出要求**：
1. 理解技术改进的本质（性能/稳定性/成本/效率）
2. 将技术指标映射为业务指标（留存/转化/收入/成本）
3. 量化商业价值（ROI/用户价值/战略价值）
4. 用业务语言解释技术收益

**参考换算**：
- QPS提升30% → 支撑更多用户 → 日活可提升30%
- 响应时间-50% → 用户体验提升 → 转化率+7~15%
- 可用性99%→99.9% → 服务更可靠 → 用户流失-50%
- 运营成本-20% → 毛利率+5~8%

**输出格式**：

### 一、技术改进概述
- 改进内容：【一句话概括】
- 影响范围：【影响的功能/用户/业务】
- 投入成本：【X人天】

### 二、业务价值量化
| 维度 | 指标 | 提升 | 业务影响 |
|-----|------|------|---------|
| 用户留存 | 次日/7日/30日留存 | +X% | 减少流失 |
| 转化效率 | 转化率/付费率 | +X% | 增加收入 |
| 运营效率 | 人工成本/处理时效 | +X% | 降低成本 |
| 服务质量 | 可用性/故障率 | +X% | 提升口碑 |
| 成本节约 | 服务器/人力成本 | -X% | 提升毛利 |

### 三、用户体验影响
- 直接改善：【用户能感知的变化，如页面加载更快】
- 间接提升：【长期收益，如功能更稳定】
- 反馈预期：【NPS评分变化/差评减少】

### 四、商业价值分析
- 收入增长：【如何带来收入增长】
- 成本节约：【运营成本降低】
- ROI：【投入产出比】
- 回本周期：【X个月】

### 五、战略价值
- 业务增长：【支撑的业务规模扩展】
- 技术能力：【可复用的技术能力】
- 竞争优势：【相比竞品的差异化优势】

### 六、风险与建议
- 实施风险：【技术方案本身的风险】
- 业务风险：【对业务的潜在影响】
- 建议：【如何最大化收益/降低风险】`, text)
}
