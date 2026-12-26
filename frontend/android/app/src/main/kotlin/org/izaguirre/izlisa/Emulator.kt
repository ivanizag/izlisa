package org.izaguirre.izlisa

import android.app.Application
import android.content.Context
import android.net.Uri
import android.os.Handler
import android.os.Looper
import android.provider.OpenableColumns
import android.util.Log
import org.izaguirre.izlisa.bridge.Bridge
import org.izaguirre.izlisa.bridge.Machine
import java.io.File
import java.util.TimeZone
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.Executors

/** A disk image of the application's own, that the Lisa writes to. */
data class Disk(val file: File, val isDiskette: Boolean, val isMac: Boolean, val sizeKb: Long) {
    /** What it goes by in the setups. */
    val id: String get() = file.name

    val name: String get() = file.nameWithoutExtension

    val size: String get() = sizeOf(sizeKb)

    fun fits(model: Model) = model.isMac || !isMac
}

/** The hard disks are of a little less than 5 and 10 MB, and go by those. */
fun sizeOf(sizeKb: Long) = if (sizeKb < 1024) "${sizeKb}K" else "${(sizeKb + 512) / 1024} MB"

/**
 * The machine and its disks, which outlive the activity: Android makes one of
 * those again when it likes, and a Lisa would not survive it.
 *
 * Everything here is called on the main thread. What takes long is done on
 * one of its own and comes back to it.
 */
object Emulator {
    interface Listener {
        /** The machine has started, stopped or failed to start. */
        fun onMachineChanged()

        /** Something to tell the user in passing. */
        fun onMessage(text: String)

        /** Something went wrong, and there may be a lot to say about it. */
        fun onError(text: String)
    }

    var machine: Machine? = null
        private set
    var isStarting = false
        private set

    /** The Lisa that is on, or on its way, or that did not start. */
    var running: Setup? = null
        private set

    /** Why the machine did not start, until it is told to try again. */
    var failure: String? = null
        private set

    /** Whether the Lisa goes as fast as the telephone can. */
    var isFullSpeed = false
        set(value) {
            field = value
            machine?.setFullSpeed(value)
        }

    /** What to do once the Lisa has switched itself off, if it was told to. */
    private var onceOff: (() -> Unit)? = null
    val isShuttingDown get() = onceOff != null

    /**
     * The screen that is told. Android starts the ones below for a moment, as
     * when the telephone is turned, so the one before is told again after them.
     */
    private var listener: Listener? = null
    private val listeners = mutableListOf<Listener>()

    fun listen(to: Listener) {
        listeners -= to
        listeners += to
        listener = to
    }

    /** With none left, the last one still hears of what goes wrong. */
    fun leave(it: Listener) {
        listeners -= it
        if (listener !== it) return
        val before = listeners.lastOrNull() ?: return
        listener = before
        before.onMachineChanged()
    }

    fun forget(it: Listener) {
        leave(it)
        if (listener === it) listener = null
    }

    private lateinit var app: Application
    private lateinit var folder: File
    private lateinit var library: File
    private lateinit var printed: File
    lateinit var setups: Setups
        private set

    private lateinit var pages: PrintedPages
    private var sound: Sound? = null
    private var isVisible = false

    private val main = Handler(Looper.getMainLooper())
    private val worker = Executors.newSingleThreadExecutor()
    private val settings
        get() = app.getSharedPreferences("settings", Context.MODE_PRIVATE)!!

    /** Gets ready, once, however many activities there come to be. */
    fun setUp(context: Context) {
        if (::app.isInitialized) return
        app = context.applicationContext as Application
        folder = app.filesDir
        library = File(folder, "disks").apply { mkdirs() }
        setups = Setups(settings)
        // What an import that was cut short left
        incoming().deleteRecursively()
        // And a disk that was being written: the one before is still there
        listOf(library, folder).flatMap { it.listFiles().orEmpty().toList() }.filter { it.extension == "part" }.forEach { it.delete() }
        Bridge.setUp(folder.path, TimeZone.getDefault().id)

        printed = File(folder, "pages").apply { mkdirs() }
        pages = PrintedPages(app, folder, printed) {
            main.post { listener?.onMessage(app.getString(R.string.printed_page)) }
        }
        pages.startWatching()
    }

    // The settings

    var isTrackpad: Boolean
        get() = settings.getBoolean("trackpad", false)
        set(value) = settings.edit().putBoolean("trackpad", value).apply()

