package i18n

import "testing"

func TestParseAcceptLanguage(t *testing.T) {
	cases := map[string]Locale{
		"":                        En,
		"en-US,en;q=0.9":          En,
		"zh-CN,zh;q=0.9,en;q=0.8": Zh,
		"zh-TW":                   Zh,
		"fr-FR,fr;q=0.9":          Fr,
		"ru-RU":                   Ru,
		"es-ES,es;q=0.9":          Es,
		"ar-SA":                   Ar,
		"ja-JP,ja;q=0.9":          Ja,
		"ko-KR,ko;q=0.9":          Ko,
		"de-DE,fr;q=0.7,en;q=0.5": Fr,
		"de-DE":                   En,
		"en;q=0.2,ja;q=0.9":       Ja,
		"*":                       En,
	}
	for header, want := range cases {
		if got := Parse(header); got != want {
			t.Errorf("Parse(%q) = %q, want %q", header, got, want)
		}
	}
}

func TestTranslateFallback(t *testing.T) {
	if got := T(Ja, "api.notFound"); got == "" || got == "api.notFound" {
		t.Errorf("missing Japanese translation for api.notFound: %q", got)
	}
	if got := T(Ko, "api.notFound"); got == "" || got == "api.notFound" {
		t.Errorf("missing Korean translation for api.notFound: %q", got)
	}
	if got := T(Fr, "no.such.key"); got != "no.such.key" {
		t.Errorf("fallback should return key, got %q", got)
	}
}

func TestTranslateArgs(t *testing.T) {
	err := E("validation.empty", Key("field.accountName"))
	got := Translate(Zh, err)
	if got != "账户名不能为空" {
		t.Errorf("Chinese Translated error = %q", got)
	}
	gotEn := Translate(En, err)
	if gotEn != "Account name cannot be empty" {
		t.Errorf("English Translated error = %q", gotEn)
	}
	nested := E("routing.ruleInvalidCondition", E("routing.ruleLabel", 2), "r", E("expr.empty"))
	got = Translate(Zh, nested)
	if got != "第 2 条规则（r）条件无效: 条件表达式不能为空" {
		t.Errorf("nested translation = %q", got)
	}
}
