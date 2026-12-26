package izlisa

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"
)

/*
What a parameter memory says, read from a file of izlisa's, -pram, or from the
copy the Lisa OS keeps on a disk.

The OS keeps a snapshot of the parameter memory in the volume header, the
MDDF, of its startup disk, and puts it back at a start if the memory has
lost its battery (LIBPM's PMdoc). Every Lisa volume has one: a disk the OS
formats gets the memory of the Lisa it was formatted on, and the installer
copies the one of its diskette to the ProFile.

The MDDF (VMSTUFF's MDDFdb) is the first block of the volume: its file
system version, 14 to 17, in its first word, the size of the data of a
block, 512, at byte 126, its own page, 0, at 130, and its size at 134. At
byte 80 the serial number of the Lisa that formatted it, at 84 the one of a
master copy, 0 if none (FSINIT, "until theft protection"). At byte 204 the serial number of the Lisa the snapshot is of, at 206 a word for
the OS, and at 210 the 64 bytes of the memory.

At byte 312, vol_mounted: the OS sets it as it mounts the volume and puts
it back as it unmounts it (SFILEIO2). Set as the OS starts, the Lisa was
stopped without shutting down, and the Desktop Manager asks whether to
check the disk, its alert 104 (APDM DESK, ALERT).

The 64 bytes, the system's area, $FCC181 on (STARTUP's pmem):

	0   the version of the layout, 4 since Office System 2
	2   a time stamp, the snapshot is the memory's if they agree
	4   the startup device, the boot ROM's number; the contrast
	5   the dimmed contrast; the beep volume
	6   bit 7 a mouse, bit 6 the long memory test, bit 5 mouse scaling; the
	    double click delay
	7   the time before the screen dims; the delay before keys repeat
	8   the delay between repeats
	9   the number of devices configured
	10  the devices, packed (CDCONFIGASM's crak_pm), to $FF
	60  memory to leave out, in Kb
	62  the checksum: the words added and rotated left come to 0

A file of izlisa's has before them the 16 bytes of the boot ROM's own area,
$FCC161 on.
*/

const (
	pmSize      = 64
	pmVersion   = 4
	pmDevices   = 10
	pmDevicesTo = 60

	mddfDataSize   = 126
	mddfAddr       = 130
	mddfSize       = 134
	mddfVolumeName = 12
	mddfInitID     = 80
	mddfMasterID   = 84
	mddfPramID     = 204
	mddfPram       = 210
	// mddfMounted is vol_mounted, the last field of the MDDF of the Office
	// System 2 and 3, 314 bytes
	mddfMounted     = 312
	mddfMountedSize = 314
)

// PramInfo is a parameter memory found in a file
type PramInfo struct {
	// Where says where it was found
	Where string
	// Snapshot is a copy in the volume header of a disk, of the Lisa
	// whose serial number is MachineID
	Snapshot  bool
	MachineID uint32
	// FormattedOn is the serial number of the Lisa that formatted the
	// disk, and MasterOf the one a master copy is for, 0 if none
	FormattedOn, MasterOf uint32
	// LeftMounted is a volume the OS was using when the Lisa stopped
	LeftMounted bool
	// DesktopName is the name of the disk on the Desktop of the Office
	// System, if HasDesktopName: a disk it has not used has none
	DesktopName    string
	HasDesktopName bool
	// Protected are the files on the disk protected against copying
	Protected []ProtectedFile
	// ROMArea is the boot ROM's own area, only in a file of izlisa's
	ROMArea []uint8
	PM      [pmSize]uint8
	// volume is the disk, nil for a file of izlisa's
	volume *lisaVolume
}

