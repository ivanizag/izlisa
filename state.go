package izlisa

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"slices"
	"time"
	"unsafe"

	"github.com/ivanizag/iz68000"

	"github.com/ivanizag/izlisa/component"
	"github.com/ivanizag/izlisa/imagewriter"
)

/*
The state of the machine, to stop it and go on later in another run of the
program from the same instruction.

Everything the machine is made of is visited by reflection, field by field in
the order of the structures, and what is data is saved: a field added to any of
them is saved with no more to do. stateSkipped are the fields that are not of
the machine but of the host, or lead back to what is visited from somewhere
else; a pointer, a function or an interface that is neither there nor among the
components is an error, which the tests find.

The disks are not saved: they are in their files. Their contents are digested,
and a state is only taken with the same ones, as the system has in memory part
of what is on them. That makes an old state safe too: while the disks are as
they were, going back to it is like the time since not having happened.

A state is for the program that saved it, and for the same machine: the layout
of the structures and the configuration are digested as well.

The file is compressed: the magic, the two digests, the moment it was saved,
the disks, and the fields, all numbers in 8 bytes.
*/

const stateMagic = "izlisa state 1\n"

// The reasons for a state not to be taken, of LoadState
var (
	ErrStateVersion  = errors.New("the state was saved by another version of izlisa")
	ErrStateMachine  = errors.New("the settings of the machine are not the ones it was saved with")
	ErrStateDisks    = errors.New("the disks have changed since it was saved")
	ErrStateDamaged  = errors.New("the state is damaged")
	errStateUnknown  = errors.New("a field of a kind that can not be saved")
	errStateMismatch = errors.New("a component is not there")
)

// stateSkipped are the fields that are not saved, by structure and name
var stateSkipped = map[string]bool{
	"Lisa.config":         true, // digested
	"Lisa.serialPorts":    true, // of the host
	"Lisa.serialPrinters": true, // see walkPrinters
	"Lisa.profile":        true, // the device of the port, if it is there
	"Lisa.video":          true, // of the model

	"State.opcodes": true, // the processor's table, and its ways to the memory
	"State.mem":     true,
	"State.memory":  true,
	"State.bus":     true,
	"State.wordBus": true,
	"State.trace":   true,

	"memoryManager.lisa": true,
	"memoryManager.rom":  true, // digested

	"cops.lisa":    true,
	"speaker.lisa": true,
	"speaker.sink": true,

	"floppyController.lisa":    true,
	"floppyController.disk":    true, // see the disks
	"parameterMemory.filename": true,

	"parallelPort.lisa":        true,
	"parallelPort.via":         true, // of the machine or of the card
	"parallelPort.otherInputs": true,
	"parallelPort.resetLine":   true,
	"parallelCard.rom":         true,
	"profile.port":             true,
	"profile.image":            true, // see the disks
	"printer.prefix":           true,
	"printer.out":              true, // see walkPrinters
	"printer.err":              true,
	"printer.port":             true,

	"channel.sink": true,
	"sdlc.link":    true,

	"ImageWriter.paper":  true, // see walkPrinters
	"ImageWriter.prefix": true,
	"ImageWriter.OnPage": true,
	"ImageWriter.emit":   true,
}

// stateComponents are the pointers that are followed, to components that are
// there from the start
var stateComponents = map[reflect.Type]bool{
	reflect.TypeFor[*memoryManager]():           true,
	reflect.TypeFor[*component.MOS6522]():       true,
	reflect.TypeFor[*component.SCC8530]():       true,
	reflect.TypeFor[*floppyController]():        true,
	reflect.TypeFor[*cops]():                    true,
	reflect.TypeFor[*parallelPort]():            true,
	reflect.TypeFor[*parallelCard]():            true,
	reflect.TypeFor[*serialNumber]():            true,
	reflect.TypeFor[*profile]():                 true,
	reflect.TypeFor[*printer]():                 true,
	reflect.TypeFor[*imagewriter.ImageWriter](): true,
	reflect.TypeFor[*iz68000.State]():           true,
}

