package app.heart.mobile

import android.Manifest
import android.annotation.SuppressLint
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Build
import android.os.Bundle
import android.webkit.*
import android.widget.FrameLayout
import android.widget.ProgressBar
import androidx.activity.OnBackPressedCallback
import androidx.appcompat.app.AppCompatActivity
import androidx.core.content.ContextCompat
import java.net.HttpURLConnection
import java.net.URL

class MainActivity : AppCompatActivity() {
    private lateinit var web: WebView
    private val url = "http://127.0.0.1:${HeartService.PORT}"

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        if (Build.VERSION.SDK_INT >= 33 &&
            ContextCompat.checkSelfPermission(this, Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED)
            requestPermissions(arrayOf(Manifest.permission.POST_NOTIFICATIONS), 1)

        ContextCompat.startForegroundService(this, Intent(this, HeartService::class.java))

        val root = FrameLayout(this)
        web = WebView(this).apply {
            settings.javaScriptEnabled = true
            settings.domStorageEnabled = true
            settings.mediaPlaybackRequiresUserGesture = false
            settings.mixedContentMode = WebSettings.MIXED_CONTENT_ALWAYS_ALLOW
            webChromeClient = WebChromeClient()
            webViewClient = WebViewClient()
        }
        val bar = ProgressBar(this)
        root.addView(web); root.addView(bar, FrameLayout.LayoutParams(120, 120, android.view.Gravity.CENTER))
        setContentView(root)

        // Espera a que el servidor local responda y luego carga la interfaz
        Thread {
            repeat(120) {
                try {
                    val c = URL(url).openConnection() as HttpURLConnection
                    c.connectTimeout = 500; c.readTimeout = 500
                    if (c.responseCode in 200..399) {
                        runOnUiThread { bar.visibility = android.view.View.GONE; web.loadUrl(url) }
                        return@Thread
                    }
                } catch (_: Exception) { Thread.sleep(500) }
            }
        }.start()

        onBackPressedDispatcher.addCallback(this, object : OnBackPressedCallback(true) {
            override fun handleOnBackPressed() { if (web.canGoBack()) web.goBack() else finish() }
        })
    }
}
