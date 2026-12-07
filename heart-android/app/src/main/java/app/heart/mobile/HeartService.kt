package app.heart.mobile

import android.app.*
import android.content.Intent
import android.os.IBinder
import androidx.core.app.NotificationCompat
import java.io.File

/** Runs the Heart server (Go binary bundled as libheart.so) and keeps it alive in the background. */
class HeartService : Service() {
    private var process: Process? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        val channelId = "heart_server"
        val nm = getSystemService(NotificationManager::class.java)
        nm.createNotificationChannel(NotificationChannel(channelId, "Heart", NotificationManager.IMPORTANCE_LOW))
        val notification = NotificationCompat.Builder(this, channelId)
            .setContentTitle("Heart").setContentText("Servidor local en ejecución")
            .setSmallIcon(android.R.drawable.ic_media_play).setOngoing(true).build()
        startForeground(1, notification)

        if (process == null) {
            val bin = File(applicationInfo.nativeLibraryDir, "libheart.so")
            val dataDir = File(filesDir, "heart-data").apply { mkdirs() }
            val pb = ProcessBuilder(bin.absolutePath, "--datadir", dataDir.absolutePath)
            pb.environment().apply {
                put("HEART_DATA_DIR", dataDir.absolutePath)
                put("HEART_SERVER_HOST", "127.0.0.1")   // solo accesible desde este celular
                put("HEART_SERVER_PORT", PORT.toString())
                put("HOME", dataDir.absolutePath)
                put("TMPDIR", cacheDir.absolutePath)
            }
            pb.redirectErrorStream(true)
            pb.redirectOutput(File(dataDir, "server-stdout.log"))
            process = pb.start()
        }
        return START_STICKY
    }

    override fun onDestroy() { process?.destroy(); process = null; super.onDestroy() }
    override fun onBind(intent: Intent?): IBinder? = null

    companion object { const val PORT = 43211 }
}