// stateWalker visits the fields, to write them or to read them
type stateWalker struct {
	w   io.Writer
	r   *bytes.Reader
	err error
}

func (s *stateWalker) fail(err error, what any) {
	if s.err == nil {
		s.err = fmt.Errorf("%w: %v", err, what)
	}
}

func (s *stateWalker) bytes(data []uint8) {
	if s.err != nil {
		return
	}
	if s.w != nil {
		_, s.err = s.w.Write(data)
	} else if _, err := io.ReadFull(s.r, data); err != nil {
		s.fail(ErrStateDamaged, "it is cut short")
	}
}

// number is a number written, or the one read in its place
func (s *stateWalker) number(n uint64) uint64 {
	var raw [8]uint8
	binary.LittleEndian.PutUint64(raw[:], n)
	s.bytes(raw[:])
	return binary.LittleEndian.Uint64(raw[:])
}

// length is a length written, or the one read, which has to be there
func (s *stateWalker) length(n int) int {
	read := s.number(uint64(n))
	if s.w == nil && read > uint64(s.r.Len()) {
		s.fail(ErrStateDamaged, "a length")
		return 0
	}
	return int(read)
}

func (s *stateWalker) text(text string) string {
	raw := []uint8(text)
	n := s.length(len(raw))
	if s.w == nil {
		raw = make([]uint8, n)
	}
	s.bytes(raw)
	return string(raw)
}

