package org.izaguirre.izlisa

import android.content.SharedPreferences
import org.json.JSONArray
import org.json.JSONObject
import java.util.UUID

/** One of the machines izlisa can be. */
enum class Model(
    val option: String,
    val label: String,
    val about: Int,
    /** What the first of its hard disks is. */
    val ownDisk: Int,
    /** It runs the software of the Macintosh, and nothing of the Lisa. */
    val isMac: Boolean,
) {
    LISA25("2/5", "Lisa 2/5", R.string.about_25, R.string.profile_of_25, false),
    LISA210("2/10", "Lisa 2/10", R.string.about_210, R.string.widget, false),
    XL("xl", "Macintosh XL", R.string.about_xl, R.string.widget, true);

    companion object {
        fun of(option: String) = entries.firstOrNull { it.option == option } ?: LISA25
    }
}

/** What fits in any of them. */
val memories = listOf(512, 1024, 1536, 2048)

/** The keyboards there are, by the option of each. */
val keyboards = listOf(
    "us" to R.string.keyboard_us,
    "uk" to R.string.keyboard_uk,
    "ca-fr" to R.string.keyboard_ca_fr,
    "dk" to R.string.keyboard_dk,
    "nl" to R.string.keyboard_nl,
    "fr" to R.string.keyboard_fr,
    "de" to R.string.keyboard_de,
    "it" to R.string.keyboard_it,
    "es" to R.string.keyboard_es,
    "se" to R.string.keyboard_se,
    "ch-fr" to R.string.keyboard_ch_fr,
    "ch-de" to R.string.keyboard_ch_de,
)

/**
 * A Lisa of the user's: what the other frontends are told with options on the
 * command line, with a name. The disks are the names of their files.
 */
data class Setup(
    val id: String,
    val name: String,
    val model: Model,
    val ramKb: Int = 1024,
    val diskette: String = "",
    /** The one that goes in when that is ejected. */
    val nextDiskette: String = "",
    val hardDisks: List<String> = emptyList(),
    val printer: Boolean = true,
    val keyboard: String = "us",
    /** Empty is the one izlisa has. */
    val serial: String = "",
    val isFullSpeed: Boolean = false,
) {
    val pramFile get() = "pram_$id.bin"

    /** Where it is left when it is on and the application is not. */
    val stateFile get() = "state_$id.bin"

    fun with(file: String, renamed: String?) = copy(
        diskette = if (diskette == file) renamed.orEmpty() else diskette,
        nextDiskette = if (nextDiskette == file) renamed.orEmpty() else nextDiskette,
        hardDisks = hardDisks.mapNotNull { if (it == file) renamed else it },
    )

    fun toJson(): JSONObject = JSONObject()
        .put("id", id).put("name", name).put("model", model.option).put("ram", ramKb)
        .put("diskette", diskette).put("nextDiskette", nextDiskette).put("hardDisks", JSONArray(hardDisks))
        .put("printer", printer).put("keyboard", keyboard).put("serial", serial)
        .put("fullSpeed", isFullSpeed)

    companion object {
        /** The one on its own port, and two on each of two cards: the one in slot 3 fails its test. */
        const val MAX_HARD_DISKS = 5

        fun new(name: String, model: Model) = Setup(UUID.randomUUID().toString(), name, model)

        fun fromJson(json: JSONObject): Setup {
            val hardDisks = json.optJSONArray("hardDisks") ?: JSONArray()
            return Setup(
                id = json.getString("id"),
                name = json.getString("name"),
                model = Model.of(json.optString("model")),
                ramKb = json.optInt("ram").takeIf { it in memories } ?: 1024,
                diskette = json.optString("diskette"),
                nextDiskette = json.optString("nextDiskette"),
                hardDisks = List(hardDisks.length(), hardDisks::getString),
                printer = json.optBoolean("printer", true),
                keyboard = json.optString("keyboard", "us"),
                serial = json.optString("serial"),
                isFullSpeed = json.optBoolean("fullSpeed"),
            )
        }
    }
}

/** The Lisas there are, kept in the settings of the application. */
class Setups(private val settings: SharedPreferences) {
    private val setups = mutableListOf<Setup>()

    init {
        val saved = JSONArray(settings.getString(KEY, "[]"))
        for (i in 0 until saved.length()) setups += Setup.fromJson(saved.getJSONObject(i))
    }

    val all: List<Setup> get() = setups

    operator fun get(id: String?) = setups.firstOrNull { it.id == id }

    /** Adds a Lisa, or changes the one with its id. */
    fun put(setup: Setup) {
        val at = setups.indexOfFirst { it.id == setup.id }
        if (at < 0) setups += setup else setups[at] = setup
        save()
    }

    fun remove(setup: Setup) {
        setups.removeAll { it.id == setup.id }
        save()
    }

    fun using(file: String) = setups.filter { file == it.diskette || file == it.nextDiskette || file in it.hardDisks }

    /** A name that no other has, by adding a number to it. */
    fun freeName(name: String): String = generateSequence(1) { it + 1 }
        .map { if (it == 1) name else "$name $it" }
        .first { wanted -> setups.none { it.name == wanted } }

    /** A disk has another name, or none if it was deleted. */
    fun renameDisk(file: String, renamed: String?) {
        setups.replaceAll { it.with(file, renamed) }
        save()
    }

    private fun save() {
        val array = JSONArray()
        setups.forEach { array.put(it.toJson()) }
        settings.edit().putString(KEY, array.toString()).apply()
    }

    private companion object {
        const val KEY = "setups"
    }
}
