package org.pmc.iqbridge

import android.net.Uri
import android.os.Bundle
import android.view.ViewGroup
import android.widget.Button
import android.widget.LinearLayout
import android.widget.TextView
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.core.view.setPadding
import androidx.media3.common.MediaItem
import androidx.media3.common.Player
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.ui.PlayerView
import java.io.BufferedInputStream

class MainActivity : AppCompatActivity() {
    private lateinit var status: TextView
    private lateinit var playerView: PlayerView
    private var player: ExoPlayer? = null

    private val pickIq = registerForActivityResult(ActivityResultContracts.OpenDocument()) { uri ->
        uri?.let { inspectIq(it) }
    }
    private val pickTransportStream = registerForActivityResult(ActivityResultContracts.OpenDocument()) { uri ->
        uri?.let { playTransportStream(it) }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val root = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(20)
        }
        val heading = TextView(this).apply {
            text = "PMC IQ Bridge"
            textSize = 26f
        }
        val intro = TextView(this).apply {
            text = "گیرنده و پل پردازش DVB-S"
            textSize = 16f
        }
        status = TextView(this).apply {
            text = "برای شروع یک فایل انتخاب کنید."
            textSize = 15f
            setPadding(0, 18, 0, 18)
        }
        val iqButton = Button(this).apply {
            text = "انتخاب فایل I/Q (CF32_LE)"
            setOnClickListener { pickIq.launch(arrayOf("*/*")) }
        }
        val tsButton = Button(this).apply {
            text = "انتخاب فایل MPEG-TS و پخش"
            setOnClickListener { pickTransportStream.launch(arrayOf("video/mp2t", "application/octet-stream", "*/*")) }
        }
        playerView = PlayerView(this).apply {
            useController = true
            layoutParams = LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                (resources.displayMetrics.density * 230).toInt()
            )
        }
        root.addView(heading)
        root.addView(intro)
        root.addView(status)
        root.addView(iqButton)
        root.addView(tsButton)
        root.addView(playerView)
        setContentView(root)
    }

    private fun inspectIq(uri: Uri) {
        status.text = "در حال بررسی فایل I/Q…"
        Thread {
            val result = runCatching {
                contentResolver.openInputStream(uri)?.use { raw ->
                    val input = BufferedInputStream(raw)
                    val buffer = ByteArray(64 * 1024)
                    var total = 0L
                    var read: Int
                    while (input.read(buffer).also { read = it } >= 0) {
                        if (read > 0) total += read
                    }
                    val remainder = total % 8L
                    "حجم: $total بایت\nنمونه‌های مختلط CF32_LE: ${total / 8}\nبایت ناقص انتهایی: $remainder"
                } ?: error("فایل قابل خواندن نیست")
            }.getOrElse { "خطا در خواندن فایل: ${it.message}" }
            runOnUiThread {
                status.text = "$result\nاین مرحله فقط ساختار فایل را بررسی می‌کند؛ هنوز رمزگشایی RF انجام نمی‌دهد."
            }
        }.start()
    }

    private fun playTransportStream(uri: Uri) {
        runCatching {
            val exo = player ?: ExoPlayer.Builder(this).build().also {
                player = it
                playerView.player = it
                it.addListener(object : Player.Listener {
                    override fun onPlayerError(error: androidx.media3.common.PlaybackException) {
                        status.text = "خطای پخش: ${error.message}"
                    }
                })
            }
            exo.setMediaItem(MediaItem.fromUri(uri))
            exo.prepare()
            exo.play()
            status.text = "فایل MPEG-TS برای پخش باز شد."
        }.onFailure {
            status.text = "امکان پخش این فایل وجود ندارد: ${it.message}"
        }
    }

    override fun onStop() {
        super.onStop()
        player?.pause()
    }

    override fun onDestroy() {
        playerView.player = null
        player?.release()
        player = null
        super.onDestroy()
    }
}
