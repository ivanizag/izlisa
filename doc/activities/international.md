# The Lisa in German and Spanish

[Back to the activities](README.md)

Apple sold the Lisa in Europe with keyboards for each country: the keycaps
were the country's, and the keyboard told the Lisa which it was when it
started. The boot ROM then spoke the country's language, and the system typed
the characters of the keycaps. The Office System on Bitsavers is the US one,
in English, but it types the letters of every keyboard. This page starts the
Lisa with a German keyboard and then a Spanish one, and writes a letter in
LisaWrite with each.

## What you need

- A ProFile with the Office System and LisaWrite, as [A letter in
  LisaWrite](lisawrite.md) leaves it.

```bash
izlisa -keyboard de -profile profile.dc42
```

`-keyboard` chooses the keyboard, see [Options](../options.md#the-keyboard).
The keys of your keyboard are where they are on the Lisa's, whatever your
keycaps say: with a German or Spanish keyboard, most keys type what they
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

## More

- The other keyboards of `-keyboard` are UK, French, Italian, Swedish, Danish,
  Dutch, Swiss German, Swiss French and French Canadian. The ROM speaks
  French with `fr` and `ch-fr`.
- The `type=` steps of the [headless frontend's scripts](../headless.md#scripts)
  type with the keyboard of `-keyboard` too: an accented letter that no key
  has is typed as its accent and the letter.
