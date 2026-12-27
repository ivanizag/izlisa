package main

import (
	_ "embed"
	"fmt"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
)

/*
english has the texts of Fyne. It translates its own to the language of the
computer, and the application is in English: they would be mixed. Some are in no
translation of it, and each use of those is an error on the terminal.
*/
//go:embed english.json
var english []byte

// translated are the languages Fyne has
var translated = []fyne.Locale{
	"en", "cs", "de", "el", "es", "fr", "ja", "pl", "pt", "pt-BR", "ru", "sv", "ta", "uk", "zh-Hans",
}

// speakEnglish has Fyne in English, whatever the language of the computer
func speakEnglish() {
	for _, language := range translated {
		if err := lang.AddTranslationsForLocale(english, language); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
		}
	}
}
