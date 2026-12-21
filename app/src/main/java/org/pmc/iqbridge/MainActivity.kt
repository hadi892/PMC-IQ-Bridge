package org.pmc.iqbridge

import android.net.Uri
import android.os.Bundle
import android.os.Environment
import android.text.InputType
import android.view.ViewGroup
import android.widget.Button
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.core.view.setPadding
import androidx.media3.common.MediaItem
import androidx.media3.common.Player
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.ui.PlayerView
import org.pmc.iqbridge.nativebridge.mobilebridge.Bridge
import org.pmc.iqbridge.nativebridge.mobilebridge.Mobilebridge
import java.io.BufferedInputStream
import java.io.File

class MainActivity : AppCompatActivity() {
    private lateinit var status: TextView
    private lateinit var playerView: PlayerView
    private lateinit var sourceUrl: EditText
    private lateinit var generateButton: Button
    private lateinit var stopButton: Button
    private lateinit var loadGeneratedButton: Button
    private lateinit var decodePlayButton: Button
    private lateinit var directPlayButton: Button
    private var player: ExoPlayer? = null
    @Volatile private var bridge: Bridge? = null
    @Volatile private var generatedIq: File? = null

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
            text = "تبدیل استریم PMC به فایل I/Q با زنجیرهٔ DVB-S QPSK"
            textSize = 16f
        }
        sourceUrl = EditText(this).apply {
            hint = "آدرس HLS استریم PMC"
            setSingleLine(true)
            inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_URI
            setText("https://pmchls.wns.live/hls/stream.m3u8")
        }
        status = TextView(this).apply {
            text = "آدرس استریم را بررسی کن و ساخت فایل I/Q را آغاز کن."
            textSize = 15f
            setPadding(0, 14, 0, 14)
        }
        generateButton = Button(this).apply {
            text = "دریافت PMC و ساخت فایل I/Q"
            setOnClickListener { generateIqFromHls() }
        }
        stopButton = Button(this).apply {
            text = "توقف دریافت استریم"
            isEnabled = false
            setOnClickListener {
                bridge?.cancel()
                status.text = "درخواست توقف ارسال شد؛ فایل I/Q در حال نهایی‌سازی است."
            }
        }
        loadGeneratedButton = Button(this).apply {
            text = "انتخاب فایل I/Q تولیدشده"
            isEnabled = false
            setOnClickListener {
                generatedIq?.takeIf { it.isFile }?.let { inspectIq(Uri.fromFile(it)) }
            }
        }
        directPlayButton = Button(this).apply {
            text = "پخش مستقیم استریم PMC"
            setOnClickListener { playDirectHls() }
        }
        decodePlayButton = Button(this).apply {
            text = "رمزگشایی فایل I/Q و پخش صدا و تصویر"
            isEnabled = false
            setOnClickListener { decodeGeneratedIqAndPlay() }
        }
        val iqButton = Button(this).apply {
            text = "انتخاب فایل I/Q موجود (CF32_LE)"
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
        root.addView(sourceUrl)
        root.addView(generateButton)
        root.addView(stopButton)
        root.addView(loadGeneratedButton)
        root.addView(decodePlayButton)
        root.addView(directPlayButton)
        root.addView(status)
        root.addView(iqButton)
        root.addView(tsButton)
        root.addView(playerView)
        setContentView(ScrollView(this).apply { addView(root) })
    }

    private fun generateIqFromHls() {
        val url = sourceUrl.text.toString().trim()
        if (!url.startsWith("https://") && !url.startsWith("http://")) {
            status.text = "آدرس باید با http:// یا https:// شروع شود."
            return
        }
        val outputDir = getExternalFilesDir(Environment.DIRECTORY_DOWNLOADS) ?: filesDir
        val output = File(outputDir, "pmc-stream.cf32")
        generateButton.isEnabled = false
        stopButton.isEnabled = true
        loadGeneratedButton.isEnabled = false
        decodePlayButton.isEnabled = false
        status.text = "در حال اتصال به استریم PMC و ساخت I/Q…\nبرای استریم زنده، دریافت تا زمان توقف ادامه دارد."
        Thread {
            try {
                val nativeBridge = Mobilebridge.newBridge()
                bridge = nativeBridge
                nativeBridge.generateHLS(url, output.absolutePath, 0L, 2, 0.35)
                generatedIq = output
                runOnUiThread {
                    generateButton.isEnabled = true
                    stopButton.isEnabled = false
                    loadGeneratedButton.isEnabled = output.isFile && output.length() >= 8L
                    decodePlayButton.isEnabled = output.isFile && output.length() >= 8L
                    status.text = "فایل I/Q ساخته شد؛ برای دیدن PMC از دکمهٔ «پخش مستقیم استریم PMC» استفاده کن.\\nحجم I/Q: ${output.length()} بایت"
                }
            } catch (error: Exception) {
                runOnUiThread {
                    generateButton.isEnabled = true
                    stopButton.isEnabled = false
                    status.text = "ساخت I/Q ناموفق بود: ${error.message ?: error.javaClass.simpleName}\nبررسی کن که استریم، HLS قابل‌دسترسی و MPEG-TS بدون رمزگذاری باشد."
                }
            } finally {
                bridge = null
            }
        }.start()
    }

    private fun playDirectHls() {
        val url = sourceUrl.text.toString().trim()
        if (!url.startsWith("https://") && !url.startsWith("http://")) {
            status.text = "آدرس HLS معتبر نیست."
            return
        }
        runCatching {
            val exo = player ?: ExoPlayer.Builder(this).build().also {
                player = it
                playerView.player = it
                it.addListener(object : Player.Listener {
                    override fun onPlayerError(error: androidx.media3.common.PlaybackException) {
                        status.text = "خطای پخش مستقیم HLS: ${error.message}"
                    }
                })
            }
            exo.setMediaItem(MediaItem.fromUri(Uri.parse(url)))
            exo.prepare()
            exo.play()
            status.text = "در حال پخش مستقیم PMC از HLS…"
        }.onFailure {
            status.text = "شروع پخش مستقیم ناموفق بود: ${it.message}"
        }
    }

    private fun decodeGeneratedIqAndPlay() {
        val input = generatedIq?.takeIf { it.isFile && it.length() >= 8L }
        if (input == null) {
            status.text = "ابتدا فایل I/Q را تولید یا انتخاب کن."
            decodePlayButton.isEnabled = false
            return
        }
        decodePlayButton.isEnabled = false
        status.text = "در حال رمزگشایی QPSK و تبدیل I/Q به MPEG-TS…"
        Thread {
            val transport = File(input.parentFile, "pmc-recovered.ts")
            val result = runCatching {
                val nativeBridge = Mobilebridge.newBridge()
                nativeBridge.decodeIQToTransportStream(input.absolutePath, transport.absolutePath)
                transport
            }
            runOnUiThread {
                decodePlayButton.isEnabled = true
                result.onSuccess { ts ->
                    if (ts.length() == 0L) {
                        status.text = "رمزگشایی خروجی خالی تولید کرد؛ این فایل I/Q به‌صورت معتبر قابل رمزگشایی نیست."
                    } else {
                        status.text = "MPEG-TS ساخته شد (\${ts.length()} بایت). پخش در حال آغاز است…"
                        playTransportStream(Uri.fromFile(ts))
                    }
                }.onFailure { error ->
                    status.text = "رمزگشایی ناموفق بود: \${error.message ?: error.javaClass.simpleName}"
                }
            }
        }.start()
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
            runOnUiThread { status.text = result }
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
        runCatching { bridge?.cancel() }
        playerView.player = null
        player?.release()
        player = null
        super.onDestroy()
    }
}
