package pl.iamtheswarm.app

import android.app.NotificationManager
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import java.net.HttpURLConnection
import java.net.URL

/** Przyciski powiadomienia „Nowa wersja”: Zainstaluj / Później / Pomiń tę wersję → odpowiedź dla rdzenia. */
class UpdateAskReceiver : BroadcastReceiver() {
    companion object {
        const val ACTION = "pl.iamtheswarm.app.UPDATE_ANSWER"
        const val EXTRA = "answer"
        const val NOTIF_ID = 7710
    }

    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action != ACTION) return
        val answer = intent.getStringExtra(EXTRA) ?: return
        context.getSystemService(NotificationManager::class.java).cancel(NOTIF_ID)
        val pending = goAsync()
        Thread {
            try {
                val c = URL("http://127.0.0.1:${SwarmService.PORT}/api/local/update").openConnection() as HttpURLConnection
                c.requestMethod = "POST"
                c.doOutput = true
                c.connectTimeout = 3000; c.readTimeout = 5000
                c.setRequestProperty("Content-Type", "application/json")
                c.outputStream.use { it.write("{\"action\":\"$answer\"}".toByteArray()) }
                c.inputStream.close()
                c.disconnect()
            } catch (_: Exception) {
            } finally {
                pending.finish()
            }
        }.start()
    }
}
