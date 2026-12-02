package i18n

import "testing"

func TestLanguageSwitch(t *testing.T) {
	Init("en")
	if Current() != EN {
		t.Fatalf("expected EN, got %v", Current())
	}
	if got := T("tab_resume"); got != "1 Resume" {
		t.Fatalf("unexpected EN string: %s", got)
	}

	Init("zh")
	if Current() != ZH {
		t.Fatalf("expected ZH, got %v", Current())
	}
	if got := T("tab_resume"); got != "1 继续观看" {
		t.Fatalf("unexpected ZH string: %s", got)
	}
}
