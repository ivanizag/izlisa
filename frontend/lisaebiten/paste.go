package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/frontend/shared/typist"

	"golang.design/x/clipboard"
)

// clipboardTimeout is how long the owner of the clipboard has to answer
const clipboardTimeout = 3 * time.Second

/*
paster types the text of the host's clipboard on the Lisa's keyboard. The
clipboard is read aside, as the program that owns it can take its time to
answer.
*/
type paster struct {
	l        *izlisa.Lisa
	layout   string
	keyboard *ebitenKeyboard
	diagram  *keyboardDiagram

	typist *typist.Typist
	// read is the clipboard being read, nil if it isn't
	read chan clip
}

type clip struct {
	text string
	err  error
}

// toggle starts a paste, or stops the one going on
func (p *paster) toggle() {
	if p.read != nil || p.typing() {
		p.stop()
		return
	}
	if p.l.IsPoweredOff() {
		return
	}
	read := make(chan clip, 1)
	p.read = read
	go func() {
		if err := clipboard.Init(); err != nil {
			read <- clip{err: err}
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), clipboardTimeout)
		defer cancel()
		text, err := clipboard.Read(ctx, clipboard.FmtText)
		if errors.Is(err, clipboard.ErrNoData) {
			// No text, which the start tells
			err = nil
		}
		read <- clip{text: string(text), err: err}
	}()
}

func (p *paster) stop() {
	p.read = nil
	if p.typing() {
		fmt.Printf("Paste stopped, with %v characters left\n", p.left())
		p.typist.Stop()
	}
}

// update starts typing once the clipboard is read
func (p *paster) update() {
	if p.l.IsPoweredOff() {
		p.stop()
	}
	select {
	case c := <-p.read:
		p.read = nil
		p.start(c)
	default:
	}
}

func (p *paster) start(c clip) {
	if c.err != nil {
		fmt.Printf("Nothing pasted: %v\n", c.err)
		return
	}
	if c.text == "" {
		fmt.Println("Nothing pasted: there is no text in the clipboard")
		return
	}
	var missing []rune
	p.typist, missing = typist.New(p.l, p.layout, c.text)
	if len(missing) > 0 {
		fmt.Printf("Left out of the paste, as no key of the Lisa types them: %q\n", string(missing))
	}
	// The keys held would change what is typed, and Alpha Lock its case
	p.keyboard.releaseAll()
	p.diagram.releaseAll()
}

func (p *paster) typing() bool { return p.left() > 0 }
func (p *paster) left() int    { return p.typist.Left() }

// frame types what is due before a frame of the Lisa
func (p *paster) frame() {
	if p.typing() {
		p.typist.Frame()
	}
}
