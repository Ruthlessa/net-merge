package i18n

import (
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestDefaultsToEnglish(t *testing.T) {
	Set(LangEN)
	if got := S().StateMerging; got != "Merging" {
		t.Fatalf("default = %q, want English", got)
	}
}

func TestSetSwitchesLanguage(t *testing.T) {
	Set(LangZH)
	defer Set(LangEN)
	if Current() != LangZH {
		t.Fatalf("Current = %q, want zh", Current())
	}
	if got := S().StateMerging; got != "融合中" {
		t.Fatalf("zh merging = %q", got)
	}
	Set(LangEN)
	if got := S().StateMerging; got != "Merging" {
		t.Fatalf("back to en = %q", got)
	}
}

func TestParseAcceptsVariants(t *testing.T) {
	for _, c := range []struct {
		in   string
		want Lang
	}{
		{"en", LangEN}, {"en-US", LangEN}, {"English", LangEN},
		{"zh", LangZH}, {"zh-CN", LangZH}, {"中文", LangZH}, {"简体中文", LangZH}, {"simplified", LangZH},
		{"zht", LangZHT}, {"zh-tw", LangZHT}, {"zh-HK", LangZHT}, {"繁體中文", LangZHT}, {"traditional", LangZHT},
		{"ja", LangJA}, {"ja-JP", LangJA}, {"japanese", LangJA}, {"日本語", LangJA},
		{"fr", LangFR}, {"fr-FR", LangFR}, {"french", LangFR}, {"français", LangFR},
		{"de", LangDE}, {"de-DE", LangDE}, {"german", LangDE}, {"deutsch", LangDE},
		{"es", LangES}, {"es-ES", LangES}, {"spanish", LangES}, {"español", LangES},
		{"", ""}, {"klingon", ""},
	} {
		if got := Parse(c.in); got != c.want {
			t.Errorf("Parse(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestLangNameReturnsSelfLabel(t *testing.T) {
	for _, c := range []struct {
		lang Lang
		want string
	}{
		{LangEN, "English"},
		{LangZH, "中文"},
		{LangZHT, "繁體中文"},
		{LangJA, "日本語"},
		{LangFR, "Français"},
		{LangDE, "Deutsch"},
		{LangES, "Español"},
		{"unknown", "unknown"},
	} {
		if got := LangName(c.lang); got != c.want {
			t.Errorf("LangName(%q) = %q, want %q", c.lang, got, c.want)
		}
	}
}

func TestAllContainsAllSeven(t *testing.T) {
	got := All()
	if len(got) != 7 {
		t.Fatalf("All() len = %d, want 7", len(got))
	}
	want := []Lang{LangEN, LangZH, LangZHT, LangJA, LangFR, LangDE, LangES}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("All()[%d] = %q, want %q", i, got[i], w)
		}
	}
}

// TestFallbackFillsBlankFields verifies that every non-English Dict has no blank string field —
// if a translation is missing, init() must have filled it from English. A half-finished Dict must
// never render a blank menu row.
func TestFallbackFillsBlankFields(t *testing.T) {
	enVal := reflect.ValueOf(en)
	enType := reflect.TypeOf(en)
	enFieldCount := 0
	for i := 0; i < enType.NumField(); i++ {
		if enType.Field(i).Type.Kind() == reflect.String {
			enFieldCount++
		}
	}
	if enFieldCount == 0 {
		t.Fatalf("en has zero string fields — something is very wrong")
	}

	for _, lang := range All() {
		if lang == LangEN {
			continue // English is the source of truth, not checked here
		}
		d := dicts[lang]
		dVal := reflect.ValueOf(d).Elem()
		dType := dVal.Type()

		if dType.NumField() != enType.NumField() {
			t.Errorf("%s: field count = %d, en has %d (a field was added/removed)",
				lang, dType.NumField(), enType.NumField())
			continue
		}

		for i := 0; i < dType.NumField(); i++ {
			f := dType.Field(i)
			if f.Type.Kind() != reflect.String {
				continue
			}
			name := f.Name
			cur := dVal.Field(i).String()
			enValStr := enVal.Field(i).String()

			if cur == "" {
				t.Errorf("%s.%s is empty — fallback() must have filled it from English %q",
					lang, name, enValStr)
			}

			// Every non-English Dict must have the same number of string fields as English —
			// i.e. the same verb order, the same slot count. Adding a field to Dict but
			// forgetting to populate every language is exactly what this catches.
		}
	}
}

// TestENAllFieldsFilled ensures English itself (the fallback source) has no blank string fields.
func TestENAllFieldsFilled(t *testing.T) {
	enVal := reflect.ValueOf(en)
	enType := enVal.Type()
	for i := 0; i < enType.NumField(); i++ {
		f := enType.Field(i)
		if f.Type.Kind() != reflect.String {
			continue
		}
		if enVal.Field(i).String() == "" {
			t.Errorf("en.%s is blank — English is the fallback source and must not have empty fields", f.Name)
		}
	}
}

// TestDetectMapsLocales verifies that OS locale auto-detection maps the way we expect.
func TestDetectMapsLocales(t *testing.T) {
	for _, c := range []struct {
		value string
		want  Lang
	}{
		{"LANG", "ja-JP.UTF-8", LangJA},
		{"LANG", "fr_FR.utf8", LangFR},
		{"LANG", "de_DE", LangDE},
		{"LANG", "es_ES.UTF-8", LangES},
		{"LANG", "zh_TW.UTF-8", LangZHT},
		{"LANG", "zh_HK", LangZHT},
		{"LANG", "zh_CN.UTF-8", LangZH},
		{"LANG", "en_US.UTF-8", LangEN},
	} {
		t.Run(c.value, func(t *testing.T) {
			t.Setenv(c.key, c.value)
			if got := Detect(); got != c.want {
				t.Errorf("Detect() with %s=%q = %q, want %q", c.key, c.value, got, c.want)
			}
		})
	}
}

func TestStateTranslatesKnownWords(t *testing.T) {
	Set(LangZH)
	defer Set(LangEN)
	for _, c := range []struct{ in, want string }{
		{"up", "正常"}, {"no internet", "无网络"}, {"checking", "检测中"}, {"-", "-"},
		{"mystery", "mystery"}, // unknown words pass through unchanged
	} {
		if got := State(c.in); got != c.want {
			t.Errorf("State(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// sortedLang returns Langs from a map sorted alphabetically — used by tests that iterate dicts.
func sortedLang[V any](m map[Lang]V) []Lang {
	out := make([]Lang, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func TestInitUsesSavedWhenKnown(t *testing.T) {
	defer Set(LangEN)
	Init("zh-CN")
	if Current() != LangZH {
		t.Fatalf("Init(zh-CN) = %q, want zh", Current())
	}
	Init("ja-JP")
	if Current() != LangJA {
		t.Fatalf("Init(ja-JP) = %q, want ja", Current())
	}
	Init("fr")
	if Current() != LangFR {
		t.Fatalf("Init(fr) = %q, want fr", Current())
	}
	Init("")
	if Current() != LangEN {
		// This depends on os env; just make sure it didn't panic.
		t.Logf("Init('') = %q (depends on OS locale)", Current())
	}
	_ = os.Setenv
}
