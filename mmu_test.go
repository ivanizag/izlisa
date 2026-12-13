package izlisa

import (
	"testing"

	"github.com/ivanizag/iz68000"
)

const supervisorData = iz68000.FunctionCodeSupervisorData

func testLisa(t *testing.T) *Lisa {
	t.Helper()
	rom := make([]uint8, romSize)
	for i := range rom {
		rom[i] = uint8(i)
	}
	return newLisa(NewConfiguration(), rom)
}

func writeWord(mm *memoryManager, address uint32, value uint16) {
	mm.WriteBus(supervisorData, address, uint8(value>>8))
	mm.WriteBus(supervisorData, address+1, uint8(value))
}

func TestMergeRomChips(t *testing.T) {
	got := mergeRomChips([]uint8{0x00, 0xfe}, []uint8{0x04, 0x00})
	want := []uint8{0x00, 0x04, 0xfe, 0x00}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("merged %x, want %x", got, want)
		}
	}
}

func TestSetupModeDecodesTheRom(t *testing.T) {
	l := testLisa(t)
	for _, address := range []uint32{0x000005, 0xfe0005, 0x123405} {
		v, ok := l.mm.ReadBus(supervisorData, address)
		if !ok || v != 5 {
			t.Errorf("$%06x read %v %v, want the ROM byte 5", address, v, ok)
		}
	}
}

func TestSetupModeLoadsTheRegisters(t *testing.T) {
	l := testLisa(t)
	mm := l.mm
	writeWord(mm, 0x00_8000, 0x0700) // limit of segment 0, read/write, 128Kb
	writeWord(mm, 0x00_8008, 0x0400) // origin of segment 0, at $80000
	writeWord(mm, 0xfc_8000, 0x0900) // segment 126, I/O

	if got := mm.mmu.limit[0][0]; got != 0x700 {
		t.Errorf("limit 0 is $%x", got)
	}
	if got := mm.mmu.origin[0][0]; got != 0x400 {
		t.Errorf("origin 0 is $%x", got)
	}

	// Through the MMU with the bit 14 set, still in setup mode
	mm.WriteBus(supervisorData, 0x4000, 0x55)
	if mm.ram[0x80000+0x4000] != 0x55 {
		t.Errorf("the mapped write did not land at the physical address")
	}

	// $FCE012 turns the setup mode off
	mm.ReadBus(supervisorData, 0xfc_e012)
	if mm.setup {
		t.Fatalf("the setup mode is still on")
	}
	mm.WriteBus(supervisorData, 0x0010, 0xaa)
	if mm.ram[0x80000+0x10] != 0xaa {
		t.Errorf("the write did not go through the map")
	}
}

func TestMmuFaults(t *testing.T) {
	l := testLisa(t)
	mm := l.mm
	mm.setup = false
	mm.mmu.limit[0][1] = 0x5ff // read only, one page
	mm.mmu.limit[0][2] = 0xc00 // invalid

	if _, ok := mm.ReadBus(supervisorData, 0x02_0000); !ok {
		t.Error("the first page of a one page segment faulted")
	}
	if _, ok := mm.ReadBus(supervisorData, 0x02_0200); ok {
		t.Error("the second page of a one page segment did not fault")
	}
	if ok := mm.WriteBus(supervisorData, 0x02_0000, 0); ok {
		t.Error("a write to a read only segment did not fault")
	}
	if _, ok := mm.ReadBus(supervisorData, 0x04_0000); ok {
		t.Error("an invalid segment did not fault")
	}
}

func TestStackLimit(t *testing.T) {
	if !withinLimit(0xff, 0x00, true) || withinLimit(0xfe, 0x00, true) {
		t.Error("a stack of length 0 is its last page")
	}
	if !withinLimit(0x00, 0xff, true) {
		t.Error("a stack of length $FF is the whole segment")
	}
}

