package email

import "testing"

func TestRenderAndExtractParams(t *testing.T) {
	subject := "你好 {{ name }}"
	content := `<p>验证码: {{ code }} <a href="{{link}}">链接</a> {{ name }}</p>`
	params := extractParams(subject, content)
	if len(params) != 3 || params[0] != "name" || params[1] != "code" || params[2] != "link" {
		t.Fatalf("extractParams=%v", params)
	}
	subj, html := render(subject, content, map[string]string{"name": "张三", "code": "123456", "link": "https://example.com"})
	if subj != "你好 张三" {
		t.Fatalf("subject=%q", subj)
	}
	if html != `<p>验证码: 123456 <a href="https://example.com">链接</a> 张三</p>` {
		t.Fatalf("html=%q", html)
	}
	if hasVisibleContent("<p>&nbsp;</p>") {
		t.Fatal("empty html with nbsp should not be visible")
	}
	if !hasVisibleContent(`<img src="x.png">`) {
		t.Fatal("img-only html should be visible")
	}
}
