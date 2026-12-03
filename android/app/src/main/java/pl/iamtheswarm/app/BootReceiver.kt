package pl.iamtheswarm.app

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent

/** Po uruchomieniu telefonu / aktualizacji aplikacji: rejestracja „połączono z Wi‑Fi” i dołączanie wg ustawienia. */
class BootReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action != Intent.ACTION_BOOT_COMPLETED && intent.action != Intent.ACTION_MY_PACKAGE_REPLACED) return
        AutoJoin.register(context)
        val prefs = context.getSharedPreferences(MainActivity.PREFS, Context.MODE_PRIVATE)
        if (intent.action == Intent.ACTION_MY_PACKAGE_REPLACED && prefs.getBoolean("restartAfterUpdate", false)) {
            prefs.edit().remove("restartAfterUpdate").apply()
            try { SwarmService.start(context); return } catch (_: Exception) {} // po aktualizacji z panelu – od razu z powrotem w roju
        }
        AutoJoin.onTrigger(context, if (intent.action == Intent.ACTION_BOOT_COMPLETED) "boot:" + System.currentTimeMillis() else "update")
    }
}
