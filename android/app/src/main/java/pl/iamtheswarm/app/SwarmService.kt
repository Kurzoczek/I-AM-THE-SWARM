package pl.iamtheswarm.app

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.content.pm.ServiceInfo
import android.net.Uri
import android.net.wifi.WifiManager
import android.os.BatteryManager
import android.os.Build
import android.os.Environment
import android.os.IBinder
import android.os.PowerManager
import java.io.File
import java.io.FileOutputStream
import java.net.HttpURLConnection
import java.net.Inet4Address
import java.net.NetworkInterface
import java.net.URL
import org.json.JSONObject

/**
 * Usługa pierwszoplanowa: uruchamia rdzeń roju (libswarm.so), pilnuje, by działał
 * (restart po awarii), trzyma Wi‑Fi w trybie niskich opóźnień i co kilka sekund
 * zapisuje stan baterii / Wi‑Fi / temperatury dla rdzenia.
 */
class SwarmService : Service() {

    companion object {
        const val CHANNEL = "swarm"
        const val NOTIF_ID = 7700
        const val EVENTS = "events"
        const val ACTION_STOP = "pl.iamtheswarm.app.STOP"
        const val ACTION_JOIN = "pl.iamtheswarm.app.JOIN" // „Dołącz” w powiadomieniu
        const val PORT = 7700

        @Volatile var running = false

        fun start(ctx: Context) {
            ctx.startForegroundService(Intent(ctx, SwarmService::class.java))
        }

        fun stop(ctx: Context) {
            ctx.startService(Intent(ctx, SwarmService::class.java).setAction(ACTION_STOP))
        }

        fun logFile(ctx: Context) = File(ctx.filesDir, "swarm.log")

        /** Foldery widoczne dla użytkownika, jeśli jest dostęp do wszystkich plików. */
        fun defaultBase(ctx: Context): String {
            return if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R && Environment.isExternalStorageManager()) {
                File(Environment.getExternalStorageDirectory(), "Swarm").absolutePath
            } else {
                File(ctx.getExternalFilesDir(null) ?: ctx.filesDir, "Swarm").absolutePath
            }
        }