func TestUserContext(t *testing.T) {
	l := testLisa(t)
	mm := l.mm
	writeWord(mm, 0xfc_8000, 0x0900)      // segment 126, I/O, for the latches
	mm.ReadBus(supervisorData, 0xfc_e00a) // SEG1 on: context 1
	writeWord(mm, 0x00_8000, 0x0c00)      // segment 0 invalid in context 1
	mm.ReadBus(supervisorData, 0xfc_e012) // setup off

	mm.mmu.limit[0][0] = 0x700
	if _, ok := mm.ReadBus(supervisorData, 0x100); !ok {
		t.Error("the supervisor should use context 0")
	}
	if _, ok := mm.ReadBus(iz68000.FunctionCodeUserData, 0x100); ok {
		t.Error("the user mode should use context 1")
	}
}

func TestWrongParityRaisesAnNmi(t *testing.T) {
	l := testLisa(t)
	mm := l.mm
	mm.setup = false
	mm.mmu.limit[0][0] = 0x700
	mm.mmu.origin[0][0] = 0x400 // $80000
	mm.mmu.limit[0][126] = 0x900

	mm.ReadBus(supervisorData, 0xfc_e006) // DIAG2 on
	writeWord(mm, 0x300, 0x01ff)
	mm.ReadBus(supervisorData, 0xfc_e004) // DIAG2 off
	mm.ReadBus(supervisorData, 0xfc_e01e) // parity on
	mm.ReadBus(supervisorData, 0x300)

	if !mm.parityError {
		t.Fatal("no parity error")
	}
	if status, _ := mm.ReadBus(supervisorData, 0xfc_f801); status&statusHardError != 0 {
		t.Error("the status bit is not low")
	}
	high, _ := mm.ReadBus(supervisorData, 0xfc_f000)
	low, _ := mm.ReadBus(supervisorData, 0xfc_f001)
	if got := (uint32(high)<<8 | uint32(low)) << 5; got != 0x80300 {
		t.Errorf("the latch says $%x", got)
	}
	mm.ReadBus(supervisorData, 0xfc_e01c) // parity off
	if mm.parityError {
		t.Error("disabling the detection did not clear the error")
	}
}

// Nothing answers in an empty slot: the bus times out, and the ROM and the
// system find the cards by the bus error
func TestEmptySlotsAreBusErrors(t *testing.T) {
	mm := testLisa(t).mm
	mm.setup = false
	mm.mmu.limit[0][126] = 0x900
	for _, address := range []uint32{0xfc_0001, 0xfc_4001, 0xfc_8001, 0xfc_bfff} {
		if _, ok := mm.ReadBus(supervisorData, address); ok {
			t.Errorf("reading $%06x answers", address)
		}
		if mm.WriteBus(supervisorData, address, 0) {
			t.Errorf("writing $%06x answers", address)
		}
	}
	if _, ok := mm.ReadBus(supervisorData, 0xfc_c001); !ok {
		t.Error("the floppy controller does not answer")
	}
}

// A double bus fault resets the machine, as the reset button does: here an
// address error whose frame can't be stacked, as the stack is on a segment not
// present
func TestDoubleBusFaultResets(t *testing.T) {
	l := idleLisa(t) // the ROM's vectors have to be good for the reset
	l.mm.setup = false
	l.mm.mmu.limit[0][0] = 0x700
	l.mm.mmu.origin[0][0] = 0x400 // $80000
	l.mm.mmu.limit[0][1] = 0xc00  // $20000 on, not present
	program := []uint16{
		0x2e7c, 0x0002, 0x0100, // MOVEA.L #$20100,A7
		0x42b9, 0x00ff, 0xffff, // CLR.L $FFFFFF
	}
	for i, word := range program {
		writeWord(l.mm, 0x1000+uint32(i)*2, word)
	}
	l.cpu.SetPC(0x1000)
	l.step()
	l.step()
	if l.cpu.IsHalted() || !l.mm.setup {
		t.Errorf("not reset: halted %v, setup %v", l.cpu.IsHalted(), l.mm.setup)
	}
}
