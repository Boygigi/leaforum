#!/bin/bash

# Feed 性能测试执行脚本
# 使用方法: ./run_feed_tests.sh [host]
# 例如: ./run_feed_tests.sh localhost:8080

# 设置默认主机
HOST=${1:-"localhost:8080"}
WRK_PATH=$(which wrk)

if [ -z "$WRK_PATH" ]; then
    echo "错误：未找到 wrk 工具。请先安装 wrk：https://github.com/wg/wrk"
    exit 1
fi

echo "====================================="
echo "   Leaforum Feed 性能测试"
echo "====================================="
echo "测试主机: $HOST"
echo "开始时间: $(date)"
echo "====================================="

# 创建测试结果目录
RESULT_DIR="feed_test_results_$(date +%Y%m%d_%H%M%S)"
mkdir -p "$RESULT_DIR"

# 基础 Feed 测试
echo "1. 执行基础 Feed 测试 (30 秒, 50 并发)..."
$WRK_PATH -t4 -c50 -d30s -s feed.lua "http://$HOST" > "$RESULT_DIR/1_basic_feed.txt"
echo "   结果已保存到 $RESULT_DIR/1_basic_feed.txt"
echo "   等待系统恢复 (10 秒)..."
sleep 10

# 多用户 Feed 测试
echo "2. 执行多用户 Feed 测试 (40 秒, 80 并发)..."
$WRK_PATH -t6 -c80 -d40s -s feed_multi_user.lua "http://$HOST" > "$RESULT_DIR/2_multi_user_feed.txt"
echo "   结果已保存到 $RESULT_DIR/2_multi_user_feed.txt"
echo "   等待系统恢复 (15 秒)..."
sleep 15

# Feed 重建测试
echo "3. 执行 Feed 重建测试 (20 秒, 20 并发)..."
$WRK_PATH -t2 -c20 -d20s -s feed_rebuild.lua "http://$HOST" > "$RESULT_DIR/3_feed_rebuild.txt"
echo "   结果已保存到 $RESULT_DIR/3_feed_rebuild.txt"
echo "   等待系统恢复 (10 秒)..."
sleep 10

# 耐久测试（短版本）
echo "4. 执行 Feed 耐久测试 (2 分钟, 40 并发)..."
$WRK_PATH -t4 -c40 -d120s -s feed.lua "http://$HOST" > "$RESULT_DIR/4_endurance_feed.txt"
echo "   结果已保存到 $RESULT_DIR/4_endurance_feed.txt"
echo "   等待系统恢复 (20 秒)..."
sleep 20

# 测试总结
echo "====================================="
echo "所有测试已完成"
echo "结果保存在目录: $RESULT_DIR"
echo "完成时间: $(date)"
echo "====================================="

# 创建简单的测试结果摘要
echo "生成测试摘要..."
echo "Leaforum Feed 性能测试摘要" > "$RESULT_DIR/summary.txt"
echo "测试时间: $(date)" >> "$RESULT_DIR/summary.txt"
echo "主机: $HOST" >> "$RESULT_DIR/summary.txt"
echo "" >> "$RESULT_DIR/summary.txt"

# 提取并汇总关键指标
for test_file in "$RESULT_DIR"/*.txt; do
    if [[ "$test_file" != *"summary.txt" ]]; then
        test_name=$(basename "$test_file" .txt | sed 's/^[0-9]*_//')
        echo "======= $test_name =======" >> "$RESULT_DIR/summary.txt"
        grep "Requests/sec\|Latency\|Transfer/sec" "$test_file" >> "$RESULT_DIR/summary.txt"
        echo "" >> "$RESULT_DIR/summary.txt"
    fi
done

echo "测试摘要已保存到 $RESULT_DIR/summary.txt"
echo "建议查看摘要文件获取性能指标概述"

exit 0 