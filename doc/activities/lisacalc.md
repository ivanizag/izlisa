# A budget in LisaCalc, drawn by LisaGraph

[Back to the activities](README.md)

The commands are for the command line: see [what to do in the desktop and
Android applications](README.md#with-the-desktop-and-the-android-applications).

LisaCalc was the spreadsheet of the Office System, and LisaGraph made charts
of figures. What made the Lisa different was that its tools shared the
Clipboard: figures copied from a spreadsheet went into a chart as they were.
This page installs both, makes a small budget and draws it.

## What you need

- A ProFile with the Office System, as [Installing the Office
  System](installing.md) leaves it.
- **The LisaCalc and LisaGraph diskettes**, `682-0088-A_LisaCalc_3.0.dc42`
  and `682-0090-A_LisaGraph_3.0.dc42`, from
  [`Lisa_Office_System_3.1.7z`](https://bitsavers.org/bits/Apple/Lisa/office_3.x/Lisa_Office_System_3.1.7z).

```bash
izlisa -profile profile.dc42 682-0088-A_LisaCalc_3.0.dc42
```

## Installing LisaCalc and LisaGraph

Each tool installs as [LisaWrite does](lisawrite.md): open its diskette, drag
its stationery pad to the Disk, duplicate the tool and drag the duplicate to
the Disk.

![The LisaCalc diskette](images/lisacalc/diskette-window.png)

![Duplicate](images/lisacalc/duplicate.png)

LisaCalc, unlike LisaWrite 3.1, is copy protected. The first copy of the tool
ties it to the Lisa that makes it, by its serial number: the copy, and all the
copies after it, only run on that Lisa. **Click Copy.**

![The first copy](images/lisacalc/first-copy.png)

Eject the diskette with Apple-E, drop `682-0090-A_LisaGraph_3.0.dc42` on the
window, and install LisaGraph the same way.

## The budget

1. **Open the Disk and double-click LisaCalc Paper**, then the sheet torn off
   it.

   ![The Disk](images/lisacalc/disk.png)

   ![A blank sheet](images/lisacalc/sheet.png)

2. **Click the cell A1 and type the budget**: a label, Tab, a figure,
   Return, which goes to the start of the next row:

   | | |
   |---|---|
   | Rent | 1200 |
   | Food | 450 |
   | Travel | 150 |
   | Fun | 200 |

3. **Type `Total` and Tab, then press Apple-M**, which goes to the Formula
   line above, and **type `Sum(B1:B4)`**.

   ![The formula](images/lisacalc/formula.png)

   **Press Return.** The total is worked out, and worked out again whenever
   a figure changes.

   ![The budget](images/lisacalc/budget.png)

4. **Drag from Rent to the 200**, selecting the labels and the figures, and
   **press Apple-C** to copy them. **Choose Set Aside from File/Print**.

   ![Copied](images/lisacalc/copied.png)

## The graph

1. **Open the Disk and double-click LisaGraph Paper**, then the sheet torn
   off it. A LisaGraph sheet is a table of figures on the left and the chart
   on the right.

   ![A blank graph](images/lisacalc/graph-paper.png)

2. **Click the first cell of the table and press Apple-V.** The figures of
   the budget come in, and the chart draws them.

   ![Bars](images/lisacalc/bars.png)

3. **Choose Pie from the Graph menu.**

   ![The Graph menu](images/lisacalc/graph-menu.png)

   ![A pie](images/lisacalc/pie.png)
