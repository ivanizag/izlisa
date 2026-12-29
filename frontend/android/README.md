# izlisa for Android

izlisa on Android: the same machine as on a computer, in an application with
its own screen, keyboard and list of disks. It needs Android 11 or newer and a
64 bit processor.

## Installing it

Download `izlisa-android.apk` from the
[releases](https://github.com/ivanizag/izlisa/releases) with the telephone, and
open it. It is not in Google Play, so Android asks to allow the browser to
install applications the first time, and may ask whether you trust it. A later
release is installed over the one there, and keeps your Lisas and disks;
uninstalling it deletes them, so export before the disks you want to keep.

## The Lisas

The application opens on the list of your Lisas. *New Lisa* adds one:

- *Blank Lisa* has no disks, and opens its settings to choose everything.
- The *proposed configurations* are turned on at once:
  - *The Office System, ready to use* downloads a hard disk with it installed,
    for a Lisa 2/5.
  - *Install the Office System* downloads its diskettes, for a Lisa 2/5 with
    a blank hard disk and the first of them, to
    [install it](../../doc/activities/installing.md) as its owner did in 1984.
  - *A Macintosh XL with MacWorks* downloads its two diskettes and starts up to
    the Finder.

**Tap a Lisa to turn it on**; the button at its right opens
its settings. They are to the application what the
[command line options](../../doc/options.md) are on a computer, and each Lisa
keeps its own:

| | |
|---|---|
| Name, model and memory | a Lisa 2/5, a Lisa 2/10 or a Macintosh XL, with 512K to 2 MB |
| Keyboard | the one of each country |
| Diskette drive | the diskette that is in when it is turned on, and the next, which goes in when that one is ejected |
| Hard disks | up to five. The first is the ProFile of the 2/5 or the Widget of the others, and the rest are ProFiles on cards |
| Full speed | as fast as the telephone can, instead of the real speed |
| Printer | an ImageWriter on the serial port B, whose pages are saved as pictures |
| Serial number | for the tools that are protected to one Lisa |
| ROM | downloaded the first time it is needed, or taken from a file of yours |

What you change is saved as you change it. If that Lisa is on, it is used when
it restarts, and the application offers to do that as you leave.

One Lisa runs at a time, but several can be started: opening another leaves the
one before where it was. Two that share a disk can not both be, for only one can
have it, and the application asks what to do.

Leaving the application, or going back to the list, stops a Lisa where it is, and it goes on when you return, **even if Android has
ended the application meanwhile**, or the telephone has been off: the list says
*Where you left it*. That holds while nothing of it changes. With other
settings, with a disk written by another Lisa, or after updating the application
to a version with another machine inside, it starts afresh, as after pulling the
plug, and says why. Its clock is put forward by the time it has been stopped.

## The disks

The other half of the first screen is *Disks*, with all there are and the Lisa
each is in. There are three ways to have more:

- *Download software…* has the disks of the
  [activities](../../doc/activities/README.md). The button at the end of each
  says where it comes from, what it is and how big, with a link to its activity.
- *Add from Files* takes disk images from the telephone, or zip and 7z archives
  with some in them. What is added is **a copy**, that the Lisa writes to; your
  file is never touched.
- *New disk* makes a blank one, a diskette or a hard disk, that the Lisa asks
  to initialize.

Tap a disk to see what is on it, on the Desktop and in system files, as
[lisainfo](../../doc/activities/lisainfo.md) lists them, make a Lisa with it,
read what to do with it, duplicate it,
rename it, delete it, or *Export a copy…*, which takes it out with everything
saved on it. A disk in use can not be renamed nor deleted. Deleting the
application deletes its disks.

## With the Lisa on

**Touch the screen and the Lisa points there, with the button down.** Pull a
menu down and let go on the line you want, drag an icon, tap twice to open one.
Fingers are wide and telephones are small, so there is another way: with the
trackpad button on the finger pushes the pointer from wherever it is, a tap
clicks, and a tap followed by a drag drags.

**Two fingers** make the screen larger, up to five times, and move it.

The mouse of the Lisa only says how much it moves, so the application looks in
the memory of the Lisa for where the pointer is, and moves the mouse until it
gets there. It knows where to look in the boot ROM, the Office System, the
Workshop, LisaTest and MacWorks. On any other the finger pushes the pointer, as
on a trackpad.

The buttons are, in order:

| | |
|---|---|
| Disks | what is in the drive, to insert a diskette, and the hard disks |
| Keyboard | show or hide the keyboard. It is lit while it is shown |
| Paste | types the text of the clipboard of Android on the Lisa. Again, to stop |
| Trackpad | the touch as a trackpad, as above. It is lit while it is on |
| Fast forward | full speed for as long as it is held |
| Turn off | asks first, as below |
| More | full speed until it is chosen again, [copying from the Clipboard of the Lisa](../../doc/controls.md), a screenshot, the settings, the printed pages, restarting, and the list of Lisas |

The Lisa ejects its diskettes itself: select the icon and press Apple-E. Hard
disks are changed in the settings, with the Lisa off.

*Turn off*, in the question it asks, presses the power switch, for the Office System to save its work, and
the Lisa turns off when it has. *Pull the plug* stops it at once, for when there
is no system to do it.

Shift, Option and the Apple key can be held as you type with another finger, or
tapped, and then stay down for the next key; the keys show what they type with
them. The keypad is there when the telephone is on its side. A keyboard plugged
in works too, with the keys paired as [on a computer](../../doc/controls.md).

The lights on the bottom left are the disks in use: green for the diskette, red
for the hard disks. Screenshots and printed pages go to *Pictures/izlisa*. *Printed pages*, in the
menu and on the first screen, has them by jobs, to send the ones you choose as
one PDF, which is also left in *Download/izlisa*.

## The startup disk

A Lisa remembers in its parameter memory the disk to start from, and the
diskettes of the Office System and the disk with EhBASIC come from Lisas that
started from a card. On a computer the next start stops with error 90, until it
is changed in Preferences. The application sees that the card is not there and
blanks the parameter memory before starting, as with a flat battery: the Lisa
starts from its first hard disk, and the system puts back its copy of the
Preferences.

*Parameter memory*, in the settings of a Lisa, shows what it remembers: the
startup disk, the contrast, the volume, the delays and the devices configured.
*Reset* blanks it, with the Lisa off. The Office System puts back the copy on its
startup disk all the same, so what is wrong in there is changed in Preferences.

## Building it

You need [Go](https://go.dev/dl/), in the version of [go.mod](go.mod) or newer,
a JDK of version 17 or newer, and the Android SDK, with its licences accepted, in
`ANDROID_HOME`. The first build downloads the rest: Gradle, and the platform,
the build tools and the NDK of the SDK if they are not there. In this folder:

```bash
./gradlew assembleDebug
adb install app/build/outputs/apk/debug/app-debug.apk
```

- [`frontend/shared/bridge`](../shared/bridge) is the Go side, with no Android in it: the
  emulator with the few types that can cross to Kotlin, the disks and the list of
  software. gomobile makes a library of it as part of the build. The
  [application for the desktop](../lisafyne) uses it too. In the root of the
  repository, `go test ./frontend/shared/bridge` tests it, with a session of the Office
  System if the disks of the activities are in `build/cache`, and the downloads
  with `IZLISA_DOWNLOADS=1`.
- `app` is the application, in Kotlin with nothing but what comes with Android.
- `about` has the licences of the libraries in the application, which it shows.
  Run `go generate ./about` when they change.

This folder is a Go module of its own, so that what gomobile needs is not among
what izlisa needs.

## The key of the releases

Android installs a version over another only if both are signed with the same key,
so there is one for all the releases, which is in no repository. It is made once:

```bash
keytool -genkeypair -keystore izlisa.p12 -storetype PKCS12 -alias izlisa \
  -keyalg RSA -keysize 4096 -validity 20000 -dname "CN=izlisa"
```

The workflow of the releases takes it from two secrets of the repository on
GitHub, `ANDROID_KEYSTORE`, the file in base64, and `ANDROID_KEYSTORE_PASSWORD`.
Without them the releases go without the APK.
To sign one by hand:

```bash
IZLISA_KEYSTORE=/path/to/izlisa.p12 IZLISA_KEYSTORE_PASSWORD=... \
  ./gradlew assembleRelease -PreleaseVersion=0.6.0
```
