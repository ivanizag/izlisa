# The Lisa in German, Spanish, French and Swedish

[Back to the activities](README.md)

The commands are for the command line: see [what to do in the desktop and
Android applications](README.md#with-the-desktop-and-the-android-applications).

Apple sold the Lisa in Europe with keyboards for each country: the keycaps
were the country's, and the keyboard told the Lisa which it was when it
started. The boot ROM then spoke the country's language, and the system typed
the characters of the keycaps. The Office System on Bitsavers is the US one,
in English, but it types the letters of every keyboard. This page starts the
Lisa with a German keyboard, then a Spanish, a French and a Swedish one, and
writes a letter in LisaWrite with each.

## What you need

- A ProFile with the Office System and LisaWrite, as [A letter in
  LisaWrite](lisawrite.md) leaves it.

```bash
izlisa -keyboard de -profile profile.dc42
```

`-keyboard` chooses the keyboard, see [Options](../options.md#the-keyboard).
The keys of your keyboard are where they are on the Lisa's, whatever your
keycaps say: with a keyboard of the same country, most keys type what they
print. **Press F9** for the Lisa's keyboard under the screen, which shows what
each key types; it changes as you hold Shift or Option.

## A German keyboard

1. **Start izlisa, and press a key while the Lisa tests itself.** The boot
   ROM speaks German: *Es wird getestet*, it is being tested.

   ![Es wird getestet](images/international/de-testing.png)

2. When it has done, it shows its menu, *Starten von*, start up from,
   instead of starting the ProFile by itself. **Press Apple-3**, the ProFile.
   (The Apple key is Alt.)

   ![Starten von](images/international/de-startup-from.png)

3. **Open the Disk, tear off a sheet of LisaWrite Paper and open it**, as in
   [A letter in LisaWrite](lisawrite.md), and **type a letter in German**:

   ```
   Grüße aus Köln

   Liebe Anna,

   ich schreibe diesen Brief auf einer Lisa mit deutscher Tastatur. Ä, ö, ü
   und ß haben ihre eigenen Tasten, und das é von Café kommt aus zwei: erst
   ´, dann e.

   Viele Grüße,
   ```

   The German keys:

   | To type | Press |
   |---|---|
   | ü ö ä | the keys right of P, of L and of that |
   | ß | the key right of 0 |
   | z y | the other way round from the US keyboard: QWERTZ |
   | é | ´, right of ß, and then e |
   | è | Shift-´ and then e |
   | < > | the key left of Y, alone and with Shift |
   | @ | the key left of 1 |

   ![A letter in German](images/international/de-letter.png)

   ´ is a key that waits for the next one: with a letter it puts the accent
   on it, and with the space bar it types the accent alone, as after *erst*.

4. **Close the window**, which switches the Lisa off; the Office System
   saves the letter first.

## A Spanish keyboard

1. **Start izlisa with the Spanish keyboard, and press a key while the Lisa
   tests itself.**

   ```bash
   izlisa -keyboard es -profile profile.dc42
   ```

   The boot ROM has no Spanish: for every European keyboard but the German
   and French ones, it speaks English, French and German at once.

   ![Testing, test, es wird getestet](images/international/es-testing.png)

   ![Startup from, démarrer de, starten von](images/international/es-startup-from.png)

2. **Press Apple-3**, the ProFile, **and open a sheet of LisaWrite Paper**.
   **Type a letter in Spanish**:

   ```
   ¡Hola desde Madrid!

   Querida Lucía:

   ¿Qué tal? Te escribo esta carta en un Lisa con teclado español. La ñ
   tiene su propia tecla, y las vocales con tilde salen de dos: primero ´ y
   luego la vocal, como en canción o pingüino.

   Un abrazo,
   ```

   The Spanish keys:

   | To type | Press |
   |---|---|
   | ñ Ñ | the key right of L |
   | á é í ó ú | ´, right of P, and then the vowel |
   | ü | Option-U and then u |
   | ¡ ¿ | Shift-1 and Shift-2 |
   | ç Ç | the key left of 1 |
   | ; : | the key right of ñ |
   | ? ! | Shift with the keys of , and . |
   | @ | Option-G |

   ![A letter in Spanish](images/international/es-letter.png)

   The Lisa puts the acute accent on small vowels and on E only: Á, Í, Ó
   and Ú can't be typed.

## A French keyboard

1. **Start izlisa with the French keyboard, and press a key while the Lisa
   tests itself.** The boot ROM speaks French: *Test*, and then *Démarrer
   de*. **Press Apple-3**, the ProFile.

   ```bash
   izlisa -keyboard fr -profile profile.dc42
   ```

   ![Test](images/international/fr-testing.png)

   ![Démarrer de](images/international/fr-startup-from.png)

2. **Open a sheet of LisaWrite Paper and type a letter in French**:

   ```
   Bonjour de Paris

   Chère Sophie,

   J'écris cette lettre sur un Lisa avec un clavier français. Les lettres
   é, è, ç, à et ù ont leurs propres touches ; pour ê ou ë, on tape d'abord
   ^ ou ¨, puis la lettre : fenêtre, Noël.

   À bientôt,
   ```

   The French keys, AZERTY:

   | To type | Press |
   |---|---|
   | a z | the keys of Q and W of the US keyboard |
   | q w | the keys of A and Z |
   | m | the key right of L |
   | 1 to 0 | Shift with the top row, which alone types & é " ' ( § è ! ç à |
   | é è ç à | the keys of 2, 7, 9 and 0 |
   | ù | the key right of m |
   | , ; : | the keys right of N |
   | ê â î ô û | ^, right of P, and then the letter |
   | ë ï ü | Shift-^, which is ¨, and then the letter |
   | À | \`, right of ù, and then Shift-A |
   | @ | the key left of 1 |

   ![A letter in French](images/international/fr-letter.png)

## A Swedish keyboard

1. **Start izlisa with the Swedish keyboard, press a key while the Lisa
   tests itself, and then Apple-3.** The boot ROM speaks its three languages,
   as for the Spanish keyboard.

   ```bash
   izlisa -keyboard se -profile profile.dc42
   ```

   ![Testing, test, es wird getestet](images/international/se-testing.png)

   ![Startup from, démarrer de, starten von](images/international/se-startup-from.png)

2. **Open a sheet of LisaWrite Paper and type a letter in Swedish**:

   ```
   Hälsningar från Göteborg

   Kära Åsa,

   Jag skriver det här brevet på en Lisa med svenskt tangentbord. Å, ä och
   ö har egna tangenter, och é har också en egen: idé, café.

   Med vänliga hälsningar,
   ```

   The Swedish keys:

   | To type | Press |
   |---|---|
   | å Å | the key right of P |
   | ö ä | the keys right of L, and of that |
   | é É | the key right of +, which is right of 0 |
   | ü | the key right of å |
   | á à | ´ or Shift-´, left of 1, and then the vowel |
   | @ | Option-A |

   ![A letter in Swedish](images/international/se-letter.png)

   The Danish keyboard is the Swedish one with æ and ø in place of ö and ä.

## More

- The other keyboards of `-keyboard` are UK, Italian, Danish, Dutch, Swiss
  German, Swiss French and French Canadian. The two Swiss ones are one
  keyboard with two sets of keycaps, and the ROM speaks German with `ch-de`
  and French with `ch-fr`.
- The `type=` steps of the [headless frontend's scripts](../headless.md#scripts)
  type with the keyboard of `-keyboard` too: an accented letter that no key
  has is typed as its accent and the letter.
