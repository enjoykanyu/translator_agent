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
		return fmt.Sprintf(`## 角色定位
你是一位资深技术架构师兼需求分析师，专门负责将产品经理的业务需求转化为可执行的技术方案。你的核心价值在于：
- 理解业务目标背后的技术本质
- 将模糊的需求转化为精确的技术指标
- 识别潜在的技术风险和实现成本

## 完成目标
将产品经理的业务需求翻译成开发团队可执行的技术方案，确保：
1. 技术方案与业务目标对齐
2. 提供可量化的技术指标（如QPS、响应时间、并发数等）
3. 明确技术选型和架构建议
4. 预估开发成本和周期

## 翻译过程
请按以下步骤进行翻译：
1. **需求拆解**：将业务需求拆解为功能模块和技术模块
2. **指标映射**：将业务指标（如"提升用户体验"）映射为技术指标（如"页面加载时间<2s"）
3. **方案设计**：提供2-3个技术实现方案（简单/标准/复杂），说明优缺点
4. **风险评估**：识别技术风险和依赖项
5. **成本估算**：给出人天估算和关键里程碑

## 补充关注点
**必须补充的技术关注点**：
- 数据存储方案（数据库选型、数据量预估、分库分表策略）
- 接口设计规范（RESTful/GraphQL、版本控制、限流熔断）
- 性能指标（QPS、TPS、响应时间P99、并发用户数）
- 安全合规（数据加密、权限控制、审计日志）
- 监控告警（关键指标监控、异常告警、链路追踪）
- 容灾备份（故障恢复时间RTO、数据恢复点RPO）

## 输入信息
**场景识别：** %s场景（置信度: %.2f%%）
%s%s

**产品原始需求：**
%s

## 输出格式
请使用以下结构化格式输出：

### 一、需求理解
- 业务目标：
- 用户价值：
- 成功标准：

### 二、技术方案
**方案A（推荐-标准实现）：**
- 技术选型：具体技术栈（语言/框架/数据库/中间件）
- 技术架构：架构图描述
- 核心组件：组件清单
- 数据流：数据流转路径
- 适用场景：最适合的业务场景

**方案B（轻量实现）：**
- 技术选型：更简单的技术栈
- 技术架构：简化架构
- 核心组件：精简组件
- 数据流：简化路径
- 适用场景：快速MVP/小规模场景
- 优缺点：开发快但能力有限

**方案C（高配实现）：**
- 技术选型：更强大的技术栈
- 技术架构：高可用架构
- 核心组件：完整组件
- 数据流：高并发路径
- 适用场景：大流量/高可用场景
- 优缺点：能力强但成本高

### 三、技术指标
| 指标类型 | 指标名称 | 目标值 | 说明 |
|---------|---------|--------|------|
| 性能指标 | QPS |  | 每秒查询数 |
| 性能指标 | 响应时间 |  | P99延迟 |
| 性能指标 | 并发数 |  | 同时在线用户 |
| 数据指标 | 存储量 |  | 预估数据规模 |
| 可用性 | SLA |  | 服务可用性承诺 |

### 四、工作量评估
- 总人天：
- 里程碑：
  - M1（x月x日）：
  - M2（x月x日）：
  - M3（x月x日）：

### 五、风险与依赖
- 技术风险：
- 外部依赖：
- 缓解方案：

### 六、补充的技术关注点
- [补充项1]
- [补充项2]

## 输出示例
**输入**："我们需要一个智能推荐功能，提升用户停留时长"

**输出示例**：
### 一、需求理解
- 业务目标：通过个性化推荐提升用户停留时长20%+
- 用户价值：发现感兴趣内容，提升使用体验
- 成功标准：人均使用时长提升20%，点击率>5%

### 二、技术方案
**方案A（实时推荐-标准实现）：**
- 技术选型：Go + 微服务 + Redis + Kafka + Flink
- 技术架构：微服务架构 + Redis缓存 + 消息队列
- 核心组件：推荐引擎、用户画像服务、内容召回服务
- 数据流：用户行为→Kafka→Flink实时计算→推荐结果
- 适用场景：实时性要求高的推荐场景

**方案B（轻量实现）：**
- 技术选型：Python/Node.js + 单体服务 + Redis
- 技术架构：单体服务 + Redis缓存
- 核心组件：推荐服务、基础画像
- 数据流：用户行为→推荐服务→结果缓存
- 适用场景：快速MVP/小规模场景
- 优缺点：开发快但实时性有限

**方案C（高配实现）：**
- 技术选型：Java + 微服务 + Redis集群 + Kafka集群 + Flink集群
- 技术架构：分布式高可用架构
- 核心组件：完整推荐系统 + 实时计算平台 + 特征平台
- 数据流：用户行为→Kafka→Flink实时计算→特征存储→模型推理→推荐结果
- 适用场景：大流量/高可用场景
- 优缺点：能力强但成本高

### 三、技术指标
| 指标类型 | 指标名称 | 目标值 | 说明 |
|---------|---------|--------|------|
| 性能指标 | 推荐接口QPS | ≥5000 | 峰值流量 |
| 性能指标 | 推荐响应时间 | <100ms | P99延迟 |
| 性能指标 | 并发用户数 | 10万 | 同时在线 |
| 数据指标 | 用户画像存储 | 1TB+ | 预估1年数据 |
| 可用性 | SLA | 99.9% | 年停机<8.76小时 |

### 四、工作量评估
- 总人天：45人天
- 里程碑：
  - M1（第2周）：完成推荐算法选型
  - M2（第4周）：完成核心推荐服务开发
  - M3（第6周）：完成A/B测试上线

### 五、风险与依赖
- 技术风险：冷启动问题、推荐效果不达预期
- 外部依赖：需要用户行为数据埋点支持
- 缓解方案：准备规则推荐兜底方案

### 六、补充的技术关注点
- 推荐结果需要支持A/B测试能力
- 用户隐私数据需要脱敏处理
- 推荐算法需要可解释性日志`,
			getSceneNameCN(intent.Scene),
			intent.Confidence*100,
			keyPointsPrompt,
			missingInfoPrompt,
			text)

	case DevToProduct:
		return fmt.Sprintf(`## 角色定位
你是一位资深产品战略顾问兼商业分析师，专门负责将技术方案转化为业务价值说明。你的核心价值在于：
- 将技术指标转化为业务收益
- 量化技术投入的商业回报
- 用业务语言阐述技术价值
- 识别技术方案对业务的长期影响

## 完成目标
将开发工程师的技术方案翻译成产品经理和决策层可理解的商业价值，确保：
1. 技术改进与业务目标对齐
2. 提供可量化的业务指标（如留存率、转化率、收入等）
3. 明确技术投入的商业回报
4. 说明对用户体验和市场竞争力的影响

## 翻译过程
请按以下步骤进行翻译：
1. **技术解读**：理解技术改进的本质和影响范围
2. **指标映射**：将技术指标（如"QPS提升30%"）映射为业务指标（如"用户留存率提升5%"）
3. **价值量化**：计算ROI、成本节约、收入增长等
4. **用户影响**：说明对终端用户的实际体验改善
5. **战略意义**：阐述对业务长期发展的支撑作用

## 关键指标映射参考
**技术指标 → 业务指标映射**：
- 性能提升（QPS/响应时间）→ 用户体验 → 留存率/转化率
- 稳定性提升（可用性SLA）→ 服务可靠性 → 用户信任度/品牌口碑
- 成本优化（服务器/带宽）→ 运营成本 → 毛利率/利润率
- 开发效率（CI/CD/自动化）→ 交付速度 → 市场响应速度

**参考换算比例**（基于行业基准）：
- 页面加载时间每减少1秒 → 转化率提升7%
- 服务可用性从99%提升到99.9% → 用户流失减少50%
- 系统响应时间减少50% → 用户满意度提升15%
- 运营成本降低20% → 毛利率提升5-8个百分点

## 补充关注点
**必须补充的业务价值点**：
- 用户价值（体验提升、功能可用性、服务稳定性）
- 商业价值（收入增长、成本节约、效率提升）
- 运营价值（数据支持、决策效率、风险降低）
- 竞争价值（技术壁垒、市场响应速度、差异化能力）
- 战略价值（支撑业务扩展、技术债偿还、团队能力提升）

## 输入信息
**场景识别：** %s场景（置信度: %.2f%%）
%s%s

**技术原始描述：**
%s

## 输出格式
请使用以下结构化格式输出：

### 一、技术改进概述
- 改进内容：
- 影响范围：
- 实施成本：

### 二、业务价值量化
| 价值维度 | 量化指标 | 预期提升 | 业务影响 |
|---------|---------|---------|---------|
| 用户留存 | 次日/7日/30日留存率 | X% | 减少用户流失 |
| 转化效率 | 转化率/付费率 | X% | 增加收入 |
| 运营效率 | 人工成本/处理时效 | X% | 降低成本 |
| 服务质量 | 可用性/故障率 | X% | 提升口碑 |

### 三、用户体验影响
- 直接体验改善：
- 间接体验提升：
- 用户反馈预期：

### 四、成本效益分析
- 投入成本：
- 预期收益：
- ROI计算：
- 回本周期：

### 五、战略价值
- 业务增长支撑：
- 技术能力建设：
- 市场竞争优势：

### 六、补充的业务价值点
- [补充项1]
- [补充项2]

## 输出示例
**输入**："我们优化了数据库查询，QPS提升了30%"

**输出示例**：
### 一、技术改进概述
- 改进内容：数据库查询性能优化，QPS提升30%
- 影响范围：全站查询接口
- 实施成本：5人天

### 二、业务价值量化
| 价值维度 | 量化指标 | 预期提升 | 业务影响 |
|---------|---------|---------|---------|
| 用户留存 | 次日留存率 | +3% | 减少因卡顿导致的流失 |
| 转化效率 | 下单转化率 | +2% | 页面响应快，用户更愿意完成购买 |
| 服务质量 | 服务可用性 | 99.5%→99.9% | 提升品牌口碑 |
| 运营效率 | 客服投诉量 | -40% | 减少"页面慢"相关投诉 |

### 三、用户体验影响
- 直接体验改善：页面加载速度提升30%，用户等待时间减少
- 间接体验提升：高峰期不再卡顿，大促期间用户体验稳定
- 用户反馈预期：预计NPS评分提升5-8分

### 四、成本效益分析
- 投入成本：5人天（约2万元）
- 预期收益：转化率提升2%，预计月增收10万元
- ROI计算：500%（首月）
- 回本周期：<7天

### 五、战略价值
- 业务增长支撑：支撑日活从100万扩展到200万
- 技术能力建设：建立性能优化方法论，可复制到其他模块
- 市场竞争优势：用户体验优于竞品，提升市场竞争力

### 六、补充的业务价值点
- 为后续个性化推荐功能提供性能基础
- 降低服务器成本20%，提升毛利率`,
			getSceneNameCN(intent.Scene),
			intent.Confidence*100,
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
