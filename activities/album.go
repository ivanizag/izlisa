/*
Package activities makes the pictures of izlisa's activities, the pages of
doc/activities that walk through what a Lisa owner did: an Album writes
screenshots and recordings of a machine into a folder, in the frame they all
have, and a Recording is a GIF of the screen taken as an operator drives the
machine. It is izmac's package of the same name, copied and made to the Lisa.

The activities of izlisa's own documentation are in this package's tests, and
are made with:

	IZLISA_ACTIVITY_SCREENSHOTS=1 go test -count=1 -run TestActivityScreenshots ./activities

They are written in build/activities/images, which git leaves out, a folder
for each page, to be looked at and copied to doc/activities/images by hand.
*/
package activities

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	"github.com/ivanizag/izlisa"
)

/*
An Album is the folder of the pictures of one activity. Screenshots are PNG
files and recordings GIF files, named after what they show, in the frame of
Frame. The folder is made with the first picture.
*/
type Album struct {
	folder string
}

// NewAlbum is an album in a folder
func NewAlbum(folder string) *Album {
	return &Album{folder: folder}
}

// Path is where a picture of the album is, by its name and extension
func (a *Album) Path(file string) string {
	return filepath.Join(a.folder, file)
}

// create makes a file of the album, and the folder when it is not there yet
func (a *Album) create(file string) (*os.File, error) {
	if err := os.MkdirAll(a.folder, 0o755); err != nil {
		return nil, err
	}
	return os.Create(a.Path(file))
}

// Screenshot writes the screen of a machine as it is now
func (a *Album) Screenshot(l *izlisa.Lisa, name string) error {
	return a.Write(l.Screen(), name)
}

// Write writes a screen taken before in its frame
func (a *Album) Write(screen *image.Gray, name string) error {
	f, err := a.create(name + ".png")
	if err != nil {
		return err
	}
	if err := png.Encode(f, Frame(screen)); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// SaveRecording writes a recording as a GIF, its last picture held for
// longer, by hold hundredths of a second
func (a *Album) SaveRecording(r *Recording, name string, hold int) error {
	f, err := a.create(name + ".gif")
	if err != nil {
		return err
	}
	if err := r.Encode(f, hold); err != nil {
		f.Close()
		return fmt.Errorf("the recording %v: %w", name, err)
	}
	return f.Close()
}

/*
The picture of a screen: each pixel of the Lisa drawn 2 by 3, as its pixels
are half again as tall as wide and the window frontend draws them, so that
circles come out round; the Macintosh XL's, 608 across and square, 2 by 2. In
a black frame, as the glass of the screen is
around what it shows, with rounded corners.
*/
const (
	pixelWidth  = 2
	pixelHeight = 3
	xlWidth     = 608
	frameWidth  = 24
	frameRadius = 20
)

// Palette is what a picture is made of: the corners left out of the frame,
// black and white
func Palette() color.Palette {
	return color.Palette{color.Transparent, color.Black, color.White}
}

const (
	paletteOut   = 0
	paletteBlack = 1
	paletteWhite = 2
)

// Frame puts a screen in the frame every picture of the activities has. The
// corners outside the frame are transparent.
func Frame(screen *image.Gray) *image.Paletted {
	b := screen.Bounds()
	pixelHeight := pixelHeight
	if b.Dx() == xlWidth {
		pixelHeight = pixelWidth
	}
	width := b.Dx()*pixelWidth + 2*frameWidth
	height := b.Dy()*pixelHeight + 2*frameWidth
	out := image.NewPaletted(image.Rect(0, 0, width, height), Palette())

	// Black, but for what the rounding leaves out of each corner
	corner := func(x int, last int) int {
		return max(frameRadius-x, x-(last-frameRadius), 0)
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			dx, dy := corner(x, width-1), corner(y, height-1)
			if dx*dx+dy*dy <= frameRadius*frameRadius {
				out.Pix[y*out.Stride+x] = paletteBlack
			}
		}
	}
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			index := uint8(paletteBlack)
			if screen.GrayAt(b.Min.X+x, b.Min.Y+y).Y != 0 {
				index = paletteWhite
			}
			for dy := 0; dy < pixelHeight; dy++ {
				row := (frameWidth+y*pixelHeight+dy)*out.Stride + frameWidth + x*pixelWidth
				for dx := 0; dx < pixelWidth; dx++ {
					out.Pix[row+dx] = index
				}
			}
		}
	}
	return out
}
