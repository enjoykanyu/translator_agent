package handler

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/cloudwego/eino-ext/components/model/ollama"
	"github.com/eino-contrib/ollama/api"
	"github.com/gin-gonic/gin"

	"communication-translator/internal/agent"
)

// TranslatorHandler 翻译助手Handler
type TranslatorHandler struct {
	translatorAgent *agent.TranslatorAgent
}

// NewTranslatorHandler 创建翻译助手Handler
func NewTranslatorHandler() (*TranslatorHandler, error) {
	ctx := context.Background()

	// 初始化Ollama模型
	chatModel, err := ollama.NewChatModel(ctx, &ollama.ChatModelConfig{
		BaseURL: "http://localhost:11434",
		Model:   "qwen3:1.7b",
		Timeout: 2 * time.Minute,
		Options: &api.Options{
			NumPredict: 4096, // 设置最大输出token数为4096，确保完整输出
			Runner: api.Runner{
				NumCtx: 8192, // 上下文窗口大小
			},
		},
	})
	if err != nil {
		return nil, err
	}

	// 创建翻译Agent
	translatorAgent := agent.NewTranslatorAgent(chatModel)

	return &TranslatorHandler{
		translatorAgent: translatorAgent,
	}, nil
}

// TranslateRequest 翻译请求
type TranslateRequest struct {
	Text      string `json:"text" binding:"required"`
	Direction string `json:"direction" binding:"required"` // "product_to_dev" or "dev_to_product"
}

// TranslateResponse 翻译响应
type TranslateResponse struct {
	Code           int32  `json:"code"`
	Message        string `json:"message"`
	OriginalText   string `json:"original_text"`
	TranslatedText string `json:"translated_text"`
	Direction      string `json:"direction"`
}

// Translate 处理翻译请求（非流式）
func (h *TranslatorHandler) Translate(c *gin.Context) {
	var req TranslateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, TranslateResponse{
			Code:    400,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 验证方向参数
	var direction agent.TranslateDirection
	if req.Direction == "product_to_dev" {
		direction = agent.ProductToDev
	} else if req.Direction == "dev_to_product" {
		direction = agent.DevToProduct
	} else {
		c.JSON(http.StatusOK, TranslateResponse{
			Code:    400,
			Message: "无效的翻译方向，必须是 'product_to_dev' 或 'dev_to_product'",
		})
		return
	}

	// 执行翻译
	ctx := context.Background()
	result, err := h.translatorAgent.Translate(ctx, req.Text, direction)
	if err != nil {
		c.JSON(http.StatusOK, TranslateResponse{
			Code:    500,
			Message: "翻译失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, TranslateResponse{
		Code:           200,
		Message:        "翻译成功",
		OriginalText:   result.OriginalText,
		TranslatedText: result.TranslatedText,
		Direction:      result.Direction,
	})
}

// TranslateStream 处理流式翻译请求
func (h *TranslatorHandler) TranslateStream(c *gin.Context) {
	var req TranslateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, TranslateResponse{
			Code:    400,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 验证方向参数
	var direction agent.TranslateDirection
	if req.Direction == "product_to_dev" {
		direction = agent.ProductToDev
	} else if req.Direction == "dev_to_product" {
		direction = agent.DevToProduct
	} else {
		c.JSON(http.StatusOK, TranslateResponse{
			Code:    400,
			Message: "无效的翻译方向，必须是 'product_to_dev' 或 'dev_to_product'",
		})
		return
	}

	// 执行流式翻译
	ctx := context.Background()
	streamReader, err := h.translatorAgent.TranslateStream(ctx, req.Text, direction)
	if err != nil {
		c.JSON(http.StatusOK, TranslateResponse{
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

	// 流式输出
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
