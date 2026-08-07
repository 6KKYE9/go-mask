// go-mask 对常见敏感信息做打码处理：手机号、邮箱、身份证、银行卡号。
// 默认保留首尾若干位，中段用 * 替换，适合日志脱敏、演示数据生成。
package main

import (
	"flag"
	"fmt"
	"os"
	"regexp"
)

var (
	rePhone = regexp.MustCompile(`1[3-9]\d{9}`)
	reEmail = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.-]+`)
	reID    = regexp.MustCompile(`\d{17}[\dXx]`)
	reBank  = regexp.MustCompile(`\d{16,19}`)
)

// maskMiddle 保留首 keepHead 和尾 keepTail 位，中间用星号替换。
func maskMiddle(s string, keepHead, keepTail int) string {
	r := []rune(s)
	n := len(r)
	if n <= keepHead+keepTail {
		return string(r)
	}
	out := make([]rune, 0, n)
	out = append(out, r[:keepHead]...)
	for i := keepHead; i < n-keepTail; i++ {
		out = append(out, '*')
	}
	out = append(out, r[n-keepTail:]...)
	return string(out)
}

// maskText 对一段文本里所有敏感模式做打码。
func maskText(text string) string {
	text = reBank.ReplaceAllStringFunc(text, func(m string) string { return maskMiddle(m, 6, 4) })
	text = reID.ReplaceAllStringFunc(text, func(m string) string { return maskMiddle(m, 6, 2) })
	text = rePhone.ReplaceAllStringFunc(text, func(m string) string { return maskMiddle(m, 3, 4) })
	text = reEmail.ReplaceAllStringFunc(text, func(m string) string {
		at := -1
		for i, c := range m {
			if c == '@' {
				at = i
				break
			}
		}
		if at <= 1 {
			return m
		}
		return string([]rune(m)[:1]) + "***" + m[at:]
	})
	return text
}

func main() {
	flag.Parse()
	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "用法: go-mask <待脱敏文本>")
		os.Exit(1)
	}
	fmt.Println(maskText(args[0]))
}
