package pl.iamtheswarm.app

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.pm.PackageInstaller
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.provider.Settings
import org.json.JSONObject
import java.io.File

/**
 * Instalacja aktualizacji pobranej przez rdzeń (kod wyjścia 76 + update/ready.json).
 * Najpierw sprawdzamy, czy nowy APK jest podpisany tym samym kluczem (inaczej Android go
 * odrzuci); potem PackageInstaller – na Androidzie 12+ bez pytania, jeśli to ta aplikacja
 * zainstalowała poprzednią wersję, inaczej powiadomienie „dotknij, aby zainstalować”.
 */
object Updater {
    private const val CHANNEL = "update"
    private const val NOTIF = 7703

    /** Okno potwierdzenia instalacji od systemu – pokazywane, gdy użytkownik otworzy aplikację. */
    @Volatile var pendingConfirm: Intent? = null

    /** Wynik instalacji dla rdzenia (trafia do dziennika i panelu koordynatora). */
    fun report(ctx: Context, tag: String, status: String, message: String) {
        try {
            val j = JSONObject().put("tag", tag).put("status", status).put("message", message)
                .put("notifications", ctx.getSystemService(NotificationManager::class.java).areNotificationsEnabled())
            File(updateDir(ctx).apply { mkdirs() }, "result.json").writeText(j.toString())
        } catch (_: Exception) {}
    }

    fun updateDir(ctx: Context) = File(ctx.cacheDir, "update")

    /**
     * Czy aktualizacja z koordynatora zainstaluje się bez pytania – dla rdzenia (caps.json):
     * "silent" – tak; "once" – pierwszą aktualizację trzeba raz potwierdzić na telefonie (potem już bez pytania,
     * bo aplikacja zostaje instalatorem samej siebie); "permission" – brak zgody „Instalowanie nieznanych aplikacji”;
     * "ask" – ten Android (< 12) zawsze pyta.
     */
    fun writeCaps(ctx: Context) {
        try {
            val pm = ctx.packageManager
            val installer = try {
                if (Build.VERSION.SDK_INT >= 30) pm.getInstallSourceInfo(ctx.packageName).let { i ->
                    if (Build.VERSION.SDK_INT >= 34) i.updateOwnerPackageName ?: i.installingPackageName else i.installingPackageName
                } else @Suppress("DEPRECATION") pm.getInstallerPackageName(ctx.packageName)
            } catch (_: Exception) { null }
            val mode = when {
                !pm.canRequestPackageInstalls() -> "permission"
                Build.VERSION.SDK_INT < 31 -> "ask"
                installer == ctx.packageName -> "silent"
                else -> "once"
            }
            val j = JSONObject().put("silent", mode).put("installer", installer ?: "").put("sdk", Build.VERSION.SDK_INT)
            File(updateDir(ctx).apply { mkdirs() }, "caps.json").writeText(j.toString())
        } catch (_: Exception) {}
    }

    fun pending(ctx: Context): Pair<File, String>? = try {
        val j = JSONObject(File(updateDir(ctx), "ready.json").readText())
        val f = File(j.getString("file"))
        if (f.exists()) f to j.optString("tag") else null
    } catch (_: Exception) { null }

