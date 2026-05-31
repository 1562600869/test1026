package main

import (
	"fmt"
	"time"
)

const (
	TypeOriginal = "原创"
	TypeContract = "约稿"
	TypeTranslate = "翻译"

	StatusPending   = "待审"
	StatusApproved  = "通过"
	StatusRejected  = "拒绝"
	StatusPublished = "已发布"
	StatusSettled   = "已结稿"
)

var ValidTypes = map[string]bool{
	TypeOriginal:  true,
	TypeContract:  true,
	TypeTranslate: true,
}

var ValidStatuses = map[string]bool{
	StatusPending:   true,
	StatusApproved:  true,
	StatusRejected:  true,
	StatusPublished: true,
	StatusSettled:   true,
}

var StatusOrder = map[string]int{
	StatusPending:   0,
	StatusApproved:  1,
	StatusRejected:  2,
	StatusPublished: 3,
	StatusSettled:   4,
}

var ValidTransitions = map[string][]string{
	StatusPending:   {StatusApproved, StatusRejected},
	StatusApproved:  {StatusPublished, StatusRejected},
	StatusRejected:  {},
	StatusPublished: {StatusSettled},
	StatusSettled:   {},
}

type Article struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Media       string    `json:"media"`
	Type        string    `json:"type"`
	Words       int       `json:"words"`
	SubmittedAt time.Time `json:"submitted_at"`
	Fee         int       `json:"fee"`
	Status      string    `json:"status"`
	Paid        bool      `json:"paid"`
	PaidAt      time.Time `json:"paid_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func ValidateType(t string) error {
	if !ValidTypes[t] {
		return fmt.Errorf("无效的投稿类型：%s，只能是：原创/约稿/翻译", t)
	}
	return nil
}

func ValidateStatus(s string) error {
	if !ValidStatuses[s] {
		return fmt.Errorf("无效的状态：%s，只能是：待审/通过/拒绝/已发布/已结稿", s)
	}
	return nil
}

func ValidateStatusTransition(current, next string) error {
	validNexts, ok := ValidTransitions[current]
	if !ok {
		return fmt.Errorf("当前状态无效：%s", current)
	}

	for _, validNext := range validNexts {
		if validNext == next {
			return nil
		}
	}

	if len(validNexts) == 0 {
		return fmt.Errorf("状态流转错误：%s 是终态，无法继续流转", current)
	}

	return fmt.Errorf("状态流转错误：不能从 %s 直接变为 %s，合法的下一个状态是：%v", current, next, validNexts)
}

func ValidateFee(fee int) error {
	if fee <= 0 {
		return fmt.Errorf("稿酬必须是正整数（单位：分），当前值：%d", fee)
	}
	return nil
}