// ReadPramInfo reads the parameter memory in a file of -pram, or the
// snapshot on a disk image
func ReadPramInfo(filename string) (*PramInfo, error) {
	raw, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	if len(raw) == pramSize {
		p := &PramInfo{Where: "a parameter memory file of izlisa, as -pram keeps it", ROMArea: raw[:pramSize-pmSize]}
		copy(p.PM[:], raw[pramSize-pmSize:])
		return p, nil
	}

	examined, err := examineFile(filename)
	if err != nil {
		return nil, err
	}
	var disk string
	var tagSize int
	switch examined.kind {
	case fileDiskette:
		disk, tagSize = "diskette", disketteTagSize
	case fileHardDisk:
		disk, tagSize = "hard disk", profileTagSize
	default:
		return nil, fmt.Errorf("%v: a boot ROM has no parameter memory", filename)
	}
	image, err := loadBlockImage(filename, tagSize)
	if err != nil {
		return nil, fmt.Errorf("%v: %w", filename, err)
	}
	for block := 0; block < image.blocks; block++ {
		data := image.data[block*blockSize : (block+1)*blockSize]
		if !isMDDF(data) {
			continue
		}
		p := &PramInfo{
			Where: fmt.Sprintf("the volume header of the %v %q, block %v",
				disk, volumeName(data), block),
			Snapshot:    true,
			MachineID:   binary.BigEndian.Uint32(data[mddfPramID:]),
			FormattedOn: binary.BigEndian.Uint32(data[mddfInitID:]),
			MasterOf:    binary.BigEndian.Uint32(data[mddfMasterID:]),
			LeftMounted: binary.BigEndian.Uint16(data[mddfSize:]) >= mddfMountedSize &&
				data[mddfMounted] != 0,
		}
		copy(p.PM[:], data[mddfPram:])
		p.volume = newLisaVolume(image, block)
		p.DesktopName, p.HasDesktopName = catalogDiskName(p.volume.file(catalogFile, catalogMaxSize))
		p.Protected = protectedFiles(image)
		return p, nil
	}
	return nil, fmt.Errorf("%v: no Lisa file system on the %v, so no copy of the parameter memory",
		filename, disk)
}

func isMDDF(data []uint8) bool {
	version := binary.BigEndian.Uint16(data)
	size := binary.BigEndian.Uint16(data[mddfSize:])
	return version >= 14 && version <= 17 &&
		binary.BigEndian.Uint16(data[mddfDataSize:]) == blockSize &&
		binary.BigEndian.Uint32(data[mddfAddr:]) == 0 &&
		size >= mddfPram+pmSize+2 && size <= blockSize &&
		data[mddfVolumeName] <= 32
}

func volumeName(data []uint8) string {
	length := int(data[mddfVolumeName])
	return string(data[mddfVolumeName+1 : mddfVolumeName+1+length])
}

// pmChecksumValid is the boot ROM's check, the words added and rotated
// left coming to 0
func pmChecksumValid(pm []uint8) bool {
	sum := uint16(0)
	for i := 0; i < len(pm); i += 2 {
		sum += binary.BigEndian.Uint16(pm[i:])
		sum = sum<<1 | sum>>15
	}
	return sum == 0
}

// Blank is a memory that lost its battery
func (p *PramInfo) Blank() bool {
	return bytes.Count(p.PM[:], []uint8{pramBlank}) == pmSize
}

// Valid is whether the boot ROM and the OS take it: its checksum and its
// version
func (p *PramInfo) Valid() bool {
	return pmChecksumValid(p.PM[:]) && p.version() == pmVersion
}

func (p *PramInfo) version() uint16 {
	return binary.BigEndian.Uint16(p.PM[0:])
}

// StartupDevice is the startup device, as the boot ROM numbers it
func (p *PramInfo) StartupDevice() int {
	return int(p.PM[4] >> 4)
}

// startupDevices are the devices of the boot ROM's numbers, per ROM H: 0
// and 2 the hard disk, 1 the diskette, and three numbers a slot, 3 times
// the slot for the lower connector of a 2-port card and one more for the
// upper. 15 is a mode of the ROM's own, not a disk.
var startupDevices = map[int]string{
	0:  "the hard disk (the ProFile on the parallel port, or the Widget)",
	1:  "the diskette",
	2:  "the ProFile on the parallel port, or the Widget",
	3:  "slot 1, the lower connector of a 2-port card",
	4:  "slot 1, the upper connector of a 2-port card",
	5:  "slot 2",
	6:  "slot 2, the lower connector of a 2-port card",
	7:  "slot 2, the upper connector of a 2-port card",
	8:  "slot 3",
	9:  "slot 3, the lower connector of a 2-port card",
	10: "slot 3, the upper connector of a 2-port card",
}

