# The serial number and the copy protection

[Back to the activities](README.md)

Every Lisa has a serial number, kept in a ROM of its video circuit, and the
Office System uses it against copying: the first copy of a tool like LisaCalc
ties it to the Lisa that makes it, and that copy, and every copy after it,
then works only on that Lisa. A hard disk taken to another Lisa keeps its
documents, but its tools stop opening.

izlisa's Lisa has the serial number 12345678, and `-serial` gives it another.
This page installs LisaCalc on a Lisa numbered 00424242, then takes the
ProFile to a Lisa numbered 12345678, which refuses to open it, and back again.
`praminfo` shows what the Lisa writes on the disks along the way.

## What you need

- A ProFile with the Office System, as [Installing the Office
  System](installing.md) leaves it.
- **The LisaCalc diskette**, `682-0088-A_LisaCalc_3.0.dc42`, from
  [`Lisa_Office_System_3.1.7z`](https://bitsavers.org/bits/Apple/Lisa/office_3.x/Lisa_Office_System_3.1.7z).
  Work on a copy: the first copy of the tool changes the diskette for good.
- `praminfo`, which comes with izlisa's sources:
  `go run ./frontend/praminfo FILE`. See [Options](../options.md#what-a-parameter-memory-says).

## The serial number

The Lisa OS reads the serial number as eight digits and keeps it as a number,
its first three digits the high word and the last five the low word:
12345678 is `$007BB26E` and 00424242 is `$00045EB2`. `praminfo` shows both
forms, and `-serial` takes either:

```bash
izlisa -serial 00424242 ...
izlisa -serial '$00045EB2' ...
```

The number goes on the disks: in the header of each disk the Lisa formats,
with its copy of the parameter memory, and in the header of each protected
file. Other emulators have their own: LisaEm's is 00000000 unless set in its
preferences.

## The master diskette

The tool on the LisaCalc diskette, its file `{T3}obj`, is a protected
**master**: it opens on any Lisa, and no Lisa has copied it yet. The diskette
itself was made on Apple's Lisa 00100168.

```
$ go run ./frontend/praminfo 682-0088-A_LisaCalc_3.0.dc42
In the volume header of the diskette "AOS 3.0", block 28.
Formatted on the Lisa 00100168 ($000100A8).
...
  Protected against copying:
    {T3}obj          a master, not copied yet: its first copy ties it to the Lisa that makes it
```

## The first copy, on the Lisa 00424242

```bash
izlisa -serial 00424242 -profile profile.dc42 682-0088-A_LisaCalc_3.0.dc42
```

Install LisaCalc as [the budget in LisaCalc](lisacalc.md) does: open the
diskette, drag LisaCalc Paper to the Disk, then select LisaCalc, choose
Duplicate from the File/Print menu, and drag the duplicate to the Disk.

![The LisaCalc diskette](images/serial/diskette-window.png)

Before copying it, the Lisa asks: this is the moment the tool is tied to this
Lisa. **Click Copy.**

![The first copy](images/serial/first-copy.png)

The copy is on the Disk. Eject the diskette with Apple-E and switch the Lisa
off. Both disks have changed:

```
$ go run ./frontend/praminfo 682-0088-A_LisaCalc_3.0.dc42
  Protected against copying:
    {T3}obj          a master, tied to the Lisa 00424242 ($00045EB2): its copies open only there

$ go run ./frontend/praminfo profile.dc42
  Protected against copying:
    {T3}obj          opens only on the Lisa 00424242 ($00045EB2)
```

The master on the diskette now carries the number of the Lisa that copied it
first. It still opens anywhere, but every copy made from it, on any Lisa, is
for 00424242.

## On another Lisa

Start the same ProFile as izlisa starts by default, a Lisa numbered 12345678:

```bash
izlisa -profile profile.dc42
```

1. **Open the Disk and double-click LisaCalc Paper.** A sheet comes off the
   pad, as a document of its own.

   ![The Disk](images/serial/disk.png)

   ![A sheet torn off](images/serial/torn.png)

2. **Double-click the sheet.** The Office System will not start LisaCalc:

   ![Not licensed](images/serial/not-licensed.png)

   Click Cancel. The documents on the ProFile are all there; only the tool
   is refused.

## Back on its own Lisa

```bash
izlisa -serial 00424242 -profile profile.dc42
```

Open the Disk and double-click the same sheet: it opens.

![The sheet opens](images/serial/licensed.png)

## How it works

The header of each file on a Lisa disk has a serial number and two flags,
protected and master. The OS will open a protected file that is not a master
only on the Lisa whose number it carries; the Office System's Desktop Manager
does the rest:

| `praminfo` shows | What the Lisa does |
|---|---|
| nothing for the tool | not protected: it copies and opens anywhere, as LisaWrite 3.1 and LisaProject 3.1 |
| a master, not copied yet | the first copy asks, and writes this Lisa's number in the master |
| a master, tied to a Lisa | every copy is for that number, whatever Lisa makes it |
| opens only on the Lisa N | opens only on the Lisa N; elsewhere, "not licensed for use on this Lisa" |

A backup of a disk, made by the Lisa, drops the masters not copied yet and
turns the tied masters into plain copies, so a backup never carries a master
diskette's power.

## A hard disk from a real Lisa

An image of a ProFile from a real Lisa has its tools tied to that Lisa.
`praminfo` tells the number, and `-serial` gives it to izlisa:

```
$ go run ./frontend/praminfo lisa.image
  Protected against copying:
    {T3}obj          opens only on the Lisa 00123456 ($00015BA0)
...
$ izlisa -serial 00123456 -profile lisa.image
```

izlisa takes serial numbers whose first digit is 0 to 7. A disk made in LisaEm
with its default serial number should need `-serial 00000000`.

## More

- The Desktop Manager's side is in the Lisa sources, `APDM-DOC`,
  `DeflowerMasterTool`: the question, and the number written in the master.
  The OS's is in `fsui1`, which refuses to open a protected copy whose number
  is not the Lisa's.
- The OS reads the serial number with its routine `SERNUM`, from the ROM of
  the video circuit, at every start.
