// 本文件验证浏览器来源白名单的解析与校验。
package config

import "testing"

// TestAllowedOrigins 验证逗号分隔解析、大小写归一与非法值拒绝。
func TestAllowedOrigins(t *testing.T) {
	t.Setenv("BINANCE_ALLOWED_ORIGINS", " https://Demo.Example:8443 ,, ")
	s, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(s.AllowedOrigins) != 1 || s.AllowedOrigins[0] != "https://demo.example:8443" {
		t.Fatalf("白名单解析结果: %v", s.AllowedOrigins)
	}

	t.Setenv("BINANCE_ALLOWED_ORIGINS", "https://demo.example/path")
	if _, err := Load(); err == nil {
		t.Fatal("带路径的来源应被拒绝")
	}
}

// TestEnabledMarkets 验证 BINANCE_MARKETS 的默认值、去重归一与非法市场拒绝。
func TestEnabledMarkets(t *testing.T) {
	s, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(s.ActiveMarkets()) != 2 || s.ActiveMarkets()[0] != "spot" || s.ActiveMarkets()[1] != "perp" {
		t.Fatalf("默认启用市场错误: %v", s.ActiveMarkets())
	}

	t.Setenv("BINANCE_MARKETS", " Spot , spot ")
	s, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(s.ActiveMarkets()) != 1 || s.ActiveMarkets()[0] != "spot" || !s.MarketEnabled("spot") || s.MarketEnabled("perp") {
		t.Fatalf("单市场过滤结果错误: %v", s.ActiveMarkets())
	}

	for _, invalid := range []string{"usdm", " , "} {
		t.Setenv("BINANCE_MARKETS", invalid)
		if _, err := Load(); err == nil {
			t.Fatalf("非法 BINANCE_MARKETS=%q 应被拒绝", invalid)
		}
	}
}
