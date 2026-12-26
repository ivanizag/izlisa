package org.izaguirre.izlisa

import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.widget.LinearLayout
import org.izaguirre.izlisa.bridge.Bridge
import org.json.JSONArray
import org.json.JSONObject

/** What a Lisa remembers when it is off, and the way to blank it. */
class PramActivity : DeskActivity() {
    private lateinit var page: Page

    private val setup get() = Emulator.setups[intent.getStringExtra(EXTRA_ID).orEmpty()]

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        page = Page(this, getString(R.string.pram), ::finish)
    }

    override fun onMachineChanged() {
        val setup = setup ?: return finish()
        page.content.removeAllViews()
        page.content.show(setup)
    }

    private fun LinearLayout.show(setup: Setup) {
        val isOn = Emulator.running?.id == setup.id
        val isAsleep = Emulator.isAsleep(setup)
        val memory = runCatching { JSONObject(Bridge.parameterMemory(Emulator.pram(setup).path)) }
        val state = memory.getOrNull()?.getString("State")

        note(setup.name + ". " + when (state) {
            "valid" -> getString(if (isOn || isAsleep) R.string.pram_as_left else R.string.pram_valid)
            "blank" -> getString(R.string.pram_blank)
            "ignored" -> getString(R.string.pram_ignored)
            else -> memory.exceptionOrNull()?.message.orEmpty()
        })
        memory.onSuccess {
            showAll(R.string.pram_settings, it.getJSONArray("Settings"))
            showAll(R.string.pram_devices, it.getJSONArray("Devices"))
        }

        val whyNot = when {
            isOn || isAsleep -> R.string.turn_off_first
            state == "blank" -> R.string.pram_is_blank
            else -> null
        }
        card(topMargin = 24) {
            addView(rowView(
                getString(R.string.pram_reset), getString(whyNot ?: R.string.pram_reset_about),
                isEnabled = whyNot == null,
            ) {
                confirm(getString(R.string.pram_reset_question, setup.name), R.string.pram_reset_message, R.string.pram_reset) {
                    // It may have been turned on with the question there
                    if (Emulator.running?.id != setup.id) Emulator.pram(setup).delete()
                    onMachineChanged()
                }
            })
        }
    }

    private fun LinearLayout.showAll(title: Int, settings: JSONArray) {
        if (settings.length() == 0) return
        heading(title)
        card {
            for (i in 0 until settings.length()) {
                val setting = settings.getJSONObject(i)
                addView(rowView(setting.getString("Name"), setting.getString("Value")))
            }
        }
    }

    companion object {
        private const val EXTRA_ID = "id"

        fun intent(context: Context, setup: Setup): Intent =
            Intent(context, PramActivity::class.java).putExtra(EXTRA_ID, setup.id)
    }
}
