package pl.iamtheswarm.app

import android.app.job.JobParameters
import android.app.job.JobScheduler
import android.app.job.JobService
import android.content.Context
import android.net.wifi.WifiManager
import java.io.File

/**
 * Zadanie systemowe po połączeniu z Wi‑Fi (tryb „zapytaj”): pokazuje powiadomienie
 * „Dołączyć?” i równocześnie prosi koordynatora roju o zgodę (rdzeń w trybie -wake).
 * Zgoda na telefonie = przycisk „Dołącz”; zgoda koordynatora = rój startuje sam.
 */
class WakeJobService : JobService() {

    companion object {
        @Volatile var active = false
        @Volatile private var proc: Process? = null

        /** „Nie teraz” albo rój uruchomiony ręcznie – kończymy czekanie (rdzeń wycofa prośbę). */
        fun stopWake(ctx: Context) {
            proc?.destroy()
            try { ctx.getSystemService(JobScheduler::class.java).cancel(AutoJoin.JOB_ID) } catch (_: Exception) {}
        }
    }

    override fun onStartJob(params: JobParameters): Boolean {
        active = true
        val cluster = AutoJoin.clusterName(this)
        AutoJoin.notify(this, "Zgodę możesz dać tutaj albo w panelu koordynatora.", cluster)
        Thread({
            val wm = applicationContext.getSystemService(WifiManager::class.java)
            val mcast = wm.createMulticastLock("IamTheSwarm:wake").apply { setReferenceCounted(false) }
            var code = -1
            try {
                mcast.acquire() // odbiór rozgłoszeń UDP – szukanie koordynatora
                val core = File(applicationInfo.nativeLibraryDir, "libswarm.so")
                val data = AutoJoin.dataDir(this)
                val pb = ProcessBuilder(core.absolutePath, "-data", data.absolutePath, "-wake", "-wake-timeout", "9m")
                pb.directory(data)
                pb.redirectErrorStream(true)
                pb.environment()["HOME"] = filesDir.absolutePath
                pb.environment()["TMPDIR"] = cacheDir.absolutePath
                val p = pb.start()
                proc = p
                p.inputStream.bufferedReader().useLines { lines ->
                    lines.forEach { l ->
                        if (l.startsWith("STATUS ")) {
                            val parts = l.split(" ", limit = 3)
                            val code = parts.getOrNull(1) ?: ""
                            val msg = when(code){
                                "setup" -> getString(R.string.wake_status_setup)
                                "auto" -> getString(R.string.wake_status_auto)
                                "off" -> getString(R.string.wake_status_off)
                                "asked" -> getString(R.string.wake_status_asked)
                                "alone" -> getString(R.string.wake_status_alone)
                                "unknown" -> getString(R.string.wake_status_unknown)
                                else -> parts.getOrElse(2) { "" }
                            }
                            if (code in setOf("asked","alone","unknown")) AutoJoin.notify(this,msg,cluster)
                        }
                    }
                }
                code = p.waitFor()
            } catch (_: Exception) {
            } finally {
                proc = null
                try { mcast.release() } catch (_: Exception) {}
            }
            when (code) {
                0 -> try {
                    SwarmService.start(this) // zgoda koordynatora
                    AutoJoin.cancelNotification(this)
                } catch (_: Exception) {
                    // Android blokuje start z tła (włączona optymalizacja baterii) – wystarczy dotknąć
                    AutoJoin.notify(this, "Koordynator się zgodził – dotknij „Dołącz”.", cluster)
                }
                3 -> AutoJoin.notify(this, "Koordynator odmówił. Możesz mimo to dołączyć ręcznie.", cluster)
                4 -> AutoJoin.notify(this, "Brak odpowiedzi koordynatora – możesz dołączyć ręcznie.", cluster)
                6, 2 -> AutoJoin.cancelNotification(this)
                else -> {} // przerwane („Nie teraz” albo rój już działa)
            }
            active = false
            jobFinished(params, false)
        }, "swarm-wake").start()
        return true
    }

    override fun onStopJob(params: JobParameters): Boolean {
        proc?.destroy()
        active = false
        return false
    }
}
