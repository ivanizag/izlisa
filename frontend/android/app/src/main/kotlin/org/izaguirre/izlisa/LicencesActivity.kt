package org.izaguirre.izlisa

import android.app.AlertDialog
import android.os.Bundle
import org.izaguirre.izlisa.bridge.Bridge
import org.json.JSONArray

/** The licences of the libraries there are in the application. */
class LicencesActivity : DeskActivity() {
    private lateinit var page: Page

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        page = Page(this, getString(R.string.licences), ::finish)
        val list = JSONArray(Bridge.licences())
        page.content.note(getString(R.string.licences_about))
        page.content.card(topMargin = 16) {
            for (i in 0 until list.length()) {
                val licence = list.getJSONObject(i)
                val name = licence.getString("Name")
                row(name) { show(name, licence.getString("Source"), licence.getString("Text")) }
            }
        }
    }

    override fun onMachineChanged() {}

    private fun show(name: String, source: String, text: String) {
        AlertDialog.Builder(this)
            .setTitle(name)
            .setMessage(text)
            .setPositiveButton(R.string.close, null)
            .setNeutralButton(R.string.source) { _, _ -> browse(source) }
            .show()
    }
}
