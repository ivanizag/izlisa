package activities

import (
	"path/filepath"
	"testing"

	"github.com/ivanizag/izlisa/operator"
)

/*
internationalScreenshots is the Lisa with a German keyboard, a Spanish, a
French and a Swedish one: the boot ROM's menu in the keyboard's languages,
and a letter in LisaWrite with the letters of each language, some typed with
an accent key and then the letter
*/
func internationalScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "international"))

	// German
	o := startWithKeyboard(t, album, toolsProfile(t), "de", "de-")
	must(t, o.TypeString("Grüße aus Köln\n\n"+
		"Liebe Anna,\n\n"+
		"ich schreibe diesen Brief auf einer Lisa mit deutscher Tastatur. "+
		"Ä, ö, ü und ß haben ihre eigenen Tasten, und das é von Café "+
		"kommt aus zwei: erst ´, dann e.\n\n"+
		"Viele Grüße,\n"))
	o.Run(300)
	must(t, album.Screenshot(o.Lisa(), "de-letter"))
	switchOff(t, o)

	// Spanish
	o = startWithKeyboard(t, album, toolsProfile(t), "es", "es-")
	must(t, o.TypeString("¡Hola desde Madrid!\n\n"+
		"Querida Lucía:\n\n"+
		"¿Qué tal? Te escribo esta carta en un Lisa con teclado español. "+
		"La ñ tiene su propia tecla, y las vocales con tilde salen de "+
		"dos: primero ´ y luego la vocal, como en canción o pingüino.\n\n"+
		"Un abrazo,\n"))
	o.Run(300)
	must(t, album.Screenshot(o.Lisa(), "es-letter"))
	switchOff(t, o)

	// French
	o = startWithKeyboard(t, album, toolsProfile(t), "fr", "fr-")
	must(t, o.TypeString("Bonjour de Paris\n\n"+
		"Chère Sophie,\n\n"+
		"J'écris cette lettre sur un Lisa avec un clavier français. "+
		"Les lettres é, è, ç, à et ù ont leurs propres touches ; pour ê "+
		"ou ë, on tape d'abord ^ ou ¨, puis la lettre : fenêtre, Noël.\n\n"+
		"À bientôt,\n"))
	o.Run(300)
	must(t, album.Screenshot(o.Lisa(), "fr-letter"))
	switchOff(t, o)

	// Swedish
	o = startWithKeyboard(t, album, toolsProfile(t), "se", "se-")
	must(t, o.TypeString("Hälsningar från Göteborg\n\n"+
		"Kära Åsa,\n\n"+
		"Jag skriver det här brevet på en Lisa med svenskt tangentbord. "+
		"Å, ä och ö har egna tangenter, och é har också en egen: idé, "+
		"café.\n\n"+
		"Med vänliga hälsningar,\n"))
	o.Run(300)
	must(t, album.Screenshot(o.Lisa(), "se-letter"))
	switchOff(t, o)
}

// startWithKeyboard starts the Office System with a keyboard, through the
// boot ROM's menu, which a key pressed while the Lisa tests itself brings,
// and opens a sheet of LisaWrite paper
func startWithKeyboard(t *testing.T, album *Album, profile, keyboard,
	prefix string) *operator.Operator {
	t.Helper()
	config := testConfig(t)
	config.Keyboard = keyboard
	config.Profile = profile
	l := buildTestLisa(t, config)
	o := operator.New(l)

	o.Run(200)
	must(t, o.PressKeys("Space"))
	o.Run(100)
	must(t, album.Screenshot(l, prefix+"testing"))
	o.Run(1500)
	must(t, album.Screenshot(l, prefix+"startup-from"))
	must(t, o.PressKeys("Apple", "3"))
	if !o.WaitUntil(120, func() bool { return showsDesktop(l) }) {
		t.Fatal("the desktop of the Office System did not come")
	}
	o.Run(120)

	must(t, o.DoubleClickAt(diskIcon.x, diskIcon.y))
	o.Run(1500)
	must(t, o.DoubleClickAt(70, 60))
	o.Run(3000)
	must(t, o.DoubleClickAt(34, 52))
	o.Run(6000)
	return o
}
