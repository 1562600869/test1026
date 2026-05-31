package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func parseDate(dateStr string) (time.Time, error) {
	return time.Parse("2006-01-02", dateStr)
}

func formatDate(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.Format("2006-01-02")
}

func formatFee(fee int) string {
	yuan := fee / 100
	fen := fee % 100
	if fen == 0 {
		return fmt.Sprintf("%d元", yuan)
	}
	return fmt.Sprintf("%d.%02d元", yuan, fen)
}

func CmdAdd(args map[string]string) error {
	title, ok := args["title"]
	if !ok || title == "" {
		return fmt.Errorf("缺少 --title 参数")
	}

	media, ok := args["media"]
	if !ok || media == "" {
		return fmt.Errorf("缺少 --media 参数")
	}

	typeStr, ok := args["type"]
	if !ok || typeStr == "" {
		return fmt.Errorf("缺少 --type 参数")
	}
	if err := ValidateType(typeStr); err != nil {
		return err
	}

	wordsStr, ok := args["words"]
	if !ok || wordsStr == "" {
		return fmt.Errorf("缺少 --words 参数")
	}
	words, err := strconv.Atoi(wordsStr)
	if err != nil {
		return fmt.Errorf("--words 必须是整数：%s", wordsStr)
	}

	submittedStr, ok := args["submitted"]
	if !ok || submittedStr == "" {
		return fmt.Errorf("缺少 --submitted 参数")
	}
	submitted, err := parseDate(submittedStr)
	if err != nil {
		return fmt.Errorf("--submitted 日期格式错误，应为 YYYY-MM-DD：%s", submittedStr)
	}

	feeStr, ok := args["fee"]
	if !ok || feeStr == "" {
		return fmt.Errorf("缺少 --fee 参数")
	}
	fee, err := strconv.Atoi(feeStr)
	if err != nil {
		return fmt.Errorf("--fee 必须是整数（单位：分）：%s", feeStr)
	}
	if err := ValidateFee(fee); err != nil {
		return err
	}

	article := &Article{
		Title:       title,
		Media:       media,
		Type:        typeStr,
		Words:       words,
		SubmittedAt: submitted,
		Fee:         fee,
	}

	if err := AddArticle(article); err != nil {
		return err
	}

	fmt.Printf("✓ 投稿成功！ID: %d\n", article.ID)
	fmt.Printf("  标题: %s\n", article.Title)
	fmt.Printf("  媒体: %s\n", article.Media)
	fmt.Printf("  类型: %s\n", article.Type)
	fmt.Printf("  字数: %d\n", article.Words)
	fmt.Printf("  投稿日期: %s\n", formatDate(article.SubmittedAt))
	fmt.Printf("  稿酬: %s\n", formatFee(article.Fee))
	fmt.Printf("  当前状态: %s\n", article.Status)

	return nil
}

func CmdUpdate(idStr string, args map[string]string) error {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return fmt.Errorf("ID 必须是整数：%s", idStr)
	}

	status, ok := args["status"]
	if !ok || status == "" {
		return fmt.Errorf("缺少 --status 参数")
	}
	if err := ValidateStatus(status); err != nil {
		return err
	}

	article, err := GetArticleByID(id)
	if err != nil {
		return err
	}

	oldStatus := article.Status
	if err := ValidateStatusTransition(oldStatus, status); err != nil {
		return err
	}

	if err := UpdateArticleStatus(id, status); err != nil {
		return err
	}

	fmt.Printf("✓ 状态更新成功！\n")
	fmt.Printf("  ID: %d\n", article.ID)
	fmt.Printf("  标题: %s\n", article.Title)
	fmt.Printf("  原状态: %s\n", oldStatus)
	fmt.Printf("  新状态: %s\n", status)

	return nil
}

func CmdPayment(idStr string, args map[string]string) error {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return fmt.Errorf("ID 必须是整数：%s", idStr)
	}

	dateStr, ok := args["date"]
	if !ok || dateStr == "" {
		return fmt.Errorf("缺少 --date 参数")
	}
	paidAt, err := parseDate(dateStr)
	if err != nil {
		return fmt.Errorf("--date 日期格式错误，应为 YYYY-MM-DD：%s", dateStr)
	}

	if err := MarkPayment(id, paidAt); err != nil {
		return err
	}

	article, err := GetArticleByID(id)
	if err != nil {
		return err
	}

	fmt.Printf("✓ 稿酬已标记到账！\n")
	fmt.Printf("  ID: %d\n", article.ID)
	fmt.Printf("  标题: %s\n", article.Title)
	fmt.Printf("  稿酬: %s\n", formatFee(article.Fee))
	fmt.Printf("  到账日期: %s\n", formatDate(article.PaidAt))

	return nil
}