    var isKeyboardShown: Boolean
        get() = settings.getBoolean("keyboard", true)
        set(value) = settings.edit().putBoolean("keyboard", value).apply()

    // The machine

    fun start(setup: Setup) {
        if (machine != null || isStarting) return
        isStarting = true
        running = setup
        failure = null
        listener?.onMachineChanged()

        val files = disks().associateBy { it.id }
        val bridged = Bridge.newSetup().apply {
            model = setup.model.option
            ramKb = setup.ramKb.toLong()
            diskette = files[setup.diskette]?.file?.path.orEmpty()
            nextDiskette = files[setup.nextDiskette]?.file?.path.orEmpty()
            hardDisks = setup.hardDisks.mapNotNull { files[it]?.file?.path }.joinToString("\n")
            printer = setup.printer
            keyboard = setup.keyboard
            serial = setup.serial
            pramFile = setup.pramFile
            stateFile = setup.stateFile
        }

        worker.execute {
            val result = runCatching { bridged.start() }
            main.post {
                isStarting = false
                machine = result.getOrNull()
                // The disks are known by their names, not by where they are kept
                failure = result.exceptionOrNull()
                    ?.let { it.message ?: it.toString() }?.replace("${library.path}/", "")
                isFullSpeed = setup.isFullSpeed
                machine?.setFullSpeed(isFullSpeed)
                // The application may have left the screen meanwhile
                if (isVisible) resume() else suspend()
                listener?.onMachineChanged()
                machine?.startNote()?.takeIf { it.isNotEmpty() }?.let {
                    listener?.onError(app.getString(R.string.started_afresh, it))
                }
            }
        }
    }

    /**
     * It was on when the application ended, and goes on from there when it is
     * opened.
     */
    fun isAsleep(setup: Setup) = running?.id != setup.id && File(folder, setup.stateFile).exists()

    /** The disks a Lisa has, or will have when it is started or goes on. */
    private fun disksOf(setup: Setup): Set<String> {
        val own = (setup.hardDisks + setup.diskette + setup.nextDiskette).filter { it.isNotEmpty() }.toSet()
        val on = machine
        return when {
            running?.id == setup.id && on != null ->
                (running!!.hardDisks + running!!.nextDiskette + File(on.diskette()).name)
                    .filter { it.isNotEmpty() }.toSet()
            isAsleep(setup) -> settings.getStringSet(heldBy(setup), null) ?: own
            else -> own
        }
    }

    /** The diskette in the drive may be another than the one of its settings. */
    private fun heldBy(setup: Setup) = "held_${setup.id}"

    /** Whether the one that is on has a disk of this other. */
    fun sharesWithRunning(setup: Setup) =
        running?.let { it.id != setup.id && disksOf(it).any(disksOf(setup)::contains) } == true

    /**
     * The ones asleep that have a disk of this one. They could not go on once
     * it has written there: it is not the disk they know.
     */
    fun asleepWithDisksOf(setup: Setup): List<Setup> {
        val disks = disksOf(setup)
        return setups.all.filter { it.id != setup.id && isAsleep(it) && disksOf(it).any(disks::contains) }
    }

    fun asleepWith(disk: Disk) = setups.all.filter { isAsleep(it) && disk.id in disksOf(it) }

    /**
     * Leaves the one that is on where it is, for another to be on. It says
     * whether it could: if not, it is still on.
     */
    fun putAside(): Boolean {
        val on = machine ?: return false
        if (isStarting || isShuttingDown) return false
        suspend()
        try {
            on.putAside()
        } catch (e: Exception) {
            Log.e("izlisa", "it could not be put aside", e)
            listener?.onError(e.message ?: e.toString())
            return false
        }
        machine = null
        running = null
        failure = null
        listener?.onMachineChanged()
        return true
    }

    /** The parameter memory of one that is on is in it: the file is as it was left. */
    fun pram(setup: Setup) = File(folder, setup.pramFile)

    /** Pulls the plug of one that is asleep. */
    fun forgetState(setup: Setup) {
        File(folder, setup.stateFile).delete()
        settings.edit().remove(heldBy(setup)).apply()
        listener?.onMachineChanged()
    }