    /** Wywoływane z wątku rdzenia po kodzie 76. Zwraca true, gdy instalacja ruszyła. */
    fun installPending(ctx: Context): Boolean {
        val (apk, tag) = pending(ctx) ?: return false
        File(updateDir(ctx), "ready.json").delete()
        if (!sameSigner(ctx, apk)) {
            report(ctx, tag, "signer", "nowa wersja ma inny podpis – Android jej nie zainstaluje na obecną aplikację; odinstaluj aplikację i zainstaluj ręcznie plik z wydania $tag (jednorazowo)")
            notify(ctx, "Aktualizacja $tag ma inny podpis",
                "Android nie zainstaluje jej na obecną aplikację. Odinstaluj aplikację i zainstaluj ręcznie plik z wydania $tag (jednorazowo).", null)
            return false
        }
        if (!ctx.packageManager.canRequestPackageInstalls()) {
            report(ctx, tag, "permission", "aplikacja nie ma zgody na instalowanie aktualizacji – na telefonie dotknij powiadomienia „Pozwól aplikacji instalować aktualizacje” (albo Ustawienia → Aplikacje → I am THE SWARM → Instalowanie nieznanych aplikacji) i zaktualizuj ponownie")
            val i = Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES, Uri.parse("package:" + ctx.packageName))
                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            notify(ctx, "Pozwól aplikacji instalować aktualizacje",
                "Dotknij i włącz „Zezwalaj z tego źródła”, potem zaktualizuj ponownie z panelu roju.",
                PendingIntent.getActivity(ctx, 31, i, PendingIntent.FLAG_IMMUTABLE))
            return false
        }
        return try {
            val pi = ctx.packageManager.packageInstaller
            val params = PackageInstaller.SessionParams(PackageInstaller.SessionParams.MODE_FULL_INSTALL)
            params.setAppPackageName(ctx.packageName)
            if (Build.VERSION.SDK_INT >= 31) params.setRequireUserAction(PackageInstaller.SessionParams.USER_ACTION_NOT_REQUIRED)
            if (Build.VERSION.SDK_INT >= 34) params.setRequestUpdateOwnership(true)
            val id = pi.createSession(params)
            pi.openSession(id).use { s ->
                s.openWrite("app.apk", 0, apk.length()).use { out -> apk.inputStream().use { it.copyTo(out) }; s.fsync(out) }
                ctx.getSharedPreferences(MainActivity.PREFS, Context.MODE_PRIVATE).edit().putBoolean("restartAfterUpdate", true).putString("updateTag", tag).apply()
                val cb = PendingIntent.getBroadcast(ctx, 32, Intent(ctx, UpdateReceiver::class.java).putExtra("tag", tag),
                    PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_MUTABLE)
                s.commit(cb.intentSender)
            }
            true
        } catch (e: Exception) {
            report(ctx, tag, "error", "instalator Androida: " + (e.message ?: e.toString()))
            notify(ctx, "Aktualizacja nieudana", e.message ?: e.toString(), null)
            false
        }
    }

    @Suppress("DEPRECATION")
    private fun sameSigner(ctx: Context, apk: File): Boolean = try {
        val pm = ctx.packageManager
        val mine = pm.getPackageInfo(ctx.packageName, PackageManager.GET_SIGNING_CERTIFICATES).signingInfo?.apkContentsSigners
        val theirs = pm.getPackageArchiveInfo(apk.absolutePath, PackageManager.GET_SIGNING_CERTIFICATES)?.signingInfo?.apkContentsSigners
        mine != null && theirs != null && mine.map { it.toCharsString() }.toSet() == theirs.map { it.toCharsString() }.toSet()
    } catch (_: Exception) { false }

    fun notify(ctx: Context, title: String, text: String, action: PendingIntent?) {
        val nm = ctx.getSystemService(NotificationManager::class.java)
        nm.createNotificationChannel(NotificationChannel(CHANNEL, "Aktualizacje", NotificationManager.IMPORTANCE_HIGH))
        val b = Notification.Builder(ctx, CHANNEL)
            .setSmallIcon(R.drawable.ic_notif)
            .setContentTitle(title)
            .setContentText(text)
            .setStyle(Notification.BigTextStyle().bigText(text))
            .setAutoCancel(true)
        if (action != null) b.setContentIntent(action)
        try { nm.notify(NOTIF, b.build()) } catch (_: SecurityException) {}
    }
}

/** Wynik instalacji z PackageInstaller. */
class UpdateReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        val tag = intent.getStringExtra("tag") ?: ""
        when (intent.getIntExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE)) {
            PackageInstaller.STATUS_PENDING_USER_ACTION -> {
                @Suppress("DEPRECATION")
                val confirm: Intent? = if (Build.VERSION.SDK_INT >= 33)
                    intent.getParcelableExtra(Intent.EXTRA_INTENT, Intent::class.java) else intent.getParcelableExtra(Intent.EXTRA_INTENT)
                if (confirm != null) {
                    confirm.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                    Updater.pendingConfirm = confirm // okno pojawi się też po otwarciu aplikacji
                    Updater.report(context, tag, "confirm", "Android prosi o potwierdzenie instalacji – na telefonie dotknij powiadomienia „Aktualizacja gotowa” albo otwórz aplikację I am THE SWARM")
                    Updater.notify(context, "Aktualizacja gotowa", "Dotknij, aby zainstalować nową wersję I am THE SWARM.",
                        PendingIntent.getActivity(context, 33, confirm, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT))
                    try { context.startActivity(confirm) } catch (_: Exception) {} // gdy aplikacja jest na ekranie – od razu
                }
            }
            PackageInstaller.STATUS_SUCCESS -> {} // aplikacja uruchomi się ponownie (MY_PACKAGE_REPLACED)
            else -> {
                context.getSharedPreferences(MainActivity.PREFS, Context.MODE_PRIVATE).edit().remove("restartAfterUpdate").apply()
                val msg = intent.getStringExtra(PackageInstaller.EXTRA_STATUS_MESSAGE) ?: "nieznany błąd"
                Updater.report(context, tag, if (intent.getIntExtra(PackageInstaller.EXTRA_STATUS, 0) == PackageInstaller.STATUS_FAILURE_ABORTED) "aborted" else "error",
                    "instalacja na telefonie nieudana: $msg")
                Updater.notify(context, "Aktualizacja nieudana", msg, null)
            }
        }
    }
}