func CmdStats() error {
	articles, err := GetAllArticles()
	if err != nil {
		return err
	}

	total := len(articles)
	statusCounts := make(map[string]int)
	paidTotal := 0
	approvedCount := 0

	for _, a := range articles {
		statusCounts[a.Status]++
		if a.Paid {
			paidTotal += a.Fee
		}
		if a.Status == StatusApproved || a.Status == StatusPublished {
			approvedCount++
		}
	}

	var passRate float64
	if total > 0 {
		passRate = float64(approvedCount) / float64(total) * 100
	}

	fmt.Println("┌─────────────────────────────────────┐")
	fmt.Println("│           投稿统计报表              │")
	fmt.Println("├─────────────────────────────────────┤")
	fmt.Printf("│ 总投稿数: %27d │\n", total)
	fmt.Println("├─────────────────────────────────────┤")
	for _, status := range []string{StatusPending, StatusApproved, StatusRejected, StatusPublished, StatusSettled} {
		count := statusCounts[status]
		fmt.Printf("│ %s: %29d │\n", status, count)
	}
	fmt.Println("├─────────────────────────────────────┤")
	fmt.Printf("│ 通过+已发布: %23d │\n", approvedCount)
	fmt.Printf("│ 通过率: %26.1f%% │\n", passRate)
	fmt.Println("├─────────────────────────────────────┤")
	fmt.Printf("│ 已到账稿酬总额: %19s │\n", formatFee(paidTotal))
	fmt.Println("└─────────────────────────────────────┘")

	return nil
}

func CmdOverdue() error {
	articles, err := GetAllArticles()
	if err != nil {
		return err
	}

	now := time.Now()
	var overdue []Article

	for _, a := range articles {
		if a.Status == StatusPublished && !a.Paid {
			days := int(now.Sub(a.SubmittedAt).Hours() / 24)
			if days > 60 {
				overdue = append(overdue, a)
			}
		}
	}

	if len(overdue) == 0 {
		fmt.Println("✓ 没有逾期未结稿酬的稿件")
		return nil
	}

	fmt.Printf("⚠ 发现 %d 篇已发布超过60天但稿酬未到账的稿件：\n\n", len(overdue))

	for i, a := range overdue {
		days := int(now.Sub(a.SubmittedAt).Hours() / 24)
		fmt.Printf("%d. ID: %d\n", i+1, a.ID)
		fmt.Printf("   标题: %s\n", a.Title)
		fmt.Printf("   媒体: %s\n", a.Media)
		fmt.Printf("   投稿日期: %s (已过 %d 天)\n", formatDate(a.SubmittedAt), days)
		fmt.Printf("   稿酬: %s\n", formatFee(a.Fee))
		fmt.Println()
	}

	return nil
}

func displayWidth(s string) int {
	w := 0
	for _, r := range []rune(s) {
		if r > 127 {
			w += 2
		} else {
			w += 1
		}
	}
	return w
}

func pad(s string, width int) string {
	w := displayWidth(s)
	if w >= width {
		return s
	}
	return s + strings.Repeat(" ", width-w)
}

func truncate(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return string(runes[:maxRunes-1]) + "…"
}

func CmdList() error {
	articles, err := GetAllArticles()
	if err != nil {
		return err
	}

	if len(articles) == 0 {
		fmt.Println("暂无投稿记录")
		return nil
	}

	fmt.Println("┌────┬──────────────────────┬──────────┬──────┬──────────┬──────────┬────────────┐")
	fmt.Println("│ ID │ 标题                 │ 媒体     │ 类型 │   字数   │  状态    │ 稿酬       │")
	fmt.Println("├────┼──────────────────────┼──────────┼──────┼──────────┼──────────┼────────────┤")

	for _, a := range articles {
		title := pad(truncate(a.Title, 10), 20)
		media := pad(truncate(a.Media, 6), 8)
		typeStr := pad(a.Type, 4)
		status := pad(a.Status, 6)
		fee := pad(formatFee(a.Fee), 10)
		fmt.Printf("│ %2d │ %s │ %s │ %s │ %8d │ %s │ %s │\n",
			a.ID, title, media, typeStr, a.Words, status, fee)
	}

	fmt.Println("└────┴──────────────────────┴──────────┴──────┴──────────┴──────────┴────────────┘")
	fmt.Printf("\n共 %d 条记录\n", len(articles))

	return nil
}
