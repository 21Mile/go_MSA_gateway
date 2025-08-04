#!/bin/bash


# @DESC bash实现命令，将当前目录下的所有go文件（递归搜索），在其中进行替换
# "github.com/e421083458/gin_scaffold/"
# 替换为"project/"



# 安全选项：防止误操作
set -euo pipefail
shopt -s globstar  # 启用递归匹配

# 查找所有go文件并进行替换（兼容 macOS 和 Linux）
if [[ "$OSTYPE" == "darwin"* ]]; then
    # macOS 系统
    find . -name '*.go' -print0 | xargs -0 sed -i '' 's|"github\.com/e421083458/gin_scaffold/|"project/|g'
else
    # Linux 系统
    find . -name '*.go' -print0 | xargs -0 sed -i 's|"github\.com/e421083458/gin_scaffold/|"project/|g'
fi

# 统计替换结果
total_files=$(find . -name '*.go' | wc -l)
changed_files=$(grep -rl 'github.com/e421083458/gin_scaffold/' --include='*.go' . | wc -l)

echo "✅ 替换完成！"
echo "▸ 处理文件总数: $total_files"
echo "▸ 修改文件数量: $changed_files"
echo "▸ 被替换内容: \"github.com/e421083458/gin_scaffold/\" → \"project/\""