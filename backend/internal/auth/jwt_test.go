package auth

import "testing"

// TestGenerateAndParse 验证正常签发 Token 后能正确解析出原始的 AccountID 和 Username
func TestGenerateAndParse(t *testing.T) {
	// 单元测试不经过 main.go，用 t.Setenv 注入测试期专用的 JWT_SECRET
	t.Setenv("JWT_SECRET", "unit-test-secret-key")

	token, err := GenerateToken(42, "alice")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	claims, err := ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken failed: %v", err)
	}
	if claims.AccountID != 42 {
		t.Errorf("AccountID = %d, want 42", claims.AccountID)
	}
	if claims.Username != "alice" {
		t.Errorf("Username = %q, want %q", claims.Username, "alice")
	}

	// 顺带验证 RefreshToken 长度是否为 64 位十六进制字符串
	rt, err := GenerateRefreshToken(42)
	if err != nil {
		t.Fatalf("GenerateRefreshToken failed: %v", err)
	}
	if len(rt) != 64 {
		t.Errorf("RefreshToken length = %d, want 64", len(rt))
	}
}

// TestTamperedToken 验证一旦 Token 签名被篡改或格式非法，ParseToken 必须拒绝
func TestTamperedToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "unit-test-secret-key")

	token, err := GenerateToken(42, "alice")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	// 模拟攻击者篡改 Token 末尾签名字符（在合法 Base64 字符 'A' 与 'Q' 之间翻转）
	last := "A"
	if token[len(token)-1] == 'A' {
		last = "Q"
	}
	tampered := token[:len(token)-1] + last

	if _, err := ParseToken(tampered); err == nil {
		t.Fatal("expected error when parsing tampered token, got nil")
	}

	// 验证完全不符合 JWT 格式的乱码字符串也必须返回错误
	if _, err := ParseToken("not.a.valid.jwt"); err == nil {
		t.Fatal("expected error when parsing malformed token, got nil")
	}
}
