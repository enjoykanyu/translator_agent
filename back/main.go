package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/cloudwego/eino-ext/components/model/ollama"
	"github.com/eino-contrib/ollama/api"
	"github.com/gin-gonic/gin"

	"communication-translator/internal/agent"
	"communication-translator/internal/handler"
)

func main() {
	ctx := context.Background()

	// 创建翻译助手Handler
	translatorHandler, err := handler.NewTranslatorHandler()
	if err != nil {
		fmt.Printf("❌ 初始化翻译助手失败: %v\n", err)
		os.Exit(1)
	}

	// 创建增强版翻译助手Handler
	ollamaURL := os.Getenv("OLLAMA_URL")
	if ollamaURL == "" {
		ollamaURL = "http://localhost:11434"
	}
	modelName := os.Getenv("MODEL_NAME")
	if modelName == "" {
		modelName = "qwen3:1.7b"
	}
	llm, err := ollama.NewChatModel(ctx, &ollama.ChatModelConfig{
		BaseURL: ollamaURL,
		Model:   modelName,
		Timeout: 2 * time.Minute,
		Options: &api.Options{
			NumPredict: 4096, // 设置最大输出token数为4096，确保完整输出
			Runner: api.Runner{
				NumCtx: 8192, // 上下文窗口大小
			},
		},
	})
	if err != nil {
		fmt.Printf("❌ 初始化翻译助手失败: %v\n", err)
		os.Exit(1)
	}
	enhancedTranslatorAgent := agent.NewEnhancedTranslatorAgent(llm)
	enhancedHandler := handler.NewEnhancedHandler(enhancedTranslatorAgent)

	// 创建Gin路由
	r := gin.Default()

	// CORS中间件
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// 注册API路由
	r.POST("/api/translate", translatorHandler.Translate)
	r.POST("/api/translate/stream", translatorHandler.TranslateStream)

	// 注册智能识别意图API路由
	r.POST("/api/enhanced/translate", enhancedHandler.AutoTranslate)
	r.POST("/api/enhanced/translate/stream", enhancedHandler.AutoTranslateStream)
	r.POST("/api/enhanced/detect-intent", enhancedHandler.DetectIntent)

	// 静态文件服务
	r.Static("/web", "../web")

	// 根路径重定向
	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/web/index.html")
	})

	// 启动服务器
	port := os.Getenv("PORT")
	if port == "" {
		port = "8089"
	}

	fmt.Printf("🚀 翻译助手服务启动成功！\n")
	fmt.Printf("📍 访问地址: http://localhost:%s\n", port)
	fmt.Printf("📖 流式API: POST http://localhost:%s/api/translate/stream\n", port)

	if err := r.Run(":" + port); err != nil {
		fmt.Printf("❌ 服务器启动失败: %v\n", err)
		os.Exit(1)
	}
}
