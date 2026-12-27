package org.izaguirre.izlisa

import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.widget.LinearLayout
import org.izaguirre.izlisa.bridge.Bridge
import org.json.JSONArray
import org.json.JSONObject
import java.io.File

/** What is on a disk: on the Desktop, and the system files that store it. */
class ContentsActivity : DeskActivity() {
    private lateinit var page: Page
    private val file by lazy { File(intent.getStringExtra(EXTRA_FILE).orEmpty()) }
    private val contents by lazy { runCatching { JSONObject(Bridge.diskContents(file.path)) } }
    private var showsFiles = false

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        showsFiles = savedInstanceState?.getBoolean("files") ?: false
        page = Page(this, file.nameWithoutExtension, ::finish)
    }

    override fun onSaveInstanceState(outState: Bundle) {
        super.onSaveInstanceState(outState)
        outState.putBoolean("files", showsFiles)
    }

    override fun onMachineChanged() {
        page.content.removeAllViews()
        contents.onSuccess { page.content.show(it) }
            .onFailure { page.content.note(it.message.orEmpty().replaceFirstChar(Char::uppercase)) }
    }

    private fun LinearLayout.show(disk: JSONObject) {
        val name = disk.getString("name")
        // The blocks are of 512 bytes
        val space = getString(R.string.space, disk.getLong("free") / 2, disk.getLong("blocks") / 2)
        note(if (name.isEmpty()) space else getString(R.string.on_the_desktop, name) + "\n" + space)

        val icons = disk.getJSONArray("icons")
        val files = disk.getJSONArray("files")
        // The disks of the Workshop have system files only
        if (icons.length() > 0) {
            fun tab(label: Int, isFiles: Boolean) = textButton(getString(label), showsFiles == isFiles) {
                showsFiles = isFiles
                onMachineChanged()
            }.apply { isSelected = showsFiles == isFiles }
            buttons(tab(R.string.desktop_items, false), tab(R.string.system_files, true))
        }
        val listsFiles = showsFiles || icons.length() == 0
        note(getString(when {
            icons.length() == 0 -> R.string.no_desktop_items
            listsFiles -> R.string.about_system_files
            else -> R.string.about_desktop_items
        }))
        card(topMargin = 16) {
            if (listsFiles) showFiles(files) else showIcons(icons)
        }
    }

    private fun LinearLayout.showIcons(icons: JSONArray) {
        for (icon in icons.objects()) {
            val size = icon.getLong("Blocks").takeIf { it > 0 }?.let { "${(it + 1) / 2}K" }
            val detail = listOfNotNull(icon.getString("About"), size, icon.getString("Created").ifEmpty { null })
            addView(rowView(icon.getString("Name"), detail.joinToString(" · ")).apply {
                setPadding(paddingLeft + dp(20) * icon.getInt("Depth"), paddingTop, paddingRight, paddingBottom)
            })
        }
    }

    private fun LinearLayout.showFiles(files: JSONArray) {
        for (file in files.objects()) {
            val detail = listOfNotNull(
                file.getString("Owner").ifEmpty { null }?.let { getString(R.string.belongs_to, it) },
                getString(R.string.bytes, file.getLong("Size")),
                file.getString("Modified").ifEmpty { null },
            )
            addView(rowView(file.getString("Name"), detail.joinToString(" · ")))
        }
    }

    private fun JSONArray.objects() = (0 until length()).map(::getJSONObject)

    companion object {
        private const val EXTRA_FILE = "file"

        fun intent(context: Context, disk: Disk): Intent =
            Intent(context, ContentsActivity::class.java).putExtra(EXTRA_FILE, disk.file.path)
    }
}
