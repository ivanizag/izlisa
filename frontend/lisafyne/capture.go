package main

import (
	"fyne.io/fyne/v2"
	"github.com/go-gl/glfw/v3.4/glfw"
)

/*
capture is the other way to use the mouse: a click on the screen gives it to the
Lisa, that has its movement wherever it goes, and a right click gives it back.
Fyne has no such thing, and GLFW, under it, does: while it lasts, what GLFW tells
of the mouse comes here and not to Fyne.
*/
type capture struct {
	screen *screen
	view   *glfw.Window

	// what was told of the mouse before
	moved   glfw.CursorPosCallback
	clicked glfw.MouseButtonCallback
	focused glfw.FocusCallback

	// letting is that the button that was pressed to capture is not up yet
	letting bool

	x, y float64
	rest movement
	// onEnd is told that the mouse is back
	onEnd func()
}

// movement is what is left of the ones smaller than a pixel of the Lisa
type movement struct{ x, y float64 }

// add tells how many whole pixels there are with some more
func (r *movement) add(x, y float64) (int, int) {
	r.x, r.y = r.x+x, r.y+y
	dx, dy := int(r.x), int(r.y)
	r.x, r.y = r.x-float64(dx), r.y-float64(dy)
	return dx, dy
}

// viewOf is the window of GLFW that one of Fyne is, or nil
func viewOf(window fyne.Window) *glfw.Window {
	var view *glfw.Window
	if w, ok := window.(interface{ RunWithContext(func()) }); ok {
		w.RunWithContext(func() { view = glfw.GetCurrentContext() })
	}
	return view
}

// newCapture takes the mouse, with its button down. It is nil if it can't.
func newCapture(window fyne.Window, s *screen, onEnd func()) *capture {
	view := viewOf(window)
	if view == nil {
		return nil
	}
	c := &capture{screen: s, view: view, letting: true, onEnd: onEnd}
	view.SetInputMode(glfw.CursorMode, glfw.CursorDisabled)
	c.x, c.y = view.GetCursorPos()
	c.moved = view.SetCursorPosCallback(c.move)
	c.clicked = view.SetMouseButtonCallback(c.click)
	c.focused = view.SetFocusCallback(func(view *glfw.Window, focused bool) {
		before := c.focused
		if !focused {
			c.end()
		}
		before(view, focused)
	})
	return c
}

func (c *capture) move(_ *glfw.Window, x float64, y float64) {
	dx, dy := x-c.x, y-c.y
	c.x, c.y = x, y
	perPixel := c.screen.dotsPerPixel()
	if perPixel.x <= 0 || perPixel.y <= 0 {
		return
	}
	if wide, high := c.rest.add(dx/perPixel.x, dy/perPixel.y); wide != 0 || high != 0 {
		c.screen.m.Push(wide, high)
	}
}

func (c *capture) click(view *glfw.Window, button glfw.MouseButton, action glfw.Action, mods glfw.ModifierKey) {
	switch {
	case c.letting && button == glfw.MouseButtonLeft && action == glfw.Release:
		// Fyne was told that it went down
		c.letting = false
		c.clicked(view, button, action, mods)
	case button == glfw.MouseButtonLeft:
		c.screen.button(action == glfw.Press)
	case button == glfw.MouseButtonRight && action == glfw.Release:
		// Once it is up, for Fyne not to be told of half a click
		c.end()
	}
}

// end gives the mouse back
func (c *capture) end() {
	if c.view == nil {
		return
	}
	view := c.view
	c.view = nil
	view.SetCursorPosCallback(c.moved)
	view.SetMouseButtonCallback(c.clicked)
	view.SetFocusCallback(c.focused)
	view.SetInputMode(glfw.CursorMode, glfw.CursorNormal)
	if c.letting {
		c.clicked(view, glfw.MouseButtonLeft, glfw.Release, 0)
	}
	c.screen.button(false)
	c.onEnd()
}