// driverNames are the configurable drivers of Office System 3.1, by their
// ids, from the list of drivers on its first diskette
var driverNames = map[uint32]string{
	32: "Serial Cable",
	33: "Parallel Cable",
	34: "2 Port Card",
	35: "Profile",
	36: "Sony",
	37: "Priam Card",
	38: "Priam Disk",
	39: "Archive Tape",
	40: "Console",
	42: "Modem A",
}

// fadeMinutes are the minutes before the screen dims, by the value kept
// (LIBPM's FadeConvert)
var fadeMinutes = map[int]int{1: 1, 2: 2, 3: 5, 4: 10, 5: 15, 6: 30}

// PramDevice is a device the memory configures, where the OS has it:
// slots 1 to 3 the cards, 10 the serial ports, 11 the parallel port; a
// connector, chan, of the card and a device on it
type PramDevice struct {
	Slot, Chan, Dev int
	Driver          uint32
	Extension       []uint16
}

// Name is the device as the OS names it, #slot#chan#dev
func (d PramDevice) Name() string {
	name := ""
	for _, n := range []int{d.Slot, d.Chan, d.Dev} {
		if n != 0 {
			name += fmt.Sprintf("#%v", n)
		}
	}
	return name
}

// Devices are the devices configured, unpacked as crak_pm does: a byte of
// the slot, the connector and whether the id of the driver is long; a byte
// of the device, the number of extension words and the top bit of the id;
// the rest of the id, one byte or two; the extension words
func (p *PramInfo) Devices() ([]PramDevice, error) {
	var devices []PramDevice
	offset := pmDevices
	for offset <= pmDevicesTo-3 {
		b0, b1 := p.PM[offset], p.PM[offset+1]
		slot := int(b0 >> 4)
		if slot == 15 {
			return devices, nil
		}
		long := int(b0 & 1)
		extension := int(b1>>1) & 3
		size := 3 + long + 2*extension
		if offset+size > pmDevicesTo {
			return devices, fmt.Errorf("a device at byte %v runs past the area", offset)
		}
		id := uint32(b1&1)<<8 | uint32(p.PM[offset+2])
		if long == 1 {
			id = id<<8 | uint32(p.PM[offset+3])
		}
		d := PramDevice{
			Slot:   (slot + 1) % 16,
			Chan:   (int(b0>>1)&7 + 1) % 8,
			Dev:    (int(b1>>3) + 1) % 32,
			Driver: id,
		}
		for i := 0; i < extension; i++ {
			d.Extension = append(d.Extension,
				binary.BigEndian.Uint16(p.PM[offset+3+long+2*i:]))
		}
		devices = append(devices, d)
		offset += size
	}
	return devices, nil
}

func (d PramDevice) place() string {
	switch {
	case d.Slot >= 1 && d.Slot <= 3:
		if d.Chan == 0 {
			return fmt.Sprintf("the card in slot %v", d.Slot)
		}
		return fmt.Sprintf("connector %v of the card in slot %v", d.Chan, d.Slot)
	case d.Slot == 10:
		return "the serial ports"
	case d.Slot == 11:
		return "the parallel port"
	}
	return ""
}