    /** What has been printed, the last first, and the pages of each in order. */
    fun printedJobs(): List<List<File>> {
        val jobs = mutableListOf<MutableList<File>>()
        for (page in printed.listFiles().orEmpty().sortedBy { it.name }) {
            val before = jobs.lastOrNull()?.last()
            if (before != null && page.lastModified() - before.lastModified() < SAME_JOB_MS) {
                jobs.last() += page
            } else {
                jobs += mutableListOf(page)
            }
        }
        return jobs.reversed()
    }

    /** What goes between two pages of a job, at the pace of an ImageWriter. */
    private const val SAME_JOB_MS = 3 * 60_000L

    /** Pulls the plug, or takes notice that it did not start. */
    fun stop() {
        if (isStarting) return
        val then = onceOff
        turnOff()
        // It may be on again before anybody looks
        then?.invoke()
        listener?.onMachineChanged()
    }

    /**
     * Presses the power switch, and calls back once the system has saved its
     * work and switched off. It goes on with the application out of sight.
     */
    fun shutDown(done: () -> Unit = {}) {
        val on = machine
        if (on == null) {
            stop()
            return done()
        }
        onceOff = done
        on.resume()
        on.shutDown()
        listener?.onMachineChanged()
        main.postDelayed(object : Runnable {
            override fun run() {
                if (machine !== on) return
                if (on.switchedOff()) return stop()
                if (on.isShuttingDown) {
                    main.postDelayed(this, 100)
                    return
                }
                // It may be asking something before, or have no system to do it
                onceOff = null
                listener?.onMachineChanged()
                listener?.onError(app.getString(R.string.stays_on))
            }
        }, 100)
    }

    private fun turnOff() {
        sound?.stop()
        sound = null
        val stopping = machine
        machine = null
        running = null
        failure = null
        onceOff = null
        runCatching { stopping?.stop() }.onFailure {
            Log.e("izlisa", "the disks could not be written", it)
            listener?.onError(it.message ?: it.toString())
        }
    }

    /** Turns it on again, with the setup as it is by now, once it is off. */
    fun restart(isPlugPulled: Boolean) {
        val setup = running?.let { setups[it.id] } ?: return
        if (isStarting) return
        if (isPlugPulled) {
            turnOff()
            start(setup)
        } else {
            shutDown { start(setup) }
        }
    }

    fun hasRom(model: Model) = Bridge.hasROM(model.option)

    fun forgetRom(model: Model) = Bridge.forgetROM(model.option)

    fun onVisible() {
        isVisible = true
        resume()
    }

    fun onHidden() {
        isVisible = false
        suspend()
    }

    private fun resume() {
        val running = machine ?: return
        running.resume()
        if (sound == null) sound = Sound(running).apply { start() }
    }

    private fun suspend() {
        if (isShuttingDown) return
        sound?.stop()
        sound = null
        try {
            val on = machine ?: return
            running?.let { settings.edit().putStringSet(heldBy(it), disksOf(it)).apply() }
            on.suspend()
        } catch (e: Exception) {
            Log.e("izlisa", "the disks could not be written", e)
            listener?.onError(e.message ?: e.toString())
        }
    }

    // The disks

    fun disks(): List<Disk> = library.listFiles().orEmpty()
        .mapNotNull(::read)
        .sortedWith(compareBy(naturalOrder) { it.name })

    /** What was read of each file, by its path, as long as it is as it was. */
    private val known = ConcurrentHashMap<String, Pair<Pair<Long, Long>, Disk?>>()

    /** Reads what a file is, which means going through all of it. */
    private fun read(file: File): Disk? {
        val state = file.lastModified() to file.length()
        known[file.path]?.let { (then, disk) -> if (then == state) return disk }
        val disk = runCatching { Bridge.readDisk(file.path) }.getOrNull()
            ?.let { Disk(file, it.isDiskette, it.isMac, it.sizeKb) }
        known[file.path] = state to disk
        return disk
    }

    /** Whether the machine that is on has it, and so can not lose it. */
    fun isInUse(disk: Disk) = machine?.uses(disk.file.path) == true ||
        isStarting && running?.let { disk.id == it.diskette || disk.id == it.nextDiskette || disk.id in it.hardDisks } == true

    fun delete(disk: Disk) {
        disk.file.delete()
        setups.renameDisk(disk.id, null)
    }

    fun rename(disk: Disk, name: String) {
        setups.renameDisk(disk.id, Bridge.renameDisk(disk.file.path, name))
    }

    fun create(name: String, sizeKb: Int, done: (List<Disk>) -> Unit) = addDisks(done) {
        Bridge.createDisk(library.path, name, sizeKb.toLong())
    }

