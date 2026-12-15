package izlisa

import "testing"

// Each model loads its own boot ROM unless another is given
func TestRomFileOfTheModel(t *testing.T) {
	c := NewConfiguration()
	if c.romFile() != DefaultRomFile {
		t.Errorf("the 2/5 loads %v", c.romFile())
	}
	c.Model = ModelXL
	if c.romFile() != DefaultRomFile3A {
		t.Errorf("the XL loads %v", c.romFile())
	}
	if err := c.Validate(); err != nil {
		t.Errorf("the XL is refused: %v", err)
	}
	c.RomFile = "mine.bin"
	if c.romFile() != "mine.bin" {
		t.Errorf("the XL loads %v, not the ROM given", c.romFile())
	}
	c.Profile = "profile.dc42"
	if c.Validate() == nil {
		t.Error("a ProFile on the XL's built-in port is taken")
	}
}
