#!/bin/bash

# 测试用例脚本

BASE_URL="http://localhost:8080"

echo "🧪 开始测试职能沟通翻译助手"
echo "========================================"
echo ""

# 测试用例 1：产品→开发
echo "📝 测试用例 1：产品视角输入"
echo "输入：我们需要一个智能推荐功能，提升用户停留时长"
echo ""

response1=$(curl -s -X POST "$BASE_URL/api/translate" \
  -H "Content-Type: application/json" \
  -d '{
    "text": "我们需要一个智能推荐功能，提升用户停留时长",
    "direction": "product_to_dev"
  }')

echo "翻译结果（产品→开发）："
echo "$response1" | python3 -m json.tool 2>/dev/null || echo "$response1"
echo ""
echo "========================================"
echo ""

# 测试用例 2：开发→产品
echo "📝 测试用例 2：开发视角输入"
echo "输入：我们优化了数据库查询，QPS 提升了 30%"
echo ""

response2=$(curl -s -X POST "$BASE_URL/api/translate" \
  -H "Content-Type: application/json" \
  -d '{
    "text": "我们优化了数据库查询，QPS 提升了 30%",
    "direction": "dev_to_product"
  }')

echo "翻译结果（开发→产品）："
echo "$response2" | python3 -m json.tool 2>/dev/null || echo "$response2"
echo ""
echo "========================================"
echo ""

echo "✅ 测试完成！"
