package main

import (
	"strings"
	"testing"
)

func TestMaskMiddlePhone(t *testing.T) {
	got := maskMiddle("13812345678", 3, 4)
	want := "138****5678"
	if got != want {
		t.Fatalf("期望 %s 实际 %s", want, got)
	}
}

func TestMaskTextReplacesSensitive(t *testing.T) {
	in := "联系 13812345678 或 a@b.com 身份证 110101199003071234"
	out := maskText(in)
	if out == in {
		t.Fatal("脱敏后文本不应和原文相同")
	}
	if strings.Contains(out, "13812345678") {
		t.Fatal("手机号未被打码")
	}
	if strings.Contains(out, "110101199003071234") {
		t.Fatal("身份证未被打码")
	}
}
