package pl.iamtheswarm.app

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.job.JobInfo
import android.app.job.JobScheduler
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.net.ConnectivityManager
import android.net.NetworkCapabilities
import android.net.NetworkRequest
import org.json.JSONObject
import java.io.File

/**
 * Samoczynne dołączanie do roju po starcie telefonu i po połączeniu z Wi‑Fi.
 *
 * Tryb (ustawienie urządzenia w panelu, config.json → autoJoin):
 *  - ask  – powiadomienie „Dołączyć?”; zgodę można dać tutaj albo w panelu koordynatora,
 *  - auto – dołącza bez pytania,
 *  - off  – nie uruchamia się samo.
 * Przełącznik w menu aplikacji „Uruchamiaj samo” wyłącza to wszystko.
 */
object AutoJoin {
    const val CHANNEL = "join"
    const val NOTIF_ID = 7701
    const val JOB_ID = 7702

    fun dataDir(ctx: Context) = File(ctx.filesDir, "swarm")

    private fun config(ctx: Context): JSONObject? = try {
        JSONObject(File(dataDir(ctx), "config.json").readText())
    } catch (_: Exception) { null }

    fun mode(ctx: Context): String = config(ctx)?.optString("autoJoin", "ask")?.ifEmpty { "ask" } ?: "ask"

    fun enabled(ctx: Context) =
        ctx.getSharedPreferences(MainActivity.PREFS, Context.MODE_PRIVATE).getBoolean("autostart", true)

    /** Rejestracja w systemie: Android wywoła NetReceiver przy każdym połączeniu z Wi‑Fi – także gdy aplikacja nie działa. */
    fun register(ctx: Context) {
        try {
            val cm = ctx.getSystemService(ConnectivityManager::class.java)
            val pi = netIntent(ctx)
            try { cm.unregisterNetworkCallback(pi) } catch (_: Exception) {}
            val req = NetworkRequest.Builder()
                .addTransportType(NetworkCapabilities.TRANSPORT_WIFI)
                .addTransportType(NetworkCapabilities.TRANSPORT_ETHERNET)
                .build()
            cm.registerNetworkCallback(req, pi)
        } catch (_: Exception) {}
    }

    private fun netIntent(ctx: Context): PendingIntent = PendingIntent.getBroadcast(
        ctx, 10, Intent(ctx, NetReceiver::class.java),
        PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_MUTABLE // system dopisuje informację o sieci
    )

    /** Wywoływane po starcie telefonu i po połączeniu z siecią. */
    fun onTrigger(ctx: Context, key: String) {
        if (!enabled(ctx) || SwarmService.running) return
        val cfg = config(ctx) ?: return
        if (!cfg.optBoolean("setupDone", false)) return
        val mode = mode(ctx)
        if (mode == "off") return
        // jedno pytanie na jedno połączenie z siecią
        val prefs = ctx.getSharedPreferences(MainActivity.PREFS, Context.MODE_PRIVATE)
        val now = System.currentTimeMillis()
        if (prefs.getString("lastNet", "") == key && now - prefs.getLong("lastNetT", 0) < 6 * 3600_000L) return
        prefs.edit().putString("lastNet", key).putLong("lastNetT", now).apply()
        if (mode == "auto") {
            try { SwarmService.start(ctx); return } catch (_: Exception) {
                // Android nie pozwolił uruchomić usługi z tła – pytamy powiadomieniem
            }
        }
        scheduleWake(ctx)
    }

    fun scheduleWake(ctx: Context) {
        val js = ctx.getSystemService(JobScheduler::class.java)
        if (WakeJobService.active || js.getPendingJob(JOB_ID) != null) return
        js.schedule(
            JobInfo.Builder(JOB_ID, ComponentName(ctx, WakeJobService::class.java))
                .setRequiredNetworkType(JobInfo.NETWORK_TYPE_ANY)
                .build()
        )
    }

    // ---------- powiadomienie „Dołączyć?” ----------

    fun notify(ctx: Context, text: String, cluster: String = "") {
        val nm = ctx.getSystemService(NotificationManager::class.java)
        nm.createNotificationChannel(NotificationChannel(CHANNEL, "Dołączanie do roju", NotificationManager.IMPORTANCE_HIGH))
        val join = PendingIntent.getForegroundService(
            ctx, 20, Intent(ctx, SwarmService::class.java).setAction(SwarmService.ACTION_JOIN),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT
        )
        val no = PendingIntent.getBroadcast(
            ctx, 21, Intent(ctx, WakeActionReceiver::class.java).setAction(WakeActionReceiver.ACTION_DECLINE),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT
        )
        val title = if (cluster.isNotEmpty()) "Dołączyć do roju „$cluster”?" else "Dołączyć do roju?"
        val n = Notification.Builder(ctx, CHANNEL)
            .setSmallIcon(R.drawable.ic_notif)
            .setContentTitle(title)
            .setContentText(text)
            .setStyle(Notification.BigTextStyle().bigText("Telefon wrócił do sieci roju. $text"))
            .setOnlyAlertOnce(true)
            .setAutoCancel(true)
            .setTimeoutAfter(30 * 60_000L)
            .setContentIntent(join)
            .addAction(Notification.Action.Builder(null as android.graphics.drawable.Icon?, "Dołącz", join).build())
            .addAction(Notification.Action.Builder(null as android.graphics.drawable.Icon?, "Nie teraz", no).build())
            .build()
        try { nm.notify(NOTIF_ID, n) } catch (_: SecurityException) {}
    }

    fun cancelNotification(ctx: Context) {
        ctx.getSystemService(NotificationManager::class.java).cancel(NOTIF_ID)
    }

    fun clusterName(ctx: Context): String = config(ctx)?.optString("clusterName", "") ?: ""
}
