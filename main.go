package main

import (
	"fmt"
	"os"
	"strings"
)

func printUsage() {
	fmt.Println("撰稿管理工具 - 追踪稿件状态和稿酬到账")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  go run main.go <命令> [参数]")
	fmt.Println()
	fmt.Println("命令:")
	fmt.Println("  add       添加投稿")
	fmt.Println("  update    更新稿件状态")
	fmt.Println("  payment   标记稿酬到账")
	fmt.Println("  stats     查看统计报表")
	fmt.Println("  overdue   查看逾期未结稿酬的稿件")
	fmt.Println("  list      查看所有稿件列表")
	fmt.Println()
	fmt.Println("示例:")
	fmt.Println("  go run main.go add --title '深度解读AI监管新规' --media '36氪' --type 原创 --words 3000 --submitted 2024-03-20 --fee 60000")
	fmt.Println("  go run main.go update 1 --status 已发布")
	fmt.Println("  go run main.go payment 1 --date 2024-04-15")
	fmt.Println("  go run main.go stats")
	fmt.Println("  go run main.go overdue")
}

func parseArgs(args []string) (string, map[string]string) {
	result := make(map[string]string)
	var command string

	if len(args) > 0 {
		command = args[0]
		args = args[1:]
	}

	var currentKey string
	for _, arg := range args {
		if strings.HasPrefix(arg, "--") {
			currentKey = strings.TrimPrefix(arg, "--")
			result[currentKey] = ""
		} else if currentKey != "" {
			result[currentKey] = arg
			currentKey = ""
		}
	}

	return command, result
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		printUsage()
		os.Exit(0)
	}

	command, flags := parseArgs(args)

	var err error

	switch command {
	case "add":
		err = CmdAdd(flags)
	case "update":
		if len(args) < 2 {
			err = fmt.Errorf("用法: go run main.go update ID --status <状态>")
		} else {
			idStr := args[1]
			err = CmdUpdate(idStr, flags)
		}
	case "payment":
		if len(args) < 2 {
			err = fmt.Errorf("用法: go run main.go payment ID --date <日期>")
		} else {
			idStr := args[1]
			err = CmdPayment(idStr, flags)
		}
	case "stats":
		err = CmdStats()
	case "overdue":
		err = CmdOverdue()
	case "list":
		err = CmdList()
	case "--help", "-h", "help":
		printUsage()
	default:
		err = fmt.Errorf("未知命令: %s\n\n使用 --help 查看帮助", command)
	}

	if err != nil {
		fmt.Printf("✗ 错误: %s\n", err)
		os.Exit(1)
	}
}