        fun lanIp(): String {
            try {
                for (ni in NetworkInterface.getNetworkInterfaces()) {
                    if (!ni.isUp || ni.isLoopback) continue
                    for (a in ni.inetAddresses) {
                        val h = a.hostAddress
                        if (a is Inet4Address && !a.isLoopbackAddress && h != null) return h
                    }
                }
            } catch (_: Exception) {}
            return "127.0.0.1"
        }
    }

    @Volatile private var stopping = false
    private var proc: Process? = null
    private var wake: PowerManager.WakeLock? = null
    private var wifiLock: WifiManager.WifiLock? = null
    private var mcast: WifiManager.MulticastLock? = null
    private var worker: Thread? = null
    private var statusWriter: Thread? = null

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onCreate() {
        super.onCreate()
        val nm = getSystemService(NotificationManager::class.java)
        nm.createNotificationChannel(NotificationChannel(CHANNEL, "Rój w tle", NotificationManager.IMPORTANCE_LOW))
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (intent?.action == ACTION_STOP) {
            shutdown()
            stopForeground(STOP_FOREGROUND_REMOVE)
            stopSelf()
            return START_NOT_STICKY
        }
        // rój startuje (ręcznie, „Dołącz” albo zgoda koordynatora) – koniec pytania o zgodę
        WakeJobService.stopWake(this)
        AutoJoin.cancelNotification(this)
        val n = buildNotification(getString(R.string.swarm_running, lanIp(), PORT))
        if (Build.VERSION.SDK_INT >= 34) {
            startForeground(NOTIF_ID, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE)
        } else {
            startForeground(NOTIF_ID, n)
        }
        if (!running) {
            running = true
            stopping = false
            acquireLocks()
            startStatusWriter()
            startWorker()
        }
        return START_STICKY
    }

    override fun onDestroy() {
        shutdown()
        super.onDestroy()
    }

    private fun buildNotification(text: String, title: String = "I am THE SWARM", details: String = ""): Notification {
        val open = PendingIntent.getActivity(
            this, 0, Intent(this, MainActivity::class.java),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT
        )
        val stop = PendingIntent.getService(
            this, 1, Intent(this, SwarmService::class.java).setAction(ACTION_STOP),
            PendingIntent.FLAG_IMMUTABLE
        )
        return Notification.Builder(this, CHANNEL)
            .setSmallIcon(R.drawable.ic_notif)
            .setContentTitle(title)
            .setContentText(text)
            .setStyle(Notification.BigTextStyle().bigText(details.ifEmpty { text }))
            .setOnlyAlertOnce(true)
            .setOngoing(true)
            .setContentIntent(open)
            .addAction(Notification.Action.Builder(null as android.graphics.drawable.Icon?, getString(R.string.stop), stop).build())
            .build()
    }

    private fun acquireLocks() {
        val pm = getSystemService(PowerManager::class.java)
        wake = pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "IamTheSwarm:core").apply {
            setReferenceCounted(false); acquire()
        }
        val wm = applicationContext.getSystemService(WifiManager::class.java)
        @Suppress("DEPRECATION")
        val mode = if (Build.VERSION.SDK_INT >= 29) WifiManager.WIFI_MODE_FULL_LOW_LATENCY else WifiManager.WIFI_MODE_FULL_HIGH_PERF
        wifiLock = wm.createWifiLock(mode, "IamTheSwarm:wifi").apply { setReferenceCounted(false); acquire() }
        // odbiór rozgłoszeń UDP (wykrywanie roju) i mDNS
        mcast = wm.createMulticastLock("IamTheSwarm:mcast").apply { setReferenceCounted(false); acquire() }
    }

    private fun releaseLocks() {
        try { wake?.release() } catch (_: Exception) {}
        try { wifiLock?.release() } catch (_: Exception) {}
        try { mcast?.release() } catch (_: Exception) {}
    }

    private fun shutdown() {
        if (!running) return
        stopping = true
        running = false
        proc?.let { p ->
            p.destroy() // SIGTERM – rdzeń sam zamyka llama-server
            Thread {
                try { Thread.sleep(4000) } catch (_: Exception) {}
                if (p.isAlive) p.destroyForcibly()
            }.start()
        }
        statusWriter?.interrupt()
        releaseLocks()
    }

    // ---------- rdzeń ----------

    private fun startWorker() {
        worker = Thread({
            var backoff = 2000L
            val libDir = applicationInfo.nativeLibraryDir
            val core = File(libDir, "libswarm.so")
            val llama = File(libDir, "libllama_server.so")
            val rpc = File(libDir, "librpc_server.so")
            val dataDir = File(filesDir, "swarm").apply { mkdirs() }
            while (!stopping) {
                val started = System.currentTimeMillis()
                try {
                    val pb = ProcessBuilder(core.absolutePath, "-data", dataDir.absolutePath, "-port", PORT.toString())
                    pb.directory(dataDir)
                    pb.redirectErrorStream(true)
                    val env = pb.environment()
                    env["HOME"] = filesDir.absolutePath
                    env["TMPDIR"] = cacheDir.absolutePath
                    env["SWARM_STATUS_FILE"] = File(filesDir, "status.json").absolutePath
                    env["SWARM_DEFAULT_BASE"] = defaultBase(this)
                    env["SWARM_SHELL"] = "android"
                    env["SWARM_LANG"] = resources.configuration.locales[0]?.language
                        ?.lowercase()
                        ?.replace(Regex("^(ua)$"), "uk")
                        ?.let { if (it in listOf("pl", "en", "zh", "hi", "es", "fr", "uk")) it else "en" }
                        ?: "en"
                    env["SWARM_UPDATE_DIR"] = Updater.updateDir(this).apply { mkdirs() }.absolutePath
                    // serwery DNS sieci – rdzeń (Go) na Androidzie nie ma /etc/resolv.conf
                    try {
                        val cm = getSystemService(Context.CONNECTIVITY_SERVICE) as android.net.ConnectivityManager
                        val dns = cm.getLinkProperties(cm.activeNetwork)?.dnsServers?.mapNotNull { it.hostAddress }?.joinToString(",")
                        if (!dns.isNullOrEmpty()) env["SWARM_DNS"] = dns
                    } catch (_: Exception) {
                    }
                    if (llama.exists()) env["SWARM_LLAMA_SERVER"] = llama.absolutePath
                    if (rpc.exists()) env["SWARM_RPC_SERVER"] = rpc.absolutePath
                    val p = pb.start()
                    proc = p
                    appendLog("=== start rdzenia ===\n")
                    p.inputStream.bufferedReader().useLines { lines ->
                        lines.forEach { appendLog(it + "\n") }
                    }
                    val code = p.waitFor()
                    appendLog("=== rdzeń zakończył działanie (kod $code) ===\n")
                    if (code == 64) { // zamknięcie zdalne z panelu roju
                        stopping = true
                        android.os.Handler(mainLooper).post { stop(this) }
                        break
                    }
                    if (code == 75) { backoff = 500L } // zdalny restart – od razu
                    if (code == 76) { // rdzeń pobrał aktualizację – instalujemy (rdzeń wraca do pracy, dopóki system nie podmieni aplikacji)
                        Updater.installPending(this)
                        backoff = 500L
                    }
                } catch (e: Exception) {
                    appendLog("Błąd uruchamiania rdzenia: ${e.message}\n")
                }
                if (stopping) break
                // ponowne uruchomienie po awarii (z narastającym odstępem)
                if (System.currentTimeMillis() - started > 60_000) backoff = 2000L
                try { Thread.sleep(backoff) } catch (_: InterruptedException) { break }
                backoff = (backoff * 2).coerceAtMost(30_000L)
            }
        }, "swarm-core")
        worker?.start()
    }

    @Synchronized
    private fun appendLog(s: String) {
        try {
            val f = logFile(this)
            if (f.length() > 1_500_000) {
                val old = File(filesDir, "swarm.log.1")
                old.delete(); f.renameTo(old)
            }
            FileOutputStream(f, true).use { it.write(s.toByteArray()) }
        } catch (_: Exception) {}
    }

    // ---------- stan roju w pasku powiadomień ----------

    private var statusSince = ""
    private var eventNotifId = 7800

    /** Stan z rdzenia: stałe powiadomienie pokazuje rój, zadania i obciążenie; ważne zdarzenia – osobno. */
    private fun pollStatus() {
        try {
            val q = if (statusSince.isNotEmpty()) "?since=" + Uri.encode(statusSince) else ""
            val c = URL("http://127.0.0.1:$PORT/api/local/status$q").openConnection() as HttpURLConnection
            c.connectTimeout = 2000; c.readTimeout = 3000
            val j = JSONObject(c.inputStream.bufferedReader().use { it.readText() })
            c.disconnect()
            val first = statusSince.isEmpty()
            statusSince = j.optString("now", statusSince)
            val line = j.optString("line", "I am THE SWARM")
            val jobs = j.optString("jobs", "")
            val tip = j.optString("tooltip", line).removePrefix("I am THE SWARM\n")
            val nm = getSystemService(NotificationManager::class.java)
            nm.notify(NOTIF_ID, buildNotification(jobs.ifEmpty { line }, line, tip))
            j.optJSONObject("askUpdate")?.let { askUpdate(nm, it.optString("tag")) }
            if (j.optBoolean("askInstallPermission")) askInstallPermission()
            val evs = j.optJSONArray("events") ?: return
            if (first) return
            nm.createNotificationChannel(NotificationChannel(EVENTS, "Zdarzenia roju", NotificationManager.IMPORTANCE_DEFAULT))
            val open = PendingIntent.getActivity(this, 2, Intent(this, MainActivity::class.java), PendingIntent.FLAG_IMMUTABLE)
            for (i in maxOf(0, evs.length() - 3) until evs.length()) {
                val e = evs.getJSONObject(i)
                val n = Notification.Builder(this, EVENTS)
                    .setSmallIcon(R.drawable.ic_notif)
                    .setContentTitle(e.optString("title", "I am THE SWARM"))
                    .setContentText(e.optString("text"))
                    .setStyle(Notification.BigTextStyle().bigText(e.optString("text")))
                    .setContentIntent(open)
                    .setAutoCancel(true)
                    .build()
                eventNotifId = if (eventNotifId >= 7899) 7800 else eventNotifId + 1
                try { nm.notify(eventNotifId, n) } catch (_: SecurityException) {}
            }
        } catch (_: Exception) {}
    }

    private var askedPermission = 0L

    /** Koordynator włączył „aktualizuj bez pytania”, a telefon nie ma jeszcze zgody na instalowanie –
     *  jednorazowa prośba (powiadomienie najwyżej raz na 12 h, aż użytkownik ją da). */
    private fun askInstallPermission() {
        if (packageManager.canRequestPackageInstalls() || System.currentTimeMillis() - askedPermission < 12 * 3600_000L) return
        askedPermission = System.currentTimeMillis()
        val i = Intent(android.provider.Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES, Uri.parse("package:$packageName"))
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        Updater.notify(this, "Zgoda na aktualizacje bez pytania",
            "Koordynator roju chce aktualizować ten telefon bez pytania. Dotknij i włącz „Zezwalaj z tego źródła” – to jednorazowa zgoda (cofniesz ją w tym samym miejscu).",
            PendingIntent.getActivity(this, 34, i, PendingIntent.FLAG_IMMUTABLE))
    }

    private var askedTag = ""

    /** „Zapytaj o instalację”: powiadomienie z przyciskami (raz na wersję, dopóki działa usługa). */
    private fun askUpdate(nm: NotificationManager, tag: String) {
        if (tag.isEmpty() || tag == askedTag) return
        askedTag = tag
        nm.createNotificationChannel(NotificationChannel(EVENTS, "Zdarzenia roju", NotificationManager.IMPORTANCE_DEFAULT))
        fun action(answer: String, label: String, code: Int): Notification.Action {
            val i = Intent(this, UpdateAskReceiver::class.java).setAction(UpdateAskReceiver.ACTION).putExtra(UpdateAskReceiver.EXTRA, answer)
            val pi = PendingIntent.getBroadcast(this, code, i, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
            return Notification.Action.Builder(null, label, pi).build()
        }
        val text = "Zainstalować aktualizację na tym telefonie? Bieżące zadania zostaną najpierw dokończone."
        val n = Notification.Builder(this, EVENTS)
            .setSmallIcon(R.drawable.ic_notif)
            .setContentTitle("Nowa wersja $tag")
            .setContentText(text)
            .setStyle(Notification.BigTextStyle().bigText(text))
            .setContentIntent(PendingIntent.getActivity(this, 3, Intent(this, MainActivity::class.java), PendingIntent.FLAG_IMMUTABLE))
            .addAction(action("install", "Zainstaluj", 31))
            .addAction(action("later", "Później", 32))
            .addAction(action("skip", "Pomiń wersję", 33))
            .setAutoCancel(true)
            .build()
        try { nm.notify(UpdateAskReceiver.NOTIF_ID, n) } catch (_: SecurityException) {}
    }

    // ---------- stan urządzenia dla rdzenia ----------

    private var capsTick = 0

    // Only some Android installations can read whole-device CPU counters.
    // The usual case is SecurityException. Do not request elevated privileges.
    private var cpuDenied = false
    private var cpuBaseline: List<Pair<Long, Long>?>? = null

    private fun deviceCpuPercent(): Double? {
        if (cpuDenied) return null
        val now = try {
            val service = getSystemService(android.os.HardwarePropertiesManager::class.java) ?: return null
            service.cpuUsages?.map { info -> info?.let { it.active to it.total } } ?: return null
        } catch (_: SecurityException) {
            cpuDenied = true
            return null
        } catch (_: Exception) {
            cpuBaseline = null
            return null
        }
        val prev = cpuBaseline
        cpuBaseline = now
        if (prev == null || prev.size != now.size) return null
        var active = 0L
        var total = 0L
        for (i in now.indices) {
            val current = now[i] ?: continue
            val old = prev[i] ?: continue
            val dt = current.second - old.second
            val busy = current.first - old.first
            if (dt <= 0L || busy !in 0L..dt) continue
            active += busy
            total += dt
        }
        return if (total > 0) 100.0 * active / total else null
    }

    private fun startStatusWriter() {
        statusWriter = Thread({
            val out = File(filesDir, "status.json")
            val tmp = File(filesDir, "status.json.tmp")
            while (!stopping) {
                try {
                    val b = registerReceiver(null, IntentFilter(Intent.ACTION_BATTERY_CHANGED))
                    val level = b?.getIntExtra(BatteryManager.EXTRA_LEVEL, -1) ?: -1
                    val scale = b?.getIntExtra(BatteryManager.EXTRA_SCALE, 100) ?: 100
                    val st = b?.getIntExtra(BatteryManager.EXTRA_STATUS, -1) ?: -1
                    val plugged = b?.getIntExtra(BatteryManager.EXTRA_PLUGGED, 0) ?: 0
                    val temp = (b?.getIntExtra(BatteryManager.EXTRA_TEMPERATURE, -10) ?: -10) / 10.0
                    val pct = if (level >= 0 && scale > 0) level * 100 / scale else -1
                    val charging = plugged != 0 || st == BatteryManager.BATTERY_STATUS_CHARGING || st == BatteryManager.BATTERY_STATUS_FULL
                    val wm = applicationContext.getSystemService(WifiManager::class.java)
                    @Suppress("DEPRECATION") val wi = wm.connectionInfo
                    val rssi = if (wi != null && wi.networkId != -1) wi.rssi else 0
                    val link = wi?.linkSpeed ?: 0
                    val thermal = getSystemService(PowerManager::class.java).currentThermalStatus
                    val cpu = deviceCpuPercent()
                    val json = "{\"deviceCpu\":$cpu,\"battery\":$pct,\"charging\":$charging,\"tempC\":$temp,\"wifiRssi\":$rssi," +
                        "\"wifiLinkMbps\":$link,\"thermal\":$thermal,\"time\":${System.currentTimeMillis()}}"
                    tmp.writeText(json)
                    tmp.renameTo(out)
                } catch (_: Exception) {}
                pollStatus()
                if (++capsTick % 12 == 1) Updater.writeCaps(this) // co minutę: czy aktualizacja przejdzie bez pytania
                try { Thread.sleep(5000) } catch (_: InterruptedException) { break }
            }
        }, "swarm-status")
        statusWriter?.start()
    }
}
