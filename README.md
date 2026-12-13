# izlisa

An Apple Lisa 2 emulator written in Go, built on
[iz68000](https://github.com/ivanizag/iz68000) and sharing components with
[izmac](https://github.com/ivanizag/izmac).

Work in progress: see [the plan](doc/plan.md).

```
go run ./frontend/headless -frames 120 -png screen.png
```

The boot ROM revision H is downloaded from bitsavers the first time.