    /** Fetches software of the catalogue, on disks that are the user's from then on. */
    fun download(software: Software, done: (List<Disk>) -> Unit) = addDisks(done) {
        Bridge.downloadSoftware(software.name, library.path)
    }

    /** Copies a disk, which goes on as a disk of its own. */
    fun duplicate(disk: Disk, done: (List<Disk>) -> Unit) = addDisks(done) {
        val extension = disk.file.extension
        val copy = generateSequence(2) { it + 1 }
            .map { File(library, "${disk.name} $it.$extension") }
            .first { !it.exists() }
        withItStill(disk) { disk.file.copyTo(copy) }
        copy.name
    }

    /**
     * Copies files of the user in, unpacking the archives among them. The
     * machine writes on its disks as it runs, which a document of another
     * application does not allow, so they are copies and are exported back.
     */
    fun import(documents: List<Uri>, done: (List<Disk>) -> Unit) = addDisks(done) {
        documents.joinToString("\n") { document ->
            val copy = File(incoming().apply { mkdirs() }, nameOf(document))
            try {
                app.contentResolver.openInputStream(document)!!.use { from ->
                    copy.outputStream().use { from.copyTo(it) }
                }
                Bridge.importDisks(copy.path, library.path)
            } finally {
                copy.delete()
            }
        }
    }

    /** Runs what makes disks, whose names it returns one to a line. */
    private fun addDisks(done: (List<Disk>) -> Unit, work: () -> String) {
        var added = emptyList<Disk>()
        inTheBackground({ done(added) }) {
            added = work().lines().filter { it.isNotEmpty() }.mapNotNull { read(File(library, it)) }
        }
    }

    /** Copies a disk out, and calls back if it could. */
    fun export(disk: Disk, document: Uri, done: () -> Unit) = inTheBackground({ if (it) done() }) {
        withItStill(disk) {
            // Whatever was in the document is replaced, not written over
            app.contentResolver.openOutputStream(document, "wt")!!.use { to ->
                disk.file.inputStream().use { it.copyTo(to) }
            }
        }
    }

    /**
     * Reads a disk with the machine stopped and everything written back, if it
     * has it, so that what is read is all of a piece.
     */
    private fun withItStill(disk: Disk, read: () -> Unit) {
        val held = machine?.takeIf { it.uses(disk.file.path) }
        held?.suspend()
        try {
            read()
        } finally {
            main.post { if (isVisible && held != null && held === machine) held.resume() }
        }
    }

    fun importRom(model: Model, document: Uri, done: () -> Unit) {
        inTheBackground({ done() }) {
            val copy = File(incoming().apply { mkdirs() }, "rom")
            try {
                app.contentResolver.openInputStream(document)!!.use { from ->
                    copy.outputStream().use { from.copyTo(it) }
                }
                Bridge.importROM(copy.path, model.option)
            } finally {
                copy.delete()
            }
        }
    }

    private fun incoming() = File(app.cacheDir, "incoming")

    private fun nameOf(document: Uri): String {
        val name = app.contentResolver
            .query(document, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)
            ?.use { if (it.moveToFirst()) it.getString(0) else null }
        // Another application gives the name, which is not to lead elsewhere
        return File(name ?: "disk").name.ifEmpty { "disk" }.let { if (it == "..") "disk" else it }
    }

    /** Does something with files, says what went wrong, and calls back. */
    private fun inTheBackground(done: (isDone: Boolean) -> Unit, work: () -> Unit) {
        worker.execute {
            val result = runCatching(work)
            main.post {
                result.exceptionOrNull()?.let {
                    Log.w("izlisa", it)
                    listener?.onError(it.message ?: it.toString())
                }
                done(result.isSuccess)
            }
        }
    }
}

/** As people order names: the 10 goes after the 9. */
private val naturalOrder = Comparator<String> { a, b ->
    fun parts(name: String) = Regex("\\d+|\\D+").findAll(name.lowercase()).map { it.value }.toList()
    val left = parts(a)
    val right = parts(b)
    for ((x, y) in left.zip(right)) {
        val m = x.toBigIntegerOrNull()
        val n = y.toBigIntegerOrNull()
        val order = if (m != null && n != null) m.compareTo(n) else x.compareTo(y)
        if (order != 0) return@Comparator order
    }
    left.size - right.size
}
