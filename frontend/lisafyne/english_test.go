package main

import (
	"bytes"
	"encoding/json"
	"log"
	"os"
	"testing"

	"fyne.io/fyne/v2/lang"
)

func TestEnglish(t *testing.T) {
	var texts map[string]any
	if err := json.Unmarshal(english, &texts); err != nil {
		t.Fatal(err)
	}
	var complaints bytes.Buffer
	log.SetOutput(&complaints)
	defer log.SetOutput(os.Stderr)
	t.Setenv("LANGUAGE", "")
	t.Setenv("LC_ALL", "")

	for _, language := range []string{"es_ES", "es_MX", "fr_FR", "pt_BR", "pt_PT", "ru_RU", "zh_CN", "ja_JP", "en_US", "ca_ES"} {
		t.Setenv("LANG", language+".UTF-8")
		t.Setenv("LC_MESSAGES", language+".UTF-8")
		speakEnglish()
		for key, text := range texts {
			want, ok := text.(string)
			if !ok {
				want = text.(map[string]any)["other"].(string)
			}
			if got := lang.X(key, "missing"); got != want {
				t.Errorf("%v: %q is %q", language, want, got)
			}
		}
	}
	if complaints.Len() > 0 {
		t.Errorf("Fyne complains: %v", complaints.String())
	}
}
