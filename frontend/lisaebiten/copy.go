package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ivanizag/izlisa"

	"golang.design/x/clipboard"
)

// noticeTime is how long the title tells what came of a copy
const noticeTime = 5 * time.Second

// copier puts the text of the Clipboard of the Office System on the host's
type copier struct {
	l *izlisa.Lisa

	// done is the text being put, nil if none is
	done chan string

	text  string
	until time.Time
}

func (c *copier) copy() {
	if c.done != nil {
		return
	}
	text, err := c.l.ClipboardText()
	if err != nil {
		short := "nothing copied"
		if errors.Is(err, izlisa.ErrNoClipboardText) {
			short += ", click on the Lisa's desktop first"
		}
		fmt.Printf("Nothing copied: %v\n", err)
		c.tell(short)
		return
	}
	done := make(chan string, 1)
	c.done = done
	go func() {
		err := clipboard.Init()
		if err == nil {
			// On X11 and Wayland the text is there while izlisa runs
			_, err = clipboard.Write(context.Background(), clipboard.FmtText, []byte(text))
		}
		if err != nil {
			fmt.Printf("Nothing copied: %v\n", err)
			done <- "nothing copied"
			return
		}
		done <- fmt.Sprintf("copied %v characters", len([]rune(text)))
	}()
}

func (c *copier) update() {
	select {
	case result := <-c.done:
		c.done = nil
		c.tell(result)
	default:
	}
}

func (c *copier) tell(text string) {
	c.text, c.until = text, time.Now().Add(noticeTime)
}

// notice is what to tell of the last copy, empty after a while
func (c *copier) notice() string {
	if time.Now().After(c.until) {
		return ""
	}
	return c.text
}