// Describe writes what the memory says
func (p *PramInfo) Describe(w io.Writer) {
	fmt.Fprintf(w, "In %v.\n", p.Where)
	if p.Snapshot {
		switch {
		case !p.HasDesktopName:
			fmt.Fprintln(w, "No name on the Desktop: it has no catalog of the Office System.")
		case p.DesktopName == "":
			fmt.Fprintln(w, "Its name on the Desktop is empty.")
		default:
			fmt.Fprintf(w, "On the Desktop it is \"%v\".\n", p.DesktopName)
		}
		fmt.Fprintf(w, "Formatted on the Lisa %v.\n", serialName(p.FormattedOn))
		if p.MasterOf != 0 {
			fmt.Fprintf(w, "A master copy for the Lisa %v.\n", serialName(p.MasterOf))
		}
		fmt.Fprintf(w, "The copy the Lisa OS keeps, of the Lisa %v.\n", serialName(p.MachineID))
		if p.LeftMounted {
			fmt.Fprintln(w, "Left in use: the Lisa stopped without shutting down. As the startup disk, the")
			fmt.Fprintln(w, "next start shows \"The startup disk was in use when the Lisa failed\".")
		}
	}
	if p.ROMArea != nil {
		if bytes.Count(p.ROMArea, []uint8{pramBlank}) == len(p.ROMArea) {
			fmt.Fprintln(w, "The boot ROM's own area is blank.")
		} else {
			fmt.Fprintf(w, "The boot ROM's own area: % X\n", p.ROMArea)
		}
	}
	if p.Blank() {
		fmt.Fprintln(w, "Blank, as after the battery ran out: the boot ROM starts up from the ProFile, else the diskette.")
		p.describeProtected(w)
		return
	}
	if !pmChecksumValid(p.PM[:]) {
		fmt.Fprintln(w, "The checksum is wrong, so the boot ROM and the OS ignore it.")
	} else if p.version() != pmVersion {
		fmt.Fprintf(w, "Version %v, not the %v of the Office System 2 and 3, so the OS ignores it.\n",
			p.version(), pmVersion)
	} else {
		fmt.Fprintln(w, "Valid: the checksum and the version are right.")
	}
	fmt.Fprintln(w)

	if p.version() != pmVersion {
		fmt.Fprintf(w, "  %-22s % X\n", "Bytes", p.PM[:])
		p.describeProtected(w)
		return
	}
	for _, setting := range p.Settings() {
		fmt.Fprintf(w, "  %-22s %v\n", setting.Name, setting.Value)
	}

	devices, err := p.DeviceSettings()
	fmt.Fprintf(w, "\n  Devices configured: %v\n", p.PM[9])
	for _, device := range devices {
		fmt.Fprintf(w, "    %-8s %v\n", device.Name, device.Value)
	}
	if err != nil {
		fmt.Fprintf(w, "    %v\n", err)
	}
	p.describeProtected(w)
}

// PramSetting is something the memory says, in words
type PramSetting struct {
	Name, Value string
}

// Settings are what the memory says, but for its devices. They mean something
// in the version of the Office System 2 and 3 only: there are none in others.
func (p *PramInfo) Settings() []PramSetting {
	if p.version() != pmVersion {
		return nil
	}
	var settings []PramSetting
	pm := p.PM[:]
	row := func(name string, format string, args ...any) {
		settings = append(settings, PramSetting{name, fmt.Sprintf(format, args...)})
	}
	onOff := func(on bool) string {
		if on {
			return "on"
		}
		return "off"
	}

	row("Version", "%v", p.version())
	row("Time stamp", "$%04X", binary.BigEndian.Uint16(pm[2:]))
	device := p.StartupDevice()
	if name, ok := startupDevices[device]; ok {
		row("Start up from", "%v, %v", device, name)
	} else {
		row("Start up from", "%v, not a disk", device)
	}
	row("Contrast", "%v, dimmed %v (0 to 15)", pm[4]&15, pm[5]>>4)
	row("Beep volume", "%v (0 to 7)", pm[5]&15)
	row("Mouse", "%v, scaling %v", onOff(pm[6]&0x80 != 0), onOff(pm[6]&0x20 != 0))
	row("Double click delay", "%v (2 to 5)", pm[6]&15)
	if pm[6]&0x40 != 0 {
		row("Memory test", "long")
	} else {
		row("Memory test", "short")
	}
	if minutes, ok := fadeMinutes[int(pm[7]>>4)]; ok {
		row("Screen dims after", "%v min", minutes)
	} else {
		row("Screen dims after", "%v, not a value of Preferences", pm[7]>>4)
	}
	row("Keys repeat after", "%.1f s, then every %.1f s", float64(pm[7]&15)/10, float64(pm[8]>>4)/10)
	if loss := binary.BigEndian.Uint16(pm[pmDevicesTo:]); loss != 0 {
		row("Memory left out", "%v Kb", loss)
	}
	return settings
}

// DeviceSettings are the devices configured, by their names in the OS
func (p *PramInfo) DeviceSettings() ([]PramSetting, error) {
	devices, err := p.Devices()
	var settings []PramSetting
	for _, d := range devices {
		driver := fmt.Sprintf("driver %v", d.Driver)
		if name, ok := driverNames[d.Driver]; ok {
			driver = fmt.Sprintf("%v (driver %v)", name, d.Driver)
		}
		line := driver
		if place := d.place(); place != "" {
			line += ", on " + place
		}
		if len(d.Extension) > 0 {
			words := make([]string, len(d.Extension))
			for i, e := range d.Extension {
				words[i] = fmt.Sprintf("$%04X", e)
			}
			line += ", extension " + strings.Join(words, " ")
		}
		settings = append(settings, PramSetting{d.Name(), line})
	}
	return settings, err
}

