# A schedule in LisaProject

[Back to the activities](README.md)

The commands are for the command line: see [what to do in the desktop and
Android applications](README.md#with-the-desktop-and-the-android-applications).

LisaProject planned projects: each task is a box with who does it and in how
many days, and lines between the boxes say which task waits for which.
LisaProject works out from them when each task starts and ends, and redraws
them on a calendar. Few personal computers had anything like it in 1983.

## What you need

A ProFile with the Office System and LisaProject, installed from
`682-0092-B_LisaProject_3.1.dc42` as [LisaWrite is](lisawrite.md#installing-lisawrite).

```bash
izlisa -profile profile.dc42
```

## The schedule

1. **Open the Disk and double-click LisaProject Paper**, then the sheet torn
   off it. A new project has a title, a start and an end.

   ![A new project](images/lisaproject/blank.png)

2. **Double-click Title and type `Brochure`.**

3. **Drag a box between the start and the end.** It is a task: **type
   `Design`, Tab, `Ann`, Tab, `5` and Tab**, its name, who does it and in how
   many days.

   ![A task](images/lisaproject/task.png)

4. **Draw a second task to its right**: `Build`, by `Bob`, in `10` days.

5. **Link them in order**: drag from the middle of the start to the middle of
   Design, from Design to Build, and from Build to the end.

   ![The schedule](images/lisaproject/schedule.png)

6. **Choose Task from the Chart menu.** The tasks as bars on a calendar:
   Build starts when Design ends.

   ![The Chart menu](images/lisaproject/chart-menu.png)

   ![The tasks](images/lisaproject/tasks.png)

   Each chart has a title of its own, which is why this one is still
   *Title*. The calendar starts on the first Monday of 1984, the default of a
   new project; *Set Scheduled Dates* in the Customize menu changes it.
