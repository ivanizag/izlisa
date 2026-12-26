package org.izaguirre.izlisa

import android.app.AlertDialog
import android.content.Context
import android.content.Intent
import android.os.Build
import android.os.Bundle
import android.widget.LinearLayout
import org.izaguirre.izlisa.bridge.Bridge

/**
 * Everything there is to choose about a Lisa. What is changed is kept as it is
 * changed, and used the next time it is turned on.
 */
class SetupActivity : DeskActivity() {
    private lateinit var page: Page
    private lateinit var id: String

    private val setup get() = Emulator.setups[id]
    private val isOn get() = Emulator.running?.id == id

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        id = intent.getStringExtra(EXTRA_ID).orEmpty()
        page = Page(this, setup?.name.orEmpty(), ::leave)
        // Going back asks whether to restart, however it is asked for
        if (Build.VERSION.SDK_INT >= 33) {
            onBackInvokedDispatcher.registerOnBackInvokedCallback(0, ::leave)
        }
    }

    @Deprecated("What there is before Android 13")
    override fun onBackPressed() = leave()

    /** What it was started with is not what it has now. */
    private fun waitsForRestart() =
        isOn && Emulator.running?.copy(name = "") != setup?.copy(name = "")

    private fun leave() {
        if (!waitsForRestart()) return finish()
        AlertDialog.Builder(this)
            .setTitle(R.string.restart_question)
            .setMessage(R.string.changed_message)
            .setPositiveButton(R.string.restart) { _, _ -> start() }
            .setNegativeButton(R.string.later) { _, _ -> finish() }
            .show()
    }

    /** Starts it, or goes back to it, with what has been changed. */
    private fun start() {
        val setup = setup ?: return
        if (isOn && waitsForRestart()) {
            Emulator.restart(isPlugPulled = Emulator.machine == null)
        }
        open(setup) { finish() }
    }

    private fun change(changed: Setup) {
        Emulator.setups.put(changed)
        onMachineChanged()
    }

    /** A name that only says the model goes on saying it. */
    private fun changeModel(setup: Setup, model: Model): Setup {
        val isOwnName = !Regex(Regex.escape(setup.model.label) + "( \\d+)?").matches(setup.name)
        val name = if (isOwnName || model == setup.model) setup.name else Emulator.setups.freeName(model.label)
        return setup.copy(model = model, name = name)
    }

    override fun onMachineChanged() {
        val setup = setup ?: return finish()
        page.title.text = setup.name
        page.content.removeAllViews()
        page.content.show(setup)
    }

    private fun LinearLayout.show(setup: Setup) {
        val model = setup.model
        val isAsleep = Emulator.isAsleep(setup)

        buttons(textButton(
            getString(
                when {
                    isAsleep -> R.string.go_back_to_it
                    !isOn || Emulator.machine == null -> R.string.start
                    waitsForRestart() -> R.string.restart_to_use
                    else -> R.string.go_back_to_it
                }
            ), true
        ) { this@SetupActivity.start() })
        if (isAsleep) note(getString(R.string.about_asleep))

        heading(R.string.the_machine)
        card {
            row(getString(R.string.name), setup.name) {
                askForText(R.string.name, setup.name) {
                    if (it.isNotEmpty()) change(setup.copy(name = it))
                }
            }
            row(getString(R.string.model), model.label) {
                chooseModel(this@SetupActivity, model) { change(changeModel(setup, it)) }
            }
            row(getString(R.string.memory), memoryOf(setup.ramKb)) {
                choose(R.string.memory, memories.map { it to memoryOf(it) }, setup.ramKb) {
                    change(setup.copy(ramKb = it))
                }
            }
            val keyboard = keyboards.firstOrNull { it.first == setup.keyboard } ?: keyboards[0]
            row(getString(R.string.keyboard), getString(keyboard.second)) {
                choose(R.string.keyboard, keyboards.map { it.first to getString(it.second) }, setup.keyboard) {
                    change(setup.copy(keyboard = it))
                }
            }
        }

        showDisks(setup)

        heading(R.string.how_it_runs)
        card {
            switchRow(R.string.full_speed, R.string.full_speed_about, setup.isFullSpeed) {
                change(setup.copy(isFullSpeed = it))
            }
            switchRow(R.string.printer, R.string.printer_about, setup.printer) {
                change(setup.copy(printer = it))
            }
            row(
                getString(R.string.serial),
                setup.serial.ifEmpty { getString(R.string.serial_default) },
            ) {
                askForText(R.string.serial, setup.serial, R.string.serial_about) { serial ->
                    runCatching { Bridge.checkSerial(serial) }
                        .onSuccess { change(setup.copy(serial = serial)) }
                        .onFailure { onError(it.message.orEmpty()) }
                }
            }
        }

        heading(R.string.rom)
        card {
            val hasRom = Emulator.hasRom(model)
            row(
                getString(if (model == Model.XL) R.string.rom_3a else R.string.rom_h),
                getString(if (hasRom) R.string.rom_here else R.string.rom_to_download),
            ) {
                val actions = listOf(
                    Action(R.string.rom_file) { pickRom(model) },
                    Action(R.string.rom_forget, if (hasRom) null else R.string.rom_to_download) {
                        runCatching { Emulator.forgetRom(model) }.onFailure { onError(it.message.orEmpty()) }
                        onMachineChanged()
                    },
                )
                menu(getString(R.string.rom), actions)
            }
        }

        heading(R.string.this_lisa)
        card {
            row(getString(R.string.duplicate), getString(R.string.duplicate_about)) {
                val copy = setup.copy(
                    id = Setup.new("", model).id, name = Emulator.setups.freeName(setup.name)
                )
                Emulator.setups.put(copy)
                startActivity(intent(this@SetupActivity, copy))
                finish()
            }
            row(
                getString(R.string.pram), getString(R.string.pram_about),
            ) { startActivity(PramActivity.intent(this@SetupActivity, setup)) }
            row(
                getString(R.string.delete),
                getString(if (isOn) R.string.turn_off_first else R.string.delete_setup_about), isEnabled = !isOn,
            ) {
                confirm(
                    getString(R.string.delete_question, setup.name), R.string.delete_setup_message, R.string.delete,
                ) {
                    Emulator.pram(setup).delete()
                    Emulator.forgetState(setup)
                    Emulator.setups.remove(setup)
                    finish()
                }
            }
        }
    }

    // The disks

    private fun LinearLayout.showDisks(setup: Setup) {
        val disks = Emulator.disks().associateBy { it.id }
        val model = setup.model

        heading(R.string.disks)
        card {
            val inDrive = disks[setup.diskette]
            val isMissing = setup.diskette.isNotEmpty() && inDrive == null
            row(
                getString(R.string.drive),
                when {
                    isMissing -> getString(R.string.disk_missing)
                    inDrive == null -> getString(R.string.empty)
                    !inDrive.fits(model) -> getString(R.string.only_for_xl, inDrive.name)
                    else -> inDrive.name
                },
                R.drawable.ic_disks,
                isWarning = isMissing || inDrive?.fits(model) == false,
            ) {
                if (setup.diskette.isEmpty()) fillDrive(setup)
                else menu(inDrive?.name ?: setup.diskette, listOf(
                    Action(R.string.change_diskette) { fillDrive(setup) },
                    Action(R.string.take_out) { change(setup.copy(diskette = "", nextDiskette = "")) },
                ))
            }
            if (setup.diskette.isNotEmpty()) row(
                getString(R.string.next_diskette),
                disks[setup.nextDiskette]?.name ?: getString(R.string.next_diskette_about),
                R.drawable.ic_disks,
            ) {
                if (setup.nextDiskette.isEmpty()) fillNext(setup)
                else menu(disks[setup.nextDiskette]?.name ?: setup.nextDiskette, listOf(
                    Action(R.string.change_diskette) { fillNext(setup) },
                    Action(R.string.take_out) { change(setup.copy(nextDiskette = "")) },
                ))
            }
            for ((at, file) in setup.hardDisks.withIndex()) {
                val disk = disks[file]
                val place = if (at == 0) getString(model.ownDisk) else getString(R.string.on_card, (at + 1) / 2)
                row(
                    disk?.name ?: file,
                    if (disk == null) getString(R.string.disk_missing) else "$place · ${disk.size}",
                    R.drawable.ic_hard_disk,
                    isWarning = disk == null,
                ) { showHardDisk(setup, file, disk?.name ?: file) }
            }
            val hasRoom = setup.hardDisks.size < Setup.MAX_HARD_DISKS
            row(
                getString(R.string.add_hard_disk),
                if (hasRoom) null else getString(R.string.no_room_for_disks),
                R.drawable.ic_add,
                isEnabled = hasRoom,
            ) {
                chooseDisk(
                    R.string.add_hard_disk, false, model,
                    { if (it.id in setup.hardDisks) R.string.connected else null },
                    ::putElsewhere,
                ) {
                    change(setup.copy(hardDisks = setup.hardDisks + it.id))
                }
            }
        }
        note(getString(if (model.isMac) R.string.about_startup_xl else R.string.about_startup))
    }

    private fun fillDrive(setup: Setup) = chooseDisk(
        R.string.drive, true, setup.model,
        { if (it.id == setup.diskette) R.string.in_drive else null },
        ::putElsewhere,
    ) { change(setup.copy(diskette = it.id)) }

    /** Puts what was downloaded from the list of another place in its own. */
    private fun putElsewhere(disks: List<Disk>) {
        val setup = setup ?: return
        val first = disks[0]
        val changed = when {
            first.isDiskette && setup.diskette.isEmpty() -> setup.copy(diskette = first.id)
            !first.isDiskette && setup.hardDisks.size < Setup.MAX_HARD_DISKS ->
                setup.copy(hardDisks = setup.hardDisks + first.id)
            else -> return onMessage(getString(R.string.added_others))
        }
        change(changed)
        onMessage(getString(if (first.isDiskette) R.string.put_in_drive else R.string.put_as_hard_disk, first.name))
    }

    private fun fillNext(setup: Setup) = chooseDisk(
        R.string.next_diskette, true, setup.model,
        { if (it.id == setup.diskette || it.id == setup.nextDiskette) R.string.in_drive else null },
    ) { change(setup.copy(nextDiskette = it.id)) }

    private fun showHardDisk(setup: Setup, file: String, name: String) {
        val isFirst = file == setup.hardDisks.first()
        val actions = listOf(
            Action(R.string.start_from_it, if (isFirst) R.string.is_first else null) {
                change(setup.copy(hardDisks = listOf(file) + (setup.hardDisks - file)))
            },
            Action(R.string.take_off) { change(setup.copy(hardDisks = setup.hardDisks - file)) },
        )
        menu(name, actions)
    }

    companion object {
        private const val EXTRA_ID = "setup"

        fun intent(context: Context, setup: Setup): Intent =
            Intent(context, SetupActivity::class.java).putExtra(EXTRA_ID, setup.id)
    }
}
