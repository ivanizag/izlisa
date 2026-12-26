package org.izaguirre.izlisa

import android.annotation.SuppressLint
import android.app.AlertDialog
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.content.res.ColorStateList
import android.content.res.Configuration
import android.graphics.Bitmap
import android.graphics.Color
import android.os.Bundle
import android.view.Gravity
import android.view.KeyEvent
import android.view.MotionEvent
import android.view.View
import android.view.ViewGroup
import android.view.ViewGroup.LayoutParams.MATCH_PARENT
import android.view.WindowInsets
import android.view.WindowInsetsController
import android.widget.FrameLayout
import android.widget.ImageButton
import android.widget.LinearLayout
import android.widget.PopupMenu
import android.widget.ScrollView
import android.widget.TextView
import java.io.File
import java.time.LocalDateTime
import java.time.format.DateTimeFormatter

/**
 * A Lisa that is on: its screen, its keyboard, and a bar for what is
 * about the emulator rather than about the machine.
 */
class MachineActivity : DeskActivity() {
    private lateinit var root: FrameLayout
    private lateinit var screen: ScreenView
    private lateinit var keyboard: KeyboardView
    private lateinit var notice: TextView
    private lateinit var more: View
    private lateinit var keyboardButton: ImageButton
    private lateinit var trackpad: ImageButton
    private lateinit var fastForward: ImageButton

    private lateinit var pasteButton: ImageButton

    /** It runs at full speed for as long as the button is down. */
    private var isHurried = false

    private var failureDialog: AlertDialog? = null

    /** The disks, while they are shown. */
    private var drives: AlertDialog? = null

    /** This screen is black, and what opens over it is dark whatever the telephone is. */
    override fun attachBaseContext(base: Context) {
        super.attachBaseContext(base)
        applyOverrideConfiguration(Configuration().apply {
            uiMode = Configuration.UI_MODE_NIGHT_YES
            // Left as it is: there is a default here that would override it
            fontScale = 0f
        })
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        screen = ScreenView(this).apply {
            isTrackpad = Emulator.isTrackpad
            onFrame = ::onFrame
        }
        keyboard = KeyboardView(this)
        notice = TextView(this).apply {
            setTextColor(Color.LTGRAY)
            gravity = Gravity.CENTER
            setPadding(dp(32), dp(32), dp(32), dp(32))
        }
        root = FrameLayout(this).apply {
            setBackgroundColor(Color.BLACK)
            setOnApplyWindowInsetsListener { view, insets ->
                val taken = insets.getInsets(
                    WindowInsets.Type.systemBars() or WindowInsets.Type.displayCutout()
                )
                view.setPadding(taken.left, taken.top, taken.right, taken.bottom)
                WindowInsets.CONSUMED
            }
        }
        setContentView(root)
        arrange()

        // The one that is on, if there is one, is the one to show
        if (Emulator.running == null) {
            Emulator.setups[intent.getStringExtra(EXTRA_ID)]?.let(Emulator::start)
        }
    }

    override fun onStart() {
        super.onStart()
        Emulator.onVisible()
    }

    override fun onStop() {
        letGo()
        Emulator.onHidden()
        super.onStop()
    }

    override fun onConfigurationChanged(newConfig: Configuration) {
        super.onConfigurationChanged(newConfig)
        letGo()
        arrange()
    }

    private fun letGo() {
        stopHurrying()
        screen.letGo()
        keyboard.letGo()
        for (name in keysDown) Emulator.machine?.putKey(name, false)
        keysDown.clear()
    }

    // The layout

    /**
     * Upright, the bar is above the screen and the keyboard below. On its
     * side the bar goes to the left, where the screen leaves room anyway, and
     * the bars of the system are put away.
     */
    private fun arrange() {
        val isUpright = resources.configuration.orientation != Configuration.ORIENTATION_LANDSCAPE
        for (view in listOf(screen, keyboard, notice)) (view.parent as? ViewGroup)?.removeView(view)
        root.removeAllViews()

        val display = FrameLayout(this).apply {
            addView(screen, FrameLayout.LayoutParams(MATCH_PARENT, MATCH_PARENT))
            addView(notice, FrameLayout.LayoutParams(MATCH_PARENT, MATCH_PARENT))
        }
        val desk = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            addView(display, LinearLayout.LayoutParams(MATCH_PARENT, 0, 1f))
            addView(keyboard, LinearLayout.LayoutParams(MATCH_PARENT, dp(if (isUpright) 260 else 170)))
        }
        val whole = LinearLayout(this).apply {
            orientation = if (isUpright) LinearLayout.VERTICAL else LinearLayout.HORIZONTAL
            addView(bar(isUpright))
            addView(
                desk,
                if (isUpright) LinearLayout.LayoutParams(MATCH_PARENT, 0, 1f)
                else LinearLayout.LayoutParams(0, MATCH_PARENT, 1f),
            )
        }
        root.addView(whole, FrameLayout.LayoutParams(MATCH_PARENT, MATCH_PARENT))

