package main

import (
	"errors"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestKeysOfBoxes(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel(""))
	press := func(name fyne.KeyName) {
		e := &fyne.KeyEvent{Name: name}
		if focused := w.Canvas().Focused(); focused != nil {
			focused.TypedKey(e)
		} else {
			w.Canvas().OnTypedKey()(e)
		}
	}
	d := &desk{}
	done := 0

	d.confirmOn(w, "", "", "Delete", func() { done++ })
	press(fyne.KeyReturn)
	if boxOver(w.Canvas()) == nil || done != 0 {
		t.Error("Return does what loses something")
	}
	press(fyne.KeyEscape)
	if boxOver(w.Canvas()) != nil || done != 0 {
		t.Error("Escape does not cancel")
	}

	b := newBox("", widget.NewLabel(""), w)
	b.answers(newButton("Cancel", b.Hide), primary("Yes", func() { b.Hide(); done++ }))
	b.Show()
	unlessAsking(func() fyne.Window { return w }, func() { t.Error("there are two") })()
	press(fyne.KeyReturn)
	if boxOver(w.Canvas()) != nil || done != 1 {
		t.Error("Return does not do the one that stands out")
	}

	given := ""
	d.askForText("", "Name", "old", w, func(text string) { given = text })
	w.Canvas().Focused().(*line).SetText(" ")
	press(fyne.KeyReturn)
	if boxOver(w.Canvas()) == nil || given != "" {
		t.Error("it takes nothing for a name")
	}
	w.Canvas().Focused().(*line).SetText("new")
	press(fyne.KeyReturn)
	if boxOver(w.Canvas()) != nil || given != "new" {
		t.Errorf("it was given %q", given)
	}

	// The one behind has the keys once the one in front goes
	tell("", "", w)
	tell("", "", w)
	press(fyne.KeyEscape)
	if len(boxes) != 1 || boxOver(w.Canvas()) == nil {
		t.Errorf("there are %v left", len(boxes))
	}
	closeBoxes(w)
	if len(boxes) != 0 {
		t.Error("they are still there")
	}
}

func TestSentence(t *testing.T) {
	for text, want := range map[string]string{
		"it is damaged": "It is damaged", "ñu": "Ñu", "": "",
		"https://a.b/c failed": "https://a.b/c failed", "disk.zip: no": "disk.zip: no", "“disk”: no": "“disk”: no",
	} {
		if got := sentence(errors.New(text)); got != want {
			t.Errorf("%q is %q", text, got)
		}
	}
}
