package izlisa

import "time"

/*
copsClock is the real time clock of the keyboard COPS, with its timer. See the
Lisa Hardware Manual, 2.5.4.

It keeps the year, 0 to 15, and the time in the year to the tenth of a second,
from a day 1 to 365 or 366. It counts the time of the machine, its cycles,
and starts from the time of the host when the machine is made.

The command 0010 spmm sets its modes. mm: 00 stops the clock and the timer,
01 stops the timer only, 10 makes the timer interrupt when it runs out, with
the reset code $FC, and 11 makes it power the system on, which is not
emulated. While s is set the clock is in set mode: the commands 0001 nnnn
write nibbles over aaaaa y ddd hh mm ss t, from the first, as many as are
sent, and clearing s loads them. aaaaa is the timer in seconds and y the year,
in binary; the rest are decimal digits. LisaTest sets the clock to all zeros,
stopped, reads it back, and sets it again to the time it read.
*/
type copsClock struct {
	// year and tenths are the clock at the cycle at; it has moved on since
	// if it runs
	year    int
	tenths  int64
	at      uint64
	running bool

	// timerMode is the mm of the modes. timerEnd is when the timer runs
	// out while it runs, timerSeconds what it holds when it doesn't.
	timerMode    uint8
	timerEnd     uint64
	timerSeconds int64
	timerFired   bool

	setting bool
	nibbles [clockNibbles]uint8
	next    int
}

const (
	clockNibbles = 16

	tenthsPerMinute = 600
	tenthsPerHour   = 60 * tenthsPerMinute
	tenthsPerDay    = 24 * tenthsPerHour

	clockStopped   = 0
	timerStopped   = 1
	timerInterrupt = 2

	// The reset code of the timer running out
	copsTimer = 0xfc

	// clockBaseYear is the year the 0 of the year nibble stands for when the
	// clock starts from the host's time. Apple's software counts from 1980,
	// so it can only show 1980 to 1995; from 2020, the host's date is right
	// for software patched to count from 2020, and its leap years fall as
	// from 1980
	clockBaseYear = 2020
)

/*
newCopsClock starts the clock at a time of the host, running and with its
timer stopped, its year counted from clockBaseYear.
*/
func newCopsClock(now time.Time) copsClock {
	return copsClock{
		year: (now.Year() - clockBaseYear) & 0xf,
		tenths: int64(now.YearDay())*tenthsPerDay +
			int64(now.Hour())*tenthsPerHour + int64(now.Minute())*tenthsPerMinute +
			int64(now.Second())*10 + int64(now.Nanosecond()/100_000_000),
		running:   true,
		timerMode: timerStopped,
	}
}

func daysInYear(year int) int64 {
	if (clockBaseYear+year)%4 == 0 {
		return 366
	}
	return 365
}

/*
now is the clock at a cycle: the year and the tenths. At midnight the day
goes on, and past the last day of the year it is the day 1 of the next one,
even from a day the year doesn't have: LisaTest checks that the day 366 of the
year 15 goes to the day 1 of the year 0.
*/
func (k *copsClock) now(cycles uint64) (int, int64) {
	if !k.running || cycles <= k.at {
		return k.year, k.tenths
	}
	return clockAfter(k.year, k.tenths, int64((cycles-k.at)*10/CPUClockHz))
}

// advance moves the clock on by some tenths, if it runs
func (k *copsClock) advance(tenths int64, cycles uint64) {
	if k.running {
		k.year, k.tenths = k.now(cycles)
		k.at = cycles
		k.year, k.tenths = clockAfter(k.year, k.tenths, tenths)
	}
}

// clockAfter is what a clock says some tenths later
func clockAfter(year int, tenths int64, later int64) (int, int64) {
	day, time := tenths/tenthsPerDay, tenths%tenthsPerDay
	time += later
	days := time / tenthsPerDay
	time %= tenthsPerDay
	for days > 0 {
		left := max(daysInYear(year)-day, 0)
		if days <= left {
			day += days
			break
		}
		days -= left + 1
		day = 1
		year = (year + 1) & 0xf
	}
	return year, day*tenthsPerDay + time
}