func (s *stateWalker) value(v reflect.Value) {
	if s.err != nil {
		return
	}
	switch v.Kind() {
	case reflect.Bool:
		n := uint64(0)
		if v.Bool() {
			n = 1
		}
		if n = s.number(n); s.w == nil {
			v.SetBool(n != 0)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if n := s.number(uint64(v.Int())); s.w == nil {
			v.SetInt(int64(n))
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if n := s.number(v.Uint()); s.w == nil {
			v.SetUint(n)
		}
	case reflect.Float32, reflect.Float64:
		// Only the speaker's, between two samples: a millionth is enough
		if n := s.number(uint64(int64(v.Float() * 1e6))); s.w == nil {
			v.SetFloat(float64(int64(n)) / 1e6)
		}
	case reflect.String:
		if text := s.text(v.String()); s.w == nil {
			v.SetString(text)
		}
	case reflect.Array:
		s.elements(v)
	case reflect.Slice:
		n := s.length(v.Len())
		if s.w == nil && n != v.Len() {
			v.Set(reflect.MakeSlice(v.Type(), n, n))
		}
		s.elements(v)
	case reflect.Map:
		s.addresses(v)
	case reflect.Struct:
		s.fields(v)
	case reflect.Interface:
		// The device on a parallel port
		if v.IsNil() {
			s.present(false)
			return
		}
		s.value(v.Elem())
	case reflect.Pointer:
		if !stateComponents[v.Type()] {
			s.fail(errStateUnknown, v.Type())
			return
		}
		if s.present(!v.IsNil()) {
			s.fields(v.Elem())
		}
	default:
		s.fail(errStateUnknown, v.Type())
	}
}

// present checks that a component is there or missing as it was
func (s *stateWalker) present(is bool) bool {
	n := uint64(0)
	if is {
		n = 1
	}
	if s.number(n) != n {
		s.fail(errStateMismatch, "")
	}
	return is && s.err == nil
}

func (s *stateWalker) elements(v reflect.Value) {
	if v.Type().Elem().Kind() == reflect.Uint8 {
		s.bytes(v.Bytes())
		return
	}
	for i := range v.Len() {
		s.value(v.Index(i))
	}
}

func (s *stateWalker) fields(v reflect.Value) {
	for i := range v.NumField() {
		if stateSkipped[v.Type().Name()+"."+v.Type().Field(i).Name] {
			continue
		}
		// The fields are not exported, which reflection respects unless
		// they are reached by their address
		field := v.Field(i)
		s.value(reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem())
	}
}

// addresses is the only map there is, of the bytes with the wrong parity, in
// order for the same state to be the same file
func (s *stateWalker) addresses(v reflect.Value) {
	marks, ok := v.Interface().(map[uint32]bool)
	if !ok {
		s.fail(errStateUnknown, v.Type())
		return
	}
	var list []uint32
	for address, isMarked := range marks {
		if isMarked {
			list = append(list, address)
		}
	}
	slices.Sort(list)
	s.value(reflect.ValueOf(&list).Elem())
	if s.w == nil {
		marks = map[uint32]bool{}
		for _, address := range list {
			marks[address] = true
		}
		v.Set(reflect.ValueOf(marks))
	}
}

// walkPrinters visits the printers of the serial ports, and the page in each:
// there is one from the first byte it gets
func (s *stateWalker) walkPrinters(l *Lisa) {
	for _, p := range l.serialPrinters {
		s.value(reflect.ValueOf(p))
		writer, _ := p.out.(*imagewriter.ImageWriter)
		is := uint64(0)
		if writer != nil {
			is = 1
		}
		if s.number(is) == 0 || s.err != nil {
			continue
		}
		if writer == nil {
			writer = p.load()
		}
		// The page is an image, which is not all data
		s.err = errors.Join(s.err, writer.Page(func(page *[]uint8) {
			s.value(reflect.ValueOf(page).Elem())
		}))
		s.value(reflect.ValueOf(writer))
	}
}

// layout describes the types visited, for a state not to be read by a program
// that has them otherwise
func layout(w io.Writer, t reflect.Type, seen map[reflect.Type]bool) {
	fmt.Fprintf(w, "%v ", t)
	if seen[t] {
		return
	}
	seen[t] = true
	switch t.Kind() {
	case reflect.Array, reflect.Slice, reflect.Pointer:
		layout(w, t.Elem(), seen)
	case reflect.Struct:
		for i := range t.NumField() {
			f := t.Field(i)
			if stateSkipped[t.Name()+"."+f.Name] {
				continue
			}
			fmt.Fprintf(w, "%v ", f.Name)
			layout(w, f.Type, seen)
		}
	}
}

func layoutDigest() [sha256.Size]uint8 {
	h := sha256.New()
	seen := map[reflect.Type]bool{}
	for _, t := range []reflect.Type{reflect.TypeFor[Lisa](), reflect.TypeFor[profile](),
		reflect.TypeFor[printer](), reflect.TypeFor[imagewriter.ImageWriter]()} {
		layout(h, t, seen)
	}
	return [sha256.Size]uint8(h.Sum(nil))
}

// machineDigest is of what makes a machine another: the names of the disks
// and of the pages are not, nor is what is on the disks, digested apart
func (l *Lisa) machineDigest() [sha256.Size]uint8 {
	h := sha256.New()
	c := l.config
	fmt.Fprintf(h, "%v %v %v %v %v %v %v ", c.Model, c.RamKb, c.Keyboard, c.Serial,
		c.SerialA != "", c.SerialB != "", c.ParallelPrinter != "")
	ports := []*parallelPort{l.parallel}
	for _, card := range l.cards {
		fmt.Fprintf(h, "%v ", card != nil)
		if card != nil {
			ports = append(ports, card.ports[:]...)
		}
	}
	for _, port := range ports {
		fmt.Fprintf(h, "%T ", port.device)
	}
	h.Write(l.mm.rom)
	return [sha256.Size]uint8(h.Sum(nil))
}

func (b *blockImage) digest() [sha256.Size]uint8 {
	h := sha256.New()
	h.Write(b.data)
	h.Write(b.tags)
	return [sha256.Size]uint8(h.Sum(nil))
}

// walkDisks visits the digests of the hard disks, and the diskette, that is
// put in the drive if it is another
func (s *stateWalker) walkDisks(l *Lisa) {
	same := func(image *blockImage) {
		digest := image.digest()
		saved := digest
		s.bytes(saved[:])
		if s.err == nil && saved != digest {
			s.fail(ErrStateDisks, image.filename)
		}
	}
	disks := l.hardDisks()
	if n := s.number(uint64(len(disks))); n != uint64(len(disks)) {
		s.fail(ErrStateMachine, "the hard disks")
	}
	for _, disk := range disks {
		if s.err != nil {
			return
		}
		same(disk)
	}

	filename := s.text(l.DisketteFile())
	if s.err != nil {
		return
	}
	if s.w == nil && filename != l.DisketteFile() {
		l.floppy.disk = nil
		if filename != "" {
			disk, err := loadDiskette(filename)
			if err != nil {
				s.fail(ErrStateDisks, err)
				return
			}
			l.floppy.disk = disk
		}
	}
	if filename != "" {
		same(l.floppy.disk.blockImage)
	}
}

func (s *stateWalker) walk(l *Lisa) {
	s.walkDisks(l)
	s.fields(reflect.ValueOf(l).Elem())
	s.walkPrinters(l)
}

// DisketteFile is the file of the diskette in the drive, empty with none
func (l *Lisa) DisketteFile() string {
	if l.floppy.disk == nil {
		return ""
	}
	return l.floppy.disk.filename
}

// SaveState writes the state of the machine. The disks have to be written back
// with Flush, as LoadState wants them as they are now
func (l *Lisa) SaveState(w io.Writer) error {
	// What goes out is mostly the memory, and it is wanted soon
	z, err := gzip.NewWriterLevel(w, gzip.BestSpeed)
	if err != nil {
		return err
	}
	out := bufio.NewWriterSize(z, 64*1024)
	s := &stateWalker{w: out}
	s.bytes([]uint8(stateMagic))
	for _, digest := range [][sha256.Size]uint8{layoutDigest(), l.machineDigest()} {
		s.bytes(digest[:])
	}
	s.number(uint64(time.Now().Unix()))
	s.walk(l)
	return errors.Join(s.err, out.Flush(), z.Close())
}

/*
LoadState puts a machine that has just been made, with the same configuration,
where another was when it was saved; its clock is moved on by the time that has
gone by. If it is an error the machine is of no use, and another has to be made
to start it from the beginning.
*/
func (l *Lisa) LoadState(r io.Reader) error {
	z, err := gzip.NewReader(r)
	if err != nil {
		return ErrStateDamaged
	}
	// Whole, to have its checksum looked at before anything is changed
	raw, err := io.ReadAll(z)
	if err != nil || !bytes.HasPrefix(raw, []uint8(stateMagic)) {
		return ErrStateDamaged
	}
	s := &stateWalker{r: bytes.NewReader(raw[len(stateMagic):])}
	for _, is := range []struct {
		digest [sha256.Size]uint8
		err    error
	}{{layoutDigest(), ErrStateVersion}, {l.machineDigest(), ErrStateMachine}} {
		var saved [sha256.Size]uint8
		s.bytes(saved[:])
		if s.err == nil && saved != is.digest {
			return is.err
		}
	}
	at := time.Unix(int64(s.number(0)), 0)
	s.walk(l)
	if s.err != nil {
		return s.err
	}
	if s.r.Len() != 0 {
		return ErrStateDamaged
	}
	l.AdvanceClock(time.Since(at))
	return nil
}

// SaveStateFile is SaveState to a file, which is there whole or as it was
func (l *Lisa) SaveStateFile(filename string) error {
	part := filename + ".part"
	f, err := os.Create(part)
	if err != nil {
		return err
	}
	err = errors.Join(l.SaveState(f), f.Close())
	if err == nil {
		err = os.Rename(part, filename)
	}
	if err != nil {
		os.Remove(part)
	}
	return err
}

// LoadStateFile is LoadState from a file
func (l *Lisa) LoadStateFile(filename string) error {
	f, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer f.Close()
	return l.LoadState(f)
}

// AdvanceClock moves the clock of the machine on, for the time it has been
// stopped, which the clock of a real one would have counted
func (l *Lisa) AdvanceClock(by time.Duration) {
	if by > 0 {
		l.cops.clock.advance(int64(by/(100*time.Millisecond)), l.cycles)
	}
}
