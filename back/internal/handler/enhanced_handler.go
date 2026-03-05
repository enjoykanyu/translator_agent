package handler

import (
	"context"
	"io"
	"net/http"
	"time"

	"communication-translator/internal/agent"

	"github.com/gin-gonic/gin"
)

// EnhancedHandler 增强版翻译处理器
type EnhancedHandler struct {
	translatorAgent *agent.EnhancedTranslatorAgent
}

// NewEnhancedHandler 创建增强版翻译处理器
func NewEnhancedHandler(translatorAgent *agent.EnhancedTranslatorAgent) *EnhancedHandler {
	return &EnhancedHandler{
		translatorAgent: translatorAgent,
	}
}

// AutoTranslateRequest 自动翻译请求
type AutoTranslateRequest struct {
	Text string `json:"text" binding:"required"`
}

// AutoTranslateResponse 自动翻译响应
type AutoTranslateResponse struct {
	Code       int                    `json:"code"`
	Message    string                 `json:"message"`
	Scene      string                 `json:"scene"`
	Confidence float64                `json:"confidence"`
	Direction  string                 `json:"direction"`
	Result     *agent.TranslateResult `json:"result,omitempty"`
}

// AutoTranslate 自动识别场景并翻译
func (h *EnhancedHandler) AutoTranslate(c *gin.Context) {
	var req AutoTranslateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, AutoTranslateResponse{
			Code:    400,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	ctx := context.Background()

	// 执行带意图识别的翻译
	result, intentResult, err := h.translatorAgent.TranslateWithIntent(ctx, req.Text)
	if err != nil {
		c.JSON(http.StatusOK, AutoTranslateResponse{
			Code:    500,
			Message: "翻译失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, AutoTranslateResponse{
		Code:       200,
		Message:    "翻译成功",
		Scene:      string(intentResult.Scene),
		Confidence: intentResult.Confidence,
		Direction:  result.Direction,
		Result:     result,
	})
}

// AutoTranslateStream 自动识别场景并流式翻译
func (h *EnhancedHandler) AutoTranslateStream(c *gin.Context) {
	var req AutoTranslateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, AutoTranslateResponse{
			Code:    400,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	ctx := context.Background()

	// 执行带意图识别的流式翻译
	streamReader, intentResult, direction, err := h.translatorAgent.TranslateStreamWithIntent(ctx, req.Text)
	if err != nil {
		c.JSON(http.StatusOK, AutoTranslateResponse{
			Code:    500,
			Message: "翻译失败: " + err.Error(),
		})
		return
	}
	defer streamReader.Close()

	// 设置流式响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	// 首先发送意图识别结果
	c.SSEvent("message", map[string]interface{}{
		"intent": map[string]interface{}{
			"scene":        intentResult.Scene,
			"confidence":   intentResult.Confidence,
			"key_points":   intentResult.KeyPoints,
			"missing_info": intentResult.MissingInfo,
			"direction":    direction,
		},
	})
	c.Writer.Flush()

	// 流式输出翻译结果
	for {
		chunk, err := streamReader.Recv()
		if err == io.EOF {
			c.SSEvent("done", map[string]interface{}{
				"status": "completed",
			})
			break
		}
		if err != nil {
			c.SSEvent("error", map[string]interface{}{
				"message": err.Error(),
			})
			break
		}

		if len(chunk.Content) > 0 {
			c.SSEvent("message", map[string]interface{}{
				"content": chunk.Content,
			})
		}
	}
}

// DetectIntentRequest 意图识别请求
type DetectIntentRequest struct {
	Text string `json:"text" binding:"required"`
}

// DetectIntentResponse 意图识别响应
type DetectIntentResponse struct {
	Code               int      `json:"code"`
	Message            string   `json:"message"`
	Scene              string   `json:"scene"`
	Confidence         float64  `json:"confidence"`
	KeyPoints          []string `json:"key_points"`
	MissingInfo        []string `json:"missing_info"`
	SuggestedDirection string   `json:"suggested_direction"`
}

// DetectIntent 仅进行意图识别
func (h *EnhancedHandler) DetectIntent(c *gin.Context) {
	var req DetectIntentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, DetectIntentResponse{
			Code:    400,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	ctx := context.Background()

	// 创建意图识别Agent
	intentAgent := agent.NewIntentAgent(h.translatorAgent.GetLLM())

	// 执行意图识别
	result, err := intentAgent.RecognizeScene(ctx, req.Text)
	if err != nil {
		c.JSON(http.StatusOK, DetectIntentResponse{
			Code:    500,
			Message: "意图识别失败: " + err.Error(),
		})
		return
	}

	// 确定建议方向
	var suggestedDir string
	switch result.Scene {
	case agent.SceneRequirement:
		suggestedDir = "product_to_dev"
	case agent.SceneTechnical:
		suggestedDir = "dev_to_product"
	default:
		suggestedDir = "unknown"
	}

	c.JSON(http.StatusOK, DetectIntentResponse{
		Code:               200,
		Message:            "识别成功",
		Scene:              string(result.Scene),
		Confidence:         result.Confidence,
		KeyPoints:          result.KeyPoints,
		MissingInfo:        result.MissingInfo,
		SuggestedDirection: suggestedDir,
	})
}

// HealthCheck 健康检查
func (h *EnhancedHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"time":   time.Now().Format(time.RFC3339),
	})
}
