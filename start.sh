#!/bin/bash

echo "🚀 启动职能沟通翻译助手..."
echo ""

# 检查 Ollama 是否运行
if ! pgrep -x "ollama" > /dev/null; then
    echo "⚠️  Ollama 服务未运行，正在启动..."
    ollama serve &
    sleep 2
fi

# 检查模型是否存在
echo "📦 检查 qwen3:0.6b 模型..."
if ! ollama list | grep -q "qwen3:0.6b"; then
    echo "⬇️  正在下载 qwen3:0.6b 模型..."
    ollama pull qwen3:0.6b
fi

# 进入后端目录并运行
cd back

echo "📥 安装 Go 依赖..."
go mod download

echo "🔧 编译项目..."
go build -o translator main.go

echo "✅ 启动服务..."
echo "🌐 访问地址：http://localhost:8080"
echo "按 Ctrl+C 停止服务"
echo ""

./translator
