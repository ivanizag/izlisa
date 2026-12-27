package library

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
)

// A letter in points, and the dots of the pages, which are 144 an inch
const (
	letterWidth  = 612
	letterHeight = 792

	pointsPerDot = 72.0 / 144
)

// SavePDF puts printed pages in a PDF, a sheet for each
func SavePDF(pages []string, filename string) error {
	if len(pages) == 0 {
		return errors.New("there are no pages to save")
	}
	var out bytes.Buffer
	var offsets []int
	object := func(format string, args ...any) {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n", len(offsets))
		fmt.Fprintf(&out, format, args...)
		out.WriteString("\nendobj\n")
	}
	stream := func(dictionary string, data []byte) {
		object("<< %s /Length %d >>\nstream\n%s\nendstream", dictionary, len(data), data)
	}

	// The catalogue is 1 and the list of pages 2, and each has three from 3
	const first, each = 3, 3
	out.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	object("<< /Type /Catalog /Pages 2 0 R >>")
	var kids bytes.Buffer
	for i := range pages {
		fmt.Fprintf(&kids, "%d 0 R ", first+i*each)
	}
	object("<< /Type /Pages /Kids [ %s] /Count %d >>", kids.String(), len(pages))

	for i, page := range pages {
		dots, size, err := readPage(page)
		if err != nil {
			return err
		}
		number := first + i*each
		object("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %d %d] /Resources << /XObject << /Page %d 0 R >> >> /Contents %d 0 R >>",
			letterWidth, letterHeight, number+2, number+1)
		// The printer leaves a margin at the sides, which its pages do not have
		width, height := float64(size.X)*pointsPerDot, float64(size.Y)*pointsPerDot
		stream("", fmt.Appendf(nil, "q %.2f 0 0 %.2f %.2f %.2f cm /Page Do Q",
			width, height, (letterWidth-width)/2, letterHeight-height))
		stream(fmt.Sprintf("/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /FlateDecode",
			size.X, size.Y), dots)
	}

	table := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, table)
	return writeWhole(filename, out.Bytes())
}

// readPage is a page as grey dots, compressed
func readPage(filename string) ([]byte, image.Point, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, image.Point{}, err
	}
	defer file.Close()
	page, err := png.Decode(file)
	if err != nil {
		return nil, image.Point{}, fmt.Errorf("a page can not be read: %w", err)
	}
	size := page.Bounds().Size()
	var packed bytes.Buffer
	w := zlib.NewWriter(&packed)
	line := make([]byte, size.X)
	for y := range size.Y {
		for x := range size.X {
			at := page.Bounds().Min.Add(image.Pt(x, y))
			line[x] = color.GrayModel.Convert(page.At(at.X, at.Y)).(color.Gray).Y
		}
		w.Write(line)
	}
	w.Close()
	return packed.Bytes(), size, nil
}
