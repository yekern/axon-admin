package pay

import "testing"

func TestPayHelpers(t *testing.T) {
	if !validHTTPURL("https://example.com/pay/notify") || validHTTPURL("example.com/notify") || validHTTPURL("ftp://example.com") {
		t.Fatal("validHTTPURL mismatch")
	}
	if driverNames["wechat"] != "微信支付" || driverNames["alipay"] != "支付宝" || driverNames["mock"] != "Mock(开发测试)" {
		t.Fatalf("driverNames=%v", driverNames)
	}
	if _, aerr := parseID(""); aerr == nil {
		t.Fatal("empty id should fail")
	}
	if _, aerr := parseID("abc"); aerr == nil {
		t.Fatal("non-numeric id should fail")
	}
	id, aerr := parseID("123")
	if aerr != nil || id != 123 {
		t.Fatalf("parseID(123)=%d err=%+v", id, aerr)
	}
}
