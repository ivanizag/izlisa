package org.izaguirre.izlisa

import android.app.AlertDialog
import android.content.Intent
import android.os.Bundle
import android.widget.LinearLayout
import android.widget.ScrollView
import org.izaguirre.izlisa.bridge.Bridge

const val REPOSITORY = "https://github.com/ivanizag/izlisa"
const val ACTIVITIES = "$REPOSITORY/blob/main/doc/activities"

/**
 * The first screen: the Lisas there are, to start and to set up, and the disks
 * to put in them.
 */
class HomeActivity : DeskActivity() {
    private lateinit var page: Page
    private var showsDisks = false

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        showsDisks = savedInstanceState?.getBoolean("disks") ?: false
        page = Page(this, getString(R.string.app_name), null)
    }

    override fun onSaveInstanceState(outState: Bundle) {
        super.onSaveInstanceState(outState)
        outState.putBoolean("disks", showsDisks)
    }

    override fun onMachineChanged() {
        page.content.removeAllViews()
        page.content.show()
    }

    private fun LinearLayout.show() {
        fun tab(label: Int, disks: Boolean) = textButton(getString(label), showsDisks == disks) {
            showsDisks = disks
            onMachineChanged()
        }.apply { isSelected = showsDisks == disks }
        buttons(tab(R.string.lisas, false), tab(R.string.disks, true))
        if (showsDisks) showDisks() else showSetups()
    }

    // The Lisas

    private fun LinearLayout.showSetups() {
        val disks = Emulator.disks().associateBy { it.id }
        if (Emulator.setups.all.isEmpty()) {
            message(getString(R.string.no_lisas))
            buttons(textButton(getString(R.string.new_lisa), true) { newLisa() })
            return showAbout()
        }
        for (setup in Emulator.setups.all) card(topMargin = 16) {
            val isOn = Emulator.running?.id == setup.id
            val settings = iconButton(R.drawable.ic_settings, getString(R.string.settings_of, setup.name)) {
                startActivity(SetupActivity.intent(this@HomeActivity, setup))
            }
            row(setup.name, describe(setup, disks), R.drawable.ic_lisa, end = settings) { open(setup) }
            if (isOn) row(
                getString(
                    when {
                        Emulator.failure != null -> R.string.did_not_start
                        Emulator.isStarting -> R.string.starting
                        Emulator.isShuttingDown -> R.string.switching_off
                        else -> R.string.is_on
                    }
                ),
                Emulator.failure,
                isWarning = Emulator.failure != null,
                end = if (Emulator.machine == null || Emulator.isShuttingDown) null
                else textButton(getString(R.string.turn_off), false) { askToTurnOff() },
            ) { open(setup) }
            else if (Emulator.isAsleep(setup)) row(
                getString(R.string.is_asleep),
                end = textButton(getString(R.string.pull_plug), false) {
                    confirm(getString(R.string.pull_plug_question, setup.name), R.string.pull_plug_message, R.string.pull_plug) {
                        Emulator.forgetState(setup)
                    }
                },
            ) { open(setup) }
        }
        buttons(textButton(getString(R.string.new_lisa), false) { newLisa() })
        if (Emulator.setups.all.any { !Emulator.hasRom(it.model) }) note(getString(R.string.first_time))
        showAbout()
    }

    /** Offers a blank Lisa, and some that are ready to turn on. */
    private fun newLisa() {
        val list = LinearLayout(this).apply { orientation = LinearLayout.VERTICAL }
        val dialog = AlertDialog.Builder(this)
            .setTitle(R.string.new_lisa)
            .setView(ScrollView(this).apply { addView(list) })
            .setNegativeButton(R.string.cancel, null)
            .create()
        fun offer(title: Int, about: Int, icon: Int, action: () -> Unit) =
            list.row(getString(title), getString(about), icon) {
                dialog.dismiss()
                action()
            }
        offer(R.string.blank_lisa, R.string.blank_lisa_about, R.drawable.ic_lisa) { blankLisa(null) }
        list.heading(R.string.proposed)
        // It lines up with the rows, which have a margin of their own
        list.getChildAt(list.childCount - 1).setPadding(dp(16), dp(16), dp(16), dp(4))
        offer(R.string.begin_ready, R.string.begin_ready_about, R.drawable.ic_download, ::beginReady)
        offer(R.string.begin_install, R.string.begin_install_about, R.drawable.ic_download, ::beginInstalling)
        offer(R.string.begin_mac, R.string.begin_mac_about, R.drawable.ic_download, ::beginMac)
        dialog.show()
    }

    /**
     * Makes a Lisa and opens its settings, with a disk in it if there is one,
     * which may be only for the Macintosh XL.
     */
    private fun blankLisa(disk: Disk?) {
        val blank = newSetup(if (disk?.fits(Model.LISA25) == false) Model.XL else Model.LISA25)
        val setup = when {
            disk == null -> blank
            disk.isDiskette -> blank.copy(diskette = disk.id)
            else -> blank.copy(hardDisks = listOf(disk.id))
        }
        Emulator.setups.put(setup)
        // It is among the others when its settings are left
        showsDisks = false
        startActivity(SetupActivity.intent(this, setup))
    }

    private fun newSetup(model: Model) = Setup.new(Emulator.setups.freeName(model.label), model)

    // The proposed configurations: a Lisa does little without a system

    private fun begin(setup: Setup) {
        Emulator.setups.put(setup)
        onMachineChanged()
        open(setup)
    }

    /** Each has a hard disk of its own, even if there is another here already. */
    private fun beginReady() = download(software(Bridge.ReadyOffice)) { disks ->
        begin(newSetup(Model.LISA25).copy(hardDisks = disks.map { it.id }))
    }

    /**
     * With no hard disk its ROM has nothing to ask, and with the System after
     * MacWorks it gets to the Finder by itself.
     */
    private fun beginMac() = withDiskettes(software(Bridge.MacWorks)) { disks ->
        begin(newSetup(Model.XL).copy(diskette = disks[0].id, nextDiskette = disks[1].id))
    }

    private fun software(name: String) = Software.all.first { it.name == name }

    /** The disks of some software, in its order, if all are here. */
    private fun disksOf(software: Software): List<Disk>? {
        val here = Emulator.disks().associateBy { it.name }
        return software.disks.mapNotNull(here::get).takeIf { it.size == software.disks.size }
    }

    /** Downloads some diskettes, unless they are here. */
    private fun withDiskettes(software: Software, action: (List<Disk>) -> Unit) {
        val disks = disksOf(software)
        if (disks != null) action(disks) else download(software, action)
    }

    /** The boot ROM looks at the hard disk first, and has to be told. */
    private fun beginInstalling() {
        val software = software(Bridge.OfficeDiskettes)
        AlertDialog.Builder(this)
            .setTitle(R.string.begin_install)
            .setMessage(R.string.how_to_install)
            .setPositiveButton(if (disksOf(software) == null) R.string.download else R.string.begin) { _, _ ->
                withDiskettes(software) { diskettes ->
                    // They are in the order of the catalogue, and may have other names
                    val first = diskettes[software.disks.indexOf(Bridge.OfficeInstaller)]
                    Emulator.create("ProFile", 10 * 1024) { made ->
                        if (!isDestroyed && made.isNotEmpty()) {
                            begin(newSetup(Model.LISA25).copy(diskette = first.id, hardDisks = listOf(made[0].id)))
                        }
                    }
                }
            }
            .setNeutralButton(R.string.read_how) { _, _ -> browse("$ACTIVITIES/installing.md") }
            .setNegativeButton(R.string.cancel, null)
            .show()
    }

    /** What this is, and where there is more. */
    private fun LinearLayout.showAbout() {
        val pages = Emulator.printedJobs().sumOf { it.size }
        if (pages > 0) card(topMargin = 16) {
            row(
                getString(R.string.printed_pages), resources.getQuantityString(R.plurals.pages, pages, pages),
                R.drawable.ic_printer,
            ) { startActivity(Intent(this@HomeActivity, PagesActivity::class.java)) }
        }
        heading(R.string.about)
        card {
            row(getString(R.string.activities), getString(R.string.activities_about), R.drawable.ic_lisa) {
                browse("$ACTIVITIES/README.md")
            }
            row(getString(R.string.repository), getString(R.string.repository_about), R.drawable.ic_link) {
                browse(REPOSITORY)
            }
            row(getString(R.string.licences), getString(R.string.licences_row), R.drawable.ic_info) {
                startActivity(Intent(this@HomeActivity, LicencesActivity::class.java))
            }
        }
        val version = packageManager.getPackageInfo(packageName, 0).versionName
        note(getString(R.string.about_izlisa, version))
    }

    private fun describe(setup: Setup, disks: Map<String, Disk>): String {
        val machine = listOfNotNull(
            setup.model.label.takeIf { it != setup.name },
            memoryOf(setup.ramKb),
            getString(R.string.full_speed).takeIf { setup.isFullSpeed },
        ).joinToString(" · ")
        val names = (listOf(setup.diskette) + setup.hardDisks).mapNotNull { disks[it]?.name }
        return machine + "\n" + names.joinToString(", ").ifEmpty { getString(R.string.no_disks) }
    }

    // The disks

    private fun LinearLayout.showDisks() {
        buttons(
            textButton(getString(R.string.from_files), false) { addDisks {} },
            textButton(getString(R.string.new_disk), false) { newDisk(null) { onMachineChanged() } },
        )
        buttons(textButton(getString(R.string.download_software), false) {
            chooseSoftware(null, null) { onMachineChanged() }
        })
        val disks = Emulator.disks()
        for ((title, some) in listOf(
            R.string.diskettes to disks.filter { it.isDiskette },
            R.string.hard_disks to disks.filter { !it.isDiskette },
        )) {
            if (some.isEmpty()) continue
            heading(title)
            card {
                for (disk in some) {
                    val more = iconButton(R.drawable.ic_more, getString(R.string.actions_of, disk.name)) { showDisk(disk) }
                    row(disk.name, describe(disk), iconOf(disk), end = more) { showDisk(disk) }
                }
            }
        }
        note(getString(R.string.about_disks))
    }

    private fun describe(disk: Disk): String {
        val users = Emulator.setups.using(disk.id).joinToString(", ") { it.name }
        return disk.size + when {
            Emulator.isInUse(disk) -> " · " + getString(R.string.in_use_now)
            Emulator.asleepWith(disk).isNotEmpty() ->
                " · " + getString(R.string.in_use_asleep, Emulator.asleepWith(disk).joinToString(", ") { it.name })
            users.isNotEmpty() -> " · " + getString(R.string.used_by, users)
            else -> ""
        }
    }

    private fun showDisk(disk: Disk) {
        // The machine writes on its disks by the names it was given
        val busy = when {
            Emulator.isInUse(disk) -> R.string.in_use_explained
            Emulator.asleepWith(disk).isNotEmpty() -> R.string.asleep_explained
            else -> null
        }
        val software = Software.of(disk)
        val unknown = if (software == null) R.string.no_info else null
        val actions = listOf(
            Action(R.string.contents) { startActivity(ContentsActivity.intent(this, disk)) },
            Action(R.string.new_lisa_with) { blankLisa(disk) },
            Action(R.string.about_it, unknown) { software?.let { browse("$ACTIVITIES/${it.activity}.md") } },
            Action(R.string.info, unknown) { software?.let { showInfo(it, null, null) } },
            Action(R.string.rename, busy) { rename(disk) },
            Action(R.string.duplicate) { Emulator.duplicate(disk) { if (!isDestroyed) onMachineChanged() } },
            Action(R.string.export) { pickExport(disk) },
            Action(R.string.delete, busy) { askToDelete(disk) },
        )
        menu(disk.name, actions)
    }

    private fun rename(disk: Disk) = askForText(R.string.rename, disk.name) { name ->
        if (name.isEmpty()) return@askForText
        runCatching { Emulator.rename(disk, name) }.onFailure { onError(it.message.orEmpty()) }
        onMachineChanged()
    }

    private fun askToDelete(disk: Disk) = confirm(
        getString(R.string.delete_question, disk.name), R.string.delete_disk_message, R.string.delete,
    ) {
        Emulator.delete(disk)
        onMachineChanged()
    }
}

fun memoryOf(ramKb: Int) = if (ramKb % 1024 == 0) "${ramKb / 1024} MB" else "${ramKb}K"

/** The models, with what makes each different. */
fun chooseModel(activity: DeskActivity, current: Model?, chosen: (Model) -> Unit) {
    val list = LinearLayout(activity).apply { orientation = LinearLayout.VERTICAL }
    val dialog = AlertDialog.Builder(activity)
        .setTitle(R.string.model)
        .setView(ScrollView(activity).apply { addView(list) })
        .setNegativeButton(R.string.cancel, null)
        .create()
    for (model in Model.entries) list.row(
        model.label, activity.getString(model.about),
        if (model == current) R.drawable.ic_check else R.drawable.ic_lisa,
    ) {
        dialog.dismiss()
        chosen(model)
    }
    dialog.show()
}