        root.windowInsetsController?.apply {
            systemBarsBehavior = WindowInsetsController.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
            if (isUpright) show(WindowInsets.Type.systemBars()) else hide(WindowInsets.Type.systemBars())
        }
        root.requestApplyInsets()
    }

    private fun bar(isUpright: Boolean) = LinearLayout(this).apply {
        orientation = if (isUpright) LinearLayout.HORIZONTAL else LinearLayout.VERTICAL
        gravity = if (isUpright) Gravity.END else Gravity.TOP
        layoutParams = if (isUpright) LinearLayout.LayoutParams(MATCH_PARENT, dp(48))
        else LinearLayout.LayoutParams(dp(48), MATCH_PARENT)

        addView(button(R.drawable.ic_disks, R.string.disks) { showDrives() })
        keyboardButton = button(R.drawable.ic_keyboard, R.string.keyboard) { toggleKeyboard() }
        addView(keyboardButton)
        showKeyboard()
        pasteButton = button(R.drawable.ic_paste, R.string.paste) { paste() }
        addView(pasteButton)
        trackpad = button(R.drawable.ic_trackpad, R.string.trackpad) { toggleTrackpad() }
        addView(trackpad)
        showTrackpad()
        fastForward = button(R.drawable.ic_fast_forward, R.string.fast_forward) {}.apply { holdToRun() }
        addView(fastForward)
        addView(button(R.drawable.ic_power, R.string.turn_off) { askToTurnOff() })
        more = button(R.drawable.ic_more, R.string.more) { showMore() }
        addView(more)
    }

    private fun button(icon: Int, label: Int, action: () -> Unit) = ImageButton(this).apply {
        setImageResource(icon)
        contentDescription = getString(label)
        tooltipText = getString(label)
        setBackgroundResource(android.R.drawable.list_selector_background)
        layoutParams = LinearLayout.LayoutParams(dp(48), dp(48))
        // The keys of a keyboard plugged in are the machine's
        isFocusable = false
        setOnClickListener { action() }
    }

    private fun toggleTrackpad() {
        Emulator.isTrackpad = !Emulator.isTrackpad
        screen.letGo()
        screen.isTrackpad = Emulator.isTrackpad
        showTrackpad()
    }

    /** The button is lit while the touch is a trackpad. */
    private fun showTrackpad() {
        trackpad.isSelected = Emulator.isTrackpad
        trackpad.light(Emulator.isTrackpad)
    }

    private fun ImageButton.light(isOn: Boolean) {
        imageTintList = if (isOn) ColorStateList.valueOf(getColor(R.color.accent)) else null
    }

    @SuppressLint("ClickableViewAccessibility")
    private fun ImageButton.holdToRun() = setOnTouchListener { _, event ->
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> hurry()
            MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> stopHurrying()
        }
        true
    }

    private fun hurry() {
        if (Emulator.isFullSpeed) return
        isHurried = true
        Emulator.isFullSpeed = true
        fastForward.light(true)
    }

    private fun stopHurrying() {
        if (isHurried) Emulator.isFullSpeed = false
        isHurried = false
        fastForward.light(false)
    }

    /** The button is lit while the keyboard is on the screen. */
    private fun showKeyboard() {
        keyboard.visibility = if (Emulator.isKeyboardShown) View.VISIBLE else View.GONE
        keyboardButton.isSelected = Emulator.isKeyboardShown
        keyboardButton.light(Emulator.isKeyboardShown)
    }

    private fun toggleKeyboard() {
        Emulator.isKeyboardShown = !Emulator.isKeyboardShown
        keyboard.letGo()
        showKeyboard()
    }

    // The machine

    override fun onMachineChanged() {
        val setup = Emulator.running
        if (setup == null) {
            // It has been turned off
            screen.machine = null
            keyboard.machine = null
            finish()
            return
        }

        val machine = Emulator.machine
        if (screen.machine !== machine) {
            screen.machine = machine
            keyboard.machine = machine
            drives?.dismiss()
        }
        // Dimmed while the system saves its work
        screen.alpha = if (Emulator.isShuttingDown) 0.4f else 1f
        notice.visibility = if (machine == null || Emulator.isShuttingDown) View.VISIBLE else View.GONE
        notice.setText(
            when {
                Emulator.isShuttingDown -> R.string.switching_off
                !Emulator.isStarting -> R.string.did_not_start
                Emulator.hasRom(setup.model) -> R.string.starting
                else -> R.string.starting_first
            }
        )

        failureDialog?.dismiss()
        failureDialog = Emulator.failure?.let {
            AlertDialog.Builder(this)
                .setTitle(R.string.did_not_start)
                .setMessage(it)
                .setPositiveButton(R.string.try_again) { _, _ -> Emulator.restart(isPlugPulled = true) }
                .setNeutralButton(R.string.settings) { _, _ -> openSettings() }
                .setNegativeButton(R.string.close) { _, _ -> Emulator.stop() }
                .setOnCancelListener { Emulator.stop() }
                .show()
        }
    }

    private fun openSettings() {
        Emulator.running?.let { startActivity(SetupActivity.intent(this, it)) }
    }

    private fun onFrame() {
        // There is no faster to go with full speed chosen on the menu
        val canHurry = isHurried || !Emulator.isFullSpeed
        if (fastForward.isEnabled != canHurry) {
            fastForward.isEnabled = canHurry
            fastForward.alpha = if (canHurry) 1f else DISABLED
        }
        val machine = Emulator.machine ?: return
        val isPasting = machine.pasteLeft() > 0
        if (pasteButton.isSelected != isPasting) {
            pasteButton.isSelected = isPasting
            pasteButton.light(isPasting)
        }

        // Switching it off on the Lisa leaves its screen, as it closes the
        // window of the other frontend
        if (!Emulator.isShuttingDown && machine.switchedOff()) Emulator.stop()
    }

    private fun clipboard() = getSystemService(ClipboardManager::class.java)

    /**
     * Types the text of the clipboard on the Lisa, or stops doing it. It is
     * asked for and never done by itself: Android tells the user every time an
     * application looks at the clipboard.
     */
    private fun paste() {
        val machine = Emulator.machine ?: return
        if (machine.pasteLeft() > 0) return machine.stopPaste()
        val text = clipboard().primaryClip?.takeIf { it.itemCount > 0 }
            ?.getItemAt(0)?.coerceToText(this)?.toString().orEmpty()
        if (text.isEmpty()) return onMessage(getString(R.string.nothing_to_paste))
        // A key that is held would change what is typed
        keyboard.machine = null
        keyboard.machine = machine
        val missing = machine.paste(text)
        if (missing.isNotEmpty()) onMessage(getString(R.string.paste_missing, missing))
    }

    /** Takes the text of the Clipboard of the Office System. */
    private fun copy() {
        val machine = Emulator.machine ?: return
        runCatching { machine.copy() }
            .onSuccess {
                clipboard().setPrimaryClip(ClipData.newPlainText(getString(R.string.app_name), it))
                onMessage(resources.getQuantityString(R.plurals.copied, it.length, it.length))
            }
            .onFailure { onError(it.message ?: it.toString()) }
    }

    // A keyboard plugged in

    private val keysDown = mutableSetOf<String>()

    override fun dispatchKeyEvent(event: KeyEvent): Boolean {
        val name = hostKeys[event.keyCode]
        val machine = Emulator.machine
        if (name == null || machine == null) return super.dispatchKeyEvent(event)

        // The Lisa repeats a key that is held by itself
        if (name == "AlphaLock") {
            if (event.action == KeyEvent.ACTION_DOWN && event.repeatCount == 0) keyboard.toggleAlphaLock()
            return true
        }
        if (event.action == KeyEvent.ACTION_DOWN && event.repeatCount == 0) {
            keysDown += name
            machine.putKey(name, true)
        } else if (event.action == KeyEvent.ACTION_UP && keysDown.remove(name)) {
            machine.putKey(name, false)
            keyboard.typedElsewhere(name)
        }
        return true
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        // What is held is let go somewhere else, and would not be seen
        if (!hasFocus) letGo()
    }

    // The menu

    private fun showMore() {
        val menu = PopupMenu(this, more)
        fun add(title: Int, action: () -> Unit) =
            menu.menu.add(title).setOnMenuItemClickListener { action(); true }

        add(R.string.full_speed) { Emulator.isFullSpeed = !Emulator.isFullSpeed }
            .setCheckable(true).setChecked(Emulator.isFullSpeed)
        add(R.string.copy) { copy() }
        add(R.string.screenshot) { saveScreenshot() }
        add(R.string.settings) { openSettings() }
        if (Emulator.printedJobs().isNotEmpty()) add(R.string.printed_pages) {
            startActivity(Intent(this, PagesActivity::class.java))
        }
        add(R.string.restart) { askToRestart() }
        add(R.string.all_lisas) { finish() }
        menu.show()
    }

    private fun askToRestart() {
        AlertDialog.Builder(this)
            .setTitle(R.string.restart_question)
            .setMessage(R.string.restart_message)
            .setPositiveButton(R.string.restart) { _, _ -> Emulator.restart(isPlugPulled = false) }
            .setNeutralButton(R.string.pull_plug) { _, _ -> Emulator.restart(isPlugPulled = true) }
            .setNegativeButton(R.string.cancel, null)
            .show()
    }

    private fun saveScreenshot() {
        val picture = screen.bitmap ?: return
        val now = LocalDateTime.now().format(DateTimeFormatter.ofPattern("yyyyMMdd-HHmmss"))
        val saved = runCatching {
            savePicture(this, "izlisa_$now.png") { picture.compress(Bitmap.CompressFormat.PNG, 100, it) }
        }
        onMessage(saved.exceptionOrNull()?.toString() ?: getString(R.string.saved_picture))
    }

    // The drives

    /**
     * The drive as it is, to put a diskette in, and the hard disks, which can
     * only be looked at until it is turned off.
     */
    private fun showDrives() {
        if (Emulator.machine == null) return
        val list = LinearLayout(this).apply { orientation = LinearLayout.VERTICAL }
        val dialog = AlertDialog.Builder(this)
            .setTitle(R.string.disks)
            .setView(ScrollView(this).apply { addView(list) })
            .setPositiveButton(R.string.close, null)
            .create()

        // The Lisa ejects its diskette when it likes
        var shown: String? = null
        val refresh = object : Runnable {
            override fun run() {
                val inDrive = Emulator.machine?.diskette() ?: return
                if (inDrive != shown) {
                    shown = inDrive
                    list.removeAllViews()
                    list.showDrive(inDrive, dialog)
                }
                list.postDelayed(this, 300)
            }
        }
        dialog.setOnDismissListener {
            list.removeCallbacks(refresh)
            drives = null
        }
        drives = dialog
        dialog.show()
        refresh.run()
    }

    private fun LinearLayout.showDrive(inDrive: String, dialog: AlertDialog) {
        val disks = Emulator.disks()
        val isEmpty = inDrive.isEmpty()
        val insert: () -> Unit = {
            dialog.dismiss()
            Emulator.running?.let { on ->
                chooseDisk(R.string.insert, true, on.model, {
                    when {
                        it.file.path == Emulator.machine?.diskette() -> R.string.in_drive
                        Emulator.asleepWith(it).isNotEmpty() -> R.string.asleep_explained
                        else -> null
                    }
                }, chosen = ::insert)
            }
        }
        row(
            getString(R.string.drive),
            if (isEmpty) getString(R.string.empty) else File(inDrive).nameWithoutExtension,
            R.drawable.ic_disks,
            end = if (isEmpty) textButton(getString(R.string.insert), false, insert) else null,
            action = insert.takeIf { isEmpty },
        )
        for (disk in disks) if (!disk.isDiskette && Emulator.isInUse(disk)) {
            row(disk.name, getString(R.string.hard_disk_on, disk.size), R.drawable.ic_hard_disk)
        }
        note(getString(if (Emulator.running?.model?.isMac == true) R.string.about_eject_xl else R.string.about_eject))
        // The note is made for a page, which has margins of its own
        getChildAt(childCount - 1).setPadding(dp(24), dp(8), dp(24), dp(8))
    }

    private fun insert(disk: Disk) {
        runCatching { Emulator.machine?.insert(disk.file.path) }
            .onSuccess { onMessage(getString(R.string.inserted, disk.name)) }
            .onFailure { onError(it.message ?: it.toString()) }
    }

    companion object {
        private const val EXTRA_ID = "setup"

        /** Shows a Lisa, over its settings if they were opened from it. */
        fun intent(context: Context, setup: Setup): Intent =
            Intent(context, MachineActivity::class.java)
                .putExtra(EXTRA_ID, setup.id)
                .addFlags(Intent.FLAG_ACTIVITY_CLEAR_TOP or Intent.FLAG_ACTIVITY_SINGLE_TOP)
    }
}
