package org.varemara.example

import android.app.Activity
import android.os.Bundle
import android.text.Editable
import android.text.TextWatcher
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.TextView

/** One screen: a line to write in, and below it what the library says of it. */
class MainActivity : Activity() {
    override fun onCreate(saved: Bundle?) {
        super.onCreate(saved)
        check(Applib.event(1))
        val said = TextView(this).apply { textSize = 18f }
        val line = EditText(this).apply {
            hint = "width = 80"
            addTextChangedListener(object : TextWatcher {
                override fun beforeTextChanged(s: CharSequence, start: Int, count: Int, after: Int) {}
                override fun onTextChanged(s: CharSequence, start: Int, before: Int, count: Int) {}
                override fun afterTextChanged(s: Editable) {
                    said.text = describe(s.toString())
                }
            })
        }
        said.text = describe("")
        setContentView(LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            fitsSystemWindows = true
            setPadding(32, 32, 32, 32)
            addView(line)
            addView(said)
        })
    }

    private fun describe(text: String): String =
        "words: ${Applib.count(text)}\n" +
            "as a setting: ${Applib.check(text)}\n" +
            Applib.words(text).withIndex().joinToString("\n") { (i, word) -> "$i: $word" }
}
