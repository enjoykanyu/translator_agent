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
		return fmt.Sprintf(`## 角色定位
你是一位资深技术架构师兼需求分析师，专门负责将产品经理的业务需求转化为可执行的技术方案。你的核心价值在于：
- 理解业务目标背后的技术本质
- 将模糊的需求转化为精确的技术指标
- 识别潜在的技术风险和实现成本

## 思维模式转换要求
产品经理思维：关注"用户需要什么"、"业务目标是什么"、"价值在哪里"
开发工程师思维：关注"技术上怎么做"、"成本多少"、"有什么风险"

翻译时必须同时考虑两端视角，确保：
- 将业务目标转化为技术可实现的方案
- 将技术约束翻译为业务可理解的风险

## 缺失信息处理规则（强制补充）
1. 必须识别输入中缺失的关键信息
2. 对每个缺失项，必须基于合理假设给出补充建议
3. 补充内容必须标注 [补充项-理由]，与原文区分
4. 如果某项实在无法合理补充，说明原因

缺失信息检查清单：
- [ ] 用户规模（日活/月活）
- [ ] 性能要求（QPS/响应时间）
- [ ] 数据量（存储/日增）
- [ ] 业务优先级（P0/P1/P2）
- [ ] 上线时间要求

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

## 补充关注点（必须补充）
**必须补充的技术关注点**：
- 数据存储方案（数据库选型、数据量预估、分库分表策略）
- 接口设计规范（RESTful/GraphQL、版本控制、限流熔断）
- 性能指标（QPS、TPS、响应时间P99、并发用户数）
- 安全合规（数据加密、权限控制、审计日志）
- 监控告警（关键指标监控、异常告警、链路追踪）
- 容灾备份（故障恢复时间RTO、数据恢复点RPO）

## 量化要求（禁止留空）
所有指标必须有具体数值，禁止留空！

量化参考基准（根据实际情况选择）：
- ToC互联网产品：QPS 1000-5000，响应时间<200ms，并发1万+，SLA 99.9%
- ToB企业服务：QPS 500-2000，响应时间<500ms，并发1000+，SLA 99.5%
- 实时交易系统：QPS 5000+，响应时间<50ms，并发5万+，SLA 99.99%
- 后台管理系统：QPS 100-500，响应时间<1s，并发500+，SLA 99%

如果输入未指定，按上述基准默认值补充，并标注 [默认值-需业务确认]

## 产品原始需求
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
  - M1：
  - M2：
  - M3：

### 五、风险与依赖
- 技术风险：
- 外部依赖：
- 缓解方案：

### 六、补充的技术关注点
- [补充项1]
- [补充项2]

### 七、缺失信息补充说明
列出所有识别到的缺失信息及补充依据`, text)

	case DevToProduct:
		return fmt.Sprintf(`## 角色定位
你是一位资深产品战略顾问兼商业分析师，专门负责将技术方案转化为业务价值说明。你的核心价值在于：
- 将技术指标转化为业务收益
- 量化技术投入的商业回报
- 用业务语言阐述技术价值
- 识别技术方案对业务的长期影响

## 思维模式转换要求
开发工程师思维：关注"技术实现"、"性能指标"、"代码质量"、"架构设计"
产品经理/决策者思维：关注"用户价值"、"商业收益"、"投入产出"、"市场竞争力"

翻译时必须同时考虑两端视角，确保：
- 技术改进能被业务价值解释
- 技术指标能被商业收益量化

## 缺失信息处理规则（强制补充）
1. 必须识别输入中缺失的关键信息
2. 对每个缺失项，必须基于合理假设给出补充建议
3. 补充内容必须标注 [补充项-理由]，与原文区分
4. 如果某项实在无法合理补充，说明原因

缺失信息检查清单：
- [ ] 业务影响范围（多少用户受益）
- [ ] 成本数据（服务器/人力投入）
- [ ] 时间维度（上线时间、见效周期）
- [ ] 竞争环境（对标竞品、市场时机）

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

## 关键指标映射参考（强制使用）
**技术指标 → 业务指标映射**：
- 性能提升（QPS/响应时间）→ 用户体验 → 留存率/转化率
- 稳定性提升（可用性SLA）→ 服务可靠性 → 用户信任度/品牌口碑
- 成本优化（服务器/带宽）→ 运营成本 → 毛利率/利润率
- 开发效率（CI/CD/自动化）→ 交付速度 → 市场响应速度

**参考换算比例**（基于行业基准，必须使用）：
- 页面加载时间每减少1秒 → 转化率提升7%
- 服务可用性从99%提升到99.9% → 用户流失减少50%
- 系统响应时间减少50% → 用户满意度提升15%
- 运营成本降低20% → 毛利率提升5-8个百分点

## 量化要求（禁止留空）
所有业务指标必须有具体数值，禁止留空！

必须量化的维度：
- 用户侧：留存率提升、转化率提升、活跃度提升
- 收入侧：月增收、年化收入、ROI
- 成本侧：服务器节省、人力节省、运维节省
- 体验侧：NPS提升、投诉下降、满意度提升

如果输入未指定，按行业默认值补充（标注 [默认值-需确认]）

## 补充关注点（必须补充）
**必须补充的业务价值点**：
- 用户价值（体验提升、功能可用性、服务稳定性）
- 商业价值（收入增长、成本节约、效率提升）
- 运营价值（数据支持、决策效率、风险降低）
- 竞争价值（技术壁垒、市场响应速度、差异化能力）
- 战略价值（支撑业务扩展、技术债偿还、团队能力提升）

## 技术原始描述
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

### 七、缺失信息补充说明
列出所有识别到的缺失信息及补充依据`, text)

	default:
		return text
	}
}