// serialName is a serial number as the Lisa OS keeps it, in digits as on
// the Lisa, and said if it is the emulated Lisa's
func serialName(id uint32) string {
	name := fmt.Sprintf("%03d%05d ($%08X)", id>>16, id&0xffff, id)
	if id == OSSerialNumber() {
		name += ", izlisa's by default"
	}
	return name
}

/*
The protection against copying, of the tools of the Office System: the
header of a file, its hentry (FSPRIM), first in its first page of hints,
has the serial number of the Lisa that may open it, and whether it is
protected and a master copy:

	0   the name, a string of up to 32 characters
	34  its unique id, 8 bytes
	42  its version
	44  its type, 14 for a file of the user
	46  the dates created, accessed, modified, backed up and scavenged
	66  the serial number of the Lisa that may open it
	70  killed, safety on, protected, master: a byte each

The tools' files on their diskettes, {T3}obj for LisaCalc, are protected
masters, which open on any Lisa. The first copy of a tool, by the Desktop
Manager, asks first ("The Lisa is about to make the first copy...", alert
246) and protects the master for the Lisa making it, its serial number in
the header (DeflowerMasterTool, APDM DOC); every copy is then protected for
that serial number, whatever Lisa makes it. A copy on another Lisa does not
open ("This copy of the tool is not licensed for use on this Lisa", alert
441). A tool whose files are not protected, as LisaWrite 3.1 and
LisaProject 3.1, copies and opens anywhere.
*/

const (
	hentryType      = 44
	hentryMachineID = 66
	hentryKilled    = 70
	hentrySafety    = 71
	hentryProtected = 72
	hentryMaster    = 73
	userFileType    = 14
)

// ProtectedFile is a file protected against copying: it opens on the Lisa
// with the serial number MachineID only, or on any if Master
type ProtectedFile struct {
	Name      string
	MachineID uint32
	Master    bool
}

// protectedFiles finds the headers of the protected files: blocks that
// start with a name and have the type of a file of the user and the flags
// of protection in place
func protectedFiles(image *blockImage) []ProtectedFile {
	var files []ProtectedFile
	seen := map[string]bool{}
	for block := 0; block < image.blocks; block++ {
		h := image.data[block*blockSize : (block+1)*blockSize]
		length := int(h[0])
		if length == 0 || length > 32 || h[hentryType] != userFileType || h[hentryType+1] != 0 ||
			h[hentryProtected] != 1 || h[hentryMaster] > 1 || h[hentryKilled] > 1 || h[hentrySafety] > 1 {
			continue
		}
		name := h[1 : 1+length]
		if bytes.IndexFunc(name, func(r rune) bool { return r < ' ' || r > '~' }) >= 0 {
			continue
		}
		key := string(h[:42])
		if seen[key] {
			continue
		}
		seen[key] = true
		files = append(files, ProtectedFile{
			Name:      string(name),
			MachineID: binary.BigEndian.Uint32(h[hentryMachineID:]),
			Master:    h[hentryMaster] == 1,
		})
	}
	return files
}

func (p *PramInfo) describeProtected(w io.Writer) {
	if !p.Snapshot {
		return
	}
	if len(p.Protected) == 0 {
		fmt.Fprintln(w, "\n  No file protected against copying.")
		return
	}
	fmt.Fprintln(w, "\n  Protected against copying:")
	for _, f := range p.Protected {
		if f.Master && f.MachineID == 0 {
			fmt.Fprintf(w, "    %-16s a master, not copied yet: its first copy ties it to the Lisa that makes it\n", f.Name)
		} else if f.Master {
			fmt.Fprintf(w, "    %-16s a master, tied to the Lisa %v: its copies open only there\n",
				f.Name, serialName(f.MachineID))
		} else {
			fmt.Fprintf(w, "    %-16s opens only on the Lisa %v\n", f.Name, serialName(f.MachineID))
		}
	}
}