// timerLeft is what the timer holds at a cycle, in seconds
func (k *copsClock) timerLeft(cycles uint64) int64 {
	if k.timerMode < timerInterrupt {
		return k.timerSeconds
	}
	if cycles >= k.timerEnd {
		return 0
	}
	return int64((k.timerEnd - cycles) / CPUClockHz)
}

// modes is the command 0010 spmm, without the p bit
func (k *copsClock) modes(cmd uint8, cycles uint64) {
	setting := cmd&0x08 != 0
	mode := cmd & 0x03

	// What the clock and the timer hold now, from here on
	k.year, k.tenths = k.now(cycles)
	k.at = cycles
	k.timerSeconds = k.timerLeft(cycles)

	if setting && !k.setting {
		k.nibbles = k.digits()
		k.next = 0
	} else if !setting && k.setting {
		k.load()
	}
	k.setting = setting

	k.running = mode != clockStopped
	k.timerMode = mode
	if mode >= timerInterrupt {
		k.timerEnd = cycles + uint64(k.timerSeconds)*CPUClockHz
		k.timerFired = false
	}
}

// nibble is the command 0001 nnnn, in set mode
func (k *copsClock) nibble(n uint8) {
	if !k.setting || k.next >= clockNibbles {
		return
	}
	k.nibbles[k.next] = n & 0xf
	k.next++
}

// digits are aaaaa y ddd hh mm ss t of what the clock and the timer hold
func (k *copsClock) digits() [clockNibbles]uint8 {
	var d [clockNibbles]uint8
	timer := k.timerSeconds
	for i := 4; i >= 0; i-- {
		d[i] = uint8(timer & 0xf)
		timer >>= 4
	}
	d[5] = uint8(k.year)
	day := k.tenths / tenthsPerDay
	rest := k.tenths % tenthsPerDay
	hour, minute := rest/tenthsPerHour, rest%tenthsPerHour/tenthsPerMinute
	second, tenth := rest%tenthsPerMinute/10, rest%10
	for i, v := range []int64{
		day / 100, day / 10 % 10, day % 10,
		hour / 10, hour % 10, minute / 10, minute % 10,
		second / 10, second % 10, tenth,
	} {
		d[6+i] = uint8(v)
	}
	return d
}

// load takes the nibbles written in set mode
func (k *copsClock) load() {
	d := k.nibbles
	k.timerSeconds = 0
	for _, n := range d[:5] {
		k.timerSeconds = k.timerSeconds<<4 | int64(n)
	}
	k.year = int(d[5])
	decimal := func(digits ...uint8) int64 {
		v := int64(0)
		for _, n := range digits {
			v = v*10 + int64(n)
		}
		return v
	}
	k.tenths = decimal(d[6], d[7], d[8])*tenthsPerDay +
		decimal(d[9], d[10])*tenthsPerHour + decimal(d[11], d[12])*tenthsPerMinute +
		decimal(d[13], d[14])*10 + int64(d[15])
}

// read is the clock as the COPS sends it: 80 Ey dd dh hm ms st
func (k *copsClock) read(cycles uint64) []uint8 {
	saved := *k
	k.year, k.tenths = k.now(cycles)
	d := k.digits()
	*k = saved
	out := []uint8{copsReset, 0xe0 | d[5]}
	for i := 6; i < clockNibbles; i += 2 {
		out = append(out, d[i]<<4|d[i+1])
	}
	return out
}

// timerRanOut tells once when the timer runs out, if it is to interrupt
func (k *copsClock) timerRanOut(cycles uint64) bool {
	if k.timerMode != timerInterrupt || k.timerFired || cycles < k.timerEnd {
		return false
	}
	k.timerFired = true
	return true
}
