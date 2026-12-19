package operator

import (
	"fmt"
	"strconv"
	"strings"
)

// diskWaitSeconds is the longest a script waits for the drive to be empty
const diskWaitSeconds = 30 * 60

/*
RunScript runs steps separated by spaces, as the -script of the headless
frontend takes them:

	N               run N frames
	idle=N,MAX      run until the disks, once used, are quiet N frames; MAX at most
	click=X,Y       click at a point of the screen
	dclick=X,Y      double click
	drag=X,Y,X2,Y2  press at a point, move to another and let go
	down=X,Y        press the button at a point; up=X,Y lets go at one
	hold, release   press the button where the pointer is, let it go
	key=K+K         press keys together, as Apple+Shift+S
	power           press the power switch
	forget          find the pointer again in the corner, after a restart
	disk=FILE       put a diskette in once the drive is empty
	png=NAME        a picture of the screen, given to png
	type=TEXT       type text, _ for a space and | for a return
	menu=X          open the menu at X of the menu bar, and keep it open
	close           let a menu open go, without choosing

A step none of these is first given to other, which tells if it took it.
*/
func (o *Operator) RunScript(script string, png func(name string) error, other func(step string) bool) error {
	point := func(step string, n int) ([]int, error) {
		_, at, _ := strings.Cut(step, "=")
		p := make([]int, n)
		parts := strings.Split(at, ",")
		if len(parts) != n {
			return nil, fmt.Errorf("script: %q does not have %v numbers", step, n)
		}
		for i, part := range parts {
			v, err := strconv.Atoi(part)
			if err != nil {
				return nil, fmt.Errorf("script: %q does not have %v numbers", step, n)
			}
			p[i] = v
		}
		return p, nil
	}
	for _, step := range strings.Fields(script) {
		if other != nil && other(step) {
			continue
		}
		name, arg, _ := strings.Cut(step, "=")
		var err error
		var p []int
		switch name {
		case "key":
			err = o.Chord(arg)
		case "power":
			o.l.PowerKey()
		case "forget":
			o.Forget()
		case "click":
			if p, err = point(step, 2); err == nil {
				err = o.ClickAt(p[0], p[1])
			}
		case "dclick":
			if p, err = point(step, 2); err == nil {
				err = o.DoubleClickAt(p[0], p[1])
			}
		case "drag":
			if p, err = point(step, 4); err == nil {
				err = o.Drag(p[0], p[1], p[2], p[3])
			}
		case "down", "up":
			if p, err = point(step, 2); err == nil {
				if err = o.MoveTo(p[0], p[1]); err == nil {
					o.Run(5)
					if name == "down" {
						o.Hold()
					} else {
						o.Release()
					}
				}
			}
		case "hold":
			o.Hold()
		case "release":
			o.Release()
		case "type":
			err = o.TypeString(strings.NewReplacer("_", " ", "|", "\n").Replace(arg))
		case "menu":
			var x int
			if x, err = strconv.Atoi(arg); err == nil {
				err = o.OpenMenu(x)
			}
		case "close":
			err = o.CloseMenu()
		case "idle":
			if p, err = point(step, 2); err == nil {
				o.RunUntilIdle(p[0], p[1])
			}
		case "png":
			err = png(arg)
		case "disk":
			err = o.FeedDiskette(diskWaitSeconds, arg)
		default:
			n, perr := strconv.Atoi(step)
			if perr != nil {
				return fmt.Errorf("script: %q is not a step", step)
			}
			o.Run(n)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
